// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

func numberedFetchBody(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "payload row %d with unique data\n", i)
	}
	return b.String()
}

func TestCompactShell_UnallowlistedFetchStoreFree(t *testing.T) {
	const token = "ghp_" + "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	body := "Authorization: Bearer " + token + "\n" + numberedFetchBody(200)

	for _, cmd := range []string{
		`curl -H "Authorization: Bearer my-header-secret" https://example.com/data`,
		`curl -sS https://example.com/data -H Accept:application/json 2>/dev/null`,
		`wget -qO- --header="Authorization: Bearer tok" https://example.com/data`,
	} {
		writes := 0
		keep := func([]byte) (string, bool) { writes++; return "ccr000000001", true }
		in := hookport.ToolOutput{
			Category:  core.CategoryShell,
			Command:   cmd,
			Stdout:    body,
			HasStdout: true,
			ExitCode:  -1,
		}
		res := Compact(allCaps, in, Options{Keep: keep, Balanced: true})
		if !res.Considered || !res.Replaced || !res.Compacted {
			t.Fatalf("%q: expected store-free compaction, got %+v", cmd, res)
		}
		if writes != 0 || res.KeptID != "" {
			t.Errorf("%q: writes=%d kept=%q, want store-free (0 writes, empty KeptID)", cmd, writes, res.KeptID)
		}
		if strings.Contains(res.Output.Stdout, "downshift retrieve") {
			t.Errorf("%q: unexpected retrieve pointer in output:\n%s", cmd, res.Output.Stdout)
		}
		if strings.Contains(res.Output.Stdout, token) {
			t.Errorf("%q: secret leaked in output:\n%s", cmd, res.Output.Stdout)
		}
		if !strings.Contains(res.Output.Stdout, "[redacted]") || !strings.Contains(res.Output.Stdout, "[downshift fetch:") {
			t.Errorf("%q: expected redacted fetch output:\n%s", cmd, res.Output.Stdout)
		}
		if res.EmittedBytes >= res.RawBytes {
			t.Errorf("%q: emitted %d >= raw %d", cmd, res.EmittedBytes, res.RawBytes)
		}
	}
}

func TestCompactShell_UnallowlistedFetchHeadersAndStatusPreserved(t *testing.T) {
	const secret = "supersecretcookie12345"
	body := numberedFetchBody(150)
	resp200 := "HTTP/2 200\r\ncontent-type: text/plain\r\nset-cookie: sid=" + secret + "\r\n\r\n" + body
	resp404 := "HTTP/2 404 Not Found\ncontent-type: text/plain\n\n" + body

	writes := 0
	keep := func([]byte) (string, bool) { writes++; return "ccr000000002", true }

	res200 := Compact(allCaps, hookport.ToolOutput{
		Category:  core.CategoryShell,
		Command:   `curl -i -H "Authorization: Bearer tok" https://example.com/data`,
		Stdout:    resp200,
		HasStdout: true,
		ExitCode:  -1,
	}, Options{Keep: keep, Balanced: true})
	if !res200.Replaced || writes != 0 || res200.KeptID != "" {
		t.Fatalf("200 -i: replaced=%v writes=%d kept=%q", res200.Replaced, writes, res200.KeptID)
	}
	if strings.Contains(res200.Output.Stdout, secret) || !strings.Contains(res200.Output.Stdout, "set-cookie: [redacted]") {
		t.Errorf("200 -i header secret not redacted:\n%s", res200.Output.Stdout)
	}

	res404 := Compact(allCaps, hookport.ToolOutput{
		Category:  core.CategoryShell,
		Command:   `curl -i -H "Authorization: Bearer tok" https://example.com/missing`,
		Stdout:    resp404,
		HasStdout: true,
		ExitCode:  -1,
	}, Options{Keep: keep, Balanced: true})
	if res404.Replaced || res404.Output.Stdout != resp404 || writes != 0 {
		t.Errorf("404 -i should stay raw and unstored: replaced=%v writes=%d", res404.Replaced, writes)
	}
}

func TestCompactShell_PipedAndRedirectedFetchUntouched(t *testing.T) {
	body := numberedFetchBody(160)
	for _, cmd := range []string{
		`curl -H "Authorization: Bearer tok" https://example.com/data | grep foo`,
		`curl -s https://example.com/data | head -n 5`,
		`curl -H "Authorization: Bearer tok" https://example.com/data > /tmp/out.txt`,
		`curl -H "Authorization: Bearer tok" https://example.com/data && echo done`,
	} {
		writes := 0
		keep := func([]byte) (string, bool) { writes++; return "ccr000000003", true }
		res := Compact(allCaps, hookport.ToolOutput{
			Category:  core.CategoryShell,
			Command:   cmd,
			Stdout:    body,
			HasStdout: true,
			ExitCode:  -1,
		}, Options{Keep: keep, Balanced: true})
		if res.Replaced || res.Output.Stdout != body || writes != 0 || res.KeptID != "" {
			t.Errorf("%q: expected raw untouched output with no store, got replaced=%v writes=%d kept=%q", cmd, res.Replaced, writes, res.KeptID)
		}
		if res.Family != execwrap.FamilyNone {
			t.Errorf("%q: family=%q, want FamilyNone", cmd, res.Family)
		}
	}
}

// The view keeps nothing and says to rerun, so a request that writes, a reply
// whose status sits in the text and a JSON body must arrive as printed.
func TestCompactShell_UnallowlistedFetchLeftWhole(t *testing.T) {
	body := numberedFetchBody(200)
	jsonBody := `{"tag_name":"v1","assets":[` + strings.Repeat(`{"browser_download_url":"https://example.com/a.tgz","node_id":"x"},`, 60) + `{}]}`
	verbose := body + "< HTTP/2 403\n" + body
	on := Options{Keep: func([]byte) (string, bool) { return "ccr000000004", true }, Balanced: true}
	const get = `curl -H "Accept: text/plain" https://example.com/x`
	for _, c := range []struct {
		name, cmd, out string
		o              Options
	}{
		{"post", `curl -s -X POST -H 'A: b' -d '{"sku":"A1"}' http://localhost:3000/orders`, body, on},
		{"body without method", `curl -s -H 'A: b' --data-raw 'x=1' http://localhost:3000/orders`, body, on},
		{"delete", `curl -X DELETE -H 'A: b' http://localhost:3000/orders/1`, body, on},
		{"wget post", `wget -qO- --post-data='x=1' http://localhost:3000/orders`, body, on},
		{"verbose status", `curl -sv https://example.com/x 2>&1`, verbose, on},
		{"json", `curl -sL -H 'Accept: application/json' https://example.com/latest`, jsonBody, on},
		{"json after headers", `curl -i -H 'Accept: application/json' https://example.com/latest`, "HTTP/2 200\ncontent-type: application/json\n\n" + jsonBody, on},
		{"balanced cut off", get, body, Options{Keep: on.Keep}},
		{"store off", get, body, Options{Balanced: true}},
	} {
		res := Compact(allCaps, hookport.ToolOutput{Category: core.CategoryShell, Command: c.cmd, Stdout: c.out, HasStdout: true, ExitCode: -1}, c.o)
		if res.Replaced || res.Output.Stdout != c.out {
			t.Errorf("%s: output was changed to %d of %d bytes", c.name, len(res.Output.Stdout), len(c.out))
		}
	}
}
