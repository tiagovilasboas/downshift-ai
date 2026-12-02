// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

// A failed vite build prints its error and the bundler's stack on stderr;
// npm run build and vite build drop the node_modules frames, keep the
// diagnostic and point at the stored original.
func TestCompactHeld_FailedViteBuildOnStderr(t *testing.T) {
	raw := "\n> shop-web@1.4.0 build\n> vite build\n\n" +
		"vite v6.4.3 building for production...\ntransforming...\n✓ 18 modules transformed.\n✗ Build failed in 38ms\nerror during build:\n" +
		"Could not resolve \"./missing.js\" from \"src/main.js\"\nfile: /home/dev/shop-web/src/main.js\n" +
		"    at getRollupError (file:///home/dev/shop-web/node_modules/rollup/dist/es/shared/parseAst.js:319:41)\n" +
		"    at error (file:///home/dev/shop-web/node_modules/rollup/dist/es/shared/parseAst.js:315:42)\n" +
		"    at file:///home/dev/shop-web/node_modules/rollup/dist/es/shared/node-entry.js:22147:26\n"
	keep := func([]byte) (string, bool) { return "abc123def456", true }
	for _, tc := range []struct {
		argv   []string
		family Family
	}{
		{[]string{"npm", "run", "build"}, FamilyNpmBuild},
		{[]string{"vite", "build"}, FamilyViteBuild},
	} {
		h := compactHeld(tc.argv, []byte(raw), tc.family, 1, true, keep, nil, false, balanceConfig{})
		out := string(h.out)
		if !h.compacted || !strings.Contains(out, "file: /home/dev/shop-web/src/main.js\n    … 3 node_modules stack frames dropped\n") ||
			strings.Contains(out, "parseAst.js") || !strings.Contains(out, "abc123def456") {
			t.Fatalf("%v: compacted=%v pass=%q\n%s", tc.argv, h.compacted, h.passthrough, out)
		}
	}
}
