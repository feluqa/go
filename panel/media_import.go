package panel

import (
	"context"
	"errors"
	"fmt"
	mediapkg "go.feluqa.numerimondes.com/media"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	filemime "go.feluqa.numerimondes.com/support/mime"
	"go.feluqa.numerimondes.com/support/netguard"
)

// mediaClient reaches public addresses only and never follows a redirect: a
// 3xx would leave the allowed-hosts check behind.
var mediaClient = netguard.NewHTTP(0, func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse })

func publicFetch(ctx context.Context, target string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}

	return mediaClient.Do(req)
}

// download fetches a URL import: http(s) on an allowed host, a 2xx answer, an
// accepted type (header and content) and at most MaxSize bytes.
func (p *Panel) download(ctx context.Context, raw string) (incoming, error) {
	m := p.Media
	target, err := url.Parse(raw)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || !publicHost(target.Hostname()) || !mediaHostAllowed(m, target.Hostname()) {
		return incoming{}, refused(reasonBlockedURL)
	}
	ctx, cancel := context.WithTimeout(ctx, m.ImportTimeoutValue())
	defer cancel()
	fetch := m.Fetch
	if fetch == nil {
		fetch = publicFetch
	}
	res, err := fetch(ctx, target.String())
	if err != nil {
		if errors.Is(err, netguard.ErrNonPublic) {
			return incoming{}, refused(reasonBlockedURL)
		}

		return incoming{}, &ingestError{reason: reasonDownloadFailed, cause: err}
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return incoming{}, &ingestError{reason: reasonDownloadFailed, cause: fmt.Errorf("status %d", res.StatusCode)}
	}
	header := filemime.BaseType(res.Header.Get("Content-Type"))
	if header != "" && !filemime.Allows(header, m.AcceptTypes()) {
		return incoming{}, refused(reasonMimeNotAllowed)
	}
	if res.ContentLength > m.MaxBytes() {
		return incoming{}, refused(reasonTooLarge)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, m.MaxBytes()+1))
	if err != nil {
		return incoming{}, &ingestError{reason: reasonDownloadFailed, cause: err}
	}
	if int64(len(data)) > m.MaxBytes() {
		return incoming{}, refused(reasonTooLarge)
	}

	return incoming{data: data, name: filenameFromURL(target), claimed: header}, nil
}

// publicHost refuses up front what is plainly not public: a literal private or
// reserved IP and the localhost/.local names. The dial-time check covers the rest.
func publicHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return netguard.PublicAddr(ip)
	}

	return true
}

func mediaHostAllowed(m *mediapkg.Config, host string) bool {
	if len(m.AllowedHosts) == 0 {
		return true
	}
	host = strings.ToLower(host)
	for _, pattern := range m.AllowedHosts {
		if ok, _ := path.Match(strings.ToLower(pattern), host); ok {
			return true
		}
	}

	return false
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// filenameFromURL is the URL's last path segment made safe, or a generated
// name when it has no extension.
func filenameFromURL(target *url.URL) string {
	name := unsafeName.ReplaceAllString(path.Base(target.Path), "_")
	if name == "" || name == "." || name == "/" || !strings.Contains(name, ".") {
		return fmt.Sprintf("download_%d.bin", time.Now().Unix())
	}

	return name
}
