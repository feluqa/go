package sdk

import (
	"context"
	"testing"

	"go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/laraveltest"
)

type testExtension string

func (e testExtension) ID() string { return string(e) }
func (e testExtension) Register(app *laravel.Registrar) error {
	app.Commands(extensionProbe{name: string(e) + ":probe"})
	return nil
}

type extensionProbe struct{ name string }

func (c extensionProbe) Name() string      { return c.name }
func (extensionProbe) Description() string { return "Test extension lifecycle registration." }
func (extensionProbe) Run(_ context.Context, output *console.Console) error {
	output.Success("Extension command ran.")
	return nil
}

func TestRegisterRejectsEmptyAndDuplicateIDs(t *testing.T) {
	if err := Register(testExtension("")); err == nil {
		t.Fatal("Register accepted an empty ID")
	}
	id := "sdk-extension-test"
	if err := Register(testExtension(id)); err != nil {
		t.Fatal(err)
	}
	if err := Register(testExtension(id)); err == nil {
		t.Fatal("Register accepted a duplicate ID")
	}
	got := Extensions()
	if len(got) == 0 || got[len(got)-1].ID() != id {
		t.Fatalf("Extensions() did not return registered extension: %#v", got)
	}
}

func TestRegisteredExtensionContributesAHostCommand(t *testing.T) {
	extension := testExtension("sdk-lifecycle-command-test")
	if err := Register(extension); err != nil {
		t.Fatal(err)
	}
	packages := make([]laravel.Package, 0)
	for _, registered := range Extensions() {
		packages = append(packages, registered)
	}
	client := laraveltest.New(t, laravel.Options{Packages: packages})
	client.Command(extension.ID() + ":probe").AssertSuccessful().AssertErrorOutputContains("Extension command ran.")
}
