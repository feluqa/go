package media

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
// Go panel and a Laravel app can share one database.
type Config struct {
	// Disk is the storage disk new files go to; "public" by default.
	Disk string
	// Accept are glob patterns of allowed MIME types; nil takes DefaultAccept,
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
	// DefaultProfiles, an empty non-nil list makes none.
	Profiles []Profile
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

// Profile is one resized variant: the image is scaled to fit inside
// Width×Height, never upscaled. Height 0 is a width-only (responsive) profile,
// skipped for an image no wider than Width.
type Profile struct {
	Name    string
	Width   int
	Height  int
	Format  string
	Quality int
}

// DefaultProfiles are PHP's defaults: a 320×320 thumb and srcset widths.
var DefaultProfiles = []Profile{
	{Name: "thumb", Width: 320, Height: 320},
	{Name: "sm", Width: 640},
	{Name: "md", Width: 1024},
	{Name: "lg", Width: 1600},
}

// DefaultAccept is PHP's default accept list.
var DefaultAccept = []string{
	"image/*", "application/pdf", "text/*", "application/msword",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"application/zip", "audio/*", "video/*",
}

const (
	TableName        = "feluqa_media"
	FoldersTableName = "feluqa_media_folders"
	DefaultMaxSize   = 10 * 1024 * 1024
	DirectoryName    = "feluqa-media"
)

var Formats = []string{"webp", "jpeg", "png"}

func (m *Config) DiskName() string { return defaultString(m.Disk, "public") }

func (m *Config) AcceptTypes() []string {
	if m.Accept == nil {
		return DefaultAccept
	}

	return m.Accept
}

func (m *Config) MaxBytes() int64 {
	if m.MaxSize <= 0 {
		return DefaultMaxSize
	}

	return m.MaxSize
}

func (m *Config) ImportTimeoutValue() time.Duration {
	if m.ImportTimeout <= 0 {
		return 30 * time.Second
	}

	return m.ImportTimeout
}

// profiles are the configured profiles with the defaults filled in.
func (m *Config) ProfilesWithDefaults() []Profile {
	list := m.Profiles
	if list == nil {
		list = DefaultProfiles
	}
	out := make([]Profile, len(list))
	for i, p := range list {
		if p.Format == "" {
			p.Format = defaultString(m.Format, "webp")
		}
		if p.Quality == 0 {
			p.Quality = m.Quality
		}
		out[i] = p
	}

	return out
}

// validate refuses a profile the encoder cannot make, at startup.
func (m *Config) Validate() error {
	seen := map[string]bool{}
	for _, p := range m.ProfilesWithDefaults() {
		switch {
		case p.Name == "" || seen[p.Name]:
			return fmt.Errorf("panel: media profile names must be unique and non-empty, got %q", p.Name)
		case p.Width < 1 || p.Height < 0:
			return fmt.Errorf("panel: media profile %q needs a positive width and, if set, height", p.Name)
		case !slices.Contains(Formats, p.Format):
			return fmt.Errorf("panel: media profile %q has unknown format %q", p.Name, p.Format)
		}
		seen[p.Name] = true
	}

	return nil
}

// MediaMigration creates the media library's tables, the same as the PHP
// package's migrations. Add it to the host's migration list.
var MediaMigration = db.Migration{Name: "2026_01_01_000001_create_feluqa_media_tables", Run: createMediaTables}

func createMediaTables(ctx context.Context) error {
	err := schema.Create(ctx, FoldersTableName, func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.ForeignID("parent_id").Nullable().References(FoldersTableName).NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, TableName, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("folder_id").Nullable().References(FoldersTableName).NullOnDelete()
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

func defaultString(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

// SelectProfiles returns configured profiles filtered by name.
func (m *Config) SelectProfiles(only []string) ([]Profile, error) {
	all := m.ProfilesWithDefaults()
	if len(only) == 0 {
		return all, nil
	}
	allowed := map[string]bool{}
	for _, name := range only {
		found := false
		for _, profile := range all {
			if profile.Name == name {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown media profile %q", name)
		}
		allowed[name] = true
	}
	out := make([]Profile, 0, len(allowed))
	for _, profile := range all {
		if allowed[profile.Name] {
			out = append(out, profile)
		}
	}
	return out, nil
}
