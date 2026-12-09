package media

import (
	"bytes"

	filemime "go.feluqa.numerimondes.com/support/mime"
	svg "go.feluqa.numerimondes.com/support/svg"
)

// ValidateUpload enforces the library's MIME and size policy, and sanitizes
// SVG data before it is written. Uploads may provide their own SVG sanitizer.
func ValidateUpload(file Incoming, config *Config, uploads Uploads) ([]byte, string, error) {
	if config == nil {
		config = &Config{}
	}
	if int64(len(file.Data)) > config.MaxBytes() {
		return nil, "", NewMediaRefusal(ReasonTooLarge, nil)
	}
	mime := filemime.BaseType(filemime.Sniff(file.Data, file.Claimed))
	if !filemime.Allows(mime, config.AcceptTypes()) {
		return nil, "", NewMediaRefusal(ReasonMIMEForbidden, nil)
	}
	if mime != "image/svg+xml" {
		if svg.IsSVGName(file.Name) {
			return nil, "", NewMediaRefusal(ReasonSVGInvalid, nil)
		}
		return file.Data, mime, nil
	}
	clean, err := uploads.SanitizeSVGBytes(file.Data)
	if err != nil || !bytes.Contains(clean, []byte("<svg")) {
		return nil, "", NewMediaRefusal(ReasonSVGInvalid, err)
	}
	return clean, mime, nil
}
