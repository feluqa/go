package admin

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Media turns on the media library's API under {prefix}/api/media: the
// MediaLibraryPage, the media picker field and URL import all use it. Rows live
// in Laravel's feluqa_media and feluqa_media_folders tables (MediaMigration), so a
// Go admin and a Laravel app can share one database.
type Media struct {
	// Disk is the storage disk new files go to; "public" by default.
	Disk string
	// Accept are glob patterns of allowed MIME types; nil takes DefaultMediaAccept,
	// an empty non-nil list allows everything. HTML and the XML family are always
	// refused (a browser runs script in them); SVG is cleaned (SanitizeSVG, or Panel.Uploads.SanitizeSVG).
	Accept []string
	// MaxSize is the largest file in bytes, for every way in; 10 MiB by default.
	MaxSize int64
	// Format and Quality are the variant encoding a profile does not set:
	// "webp" (lossless, or Panel.Uploads.Images when set), "jpeg" or "png".
	// Quality 0 is the encoder default (JPEG 82).
	Format  string
	Quality int
	// Profiles are the resized variants made for every raster image; nil takes
	// DefaultMediaProfiles, an empty non-nil list makes none.
	Profiles []MediaProfile
	// Gate is the ability (Panel.Abilities / Panel.Can) every media call needs;
	// empty leaves the API open to every panel user.
	Gate string
	// AllowedHosts limits URL import to hosts matching these globs ("*.example.com");
	// empty allows any public host.
	AllowedHosts []string
	// ImportTimeout bounds one URL import; 30 seconds by default.
	ImportTimeout time.Duration
	// Fetch downloads a URL import. The default reaches public addresses only and
	// does not follow redirects; a replacement owns the SSRF policy.
	Fetch func(ctx context.Context, url string) (*http.Response, error)
}

// MediaProfile is one resized variant: the image is scaled to fit inside
// Width×Height, never upscaled. Height 0 is a width-only (responsive) profile,
// skipped for an image no wider than Width.
type MediaProfile struct {
	Name    string
	Width   int
	Height  int
	Format  string
	Quality int
}

// DefaultMediaProfiles are PHP's defaults: a 320×320 thumb and srcset widths.
var DefaultMediaProfiles = []MediaProfile{
	{Name: "thumb", Width: 320, Height: 320},
	{Name: "sm", Width: 640},
	{Name: "md", Width: 1024},
	{Name: "lg", Width: 1600},
}

// DefaultMediaAccept is PHP's default accept list.
var DefaultMediaAccept = []string{
	"image/*", "application/pdf", "text/*", "application/msword",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"application/zip", "audio/*", "video/*",
}

const (
	mediaTable        = "feluqa_media"
	mediaFoldersTable = "feluqa_media_folders"
	defaultMediaMax   = 10 * 1024 * 1024
	mediaDirectory    = "feluqa-media"
)

var mediaFormats = []string{"webp", "jpeg", "png"}

func (m *Media) disk() string { return fallbackTo(m.Disk, "public") }

func (m *Media) accept() []string {
	if m.Accept == nil {
		return DefaultMediaAccept
	}

	return m.Accept
}

func (m *Media) maxSize() int64 {
	if m.MaxSize <= 0 {
		return defaultMediaMax
	}

	return m.MaxSize
}

func (m *Media) importTimeout() time.Duration {
	if m.ImportTimeout <= 0 {
		return 30 * time.Second
	}

	return m.ImportTimeout
}

// profiles are the configured profiles with the defaults filled in.
func (m *Media) profiles() []MediaProfile {
	list := m.Profiles
	if list == nil {
		list = DefaultMediaProfiles
	}
	out := make([]MediaProfile, len(list))
	for i, p := range list {
		if p.Format == "" {
			p.Format = fallbackTo(m.Format, "webp")
		}
		if p.Quality == 0 {
			p.Quality = m.Quality
		}
		out[i] = p
	}

	return out
}

// validate refuses a profile the encoder cannot make, at startup.
func (m *Media) validate() error {
	seen := map[string]bool{}
	for _, p := range m.profiles() {
		switch {
		case p.Name == "" || seen[p.Name]:
			return fmt.Errorf("admin: media profile names must be unique and non-empty, got %q", p.Name)
		case p.Width < 1 || p.Height < 0:
			return fmt.Errorf("admin: media profile %q needs a positive width and, if set, height", p.Name)
		case !slices.Contains(mediaFormats, p.Format):
			return fmt.Errorf("admin: media profile %q has unknown format %q", p.Name, p.Format)
		}
		seen[p.Name] = true
	}

	return nil
}

// MediaMigration creates the media library's tables, the same as the PHP
// package's migrations. Add it to the host's migration list.
var MediaMigration = db.Migration{Name: "2026_01_01_000001_create_feluqa_media_tables", Run: createMediaTables}

func createMediaTables(ctx context.Context) error {
	err := schema.Create(ctx, mediaFoldersTable, func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.ForeignID("parent_id").Nullable().References(mediaFoldersTable).NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, mediaTable, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("folder_id").Nullable().References(mediaFoldersTable).NullOnDelete()
		table.String("name")
		table.String("disk")
		table.String("path")
		table.String("mime").Length(100)
		table.BigInteger("size").Unsigned()
		table.Integer("width").Unsigned().Nullable()
		table.Integer("height").Unsigned().Nullable()
		table.JSON("sizes").Nullable()
		table.String("alt").Nullable()
		table.Text("description").Nullable()
		table.JSON("tags").Nullable()
		table.Timestamps()
	})
}

// MediaLibraryPage is the package's media library page at media-library, in
// the Content nav group. It needs Panel.Media.
func MediaLibraryPage() *Page {
	title := func(ctx *Ctx) string { return ctx.Trans("media.library.title") }

	return &Page{
		Path:    "media-library",
		TitleFn: func(ctx *PageCtx) string { return title(ctx.Ctx) },
		Nav:     &NavEntry{LabelFn: title, Group: "Content", Order: 10},
		View: func(s *S, _ *PageCtx) (Node, error) {
			return s.MediaLibrary(), nil
		},
	}
}

// MediaLibrary is the client-rendered media library block; it talks to the
// panel's media API (Panel.Media).
func (s *S) MediaLibrary() *RawNode { return newNode("mediaLibrary", nil, "", nil) }
