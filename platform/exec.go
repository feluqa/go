package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	defaultProbeTimeout = 2 * time.Second
	maxProbeOutput      = 1 << 20
)

var errProbeNotFound = errors.New("platform: probe command not found")

// findProbe searches a fixed set of system directories and ignores PATH, so
// an application-provided PATH cannot substitute probe executables.
func findProbe(name string) string {
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return ""
	}
	if runtime.GOOS == OSWindows {
		root := firstNonEmpty(os.Getenv("SystemRoot"), os.Getenv("WINDIR"))
		for _, dir := range []string{
			filepath.Join(root, "System32", "WindowsPowerShell", "v1.0"),
			filepath.Join(root, "System32", "wbem"),
			filepath.Join(root, "System32"),
		} {
			if path := executableIn(dir, name, ".exe"); path != "" {
				return path
			}
		}
		return ""
	}
	for _, dir := range []string{
		"/usr/sbin", "/usr/bin", "/sbin", "/bin", "/usr/local/sbin",
		"/usr/local/bin", "/system/bin", "/system/xbin",
	} {
		if path := executableIn(dir, name, ""); path != "" {
			return path
		}
	}
	return ""
}

func executableIn(dir, name, extension string) string {
	if dir == "" {
		return ""
	}
	if extension != "" && !strings.EqualFold(filepath.Ext(name), extension) {
		name += extension
	}
	path := filepath.Join(dir, name)
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	if runtime.GOOS != OSWindows && info.Mode().Perm()&0o111 == 0 {
		return ""
	}
	return path
}

func probeEnvironment() []string {
	if runtime.GOOS == OSWindows {
		root := firstNonEmpty(os.Getenv("SystemRoot"), os.Getenv("WINDIR"))
		return []string{
			"SystemRoot=" + root, "WINDIR=" + root,
			"PATH=" + filepath.Join(root, "System32"),
			"PSModulePath=" + filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "Modules"),
			"TEMP=" + os.Getenv("TEMP"), "TMP=" + os.Getenv("TMP"),
		}
	}
	return []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin:/usr/local/bin:/system/bin", "LC_ALL=C", "LANG=C"}
}

// runProbe runs a trusted system executable with a clean environment, a
// timeout, no stdin, and bounded output. A non-positive timeout uses the
// default two-second limit. Probe errors are intentionally non-fatal to callers.
func runProbe(timeout time.Duration, name string, args ...string) (string, error) {
	path := findProbe(name)
	if path == "" {
		return "", fmt.Errorf("%w: %s", errProbeNotFound, name)
	}
	if timeout <= 0 {
		timeout = defaultProbeTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	output := &limitedBuffer{limit: maxProbeOutput}
	command := exec.CommandContext(ctx, path, args...)
	command.Env = probeEnvironment()
	command.Stdout = output
	command.WaitDelay = time.Second
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("platform: probe %s: %w", name, err)
	}
	return output.buffer.String(), nil
}

func probeOutput(name string, args ...string) string {
	value, err := runProbe(defaultProbeTimeout, name, args...)
	if err != nil {
		return ""
	}
	return value
}

type limitedBuffer struct {
	buffer    bytes.Buffer
	limit     int
	truncated bool
}

func (buffer *limitedBuffer) Write(data []byte) (int, error) {
	remaining := buffer.limit - buffer.buffer.Len()
	if remaining > 0 {
		if len(data) > remaining {
			_, _ = buffer.buffer.Write(data[:remaining])
			buffer.truncated = true
		} else {
			_, _ = buffer.buffer.Write(data)
		}
	} else if len(data) > 0 {
		buffer.truncated = true
	}
	return len(data), nil
}

func probeJSON(name string, args ...string) map[string]any {
	output := probeOutput(name, args...)
	var value map[string]any
	if output == "" || json.Unmarshal([]byte(output), &value) != nil {
		return nil
	}
	return value
}
