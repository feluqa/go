package media

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.feluqa.numerimondes.com/media/images"
	"go.feluqa.numerimondes.com/media/library"
	"go.laravel.com/storage"
)

// Regenerate builds missing image variants from originals. It limits work to
// the named profiles; force rebuilds existing variants and removes stale files
// after metadata is persisted. SVGs and unavailable or undecodable originals
// are skipped. Failures are collected per row so one bad file does not stop the
// batch.
func Regenerate(ctx context.Context, config *Config, converter images.Converter, only []string, force bool) (images.RegenerateResult, error) {
	if config == nil {
		return images.RegenerateResult{}, errors.New("media: config is required")
	}
	profiles, err := config.SelectProfiles(only)
	if err != nil {
		return images.RegenerateResult{}, err
	}
	result := images.RegenerateResult{}
	var after int64
	for {
		rows, err := library.MediaRows().Where("mime", "like", "image/%").WhereNe("mime", "image/svg+xml").
			Where("id", ">", after).OrderBy("id").Limit(100).Get[library.Row](ctx)
		if err != nil {
			return result, err
		}
		if len(rows) == 0 {
			return result, nil
		}
		for _, row := range rows {
			after = row.ID
			written, err := regenerateRow(ctx, row, profiles, force, converter)
			if err != nil {
				result.Failed = append(result.Failed, fmt.Errorf("media #%d (%s): %w", row.ID, row.Path, err))
				continue
			}
			if written > 0 {
				result.Media++
				result.Variants += written
			}
		}
	}
}

func regenerateRow(ctx context.Context, row library.Row, profiles []images.Profile, force bool, converter images.Converter) (int, error) {
	existing := row.Variants()
	wanted := images.ProfilesToRegenerate(existing, profiles, force)
	if len(wanted) == 0 {
		return 0, nil
	}
	disk, err := mediaDisk(row.Disk)
	if err != nil {
		return 0, err
	}
	data, err := disk.Get(ctx, row.Path)
	if err != nil {
		return 0, nil
	}
	image := images.DecodeImage(data)
	if image == nil {
		return 0, nil
	}
	written, err := images.WriteVariants(ctx, disk, image, row.Path, wanted, converter)
	if err != nil {
		return 0, err
	}
	updated, stale := images.MergeRegeneratedVariants(existing, written, wanted)
	text, err := library.JSONText(updated)
	if err == nil {
		_, err = library.MediaQuery().WhereEq("id", row.ID).Update(ctx, map[string]any{"sizes": text, "updated_at": time.Now().UTC()})
	}
	if err != nil {
		images.DeleteFiles(ctx, disk, images.UnreferencedVariantPaths(existing, written))
		return 0, err
	}
	images.DeleteFiles(ctx, disk, stale)
	return len(written), nil
}

func mediaDisk(name string) (disk *storage.Disk, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("media: disk %q: %v", name, recovered)
		}
	}()
	return storage.Use(name), nil
}
