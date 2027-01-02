package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func loadSemanticKeyLookup(sourceRoot, explicitPath string) (map[string]string, string, error) {
	if explicitPath == "" {
		defaultPath := filepath.Join(sourceRoot, ".json-like-comment-outs", "semantic-keys.json")
		data, err := os.ReadFile(defaultPath)
		if os.IsNotExist(err) {
			lookup, lookupErr := buildSemanticKeyLookup(defaultSemanticKeys())
			return lookup, "", lookupErr
		}
		if err != nil {
			return nil, "", err
		}
		config, err := decodeSemanticKeys(data)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w", defaultPath, err)
		}
		lookup, lookupErr := buildSemanticKeyLookup(config)
		return lookup, defaultPath, lookupErr
	}

	configPath, err := filepath.Abs(explicitPath)
	if err != nil {
		return nil, "", err
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", configPath, err)
	}
	config, err := decodeSemanticKeys(data)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", configPath, err)
	}
	lookup, lookupErr := buildSemanticKeyLookup(config)
	return lookup, configPath, lookupErr
}

func defaultSemanticKeys() map[string][]string {
	return map[string][]string{
		"Responsibility": {"責務", "役割", "Role", "Responsible"},
	}
}

func decodeSemanticKeys(data []byte) (map[string][]string, error) {
	if err := rejectDuplicateMembers(data); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if root == nil {
		return nil, fmt.Errorf("configuration must be a JSON object")
	}

	var config map[string][]string
	wrapperFound := false
	for key, value := range root {
		if strings.EqualFold(key, "SemanticKeys") {
			if wrapperFound {
				return nil, fmt.Errorf("multiple SemanticKeys wrappers")
			}
			wrapperFound = true
			if err := json.Unmarshal(value, &config); err != nil {
				return nil, fmt.Errorf("SemanticKeys must map canonical keys to alias arrays: %w", err)
			}
			if config == nil {
				return nil, fmt.Errorf("SemanticKeys must map canonical keys to alias arrays")
			}
		}
	}
	if config == nil {
		if err := json.Unmarshal(data, &config); err != nil {
			return nil, fmt.Errorf("configuration must map canonical keys to alias arrays: %w", err)
		}
	}
	if config == nil {
		return nil, fmt.Errorf("configuration must not be null")
	}
	return config, nil
}

func buildSemanticKeyLookup(config map[string][]string) (map[string]string, error) {
	keys := make([]string, 0, len(config))
	for canonical := range config {
		keys = append(keys, canonical)
	}
	sort.Strings(keys)

	lookup := make(map[string]string)
	for _, canonical := range keys {
		if config[canonical] == nil {
			return nil, fmt.Errorf("aliases for %q must be an array", canonical)
		}
		aliases := append([]string(nil), config[canonical]...)
		canonical = strings.TrimSpace(canonical)
		canonicalKey := normalizeSemanticKey(canonical)
		if canonicalKey == "" {
			return nil, fmt.Errorf("canonical keys must not be empty")
		}
		if previous, exists := lookup[canonicalKey]; exists && !strings.EqualFold(previous, canonical) {
			return nil, fmt.Errorf("canonical key %q conflicts with %q", canonical, previous)
		}
		lookup[canonicalKey] = canonical

		sort.Strings(aliases)
		for _, alias := range aliases {
			normalized := normalizeSemanticKey(alias)
			if normalized == "" {
				return nil, fmt.Errorf("aliases for %q must not be empty", canonical)
			}
			if previous, exists := lookup[normalized]; exists && !strings.EqualFold(previous, canonical) {
				return nil, fmt.Errorf("alias %q maps to both %q and %q", alias, previous, canonical)
			}
			lookup[normalized] = canonical
		}
	}
	return lookup, nil
}

func normalizeSemanticKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func extractResponsibility(comment string, semanticLookup map[string]string) ([]tableRow, bool, error) {
	body := strings.TrimSpace(comment)
	if !strings.HasPrefix(body, "{") {
		return nil, false, nil
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &object); err != nil {
		if rows, candidate, parseErr := extractLineResponsibility(body, semanticLookup); candidate {
			return rows, true, parseErr
		}
		candidate := mentionsResponsibilityKey(body, semanticLookup)
		if !candidate {
			return nil, false, nil
		}
		return nil, true, fmt.Errorf("invalid JSON comment: %w", err)
	}
	if object == nil {
		return nil, false, nil
	}

	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var value json.RawMessage
	found := false
	for _, key := range keys {
		if strings.EqualFold(semanticLookup[normalizeSemanticKey(key)], "Responsibility") {
			if found {
				return nil, true, fmt.Errorf("multiple keys resolve to Responsibility")
			}
			value = object[key]
			found = true
		}
	}
	if !found {
		return nil, false, nil
	}
	if err := rejectDuplicateMembers([]byte(body)); err != nil {
		return nil, true, err
	}

	trimmedValue := bytes.TrimSpace(value)
	if len(trimmedValue) == 0 || trimmedValue[0] != '{' {
		return nil, true, fmt.Errorf("Responsibility value must be an object")
	}
	var responsibilities map[string]*string
	if err := json.Unmarshal(value, &responsibilities); err != nil {
		return nil, true, fmt.Errorf("Responsibility values must be strings: %w", err)
	}

	names := make([]string, 0, len(responsibilities))
	for name := range responsibilities {
		names = append(names, name)
	}
	sort.Strings(names)
	rows := make([]tableRow, 0, len(names))
	for _, name := range names {
		if responsibilities[name] == nil {
			return nil, true, fmt.Errorf("Responsibility values must be strings: %q is null", name)
		}
		rows = append(rows, tableRow{name: name, responsibility: *responsibilities[name]})
	}
	return rows, true, nil
}

func rejectDuplicateMembers(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var visit func() error
	visit = func() error {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		delim, ok := token.(json.Delim)
		if !ok {
			return nil
		}
		switch delim {
		case '{':
			seen := make(map[string]bool)
			for decoder.More() {
				key, err := decoder.Token()
				if err != nil {
					return err
				}
				name, ok := key.(string)
				if !ok {
					return fmt.Errorf("invalid JSON member name")
				}
				if seen[name] {
					return fmt.Errorf("duplicate JSON member %q", name)
				}
				seen[name] = true
				if err := visit(); err != nil {
					return err
				}
			}
		case '[':
			for decoder.More() {
				if err := visit(); err != nil {
					return err
				}
			}
		}
		_, err = decoder.Token()
		return err
	}
	return visit()
}

func mentionsResponsibilityKey(body string, lookup map[string]string) bool {
	depth := 0
	arrayDepth := 0
	expectKey := false
	for i := 0; i < len(body); {
		switch body[i] {
		case '{':
			if depth == 1 && arrayDepth == 0 && expectKey {
				expectKey = false
			}
			depth++
			if depth == 1 {
				expectKey = true
			}
			i++
		case '}':
			if depth == 0 {
				return false
			}
			depth--
			if depth == 0 {
				return false
			}
			i++
		case '[':
			if depth == 1 && arrayDepth == 0 && expectKey {
				expectKey = false
			}
			arrayDepth++
			i++
		case ']':
			if arrayDepth == 0 {
				return false
			}
			arrayDepth--
			i++
		case ',':
			if depth == 1 && arrayDepth == 0 {
				expectKey = true
			}
			i++
		case '"':
			start := i
			i++
			for i < len(body) && body[i] != '"' {
				if body[i] == '\\' {
					i++
				}
				i++
			}
			if i >= len(body) {
				return false
			}
			i++
			if depth != 1 || arrayDepth != 0 || !expectKey {
				continue
			}
			expectKey = false
			var key string
			if err := json.Unmarshal([]byte(body[start:i]), &key); err != nil {
				continue
			}
			j := i
			for j < len(body) && strings.ContainsRune(" \t\r\n", rune(body[j])) {
				j++
			}
			if j < len(body) && body[j] == ':' && strings.EqualFold(lookup[normalizeSemanticKey(key)], "Responsibility") {
				return true
			}
		default:
			if depth == 1 && arrayDepth == 0 && expectKey && !strings.ContainsRune(" \t\r\n", rune(body[i])) {
				expectKey = false
			}
			i++
		}
	}
	return false
}
