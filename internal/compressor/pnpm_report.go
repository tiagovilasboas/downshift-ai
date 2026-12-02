// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

// FormatPnpmOutdated is the table `pnpm outdated` prints: one boxed row per
// package (Package, Current, Latest, and with --long a Details column). pnpm
// exits 1 when a package is outdated. It is command-directed.
const FormatPnpmOutdated Format = "pnpm_outdated"

// FormatPnpmAudit is the report `pnpm audit` prints: one box per advisory
// (severity and title, then Package, Vulnerable versions, Patched versions,
// Paths, More info), and the totals below. pnpm exits 1 when it finds one.
// It is command-directed.
const FormatPnpmAudit Format = "pnpm_audit"

// pnpmAuditLabels are the short labels of the known advisory fields; an empty
// label prints the value alone. A field it does not know keeps its own name.
var pnpmAuditLabels = map[string]string{
	"Vulnerable versions": "vulnerable",
	"Patched versions":    "patched",
	"Paths":               "paths",
	"More info":           "",
}

var pnpmAuditSeverities = map[string]bool{"low": true, "moderate": true, "high": true, "critical": true}

// compressPnpmOutdated prints each table row as its cells, two spaces apart,
// without the box borders: every package, version and column stays. A line
// outside the table stays as printed. Output with no table stays raw.
func compressPnpmOutdated(input []byte) ([]byte, bool, string) {
	parts, ok := parseBoxes(commandLines(input))
	if !ok {
		return input, false, "pnpm_outdated_unknown_shape"
	}
	var out strings.Builder
	tables := 0
	for _, p := range parts {
		if !p.isBox() {
			out.WriteString(p.line + "\n")
			continue
		}
		tables++
		for _, row := range p.rows {
			cells := make([]string, len(row))
			for i, c := range row {
				cells[i] = boxCellText(c)
			}
			out.WriteString(strings.Join(cells, "  ") + "\n")
		}
	}
	if tables == 0 || out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, "pnpm_outdated_borders_dropped"
}

// compressPnpmAudit prints each advisory box as one line: severity, package
// and title, then every other field in order ("vulnerable <range> | patched
// <range> | paths <path>; <path> | <advisory URL>"). Every advisory and every
// field value stays; lines outside the boxes (the totals, a warning) stay as
// printed. A box that is not a two-column advisory keeps the report raw.
func compressPnpmAudit(input []byte) ([]byte, bool, string) {
	parts, ok := parseBoxes(commandLines(input))
	if !ok {
		return input, false, "pnpm_audit_unknown_shape"
	}
	var out strings.Builder
	boxes := 0
	for _, p := range parts {
		if !p.isBox() {
			out.WriteString(p.line + "\n")
			continue
		}
		line, ok := pnpmAdvisoryLine(p.rows)
		if !ok {
			return input, false, "pnpm_audit_unknown_shape"
		}
		boxes++
		out.WriteString(line + "\n")
	}
	if boxes == 0 || out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, "pnpm_audit_one_line_per_advisory"
}

// pnpmAdvisoryLine renders one advisory box; ok is false when the box is not
// a two-column table headed by a severity.
func pnpmAdvisoryLine(rows [][][]string) (string, bool) {
	if len(rows) == 0 || len(rows[0]) != 2 {
		return "", false
	}
	severity := boxCellText(rows[0][0])
	if !pnpmAuditSeverities[severity] {
		return "", false
	}
	head := severity
	var fields []string
	for _, row := range rows[1:] {
		key, val := boxCellText(row[0]), boxCellText(row[1])
		if key == "Package" {
			head += " " + val
			continue
		}
		label, known := pnpmAuditLabels[key]
		switch {
		case !known:
			fields = append(fields, key+": "+val)
		case label == "":
			fields = append(fields, val)
		default:
			fields = append(fields, label+" "+val)
		}
	}
	return strings.Join(append([]string{head + ": " + boxCellText(rows[0][1])}, fields...), " | "), true
}
