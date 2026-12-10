package images

import (
	"maps"
)

// RegenerateResult counts the media and variants regenerated. Failed rows are
// reported individually so one unavailable original does not stop the batch.
type RegenerateResult struct {
	Media, Variants int
	Failed          []error
}

// ProfilesToRegenerate selects profiles that need work for a row. Existing
// variants are skipped unless force is true.
func ProfilesToRegenerate(existing map[string]Variant, profiles []Profile, force bool) []Profile {
	wanted := make([]Profile, 0, len(profiles))
	for _, profile := range profiles {
		_, has := existing[profile.Name]
		if !has || force {
			wanted = append(wanted, profile)
		}
	}
	return wanted
}

// MergeRegeneratedVariants replaces the selected profiles with variants that
// were successfully written and returns superseded paths that can be removed after
// persistence succeeds.
func MergeRegeneratedVariants(existing, written map[string]Variant, profiles []Profile) (map[string]Variant, []string) {
	updated := maps.Clone(existing)
	stale := []string{}
	for _, profile := range profiles {
		old, had := existing[profile.Name]
		fresh, made := written[profile.Name]
		if had && (!made || fresh.Path != old.Path) {
			stale = append(stale, old.Path)
		}
		delete(updated, profile.Name)
	}
	maps.Copy(updated, written)
	return updated, stale
}

// UnreferencedVariantPaths returns newly written paths that are not named by
// the existing row, for cleanup after a failed metadata update.
func UnreferencedVariantPaths(existing, written map[string]Variant) []string {
	kept := map[string]struct{}{}
	for _, variant := range existing {
		kept[variant.Path] = struct{}{}
	}
	paths := []string{}
	for _, variant := range written {
		if _, ok := kept[variant.Path]; !ok {
			paths = append(paths, variant.Path)
		}
	}
	return paths
}
