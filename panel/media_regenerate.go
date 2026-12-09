package panel

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// RegenerateResult counts what RegenerateMedia did; Failed are rows it could
// not process, with why.
type RegenerateResult struct {
	Media, Variants int
	Failed          []error
}

// RegenerateMedia builds the variants stored media lacks from their originals,
// for media uploaded before a profile was added or changed (PHP's
// feluqa:media-regenerate). only limits it to the named profiles; force rebuilds
// existing variants too and deletes files the new set no longer uses. SVG and
// rows whose original is missing or not decodable are skipped.
func (p *Panel) RegenerateMedia(ctx context.Context, only []string, force bool) (RegenerateResult, error) {
	if p.Media == nil {
		return RegenerateResult{}, errors.New("admin: the panel has no Media")
	}
	profiles, err := p.Media.selectProfiles(only)
	if err != nil {
		return RegenerateResult{}, err
	}
	out := RegenerateResult{}
	var after int64
	for {
		rows, err := mediaRows().Where("mime", "like", "image/%").WhereNe("mime", "image/svg+xml").
			Where("id", ">", after).OrderBy("id").Limit(100).Get[mediaRow](ctx)
		if err != nil {
			return out, err
		}
		if len(rows) == 0 {
			return out, nil
		}
		for _, row := range rows {
			after = row.ID
			written, err := p.regenerate(ctx, row, profiles, force)
			if err != nil {
				out.Failed = append(out.Failed, fmt.Errorf("media #%d (%s): %w", row.ID, row.Path, err))

				continue
			}
			if written > 0 {
				out.Media++
				out.Variants += written
			}
		}
	}
}

func (m *Media) selectProfiles(only []string) ([]MediaProfile, error) {
	all := m.profiles()
	if len(only) == 0 {
		return all, nil
	}
	names := make([]string, len(all))
	for i, p := range all {
		names[i] = p.Name
	}
	unknown := []string{}
	for _, name := range only {
		if !slices.Contains(names, name) {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("admin: unknown media profile(s): %s; configured: %s", strings.Join(unknown, ", "), strings.Join(names, ", "))
	}

	return slices.DeleteFunc(all, func(p MediaProfile) bool { return !slices.Contains(only, p.Name) }), nil
}

func (p *Panel) regenerate(ctx context.Context, row mediaRow, profiles []MediaProfile, force bool) (int, error) {
	existing := row.variants()
	wanted := slices.DeleteFunc(slices.Clone(profiles), func(profile MediaProfile) bool {
		_, has := existing[profile.Name]

		return has && !force
	})
	if len(wanted) == 0 {
		return 0, nil
	}
	d, err := disk(row.Disk)
	if err != nil {
		return 0, err
	}
	data, err := d.Get(ctx, row.Path)
	if err != nil {
		return 0, nil
	}
	img := decodeImage(data)
	if img == nil {
		return 0, nil
	}
	written, err := p.writeVariants(ctx, d, img, row.Path, wanted)
	if err != nil {
		return 0, err
	}
	sizes := maps.Clone(existing)
	stale := []string{}
	for _, profile := range wanted {
		if old, had := existing[profile.Name]; had {
			if fresh, ok := written[profile.Name]; !ok || fresh.Path != old.Path {
				stale = append(stale, old.Path)
			}
		}
		delete(sizes, profile.Name)
	}
	maps.Copy(sizes, written)
	text, err := jsonText(sizes)
	if err == nil {
		_, err = mediaQuery().WhereEq("id", row.ID).Update(ctx, map[string]any{"sizes": text, "updated_at": time.Now().UTC()})
	}
	if err != nil {
		// A file the row still names was overwritten in place; only new paths go.
		kept := variantPaths(existing)
		deleteFiles(ctx, d, slices.DeleteFunc(variantPaths(written), func(path string) bool { return slices.Contains(kept, path) }))

		return 0, err
	}
	deleteFiles(ctx, d, stale)

	return len(written), nil
}
