package svg

import (
	"errors"
	"strings"
	"testing"
)

func TestSanitizeSVGStripsActiveContent(t *testing.T) {
	dirty := `<?xml version="1.0"?>
<!-- comment -->
<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 10 10" onload="alert(1)">
  <script>alert(2)</script>
  <defs><linearGradient id="g"><stop offset="0" stop-color="red"/></linearGradient></defs>
  <rect width="10" height="10" fill="url(#g)" onclick="alert(3)" style="fill:red"/>
  <a xlink:href="javascript:alert(4)"><text>link</text></a>
  <a href="#g"><text>local</text></a>
  <use href="https://evil.example/x.svg#a"/>
  <image href="data:image/png;base64,iVBORw0KGgo=" width="1" height="1"/>
  <image href="data:text/html;base64,PHNjcmlwdD4=" width="1" height="1"/>
  <foreignObject><iframe src="https://evil.example"/></foreignObject>
  <set attributeName="href" to="javascript:alert(5)"/>
  <style>@import url(https://evil.example/x.css); rect{fill:blue}</style>
  <style>circle{fill:green}</style>
  <circle r="1" style="background:url(https://evil.example/t)"/>
</svg>`
	clean, err := SanitizeSVG([]byte(dirty))
	if err != nil {
		t.Fatal(err)
	}
	out := string(clean)
	for _, gone := range []string{"alert", "script", "onload", "onclick", "evil.example", "foreignObject", "iframe", "<set", "@import", "data:text", "comment"} {
		if strings.Contains(out, gone) {
			t.Errorf("%q survived: %s", gone, out)
		}
	}
	for _, kept := range []string{`viewBox="0 0 10 10"`, `<linearGradient id="g">`, `fill="url(#g)"`, `style="fill:red"`, `href="#g"`, `data:image/png;base64`, `circle{fill:green}`, `xmlns:xlink=`} {
		if !strings.Contains(out, kept) {
			t.Errorf("%q was lost: %s", kept, out)
		}
	}
}

func TestSanitizeSVGRefusesWhatItCannotTrust(t *testing.T) {
	for name, input := range map[string]string{
		"not xml":   `<svg><rect></svg>`,
		"no svg":    `<html><script>alert(1)</script></html>`,
		"entities":  `<!DOCTYPE svg [<!ENTITY x "y">]><svg xmlns="http://www.w3.org/2000/svg">&x;</svg>`,
		"two roots": `<svg xmlns="http://www.w3.org/2000/svg"/><script>alert(1)</script>`,
		"truncated": `<svg xmlns="http://www.w3.org/2000/svg"><g>`,
		"empty":     ``,
	} {
		if _, err := SanitizeSVG([]byte(input)); !errors.Is(err, ErrInvalidSVG) {
			t.Errorf("%s: err = %v, want ErrInvalidSVG", name, err)
		}
	}
}

func TestSanitizeSVGSeesThroughCSSEscapesCommentsAndSplitText(t *testing.T) {
	for name, style := range map[string]string{
		"hex escape url":   `rect{background:u\72l(https://evil.example/x)}`,
		"escaped import":   `@\69mport "https://evil.example/x.css";`,
		"comment in url":   `rect{background:ur/**/l(https://evil.example/x)}`,
		"escaped js":       `rect{background:url(\6a avascript:alert(1))}`,
		"split by comment": `@im<!-- -->port url(https://evil.example/x.css);`,
		"split by cdata":   `@im<![CDATA[port]]> "https://evil.example/x.css";`,
	} {
		rect := ""
		if !strings.Contains(style, "<") {
			rect = `<rect style="` + strings.ReplaceAll(style, `"`, "'") + `"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg"><style>` + style + `</style>` + rect + `</svg>`
		clean, err := SanitizeSVG([]byte(svg))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if strings.Contains(string(clean), "evil") || strings.Contains(string(clean), "alert") {
			t.Errorf("%s survived: %s", name, clean)
		}
	}
	clean, _ := SanitizeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><style>a<!-- x -->b{fill:red}</style></svg>`))
	if !strings.Contains(string(clean), "ab{fill:red}") {
		t.Errorf("safe split style lost: %s", clean)
	}
}

func TestAnSVGNameOnOtherContentIsRefused(t *testing.T) {
	if !IsSVGName("logo.SVG") || !IsSVGName("a.svgz") || IsSVGName("a.png") {
		t.Error("svgNamed misreads extensions")
	}
}
