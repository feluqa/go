package notifications

// Config turns on the panel header bell and its API.
type Config struct {
	Store Store
	// PollInterval is the bell's refresh in seconds; 0 means 30, negative means no polling.
	PollInterval int
}

// PollMilliseconds returns the client polling interval, or nil when polling is off.
func (n *Config) PollMilliseconds() any {
	switch {
	case n == nil || n.Store == nil:
		return nil
	case n.PollInterval < 0:
		return nil
	case n.PollInterval == 0:
		return 30 * 1000
	}

	// The client polls in milliseconds; PollInterval is in seconds, like PHP and Node.
	return n.PollInterval * 1000
}
