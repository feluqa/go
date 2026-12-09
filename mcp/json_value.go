package mcp

import "encoding/json"

// JSONValue returns a value in the same representation as decoded JSON.
func JSONValue(value any) any {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	var decoded any
	if json.Unmarshal(encoded, &decoded) != nil {
		return nil
	}
	return decoded
}
