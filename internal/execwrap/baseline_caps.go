// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// ApplyOutputCaps sets Limit on every row from its harness's limits for the
// row's delivery kind and exit class (success when ExitClassZero, else
// failure; a legacy row with no class counts as success, as in Summary); a
// row no harness tool delivered gets none. A row whose harness declares no
// limits at all (not named, "unknown", or named with nothing sourced: Cursor,
// Kiro, Antigravity) gets the strictest limit any harness declares for the
// same delivery kind: the smallest saving it could have made, never more than
// the most conservative known harness would have shown. A harness that
// declares some limits keeps its own, a kind it leaves out stays unadjusted.
// evs is modified in place and returned.
func ApplyOutputCaps(evs []Event, caps OutputCaps) []Event {
	for i := range evs {
		evs[i].Limit = OutputLimit{}
		kind := evs[i].DeliveredBy()
		if kind == "" {
			continue
		}
		set := strictest(caps, kind)
		if own, ok := caps[evs[i].Harness]; ok && evs[i].Harness != HarnessUnknown {
			set = own[kind]
		}
		evs[i].Limit = set.Failure
		if evs[i].ExitClass == ExitClassZero || evs[i].ExitClass == "" {
			evs[i].Limit = set.Success
		}
	}
	return applyBurstShares(evs)
}

// strictest is the limit set of one delivery kind with the smallest
// successful inline limit across harnesses (then the smallest overflow): the
// most conservative baseline for a row whose harness declares none. Zero when
// no harness declares the kind.
func strictest(caps OutputCaps, kind string) OutputCapSet {
	var best OutputCapSet
	for _, kinds := range caps {
		set, ok := kinds[kind]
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
