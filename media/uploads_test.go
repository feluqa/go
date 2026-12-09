package media

import (
	"bytes"
	"testing"
)

func TestUploadsUseCustomSVGSanitizerWhenConfigured(t *testing.T) {
	want := []byte("<svg>clean</svg>")
	uploads := Uploads{SanitizeSVG: func([]byte) ([]byte, error) { return want, nil }}
	got, err := uploads.SanitizeSVGBytes([]byte("untrusted"))
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("sanitized bytes = %q, %v; want %q", got, err, want)
	}
}
