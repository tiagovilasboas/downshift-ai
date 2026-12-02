// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// jsonPruneInvariant: the output is the input document with exactly the
// metadata keys gone (node_id, gravatar_id, _links, *_url, a url over 80
// bytes) and each array past 20 items cut to 20 plus a count; every other key
// and value is equal (json_prune).
func jsonPruneInvariant(in, out []byte) []string {
	var src, got any
	for _, p := range []struct {
		b []byte
		v *any
	}{{in, &src}, {out, &got}} {
		dec := json.NewDecoder(bytes.NewReader(p.b))
		dec.UseNumber()
		if err := dec.Decode(p.v); err != nil {
			return []string{"not one JSON document: " + err.Error()}
		}
	}
	if !reflect.DeepEqual(jsonPruneWant(src), got) {
		return []string{"a kept key or value changed, or a dropped key was not metadata"}
	}
	return nil
}

func jsonPruneWant(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := map[string]any{}
		for k, val := range x {
			s, isString := val.(string)
			if k == "node_id" || k == "gravatar_id" || k == "_links" || strings.HasSuffix(k, "_url") ||
				(k == "url" && isString && len(s) > 80) {
				continue
			}
			m[k] = jsonPruneWant(val)
		}
		return m
	case []any:
		n := len(x)
		if n > 20 {
			n = 20
		}
		a := make([]any, 0, n+1)
		for _, e := range x[:n] {
			a = append(a, jsonPruneWant(e))
		}
		if len(x) > 20 {
			a = append(a, fmt.Sprintf("... (%d more items)", len(x)-20))
		}
		return a
	}
	return v
}
