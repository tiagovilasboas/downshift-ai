// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "github.com/tiagovilasboas/downshift-ai/internal/compressor"

// ghListFormats names the format of a `gh <group> list` run. In a pipe gh
// prints these lists as tab-separated rows, and a pr or issue row has no shape
// of its own, so the command line names the format. Any other gh subcommand
// returns "" and its output is detected as before.
var ghListFormats = map[Family]compressor.Format{
	FamilyGhRun:   compressor.FormatGhRunList,
	FamilyGhPr:    compressor.FormatGhPrList,
	FamilyGhIssue: compressor.FormatGhIssueList,
}

func ghListFormat(family Family, argv []string) compressor.Format {
	if len(argv) < 3 || argv[0] != "gh" || argv[2] != "list" {
		return ""
	}
	return ghListFormats[family]
}
