package uploads

import (
	"bytes"
	"testing"
)

func TestUploadsUseCustomSVGSanitizerWhenConfigured(t *testing.T) {
	want := []byte("<svg>clean</svg>")
	config := Config{SanitizeSVG: func([]byte) ([]byte, error) { return want, nil }}
	got, err := config.SanitizeSVGBytes([]byte("untrusted"))
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("sanitized bytes = %q, %v; want %q", got, err, want)
	}
}
