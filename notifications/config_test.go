package notifications

import "testing"

func TestConfigPollMilliseconds(t *testing.T) {
	store := &MemoryNotifications{}
	tests := []struct {
		name   string
		config *Config
		want   any
	}{
		{name: "disabled", config: &Config{Store: store, PollInterval: -1}, want: nil},
		{name: "default", config: &Config{Store: store}, want: 30_000},
		{name: "custom", config: &Config{Store: store, PollInterval: 7}, want: 7_000},
		{name: "no store", config: &Config{}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.config.PollMilliseconds(); got != tt.want {
				t.Fatalf("PollMilliseconds() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
