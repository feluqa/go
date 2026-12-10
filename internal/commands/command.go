package commands

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sort"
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
	sort.Slice(commands, func(i, j int) bool { return commandName(commands[i]) < commandName(commands[j]) })
	return commands
}

// Run dispatches one command or prints the registry-backed command list.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "list" || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		return WriteUsage(stdout)
	}
	for _, command := range Registered() {
		if args[0] == commandName(command) {
			return command.Handle(ctx, args[1:], stdout, stderr)
		}
	}
	var usage bytes.Buffer
	_ = WriteUsage(&usage)
	return fmt.Errorf("unknown command %q\n\n%s", args[0], usage.String())
}

// WriteUsage renders available commands from the same registry used to dispatch.
func WriteUsage(w io.Writer) error {
	if _, err := fmt.Fprintln(w, "Usage: feluqa-tools <command> [options]\n\nAvailable commands:"); err != nil {
		return err
	}
	for _, command := range Registered() {
		if _, err := fmt.Fprintf(w, "  %-58s %s\n", command.Signature(), command.Description()); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, "\nRun feluqa-tools <command> --help for command options.")
	return err
}

func commandName(command Command) string { return strings.Fields(command.Signature())[0] }
