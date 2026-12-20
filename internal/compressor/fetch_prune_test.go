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

func TestPruneFetch_ElidesBase64(t *testing.T) {
	blob := strings.Repeat("iVBORw0KGgoAAAANSUhEUgAA", 80) // 1920 bytes (>= 1.5 KB)
	if len(blob) < 1536 {
		t.Fatalf("blob must be >= 1.5 KB, got %d", len(blob))
	}

	t.Run("html", func(t *testing.T) {
		raw := "<!DOCTYPE html><html><head><title>Image Report</title></head><body>" +
			"<h1>Preview</h1><p>data:image/png;base64," + blob + "</p><p>Build succeeded.</p>" +
			"</body></html>"
		out, ok := PruneFetch([]byte(raw))
		if !ok {
			t.Fatalf("expected HTML with base64 blob to be pruned")
		}
		got := string(out)
		if strings.Contains(got, blob[:64]) {
			t.Errorf("base64 blob leaked in HTML output:\n%s", got)
		}
		for _, want := range []string{"title: Image Report", "# Preview", "[base64 image/png,", "Build succeeded."} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in HTML output:\n%s", want, got)
			}
		}
	})

	t.Run("markdown", func(t *testing.T) {
		raw := "# Spec\n\nArchitecture summary.\n\n![diagram](data:image/png;base64," + blob + ")\n\nEnd of section.\n"
		out, ok := PruneFetch([]byte(raw))
		if !ok {
			t.Fatalf("expected Markdown with base64 blob to be pruned")
		}
		got := string(out)
		if strings.Contains(got, blob[:64]) {
			t.Errorf("base64 blob leaked in Markdown output:\n%s", got)
		}
		for _, want := range []string{"# Spec", "Architecture summary.", "[base64 image/png,", "End of section."} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in Markdown output:\n%s", want, got)
			}
		}
	})

	t.Run("plain text without markdown savings", func(t *testing.T) {
		// > 40 KB steady text so eliding a ~1.9 KB blob saves < 5%, verifying blobs > 0 still returns true.
		raw := strings.Repeat("log line with steady payload data\n", 1200) +
			"attachment: data:application/octet-stream;base64," + blob + "\n" +
			"final status: ready\n"
		out, ok := PruneFetch([]byte(raw))
		if !ok {
			t.Fatalf("expected plain text with base64 blob to be pruned even under 5%% savings")
		}
		got := string(out)
		if strings.Contains(got, blob[:64]) {
			t.Errorf("base64 blob leaked in plain text output")
		}
		for _, want := range []string{"[base64 application/octet-stream,", "final status: ready"} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in plain text output", want)
			}
		}
	})

	t.Run("json", func(t *testing.T) {
		raw, err := json.Marshal(map[string]any{
			"id":         7,
			"title":      "Capture",
			"status":     "ok",
			"screenshot": "data:image/png;base64," + blob,
		})
		if err != nil {
			t.Fatal(err)
		}
		out, ok := PruneFetch(raw)
		if !ok {
			t.Fatalf("expected JSON with base64 blob to be pruned")
		}
		if !json.Valid(out) {
			t.Fatalf("pruned JSON is invalid:\n%s", out)
		}
		got := string(out)
		if strings.Contains(got, blob[:64]) {
			t.Errorf("base64 blob leaked in JSON output:\n%s", got)
		}
		for _, want := range []string{`"title":"Capture"`, `"status":"ok"`, "[base64 image/png,"} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in JSON output:\n%s", want, got)
			}
		}
	})
}
