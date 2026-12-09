package panel

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var signatures = []struct {
	mime string
	sig  []byte
}{
	{"image/png", []byte{0x89, 0x50, 0x4e, 0x47}},
	{"image/jpeg", []byte{0xff, 0xd8, 0xff}},
	{"image/gif", []byte{0x47, 0x49, 0x46, 0x38}},
	{"image/bmp", []byte{0x42, 0x4d}},
	{"application/pdf", []byte{0x25, 0x50, 0x44, 0x46}},
	{"application/zip", []byte{0x50, 0x4b, 0x03, 0x04}},
	{"application/gzip", []byte{0x1f, 0x8b}},
	{"video/webm", []byte{0x1a, 0x45, 0xdf, 0xa3}},
	{"audio/mpeg", []byte{0x49, 0x44, 0x33}},
	{"audio/ogg", []byte{0x4f, 0x67, 0x67, 0x53}},
}

var (
	svgRoot  = regexp.MustCompile(`^(<\?[^>]*>\s*)*(<!--[\s\S]*?-->\s*)*(<!doctype svg[^>]*>\s*)?<svg[\s>]`)
	htmlLike = regexp.MustCompile(`^<!doctype html|^<html|<script|<body|<iframe`)
)

// sniffMime is the type the content says it is: known binaries by signature, markup
// by its text; only a text-like claim on text-like content is kept, anything else
// is application/octet-stream.
func sniffMime(data []byte, claimed string) string {
	for _, s := range signatures {
		if bytes.HasPrefix(data, s.sig) {
			return s.mime
		}
	}
	at := func(from, to int) string {
		if len(data) < to {
			return ""
		}

		return string(data[from:to])
	}
	if at(0, 4) == "RIFF" {
		switch at(8, 12) {
		case "WEBP":
			return "image/webp"
		case "WAVE":
			return "audio/wav"
		case "AVI ":
			return "video/x-msvideo"
		}

		return "application/octet-stream"
	}
	if at(4, 8) == "ftyp" {
		brand := at(8, 12)
		switch {
		case strings.HasPrefix(brand, "avi"):
			return "image/avif"
		case strings.HasPrefix(brand, "hei") || brand == "mif1":
			return "image/heic"
		}

		return "video/mp4"
	}
	head := data
	if len(head) > 1024 {
		head = head[:1024]
	}
	text := strings.ToLower(strings.TrimLeft(strings.TrimPrefix(string(head), "\ufeff"), " \t\r\n"))
	switch {
	case svgRoot.MatchString(text):
		return "image/svg+xml"
	case htmlLike.MatchString(text):
		return "text/html"
	case strings.HasPrefix(text, "<?xml"):
		return "application/xml"
	}
	if !textClaim(claimed) || !looksLikeText(head) {
		return "application/octet-stream"
	}

	return claimed
}

// textClaim is a claimed type the content may keep without a signature: plain
// text formats. A claimed image, PDF or archive with no matching signature is not one.
func textClaim(claimed string) bool {
	t := baseType(claimed)
	if t == "" || isMarkup(t) {
		return false
	}

	return strings.HasPrefix(t, "text/") ||
		slices.Contains([]string{"application/json", "application/x-ndjson", "application/csv", "application/yaml", "application/x-yaml"}, t)
}

// looksLikeText is UTF-8 with no NUL or other binary control bytes.
func looksLikeText(head []byte) bool {
	if !utf8.Valid(head) && len(head) < 1024 {
		return false
	}
	for _, b := range head {
		if b == 0 || (b < 0x20 && b != '\t' && b != '\n' && b != '\r' && b != '\f') {
			return false
		}
	}

	return true
}

// allowsMime refuses active markup (SVG aside, which is sanitized), then matches
// the accept globs; no accept list allows everything else.
func allowsMime(mime string, accept []string) bool {
	if isMarkup(mime) && baseType(mime) != "image/svg+xml" {
		return false
	}
	if len(accept) == 0 {
		return true
	}

	return slices.ContainsFunc(accept, func(pattern string) bool { return globMatch(strings.TrimSpace(pattern), mime) })
}

func baseType(mime string) string {
	return strings.ToLower(strings.TrimSpace(strings.SplitN(mime, ";", 2)[0]))
}

func isMarkup(mime string) bool {
	t := baseType(mime)

	return slices.Contains([]string{"text/html", "text/xml", "text/xsl", "application/xml", "application/xhtml+xml"}, t) || strings.HasSuffix(t, "+xml")
}

func globMatch(pattern, mime string) bool {
	expr := "(?i)^" + strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*") + "$"

	return regexp.MustCompile(expr).MatchString(mime)
}
