package commands

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// verifyRecipe is the repository's standard Go quality recipe.
type verifyRecipe struct{}

func (verifyRecipe) Signature() string { return "recipe:verify" }
func (verifyRecipe) Description() string {
	return "Run the Go gate: build, vet, then the full test suite."
}

func (verifyRecipe) Handle(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if hasHelp(args) {
		_, err := fmt.Fprintf(stderr, "Usage: ./feluqa-tools.sh recipe:verify\n\n%s\n\nSteps:\n  1. go build ./...\n  2. go vet ./...\n  3. go test ./...\n", verifyRecipe{}.Description())
		return err
	}
	if len(args) != 0 {
		return fmt.Errorf("recipe:verify takes no arguments")
	}
	steps := [][]string{{"build", "./..."}, {"vet", "./..."}, {"test", "./..."}}
	labels := []string{"Compile all packages", "Vet all packages", "Run all Go tests"}
	for i, args := range steps {
		fmt.Fprintf(stdout, "\n%s %s\n", stepLabel(i+1, len(steps)), labels[i])
		fmt.Fprintf(stdout, "  $ go")
		for _, arg := range args {
			fmt.Fprintf(stdout, " %s", arg)
		}
		fmt.Fprintln(stdout)
		command := exec.CommandContext(ctx, "go", args...)
		command.Stdout, command.Stderr = stdout, stderr
		command.Env = os.Environ()
		if err := command.Run(); err != nil {
			return fmt.Errorf("recipe step %q failed: %w", labels[i], err)
		}
	}
	fmt.Fprintf(stdout, "\n%s All Go verification steps passed.\n", paint(os.Stdout, "\x1b[32m", "[DONE]"))
	return nil
}

func stepLabel(current, total int) string {
	return paint(os.Stdout, "\x1b[34;1m", fmt.Sprintf("[%d/%d]", current, total))
}
