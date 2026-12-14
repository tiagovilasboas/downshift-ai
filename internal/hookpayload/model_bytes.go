// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package hookpayload

import (
	"bytes"
	"encoding/json"
)

// ModelFieldBytes is the length of every string value, in the JSON values of
// a hook's stdout answer, held under one of the named keys at any depth: the
// text the harness puts in the model's context (HookContextCaps.
// HookModelFields). A string is measured decoded, as the harness reads it.
// Output that is not JSON, and keys not named, count 0. Byte counts only: the
// text is never kept.
func ModelFieldBytes(stdout []byte, fields []string) int {
	if len(fields) == 0 || len(bytes.TrimSpace(stdout)) == 0 {
		return 0
	}
	want := make(map[string]bool, len(fields))
	for _, f := range fields {
		want[f] = true
	}
	n := 0
	dec := json.NewDecoder(bytes.NewReader(stdout))
	for {
		var v any
		if dec.Decode(&v) != nil {
			return n
		}
		n += fieldBytes(v, want)
	}
}

// fieldBytes walks one decoded JSON value and sums the named string fields.
func fieldBytes(v any, want map[string]bool) int {
	n := 0
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			if s, ok := child.(string); ok && want[k] {
				n += len(s)
				continue
			}
			n += fieldBytes(child, want)
		}
	case []any:
		for _, child := range t {
			n += fieldBytes(child, want)
		}
	}
	return n
}
