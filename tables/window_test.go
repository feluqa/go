package tables

import (
	"testing"

	"go.feluqa.numerimondes.com/data"
)

func TestPageWindow(t *testing.T) {
	got := PageWindow(3, 25)
	want := data.Window{Offset: 50, Limit: 25}
	if got.Offset != want.Offset || got.Limit != want.Limit {
		t.Fatalf("PageWindow(3, 25) = %#v, want %#v", got, want)
	}
	got = PageWindow(0, 10)
	want = data.Window{Limit: 10}
	if got.Offset != want.Offset || got.Limit != want.Limit {
		t.Fatalf("PageWindow(0, 10) = %#v, want %#v", got, want)
	}
}
