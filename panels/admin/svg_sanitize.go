package admin

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// ErrInvalidSVG is SanitizeSVG's refusal: not well-formed XML, a DOCTYPE or
// entity declaration, or no svg root.
var ErrInvalidSVG = errors.New("admin: not a valid SVG")

// svgElements are the elements SanitizeSVG keeps (enshrined/svg-sanitize's SVG
// allowlist, which PHP uses); anything else goes with its whole subtree:
// script, foreignObject, iframe, animate/set (they can rewrite href)…
var svgElements = map[string]bool{}

func init() {
	for _, name := range strings.Fields(`a circle clippath defs desc ellipse feblend fecolormatrix
		fecomponenttransfer fecomposite feconvolvematrix fediffuselighting fedisplacementmap
		fedistantlight fedropshadow feflood fefunca fefuncb fefuncg fefuncr fegaussianblur feimage
		femerge femergenode femorphology feoffset fepointlight fespecularlighting fespotlight fetile
		feturbulence filter font g glyph glyphref hkern image line lineargradient marker mask metadata
		mpath path pattern polygon polyline radialgradient rect stop style svg switch symbol text
		textpath title tref tspan use view vkern`) {
		svgElements[name] = true
	}
}

var (
	// cssDanger is CSS that loads or runs something, checked on normalized CSS
	// (no comments, escapes decoded, lowercase, no whitespace): scripts, imports,
	// behaviours, and a url() that is not a same-document #reference.
	cssDanger  = regexp.MustCompile(`javascript:|vbscript:|expression\(|@import|behavior:|-moz-binding|url\(['"]?[^#'"]`)
	cssComment = regexp.MustCompile(`(?s)/\*.*?(\*/|$)`)
	// rasterData is the one data: URI an image may embed.
	rasterData = regexp.MustCompile(`(?i)^data:image/(png|jpe?g|gif|webp);base64,[a-z0-9+/=\s]*$`)
	squash     = strings.NewReplacer(" ", "", "\t", "", "\n", "", "\r", "", "\x00", "")
)

// SanitizeSVG is the built-in SVG cleaner, PHP's SvgSanitizer counterpart: it
// re-serializes the document keeping only allowlisted SVG elements, and drops
// event handlers, scripts in attribute values, CSS that loads or runs
// something, and links other than #fragments (an <image> may also embed a
// raster data: URI). Comments and processing instructions go; a DOCTYPE or
// entity declaration refuses the file. Panel.Uploads.SanitizeSVG replaces it.
func SanitizeSVG(svg []byte) ([]byte, error) {
	d := xml.NewDecoder(bytes.NewReader(svg))
	d.Strict = true
	var out bytes.Buffer
	stack := []string{}
	skipping := 0
	root := false
	// style collects a style element's text (split by comments and CDATA) to
	// check it whole when the element closes.
	var style *strings.Builder
	for {
		token, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, ErrInvalidSVG
		}
		switch t := token.(type) {
		case xml.StartElement:
			name := qualified(t.Name)
			stack = append(stack, name)
			if len(stack) == 1 {
				if strings.ToLower(t.Name.Local) != "svg" {
					return nil, ErrInvalidSVG
				}
				root = true
			}
			if skipping > 0 || !svgElements[strings.ToLower(t.Name.Local)] || (t.Name.Space != "" && t.Name.Space != "svg") {
				skipping++

				continue
			}
			writeStart(&out, name, t.Attr, strings.ToLower(t.Name.Local))
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != qualified(t.Name) {
				return nil, ErrInvalidSVG
			}
			stack = stack[:len(stack)-1]
			if skipping > 0 {
				skipping--

				continue
			}
			if style != nil {
				if !unsafeCSS(style.String()) {
					_ = xml.EscapeText(&out, []byte(style.String()))
				}
				style = nil
			}
			out.WriteString("</" + qualified(t.Name) + ">")
		case xml.CharData:
			if skipping > 0 || len(stack) == 0 {
				continue
			}
			if strings.EqualFold(localOf(stack[len(stack)-1]), "style") {
				if style == nil {
					style = &strings.Builder{}
				}
				style.Write(t)

				continue
			}
			_ = xml.EscapeText(&out, t)
		case xml.Directive:
			return nil, ErrInvalidSVG
		}
	}
	if !root || len(stack) != 0 {
		return nil, ErrInvalidSVG
	}

	return out.Bytes(), nil
}

func qualified(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}

	return n.Space + ":" + n.Local
}

func localOf(name string) string {
	if i := strings.LastIndex(name, ":"); i >= 0 {
		return name[i+1:]
	}

	return name
}

func writeStart(out *bytes.Buffer, name string, attrs []xml.Attr, element string) {
	out.WriteString("<" + name)
	for _, a := range attrs {
		if !safeAttr(a, element) {
			continue
		}
		out.WriteString(" " + qualified(a.Name) + `="`)
		_ = xml.EscapeText(out, []byte(a.Value))
		out.WriteString(`"`)
	}
	out.WriteString(">")
}

// safeAttr keeps namespace declarations, plain and xlink/xml attributes whose
// values carry nothing active.
func safeAttr(a xml.Attr, element string) bool {
	local := strings.ToLower(a.Name.Local)
	space := strings.ToLower(a.Name.Space)
	switch {
	case space == "xmlns" || (space == "" && local == "xmlns"):
		return true
	case space != "" && space != "xlink" && space != "xml":
		return false
	case strings.HasPrefix(local, "on"):
		return false
	}
	value := strings.ToLower(squash.Replace(a.Value))
	if local == "href" || local == "src" {
		return strings.HasPrefix(value, "#") || (element == "image" && rasterData.MatchString(strings.TrimSpace(a.Value)))
	}
	if unsafeCSS(a.Value) {
		return false
	}

	return !strings.Contains(value, "javascript:") && !strings.Contains(value, "vbscript:") && !strings.Contains(value, "data:")
}

// unsafeCSS reads CSS the way a browser would before matching cssDanger:
// comments removed, backslash escapes decoded ("u\72l(", "@\69mport").
func unsafeCSS(css string) bool {
	plain := cssUnescape(cssComment.ReplaceAllString(css, ""))

	return cssDanger.MatchString(strings.ToLower(squash.Replace(plain)))
}

func cssUnescape(css string) string {
	var b strings.Builder
	for i := 0; i < len(css); i++ {
		if css[i] != '\\' || i+1 >= len(css) {
			b.WriteByte(css[i])

			continue
		}
		j := i + 1
		for j < len(css) && j-i <= 6 && isHex(css[j]) {
			j++
		}
		if j == i+1 {
			if css[j] != '\n' {
				b.WriteByte(css[j])
			}
			i = j

			continue
		}
		code, _ := strconv.ParseUint(css[i+1:j], 16, 32)
		if code == 0 || code > 0x10FFFF {
			code = 0xFFFD
		}
		b.WriteRune(rune(code))
		if j < len(css) && (css[j] == ' ' || css[j] == '\t' || css[j] == '\n') {
			j++
		}
		i = j - 1
	}

	return b.String()
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// svgNamed is a file named .svg or .svgz. Content that does not sniff as SVG
// under such a name is refused (PHP rejects it as an unparseable SVG), rather
// than stored as whatever its signature says.
func svgNamed(name string) bool {
	ext := strings.ToLower(path.Ext(name))

	return ext == ".svg" || ext == ".svgz"
}
