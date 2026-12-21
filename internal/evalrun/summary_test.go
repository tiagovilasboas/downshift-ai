// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"bytes"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	for _, c := range []struct {
		passes, runs int
		want         string
	}{{3, 3, AllPass}, {0, 3, AllFail}, {1, 3, Flaky}, {0, 0, AllFail}} {
		if got := Classify(c.passes, c.runs); got != c.want {
			t.Errorf("Classify(%d,%d) = %s, want %s", c.passes, c.runs, got, c.want)
		}
	}
}

func TestSummarizeMedianAndText(t *testing.T) {
	rs := []Result{
		{TaskID: "b", Pass: true, WallMS: 300},
		{TaskID: "a", Pass: true, WallMS: 100},
		{TaskID: "b", Pass: false, WallMS: 100},
		{TaskID: "b", Pass: true, WallMS: 200},
		{TaskID: "a", Pass: true, WallMS: 300},
	}
	sum := Summarize(rs)
	if len(sum) != 2 || sum[0].TaskID != "b" || sum[0].MedianWallMS != 200 || sum[0].Consistency != Flaky {
		t.Fatalf("summary b = %+v", sum)
	}
	if sum[1].MedianWallMS != 200 || sum[1].Consistency != AllPass || sum[1].PassRate != 1 {
		t.Fatalf("summary a = %+v", sum[1])
	}
	var buf bytes.Buffer
	WriteText(&buf, sum)
	if !strings.Contains(buf.String(), "total: 4/5 runs pass (80%) across 2 tasks") {
		t.Errorf("text = %q", buf.String())
	}
}
