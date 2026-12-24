// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// An agent that cannot run `downshift retrieve` gets a fetched page or an MCP
// result whole, every time: neither the cut nor the repeat pointer can be
// followed, and asking for the page again returns the same cut.
func TestCompact_NoRetrieveKeepsVerboseOutputWhole(t *testing.T) {
	caps := core.HarnessCapabilities{ReplacesToolOutput: []core.ToolCategory{core.CategoryOther}}
	raw := verboseLogLines(200, "entry") // about 13 KiB, over the fetch threshold
	for _, kind := range []string{VerboseKindFetch, VerboseKindMCP} {
		t.Run(kind, func(t *testing.T) {
			t.Setenv(paths.EnvStateDir, t.TempDir())
			sess := strings.Repeat("fe", 32)
			opts := Options{Balanced: true, BalanceThreshold: PostRunBalanceThreshold, Session: sess, Agent: "a1",
				Keep: func([]byte) (string, bool) {
					t.Error("nothing is cut, so nothing is stored")
					return "ccrnoretr001", true
				}}
			in := hookport.ToolOutput{Category: core.CategoryOther, VerboseKind: kind, Content: raw, HasContent: true,
				ExitCode: -1, Session: sess, Agent: "a1", NoRetrieve: true}
			for _, call := range []string{"first", "repeated"} {
				res := Compact(caps, in, opts)
				if res.Replaced || res.Compacted || res.Output.Content != raw {
					t.Fatalf("%s call: result was cut: emitted %d of %d bytes", call, res.EmittedBytes, res.RawBytes)
				}
				if !res.Considered || res.Passthrough != execwrap.PassthroughNoRetrieve {
					t.Errorf("%s call: considered=%v passthrough=%q, want a logged %q", call, res.Considered, res.Passthrough, execwrap.PassthroughNoRetrieve)
				}
			}
		})
	}
}

// The reason names a choice, so an output with nothing to cut keeps its own.
func TestCompact_NoRetrieveSmallOutputKeepsItsReason(t *testing.T) {
	caps := core.HarnessCapabilities{ReplacesToolOutput: []core.ToolCategory{core.CategoryOther}}
	res := Compact(caps, hookport.ToolOutput{Category: core.CategoryOther, VerboseKind: VerboseKindFetch,
		Content: "short page\n", HasContent: true, ExitCode: -1, NoRetrieve: true}, Options{Keep: keepOK, Balanced: true})
	if res.Replaced || res.Passthrough != execwrap.PassthroughSmallOutput {
		t.Errorf("replaced=%v passthrough=%q, want %q", res.Replaced, res.Passthrough, execwrap.PassthroughSmallOutput)
	}
}
