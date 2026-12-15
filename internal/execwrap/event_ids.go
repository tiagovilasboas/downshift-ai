// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

func uniqueIDs(ids []string, exclude string) []string {
	if len(ids) == 0 {
		return nil
	}
	seen := map[string]bool{exclude: true}
	var out []string
	for _, id := range ids {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// eventKeptIDs returns every unique non-empty CCR id on ev (Kept followed by KeptIDs).
func eventKeptIDs(ev Event) []string {
	if len(ev.KeptIDs) == 0 {
		if ev.Kept == "" {
			return nil
		}
		return []string{ev.Kept}
	}
	out := make([]string, 0, 1+len(ev.KeptIDs))
	if ev.Kept != "" {
		out = append(out, ev.Kept)
	}
	return append(out, uniqueIDs(ev.KeptIDs, ev.Kept)...)
}
