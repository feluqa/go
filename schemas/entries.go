package schemas

import (
	"bytes"
	"encoding/json"
)

// Entry is one key/value pair in an ordered object.
type Entry struct {
	Key   string
	Value any
}

// KV constructs an ordered object entry.
func KV(key string, value any) Entry { return Entry{Key: key, Value: value} }

// Entries is an ordered JSON object; repeated keys keep their last value.
type Entries []Entry

// MarshalJSON writes entries in order, unlike a Go map.
func (e Entries) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, entry := range e {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, err := json.Marshal(entry.Key)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(entry.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(value)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}
