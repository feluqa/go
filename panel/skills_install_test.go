package panel_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	panelpkg "go.feluqa.numerimondes.com/panel"
)

type skilledPackage struct{ skills fs.FS }

func (skilledPackage) ExtendPanel(*panelpkg.Panel) error { return nil }
func (p skilledPackage) Skills() fs.FS                   { return p.skills }

func skillsClient(t *testing.T, skills fstest.MapFS) *laraveltest.Client {
	t.Helper()
	panel := &panelpkg.Panel{Prefix: "/panel", Packages: []panelpkg.Package{skilledPackage{skills}}}

	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{panelpkg.New(panel)}})
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}

	return string(body)
}

// skills:install writes the panel's skills and every panel package's into
// .agents/skills, keeps them current on a rerun, leaves the app's own skills
// alone and removes the ones no package ships any more.
func TestSkillsInstallWritesAndUpdatesPackageSkills(t *testing.T) {
	dir := t.TempDir()
	shop := fstest.MapFS{
		"shop-go/SKILL.md":               {Data: []byte("v1")},
		"shop-go/scripts/source-path.sh": {Data: []byte("#!/bin/sh\n")},
	}
	client := skillsClient(t, shop)

	client.CommandArgs([]string{"skills:install", "--check", "--dir", dir}).AssertFailed().AssertErrorOutputContains("shop-go")
	client.CommandArgs([]string{"skills:install", "--dir", dir}).AssertSuccessful()
	if got := readFile(t, filepath.Join(dir, "shop-go", "SKILL.md")); got != "v1" {
		t.Fatalf("shop-go/SKILL.md = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "feluqa-panel", "SKILL.md")); err != nil {
		t.Fatalf("the panel's own skill is missing: %v", err)
	}
	client.CommandArgs([]string{"skills:install", "--check", "--dir", dir}).AssertSuccessful()

	// Scripts are executable, and one that lost the bit is out of date
	// (Windows has no executable bit).
	if runtime.GOOS != "windows" {
		script := filepath.Join(dir, "shop-go", "scripts", "source-path.sh")
		if info, err := os.Stat(script); err != nil || info.Mode()&0o100 == 0 {
			t.Fatalf("the script is not executable: %v %v", info, err)
		}
		if err := os.Chmod(script, 0o644); err != nil {
			t.Fatal(err)
		}
		client.CommandArgs([]string{"skills:install", "--check", "--dir", dir}).AssertFailed()
		client.CommandArgs([]string{"skills:install", "--dir", dir}).AssertSuccessful()
	}

	// A local edit counts as out of date and the next run replaces it.
	if err := os.WriteFile(filepath.Join(dir, "shop-go", "SKILL.md"), []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}
	client.CommandArgs([]string{"skills:install", "--check", "--dir", dir}).AssertFailed()
	client.CommandArgs([]string{"skills:install", "--dir", dir}).AssertSuccessful()
	if got := readFile(t, filepath.Join(dir, "shop-go", "SKILL.md")); got != "v1" {
		t.Fatalf("shop-go/SKILL.md after the update = %q", got)
	}

	// The app's own skill of the same name is never touched.
	own := t.TempDir()
	if err := os.MkdirAll(filepath.Join(own, "shop-go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(own, "shop-go", "SKILL.md"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	client.CommandArgs([]string{"skills:install", "--dir", own}).AssertSuccessful().AssertErrorOutputContains("own skill")
	if got := readFile(t, filepath.Join(own, "shop-go", "SKILL.md")); got != "mine" {
		t.Fatalf("the app's own skill was changed to %q", got)
	}

	// A package that no longer ships a skill: the installed copy goes away.
	skillsClient(t, fstest.MapFS{}).CommandArgs([]string{"skills:install", "--dir", dir}).AssertSuccessful()
	if _, err := os.Stat(filepath.Join(dir, "shop-go")); !os.IsNotExist(err) {
		t.Fatalf("shop-go is still installed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "feluqa-panel")); err != nil {
		t.Fatalf("feluqa-panel went away: %v", err)
	}
}

type otherSkilledPackage struct{ skilledPackage }

// One package on two panels ships its skills once; one skill name with
// different contents stops the command instead of one silently winning.
func TestSkillsInstallRefusesOneNameFromTwoPackages(t *testing.T) {
	shop := skilledPackage{fstest.MapFS{"shop-go/SKILL.md": {Data: []byte("v1")}}}
	twice := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{panelpkg.New(
		&panelpkg.Panel{ID: "a", Prefix: "/a", Packages: []panelpkg.Package{shop}},
		&panelpkg.Panel{ID: "b", Prefix: "/b", Packages: []panelpkg.Package{shop}},
	)}})
	twice.CommandArgs([]string{"skills:install", "--dir", t.TempDir()}).AssertSuccessful()

	// Two values of one package type with different contents clash too.
	other := skilledPackage{fstest.MapFS{"shop-go/SKILL.md": {Data: []byte("v2")}}}
	sameType := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{panelpkg.New(
		&panelpkg.Panel{Prefix: "/panel", Packages: []panelpkg.Package{shop, other}},
	)}})
	sameType.CommandArgs([]string{"skills:install", "--dir", t.TempDir()}).AssertFailed().AssertErrorOutputContains("rename one")

	clash := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{panelpkg.New(
		&panelpkg.Panel{Prefix: "/panel", Packages: []panelpkg.Package{shop, otherSkilledPackage{other}}},
	)}})
	clash.CommandArgs([]string{"skills:install", "--dir", t.TempDir()}).AssertFailed().AssertErrorOutputContains("rename one")
}
