// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

func TestProgramName(t *testing.T) {
	cases := []struct{ cmd, want string }{
		{"grep -rn foo src", "grep"},
		{"/usr/bin/Python3 x.py", "python3"},
		{`C:\Tools\Git\git.exe status`, "git"},
		{`"C:\Program Files\Node\node.exe" a.js`, "node"},
		{`"/opt/my tools/Run.sh" x`, "run.sh"},
		{"VAR=1 cmd arg", "cmd"},
		{"A=1 B=2 cat f", "cat"},
		{"sudo -u x cmd", "cmd"},
		{"sudo -u x -E /bin/ls", "ls"},
		{"env A=b cmd", "cmd"},
		{"env -u HOME A=b cmd", "cmd"},
		{"time nice -n 5 xargs -n 1 wc", "wc"},
		{"cat a | grep b", "cat"},
		{"cd x && make", "cd"},
		{"./script.sh arg", "script.sh"},
		{"héllo x", ""},
		{"$(whoami) x", ""},
		{strings.Repeat("a", 40) + " x", strings.Repeat("a", 32)},
		{"sudo", ""},
		{"", ""},
		{"   ", ""},
	}
	for _, c := range cases {
		if got := ProgramName(c.cmd); got != c.want {
			t.Errorf("ProgramName(%q) = %q, want %q", c.cmd, got, c.want)
		}
	}
}

func TestProgramFromArgv(t *testing.T) {
	if got := ProgramFromArgv([]string{"sudo", "-u", "x", "/bin/Grep", "a"}); got != "grep" {
		t.Errorf("got %q", got)
	}
	if got := ProgramFromArgv(nil); got != "" {
		t.Errorf("got %q", got)
	}
}
