package components

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var fieldReference = regexp.MustCompile(`\.([A-Za-z_][A-Za-z0-9_]*)(?:\.[A-Za-z_][A-Za-z0-9_]*)*`)

// Source is one filesystem-backed component library, exposed under Namespace.
type Source struct {
	Namespace string
	// Prefixless enables <x-name> aliases in addition to <x-namespace:name>.
	// A prefixless name must be unique across all sources in the library.
	Prefixless bool
	Files      fs.FS
}

// Library discovers .go.html components and compiles x-component tags into
// calls that pass props, passthrough attributes, and slots to the renderer.
type Library struct {
	definitions map[string]definition
	aliases     map[string]string
}

type definition struct {
	name  string
	props map[string]string
}

// Discover indexes every .go.html component in the supplied sources.
func Discover(sources ...Source) (*Library, error) {
	library := &Library{definitions: map[string]definition{}, aliases: map[string]string{}}
	for _, source := range sources {
		if source.Namespace == "" || source.Files == nil {
			return nil, fmt.Errorf("components: each source needs a namespace and filesystem")
		}
		err := fs.WalkDir(source.Files, ".", func(file string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(file, ".go.html") {
				return err
			}
			contents, err := fs.ReadFile(source.Files, file)
			if err != nil {
				return err
			}
			name := source.Namespace + "::" + strings.TrimSuffix(strings.ReplaceAll(file, "/", "."), ".go.html")
			if _, exists := library.definitions[name]; exists {
				return fmt.Errorf("components: duplicate component %q", name)
			}
			props := map[string]string{}
			for _, match := range fieldReference.FindAllStringSubmatch(string(contents), -1) {
				field := match[1]
				if field != "Attrs" && field != "Slot" {
					props[strings.ToLower(field)] = field
				}
			}
			library.definitions[name] = definition{name: name, props: props}
			if source.Prefixless {
				alias := strings.TrimSuffix(strings.ReplaceAll(file, "/", "."), ".go.html")
				if previous, exists := library.aliases[alias]; exists {
					return fmt.Errorf("components: prefixless component %q is ambiguous between %q and %q", alias, previous, name)
				}
				library.aliases[alias] = name
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("components: discover %s: %w", source.Namespace, err)
		}
	}
	return library, nil
}

// Compile rewrites namespaced HTML component tags to renderer calls.
func (l *Library) Compile(source string) (string, error) {
	if l == nil {
		if strings.Contains(source, "<x-") {
			return "", fmt.Errorf("components: page uses a component tag but no component sources were registered")
		}
		return source, nil
	}
	var output strings.Builder
	for len(source) > 0 {
		start := strings.Index(source, "<x-")
		if start < 0 {
			output.WriteString(source)
			break
		}
		output.WriteString(source[:start])
		tagEnd, err := componentTagEnd(source, start)
		if err != nil {
			return "", err
		}
		tag, err := parseComponentTag(source[start+1 : tagEnd])
		if err != nil {
			return "", err
		}
		name := tag.name
		if !strings.Contains(name, "::") {
			name = l.aliases[name]
		}
		component, ok := l.definitions[name]
		if !ok {
			return "", fmt.Errorf("components: no component registered as %q", tag.name)
		}
		source = source[tagEnd+1:]
		var slot string
		if !tag.selfClosing {
			closing, next, err := componentClose(source, tag.tagName)
			if err != nil {
				return "", err
			}
			slot, err = l.Compile(source[:closing])
			if err != nil {
				return "", err
			}
			source = source[next:]
		}
		props, attrs := map[string]string{}, map[string]string{}
		for key, value := range tag.attributes {
			if field, ok := component.props[strings.ToLower(htmlAttributeField(key))]; ok {
				props[field] = value
			} else {
				attrs[key] = value
			}
		}
		expression, err := componentExpression(name, props, attrs, slot)
		if err != nil {
			return "", err
		}
		output.WriteString(expression)
	}
	return output.String(), nil
}

// Files returns a filesystem that compiles component tags as templates are read.
func (l *Library) Files(files fs.FS) fs.FS {
	return compiledFS{files: goHTMLFS{files: files}, library: l}
}

// goHTMLFS exposes physical *.go.html files as logical *.html templates.
// Go's html/template package and Laravel's view registry both use the latter
// as the template extension; keeping the source suffix out of the logical
// path also keeps view and component names free of implementation extensions.
type goHTMLFS struct{ files fs.FS }

func (f goHTMLFS) Open(name string) (fs.File, error) {
	file, err := f.files.Open(name)
	if err == nil {
		return file, nil
	}
	if !errors.Is(err, fs.ErrNotExist) || !strings.HasSuffix(name, ".html") || strings.HasSuffix(name, ".go.html") {
		return nil, err
	}
	return f.files.Open(strings.TrimSuffix(name, ".html") + ".go.html")
}

func (f goHTMLFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(f.files, name)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(entries))
	for i, entry := range entries {
		logical := entry.Name()
		if strings.HasSuffix(logical, ".go.html") {
			logical = strings.TrimSuffix(logical, ".go.html") + ".html"
			entries[i] = renamedEntry{DirEntry: entry, name: logical}
		}
		if seen[logical] {
			return nil, fmt.Errorf("components: multiple files resolve to template %q", path.Join(name, logical))
		}
		seen[logical] = true
	}
	return entries, nil
}

type renamedEntry struct {
	fs.DirEntry
	name string
}

func (e renamedEntry) Name() string { return e.name }

type compiledFS struct {
	files   fs.FS
	library *Library
}

func (f compiledFS) Open(name string) (fs.File, error) {
	file, err := f.files.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	if info.IsDir() || !strings.HasSuffix(name, ".html") {
		return file, nil
	}

	source, err := io.ReadAll(file)
	_ = file.Close()
	if err != nil {
		return nil, err
	}
	compiled, err := f.library.Compile(string(source))
	if err != nil {
		return nil, fmt.Errorf("components: compile %s: %w", name, err)
	}

	return compiledFile{Reader: bytes.NewReader([]byte(compiled)), info: info}, nil
}

func (f compiledFS) ReadDir(name string) ([]fs.DirEntry, error) {
	return fs.ReadDir(f.files, name)
}

type compiledFile struct {
	*bytes.Reader
	info fs.FileInfo
}

func (f compiledFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (compiledFile) Close() error                 { return nil }

type componentTag struct {
	name        string
	tagName     string
	attributes  map[string]string
	selfClosing bool
}

func parseComponentTag(source string) (componentTag, error) {
	tag := componentTag{attributes: map[string]string{}}
	if !strings.HasPrefix(source, "x-") {
		return tag, fmt.Errorf("components: invalid component tag %q", source)
	}
	position := 2
	for position < len(source) && isComponentName(source[position]) {
		position++
	}
	tag.tagName = source[:position]
	pathName := strings.TrimPrefix(tag.tagName, "x-")
	namespace, name, ok := strings.Cut(pathName, ":")
	if !ok {
		name = pathName
		if name == "" {
			return tag, fmt.Errorf("components: invalid component tag <%s>", tag.tagName)
		}
		tag.name = name
	} else {
		if namespace == "" || name == "" {
			return tag, fmt.Errorf("components: invalid namespaced component tag <%s>", tag.tagName)
		}
		tag.name = namespace + "::" + name
	}
	for position < len(source) {
		position = skipComponentSpace(source, position)
		if position >= len(source) {
			break
		}
		if source[position] == '/' {
			tag.selfClosing = true
			position++
			continue
		}
		start := position
		for position < len(source) && isComponentAttribute(source[position]) {
			position++
		}
		if start == position {
			return tag, fmt.Errorf("components: invalid attribute in <%s>", tag.tagName)
		}
		key := source[start:position]
		position = skipComponentSpace(source, position)
		if position >= len(source) || source[position] != '=' {
			tag.attributes[key] = "true"
			continue
		}
		position = skipComponentSpace(source, position+1)
		if position >= len(source) || source[position] != '\'' && source[position] != '"' {
			return tag, fmt.Errorf("components: attribute %q in <%s> must be quoted", key, tag.tagName)
		}
		quote := source[position]
		position++
		start = position
		for position < len(source) && source[position] != quote {
			position++
		}
		if position == len(source) {
			return tag, fmt.Errorf("components: unclosed attribute %q in <%s>", key, tag.tagName)
		}
		value := source[start:position]
		position++
		if strings.Contains(value, "{{") {
			trimmed := strings.TrimSpace(value)
			if strings.HasPrefix(trimmed, "{{") && strings.HasSuffix(trimmed, "}}") && strings.Count(trimmed, "{{") == 1 {
				value = "\x00" + strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(trimmed, "{{"), "}}"))
			} else {
				return tag, fmt.Errorf("components: use one complete Go-template action for dynamic attribute %q", key)
			}
		}
		tag.attributes[key] = value
	}
	return tag, nil
}

func componentTagEnd(source string, start int) (int, error) {
	var quote byte
	for index := start; index < len(source); index++ {
		char := source[index]
		if quote != 0 {
			if char == quote {
				quote = 0
			}
			continue
		}
		if char == '\'' || char == '"' {
			quote = char
		} else if char == '>' {
			return index, nil
		}
	}
	return 0, fmt.Errorf("components: unclosed component tag")
}

func componentClose(source, wanted string) (int, int, error) {
	depth := 1
	for position := 0; position < len(source); {
		next := strings.Index(source[position:], "<x-")
		end := strings.Index(source[position:], "</x-")
		if end >= 0 && (next < 0 || end < next) {
			start := position + end
			close := strings.IndexByte(source[start:], '>')
			if close < 0 {
				return 0, 0, fmt.Errorf("components: unclosed component end tag")
			}
			close += start
			name := strings.TrimSpace(source[start+2 : close])
			if name == wanted {
				depth--
				if depth == 0 {
					return start, close + 1, nil
				}
			}
			position = close + 1
			continue
		}
		if next < 0 {
			break
		}
		start := position + next
		close, err := componentTagEnd(source, start)
		if err != nil {
			return 0, 0, err
		}
		tag, err := parseComponentTag(source[start+1 : close])
		if err != nil {
			return 0, 0, err
		}
		if tag.tagName == wanted && !tag.selfClosing {
			depth++
		}
		position = close + 1
	}
	return 0, 0, fmt.Errorf("components: <%s> has no closing tag", wanted)
}

func componentExpression(name string, props, attrs map[string]string, slot string) (string, error) {
	propArgs, err := bagExpression(props)
	if err != nil {
		return "", err
	}
	attrArgs, err := bagExpression(attrs)
	if err != nil {
		return "", err
	}
	return "{{component " + strconv.Quote(name) + " (componentBag" + propArgs + ") (componentBag" + attrArgs + ") " + strconv.Quote(slot) + " .}}", nil
}

func bagExpression(values map[string]string) (string, error) {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var output strings.Builder
	for _, key := range keys {
		output.WriteByte(' ')
		output.WriteString(strconv.Quote(key))
		output.WriteByte(' ')
		value := values[key]
		if strings.HasPrefix(value, "\x00") {
			output.WriteString(strings.TrimPrefix(value, "\x00"))
		} else {
			output.WriteString(strconv.Quote(value))
		}
	}
	return output.String(), nil
}

func htmlAttributeField(name string) string {
	parts := strings.Split(name, "-")
	for index, part := range parts {
		if part != "" {
			parts[index] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}

func skipComponentSpace(source string, position int) int {
	for position < len(source) && (source[position] == ' ' || source[position] == '\n' || source[position] == '\r' || source[position] == '\t') {
		position++
	}
	return position
}

func isComponentName(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '-' || char == '_' || char == ':' || char == '.' || char == '/'
}

func isComponentAttribute(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '-' || char == '_' || char == ':'
}
