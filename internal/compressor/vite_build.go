// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

var (
	reViteBuildHeader = lazyre.New(`^vite v\d+\.\d+\.\d+\S* building .*\.\.\.$`)
	reViteBuildDone   = lazyre.New(`^✓ built in (\d+(?:\.\d+)?m?s)$`)
	reViteModules     = lazyre.New(`^✓ (\d+) modules transformed\.$`)
	reViteRow         = lazyre.New(`^(\S+)\s+(\d+(?:\.\d+)?) (B|kB|MB)(?: │ gzip:\s+(\d+(?:\.\d+)?) (B|kB|MB))?(?: │ map:\s+\d+(?:\.\d+)? (?:B|kB|MB))?$`)
	reViteFailure     = lazyre.New(`(?i)\b(?:error|failed|failure|exception)\b`)
)

// viteProgress are the phase lines vite prints before the asset table.
var viteProgress = map[string]bool{
	"transforming...":        true,
	"rendering chunks...":    true,
	"computing gzip size...": true,
}

// viteBuildCodeRows is how many code bundles (.js, .css, .html) a summary
// lists by name, largest first; the rest are counted with the other files.
const viteBuildCodeRows = 12

// viteBuildMinRows is the smallest asset table worth folding.
const viteBuildMinRows = 8

type viteRow struct {
	name       string
	kb, gzipKB float64
	hasGzip    bool
}

// isViteBuild reports a `vite build` transcript, behind a package script
// banner or not: progress lines, one row per emitted file, "✓ built in".
func isViteBuild(input []byte) bool {
	body := dropScriptBanner(input)
	first, _, _ := strings.Cut(string(body), "\n")
	return reViteBuildHeader.MatchString(first)
}

// compressViteBuild folds the asset table of a complete, successful vite
// build. A failed or incomplete build, or one with a line it does not know
// in the table, stays raw; other lines (warnings) are kept verbatim.
func compressViteBuild(input []byte) ([]byte, bool, string) {
	if len(input) == 0 || len(input) > MaxProcessableBytes || input[len(input)-1] != '\n' ||
		!utf8.Valid(input) || strings.ContainsAny(string(input), "\r\x00\x1b") {
		return input, false, "vite_build_invalid_or_incomplete_input"
	}
	if reViteFailure.Match(input) {
		return input, false, "vite_build_diagnostic_preserved"
	}
	lines := strings.Split(strings.TrimSuffix(string(dropScriptBanner(input)), "\n"), "\n")
	if len(lines) == 0 || !reViteBuildHeader.MatchString(lines[0]) {
		return input, false, "vite_build_unrecognized_transcript"
	}
	version := strings.Fields(lines[0])[1]

	var rows []viteRow
	var kept []string
	modules, duration := "", ""
	inTable, tableDone := false, false
	for _, line := range lines[1:] {
		switch {
		case viteProgress[line]:
			if inTable || tableDone {
				return input, false, "vite_build_unexpected_phase_order"
			}
		case reViteModules.MatchString(line):
			modules = reViteModules.FindStringSubmatch(line)[1]
		case reViteBuildDone.MatchString(line):
			if duration != "" {
				return input, false, "vite_build_multiple_builds_preserved"
			}
			duration = reViteBuildDone.FindStringSubmatch(line)[1]
			inTable, tableDone = false, true
		case line == "":
			if inTable {
				inTable, tableDone = false, true
			}
		default:
			m := reViteRow.FindStringSubmatch(line)
			if m == nil || tableDone {
				if inTable {
					return input, false, "vite_build_unrecognized_table_row"
				}
				kept = append(kept, line)
				continue
			}
			inTable = true
			r := viteRow{name: m[1], kb: viteKB(m[2], m[3])}
			if m[4] != "" {
				r.gzipKB, r.hasGzip = viteKB(m[4], m[5]), true
			}
			rows = append(rows, r)
		}
	}
	if duration == "" {
		return input, false, "vite_build_incomplete_transcript"
	}
	if len(rows) < viteBuildMinRows {
		return input, false, "vite_build_small_table_preserved"
	}

	var code, other []viteRow
	for _, r := range rows {
		switch path.Ext(r.name) {
		case ".js", ".mjs", ".cjs", ".css", ".html":
			code = append(code, r)
		default:
			other = append(other, r)
		}
	}
	sort.SliceStable(code, func(i, j int) bool { return code[i].kb > code[j].kb })
	if len(code) > viteBuildCodeRows {
		other = append(other, code[viteBuildCodeRows:]...)
		code = code[:viteBuildCodeRows]
	}

	var total float64
	for _, r := range rows {
		total += r.kb
	}
	var b strings.Builder
	fmt.Fprintf(&b, "vite %s build ok", version)
	if modules != "" {
		fmt.Fprintf(&b, ": %s modules", modules)
	}
	fmt.Fprintf(&b, ", %d files, %s in %s\n", len(rows), viteSize(total), duration)
	for _, r := range code {
		fmt.Fprintf(&b, "%s %s", r.name, viteSize(r.kb))
		if r.hasGzip {
			fmt.Fprintf(&b, " (gzip %s)", viteSize(r.gzipKB))
		}
		b.WriteByte('\n')
	}
	if len(other) > 0 {
		var kb float64
		exts := map[string]int{}
		for _, r := range other {
			kb += r.kb
			ext := strings.TrimPrefix(path.Ext(r.name), ".")
			if ext == "" {
				ext = "other"
			}
			exts[ext]++
		}
		fmt.Fprintf(&b, "+%d more files, %s: %s\n", len(other), viteSize(kb), viteExtCounts(exts))
	}
	for _, l := range kept {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	out := []byte(b.String())
	if len(out)+goLosslessMinGain > len(input) {
		return input, false, noGainReasonText
	}
	return out, true, fmt.Sprintf("compressed vite build asset table (%d files)", len(rows))
}

func viteKB(n, unit string) float64 {
	v, _ := strconv.ParseFloat(n, 64)
	switch unit {
	case "B":
		return v / 1000
	case "MB":
		return v * 1000
	}
	return v
}

func viteSize(kb float64) string {
	if kb >= 1000 {
		return strconv.FormatFloat(kb/1000, 'f', 2, 64) + " MB"
	}
	return strconv.FormatFloat(kb, 'f', 2, 64) + " kB"
}

// viteExtCounts lists extensions by count, then name: "woff2 20, png 4".
func viteExtCounts(exts map[string]int) string {
	keys := make([]string, 0, len(exts))
	for k := range exts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if exts[keys[i]] != exts[keys[j]] {
			return exts[keys[i]] > exts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + " " + strconv.Itoa(exts[k])
	}
	return strings.Join(parts, ", ")
}
