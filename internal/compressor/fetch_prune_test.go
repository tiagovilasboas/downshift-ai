// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestPruneFetch_HTML(t *testing.T) {
	raw := `<!DOCTYPE html>
<html>
<head>
<title>Service Docs</title>
<style>body { color: #111; margin: 0; padding: 0; font-family: sans-serif; }` + strings.Repeat(" .c{a:1}", 20) + `</style>
<script>
const bundle = "` + strings.Repeat("abcdefgh", 30) + `";
console.log("ERROR: upstream token expired");
</script>
</head>
<body>
<nav><a href="/home">Home</a><a href="/docs">Docs</a><a href="/pricing">Pricing</a></nav>
<svg width="100" height="100"><circle cx="50" cy="50" r="40"/></svg>
<noscript>Please enable JavaScript to view all widgets.</noscript>
<main>
<h1>API Reference</h1>
<p>Read the <a href="https://example.test/auth">auth guide</a> before calling the endpoint.</p>
</main>
</body>
</html>`

	out, ok := PruneFetch([]byte(raw))
	if !ok {
		t.Fatalf("expected HTML to be pruned")
	}
	got := string(out)
	if len(got) >= len(raw) {
		t.Fatalf("expected pruned output smaller than raw: %d >= %d", len(got), len(raw))
	}
	for _, want := range []string{
		"title: Service Docs",
		"# API Reference",
		"[auth guide](https://example.test/auth)",
		`console.log("ERROR: upstream token expired");`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in pruned HTML:\n%s", want, got)
		}
	}
	for _, drop := range []string{"const bundle", "font-family: sans-serif", "Pricing", "<svg", "<circle", "Please enable JavaScript"} {
		if strings.Contains(got, drop) {
			t.Errorf("unexpected dropped fragment %q in pruned HTML:\n%s", drop, got)
		}
	}
}

func TestPruneFetch_Markdown(t *testing.T) {
	fence := "```go\nfunc   keepSpaces()  {\n\n\tfmt.Println(\"verbatim\")\n}\n```"
	raw := strings.Join([]string{
		"# Package Guide",
		"[![build](https://img.shields.io/badge/build-passing-brightgreen)](https://ci.example.test)",
		"[![cov](https://codecov.io/gh/org/repo/branch/main/graph/badge.svg)](https://codecov.io)",
		"<!-- hidden maintainer note " + strings.Repeat("x", 120) + " -->",
		"",
		"",
		"",
		"# Package Guide",
		"",
		"Introduction paragraph with enough context to exceed the minimum fetch prune size.",
		strings.Repeat("Detailed documentation line covering flags, inputs, outputs, and examples.\n", 4),
		"",
		"",
		fence,
		"",
		"| Name | Value |",
		"| --- | --- |",
		"| mode | strict |",
	}, "\n")

	out, ok := PruneFetch([]byte(raw))
	if !ok {
		t.Fatalf("expected Markdown to be pruned")
	}
	got := string(out)
	if strings.Contains(got, "img.shields.io") || strings.Contains(got, "codecov.io") || strings.Contains(got, "hidden maintainer note") {
		t.Errorf("comment or badge leaked:\n%s", got)
	}
	if strings.Contains(got, "\n\n\n") {
		t.Errorf("consecutive blank lines leaked:\n%s", got)
	}
	if !strings.Contains(got, fence) {
		t.Errorf("code fence not preserved verbatim:\n%s", got)
	}
	if !strings.Contains(got, "| mode | strict |") {
		t.Errorf("table not preserved:\n%s", got)
	}
}

func TestPruneFetch_JSON(t *testing.T) {
	items := make([]map[string]any, 0, 25)
	for i := 0; i < 25; i++ {
		items = append(items, map[string]any{
			"id":           i + 1,
			"node_id":      fmt.Sprintf("MDQ6SXNzdWU%05d", i),
			"html_url":     fmt.Sprintf("https://github.com/org/repo/issues/%d", i),
			"comments_url": fmt.Sprintf("https://api.github.com/repos/org/repo/issues/%d/comments", i),
			"title":        fmt.Sprintf("Issue %d", i),
		})
	}
	raw, err := json.Marshal(items)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < JSONPruneMinBytes {
		t.Fatalf("fixture too small: %d", len(raw))
	}

	out, ok := PruneFetch(raw)
	if !ok {
		t.Fatalf("expected JSON >= JSONPruneMinBytes to be pruned")
	}
	got := string(out)
	if len(got) >= len(raw) {
		t.Fatalf("did not shrink: %d >= %d", len(got), len(raw))
	}
	if strings.Contains(got, "node_id") || strings.Contains(got, "comments_url") {
		t.Errorf("noisy JSON metadata leaked:\n%s", got)
	}
	if !strings.Contains(got, "more items") {
		t.Errorf("expected array truncation marker in:\n%s", got)
	}
}

func TestPruneFetch_SmallAndNoGain(t *testing.T) {
	small := []byte("# Short doc\n\n<!-- comment -->\nBody.\n")
	if out, ok := PruneFetch(small); ok || out != nil {
		t.Fatalf("expected ok=false for small input (< 512 B), got ok=%v out=%q", ok, out)
	}

	// >= 512 B plain text with only 1 tiny blank-line removal (< 5% and < 128 B saved).
	noGain := []byte(strings.Repeat("word ", 120) + "\n\n\n" + strings.Repeat("tail ", 20) + "\n")
	if out, ok := PruneFetch(noGain); ok || out != nil {
		t.Fatalf("expected ok=false when savings < 5%% / 128 B, got ok=%v len=%d", ok, len(out))
	}
}
