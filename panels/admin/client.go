package admin

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"strings"
	"sync"
)

// Client is a Vite build the panel serves under /vendor/<Namespace>/: the
// browser client its pages load, or a plugin on top of it. The panel renders
// its pages through its own root view, so the host needs no client build, no
// app.html and no Vite for the panel.
//
// Which client a panel loads, first match wins:
//
//   - Panel.Client the host set: its own bundle, or HostClient() for the
//     host's Vite build (apps/go-demo).
//   - The one a Package sets in ExtendPanel, when Panel.Client is still nil.
//   - DefaultClient(), the admin's own prebuilt client.
//
// Field clients and blocks of a package or the host go on top as
// Panel.ClientPlugins: a small build that imports react, react-dom,
// @inertiajs/react and @tbtop/inertia-admin from the loaded client (an import
// map), so it registers into the same registry. See packages/go/README.md.
type Client struct {
	// Namespace is where Files are served, /vendor/<Namespace>/; it names the
	// package that ships them, such as "tbtop-admin" or "tbtop-cms". A
	// public/vendor/<Namespace>/<file> of the host overrides one file.
	Namespace string
	// Files is the Vite build output: .vite/manifest.json and the files it
	// names. Build with base "./" so chunks and fonts load from Namespace.
	Files fs.FS
	// Entry is the entry's key in the manifest, such as "app.tsx".
	Entry string

	host bool

	once      sync.Once
	script    string
	styles    []string
	preloads  []string
	importMap map[string]string
	hash      string
	err       error
}

//go:embed all:client/bundle
var defaultBundle embed.FS

//go:embed client/views
var clientViews embed.FS

// clientViewNamespace holds the root view panels with a bundle render through.
const clientViewNamespace = "tbtop-admin-client"

var defaultClient = sync.OnceValue(func() *Client {
	files, err := fs.Sub(defaultBundle, "client/bundle")
	if err != nil {
		panic(err)
	}

	return &Client{Namespace: "tbtop-admin", Files: files, Entry: "app.tsx"}
})

// DefaultClient is the admin's prebuilt client, embedded in this package and
// in step with its version: packages/client/standalone built by
// `bun run build:standalone` in packages/client. It shares react, react-dom,
// @inertiajs/react and @tbtop/inertia-admin with Panel.ClientPlugins.
func DefaultClient() *Client { return defaultClient() }

// HostClient keeps the panel on the host's own client build: its pages render
// through the root view and the inertia.Middleware of the host's web group,
// and the host's Vite entry resolves admin/page and admin/error (as
// apps/go-demo does). It takes no ClientPlugins: the host's entry imports them.
func HostClient() *Client { return &Client{host: true} }

// Version is the build's hash, from its manifest. Empty for a HostClient,
// whose version is the host's.
func (c *Client) Version() string {
	if c == nil || c.host || c.load() != nil {
		return ""
	}

	return c.hash
}

// IsHost reports a HostClient.
func (c *Client) IsHost() bool { return c != nil && c.host }

// client is the client the panel loads: Panel.Client, else DefaultClient.
func (p *Panel) client() *Client {
	if p.Client != nil {
		return p.Client
	}

	return DefaultClient()
}

// check fails at start on a build the panel could not load.
func (c *Client) check() error {
	if c == nil {
		return errors.New("admin: a client is nil")
	}
	if c.host {
		return nil
	}
	switch {
	case c.Namespace == "" || strings.HasPrefix(c.Namespace, ".") || strings.ContainsAny(c.Namespace, "/\\ "):
		return fmt.Errorf("admin: Client.Namespace %q must be one path segment, such as tbtop-admin", c.Namespace)
	case c.Files == nil:
		return fmt.Errorf("admin: Client %q has no Files", c.Namespace)
	case c.Entry == "":
		return fmt.Errorf("admin: Client %q has no Entry", c.Namespace)
	}

	return c.load()
}

// manifestEntry is one chunk of a Vite manifest.
type manifestEntry struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	Imports []string `json:"imports"`
}

// load reads the build once: the entry's script, the stylesheets and chunks
// it imports, the import map a client shares with plugins, and the hash.
func (c *Client) load() error {
	c.once.Do(func() { c.err = c.read() })

	return c.err
}

func (c *Client) read() error {
	if c.Files == nil {
		return fmt.Errorf("admin: Client %q has no Files", c.Namespace)
	}
	raw, err := fs.ReadFile(c.Files, ".vite/manifest.json")
	if err != nil {
		return fmt.Errorf("admin: Client %q has no Vite manifest (.vite/manifest.json): build it with manifest: true: %w", c.Namespace, err)
	}
	var manifest map[string]manifestEntry
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return fmt.Errorf("admin: Client %q: read its Vite manifest: %w", c.Namespace, err)
	}
	entry, ok := manifest[c.Entry]
	if !ok || entry.File == "" {
		return fmt.Errorf("admin: Client %q: its Vite manifest has no entry %q", c.Namespace, c.Entry)
	}
	c.script = entry.File
	c.walk(manifest, c.Entry, map[string]bool{})
	h := fnv.New64a()
	h.Write(raw)
	if shared, err := fs.ReadFile(c.Files, "importmap.json"); err == nil {
		var m struct {
			Imports map[string]string `json:"imports"`
		}
		if err := json.Unmarshal(shared, &m); err != nil {
			return fmt.Errorf("admin: Client %q: read its importmap.json: %w", c.Namespace, err)
		}
		c.importMap = m.Imports
		h.Write(shared)
	}
	c.hash = fmt.Sprintf("%x", h.Sum64())

	return nil
}

// walk collects the stylesheets of key and of the chunks it imports, and those
// chunks to preload, once each.
func (c *Client) walk(manifest map[string]manifestEntry, key string, seen map[string]bool) {
	if seen[key] {
		return
	}
	seen[key] = true
	chunk := manifest[key]
	for _, imported := range chunk.Imports {
		if file := manifest[imported].File; file != "" && !seen["js:"+file] {
			seen["js:"+file] = true
			c.preloads = append(c.preloads, file)
		}
		c.walk(manifest, imported, seen)
	}
	for _, file := range chunk.CSS {
		if !seen["css:"+file] {
			seen["css:"+file] = true
			c.styles = append(c.styles, file)
		}
	}
}
