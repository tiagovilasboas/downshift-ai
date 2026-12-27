// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

func TestFoldNearRepeatsKeepsAnotherStatusClass(t *testing.T) {
	var b strings.Builder
	for i := range 60 {
		status := 200
		if i == 30 {
			status = 500
		}
		fmt.Fprintf(&b, "10:00:%02d worker request %d status=%d took %d ms\n", i, 1000+i*7, status, 10+i%5)
	}
	out, ok := FoldNearRepeats([]byte(b.String()))
	if !ok || !strings.Contains(string(out), "status=500") {
		t.Errorf("folded=%v, the 500 is gone from:\n%s", ok, out)
	}
}
