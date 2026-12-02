// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

// dockerPsTable builds a docker ps table from name, image, status, ports.
func dockerPsTable(rows [][4]string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "%-15s%-26s%-25s%-17s%-27s%-29s%s\n", "CONTAINER ID", "IMAGE", "COMMAND", "CREATED", "STATUS", "PORTS", "NAMES")
	for i, r := range rows {
		fmt.Fprintf(&b, "%-15s%-26s%-25s%-17s%-27s%-29s%s\n", fmt.Sprintf("%012x", 0xd23f128b2f33+i*7919), r[1], `"docker-entrypoint.s…"`, "5 days ago", r[2], r[3], r[0])
	}
	return []byte(b.String())
}

func TestDockerPsDigest(t *testing.T) {
	up := func(n int) [][4]string {
		var rows [][4]string
		for i := 0; i < n; i++ {
			rows = append(rows, [4]string{fmt.Sprintf("svc-web-%02d", i), "nginx:1.27", "Up 5 minutes", "0.0.0.0:80->80/tcp"})
		}
		return rows
	}
	tests := []struct {
		name  string
		rows  [][4]string
		want  []string
		avoid []string
		none  bool
	}{
		{
			name: "folds Up and Exited (0), keeps the rest whole",
			rows: append(up(8), [4]string{"svc-db", "postgres:16", "Exited (137) 1 hours ago", ""},
				[4]string{"svc-job", "redis:7", "Exited (0) 2 hours ago", ""},
				[4]string{"svc-api", "node:22", "Up 3 minutes (unhealthy)", ""},
				[4]string{"svc-loop", "node:22", "Restarting (1) 9s ago", ""},
				[4]string{"svc-ok", "node:22", "Up 3 minutes (healthy)", ""}),
			want: []string{
				"NAME\tIMAGE\tSTATUS\tPORTS\n",
				"svc-db\tpostgres:16\tExited (137) 1 hours ago\t\n",
				"svc-api\tnode:22\tUp 3 minutes (unhealthy)\t\n",
				"svc-loop\tnode:22\tRestarting (1) 9s ago\t\n",
				"... 10 of 13 containers folded (1 Exited (0), 9 Up)\n",
			},
			avoid: []string{"svc-web-00", "svc-job", "svc-ok"},
		},
		{
			name: "every container needs a look: no digest",
			rows: [][4]string{
				{"a", "x:1", "Exited (1) 1 hours ago", ""}, {"b", "x:1", "Paused", ""}, {"c", "x:1", "Created", ""},
				{"d", "x:1", "Dead", ""}, {"e", "x:1", "Exited (2) 1 hours ago", ""}, {"f", "x:1", "Up 1 minute (health: starting)", ""},
			},
			none: true,
		},
		{name: "short table: no digest", rows: up(3), none: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw := dockerPsTable(tc.rows)
			got, ok := StoredDigest(raw, FormatDockerPs, "")
			if ok == tc.none {
				t.Fatalf("ok=%v, want %v:\n%s", ok, !tc.none, got)
			}
			for _, w := range tc.want {
				if !strings.Contains(string(got), w) {
					t.Errorf("digest lacks %q:\n%s", w, got)
				}
			}
			for _, a := range tc.avoid {
				if strings.Contains(string(got), a) {
					t.Errorf("digest has %q:\n%s", a, got)
				}
			}
		})
	}
}

// podsTable builds a kubectl get pods -A table from ns, name, ready, status,
// restarts.
func podsTable(rows [][5]string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "%-17s%-30s%-8s%-19s%-15s%s\n", "NAMESPACE", "NAME", "READY", "STATUS", "RESTARTS", "AGE")
	for _, r := range rows {
		fmt.Fprintf(&b, "%-17s%-30s%-8s%-19s%-15s%s\n", r[0], r[1], r[2], r[3], r[4], "7d")
	}
	return []byte(b.String())
}

func TestKubectlPodsDigest(t *testing.T) {
	rows := [][5]string{
		{"shop", "api-1", "1/1", "Running", "0"},
		{"shop", "api-2", "1/1", "Running", "3"},
		{"shop", "api-3", "0/1", "CrashLoopBackOff", "14 (2m ago)"},
		{"shop", "api-4", "1/1", "Running", "9 (1h ago)"},
		{"shop", "job-1", "0/1", "Completed", "0"},
		{"ops", "web-1", "1/1", "Running", "1"},
		{"ops", "web-2", "2/2", "Running", "0"},
		{"ops", "web-3", "0/1", "Pending", "0"},
		{"ops", "web-4", "1/2", "Running", "0"},
	}
	got, ok := StoredDigest(podsTable(rows), FormatKubectlPods, "")
	if !ok {
		t.Fatal("no digest")
	}
	const want = "NAME\tREADY\tSTATUS\tRESTARTS\n" +
		"[shop]\napi-3\t0/1\tCrashLoopBackOff\t14\napi-4\t1/1\tRunning\t9\n" +
		"[ops]\nweb-3\t0/1\tPending\t0\nweb-4\t1/2\tRunning\t0\n" +
		"... 5 pods Running/Ready or Completed folded: shop 3 (1 restarted, max 3), ops 2 (1 restarted, max 1)\n"
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	// Without -A there is no namespace column.
	var b strings.Builder
	b.WriteString("NAME      READY   STATUS    RESTARTS   AGE\n")
	for i := 0; i < 7; i++ {
		fmt.Fprintf(&b, "pod-%d     1/1     Running   %d          1d\n", i, i%2)
	}
	got, ok = StoredDigest([]byte(b.String()), FormatKubectlPods, "")
	if !ok || string(got) != "... 7 pods Running/Ready or Completed folded: pods 7 (3 restarted, max 1)\n" {
		t.Errorf("ok=%v:\n%s", ok, got)
	}

	// Nothing to fold, or a short table: no digest.
	if _, ok := StoredDigest(podsTable(rows[2:3]), FormatKubectlPods, ""); ok {
		t.Error("digest for a short table")
	}
}
