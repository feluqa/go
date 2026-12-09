package media

import (
	"strings"
	"testing"
)

func TestReadIncomingReadsBodyAndInfersMIME(t *testing.T) {
	in, err := ReadIncoming(MediaFile{Body: strings.NewReader("image-data"), Name: "photo.png"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	if string(in.Data) != "image" {
		t.Fatalf("ReadIncoming body = %q, want the size limit plus one byte", in.Data)
	}
	if in.Name != "photo.png" || in.Claimed != "image/png" {
		t.Fatalf("ReadIncoming metadata = (%q, %q)", in.Name, in.Claimed)
	}
}

func TestReadIncomingNeedsAUsableName(t *testing.T) {
	if _, err := ReadIncoming(MediaFile{Body: strings.NewReader("x")}, 1); err == nil {
		t.Fatal("ReadIncoming accepted a body without a file name")
	}
}
