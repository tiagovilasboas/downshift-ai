// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, body string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadTasksResolvesRelativePaths(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, filepath.Join(dir, "tasks.json"),
		`[{"id":"a","repo":"repo","commit":"HEAD","prompt_file":"p/a.md","check":["go","test","./..."],"timeout_s":5}]`)
	tasks, err := LoadTasks(p)
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(dir)
	if tasks[0].Repo != filepath.Join(abs, "repo") || tasks[0].PromptFile != filepath.Join(abs, "p", "a.md") {
		t.Errorf("paths not resolved: %+v", tasks[0])
	}
	if tasks[0].Timeout() != 5*time.Second || (Task{}).Timeout() != DefaultTimeout {
		t.Error("timeout default or conversion wrong")
	}
}

func TestLoadTasksRejectsBadInput(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"empty":     `[]`,
		"no check":  `[{"id":"a","repo":"r","commit":"c","prompt_file":"p"}]`,
		"duplicate": `[{"id":"a","repo":"r","commit":"c","prompt_file":"p","check":["x"]},{"id":"a","repo":"r","commit":"c","prompt_file":"p","check":["x"]}]`,
		"unknown":   `[{"id":"a","repo":"r","commit":"c","prompt_file":"p","check":["x"],"shell":"sh"}]`,
		"trailing":  `[] []`,
		"no argv0":  `[{"id":"a","repo":"r","commit":"c","prompt_file":"p","check":[""]}]`,
		"negative":  `[{"id":"a","repo":"r","commit":"c","prompt_file":"p","check":["x"],"timeout_s":-1}]`,
		"absurd":    `[{"id":"a","repo":"r","commit":"c","prompt_file":"p","check":["x"],"timeout_s":10000000000}]`,
	}
	for name, body := range cases {
		if _, err := LoadTasks(writeFile(t, filepath.Join(dir, name+".json"), body)); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestLoadConfigAndExpand(t *testing.T) {
	dir := t.TempDir()
	c, err := LoadConfig(writeFile(t, filepath.Join(dir, "c.json"), `{"agent_cmd":["claude","-p","@{prompt_file}","--cwd={workdir}"]}`))
	if err != nil || c.Repeats != 1 {
		t.Fatalf("config = %+v, %v", c, err)
	}
	got := ExpandArgv(c.AgentCmd, "/p.md", "/w")
	if want := []string{"claude", "-p", "@/p.md", "--cwd=/w"}; !reflect.DeepEqual(got, want) {
		t.Errorf("expand = %q, want %q", got, want)
	}
	if _, err := LoadConfig(writeFile(t, filepath.Join(dir, "bad.json"), `{"agent_cmd":[]}`)); err == nil || !strings.Contains(err.Error(), "agent_cmd") {
		t.Errorf("empty agent_cmd: err = %v", err)
	}
}

func TestParseNumstat(t *testing.T) {
	d := parseNumstat("3\t1\ta.txt\n-\t-\timg.png\n10\t0\tdir/b.go\n")
	if d != (diffStat{files: 3, ins: 13, del: 1}) {
		t.Errorf("numstat = %+v", d)
	}
}
