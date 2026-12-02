// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateViteGolden = flag.Bool("update-vite-golden", false, "rewrite testdata/failed_vite/*.golden")

// Real `npm run build` transcripts of a failed vite 8 (rolldown) and vite 6
// (rollup) build: the diagnostic stays, the bundler's frames go.
func TestCompressFailedViteBuildGolden(t *testing.T) {
	for _, name := range []string{"rolldown_unresolved", "rollup_unresolved"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join("testdata", "failed_vite")
			in, err := os.ReadFile(filepath.Join(dir, name+".in"))
			if err != nil {
				t.Fatal(err)
			}
			r := CompressFailed(in, FormatViteBuild)
			if !r.Applied {
				t.Fatalf("not compacted: %s", r.Reason)
			}
			golden := filepath.Join(dir, name+".golden")
			if *updateViteGolden {
				if err := os.WriteFile(golden, r.Output, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(r.Output, want) {
				t.Fatalf("got:\n%s", r.Output)
			}
			// Every line but progress, banner and node_modules frames survives,
			// colour aside.
			plain, ok := stripColour(in)
			if !ok {
				t.Fatal("colour not stripped")
			}
			for _, l := range strings.Split(strings.TrimSuffix(string(plain), "\n"), "\n") {
				if viteProgress[l] || strings.HasPrefix(l, "> ") || l == "" ||
					strings.Contains(l, "/node_modules/") || reViteErrorGetter.MatchString(l) || l == "}" {
					continue
				}
				if !bytes.Contains(r.Output, []byte(l+"\n")) {
					t.Errorf("line lost: %q", l)
				}
			}
		})
	}
}

func TestCompressFailedViteBuildKeepsProjectFrames(t *testing.T) {
	in := "vite v6.4.3 building for production...\ntransforming...\n✗ Build failed in 12ms\nerror during build:\nError: boom\n" +
		"    at load (/home/dev/app/vite.config.js:4:9)\n" +
		"    at a (file:///home/dev/app/node_modules/vite/dist/node/chunks/dep.js:1:1)\n" +
		"    at b (file:///home/dev/app/node_modules/vite/dist/node/chunks/dep.js:2:2)\n"
	r := CompressFailed([]byte(in), FormatViteBuild)
	want := "vite v6.4.3 building for production...\n✗ Build failed in 12ms\nerror during build:\nError: boom\n" +
		"    at load (/home/dev/app/vite.config.js:4:9)\n" +
		"    … 2 node_modules stack frames dropped\n"
	if !r.Applied || string(r.Output) != want {
		t.Fatalf("applied=%v reason=%s got:\n%s", r.Applied, r.Reason, r.Output)
	}
}

func TestCompressFailedViteBuildStaysRaw(t *testing.T) {
	head := "vite v8.3.1 building client environment for production...\n✗ Build failed in 9ms\nerror during build:\nError: x\n"
	frame := "    at f (file:///a/node_modules/vite/x.js:1:1)"
	cases := map[string]string{
		"no frames":       head,
		"not failed":      "vite v8.3.1 building client environment for production...\n" + frame + "\n",
		"not vite":        "webpack failed\nerror during build:\n" + frame + "\n",
		"unknown object":  head + frame + " {\n  code: 'X'\n}\n",
		"unclosed object": head + frame + " {\n  errors: [Getter/Setter]\n",
	}
	for name, in := range cases {
		if r := CompressFailed([]byte(in), FormatViteBuild); r.Applied {
			t.Errorf("%s: compacted:\n%s", name, r.Output)
		}
	}
}
