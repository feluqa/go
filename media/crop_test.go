package media

import (
	"reflect"
	"testing"
)

func TestNormalizeCropAspects(t *testing.T) {
	got, err := NormalizeCropAspects([]string{" 16:9 ", "1:1", "16:9"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"16:9", "1:1"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeCropAspects() = %#v, want %#v", got, want)
	}
	if _, err := NormalizeCropAspects([]string{"0:1"}); err == nil {
		t.Fatal("zero aspect side accepted")
	}
}
