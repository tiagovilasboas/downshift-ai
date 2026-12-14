// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package mainwork

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

func TestResultSizes(t *testing.T) {
	b64 := strings.Repeat("A", 1000)
	cases := []struct {
		name        string
		in          any
		text, image int
	}{
		{"text only", map[string]any{"content": "hello"}, 5, 0},
		{"image only", map[string]any{"type": "image", "file": map[string]any{"base64": b64}}, 0, 1000 + len("image")},
		{"text and image", []any{
			map[string]any{"type": "text", "text": "abc"},
			map[string]any{"type": "image", "source": map[string]any{"type": "base64", "data": b64}},
		}, 3 + len("text"), 1000 + len("image") + len("base64")},
		{"nil", nil, 0, 0},
	}
	for _, c := range cases {
		text, image := ResultSizes(c.in)
		if text != c.text || image != c.image {
			t.Errorf("%s: got %d/%d want %d/%d", c.name, text, image, c.text, c.image)
		}
	}
}

func TestSummarize_ImagesLeftOutOfBuckets(t *testing.T) {
	caps := core.ClaudeCodeCaps
	now := time.Now()
	for _, c := range []struct {
		name       string
		call       Call
		wantBucket string
		wantImage  int
	}{
		{"text only", Call{ResultBytes: 5000}, Bucket4To20K, 0},
		{"image only", Call{ImageBytes: 200000}, "", 200000},
		{"text and image", Call{ResultBytes: 500, ImageBytes: 200000}, BucketUnder1K, 200000},
	} {
		c.call.Harness, c.call.Tool = "claude-code", "Read"
		rec, ok := Build(c.call, caps, now)
		if !ok {
			t.Fatalf("%s: not recorded", c.name)
		}
		if rec.ResultBytesBucket != c.wantBucket || rec.ImageBytes != c.wantImage {
			t.Errorf("%s: bucket %q image %d", c.name, rec.ResultBytesBucket, rec.ImageBytes)
		}
	}
}
