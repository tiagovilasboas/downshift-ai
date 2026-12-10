// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// ApplyOutputCaps sets Limit on every row from its harness's limits for the
// row's delivery kind and exit class (success when ExitClassZero, else
// failure; a legacy row with no class counts as success, as in Summary); a
// row no harness tool delivered gets none. A direct run whose harness is not
// named (empty or "unknown") ran inside some harness's shell tool, so it gets
// the strictest shell limit any harness declares: the smallest saving it
// could have made. evs is modified in place and returned.
func ApplyOutputCaps(evs []Event, caps OutputCaps) []Event {
	fallback := strictestShell(caps)
	for i := range evs {
		evs[i].Limit = OutputLimit{}
		kind := evs[i].DeliveredBy()
		if kind == "" {
			continue
		}
		set := caps[evs[i].Harness][kind]
		if evs[i].unnamedShellRun() {
			set = fallback
		}
		evs[i].Limit = set.Failure
		if evs[i].ExitClass == ExitClassZero || evs[i].ExitClass == "" {
			evs[i].Limit = set.Success
		}
	}
	return evs
}

// unnamedShellRun is a direct run (or a legacy row with no entry and no
// session, read as one) with no harness named.
func (e Event) unnamedShellRun() bool {
	if e.Harness != "" && e.Harness != HarnessUnknown {
		return false
	}
	return e.Entry == EntryDirect || ((e.Entry == "" || e.Entry == "unknown") && e.Session == "")
}

// strictestShell is the shell limit set with the smallest successful inline
// limit across harnesses (then the smallest overflow): the most conservative
// baseline for a shell run whose harness is not known. Zero when none is.
func strictestShell(caps OutputCaps) OutputCapSet {
	var best OutputCapSet
	for _, kinds := range caps {
		set, ok := kinds[DeliveryShell]
		if !ok || set.Success.InlineBytes <= 0 {
			continue
		}
		b, s := best.Success, set.Success
		if b.InlineBytes == 0 || s.InlineBytes < b.InlineBytes || (s.InlineBytes == b.InlineBytes && s.OverflowBytes < b.OverflowBytes) {
			best = set
		}
	}
	return best
}
