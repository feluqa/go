package content

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

func parsePageComponent(source, defaultLocale string) (map[string]string, map[string]map[string]string, string, error) {
	source = strings.TrimSpace(source)
	if !strings.HasPrefix(source, "<x-page") {
		return nil, nil, "", fmt.Errorf("Go-template pages must start with <x-page ...>")
	}
	tagEnd, err := tagEnd(source)
	if err != nil {
		return nil, nil, "", err
	}
	attributes, err := parseAttributes(source[len("<x-page"):tagEnd])
	if err != nil {
		return nil, nil, "", err
	}
	allowed := map[string]bool{"title": true, "description": true, "layout": true, "group": true, "template": true, "order": true, "draft": true, "locales": true, "class": true}
	for key := range attributes {
		if !allowed[key] {
			return nil, nil, "", fmt.Errorf("<x-page> has unknown prop %q", key)
		}
	}
	closing := strings.LastIndex(source, "</x-page>")
	if closing < tagEnd || strings.TrimSpace(source[closing+len("</x-page>"):]) != "" {
		return nil, nil, "", fmt.Errorf("<x-page> must have one closing </x-page> tag at the end of the file")
	}
	body := source[tagEnd+1 : closing]
	if strings.Contains(body, "<x-page") || strings.Contains(body, "</x-page>") {
		return nil, nil, "", fmt.Errorf("<x-page> cannot be nested")
	}
	translations := map[string]map[string]string{}
	for _, key := range []string{"title", "description"} {
		value := attributes[key]
		if value == "" {
			if key == "title" {
				return nil, nil, "", fmt.Errorf("<x-page> requires a title prop")
			}
			continue
		}
		values := map[string]string{}
		if strings.HasPrefix(strings.TrimSpace(value), "{") {
			if err := json.Unmarshal([]byte(value), &values); err != nil {
				return nil, nil, "", fmt.Errorf("<x-page> %s must be text or a JSON locale object: %w", key, err)
			}
		} else {
			values[defaultLocale] = value
		}
		if key == "title" && values[defaultLocale] == "" {
			return nil, nil, "", fmt.Errorf("<x-page> title must include the default locale %q", defaultLocale)
		}
		translations[key] = values
	}
	meta := map[string]string{}
	for _, key := range []string{"layout", "group", "template", "order", "draft", "locales", "class"} {
		if value := attributes[key]; value != "" {
			meta[key] = value
		}
	}
	for key, values := range translations {
		for locale, value := range values {
			meta[key+"."+locale] = value
		}
	}
	return meta, translations, body, nil
}

func tagEnd(source string) (int, error) {
	var quote byte
	for position := 0; position < len(source); position++ {
		char := source[position]
		if quote != 0 {
			if char == quote {
				quote = 0
			}
			continue
		}
		if char == '\'' || char == '"' {
			quote = char
			continue
		}
		if char == '>' {
			return position, nil
		}
	}
	return 0, fmt.Errorf("<x-page> start tag is not closed")
}

func parseAttributes(source string) (map[string]string, error) {
	attributes := map[string]string{}
	for position := 0; position < len(source); {
		position = skipHTMLSpace(source, position)
		if position >= len(source) || source[position] == '/' {
			break
		}
		start := position
		for position < len(source) && isAttributeName(source[position]) {
			position++
		}
		if start == position {
			return nil, fmt.Errorf("<x-page> has an invalid prop near %q", source[position:])
		}
		name := source[start:position]
		position = skipHTMLSpace(source, position)
		if position >= len(source) || source[position] != '=' {
			return nil, fmt.Errorf("<x-page> prop %q needs a value", name)
		}
		position = skipHTMLSpace(source, position+1)
		if position >= len(source) || (source[position] != '\'' && source[position] != '"') {
			return nil, fmt.Errorf("<x-page> prop %q must be quoted", name)
		}
		quote := source[position]
		position++
		start = position
		for position < len(source) && source[position] != quote {
			position++
		}
		if position >= len(source) {
			return nil, fmt.Errorf("<x-page> prop %q has an unclosed value", name)
		}
		if _, duplicate := attributes[name]; duplicate {
			return nil, fmt.Errorf("<x-page> prop %q is repeated", name)
		}
		attributes[name] = html.UnescapeString(source[start:position])
		position++
	}
	return attributes, nil
}

func skipHTMLSpace(source string, position int) int {
	for position < len(source) && (source[position] == ' ' || source[position] == '\n' || source[position] == '\r' || source[position] == '\t') {
		position++
	}
	return position
}

func isAttributeName(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '-' || char == '_'
}
