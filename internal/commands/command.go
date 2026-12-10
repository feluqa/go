package commands

import (
	"bytes"
	"context"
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
	return []Command{architectureScan{}, manifestBuild{}, verifyRecipe{}, releaseCheckRecipe{}, publishRecipe{}}
}

// Run dispatches one command or prints the registry-backed command list.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "list" || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		return WriteUsage(stdout)
	}
	for _, command := range Registered() {
		if args[0] == commandName(command) {
			if !hasHelp(args[1:]) {
				fmt.Fprintf(stderr, "%s  %s\n", paint(os.Stdout, "\x1b[34;1m", "[FELUQA]"), paint(os.Stdout, "\x1b[2m", commandName(command)))
			}
			err := command.Handle(ctx, args[1:], stdout, stderr)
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
		if strings.HasPrefix(commandName(command), "recipe:") {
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
	_, err := fmt.Fprintln(w, "\nRun './feluqa-tools.sh <command> --help' for options.")
	return err
}

func commandName(command Command) string { return strings.Fields(command.Signature())[0] }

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
