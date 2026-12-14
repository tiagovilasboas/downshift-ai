// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package mainwork

// ResultSizes splits the string bytes of a tool response into text and image
// bytes. An image block is a map whose "type" is "image" (or "base64"): every
// string inside it is base64 payload or its metadata, which no text compressor
// can cut. Only lengths leave this function, never content.
func ResultSizes(v any) (text, image int) {
	switch t := v.(type) {
	case string:
		return len(t), 0
	case []any:
		for _, e := range t {
			x, y := ResultSizes(e)
			text, image = text+x, image+y
		}
	case map[string]any:
		if k, _ := t["type"].(string); k == "image" || k == "base64" {
			x, y := ResultSizes(withoutType(t))
			return 0, x + y + len(k)
		}
		for _, e := range t {
			x, y := ResultSizes(e)
			text, image = text+x, image+y
		}
	}
	return text, image
}

func withoutType(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		if k != "type" {
			out[k] = v
		}
	}
	return out
}
