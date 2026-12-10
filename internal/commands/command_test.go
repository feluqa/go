package commands

import (
	"bytes"
	"strings"
	"testing"
)

func TestUsageListsRegisteredCommandSignatures(t *testing.T) {
	var output bytes.Buffer
	if err := WriteUsage(&output); err != nil {
		t.Fatal(err)
	}
	for _, command := range Registered() {
		if !strings.Contains(output.String(), command.Signature()) {
			t.Errorf("usage omits %q", command.Signature())
		}
	}
}
