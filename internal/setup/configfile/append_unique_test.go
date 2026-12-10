// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package configfile

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestAppendUnique(t *testing.T) {
	path := []string{"permissions", "deny"}
	vals := []string{"WebSearch", "NotebookEdit"}
	tests := []struct {
		name        string
		in          string
		want        string // rendered output; "" means unchanged input
		added, have []string
		err         string
	}{
		{name: "no file", in: "", want: `{"permissions":{"deny":["WebSearch","NotebookEdit"]}}`, added: vals},
		{name: "empty object", in: `{}`, want: `{"permissions":{"deny":["WebSearch","NotebookEdit"]}}`, added: vals},
		{name: "existing deny with a duplicate", in: `{"permissions":{"deny":["Bash(rm:*)","WebSearch","WebSearch"]}}`,
			want: `{"permissions":{"deny":["Bash(rm:*)","WebSearch","WebSearch","NotebookEdit"]}}`, added: []string{"NotebookEdit"}, have: []string{"WebSearch"}},
		{name: "other keys keep their order", in: `{"z":1,"permissions":{"allow":["Read"],"deny":[],"ask":["Bash"]},"a":true}`,
			want: `{"z":1,"permissions":{"allow":["Read"],"deny":["WebSearch","NotebookEdit"],"ask":["Bash"]},"a":true}`, added: vals},
		{name: "permissions without deny", in: `{"permissions":{"allow":["Read"]}}`,
			want: `{"permissions":{"allow":["Read"],"deny":["WebSearch","NotebookEdit"]}}`, added: vals},
		{name: "second run is a no-op", in: `{"permissions":{"deny":["NotebookEdit","WebSearch"]}}`, have: []string{"WebSearch", "NotebookEdit"}},
		{name: "permissions not an object", in: `{"permissions":["x"]}`, err: `"permissions" is not an object`},
		{name: "deny not an array", in: `{"permissions":{"deny":"WebSearch"}}`, err: `"permissions.deny" is not an array`},
		{name: "invalid JSON", in: `{"permissions":`, err: "not a valid JSON object"},
		{name: "top level not an object", in: `[]`, err: "not a valid JSON object"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, added, have, err := AppendUnique([]byte(tc.in), path, vals)
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) || got != nil {
					t.Fatalf("err = %v, got = %q; want error %q and no output", err, got, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(added, tc.added) || !slices.Equal(have, tc.have) {
				t.Errorf("added = %v, present = %v; want %v, %v", added, have, tc.added, tc.have)
			}
			if tc.want == "" {
				if string(got) != tc.in {
					t.Errorf("no-op changed the file: %q", got)
				}
				return
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, got); err != nil {
				t.Fatalf("output does not parse: %v\n%s", err, got)
			}
			if compact.String() != tc.want {
				t.Errorf("got  %s\nwant %s", compact.String(), tc.want)
			}
			again, more, _, err := AppendUnique(got, path, vals)
			if err != nil || len(more) != 0 || string(again) != string(got) {
				t.Errorf("second run changed the file: added %v err %v", more, err)
			}
		})
	}
}
