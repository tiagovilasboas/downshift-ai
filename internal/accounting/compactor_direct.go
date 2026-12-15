// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// DirectLabel names the runs that carry no session tag: a direct
// `downshift compactor -- ...` by an agent or a script.
const DirectLabel = "direct calls, no session"

// splitDirect splits exec events into the runs a harness hook routed or a
// session owns and the direct runs (isDirectExec), in log order.
func splitDirect(evs []execwrap.Event) (hook, direct []execwrap.Event) {
	for _, ev := range evs {
		if isDirectExec(ev) {
			direct = append(direct, ev)
		} else {
			hook = append(hook, ev)
		}
	}
	return hook, direct
}

// isDirectExec reports a run that arrived as a direct invocation with no
// session: entry "direct" (a direct run that named its harness and took that
// harness's session belongs to the session), or a legacy row with no entry (or entry "unknown") and no session. Hook and
// post-tool-use rows are not direct even when their session is empty.
func isDirectExec(ev execwrap.Event) bool {
	if (ev.Entry == execwrap.EntryDirect && ev.Session == "") || (sessionlessEntry(ev.Entry) && ev.Session == "") {
		return true
	}
	return (ev.Entry == "" || ev.Entry == "unknown") && ev.Session == ""
}

// sessionlessEntry names the entries of cuts made outside any hook: the
// context compress command and Downshift's own MCP tools.
func sessionlessEntry(entry string) bool {
	return entry == execwrap.EntryContextCompress || entry == execwrap.EntryMCPTool
}

// DirectLine is "direct calls, no session: 3, ~1.2k tokens saved"; the tokens
// are the saved bytes divided by the calibrated bytes-per-token ratio (4 when
// there is no calibration).
func DirectLine(c Compactor) string {
	return fmt.Sprintf("%s: %d, %s saved", DirectLabel, c.Commands, "~"+readout.TokensShort(c.Tokens)+" tokens")
}
