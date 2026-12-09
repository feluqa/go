package uploads

const (
	ReasonMIMEForbidden = "mime_not_allowed"
	ReasonTooLarge      = "file_too_large"
	ReasonSVGInvalid    = "svg_invalid"
)

// Refusal describes an input rejected by the upload policy.
type Refusal struct {
	Reason string
	cause  error
}

// NewRefusal creates an upload refusal with an optional cause.
func NewRefusal(reason string, cause error) *Refusal {
	return &Refusal{Reason: reason, cause: cause}
}

func (e *Refusal) Error() string { return "media: file refused: " + e.Reason }
func (e *Refusal) Unwrap() error { return e.cause }
