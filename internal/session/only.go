// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"encoding/json"
	"os"
	"path"
)

// LoadUserOnly reads only.<harness> from session-models.json: the models the
// user wants routing to use on that harness, as exact ids or path.Match
// patterns ("gpt-6*-sol"). It is a filter on whatever list the harness
// offers, never a source of ids. Nil means no filter: a missing file, invalid
// JSON, or no only.<harness> key. An empty list is a filter that keeps
// nothing, so routing holds.
func LoadUserOnly(harness string) []string {
	p := sessionModelsEnv()
	if p == "" {
		p = DefaultSessionModelsPath()
	}
	return LoadOnlyFile(harness, p)
}

// LoadOnlyFile reads only.<harness> from path.
func LoadOnlyFile(harness, p string) []string {
	if harness == "" || p == "" {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var f struct {
		Only map[string][]string `json:"only"`
	}
	if json.Unmarshal(data, &f) != nil {
		return nil
	}
	patterns, ok := f.Only[harness]
	if !ok {
		return nil
	}
	if patterns == nil {
		patterns = []string{}
	}
	return patterns
}

// MatchesOnly reports whether id is one of patterns, exactly or by
// path.Match. A malformed pattern matches nothing.
func MatchesOnly(id string, patterns []string) bool {
	for _, p := range patterns {
		if p == id {
			return true
		}
		if ok, err := path.Match(p, id); err == nil && ok {
			return true
		}
	}
	return false
}

// KeepOnly drops the ids patterns do not match. Nil patterns leave the list
// as it is; an unknown list stays unknown. The order of the kept ids is the
// order the source gave, so the capability ranking is unchanged.
func (s SessionList) KeepOnly(patterns []string) SessionList {
	if patterns == nil || !s.Known {
		return s
	}
	kept := []string{}
	for _, id := range s.IDs {
		if MatchesOnly(id, patterns) {
			kept = append(kept, id)
		}
	}
	s.IDs = kept
	return s
}
