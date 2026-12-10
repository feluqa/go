package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.feluqa.numerimondes.com/internal/commands/manifest"
)

type manifestBuild struct{}

func (manifestBuild) Signature() string {
	return "manifest:build {--root=.} {--out-dir=.feluqa} {--with-graph} {--published-timeline=}"
}
func (manifestBuild) Description() string {
	return "Build package, release, and architecture manifests."
}

func (manifestBuild) Handle(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("manifest:build", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "module root")
	out := flags.String("out-dir", envOr("OUT_DIR", ".feluqa"), "output directory")
	published := flags.String("published-timeline", os.Getenv("PUBLISHED_TIMELINE"), "published timeline used to reject release edits")
	graph := flags.Bool("with-graph", os.Getenv("WITH_GRAPH") == "1", "include the Go module graph")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "Usage: ./feluqa-tools.sh %s\n\n%s\n\nOptions:\n", manifestBuild{}.Signature(), manifestBuild{}.Description())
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
	if err := manifest.Build(ctx, manifest.Options{Root: absolute, OutputDir: *out, WithGraph: *graph, PublishedTimeline: *published, Output: io.Discard}); err != nil {
		return err
	}
	outputDir := filepath.Clean(*out)
	if !filepath.IsAbs(outputDir) {
		outputDir = filepath.Join(absolute, outputDir)
	}
	fmt.Fprintf(stdout, "%s Manifest ready: %s\n", paint(os.Stdout, "\x1b[32m", "[OK]"), outputDir)
	return nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
