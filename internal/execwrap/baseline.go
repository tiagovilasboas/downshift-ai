// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// Entries of the rows a harness delivered: EntryHook is a pre-run rewrite
// (`downshift compact --session=...`), EntryPostToolUse a cut made after the
// harness's own tool ran (postrun.Entry).
const (
	EntryHook        = "hook"
	EntryPostToolUse = "post_tool_use"
)

// Families of the post-run rows cut from a harness's own non-shell tool.
const (
	FamilyReadTool   Family = "read-tool"
	FamilySearchTool Family = "search-tool"
	FamilyFetchTool  Family = "fetch-tool"
	FamilyMCPTool    Family = "mcp-tool"
)

// Delivery kinds: the harness tool whose output a row cut. The values are the
// harness tool categories (core.ToolCategory), so a cap is looked up by them.
const (
	DeliveryShell  = "shell"
	DeliveryRead   = "read"
	DeliverySearch = "search"
	DeliveryOther  = "other"
)

// OutputLimit is what a harness shows the model of one result by default:
// the whole result up to InlineBytes, else OverflowBytes of it. Zero
// InlineBytes means unknown (no adjustment); zero OverflowBytes with a known
// InlineBytes reads as InlineBytes. A copy of core.OutputLimit as plain data.
type OutputLimit struct {
	InlineBytes, OverflowBytes int64
}

// OutputCapSet is a harness's default limits for one delivery kind, for a
// successful and a failed call.
type OutputCapSet struct {
	Success, Failure OutputLimit
}

// OutputCaps is each harness's default limits per delivery kind: harness ->
// kind -> limits. The edge builds it from the harness capabilities; a missing
// entry means none is known.
type OutputCaps map[string]map[string]OutputCapSet

// DeliveredBy is the kind of harness tool that would have shown this row's raw
// output to the model with no Downshift: DeliveryShell for a pre-run rewrite
// (and a legacy row with a session, which only the hook set), the tool's kind
// for a post-run row, and "" for a row no harness tool delivered (a direct
// run, context compress, Downshift's own MCP cuts, added context, retrieve).
func (e Event) DeliveredBy() string {
	if e.NotARun() {
		return ""
	}
	switch {
	case e.Entry == EntryHook, e.Entry == "" && e.Session != "":
		return DeliveryShell
	case e.Entry != EntryPostToolUse:
		return ""
	}
	switch e.Family {
	case FamilyReadTool:
		return DeliveryRead
	case FamilySearchTool:
		return DeliverySearch
	case FamilyFetchTool, FamilyMCPTool:
		return DeliveryOther
	}
	return DeliveryShell
}

// ApplyOutputCaps sets Limit on every row from its harness's limits for the
// row's delivery kind and exit class (success when ExitClassZero, else
// failure; a legacy row with no class counts as success, as in Summary); a row no harness tool delivered gets none. evs is modified in
// place and returned.
func ApplyOutputCaps(evs []Event, caps OutputCaps) []Event {
	for i := range evs {
		evs[i].Limit = OutputLimit{}
		kind := evs[i].DeliveredBy()
		if kind == "" {
			continue
		}
		set := caps[evs[i].Harness][kind]
		evs[i].Limit = set.Failure
		if evs[i].ExitClass == ExitClassZero || evs[i].ExitClass == "" {
			evs[i].Limit = set.Success
		}
	}
	return evs
}

// BaselineBytes is what the harness would have shown the model with no
// Downshift: the raw output when it fits the row's Limit (or no limit is
// known), else the overflow the harness shows instead (a preview or excerpt).
func (e Event) BaselineBytes() int64 {
	l := e.Limit
	if l.InlineBytes <= 0 || e.RawBytes <= l.InlineBytes || e.DeliveredBy() == "" {
		return e.RawBytes
	}
	if l.OverflowBytes <= 0 {
		return min(e.RawBytes, l.InlineBytes)
	}
	return min(e.RawBytes, l.OverflowBytes)
}

// CutBytes is the one gross cut every savings figure starts from: the
// baseline minus what was emitted, never below zero.
func (e Event) CutBytes() int64 { return max(0, e.BaselineBytes()-e.EmittedBytes) }

// RawCutBytes is the cut against the whole raw output, before the harness's
// cap: the figure every surface showed before the cap was applied.
func (e Event) RawCutBytes() int64 { return max(0, e.RawBytes-e.EmittedBytes) }

// chargedRetrievedBytes is the read-back counted against the run. Bytes read
// back first cover the part of the cut the harness's cap would have hidden
// anyway (the harness keeps that overflow for the model to read too), so a
// read-back never makes a capped run's net lower than its uncapped net once
// that net is negative.
func (e Event) chargedRetrievedBytes() int64 {
	return max(0, e.RetrievedBytes-(e.RawCutBytes()-e.CutBytes()))
}

// UncappedNetSavedBytes is NetSavedBytes against the whole raw output (no
// harness cap): the figure reported before the cap, kept to reconcile.
func (e Event) UncappedNetSavedBytes() int64 { return e.netAgainst(e.RawCutBytes(), e.RetrievedBytes) }

// netAgainst is the net of one row for a gross cut and the read-back charged
// to it: a cut the harness did not honor or the check could not confirm
// counts zero, and read-back and added context are subtracted.
func (e Event) netAgainst(cut, retrieved int64) int64 {
	if e.withheldCut() {
		cut = 0
	}
	return cut - retrieved - e.AddedBytes
}
