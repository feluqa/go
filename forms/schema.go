package forms

// Schema is the serializable root form node emitted by the panel. Its JSON
// shape is the same kind/options/meta/name node used by the existing React
// renderer; the form's children are held in Options["children"].
type Schema struct {
	Kind    string         `json:"kind"`
	Options map[string]any `json:"options"`
	Meta    map[string]any `json:"meta"`
	Name    string         `json:"name,omitempty"`
}

// FieldSchema names the same node shape for code that handles form children.
type FieldSchema = Schema

// Data is the decoded key/value payload submitted by a form.
type Data map[string]any

// String returns a string value, or an empty string when the key is absent or
// not a string.
func (d Data) String(key string) string {
	v, _ := d[key].(string)
	return v
}
