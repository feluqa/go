package commands

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type releaseCheckRecipe struct{}
type publishRecipe struct{}

func (releaseCheckRecipe) Signature() string { return "recipe:release-check" }
func (releaseCheckRecipe) Description() string {
	return "Run Go, frontend, security, bundle, SDK, and release timeline checks."
}

func (publishRecipe) Signature() string { return "recipe:publish {--dry-run}" }
func (publishRecipe) Description() string {
	return "Run the full release check, build the latest timeline, then publish @feluqa/frontend."
}

func (releaseCheckRecipe) Handle(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if hasHelp(args) {
		return writeReleaseHelp(stderr, releaseCheckRecipe{}.Signature(), releaseCheckRecipe{}.Description(), false)
	}
	if len(args) != 0 {
		return fmt.Errorf("recipe:release-check takes no arguments")
	}
	return runReleaseCheck(ctx, stdout, stderr, false)
}

func (publishRecipe) Handle(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("recipe:publish", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dryRun := flags.Bool("dry-run", false, "run every check and package dry-run without publishing")
	flags.Usage = func() { _ = writeReleaseHelp(stderr, publishRecipe{}.Signature(), publishRecipe{}.Description(), true) }
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("recipe:publish received unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}
	if err := runReleaseCheck(ctx, stdout, stderr, true); err != nil {
		return err
	}
	if *dryRun {
		fmt.Fprintf(stdout, "\n%s Dry run passed. Latest timeline: .feluqa/timeline.json\n", paint(os.Stdout, "\x1b[32m", "[DONE]"))
		fmt.Fprintln(stdout, "Publishing was skipped. Re-run without --dry-run to publish @feluqa/frontend.")
		return nil
	}
	steps := []workflowStep{
		{label: "Verify npm publishing login", command: "npm", args: []string{"whoami"}},
		{label: "Publish the shared frontend package", command: "npm", args: []string{"--prefix", "frontend", "publish", "--access", "public"}},
	}
	return executeWorkflowAt(ctx, stdout, stderr, steps, releaseCheckStepCount(true), releaseCheckStepCount(true)+len(steps))
}

type workflowStep struct {
	label   string
	command string
	args    []string
	env     []string
	run     func() error
}

func runReleaseCheck(ctx context.Context, stdout, stderr io.Writer, includePackageDryRun bool) error {
	repoRoot, err := os.Getwd()
	if err != nil {
		return err
	}
	frontendBuildDir, err := os.MkdirTemp("", "feluqa-frontend-build-")
	if err != nil {
		return fmt.Errorf("create scratch frontend build directory: %w", err)
	}
	defer os.RemoveAll(frontendBuildDir)

	steps := []workflowStep{
		{label: "Check the pinned Node and npm toolchain", command: "node --version && npm --version", run: func() error {
			return validateNodeToolchain(filepath.Join(repoRoot, "frontend", "package.json"), stdout)
		}},
		{label: "Sync the published frontend version", command: "make", args: []string{"sync"}},
		{label: "Run the strict frontend security audit", command: "make", args: []string{"security"}},
		{label: "Compile all Go packages", command: "go", args: []string{"build", "./..."}},
		{label: "Vet all Go packages", command: "go", args: []string{"vet", "./..."}},
		{label: "Run all Go tests", command: "go", args: []string{"test", "./..."}},
		{label: "Typecheck the frontend", command: "npm", args: []string{"--prefix", "frontend", "run", "typecheck"}},
		{label: "Run frontend smoke checks", command: "npm", args: []string{"--prefix", "frontend", "run", "test:smoke"}},
		{label: "Verify frontend renderer coverage", command: "npm", args: []string{"--prefix", "frontend", "run", "test:renderers"}},
		{label: "Build the frontend bundle in a scratch directory", command: "npm", args: []string{"--prefix", "frontend", "run", "build"}, env: []string{"FELUQA_OUT_DIR=" + frontendBuildDir}},
		{label: "Verify the checked-in panel bundle is unchanged", command: "git", args: []string{"diff", "--exit-code", "--", "panel/dist"}},
		{label: "Verify generated SDK extensions", command: "go", args: []string{"run", "./sdk/cmd/feluqa-gen", "-dir", ".", "-output", "zz_feluqa_extensions_gen.go", "-check"}},
		{label: "Build manifests and the timeline from release notes", command: "feluqa-tools.sh manifest:build", run: func() error {
			return (manifestBuild{}).Handle(ctx, nil, stdout, stderr)
		}},
	}
	if includePackageDryRun {
		steps = append(steps, workflowStep{label: "Build and inspect the npm publish tarball", command: "npm", args: []string{"--prefix", "frontend", "pack", "--dry-run"}})
	}
	total := releaseCheckStepCount(includePackageDryRun)
	if err := executeWorkflowAt(ctx, stdout, stderr, steps, 0, total); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "\n%s Latest release timeline generated at .feluqa/timeline.json\n", paint(os.Stdout, "\x1b[32m", "[OK]"))
	return nil
}

func executeWorkflowAt(ctx context.Context, stdout, stderr io.Writer, steps []workflowStep, offset, total int) error {
	for i, step := range steps {
		fmt.Fprintf(stdout, "\n%s %s\n", stepLabel(offset+i+1, total), step.label)
		fmt.Fprintf(stdout, "  $ %s", step.command)
		for _, arg := range step.args {
			fmt.Fprintf(stdout, " %s", arg)
		}
		fmt.Fprintln(stdout)
		var err error
		if step.run != nil {
			err = step.run()
		} else {
			command := exec.CommandContext(ctx, step.command, step.args...)
			command.Stdout, command.Stderr = stdout, stderr
			command.Stdin = os.Stdin
			command.Env = withEnvironment(os.Environ(), step.env)
			err = command.Run()
		}
		if err != nil {
			return fmt.Errorf("release step %q failed: %w", step.label, err)
		}
		fmt.Fprintf(stdout, "  %s %s\n", paint(os.Stdout, "\x1b[32m", "[OK]"), step.label)
	}
	return nil
}

func releaseCheckStepCount(includePackageDryRun bool) int {
	count := 13
	if includePackageDryRun {
		count++
	}
	return count
}

func withEnvironment(base, overrides []string) []string {
	result := append([]string(nil), base...)
	for _, override := range overrides {
		key, _, _ := strings.Cut(override, "=")
		prefix := key + "="
		filtered := result[:0]
		for _, value := range result {
			if !strings.HasPrefix(value, prefix) {
				filtered = append(filtered, value)
			}
		}
		result = append(filtered, override)
	}
	return result
}

func validateNodeToolchain(packagePath string, stdout io.Writer) error {
	var frontendPackage struct {
		PackageManager string `json:"packageManager"`
	}
	data, err := os.ReadFile(packagePath)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &frontendPackage); err != nil {
		return err
	}
	nodeExpected, err := os.ReadFile(".nvmrc")
	if err != nil {
		return err
	}
	nodeVersion, err := commandOutput("node", "--version")
	if err != nil {
		return fmt.Errorf("Node.js is required: %w", err)
	}
	npmVersion, err := commandOutput("npm", "--version")
	if err != nil {
		return fmt.Errorf("npm is required: %w", err)
	}
	expectedNode := strings.TrimSpace(string(nodeExpected))
	expectedNPM := strings.TrimPrefix(frontendPackage.PackageManager, "npm@")
	actualNode := strings.TrimPrefix(strings.TrimSpace(nodeVersion), "v")
	actualNPM := strings.TrimSpace(npmVersion)
	if actualNode != expectedNode || actualNPM != expectedNPM {
		return fmt.Errorf("toolchain mismatch: expected Node.js %s and npm %s, found Node.js %s and npm %s", expectedNode, expectedNPM, actualNode, actualNPM)
	}
	fmt.Fprintf(stdout, "  Node.js %s, npm %s\n", actualNode, actualNPM)
	return nil
}

func commandOutput(name string, args ...string) (string, error) {
	output, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(output)))
	}
	return string(output), nil
}

func writeReleaseHelp(w io.Writer, signature, description string, dryRun bool) error {
	if _, err := fmt.Fprintf(w, "Usage: ./feluqa-tools.sh %s\n\n%s\n\nThe recipe verifies Go and frontend code, runs the strict security audit, builds the frontend into a scratch directory, checks SDK output, and regenerates the release timeline.\n", signature, description); err != nil {
		return err
	}
	if dryRun {
		_, err := fmt.Fprintln(w, "\nOptions:\n  --dry-run  Run all checks and inspect the npm package without publishing.")
		return err
	}
	return nil
}
