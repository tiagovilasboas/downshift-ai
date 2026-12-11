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
		{`"/opt/my tools/Run.sh" x`, "script"},
		{"/usr/bin/grep a", "grep"},
		{"/Users/x/bin/deploy_acme x", "script"},
		{"bin/deploy x", "script"},
		{"deploy_acme.sh", "script"},
		{"bash deploy.py", "bash"},
		{"sudo ./do_acme.sh", "script"},
		{"env -P /opt/acme ls", "ls"},
		{"env -S x -u HOME ls", "ls"},
		{"sudo -r role_acme ls", "ls"},
		{"sudo -u user ls", "ls"},
		{"sudo -t type -g grp -p pr ls", "ls"},
		{"timeout 5 make", "make"},
		{"timeout -s KILL -k 3 10 make", "make"},
		{"nice -n 10 make", "make"},
		{"xargs -I {} -n 2 -P 4 -L 1 -d x -E eof -s 9 wc", "wc"},
		{"nohup make", "make"},
		{"time make", "make"},
		{"command ls", "ls"},
		{"exec ls", "ls"},
		{"stdbuf -i0 -o L -e 0 ls", "ls"},
		{"ionice -c 2 -n 7 ls", "ls"},
		{"sudo --user acme ls", ""},
		{"VAR=1 cmd arg", "cmd"},
		{"A=1 B=2 cat f", "cat"},
		{"sudo -u x cmd", "cmd"},
		{"sudo -u x -E /bin/ls", "ls"},
		{"env A=b cmd", "cmd"},
		{"env -u HOME A=b cmd", "cmd"},
		{"time nice -n 5 xargs -n 1 wc", "wc"},
		{"cat a | grep b", "cat"},
		{"cd x && make", "cd"},
		{"./script.sh arg", "script"},
		{"./tool arg", "script"},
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
