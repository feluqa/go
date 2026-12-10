package uploads

import "testing"

func TestExtensionFor(t *testing.T) {
	tests := []struct {
		name, mime, want string
	}{
		{name: "photo.original", mime: "image/jpeg", want: "jpg"},
		{name: "notes.CSV", mime: "application/octet-stream", want: "csv"},
		{name: "unsafe.exe", mime: "application/octet-stream", want: "bin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExtensionFor(tt.name, tt.mime); got != tt.want {
				t.Fatalf("ExtensionFor(%q, %q) = %q, want %q", tt.name, tt.mime, got, tt.want)
			}
		})
	}
}
