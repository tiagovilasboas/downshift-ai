// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package telemetry

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestAdvisorFromUsage(t *testing.T) {
	cases := []struct {
		name  string
		usage string
		want  []AdvisorUsage
	}{
		{"no iterations", `{"input_tokens":5}`, nil},
		{"executor only", `{"iterations":[{"type":"message","input_tokens":2}]}`, nil},
		// The shape Claude Code 2.1.328 writes (numbers from a real session).
		{"one advisor call", `{"input_tokens":4,"iterations":[
			{"type":"message","input_tokens":2,"output_tokens":26,"cache_read_input_tokens":55945},
			{"type":"advisor_message","model":"claude-opus-5-5","input_tokens":63161,"output_tokens":1328,"cache_read_input_tokens":0,"cache_creation_input_tokens":0},
			{"type":"message","input_tokens":2,"output_tokens":390}]}`,
			[]AdvisorUsage{{Model: "claude-opus-5-5", Calls: 1, InputTokens: 63161, OutputTokens: 1328}}},
		{"two calls, two models, cache and bad values", `{"iterations":[
			{"type":"advisor_message","model":"claude-opus-5-5","input_tokens":10,"cache_read_input_tokens":3,"cache_creation_input_tokens":4},
			{"type":"advisor_message","model":"claude-opus-5-5","input_tokens":-7,"output_tokens":"9"},
			{"type":"advisor_message","model":"rm -rf /; not a model","input_tokens":1},
			"junk"]}`,
			[]AdvisorUsage{
				{Model: "claude-opus-5-5", Calls: 2, InputTokens: 10, CachedTokens: 7},
				{Model: "unknown", Calls: 1, InputTokens: 1},
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var u map[string]any
			if err := json.Unmarshal([]byte(c.usage), &u); err != nil {
				t.Fatal(err)
			}
			if got := AdvisorFromUsage(u); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestAdvisorGrowth(t *testing.T) {
	total := []AdvisorUsage{{Model: "a", Calls: 3, InputTokens: 300}, {Model: "b", Calls: 1, InputTokens: 50}}
	recorded := []AdvisorUsage{{Model: "a", Calls: 3, InputTokens: 300}, {Model: "b", Calls: 2, InputTokens: 90}}
	if got := AdvisorGrowth(total, recorded); got != nil {
		t.Fatalf("no growth (and a shrunk model) must give nil, got %+v", got)
	}
	total[0].Calls, total[0].InputTokens = 4, 420
	want := []AdvisorUsage{{Model: "a", Calls: 1, InputTokens: 120}}
	if got := AdvisorGrowth(total, recorded); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
