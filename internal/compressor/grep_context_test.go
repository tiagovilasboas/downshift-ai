// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

// grepContextFixture is `grep -rn -C1 Retry internal/` over two files: two
// blocks in the first file, one in the second, with grep's `--` separators.
const grepContextFixture = `internal/billing/invoice_retry.go-41-	// schedule the next attempt
internal/billing/invoice_retry.go:42:	next := policy.Retry(attempt)
internal/billing/invoice_retry.go-43-	if next.IsZero() {
--
internal/billing/invoice_retry.go-88-func (s *Scheduler) drain() {
internal/billing/invoice_retry.go:89:	for _, job := range s.Retry.Pending() {
internal/billing/invoice_retry.go-90-		s.run(job)
--
internal/billing/webhook_client.go-12-
internal/billing/webhook_client.go:13:// Retry wraps every outbound call.
internal/billing/webhook_client.go-14-type Retry struct {
`

const grepContextGolden = `internal/billing/invoice_retry.go:
  41-	// schedule the next attempt
  42:	next := policy.Retry(attempt)
  43-	if next.IsZero() {
  --
  88-func (s *Scheduler) drain() {
  89:	for _, job := range s.Retry.Pending() {
  90-		s.run(job)
--
internal/billing/webhook_client.go:
  12-
  13:// Retry wraps every outbound call.
  14-type Retry struct {
`

func TestGroupGrepContextGolden(t *testing.T) {
	got, ok := GroupGrepContext([]byte(grepContextFixture))
	if !ok {
		t.Fatal("context output not grouped")
	}
	if string(got) != grepContextGolden {
		t.Fatalf("got:\n%s\nwant:\n%s", got, grepContextGolden)
	}
}

func TestGroupGrepContextLossless(t *testing.T) {
	cases := map[string]string{
		"golden fixture": grepContextFixture,
		// A path holding `-N-` splits only where the match path ends.
		"dash digits in path": strings.Repeat("web/v-2-api/route-3-handlers.ts-7-import { db } from './db'\n"+
			"web/v-2-api/route-3-handlers.ts:8:export const handler = db.query('select 1')\n"+
			"web/v-2-api/route-3-handlers.ts-9-export default handler\n--\n", 3),
		// Error and panic lines are rows like any other: kept whole.
		"danger words kept": "cmd/app/main.go-20-func main() {\n" +
			"cmd/app/main.go:21:\tpanic(\"fatal: config missing\")\n" +
			"cmd/app/main.go-22-\tlog.Fatal(err) // error path\n--\n" +
			"cmd/app/main.go-60-\tif err != nil {\n" +
			"cmd/app/main.go:61:\t\tpanic(err)\n" +
			"cmd/app/main.go-62-\t}\n",
		// head cut the stream: the last rows are context of a file whose
		// match line never printed, so they stay verbatim.
		"head-cut trailing context": grepContextFixture + "--\ninternal/billing/zz_unmatched.go-3-package billing\n",
		// The same file again after another one gets a second header.
		"path seen twice": strings.NewReplacer("A", "services/ledger/reconcile.go", "B", "services/ledger/export.go").Replace(
			"A-1-one\nA:2:two match\n--\nB:5:five match\nB-6-six\n--\nA-9-nine\nA:10:ten match\n"),
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			got, ok := GroupGrepContext([]byte(in))
			if !ok {
				t.Fatal("not grouped")
			}
			if len(got) >= len(in) {
				t.Fatalf("no saving: %d >= %d", len(got), len(in))
			}
			if back := decodeGrepContext(string(got)); back != in {
				t.Fatalf("round trip differs:\n%s\n---\n%s", back, in)
			}
		})
	}
}

func TestGroupGrepContextRefuses(t *testing.T) {
	cases := map[string]string{
		"empty":            "",
		"match rows only":  "internal/a/one.go:3:return x\ninternal/a/one.go:9:return y\ninternal/a/two.go:4:return z\n",
		"single file, -n":  "41-\t// schedule\n42:\tnext := policy.Retry(attempt)\n43-\tif next.IsZero() {\n--\n88-func drain() {\n89:\tfor range s.Retry {\n",
		"carriage return":  strings.ReplaceAll(grepContextFixture, "\n", "\r\n"),
		"indented line":    grepContextFixture + "  trailing note\n",
		"mostly prose":     "Found these:\n" + "internal/a.go-1-x\ninternal/a.go:2:y\n" + strings.Repeat("some summary sentence here\n", 4),
		"no gain (1 row)":  "a.go-1-x\na.go:2:y\n--\nb.go:3:z\n--\nc.go-4-w\nc.go:5:v\n",
		"no match path":    "a.go-1-x\n--\nb.go-3-z\n",
		"separator only":   "--\n--\n",
		"unnumbered rows":  "internal/a.go-x := 1\ninternal/a.go:y := 2\n--\ninternal/a.go-z := 3\n",
		"path without dot": "Makefile-1-all:\nMakefile:2:\tgo build ./...\nMakefile-3-test:\n",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if got, ok := GroupGrepContext([]byte(in)); ok {
				t.Fatalf("grouped unexpectedly:\n%s", got)
			}
		})
	}
}
