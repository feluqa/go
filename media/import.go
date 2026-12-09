package media

import (
	"context"
	"errors"
	"fmt"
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

// Downloaded is a remote file that passed the media library's URL, host,
// response, MIME, and size checks.
type Downloaded struct {
	Data    []byte
	Name    string
	Claimed string
}

var mediaClient = netguard.NewHTTP(0, func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
})

// Download fetches a URL import. The default transport reaches public
// addresses only and does not follow redirects. A custom Config.Fetch owns its
// own DNS and redirect policy.
func Download(ctx context.Context, config *Config, raw string) (Downloaded, error) {
	target, err := url.Parse(raw)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || !publicHost(target.Hostname()) || !hostAllowed(config, target.Hostname()) {
		return Downloaded{}, NewMediaRefusal("blocked_url", nil)
	}
	if config == nil {
		config = &Config{}
	}
	ctx, cancel := context.WithTimeout(ctx, config.ImportTimeoutValue())
	defer cancel()
	fetch := config.Fetch
	if fetch == nil {
		fetch = publicFetch
	}
	response, err := fetch(ctx, target.String())
	if err != nil {
		if errors.Is(err, netguard.ErrNonPublic) {
			return Downloaded{}, NewMediaRefusal("blocked_url", err)
		}
		return Downloaded{}, NewImportError("download_failed", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return Downloaded{}, NewImportError("download_failed", fmt.Errorf("status %d", response.StatusCode))
	}
	header := filemime.BaseType(response.Header.Get("Content-Type"))
	if header != "" && !filemime.Allows(header, config.AcceptTypes()) {
		return Downloaded{}, NewMediaRefusal("mime_not_allowed", nil)
	}
	if response.ContentLength > config.MaxBytes() {
		return Downloaded{}, NewMediaRefusal("file_too_large", nil)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, config.MaxBytes()+1))
	if err != nil {
		return Downloaded{}, NewImportError("download_failed", err)
	}
	if int64(len(data)) > config.MaxBytes() {
		return Downloaded{}, NewMediaRefusal("file_too_large", nil)
	}
	return Downloaded{Data: data, Name: filenameFromURL(target), Claimed: header}, nil
}

func publicFetch(ctx context.Context, target string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	return mediaClient.Do(request)
}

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

func hostAllowed(config *Config, host string) bool {
	if config == nil || len(config.AllowedHosts) == 0 {
		return true
	}
	host = strings.ToLower(host)
	for _, pattern := range config.AllowedHosts {
		if ok, _ := path.Match(strings.ToLower(pattern), host); ok {
			return true
		}
	}
	return false
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]`)

func filenameFromURL(target *url.URL) string {
	name := unsafeName.ReplaceAllString(path.Base(target.Path), "_")
	if name == "" || name == "." || name == "/" || !strings.Contains(name, ".") {
		return fmt.Sprintf("download_%d.bin", time.Now().Unix())
	}
	return name
}
