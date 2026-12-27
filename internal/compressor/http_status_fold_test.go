// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

// httpStatusLines are log lines that differ only in numbers, one of them an
// HTTP status.
var httpStatusLines = map[string]string{
	"access log": `INFO 10.0.0.1 - - [27/Dec/2026:04:20:%02d] "GET /api/items HTTP/1.1" %d 512`,
	"field":      `INFO ts=%d path=/api/items status=%d`,
	"json":       `{"level":"INFO","id":%d,"status_code": %d}`,
	"morgan":     `INFO [%d] GET /api/items %d 12.3 ms`,
	"gin":        `INFO [GIN] 04:20:%02d | %d | 12ms | GET "/api/items"`,
}

// A 500 in the middle of a run of 200s must stay in what the agent reads.
func TestFolds_KeepADifferentHTTPStatusClass(t *testing.T) {
	folds := map[string]func(in string) string{
		"FoldRepeats":     func(in string) string { return string(FoldRepeats([]byte(in)).Output) },
		"compressLogRead": func(in string) string { out, _, _ := compressLogRead([]byte(in), CommandHint{}); return string(out) },
		"logFold": func(in string) string {
			var f logFold
			for _, l := range strings.Split(strings.TrimSpace(in), "\n") {
				f.add([]byte(l), false)
			}
			var b strings.Builder
			f.write(&b)
			return b.String()
		},
	}
	for shape, format := range httpStatusLines {
		var in strings.Builder
		for i := range 60 {
			status := 200 + i%2*4 // 200 and 204 are one class
			if i == 30 {
				status = 500
			}
			fmt.Fprintf(&in, format+"\n", i, status)
		}
		want := fmt.Sprintf(format, 30, 500)
		for name, fold := range folds {
			got := fold(in.String())
			if !strings.Contains(got, want) {
				t.Errorf("%s, %s: the 500 is hidden:\n%s", name, shape, got)
			}
			if len(got) > in.Len()/2 {
				t.Errorf("%s, %s: the 2xx lines no longer fold (%d of %d bytes)", name, shape, len(got), in.Len())
			}
		}
	}
}
