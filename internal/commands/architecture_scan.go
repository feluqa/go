package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"go.feluqa.numerimondes.com/internal/commands/architecture"
)

type architectureScan struct{}

func (architectureScan) Signature() string {
	return "architecture:scan {--root=.} {--format=text|json}"
}
func (architectureScan) Description() string {
	return "Scan package coupling, module use, and exported API candidates."
}

func (architectureScan) Handle(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("architecture:scan", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "module root to scan")
	format := flags.String("format", "text", "output format: text or json")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "Usage: ./feluqa-tools.sh %s\n\n%s\n\nOptions:\n", architectureScan{}.Signature(), architectureScan{}.Description())
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil && !errors.Is(err, flag.ErrHelp) {
		return err
	} else if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	absolute, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	report, err := architecture.Scan(ctx, absolute)
	if err != nil {
		return err
	}
	switch *format {
	case "text":
		return architecture.WriteText(stdout, report)
	case "json":
		return architecture.WriteJSON(stdout, report)
	default:
		return fmt.Errorf("unknown output format %q (expected text or json)", *format)
	}
}
