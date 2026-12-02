// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

// viteTranscript builds a vite build transcript with n asset rows; extra
// lines go after "✓ built in".
func viteTranscript(n int, extra ...string) string {
	var b strings.Builder
	b.WriteString("vite v6.2.0 building for production...\ntransforming...\n✓ 42 modules transformed.\nrendering chunks...\ncomputing gzip size...\n")
	b.WriteString("dist/index.html                  0.46 kB │ gzip:  0.30 kB\n")
	for i := 1; i < n; i++ {
		fmt.Fprintf(&b, "dist/assets/font-%02d-Abc123.woff2   %d.00 kB\n", i, 10+i)
	}
	b.WriteString("dist/assets/index-Xy12.css       12.50 kB │ gzip:  3.10 kB\n")
	b.WriteString("dist/assets/index-Zz34.js       143.36 kB │ gzip: 46.11 kB │ map: 410.02 kB\n")
	b.WriteString("✓ built in 1.84s\n")
	for _, l := range extra {
		b.WriteString(l + "\n")
	}
	return b.String()
}

func TestCompressViteBuildFoldsAssets(t *testing.T) {
	in := viteTranscript(10, "(!) Some chunks are larger than 500 kB after minification. Consider:")
	out, ok, reason := compressViteBuild([]byte(in))
	if !ok {
		t.Fatalf("not compacted: %s", reason)
	}
	want := "vite v6.2.0 build ok: 42 modules, 12 files, 291.32 kB in 1.84s\n" +
		"dist/assets/index-Zz34.js 143.36 kB (gzip 46.11 kB)\n" +
		"dist/assets/index-Xy12.css 12.50 kB (gzip 3.10 kB)\n" +
		"dist/index.html 0.46 kB (gzip 0.30 kB)\n" +
		"+9 more files, 135.00 kB: woff2 9\n" +
		"(!) Some chunks are larger than 500 kB after minification. Consider:\n"
	if string(out) != want {
		t.Fatalf("got\n%s\nwant\n%s", out, want)
	}
}

func TestCompressViteBuildDropsScriptBanner(t *testing.T) {
	in := "\n> shop@1.0.0 build\n> vite build\n\n" + viteTranscript(10)
	if !isViteBuild([]byte(in)) {
		t.Fatal("banner hides the vite header")
	}
	out, ok, _ := compressViteBuild([]byte(in))
	if !ok || strings.Contains(string(out), "> ") {
		t.Fatalf("banner kept or not compacted:\n%s", out)
	}
}

func TestCompressViteBuildCapsCodeRows(t *testing.T) {
	var b strings.Builder
	b.WriteString("vite v5.4.1 building for production...\n✓ 9 modules transformed.\n")
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&b, "dist/assets/chunk-%02d.js   %d.00 kB │ gzip: 1.00 kB\n", i, 20-i)
	}
	b.WriteString("✓ built in 900ms\n")
	out, ok, _ := compressViteBuild([]byte(b.String()))
	if !ok {
		t.Fatal("not compacted")
	}
	if got := strings.Count(string(out), ".js "); got != viteBuildCodeRows {
		t.Fatalf("named %d bundles, want %d", got, viteBuildCodeRows)
	}
	if !strings.Contains(string(out), "+8 more files, 36.00 kB: js 8\n") {
		t.Fatalf("smallest bundles not counted:\n%s", out)
	}
}

func TestCompressViteBuildStaysRaw(t *testing.T) {
	cases := map[string]string{
		"failure":      strings.Replace(viteTranscript(10), "✓ built in 1.84s\n", "error during build:\n", 1),
		"no done line": strings.Replace(viteTranscript(10), "✓ built in 1.84s\n", "", 1),
		"small table":  viteTranscript(3),
		"unknown row":  strings.Replace(viteTranscript(10), "font-05-Abc123.woff2 ", "font-05-Abc123.woff2 ?? ", 1),
		"two builds":   viteTranscript(10) + "✓ built in 2.00s\n",
		"colour":       "\x1b[36m" + viteTranscript(10),
		"no final nl":  strings.TrimSuffix(viteTranscript(10), "\n"),
		"not vite":     "webpack 5.90.0 compiled successfully in 812 ms\n",
	}
	for name, in := range cases {
		if out, ok, reason := compressViteBuild([]byte(in)); ok || string(out) != in {
			t.Errorf("%s: compacted (%s)", name, reason)
		}
	}
}
