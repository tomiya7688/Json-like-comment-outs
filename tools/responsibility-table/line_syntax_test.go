package main

import (
	"strings"
	"testing"
)

func TestDocumentedLineResponsibility(t *testing.T) {
	body := "{\n  責務: [\n    AuthManager: 認証を管理する\n  ],\n  Action: []\n}"
	lookup, err := buildSemanticKeyLookup(defaultSemanticKeys())
	if err != nil {
		t.Fatal(err)
	}
	rows, candidate, err := extractResponsibility(body, lookup)
	if err != nil || !candidate || len(rows) != 1 || rows[0].name != "AuthManager" || rows[0].responsibility != "認証を管理する" {
		t.Fatalf("rows=%v candidate=%v err=%v", rows, candidate, err)
	}
}

func TestLineResponsibilityRejectsInvalidEntries(t *testing.T) {
	lookup, err := buildSemanticKeyLookup(defaultSemanticKeys())
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []string{"A:", "A: [", "A: {"} {
		_, candidate, err := extractResponsibility("{\nResponsibility: [\n"+entry+"\n],\n}", lookup)
		if !candidate || err == nil {
			t.Fatalf("entry %q: candidate=%v err=%v", entry, candidate, err)
		}
	}
}

func TestDuplicateAndInvalidSemanticKeys(t *testing.T) {
	for _, data := range []string{`{"SemanticKeys":{},"semantickeys":{}}`, `{"Responsibility":null}`} {
		config, err := decodeSemanticKeys([]byte(data))
		if err == nil {
			_, err = buildSemanticKeyLookup(config)
		}
		if err == nil {
			t.Fatalf("accepted %s", data)
		}
	}
	lookup, err := buildSemanticKeyLookup(map[string][]string{" Responsibility ": {"Role"}})
	if err != nil || !strings.EqualFold(lookup["role"], "Responsibility") {
		t.Fatalf("lookup=%v err=%v", lookup, err)
	}
	if _, _, err := extractResponsibility(`{"Responsibility":{"A":"first","A":"second"}}`, lookup); err == nil {
		t.Fatal("accepted duplicate member")
	}
}

func TestLineResponsibilityIgnoresNestedKeysAndAllowsBrackets(t *testing.T) {
	lookup, err := buildSemanticKeyLookup(defaultSemanticKeys())
	if err != nil {
		t.Fatal(err)
	}
	body := "{\nUnknown: {\nResponsibility: [\nA: nested\n],\n},\nResponsibility: [\nB: handles [] and {}\n],\n}"
	rows, candidate, err := extractResponsibility(body, lookup)
	if err != nil || !candidate || len(rows) != 1 || rows[0].name != "B" || rows[0].responsibility != "handles [] and {}" {
		t.Fatalf("rows=%v candidate=%v err=%v", rows, candidate, err)
	}
}
func TestResponsibilityWithLargeUnknownNumber(t *testing.T) {
	lookup, err := buildSemanticKeyLookup(defaultSemanticKeys())
	if err != nil {
		t.Fatal(err)
	}
	rows, candidate, err := extractResponsibility(`{"Unknown":1e1000,"Responsibility":{"A":"text"}}`, lookup)
	if err != nil || !candidate || len(rows) != 1 {
		t.Fatalf("rows=%v candidate=%v err=%v", rows, candidate, err)
	}
}
