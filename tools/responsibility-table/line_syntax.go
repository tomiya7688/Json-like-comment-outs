package main

import (
	"fmt"
	"strings"
)

// extractLineResponsibility reads the documented unquoted, line-oriented form.
func extractLineResponsibility(body string, lookup map[string]string) ([]tableRow, bool, error) {
	lines := strings.Split(body, "\n")
	if strings.TrimSpace(lines[0]) != "{" {
		return nil, false, nil
	}
	depth := 0
	active := false
	found := false
	seen := make(map[string]bool)
	var rows []tableRow
	for _, raw := range lines[1:] {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if depth == 0 {
			key, value, ok := strings.Cut(line, ":")
			if ok && strings.EqualFold(lookup[normalizeSemanticKey(key)], "Responsibility") {
				if found {
					return nil, true, fmt.Errorf("multiple keys resolve to Responsibility")
				}
				found, active = true, true
				if strings.TrimSpace(value) != "[" {
					return nil, true, fmt.Errorf("Responsibility value must be a list")
				}
				depth = 1
				continue
			}
			if line == "}" {
				return rows, found, nil
			}
			if ok && (strings.TrimSpace(value) == "[" || strings.TrimSpace(value) == "{") {
				depth = 1
			}
			continue
		}
		if line == "]" || line == "]," || (!active && (line == "}" || line == "},")) {
			depth--
			if depth == 0 {
				active = false
			}
			continue
		}
		if !active && (strings.HasSuffix(line, ": [") || strings.HasSuffix(line, ": {")) {
			depth++
			continue
		}
		if active {
			name, value, ok := strings.Cut(line, ":")
			name = strings.TrimSpace(name)
			if !ok || name == "" || strings.ContainsAny(name, "{}[]") || strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), ",")) == "" || isContainerDelimiter(value) {
				return nil, true, fmt.Errorf("invalid Responsibility entry")
			}
			if seen[name] {
				return nil, true, fmt.Errorf("duplicate Responsibility entry %q", name)
			}
			seen[name] = true
			rows = append(rows, tableRow{name: name, responsibility: strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), ","))})
		}
	}
	if found {
		return nil, true, fmt.Errorf("unterminated Responsibility comment")
	}
	return nil, false, nil
}

func isContainerDelimiter(value string) bool {
	value = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), ","))
	return value == "[" || value == "{" || value == "]" || value == "}"
}
