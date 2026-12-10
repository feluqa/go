package uploads

import (
	"bytes"
	"errors"

	filemime "go.feluqa.numerimondes.com/support/mime"
	svg "go.feluqa.numerimondes.com/support/svg"
)

// Policy provides upload limits without coupling this package to the parent
// media configuration.
type Policy interface {
	MaxBytes() int64
	AcceptTypes() []string
}

// Limits is a simple upload policy for callers that already resolved their
// field configuration.
type Limits struct {
	MaxSize int64
	Accept  []string
}

func (p Limits) MaxBytes() int64       { return p.MaxSize }
func (p Limits) AcceptTypes() []string { return p.Accept }

// SVGSanitizer is implemented by the host upload configuration.
type SVGSanitizer interface {
	SanitizeSVGBytes([]byte) ([]byte, error)
}

// ValidateUpload enforces the library's MIME and size policy, and sanitizes
// SVG data before it is written. Uploads may provide their own SVG sanitizer.
func ValidateUpload(file Incoming, policy Policy, sanitizer SVGSanitizer) ([]byte, string, error) {
	if policy == nil {
		return nil, "", errors.New("uploads: media policy is required")
	}
	if int64(len(file.Data)) > policy.MaxBytes() {
		return nil, "", NewRefusal(ReasonTooLarge, nil)
	}
	mime := filemime.BaseType(filemime.Sniff(file.Data, file.Claimed))
	if !filemime.Allows(mime, policy.AcceptTypes()) {
		return nil, "", NewRefusal(ReasonMIMEForbidden, nil)
	}
	if mime != "image/svg+xml" {
		if svg.IsSVGName(file.Name) {
			return nil, "", NewRefusal(ReasonSVGInvalid, nil)
		}
		return file.Data, mime, nil
	}
	if sanitizer == nil {
		sanitizer = Config{}
	}
	clean, err := sanitizer.SanitizeSVGBytes(file.Data)
	if err != nil || !bytes.Contains(clean, []byte("<svg")) {
		return nil, "", NewRefusal(ReasonSVGInvalid, err)
	}
	return clean, mime, nil
}
