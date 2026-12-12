// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// parseSinceDuration parses a positive lookback window such as 24h, 7d, 2w or 90m.
func parseSinceDuration(s string) (time.Duration, error) {
	if s == "" {
		return 0, fmt.Errorf("bad --since %q (use 24h, 7d, 2w)", s)
	}
	if n, ok := strings.CutSuffix(s, "w"); ok {
		weeks, err := strconv.Atoi(n)
		if err != nil || weeks <= 0 {
			return 0, fmt.Errorf("bad --since %q (use 24h, 7d, 2w)", s)
		}
		return time.Duration(weeks) * 7 * 24 * time.Hour, nil
	}
	if n, ok := strings.CutSuffix(s, "d"); ok {
		days, err := strconv.Atoi(n)
		if err != nil || days <= 0 {
			return 0, fmt.Errorf("bad --since %q (use 24h, 7d, 2w)", s)
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("bad --since %q (use 24h, 7d, 2w)", s)
	}
	return d, nil
}

// parseSinceDays converts a --since window into a positive day count, rounding
// sub-day durations up to 1 day so they never collapse to 0 (all time).
func parseSinceDays(s string) (int, error) {
	d, err := parseSinceDuration(s)
	if err != nil {
		return 0, err
	}
	return int((d + 24*time.Hour - 1) / (24 * time.Hour)), nil
}

// parseDaysFlag parses a non-negative --days value.
func parseDaysFlag(raw string) (int, error) {
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid --days value: %s", raw)
	}
	return int(n), nil
}

// joinValueFlags turns the space form of a value flag ("--days", "7") into the
// "--days=7" form every parser here reads. A flag with no next argument, or
// one already written with "=", is left as is.
func joinValueFlags(args []string, names ...string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		joined := false
		for _, n := range names {
			if args[i] == n && i+1 < len(args) {
				out = append(out, n+"="+args[i+1])
				i++
				joined = true
				break
			}
		}
		if !joined {
			out = append(out, args[i])
		}
	}
	return out
}
