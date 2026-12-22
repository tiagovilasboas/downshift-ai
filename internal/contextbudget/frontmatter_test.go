// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

func TestFrontmatterStripsInlineComments(t *testing.T) {
	doc := []byte(`---
name: alpha # trailing comment
description: "keeps # inside quotes" # outer comment
paths: [] # empty list
note: foo#bar # kept without space before hash
---
body
`)
	fm := frontmatter(doc)
	if fm["name"] != "alpha" {
		t.Fatalf("name = %q, want alpha", fm["name"])
	}
	if fm["description"] != "keeps # inside quotes" {
		t.Fatalf("description = %q", fm["description"])
	}
	if fm["note"] != "foo#bar" {
		t.Fatalf("note = %q, want foo#bar", fm["note"])
	}
	if conditional(fm) {
		t.Fatalf("paths: [] should not make rule conditional: %+v", fm)
	}
}

func TestFrontmatterEmptyYAMLLiterals(t *testing.T) {
	for _, lit := range []string{"[]", "{}", "null", "~"} {
		doc := []byte("---\npaths: " + lit + "\nglobs: " + lit + "\ndescription: rule desc\n---\n")
		fm := frontmatter(doc)
		if conditional(fm) {
			t.Errorf("literal %q treated as conditional", lit)
		}
		load := core.RuleActivation{Key: "alwaysApply", Always: "true", ListedUnless: "globs"}
		if got := ruleBytes(doc, 100, load); got != int64(len("rule desc")) {
			t.Errorf("ListedUnless with %q: got %d bytes, want %d", lit, got, len("rule desc"))
		}
	}
}
