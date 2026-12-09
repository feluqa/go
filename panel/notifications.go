package panel

import notificationpkg "go.feluqa.numerimondes.com/notifications"

// Notifications turns on the header bell.
type Notifications struct {
	Store notificationpkg.Store
	// PollInterval is the bell's refresh in seconds; 0 means 30, negative means no polling.
	PollInterval int
}

func (n *Notifications) pollProp() any {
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
