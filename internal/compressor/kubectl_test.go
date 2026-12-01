// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

func TestDetectKubectlPods(t *testing.T) {
	pods := "NAME                     READY   STATUS    RESTARTS   AGE\n" +
		"web-7d9f8c-abc           1/1     Running   3          2d\n"
	if f, fail := detectFormat([]byte(pods)); f != FormatKubectlPods || fail {
		t.Fatalf("kubectl pods: format=%q fail=%v", f, fail)
	}
}

func TestCompressKubectlGetPods(t *testing.T) {
	in := "NAME                     READY   STATUS    RESTARTS   AGE\n" +
		"web-7d9f8c-abc           1/1     Running   3          2d\n" +
		"cache-5b6c7d-xyz         1/1     Running   0          5d\n" +
		"api-1                    0/1     Running   0          2m\n"
	out, applied, reason := compressKubectlGetPods([]byte(in))
	if !applied || reason != "kubectl_pods_compacted" {
		t.Fatalf("applied=%v reason=%q", applied, reason)
	}
	s := string(out)
	for _, want := range []string{"NAME\tREADY\tSTATUS\tRESTARTS", "web-7d9f8c-abc\t1/1\tRunning\t3", "cache-5b6c7d-xyz\t1/1\tRunning\t0", "api-1\t0/1\tRunning\t0"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in:\n%s", want, s)
		}
	}
	// READY is kept (a 0/1 row is not healthy); AGE is dropped.
	if strings.Contains(s, "AGE") {
		t.Errorf("AGE column leaked:\n%s", s)
	}
}

func TestCompressKubectlLogsDedup(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 6; i++ {
		b.WriteString("level=info msg=\"reconciling\"\n")
	}
	b.WriteString("level=info msg=\"done\"\n")
	out, applied, reason := compressKubectlLogs([]byte(b.String()))
	if !applied || reason != "kubectl_logs_deduplicated" {
		t.Fatalf("applied=%v reason=%q", applied, reason)
	}
	s := string(out)
	if !strings.Contains(s, "level=info msg=\"reconciling\" (×6)") {
		t.Errorf("missing deduplicated count:\n%s", s)
	}
	if !strings.Contains(s, "level=info msg=\"done\"") {
		t.Errorf("dropped unique trailing line:\n%s", s)
	}
}

func TestCompressKubectlLogsNoDuplicates(t *testing.T) {
	in := "line a\nline b\nline c\nline d\nline e\nline f\n"
	out, applied, reason := compressKubectlLogs([]byte(in))
	if applied || reason != "kubectl_logs_no_duplicates" {
		t.Fatalf("applied=%v reason=%q", applied, reason)
	}
	if string(out) != in {
		t.Errorf("mutated unique logs:\n%s", string(out))
	}
}

// With -A the NAMESPACE column comes first: each run of one namespace prints
// under one "[namespace]" line, and a restart note keeps only its count.
func TestCompressKubectlGetPodsAllNamespaces(t *testing.T) {
	in := "NAMESPACE     NAME                       READY   STATUS             RESTARTS       AGE\n" +
		"checkout      api-6f7c9d8b5-x2k9p        1/1     Running            0              3d\n" +
		"checkout      worker-5d8f6c7b9-q8w4z     0/1     CrashLoopBackOff   14 (2m ago)    3d\n" +
		"kube-system   coredns-5d78c9869d-abcde   1/1     Running            2              9d\n"
	if f, fail := detectFormat([]byte(in)); f != FormatKubectlPods || fail {
		t.Fatalf("format=%q fail=%v", f, fail)
	}
	out, applied, reason := compressKubectlGetPods([]byte(in))
	if !applied || reason != "kubectl_pods_compacted" {
		t.Fatalf("applied=%v reason=%q", applied, reason)
	}
	want := "NAME\tREADY\tSTATUS\tRESTARTS\n" +
		"[checkout]\napi-6f7c9d8b5-x2k9p\t1/1\tRunning\t0\nworker-5d8f6c7b9-q8w4z\t0/1\tCrashLoopBackOff\t14\n" +
		"[kube-system]\ncoredns-5d78c9869d-abcde\t1/1\tRunning\t2\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// Healthy pods fold into one count line; a pod that is not ready, restarted or
// not Running keeps its row.
func TestCompressKubectlGetPodsFoldsHealthy(t *testing.T) {
	head := "NAMESPACE            NAME                         READY   STATUS             RESTARTS      AGE\n"
	row := func(ns, name, ready, status, restarts string) string {
		return fmt.Sprintf("%-20s %-28s %-7s %-18s %-13s 44s\n", ns, name, ready, status, restarts)
	}
	healthy := row("kube-system", "coredns-559f6c778d-52cqd", "1/1", "Running", "0") +
		row("kube-system", "etcd-control-plane", "1/1", "Running", "0") +
		row("kube-system", "kube-proxy-v8trj", "2/2", "Running", "0") +
		row("local-path-storage", "local-path-provisioner-7gztn", "1/1", "Running", "0") +
		row("batch", "migrate-29dk2", "0/1", "Completed", "0")
	out, applied, _ := compressKubectlGetPods([]byte(head + healthy))
	if want := "5 pods healthy (4 Running and ready, 1 Completed), no restarts: kube-system 3, local-path-storage 1, batch 1\n"; !applied || string(out) != want {
		t.Errorf("all healthy: got %q, want %q", out, want)
	}
	mixed := head + healthy +
		row("checkout", "worker-q8w4z", "0/1", "CrashLoopBackOff", "14 (2m ago)") +
		row("checkout", "api-x2k9p", "0/1", "Running", "0") +
		row("checkout", "cache-k2j3", "1/1", "Running", "1")
	out, _, _ = compressKubectlGetPods([]byte(mixed))
	want := "NAME\tREADY\tSTATUS\tRESTARTS\n[checkout]\nworker-q8w4z\t0/1\tCrashLoopBackOff\t14\napi-x2k9p\t0/1\tRunning\t0\ncache-k2j3\t1/1\tRunning\t1\n" +
		"+ 5 pods healthy (4 Running and ready, 1 Completed), no restarts: kube-system 3, local-path-storage 1, batch 1\n"
	if string(out) != want {
		t.Errorf("mixed: got\n%s\nwant\n%s", out, want)
	}
}
