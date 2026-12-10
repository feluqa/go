package notifications

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
)

func notificationUserKey(user any) string {
	raw, err := json.Marshal(user)
	if err != nil {
		return ""
	}
	var props map[string]any
	if json.Unmarshal(raw, &props) != nil {
		return ""
	}
	if id := props["id"]; id != nil {
		return fmt.Sprint(id)
	}
	return ""
}

func newNotificationID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
