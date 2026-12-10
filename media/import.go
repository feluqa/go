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

	"go.feluqa.numerimondes.com/media/uploads"
	librarypkg "go.feluqa.numerimondes.com/media/library"
	filemime "go.feluqa.numerimondes.com/support/mime"
	"go.feluqa.numerimondes.com/support/netguard"
)

const (
	ReasonBlockedURL  = "blocked_url"
	ReasonDownload    = "download_failed"
	ReasonStoreFailed = "store_failed"
)

// MediaImport describes a remote file to add to the media library.
type MediaImport struct {
	URL      string
	FolderID *int64
	Name     string
	Alt      string
}

// ImportError describes a failed remote media fetch.
type ImportError struct {
	Reason string
	cause  error
}

// NewImportError wraps the cause of a remote fetch failure.
func NewImportError(reason string, cause error) *ImportError {
	return &ImportError{Reason: reason, cause: cause}
}

func (e *ImportError) Error() string { return "media: import failed: " + e.Reason }
func (e *ImportError) Unwrap() error { return e.cause }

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
		return Downloaded{}, uploads.NewRefusal(ReasonBlockedURL, nil)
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
			return Downloaded{}, uploads.NewRefusal(ReasonBlockedURL, err)
		}
		return Downloaded{}, NewImportError("download_failed", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return Downloaded{}, NewImportError("download_failed", fmt.Errorf("status %d", response.StatusCode))
	}
	header := filemime.BaseType(response.Header.Get("Content-Type"))
	if header != "" && !filemime.Allows(header, config.AcceptTypes()) {
		return Downloaded{}, uploads.NewRefusal(uploads.ReasonMIMEForbidden, nil)
	}
	if response.ContentLength > config.MaxBytes() {
		return Downloaded{}, uploads.NewRefusal(uploads.ReasonTooLarge, nil)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, config.MaxBytes()+1))
	if err != nil {
		return Downloaded{}, NewImportError("download_failed", err)
	}
	if int64(len(data)) > config.MaxBytes() {
		return Downloaded{}, uploads.NewRefusal(uploads.ReasonTooLarge, nil)
	}
	return Downloaded{Data: data, Name: filenameFromURL(target), Claimed: header}, nil
}

// ImportRow downloads a file into the media library the way the library's URL
// import does (Config.AllowedHosts, public addresses only, no redirects,
// MaxSize and Accept, variants) and returns the stored row. A refused file is
// an *uploads.Refusal; a store that failed is reported as download_failed, as
// the URL import does.
func (m Ingestor) ImportRow(ctx context.Context, in MediaImport) (librarypkg.Row, error) {
	file, err := Download(ctx, m.Config, in.URL)
	if err == nil {
		var row librarypkg.Row
		if row, err = m.Create(ctx, uploads.Incoming{Data: file.Data, Name: file.Name, Claimed: file.Claimed}, in.FolderID, in.Name, in.Alt, ""); err == nil {
			return row, nil
		}
	}
	var refusal *IngestError
	if !errors.As(err, &refusal) {
		return librarypkg.Row{}, err
	}
	reason := refusal.Reason()
	if reason == reasonStoreFailed {
		reason = reasonDownloadFailed
	}

	return librarypkg.Row{}, uploads.NewRefusal(reason, err)
}

// Import downloads a file into the media library the way ImportRow does and
// identifies the stored record by ID and URL.
func (m Ingestor) Import(ctx context.Context, in MediaImport) (librarypkg.Item, error) {
	row, err := m.ImportRow(ctx, in)
	if err != nil {
		return librarypkg.Item{}, err
	}
	return Item(ctx, row, false), nil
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
