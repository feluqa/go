package markup

import (
	"strings"
	"testing"
)

func TestSanitizeHTML(t *testing.T) {
	got := SanitizeHTML(`<p onclick="run()">safe</p><script>bad()</script><a href="javascript:run()">link</a>`)
	if strings.Contains(got, "onclick") || strings.Contains(got, "<script") || strings.Contains(got, "javascript:") {
		t.Fatalf("unsafe HTML survived sanitizing: %s", got)
	}
	if !strings.Contains(got, "safe") {
		t.Fatalf("safe text was removed: %s", got)
	}
}

func TestMarkdownHTMLTrustsRawHTMLOnlyWhenEnabled(t *testing.T) {
	source := "<b>raw</b>\n\n**bold**"
	escaped, err := MarkdownHTML(source, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(escaped, "<b>") || !strings.Contains(escaped, "raw HTML omitted") {
		t.Fatalf("raw HTML was not disabled: %s", escaped)
	}
	trusted, err := MarkdownHTML(source, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(trusted, "<b>raw</b>") || !strings.Contains(trusted, "<strong>bold</strong>") {
		t.Fatalf("Markdown or trusted HTML was not rendered: %s", trusted)
	}
}
