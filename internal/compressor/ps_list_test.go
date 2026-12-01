// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

// A table that fits keeps every row and every command whole: only the column
// padding goes, with the lossless reason (no marker).
func TestCompressPsListPaddingOnly(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"linux aux",
			"USER         PID %CPU %MEM    VSZ   RSS TTY      STAT START   TIME COMMAND\n" +
				"root           1  0.0  0.1 167744 11800 ?        Ss   Nov30   0:12 /sbin/init splash\n" +
				"dev         4121  3.5  1.2 912340 98000 pts/0    Sl+  09:14   1:02 node  server.js --port 3000\n",
			"USER PID %CPU %MEM VSZ RSS TTY STAT START TIME COMMAND\n" +
				"root 1 0.0 0.1 167744 11800 ? Ss Nov30 0:12 /sbin/init splash\n" +
				"dev 4121 3.5 1.2 912340 98000 pts/0 Sl+ 09:14 1:02 node  server.js --port 3000\n"},
		{"macos aux",
			"USER               PID  %CPU %MEM      VSZ    RSS   TT  STAT STARTED      TIME COMMAND\n" +
				"dev               2445 235.4  4.4 1957428464 829264   ??  S     4:01AM  30:08.37 /Applications/Editor.app/Contents/MacOS/Editor Helper (Renderer)\n",
			"USER PID %CPU %MEM VSZ RSS TT STAT STARTED TIME COMMAND\n" +
				"dev 2445 235.4 4.4 1957428464 829264 ?? S 4:01AM 30:08.37 /Applications/Editor.app/Contents/MacOS/Editor Helper (Renderer)\n"},
		{"ef",
			"UID          PID    PPID  C STIME TTY          TIME CMD\n" +
				"root           2       0  0 Nov30 ?        00:00:00 [kthreadd]\n",
			"UID PID PPID C STIME TTY TIME CMD\nroot 2 0 0 Nov30 ? 00:00:00 [kthreadd]\n"},
		{"fields without a command",
			"  PID  %CPU   RSS\n    1   0.0 11800\n  412  12.5 98000\n",
			"PID %CPU RSS\n1 0.0 11800\n412 12.5 98000\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ok, why := compressPsList([]byte(c.in))
			if !ok || string(out) != c.want || why != PsPaddingReason || !IsLosslessReason(why) {
				t.Fatalf("ok=%v (%s)\n%s\nwant:\n%s", ok, why, out, c.want)
			}
		})
	}
}

// psAux builds a ps aux table of n rows; row i has %CPU cpu(i), %MEM mem(i).
func psAux(n int, cpu, mem func(int) float64, cmd func(int) string) string {
	var b strings.Builder
	b.WriteString("USER               PID  %CPU %MEM      VSZ    RSS   TT  STAT STARTED      TIME COMMAND\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "dev              %5d %5.1f %4.1f  408000000  12000   ??  S     4:01AM   0:01.00 %s\n", 100+i, cpu(i), mem(i), cmd(i))
	}
	return b.String()
}

// A long table keeps the top rows by %CPU and by %MEM, de-duplicated, in ps's
// order, caps long commands and counts the rest; nothing is re-sorted.
func TestCompressPsListCutsToHeaviestRows(t *testing.T) {
	long := "/opt/app/bin/server " + strings.Repeat("--flag=value ", 20)
	in := psAux(100,
		func(i int) float64 { return float64(i % 50) },     // rows 35-49 and 85-99 top %CPU
		func(i int) float64 { return float64(100-i) / 10 }, // rows 0-14 top %MEM
		func(i int) string { return fmt.Sprintf("%s#%d", long, i) })
	out, ok, why := compressPsList([]byte(in))
	if !ok || why != "ps_rows_omitted" || IsLosslessReason(why) {
		t.Fatalf("ok=%v why=%s", ok, why)
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if lines[0] != "USER PID %CPU %MEM VSZ RSS TT STAT STARTED TIME COMMAND" {
		t.Fatalf("header: %q", lines[0])
	}
	rows, last := lines[1:len(lines)-1], lines[len(lines)-1]
	// %CPU 49 (rows 49, 99), 48, ... down to 42: 15 rows; %MEM: rows 0-14.
	if len(rows) != 30 {
		t.Fatalf("kept %d rows, want 30:\n%s", len(rows), out)
	}
	prev := 0
	for _, r := range rows {
		var pid int
		fmt.Sscanf(strings.Fields(r)[1], "%d", &pid)
		if pid <= prev {
			t.Fatalf("rows re-sorted: pid %d after %d", pid, prev)
		}
		prev = pid
		cmd := strings.SplitN(r, " ", 11)[10]
		if n := len([]rune(cmd)); n != psCommandWidth || !strings.HasSuffix(cmd, "…") {
			t.Fatalf("command not capped at %d (%d): %q", psCommandWidth, n, cmd)
		}
	}
	if !strings.HasPrefix(last, "… 70 more processes (top 15 by %CPU and by %MEM kept;") || !strings.Contains(last, "not stored") {
		t.Fatalf("count line: %q", last)
	}
}

// ps -ef has no %CPU or %MEM: rows rank by C and by TIME (CPU used so far).
func TestCompressPsListEfRanksByCAndTime(t *testing.T) {
	var b strings.Builder
	b.WriteString("UID          PID    PPID  C STIME TTY          TIME CMD\n")
	for i := 0; i < 60; i++ {
		c, tm := 0, "00:00:01"
		if i == 7 {
			c = 9
		}
		if i == 50 {
			tm = "1-02:00:00"
		}
		fmt.Fprintf(&b, "root     %7d       1 %2d Nov30 ?        %s /usr/sbin/daemon-%d\n", 1000+i, c, tm, i)
	}
	out, ok, _ := compressPsList([]byte(b.String()))
	if !ok {
		t.Fatal("not compacted")
	}
	for _, want := range []string{"root 1007 1 9 ", "root 1050 1 0 Nov30 ? 1-02:00:00 ", "top 15 by C and by TIME kept"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

// With no ranking column the first 30 rows stay.
func TestCompressPsListUnrankedKeepsFirstRows(t *testing.T) {
	var b strings.Builder
	b.WriteString("  PID COMM\n")
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "%5d /usr/libexec/agent-%d\n", i+1, i)
	}
	out, ok, _ := compressPsList([]byte(b.String()))
	if !ok || !strings.Contains(string(out), "\n30 /usr/libexec/agent-29\n… 10 more processes") {
		t.Fatalf("ok=%v\n%s", ok, out)
	}
}

func TestCompressPsListRedactsArguments(t *testing.T) {
	pw := "--db-pass" + "word="
	in := "  PID ARGS\n" +
		"    1 /opt/app/bin/api " + pw + "hunter2 --port 8080\n" +
		"    2 env API_TOKEN=abc123 /opt/app/bin/worker\n" +
		"    3 /opt/app/bin/sync --secret s3cr3t --verbose\n" +
		"    4 /usr/bin/git fetch https://user:tok3n@example.test/repo.git\n" +
		"    5 /opt/app/bin/cli --api-key -v\n"
	out, ok, _ := compressPsList([]byte(in))
	got := string(out)
	for _, leaked := range []string{"hunter2", "abc123", "s3cr3t", "tok3n"} {
		if strings.Contains(got, leaked) {
			t.Errorf("secret %q kept:\n%s", leaked, got)
		}
	}
	for _, want := range []string{pw + "[redacted] --port 8080", "API_TOKEN=[redacted]", "--secret [redacted] --verbose", "--api-key -v"} {
		if !ok || !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
}

func TestCompressPsListUnrecognizedStaysRaw(t *testing.T) {
	for _, in := range []string{
		"  PID STARTED\n    1 Mon Nov 30 04:00:12 2026\n", // lstart splits on spaces
		"USER PID COMMAND\nroot\n",                        // short row
		"USER PID COMMAND\nroot 1\tx\n",                   // a tab
		"just one line\n",
	} {
		if out, ok, _ := compressPsList([]byte(in)); ok || string(out) != in {
			t.Errorf("compacted %q:\n%s", in, out)
		}
	}
}

func TestPsValue(t *testing.T) {
	for in, want := range map[string]float64{
		"12.5": 12.5, "12,5": 12.5, "0": 0, "30:08.37": 1808.37, "01:02:03": 3723,
		"2-01:02:03": 2*86400 + 3723, "-": -1, "?": -1,
	} {
		if got := psValue(in); got < want-1e-9 || got > want+1e-9 {
			t.Errorf("psValue(%q) = %v, want %v", in, got, want)
		}
	}
}
