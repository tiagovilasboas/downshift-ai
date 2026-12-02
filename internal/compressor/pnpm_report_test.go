// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const pnpmOutdatedTable = `┌──────────────┬─────────┬─────────┐
│ Package      │ Current │ Latest  │
├──────────────┼─────────┼─────────┤
│ minimist     │ 1.2.0   │ 1.2.8   │
├──────────────┼─────────┼─────────┤
│ eslint (dev) │ 8.0.0   │ 10.16.0 │
└──────────────┴─────────┴─────────┘
`

func TestPnpmOutdatedKeepsEveryRowWithoutBorders(t *testing.T) {
	r := CompressCommandOutput([]byte(pnpmOutdatedTable), FormatPnpmOutdated, 1)
	if !r.Applied {
		t.Fatalf("not compacted: %s", r.Reason)
	}
	want := "Package  Current  Latest\nminimist  1.2.0  1.2.8\neslint (dev)  8.0.0  10.16.0\n"
	if string(r.Output) != want {
		t.Errorf("got:\n%s\nwant:\n%s", r.Output, want)
	}
}

const pnpmAuditReport = ` WARN  Issue while reading audit cache
┌─────────────────────┬──────────────────────────────────────────┐
│ high                │ qs vulnerable to Prototype Pollution and │
│                     │ more                                     │
├─────────────────────┼──────────────────────────────────────────┤
│ Package             │ qs                                       │
├─────────────────────┼──────────────────────────────────────────┤
│ Vulnerable versions │ >=6.5.0 <6.5.3                           │
├─────────────────────┼──────────────────────────────────────────┤
│ Patched versions    │ >=6.5.3                                  │
├─────────────────────┼──────────────────────────────────────────┤
│ Paths               │ . > express@4.16.0 > qs@6.5.1            │
│                     │                                          │
│                     │ . > qs@6.5.1                             │
├─────────────────────┼──────────────────────────────────────────┤
│ Advisory source     │ npm                                      │
├─────────────────────┼──────────────────────────────────────────┤
│ More info           │ https://github.com/advisories/GHSA-x     │
└─────────────────────┴──────────────────────────────────────────┘
1 vulnerabilities found
Severity: 1 high
`

func TestPnpmAuditOneLinePerAdvisoryKeepsEveryField(t *testing.T) {
	r := CompressCommandOutput([]byte(pnpmAuditReport), FormatPnpmAudit, 1)
	if !r.Applied {
		t.Fatalf("not compacted: %s", r.Reason)
	}
	want := " WARN  Issue while reading audit cache\n" +
		"high qs: qs vulnerable to Prototype Pollution and more | vulnerable >=6.5.0 <6.5.3 | patched >=6.5.3 | " +
		"paths . > express@4.16.0 > qs@6.5.1; . > qs@6.5.1 | Advisory source: npm | https://github.com/advisories/GHSA-x\n" +
		"1 vulnerabilities found\nSeverity: 1 high\n"
	if string(r.Output) != want {
		t.Errorf("got:\n%s\nwant:\n%s", r.Output, want)
	}
}

func TestPnpmReportsStayRawOnAnUnknownShape(t *testing.T) {
	notSeverity := strings.Replace(pnpmAuditReport, "│ high                │", "│ urgent              │", 1)
	openBox := strings.TrimSuffix(pnpmOutdatedTable, "└──────────────┴─────────┴─────────┘\n")
	stray := strings.Replace(pnpmOutdatedTable, "├──────────────┼─────────┼─────────┤\n│ eslint", "stray line\n│ eslint", 1)
	for _, c := range []struct {
		in string
		f  Format
	}{
		{"No known vulnerabilities found\n", FormatPnpmAudit},
		{notSeverity, FormatPnpmAudit},
		{" ERR_PNPM_NO_IMPORTER_MANIFEST_FOUND  No package.json was found in \"/tmp/project\".\n", FormatPnpmOutdated},
		{openBox, FormatPnpmOutdated},
		{stray, FormatPnpmOutdated},
	} {
		if r := CompressCommandOutput([]byte(c.in), c.f, 1); r.Applied {
			t.Errorf("%s compacted %q to %q", c.f, c.in, r.Output)
		}
	}
}
