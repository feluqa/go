package admin

import (
	"bytes"
	"context"
	"errors"
	goflag "flag"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"go.laravel.com/console"

	"go.feluqa.numerimondes.com/panels/skills"
)

// SkillsPackage is a [Package] that ships agent skills: Skills returns a file
// system with one folder per skill, each holding a SKILL.md. The skills:install
// command writes them, with the admin's own skills, into the app's
// .agents/skills/. Embed the folders with //go:embed so the skills always
// match the version of the package the app builds with.
type SkillsPackage interface {
	Package
	Skills() fs.FS
}

// skillMarker marks a skill folder skills:install wrote. A folder without it is
// the app's own skill: the command never changes or removes it.
const skillMarker = ".installed-by-skills-install"

const skillMarkerText = "Written by skills:install from the Go packages the app uses.\n" +
	"Rerun it after an upgrade; edits here are replaced.\n"

type skillSource struct {
	name string
	from fs.FS
}

// packageSkills are the admin's skills, then each panel package's, by folder
// name. The same skill shipped twice (one package on two panels) counts once;
// one name with different contents is an error.
func (a *Admin) packageSkills() ([]skillSource, error) {
	var out []skillSource
	type owned struct {
		by    string
		files map[string][]byte
	}
	owner := map[string]owned{}
	add := func(by string, fsys fs.FS) error {
		entries, err := fs.ReadDir(fsys, ".")
		if err != nil {
			return fmt.Errorf("skills of %s: %w", by, err)
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if _, err := fs.Stat(fsys, e.Name()+"/SKILL.md"); err != nil {
				return fmt.Errorf("skill %q of %s has no SKILL.md", e.Name(), by)
			}
			sub, _ := fs.Sub(fsys, e.Name())
			files, err := skillFiles(sub)
			if err != nil {
				return fmt.Errorf("skill %q of %s: %w", e.Name(), by, err)
			}
			if first, ok := owner[e.Name()]; ok {
				if !maps.EqualFunc(first.files, files, bytes.Equal) {
					return fmt.Errorf("skill %q comes from both %s and %s; rename one", e.Name(), first.by, by)
				}

				continue
			}
			owner[e.Name()] = owned{by: by, files: files}
			out = append(out, skillSource{name: e.Name(), from: sub})
		}

		return nil
	}
	if err := add("the admin", skills.FS); err != nil {
		return nil, err
	}
	for _, p := range a.panels {
		for _, pkg := range p.Packages {
			if sp, ok := pkg.(SkillsPackage); ok {
				if err := add(fmt.Sprintf("%T", pkg), sp.Skills()); err != nil {
					return nil, err
				}
			}
		}
	}

	return out, nil
}

type skillsInstallCommand struct {
	admin *Admin
	dir   string
	check bool
}

func (*skillsInstallCommand) Name() string { return "skills:install" }

func (*skillsInstallCommand) Description() string {
	return "Write or update the agent skills of the admin and its panel packages in .agents/skills"
}

func (c *skillsInstallCommand) Flags(flags *goflag.FlagSet) {
	flags.StringVar(&c.dir, "dir", filepath.Join(".agents", "skills"), "The skills `folder`, relative to the working directory")
	flags.BoolVar(&c.check, "check", false, "Write nothing; fail when a skill is missing or out of date (for CI)")
}

func (c *skillsInstallCommand) Run(_ context.Context, out *console.Console) error {
	sources, err := c.admin.packageSkills()
	if err != nil {
		return err
	}
	var stale []string
	names := map[string]bool{}
	for _, s := range sources {
		names[s.name] = true
		target := filepath.Join(c.dir, s.name)
		state, err := skillState(target, s.from)
		if err != nil {
			return err
		}
		switch {
		case state == skillOwn:
			out.Warnf("%s is the app's own skill (no %s): left as it is.", target, skillMarker)
		case state == skillCurrent:
			out.Verbosef("%s is up to date.", target)
		case c.check:
			stale = append(stale, s.name)
		default:
			if err := writeSkill(target, s.from); err != nil {
				return err
			}
			out.Stepf("%s %s", map[skillStatus]string{skillMissing: "Installed", skillOutdated: "Updated"}[state], target)
		}
	}
	removed, err := staleManagedSkills(c.dir, names)
	if err != nil {
		return err
	}
	for _, name := range removed {
		if c.check {
			stale = append(stale, name)

			continue
		}
		if err := os.RemoveAll(filepath.Join(c.dir, name)); err != nil {
			return err
		}
		out.Stepf("Removed %s: no installed package ships it any more.", filepath.Join(c.dir, name))
	}
	if len(stale) > 0 {
		slices.Sort(stale)

		return fmt.Errorf("skills out of date in %s: %s; run skills:install", c.dir, strings.Join(stale, ", "))
	}
	if c.check {
		out.Success("Skills are up to date.")
	}

	return nil
}

type skillStatus int

const (
	skillMissing skillStatus = iota
	skillOutdated
	skillCurrent
	skillOwn
)

// skillState compares the folder at target with the packaged skill: every
// packaged file present with the same bytes, scripts executable, and no other
// file but the marker. Windows has no executable bit, so modes count only
// elsewhere.
func skillState(target string, from fs.FS) (skillStatus, error) {
	if _, err := os.Stat(target); errors.Is(err, fs.ErrNotExist) {
		return skillMissing, nil
	} else if err != nil {
		return 0, err
	}
	if _, err := os.Stat(filepath.Join(target, skillMarker)); err != nil {
		return skillOwn, nil
	}
	want, err := skillFiles(from)
	if err != nil {
		return 0, err
	}
	have := 0
	err = filepath.WalkDir(target, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(target, p)
		rel = filepath.ToSlash(rel)
		if rel == skillMarker {
			return nil
		}
		body, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if w, ok := want[rel]; !ok || !bytes.Equal(w, body) {
			return errSkillDiffers
		}
		if path.Ext(rel) == ".sh" && runtime.GOOS != "windows" {
			if info, err := d.Info(); err != nil || info.Mode()&0o100 == 0 {
				return errSkillDiffers
			}
		}
		have++

		return nil
	})
	if errors.Is(err, errSkillDiffers) || (err == nil && have != len(want)) {
		return skillOutdated, nil
	}
	if err != nil {
		return 0, err
	}

	return skillCurrent, nil
}

var errSkillDiffers = errors.New("skill differs")

// skillFiles are the skill's files by slash path.
func skillFiles(from fs.FS) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(from, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[p], err = fs.ReadFile(from, p)

		return err
	})

	return files, err
}

// writeSkill replaces the folder at target with the packaged skill. The marker
// goes in first, so a write that fails halfway leaves a folder the next run
// still owns and repairs. Scripts (*.sh) are executable, as the skill runs
// them directly.
func writeSkill(target string, from fs.FS) error {
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(target, skillMarker), []byte(skillMarkerText), 0o644); err != nil {
		return err
	}

	return fs.WalkDir(from, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(target, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		body, err := fs.ReadFile(from, p)
		if err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if path.Ext(p) == ".sh" {
			mode = 0o755
		}

		return os.WriteFile(dst, body, mode)
	})
}

// staleManagedSkills are the marked folders in dir that no package ships.
func staleManagedSkills(dir string, shipped map[string]bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() || shipped[e.Name()] {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, e.Name(), skillMarker)); err == nil {
			out = append(out, e.Name())
		}
	}

	return out, nil
}
