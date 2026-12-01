// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// kubectl get pods prints a padded table; the view keeps NAME, READY, STATUS
// and RESTARTS, tab-separated, and drops AGE. With -A (--all-namespaces) the
// table starts with NAMESPACE: each run of rows of one namespace prints under
// one "[namespace]" line instead of repeating it on every row.
var reKubectlPodsHeader = lazyre.New(`^(?:NAMESPACE\s+)?NAME\s+READY\s+STATUS\s+RESTARTS\s+AGE`)

// isKubectlGetPods detects kubectl get pods output.
func isKubectlGetPods(input []byte) bool {
	return reKubectlPodsHeader.Match(input)
}

// kubectlPodCols are the byte offsets of the columns in the header.
type kubectlPodCols struct{ name, ready, status, restarts, age int }

// podField is the text of a row between two column offsets (end < 0: to the end).
func field(row string, start, end int) string {
	if start >= len(row) {
		return ""
	}
	if end < 0 || end > len(row) {
		end = len(row)
	}
	return strings.TrimSpace(row[start:end])
}

func compressKubectlGetPods(input []byte) ([]byte, bool, string) {
	lines := strings.Split(string(input), "\n")
	header := lines[0]
	if !reKubectlPodsHeader.MatchString(header) {
		return input, false, "kubectl_pods_header_not_found"
	}
	withNS := strings.HasPrefix(header, "NAMESPACE")
	c := kubectlPodCols{
		name:     strings.Index(header, "NAME "),
		ready:    strings.Index(header, "READY"),
		status:   strings.Index(header, "STATUS"),
		restarts: strings.Index(header, "RESTARTS"),
		age:      strings.Index(header, "AGE"),
	}
	if withNS {
		c.name = strings.Index(header, " NAME ") + 1
	}
	rowOK := isKubectlPodRow
	if withNS {
		rowOK = func(f []string) bool { return len(f) >= 6 && isKubectlPodRow(f[1:]) }
	}
	if !tableRowsRecognised(bytes.Split(input, []byte("\n")), rowOK) {
		return input, false, "kubectl_pods_unrecognised_row_preserved"
	}
	var out strings.Builder
	out.WriteString("NAME\tREADY\tSTATUS\tRESTARTS\n")
	ns := ""
	for _, row := range lines[1:] {
		if row == "" {
			continue
		}
		name := field(row, c.name, c.ready)
		if name == "" {
			continue
		}
		if withNS {
			if n := field(row, 0, c.name); n != ns {
				ns = n
				out.WriteString("[" + ns + "]\n")
			}
		}
		restarts := field(row, c.restarts, c.age)
		// Just the count: "14 (2m ago)" is 14.
		if i := strings.Index(restarts, " "); i > 0 {
			restarts = restarts[:i]
		}
		out.WriteString(name + "\t" + field(row, c.ready, c.status) + "\t" + field(row, c.status, c.restarts) + "\t" + restarts + "\n")
	}
	return []byte(out.String()), true, "kubectl_pods_compacted"
}
