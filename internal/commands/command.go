package commands

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Command is one registered maintenance command, following Laravel's
// signature, description, and handler shape.
type Command interface {
	Signature() string
	Description() string
	Handle(context.Context, []string, io.Writer, io.Writer) error
}

// Registered returns the command registry in stable display order.
func Registered() []Command {
	commands := []Command{architectureScan{}, manifestBuild{}}
	commands = append(commands, atomicCommands()...)
	commands = append(commands, recipes()...)
	return commands
}

// Run dispatches one command or prints the registry-backed command list.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "list" || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		return WriteUsage(stdout)
	}
	if args[0] == "recipe" || args[0] == "recipes" {
		if len(args) == 1 || args[1] == "list" || args[1] == "help" || args[1] == "--help" || args[1] == "-h" {
			return WriteRecipes(stdout)
		}
		name := args[1]
		for _, command := range Registered() {
			if _, ok := command.(recipeMarker); ok && commandName(command) == name {
				fmt.Fprintf(stderr, "%s  %s\n", paint(os.Stdout, "\x1b[34;1m", "[FELUQA]"), paint(os.Stdout, "\x1b[2m", name))
				return command.Handle(ctx, args[2:], stdout, stderr)
			}
		}
		var recipes bytes.Buffer
		_ = WriteRecipes(&recipes)
		return fmt.Errorf("unknown recipe %q\n\n%s", name, recipes.String())
	}
	for _, command := range Registered() {
		if args[0] == commandName(command) {
			if !hasHelp(args[1:]) {
				fmt.Fprintf(stderr, "%s  %s\n", paint(os.Stdout, "\x1b[34;1m", "[FELUQA]"), paint(os.Stdout, "\x1b[2m", commandName(command)))
			}
			err := command.Handle(ctx, args[1:], stdout, stderr)
			if err == nil && !hasHelp(args[1:]) {
				if _, ok := command.(interface{ processMarker() }); ok {
					fmt.Fprintf(stdout, "%s %s complete\n", paint(os.Stdout, "\x1b[32m", "[OK]"), commandName(command))
				}
			}
			return err
		}
	}
	var usage bytes.Buffer
	_ = WriteUsage(&usage)
	return fmt.Errorf("unknown command %q\n\n%s", args[0], usage.String())
}

// WriteUsage renders available commands from the same registry used to dispatch.
func WriteUsage(w io.Writer) error {
	if _, err := fmt.Fprintf(w, "%s\n%s\n\nUsage: ./feluqa-tools.sh <command> [options]\n\n", paint(os.Stdout, "\x1b[34;1m", "FELUQA TOOLS"), paint(os.Stdout, "\x1b[2m", "Repository workflows, composed as Go recipes.")); err != nil {
		return err
	}
	lastGroup := ""
	for _, command := range Registered() {
		title := "COMMANDS"
		mark := "\x1b[36m"
		if _, ok := command.(recipeMarker); ok {
			title, mark = "RECIPES", "\x1b[35m"
		}
		if title != lastGroup {
			if _, err := fmt.Fprintln(w, paint(os.Stdout, "\x1b[1m", title)); err != nil {
				return err
			}
			lastGroup = title
		}
		if _, err := fmt.Fprintf(w, "  %-20s %s\n", paint(os.Stdout, mark, commandName(command)), command.Description()); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, "\nRun './feluqa-tools.sh <command> --help' for options, or './feluqa-tools.sh recipe' to list recipes.")
	return err
}

// WriteRecipes lists only registered recipes, preserving the shared registry as source of truth.
func WriteRecipes(w io.Writer) error {
	if _, err := fmt.Fprintf(w, "%s\n\nUsage: ./feluqa-tools.sh recipe <name> [options]\n\n%s\n", paint(os.Stdout, "\x1b[35;1m", "RECIPES"), paint(os.Stdout, "\x1b[2m", "Composed workflows for the moments you need them.")); err != nil {
		return err
	}
	for _, command := range Registered() {
		recipe, ok := command.(recipeMarker)
		if !ok {
			continue
		}
		if _, err := fmt.Fprintf(w, "  %-22s %s\n", paint(os.Stdout, "\x1b[35m", commandName(command)), recipe.Summary()); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, "\nRun './feluqa-tools.sh recipe <name> --help' for steps and options.")
	return err
}

func commandName(command Command) string { return strings.Fields(command.Signature())[0] }

type recipeMarker interface {
	Command
	Summary() string
	recipeMarker()
}

func hasHelp(args []string) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}

func paint(file *os.File, color, value string) string {
	if !isTerminal(file) || os.Getenv("NO_COLOR") != "" || os.Getenv("CLICOLOR") == "0" {
		return value
	}
	return color + value + "\x1b[0m"
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// WriteError renders actionable toolchain mismatches as a compact terminal block.
func WriteError(w io.Writer, err error) {
	var mismatch *toolchainMismatchError
	if !errors.As(err, &mismatch) {
		fmt.Fprintln(w, "feluqa-tools:", err)
		return
	}
	fmt.Fprintf(w, "  %s %s\n", paint(os.Stderr, "\x1b[31;1m", "[ERROR]"), "Toolchain does not match project pins")
	if mismatch.nodeMismatch {
		fmt.Fprintf(w, "    Node.js: required %s, active %s\n", mismatch.nodeRequired, mismatch.nodeActive)
	}
	if mismatch.npmMismatch {
		fmt.Fprintf(w, "    npm: required %s, active %s\n", mismatch.npmRequired, mismatch.npmActive)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "    Fix:")
	for _, step := range mismatch.installSteps {
		trimmed := strings.TrimSpace(step)
		if strings.HasPrefix(trimmed, "fnm ") || strings.HasPrefix(trimmed, "nvm ") || strings.HasPrefix(trimmed, "npm ") || strings.HasPrefix(trimmed, "export PATH=") {
			step = strings.Replace(step, trimmed, paint(os.Stderr, "\x1b[36m", trimmed), 1)
		}
		fmt.Fprintf(w, "    %s\n", step)
	}
	fmt.Fprintln(w, "    Then rerun:")
	fmt.Fprintf(w, "    %s\n", paint(os.Stderr, "\x1b[36m", "./feluqa-tools.sh recipe release:check"))
}
