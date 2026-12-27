// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "github.com/tiagovilasboas/downshift-ai/internal/lazyre"

// reHTTPStatus finds an HTTP status where logs write one: after the protocol
// ("HTTP/1.1" 500), in a status or code field, after a method and its path
// (GET /x 500), or alone between pipes (| 500 |). One group holds its class.
var reHTTPStatus = lazyre.New(`HTTP/[0-9.]+"?\s+([1-5])[0-9]{2}\b` +
	`|(?i:status|code)"?\s*[=:]?\s*"?([1-5])[0-9]{2}\b` +
	`|\b(?:GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\s+\S+\s+([1-5])[0-9]{2}\b` +
	`|\|\s*([1-5])[0-9]{2}\s*\|`)

// withStatusClass adds the class of the HTTP status in line to the masked
// shape of line, so a 500 never folds into a run of 200s: every fold masks
// numbers, and this is the one number that says whether the line is a failure.
func withStatusClass(shape string, line []byte) string {
	m := reHTTPStatus.FindSubmatch(line)
	if m == nil {
		return shape
	}
	for _, class := range m[1:] {
		if len(class) > 0 {
			return shape + "\x00" + string(class)
		}
	}
	return shape
}
