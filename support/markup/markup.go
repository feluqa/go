package markup

import (
	"bytes"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer/html"
)

const maxSanitizeBytes = 1_000_000

var htmlPolicy = func() *bluemonday.Policy {
	policy := bluemonday.UGCPolicy()
	policy.AllowURLSchemes("http", "https", "mailto", "tel")
	policy.AllowRelativeURLs(true)
	policy.AllowElements("figure", "figcaption", "mark", "small", "time", "details", "summary", "section", "article", "header", "footer", "main", "nav", "aside")
	policy.AllowAttrs("datetime").OnElements("time")
	policy.AllowAttrs("open").OnElements("details")
	return policy
}()

// SanitizeHTML removes markup outside the content policy. Input over 1 MB is
// truncated at a valid UTF-8 boundary before sanitizing.
func SanitizeHTML(input string) string {
	if len(input) > maxSanitizeBytes {
		input = input[:maxSanitizeBytes]
		for !utf8.ValidString(input) {
			input = input[:len(input)-1]
		}
	}
	return htmlPolicy.Sanitize(input)
}

// MarkdownHTML renders Markdown to HTML. Raw HTML is escaped unless allowHTML
// is true, which should be reserved for trusted author-controlled content.
func MarkdownHTML(source string, allowHTML bool) (string, error) {
	var options []goldmark.Option
	if allowHTML {
		options = append(options, goldmark.WithRendererOptions(html.WithUnsafe()))
	}
	var out bytes.Buffer
	if err := goldmark.New(options...).Convert([]byte(source), &out); err != nil {
		return "", err
	}
	return out.String(), nil
}
