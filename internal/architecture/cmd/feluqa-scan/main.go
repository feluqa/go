package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"go.feluqa.numerimondes.com/internal/architecture"
)

func main() {
	root := flag.String("root", ".", "module root to scan")
	format := flag.String("format", "text", "output format: text or json")
	flag.Parse()
	absRoot, err := filepath.Abs(*root)
	if err != nil {
		fail(err)
	}
	report, err := architecture.Scan(context.Background(), absRoot)
	if err != nil {
		fail(err)
	}
	switch *format {
	case "text":
		err = architecture.WriteText(os.Stdout, report)
	case "json":
		err = architecture.WriteJSON(os.Stdout, report)
	default:
		fail(fmt.Errorf("unknown output format %q (expected text or json)", *format))
	}
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "feluqa-scan:", err)
	os.Exit(1)
}
