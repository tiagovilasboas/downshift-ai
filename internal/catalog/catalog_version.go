// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package catalog

import (
	"strconv"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// versionEntry is a native catalog row indexed by its id with every version
// segment removed ("gpt-6.1-sol" → "gpt-sol"), so a later version of the
// same model line ("gpt-6.2-sol") inherits its tier without a catalog edit.
type versionEntry struct {
	base    string
	version []int
	model   core.Model
}

// indexVersionless adds a native row to the version-agnostic index. Gateway
// rows resolve through their own indexes and are never added here.
func indexVersionless(c *Catalog, e Entry, m core.Model) {
	base, version := splitVersion(strings.ToLower(e.ID))
	if version == nil || !strings.Contains(base, "-") {
		return
	}
	if c.byBase == nil {
		c.byBase = make(map[string][]versionEntry)
	}
	c.byBase[e.Harness] = append(c.byBase[e.Harness], versionEntry{base: base, version: version, model: m})
}

// lookupVersionless resolves an id the catalog does not list by the newest
// row of the same model line. The returned model keeps the requested id and
// inherits tier, family and native name from that row. An id with no version
// segment, or a line the catalog does not know, stays unknown.
func (c *Catalog) lookupVersionless(harness, modelID string) (core.Model, bool) {
	id := normaliseModelID(modelID)
	base, version := splitVersion(strings.ToLower(id))
	if version == nil {
		return core.Model{}, false
	}
	var best *versionEntry
	for i, ve := range c.byBase[harness] {
		if ve.base != base {
			continue
		}
		if best == nil || compareVersion(ve.version, best.version) > 0 {
			best = &c.byBase[harness][i]
		}
	}
	if best == nil {
		return core.Model{}, false
	}
	m := best.model
	m.ID = id
	return m, true
}

// splitVersion drops every "-"-separated segment made only of digits and dots
// and returns what is left plus those numbers in order. "gpt-6.2-sol" gives
// "gpt-sol" and [6 2]; "claude-haiku-4-5-20251001" gives "claude-haiku" and
// [4 5 20251001]. An id with no numeric segment returns a nil version.
func splitVersion(id string) (string, []int) {
	var names []string
	var version []int
	for _, seg := range strings.Split(id, "-") {
		nums, ok := parseVersionSegment(seg)
		if !ok {
			names = append(names, seg)
			continue
		}
		version = append(version, nums...)
	}
	return strings.Join(names, "-"), version
}

// parseVersionSegment reads "6", "6.1" or "20251001" as numbers; any other
// segment (letters, empty parts) is a name.
func parseVersionSegment(seg string) ([]int, bool) {
	if seg == "" {
		return nil, false
	}
	var nums []int
	for _, part := range strings.Split(seg, ".") {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return nil, false
		}
		nums = append(nums, n)
	}
	return nums, true
}

// compareVersion orders two version lists number by number; a missing number
// counts as zero, so [6] equals [6 0].
func compareVersion(a, b []int) int {
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}
