package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

type recipeCommand struct {
	name        string
	description string
	summary     string
	steps       []string
	dryRun      bool
}

func recipes() []Command {
	return []Command{
		recipeCommand{
			name: "verify", description: "Run the complete Go build, vet, and test gate.",
			summary: "Go build, vet, and tests.", steps: []string{"go:build", "go:vet", "go:test"},
		},
		recipeCommand{
			name: "release:check", description: "Verify Go, frontend, security, SDK, and the latest release timeline.",
			summary: "Full Go, frontend, security, and timeline preflight.",
			steps: []string{
				"toolchain:check", "version:sync", "frontend:security",
				"go:build", "go:vet", "go:test",
				"frontend:typecheck", "frontend:smoke", "frontend:renderers",
				"bundle:build", "panel:bundle-check", "sdk:check", "manifest:build",
			},
		},
		recipeCommand{
			name: "release:publish", description: "Run release checks, inspect the npm package, and publish @feluqa/frontend.",
			summary: "Release check, npm package dry-run, login check, and publish.",
			steps:   []string{"release:check", "frontend:pack", "npm:whoami", "npm:publish"}, dryRun: true,
		},
	}
}

func (recipe recipeCommand) Signature() string {
	if recipe.dryRun {
		return recipe.name + " {--dry-run}"
	}
	return recipe.name
}

func (recipe recipeCommand) Description() string { return recipe.description }
func (recipe recipeCommand) Summary() string     { return recipe.summary }
func (recipe recipeCommand) recipeMarker()       {}

func (recipe recipeCommand) Handle(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if _, ok := ctx.Value(nodeToolchainKey{}).(*nodeToolchain); !ok {
		ctx = context.WithValue(ctx, nodeToolchainKey{}, &nodeToolchain{})
	}
	dryRun := false
	if recipe.dryRun {
		flags := flag.NewFlagSet(recipe.name, flag.ContinueOnError)
		flags.SetOutput(stderr)
		flags.BoolVar(&dryRun, "dry-run", false, "run all steps except npm publish")
		flags.Usage = func() { _ = writeRecipeHelp(stderr, recipe) }
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if flags.NArg() != 0 {
			return fmt.Errorf("unexpected arguments: %v", flags.Args())
		}
	} else if hasHelp(args) {
		return writeRecipeHelp(stderr, recipe)
	} else if len(args) != 0 {
		return fmt.Errorf("%s takes no arguments", recipe.name)
	}

	steps := recipe.steps
	if dryRun {
		steps = steps[:len(steps)-2]
	}
	for i, name := range steps {
		fmt.Fprintf(stdout, "\n%s Run %s\n", stepLabel(i+1, len(steps)), name)
		command, found := findCommand(name)
		if !found {
			return fmt.Errorf("recipe %s references unregistered command %q", recipe.name, name)
		}
		stepContext := ctx
		if name == "npm:publish" && recipe.name == "release:publish" {
			stepContext = context.WithValue(ctx, publishAuthorizationKey{}, true)
		}
		if err := command.Handle(stepContext, nil, stdout, stderr); err != nil {
			var mismatch *toolchainMismatchError
			if errors.As(err, &mismatch) {
				return err
			}
			return fmt.Errorf("recipe %s failed at %s: %w", recipe.name, name, err)
		}
		fmt.Fprintf(stdout, "  %s %s\n", paint(os.Stdout, "\x1b[32m", "[OK]"), name)
	}
	if dryRun {
		fmt.Fprintf(stdout, "\n%s Dry run complete; npm publish was skipped.\n", paint(os.Stdout, "\x1b[32m", "[DONE]"))
	} else {
		fmt.Fprintf(stdout, "\n%s Recipe complete: %s\n", paint(os.Stdout, "\x1b[32m", "[DONE]"), recipe.name)
	}
	return nil
}

func writeRecipeHelp(w io.Writer, recipe recipeCommand) error {
	if _, err := fmt.Fprintf(w, "Usage: ./feluqa-tools.sh recipe %s\n\n%s\n\nSteps:\n", recipe.Signature(), recipe.description); err != nil {
		return err
	}
	for i, name := range recipe.steps {
		if recipe.dryRun && name == "npm:publish" {
			fmt.Fprintf(w, "  %d. %s (skipped by --dry-run)\n", i+1, name)
			continue
		}
		if _, err := fmt.Fprintf(w, "  %d. %s\n", i+1, name); err != nil {
			return err
		}
	}
	return nil
}

func stepLabel(current, total int) string {
	return paint(os.Stdout, "\x1b[34;1m", fmt.Sprintf("[%d/%d]", current, total))
}

func findCommand(name string) (Command, bool) {
	for _, command := range Registered() {
		if commandName(command) == name {
			return command, true
		}
	}
	return nil, false
}
