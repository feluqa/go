package notifications

import (
	"context"
	"go.feluqa.numerimondes.com/support"
)

// Notification builds a database notification for the header bell:
//
//	notifications.NewNotification("Booking confirmed").Success().
//		Link("View", "/panel/bookings/42").SendTo(ctx, store, user)
type Notification struct{ data Data }

// NewNotification starts a notification with its title.
func NewNotification(title string) *Notification {
	return &Notification{data: Data{Title: title}}
}

// Body is the text under the title.
func (n *Notification) Body(body string) *Notification { n.data.Body = body; return n }

// Icon is a Lucide icon name; it overrides the status default.
func (n *Notification) Icon(icon string) *Notification { n.data.Icon = icon; return n }

// Color is success / warning / danger / info, or a registered custom color.
func (n *Notification) Color(color support.Color) *Notification {
	n.data.Color = string(color)
	return n
}

// Success tints the notification green.
func (n *Notification) Success() *Notification { return n.Color("success") }

// Warning tints the notification amber.
func (n *Notification) Warning() *Notification { return n.Color("warning") }

// Danger tints the notification red.
func (n *Notification) Danger() *Notification { return n.Color("danger") }

// Info tints the notification blue.
func (n *Notification) Info() *Notification { return n.Color("info") }

// Link adds a link button; newTab opens it in a new tab.
func (n *Notification) Link(label, url string, newTab ...bool) *Notification {
	n.data.Actions = append(n.data.Actions, Link{Label: label, URL: url, NewTab: len(newTab) > 0 && newTab[0]})

	return n
}

// Data is the payload the store keeps.
func (n *Notification) Data() Data { return n.data }

// SendTo stores one notification per user, now.
func (n *Notification) SendTo(ctx context.Context, store Store, users ...any) error {
	return store.Send(ctx, users, n.data)
}
