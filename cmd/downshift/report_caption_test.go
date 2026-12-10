// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// The family caption states the ratio the code used: the calibrated one, or the
// fallback, and never a flat "bytes / 4" when the ratio was calibrated.
func TestCompactionDetailCaption(t *testing.T) {
	calibrated := tokencalib.Calibration{BytesPerToken: 2.2, Steps: 412}
	tests := []struct {
		name string
		cal  tokencalib.Calibration
		want string
		not  string
	}{
		{"calibrated", calibrated, "calibrated: 2.2 bytes/token on 412 of your steps", "bytes / 4"},
		{"fallback", tokencalib.Calibration{}, "not calibrated", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := accounting.CompactionDetail{Basis: tt.cal.Label(), Harnesses: []accounting.HarnessCompaction{
				{Harness: "claude-code", Families: []accounting.FamilyCompaction{{Family: "curl", Commands: 1}}},
			}}
			var md, txt bytes.Buffer
			printCompactionDetailMarkdown(&md, d)
			printCompactionDetailText(&txt, d)
			for name, out := range map[string]string{"markdown": md.String(), "text": txt.String()} {
				if !strings.Contains(out, tt.want) || !strings.Contains(out, "gross") {
					t.Errorf("%s caption lacks %q or gross:\n%s", name, tt.want, out)
				}
				if tt.not != "" && strings.Contains(out, tt.not) {
					t.Errorf("%s caption still says %q:\n%s", name, tt.not, out)
				}
			}
		})
	}
}
