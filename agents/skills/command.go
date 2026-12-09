package skills

import (
	"context"
	"flag"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

// NewInstallCommand returns the command that installs the skills supplied by load.
func NewInstallCommand(load func() ([]Source, error)) laravel.Command {
	return &installCommand{load: load}
}

type installCommand struct {
	load  func() ([]Source, error)
	dir   string
	check bool
}

func (*installCommand) Name() string { return "skills:install" }
func (*installCommand) Description() string {
	return "Write or update the agent skills shipped by the application packages"
}
func (c *installCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.dir, "dir", filepath.Join(".agents", "skills"), "The skills folder, relative to the working directory")
	flags.BoolVar(&c.check, "check", false, "Write nothing; fail when a skill is missing or out of date")
}
func (c *installCommand) Run(_ context.Context, out *console.Console) error {
	sources, err := c.load()
	if err != nil {
		return err
	}
	changes, err := Install(sources, c.dir, c.check)
	for _, change := range changes {
		target := filepath.Join(c.dir, change.Name)
		switch change.Status {
		case "own":
			out.Warnf("%s is the app's own skill: left as it is.", target)
		case "current":
			out.Verbosef("%s is up to date.", target)
		case "installed":
			out.Stepf("Installed %s", target)
		case "updated":
			out.Stepf("Updated %s", target)
		case "removed":
			out.Stepf("Removed %s: no installed package ships it any more.", target)
		}
	}
	if err != nil {
		return err
	}
	if c.check {
		out.Success("Skills are up to date.")
	}
	return nil
}
