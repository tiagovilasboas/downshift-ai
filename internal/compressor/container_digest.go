// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"sort"
	"strings"
)

// Stored digests of docker ps and kubectl get pods. With CCR on the raw table
// is stored, so the digest folds the rows that need no look into counts and
// keeps every other row whole; the retrieve marker brings the folded rows
// back. Without a store the lossless rewrites (docker.go, kubectl_pods.go)
// print every row, as before.

// containerDigestMin is the fewest rows a table needs for a digest.
const containerDigestMin = 6

// dockerHealthy is a container that needs no look: Up with no health note
// other than (healthy), or Exited with code 0.
func dockerHealthy(status string) (kind string, ok bool) {
	switch {
	case strings.HasPrefix(status, "Up ") && !strings.Contains(status, "("):
		return "Up", true
	case strings.HasPrefix(status, "Up ") && strings.HasSuffix(status, "(healthy)"):
		return "Up", true
	case strings.HasPrefix(status, "Exited (0)"):
		return "Exited (0)", true
	}
	return "", false
}

// dockerPsDigest keeps the containers that are unhealthy, restarting, paused,
// created, dead or Exited with a non-zero code, and folds the rest into one
// count line per kind. A table with nothing to fold has no digest.
func dockerPsDigest(input []byte) ([]byte, bool) {
	rows, reason := parseDockerPs(input)
	if reason != "" || len(rows) < containerDigestMin {
		return nil, false
	}
	var b strings.Builder
	counts := map[string]int{}
	var kinds []string
	kept := 0
	for _, r := range rows {
		kind, ok := dockerHealthy(r.status)
		if !ok {
			if kept == 0 {
				b.WriteString("NAME\tIMAGE\tSTATUS\tPORTS\n")
			}
			kept++
			b.WriteString(r.name + "\t" + r.image + "\t" + r.status + "\t" + r.ports + "\n")
			continue
		}
		if counts[kind] == 0 {
			kinds = append(kinds, kind)
		}
		counts[kind]++
	}
	if len(kinds) == 0 {
		return nil, false
	}
	sort.Strings(kinds)
	parts := make([]string, 0, len(kinds))
	for _, k := range kinds {
		parts = append(parts, fmt.Sprintf("%d %s", counts[k], k))
	}
	fmt.Fprintf(&b, "... %d of %d containers folded (%s)\n", len(rows)-kept, len(rows), strings.Join(parts, ", "))
	return []byte(b.String()), true
}

// podRestartsShown is the restart count from which a settled pod is still
// kept whole: it is flapping, and its name is worth a look.
const podRestartsShown = 5

// settled is a pod that needs no look: Running with every container ready, or
// Completed, and restarted fewer than podRestartsShown times (the digest
// counts the restarts of the folded ones).
func (p kubectlPod) settled() bool {
	n := 0
	if _, err := fmt.Sscanf(p.restarts, "%d", &n); err == nil && n >= podRestartsShown {
		return false
	}
	if p.status == "Completed" {
		return true
	}
	a, b, ok := strings.Cut(p.ready, "/")
	return ok && p.status == "Running" && a == b && a != "0"
}

// kubectlPodsDigest keeps the pods that are not Running with every container
// ready or Completed, and folds the others, restarted ones included, into one
// count per namespace. The count says how many of them restarted and the most
// restarts, so a flapping pod is not hidden.
func kubectlPodsDigest(input []byte) ([]byte, bool) {
	pods, withNS, reason := parseKubectlPods(input)
	if reason != "" || len(pods) < containerDigestMin {
		return nil, false
	}
	type fold struct{ n, restarted, most int }
	var order []string
	folds := map[string]*fold{}
	var b strings.Builder
	ns, kept, folded := "", 0, 0
	for _, p := range pods {
		if !p.settled() {
			if kept == 0 {
				b.WriteString("NAME\tREADY\tSTATUS\tRESTARTS\n")
			}
			kept++
			if withNS && p.ns != ns {
				ns = p.ns
				b.WriteString("[" + ns + "]\n")
			}
			b.WriteString(p.name + "\t" + p.ready + "\t" + p.status + "\t" + p.restarts + "\n")
			continue
		}
		f := folds[p.ns]
		if f == nil {
			f = &fold{}
			folds[p.ns] = f
			order = append(order, p.ns)
		}
		f.n++
		folded++
		var n int
		if _, err := fmt.Sscanf(p.restarts, "%d", &n); err == nil && n > 0 {
			f.restarted++
			f.most = max(f.most, n)
		}
	}
	if folded == 0 {
		return nil, false
	}
	fmt.Fprintf(&b, "... %d pods Running/Ready or Completed folded", folded)
	for i, k := range order {
		if i == 0 {
			b.WriteString(": ")
		} else {
			b.WriteString(", ")
		}
		f := folds[k]
		name := k
		if name == "" {
			name = "pods"
		}
		fmt.Fprintf(&b, "%s %d", name, f.n)
		if f.restarted > 0 {
			fmt.Fprintf(&b, " (%d restarted, max %d)", f.restarted, f.most)
		}
	}
	b.WriteString("\n")
	return []byte(b.String()), true
}
