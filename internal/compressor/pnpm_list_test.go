// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

const pnpmListDepth1 = `Legend: production dependency, optional only, dev only

site@0.1.0 /work/site (PRIVATE)

dependencies:
next 15.5.28
├── @next/env 15.5.28
│   └── tslib 2.8.1
└── react 19.3.0 peer
clsx 2.1.1

devDependencies:
@types/react 19.3.0
└── csstype 3.1.3
`

func TestCompressPnpmListCountsTrees(t *testing.T) {
	r := CompressExit([]byte(pnpmListDepth1), ModeSafe, 0)
	if r.Format != FormatPnpmList || !r.Applied {
		t.Fatalf("got %s applied=%v (%s)", r.Format, r.Applied, r.Reason)
	}
	want := "site@0.1.0 /work/site (PRIVATE)\ndependencies:\nnext 15.5.28 (+2)\nclsx 2.1.1\ndevDependencies:\n@types/react 19.3.0 (+1)\n"
	if string(r.Output) != want {
		t.Fatalf("output:\n%s\nwant:\n%s", r.Output, want)
	}
}

func TestCompressPnpmListUnknownLineStaysRaw(t *testing.T) {
	in := pnpmListDepth1 + "ERR_PNPM_BROKEN_MODULES  missing: next/dist\n"
	if r := CompressExit([]byte(in), ModeSafe, 0); r.Applied {
		t.Fatalf("compacted:\n%s", r.Output)
	}
}
