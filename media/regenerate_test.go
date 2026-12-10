package media

import (
	"context"
	"testing"

	"go.feluqa.numerimondes.com/media/images"
)

func TestRegenerateValidatesConfigurationAndProfilesBeforeQuerying(t *testing.T) {
	if _, err := Regenerate(context.Background(), nil, nil, nil, false); err == nil {
		t.Fatal("Regenerate accepted a nil configuration")
	}
	config := &Config{Profiles: []images.Profile{{Name: "thumb", Width: 32, Height: 32, Format: "webp"}}}
	if _, err := Regenerate(context.Background(), config, nil, []string{"missing"}, false); err == nil {
		t.Fatal("Regenerate accepted an unknown profile")
	}
}
