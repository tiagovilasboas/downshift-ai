// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package configfile

import (
	"errors"
	"fmt"
	"strings"
)

// AppendUnique adds to the string array at path (object keys, outermost first)
// each value it does not hold yet, in the order given. Existing entries are
// never removed or reordered and other keys keep their place. A missing object
// or array on the path is created. Invalid JSON, or a value on the path of the
// wrong type, is an error and nothing changes. When every value is already
// there, after is b unchanged and added is empty.
func AppendUnique(b []byte, path []string, vals []string) (after []byte, added, present []string, err error) {
	if len(path) == 0 {
		return nil, nil, nil, errors.New("empty key path")
	}
	doc, err := ParseObject(b)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("not a valid JSON object: %w", err)
	}
	obj := doc
	for i, k := range path[:len(path)-1] {
		v, ok := obj.Get(k)
		if !ok {
			next := NewObject()
			obj.Set(k, next)
			obj = next
			continue
		}
		next, isObj := AsObject(v)
		if !isObj {
			return nil, nil, nil, fmt.Errorf("%q is not an object", strings.Join(path[:i+1], "."))
		}
		obj = next
	}
	last := path[len(path)-1]
	arr := []any{}
	if v, ok := obj.Get(last); ok {
		a, isArr := v.([]any)
		if !isArr {
			return nil, nil, nil, fmt.Errorf("%q is not an array", strings.Join(path, "."))
		}
		arr = a
	}
	have := map[string]bool{}
	for _, e := range arr {
		if s, ok := e.(string); ok {
			have[s] = true
		}
	}
	for _, v := range vals {
		if have[v] {
			present = append(present, v)
			continue
		}
		have[v] = true
		arr = append(arr, v)
		added = append(added, v)
	}
	if len(added) == 0 {
		return b, nil, present, nil
	}
	obj.Set(last, arr)
	after, err = RenderObject(doc)
	if err != nil {
		return nil, nil, nil, err
	}
	return after, added, present, nil
}
