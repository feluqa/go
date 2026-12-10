package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.feluqa.numerimondes.com/platform"
)

type atomicCommand struct {
	name        string
	description string
	program     string
	args        []string
	dir         string
	nodeTool    bool
	run         func(context.Context, io.Writer, io.Writer) error
}

type nodeToolchainKey struct{}
type publishAuthorizationKey struct{}

type toolchainMismatchError struct {
	nodeRequired string
	nodeActive   string
	npmRequired  string
	npmActive    string
	nodeMismatch bool
	npmMismatch  bool
	installSteps []string
}

func (err *toolchainMismatchError) Error() string {
	var changes []string
	if err.nodeMismatch {
		changes = append(changes, fmt.Sprintf("Node.js: required %s, active %s", err.nodeRequired, err.nodeActive))
	}
	if err.npmMismatch {
		changes = append(changes, fmt.Sprintf("npm: required %s, active %s", err.npmRequired, err.npmActive))
	}
	return strings.Join(changes, "; ")
}

type nodeToolchain struct {
	nodeVersion string
	npmVersion  string
	ready       bool
}

func atomicCommands() []Command {
	return []Command{
		atomicCommand{name: "toolchain:check", description: "Check Node.js and npm against the project pins.", run: checkNodeToolchain},
		atomicCommand{name: "version:sync", description: "Sync the frontend package version from feluqa.json.", program: "make", args: []string{"sync"}, nodeTool: true},
		atomicCommand{name: "frontend:security", description: "Run the strict npm advisory and signature checks.", program: "node", args: []string{"frontend/npm-report.mjs", "--no-enrich", "--strict", "--source", "frontend"}, nodeTool: true},
		atomicCommand{name: "go:build", description: "Compile every Go package.", program: "go", args: []string{"build", "./..."}},
		atomicCommand{name: "go:vet", description: "Vet every Go package.", program: "go", args: []string{"vet", "./..."}},
		atomicCommand{name: "go:test", description: "Run tests for every Go package.", program: "go", args: []string{"test", "./..."}},
		atomicCommand{name: "frontend:typecheck", description: "Typecheck the shared frontend package.", program: "npm", args: []string{"--prefix", "frontend", "run", "typecheck"}, nodeTool: true},
		atomicCommand{name: "frontend:smoke", description: "Run the frontend package smoke checks.", program: "npm", args: []string{"--prefix", "frontend", "run", "test:smoke"}, nodeTool: true},
		atomicCommand{name: "frontend:renderers", description: "Verify the frontend renderer inventory.", program: "npm", args: []string{"--prefix", "frontend", "run", "test:renderers"}, nodeTool: true},
		atomicCommand{name: "bundle:build", description: "Build the frontend into a scratch directory.", run: buildFrontendScratch, nodeTool: true},
		atomicCommand{name: "panel:bundle-check", description: "Ensure the checked-in panel bundle has no changes.", program: "git", args: []string{"diff", "--exit-code", "--", "panel/dist"}},
		atomicCommand{name: "sdk:check", description: "Check generated SDK extension code.", program: "go", args: []string{"run", "./sdk/cmd/feluqa-gen", "-dir", ".", "-output", "zz_feluqa_extensions_gen.go", "-check"}},
		atomicCommand{name: "frontend:pack", description: "Build and inspect the npm package tarball without publishing.", program: "npm", args: []string{"pack", "--dry-run"}, dir: "frontend", nodeTool: true},
		atomicCommand{name: "npm:whoami", description: "Check npm registry authentication.", program: "npm", args: []string{"whoami"}, nodeTool: true},
		atomicCommand{name: "npm:publish", description: "Publish @feluqa/frontend through the release:publish recipe.", run: publishFrontend},
	}
}

func (command atomicCommand) Signature() string   { return command.name }
func (command atomicCommand) Description() string { return command.description }
func (command atomicCommand) processMarker()      {}

func (command atomicCommand) Handle(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if hasHelp(args) {
		_, err := fmt.Fprintf(stderr, "Usage: ./feluqa-tools.sh %s\n\n%s\n", command.name, command.description)
		return err
	}
	if len(args) != 0 {
		return fmt.Errorf("%s takes no arguments", command.name)
	}
	if command.nodeTool || command.name == "toolchain:check" {
		var err error
		ctx, err = prepareNodeToolchain(ctx, stdout)
		if err != nil {
			return err
		}
	}
	if command.run != nil {
		return command.run(ctx, stdout, stderr)
	}
	if err := runTool(ctx, command.program, command.args, nil, command.dir, stdout, stderr); err != nil {
		return fmt.Errorf("%s failed: %w", command.name, err)
	}
	return nil
}

func publishFrontend(ctx context.Context, stdout, stderr io.Writer) error {
	if ctx.Value(publishAuthorizationKey{}) != true {
		return fmt.Errorf("publish is gated; run ./feluqa-tools.sh recipe release:publish")
	}
	if err := runTool(ctx, "npm", []string{"publish", "--access", "public"}, nil, "frontend", stdout, stderr); err != nil {
		return fmt.Errorf("npm publish failed: %w", err)
	}
	return nil
}

func buildFrontendScratch(ctx context.Context, stdout, stderr io.Writer) error {
	buildDir, err := os.MkdirTemp("", "feluqa-frontend-build-")
	if err != nil {
		return fmt.Errorf("create frontend scratch directory: %w", err)
	}
	defer os.RemoveAll(buildDir)
	if err := runTool(ctx, "npm", []string{"--prefix", "frontend", "run", "build"}, []string{"FELUQA_OUT_DIR=" + buildDir}, "", stdout, stderr); err != nil {
		return fmt.Errorf("frontend build failed: %w", err)
	}
	return nil
}

func checkNodeToolchain(ctx context.Context, stdout, _ io.Writer) error {
	selected := ctx.Value(nodeToolchainKey{}).(*nodeToolchain)
	fmt.Fprintf(stdout, "  Node.js %s, npm %s (matches project pins)\n", selected.nodeVersion, selected.npmVersion)
	return nil
}

func prepareNodeToolchain(ctx context.Context, stdout io.Writer) (context.Context, error) {
	selected, ok := ctx.Value(nodeToolchainKey{}).(*nodeToolchain)
	if !ok {
		selected = &nodeToolchain{}
		ctx = context.WithValue(ctx, nodeToolchainKey{}, selected)
	}
	if selected.ready {
		return ctx, nil
	}
	expectedNode, expectedNPM, err := pinnedVersions()
	if err != nil {
		return ctx, err
	}
	actualNode, actualNPM := currentVersions()
	nodeMismatch, npmMismatch := actualNode != expectedNode, actualNPM != expectedNPM
	if nodeMismatch || npmMismatch {
		mismatch := &toolchainMismatchError{
			nodeRequired: expectedNode, nodeActive: fallbackVersion(actualNode),
			npmRequired: expectedNPM, npmActive: fallbackVersion(actualNPM),
			nodeMismatch: nodeMismatch, npmMismatch: npmMismatch,
		}
		mismatch.installSteps = toolchainInstallSteps(expectedNode, expectedNPM, nodeMismatch)
		return ctx, mismatch
	}
	selected.nodeVersion, selected.npmVersion, selected.ready = actualNode, actualNPM, true
	return ctx, nil
}

func toolchainInstallSteps(nodeVersion, npmVersion string, nodeMismatch bool) []string {
	if !nodeMismatch {
		return []string{"npm install --global npm@" + npmVersion}
	}
	if _, err := exec.LookPath("fnm"); err == nil {
		steps := []string{
			"fnm install " + nodeVersion,
			"fnm use " + nodeVersion,
			"npm install --global npm@" + npmVersion,
		}
		return steps
	}
	info := platform.Current()
	if info.IsOS(platform.OSLinux) && info.IsDistributionFamily(platform.FamilyDebian) {
		arch, ok := nodeArchiveArchitecture(info.Architecture)
		if ok {
			return []string{
				"# Official Node.js binary for Debian (user-local):",
				"NODE_VERSION=" + nodeVersion,
				"NODE_ARCH=" + arch,
				"NODE_HOME=\"${XDG_DATA_HOME:-$HOME/.local/share}/feluqa/\"",
				"NODE_HOME=\"${NODE_HOME}node-v${NODE_VERSION}-linux-${NODE_ARCH}\"",
				"NODE_FILE=\"node-v$NODE_VERSION-linux-$NODE_ARCH.tar.xz\"",
				"NODE_BASE=\"https://nodejs.org/dist/v$NODE_VERSION\"",
				"(",
				"  set -euo pipefail",
				"  NODE_TMP=\"$(mktemp -d)\"",
				"  trap 'rm -rf \"$NODE_TMP\"' EXIT",
				"  curl -fsSL \"$NODE_BASE/$NODE_FILE\" -o \"$NODE_TMP/$NODE_FILE\"",
				"  curl -fsSL \"$NODE_BASE/SHASUMS256.txt\" |",
				"    grep \" $NODE_FILE$\" | (cd \"$NODE_TMP\" && sha256sum --check)",
				"  mkdir -p \"$NODE_HOME\"",
				"  tar -xJf \"$NODE_TMP/$NODE_FILE\" \\",
				"    --strip-components=1 -C \"$NODE_HOME\"",
				")",
				"export PATH=\"$NODE_HOME/bin:$PATH\"",
				"npm install --global npm@" + npmVersion,
			}
		}
	}
	return []string{
		"No installer guide for this OS yet.",
		"Install Node.js " + nodeVersion + " from https://nodejs.org/en/download",
		"Then run: npm install --global npm@" + npmVersion,
	}
}

func nodeArchiveArchitecture(goArch string) (string, bool) {
	switch goArch {
	case "amd64":
		return "x64", true
	case "arm64":
		return "arm64", true
	case "arm":
		return "armv7l", true
	case "ppc64le":
		return "ppc64le", true
	case "s390x":
		return "s390x", true
	default:
		return "", false
	}
}

func pinnedVersions() (string, string, error) {
	nodeData, err := os.ReadFile(".nvmrc")
	if err != nil {
		return "", "", err
	}
	var frontend struct {
		PackageManager string `json:"packageManager"`
	}
	data, err := os.ReadFile(filepath.Join("frontend", "package.json"))
	if err != nil {
		return "", "", err
	}
	if err := json.Unmarshal(data, &frontend); err != nil {
		return "", "", err
	}
	npmVersion := strings.TrimPrefix(frontend.PackageManager, "npm@")
	nodeVersion := strings.TrimSpace(string(nodeData))
	if nodeVersion == "" || npmVersion == frontend.PackageManager {
		return "", "", fmt.Errorf(".nvmrc and frontend/package.json must declare the pinned toolchain")
	}
	return nodeVersion, npmVersion, nil
}

func currentVersions() (string, string) {
	node, _ := commandOutput("node", []string{"--version"}, nil)
	npm, _ := commandOutput("npm", []string{"--version"}, nil)
	return strings.TrimPrefix(strings.TrimSpace(node), "v"), strings.TrimSpace(npm)
}

func commandOutput(name string, args, env []string) (string, error) {
	command := exec.Command(name, args...)
	if env != nil {
		command.Env = withEnvironment(os.Environ(), env)
	}
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(output)))
	}
	return string(output), nil
}

func runTool(ctx context.Context, program string, args, extraEnv []string, dir string, stdout, stderr io.Writer) error {
	process := exec.CommandContext(ctx, program, args...)
	process.Stdin = os.Stdin
	process.Stdout, process.Stderr = asciiStatusWriter{stdout}, asciiStatusWriter{stderr}
	process.Dir = dir
	if len(extraEnv) > 0 {
		process.Env = withEnvironment(os.Environ(), extraEnv)
	}
	return process.Run()
}

type asciiStatusWriter struct{ target io.Writer }

func (writer asciiStatusWriter) Write(input []byte) (int, error) {
	translated := strings.NewReplacer("✓", "[OK]", "→", "->", "◆", "*", "📦", "[PACKAGE]").Replace(string(input))
	var output strings.Builder
	for _, character := range translated {
		if character > 0x7f {
			output.WriteByte('?')
			continue
		}
		output.WriteByte(byte(character))
	}
	text := output.String()
	written, err := io.WriteString(writer.target, text)
	if err == nil && written != len(text) {
		err = io.ErrShortWrite
	}
	return len(input), err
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

func fallbackVersion(version string) string {
	if version == "" {
		return "unavailable"
	}
	return version
}
