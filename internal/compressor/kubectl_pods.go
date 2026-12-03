// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// kubectl get pods prints a padded table; the view keeps NAME, READY, STATUS
// and RESTARTS, tab-separated, and drops AGE. With -A (--all-namespaces) the
// table starts with NAMESPACE: each run of rows of one namespace prints under
// one "[namespace]" line instead of repeating it on every row. When three or
// more pods are healthy (Running with every container ready, or Completed, and
// never restarted) they fold into one count line per status and namespace;
// every other pod keeps its row.
var reKubectlPodsHeader = lazyre.New(`^(?:NAMESPACE\s+)?NAME\s+READY\s+STATUS\s+RESTARTS\s+AGE`)

// isKubectlGetPods detects kubectl get pods output.
func isKubectlGetPods(input []byte) bool {
	return reKubectlPodsHeader.Match(input)
}

// kubectlPodCols are the byte offsets of the columns in the header.
type kubectlPodCols struct{ name, ready, status, restarts, age int }

// field is the trimmed text of a row between two column offsets (end < 0: to
// the end).
func field(row string, start, end int) string {
	if start >= len(row) {
		return ""
	}
	if end < 0 || end > len(row) {
		end = len(row)
	}
	return strings.TrimSpace(row[start:end])
}

// parseKubectlPods reads the rows of a kubectl get pods table. A reason other
// than "" says why the table is not read.
func parseKubectlPods(input []byte) (pods []kubectlPod, withNS bool, reason string) {
	lines := strings.Split(string(input), "\n")
	header := lines[0]
	if !reKubectlPodsHeader.MatchString(header) {
		return nil, false, "kubectl_pods_header_not_found"
	}
	withNS = strings.HasPrefix(header, "NAMESPACE")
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
		return nil, withNS, "kubectl_pods_unrecognised_row_preserved"
	}
	for _, row := range lines[1:] {
		if row == "" {
			continue
		}
		p := kubectlPod{name: field(row, c.name, c.ready), ready: field(row, c.ready, c.status), status: field(row, c.status, c.restarts)}
		if p.name == "" {
			continue
		}
		if withNS {
			p.ns = field(row, 0, c.name)
		}
		p.restarts = field(row, c.restarts, c.age)
		// Just the count: "14 (2m ago)" is 14.
		if i := strings.Index(p.restarts, " "); i > 0 {
			p.restarts = p.restarts[:i]
		}
		pods = append(pods, p)
	}
	return pods, withNS, ""
}

func compressKubectlGetPods(input []byte) ([]byte, bool, string) {
	pods, withNS, reason := parseKubectlPods(input)
	if reason != "" {
		return input, false, reason
	}
	healthy := 0
	for _, p := range pods {
		if p.healthy() {
			healthy++
		}
	}
	fold := healthy >= kubectlFoldHealthy
	var out strings.Builder
	if !fold || healthy < len(pods) {
		out.WriteString("NAME\tREADY\tSTATUS\tRESTARTS\n")
	}
	ns := ""
	for _, p := range pods {
		if fold && p.healthy() {
			continue
		}
		if withNS && p.ns != ns {
			ns = p.ns
			out.WriteString("[" + ns + "]\n")
		}
		out.WriteString(p.name + "\t" + p.ready + "\t" + p.status + "\t" + p.restarts + "\n")
	}
	if fold {
		out.WriteString(healthySummary(pods, healthy < len(pods)) + "\n")
	}
	return []byte(out.String()), true, "kubectl_pods_compacted"
}

// kubectlFoldHealthy is the fewest healthy pods that fold into one count line.
const kubectlFoldHealthy = 3

type kubectlPod struct{ ns, name, ready, status, restarts string }

// healthy is a pod that needs no look: Running with every container ready and
// no restart, or Completed with no restart.
func (p kubectlPod) healthy() bool {
	if p.restarts != "0" {
		return false
	}
	if p.status == "Completed" {
		return true
	}
	a, b, ok := strings.Cut(p.ready, "/")
	return ok && p.status == "Running" && a == b && a != "0"
}

// healthySummary is the line that stands for the healthy pods: how many, of
// which status, and per namespace in first-seen order.
func healthySummary(pods []kubectlPod, more bool) string {
	running, completed := 0, 0
	var order []string
	perNS := map[string]int{}
	for _, p := range pods {
		if !p.healthy() {
			continue
		}
		if p.status == "Completed" {
			completed++
		} else {
			running++
		}
		if p.ns != "" {
			if perNS[p.ns] == 0 {
				order = append(order, p.ns)
			}
			perNS[p.ns]++
		}
	}
	var b strings.Builder
	if more {
		b.WriteString("+ ")
	}
	switch {
	case completed == 0:
		fmt.Fprintf(&b, "%d pods Running and ready, no restarts", running)
	case running == 0:
		fmt.Fprintf(&b, "%d pods Completed, no restarts", completed)
	default:
		fmt.Fprintf(&b, "%d pods healthy (%d Running and ready, %d Completed), no restarts", running+completed, running, completed)
	}
	for i, n := range order {
		if i == 0 {
			b.WriteString(": ")
		} else {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s %d", n, perNS[n])
	}
	return b.String()
}
