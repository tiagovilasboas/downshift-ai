// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"strings"
	"testing"
)

// With CCR on, docker ps and kubectl get pods print their digest and the
// retrieve marker and store the raw table. With no store (CCR off), or on an
// anti-loop rerun of a failed command, every row stays, as before.
func TestCompactHeld_ContainerTableDigest(t *testing.T) {
	var docker strings.Builder
	fmt.Fprintf(&docker, "%-15s%-26s%-25s%-17s%-27s%-29s%s\n", "CONTAINER ID", "IMAGE", "COMMAND", "CREATED", "STATUS", "PORTS", "NAMES")
	for i := 0; i < 30; i++ {
		status := "Up 5 minutes"
		if i == 4 {
			status = "Exited (137) 1 hours ago"
		}
		fmt.Fprintf(&docker, "%-15s%-26s%-25s%-17s%-27s%-29s%s\n", fmt.Sprintf("%012x", 0xd23f128b2f33+i*7919), "nginx:1.27", `"docker-entrypoint.s…"`, "5 days ago", status, "0.0.0.0:80->80/tcp", fmt.Sprintf("svc-web-%02d", i))
	}
	var pods strings.Builder
	fmt.Fprintf(&pods, "%-17s%-30s%-8s%-19s%-15s%s\n", "NAMESPACE", "NAME", "READY", "STATUS", "RESTARTS", "AGE")
	for i := 0; i < 30; i++ {
		status, ready, restarts := "Running", "1/1", fmt.Sprint(i%3)
		if i == 4 {
			status, ready = "CrashLoopBackOff", "0/1"
		}
		fmt.Fprintf(&pods, "%-17s%-30s%-8s%-19s%-15s%s\n", "shop", fmt.Sprintf("api-%02d-5c9f8d7b6", i), ready, status, restarts, "7d")
	}
	tests := []struct {
		name   string
		family Family
		argv   []string
		raw    string
		kept   string
		folded string
	}{
		{"docker ps", FamilyDockerPS, []string{"docker", "ps", "-a"}, docker.String(), "svc-web-04\tnginx:1.27\tExited (137) 1 hours ago", "... 29 of 30 containers folded (29 Up)"},
		{"kubectl get pods", FamilyKubectlGet, []string{"kubectl", "get", "pods", "-A"}, pods.String(), "api-04-5c9f8d7b6\t0/1\tCrashLoopBackOff\t1", "... 29 pods Running/Ready or Completed folded: shop 29 (19 restarted, max 2)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw := []byte(tc.raw)
			var stored []byte
			keep := func(b []byte) (string, bool) { stored = b; return "abc123", true }
			h := compactHeld(tc.argv, raw, tc.family, 0, false, keep, nil, false, balanceConfig{})
			out := string(h.out)
			if !h.compacted || string(stored) != tc.raw || !strings.Contains(out, tc.kept) || !strings.Contains(out, tc.folded) ||
				!strings.Contains(out, "downshift retrieve abc123]") {
				t.Fatalf("compacted=%v stored=%d:\n%s", h.compacted, len(stored), out)
			}
			if strings.Contains(out, "-00") || strings.Contains(out, "-10") {
				t.Errorf("a folded row is printed:\n%s", out)
			}

			for name, c := range map[string]struct {
				keep func([]byte) (string, bool)
				bal  balanceConfig
			}{
				"ccr off":         {nil, balanceConfig{}},
				"anti-loop rerun": {keep, balanceConfig{bypassFail: true}},
			} {
				stored = nil
				code := 0
				if name == "anti-loop rerun" {
					code = 1
				}
				h := compactHeld(tc.argv, raw, tc.family, code, false, c.keep, nil, false, c.bal)
				if strings.Contains(string(h.out), "folded") || (name == "ccr off" && !strings.Contains(string(h.out), "-10")) {
					t.Errorf("%s: want every row, got:\n%s", name, h.out)
				}
			}
		})
	}
}
