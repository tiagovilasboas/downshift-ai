// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var tabColor = regexp.MustCompile(`--(accent|warn|fail|dim|run):#([0-9a-f]{3,6})`)

// tabPalette is the colors one theme of the tab declares, by name.
func tabPalette(t *testing.T, selector string) map[string]string {
	t.Helper()
	_, rest, ok := strings.Cut(panelTabHTML, selector+"{")
	if !ok {
		t.Fatalf("the page has no %s", selector)
	}
	rule, _, _ := strings.Cut(rest, "}")
	out := map[string]string{}
	for _, m := range tabColor.FindAllStringSubmatch(rule, -1) {
		hex := m[2]
		if len(hex) == 3 {
			hex = strings.Repeat(hex[:1], 2) + strings.Repeat(hex[1:2], 2) + strings.Repeat(hex[2:], 2)
		}
		out[m[1]] = hex
	}
	if len(out) < 4 {
		t.Fatalf("%s declares %v, want at least four colors", selector, out)
	}
	return out
}

func luminance(t *testing.T, hex string) float64 {
	t.Helper()
	n, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	sum := 0.0
	for shift, weight := range map[uint]float64{16: .2126, 8: .7152, 0: .0722} {
		c := float64(n>>shift&0xff) / 255
		if c <= .03928 {
			c /= 12.92
		} else {
			c = math.Pow((c+.055)/1.055, 2.4)
		}
		sum += c * weight
	}
	return sum
}

// Every color of the tab is used as small text, so it needs 4.5:1 (WCAG AA) on
// a card, which is the page under its --card tint.
func TestPanelTabColorsAreReadableInBothThemes(t *testing.T) {
	for selector, card := range map[string]string{":root": "272727", ":root[data-theme=light]": "f6f6f6",
		":root[data-web]": "111111", ":root[data-web][data-theme=light]": "ffffff"} {
		for name, hex := range tabPalette(t, selector) {
			a, b := luminance(t, hex), luminance(t, card)
			if ratio := (math.Max(a, b) + .05) / (math.Min(a, b) + .05); ratio < 4.5 {
				t.Errorf("%s --%s #%s has contrast %.1f on a card, want 4.5", selector, name, hex, ratio)
			}
		}
	}
}
