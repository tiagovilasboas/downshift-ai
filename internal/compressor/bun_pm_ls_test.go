// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"reflect"
	"testing"
)

// The tree drawing becomes indentation, a run of childless packages of one
// scope at one level shares a line, and bun's own scope groups (--all) read
// as the same packages.
func TestCompressBunPmLs(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"flat",
			"/home/user/app node_modules (5)\n" +
				"├── @eslint/js@9.10.0\n" +
				"├── @radix-ui/react-accordion@1.2.0\n" +
				"├── @radix-ui/react-avatar@1.1.0\n" +
				"├── react@18.3.1\n" +
				"└── zod@3.23.8\n",
			"/home/user/app node_modules (5)\n" +
				"@eslint/js@9.10.0\n" +
				"@radix-ui/{react-accordion@1.2.0,react-avatar@1.1.0}\n" +
				"react@18.3.1\n" +
				"zod@3.23.8\n"},
		{"all, nested and bun groups",
			"/home/user/app node_modules\n" +
				"├── @esbuild/\n" +
				"  darwin-arm64@0.25.0\n" +
				"  linux-x64@0.25.0\n" +
				"├── @isaacs/cliui@8.0.2\n" +
				"│   └── strip-ansi@7.1.0\n" +
				"│       └── ansi-regex@6.1.0\n" +
				"├── @radix-ui/react-dialog@1.1.1\n" +
				"├── @radix-ui/react-menu@2.1.1\n" +
				"│   ├── @radix-ui/react-portal@1.1.1\n" +
				"│   └── @radix-ui/react-presence@1.1.0\n" +
				"└── zod@3.23.8\n",
			"/home/user/app node_modules\n" +
				"@esbuild/{darwin-arm64@0.25.0,linux-x64@0.25.0}\n" +
				"@isaacs/cliui@8.0.2\n" +
				"  strip-ansi@7.1.0\n" +
				"    ansi-regex@6.1.0\n" +
				"@radix-ui/react-dialog@1.1.1\n" +
				"@radix-ui/react-menu@2.1.1\n" +
				"  @radix-ui/{react-portal@1.1.1,react-presence@1.1.0}\n" +
				"zod@3.23.8\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ok, why := compressBunPmLs([]byte(c.in))
			if !ok || string(out) != c.want || !IsLosslessReason(why) {
				t.Fatalf("ok=%v (%s)\n%s\nwant:\n%s", ok, why, out, c.want)
			}
			a, _ := BunPmLsEntries([]byte(c.in))
			b, _ := BunPmLsEntries(out)
			if !reflect.DeepEqual(a, b) {
				t.Fatalf("packages differ:\n%v\n%v", a, b)
			}
		})
	}
}

func TestCompressBunPmLsStaysRaw(t *testing.T) {
	for _, in := range []string{
		// No header.
		"├── react@18.3.1\n└── zod@3.23.8\n",
		// A warning between the rows.
		"/home/user/app node_modules (2)\n├── react@18.3.1\nwarn: lockfile is out of date\n└── zod@3.23.8\n",
		// A scope group with no member.
		"/home/user/app node_modules\n├── @esbuild/\n└── zod@3.23.8\n",
		// A member row with no group.
		"/home/user/app node_modules\n├── react@18.3.1\n  zod@3.23.8\n",
		// A row that is not name@version.
		"/home/user/app node_modules (1)\n└── react\n",
		// Nothing but the header.
		"/home/user/app node_modules (0)\n",
	} {
		if out, ok, _ := compressBunPmLs([]byte(in)); ok || string(out) != in {
			t.Errorf("compacted %q:\n%s", in, out)
		}
	}
}
