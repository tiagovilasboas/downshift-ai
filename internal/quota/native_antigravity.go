// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
)

func parseAntigravityUsage(s Snapshot, data []byte) (Snapshot, error) {
	s.Harness = "antigravity"
	payload, err := extractUsageJSON(stripANSI(data))
	if err != nil {
		return s, fmt.Errorf("antigravity usage: %w", err)
	}
	var env struct {
		Status  string `json:"status"`
		Command struct {
			Name string `json:"name"`
			Data struct {
				Groups []struct {
					Name    string `json:"name"`
					Buckets []struct {
						ID                string   `json:"id"`
						Window            string   `json:"window"`
						RemainingFraction *float64 `json:"remaining_fraction"`
						ResetTime         string   `json:"reset_time"`
					} `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if err := json.Unmarshal(payload, &env); err != nil {
		return s, fmt.Errorf("antigravity usage: %w", err)
	}
	if env.Status != "SUCCESS" || env.Command.Name != "usage" {
		return s, errors.New("antigravity usage: invalid usage envelope")
	}
	type parsedBucket struct {
		id        string
		used      float64
		resetUnix int64
	}
	var parsed []parsedBucket
	hasReset := false
	seen := map[string]bool{}
	for _, g := range env.Command.Data.Groups {
		for _, b := range g.Buckets {
			if b.ID == "" || seen[b.ID] {
				return s, errors.New("antigravity usage: empty or duplicate bucket id")
			}
			if b.RemainingFraction == nil || math.IsNaN(*b.RemainingFraction) || math.IsInf(*b.RemainingFraction, 0) ||
				*b.RemainingFraction < 0 || *b.RemainingFraction > 1 {
				return s, errors.New("antigravity usage: invalid remaining_fraction")
			}
			seen[b.ID] = true
			used := (1.0 - *b.RemainingFraction) * 100.0
			if used == 0 {
				used = 0
			}
			var resetUnix int64
			if b.ResetTime != "" {
				t, err := time.Parse(time.RFC3339, b.ResetTime)
				if err != nil {
					return s, fmt.Errorf("antigravity usage: invalid reset_time: %w", err)
				}
				resetUnix = t.UTC().Unix()
				hasReset = true
			}
			parsed = append(parsed, parsedBucket{id: b.ID, used: used, resetUnix: resetUnix})
		}
	}
	if len(parsed) == 0 {
		return s, errors.New("antigravity usage: no quota buckets")
	}
	for _, b := range parsed {
		// An untouched 0%-used rolling window carries no reset timer yet; skip it
		// when active windows exist so Evaluate returns Available/Exhausted instead
		// of Unknown. Used buckets without reset_time stay fail-closed.
		if hasReset && b.resetUnix == 0 && b.used == 0 {
			continue
		}
		used := b.used
		s.Windows = append(s.Windows, window(b.id, "harness", nil, &used, b.resetUnix))
	}
	return s, s.Validate()
}

func extractUsageJSON(data []byte) ([]byte, error) {
	offset := 0
	for offset < len(data) {
		nl := bytes.IndexByte(data[offset:], '\n')
		var line []byte
		if nl == -1 {
			line = data[offset:]
		} else {
			line = data[offset : offset+nl]
		}
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("{")) {
			idx := bytes.IndexByte(line, '{')
			return data[offset+idx:], nil
		}
		if nl == -1 {
			break
		}
		offset += nl + 1
	}
	return nil, errors.New("missing JSON object payload")
}

func stripANSI(b []byte) []byte {
	if bytes.IndexByte(b, '\x1b') < 0 {
		return b
	}
	out := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		if b[i] == '\x1b' && i+1 < len(b) && b[i+1] == '[' {
			j := i + 2
			for j < len(b) && b[j] >= 0x20 && b[j] <= 0x3f {
				j++
			}
			if j < len(b) && b[j] >= '@' && b[j] <= '~' {
				i = j
				continue
			}
		}
		out = append(out, b[i])
	}
	return out
}
