// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package hooktrust

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// fakeEnv turns this test binary into a fake app-server.
const fakeEnv = "HOOKTRUST_FAKE_SERVER"

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeEnv); mode != "" {
		fakeServer(mode)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeServer(mode string) {
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		var msg struct {
			ID     int    `json:"id"`
			Method string `json:"method"`
			Params struct {
				Cwds []string `json:"cwds"`
			} `json:"params"`
		}
		_ = json.Unmarshal(in.Bytes(), &msg)
		switch msg.Method {
		case "initialize":
			fmt.Println(`{"method":"some/notification","params":{}}`)
			fmt.Printf("{\"id\":%d,\"result\":{}}\n", msg.ID)
		case "config/batchWrite":
			if mode == "write-error" {
				fmt.Printf("{\"id\":%d,\"error\":{\"message\":\"read only\"}}\n", msg.ID)
				continue
			}
			if !strings.Contains(in.Text(), `"keyPath":"hooks.state","mergeStrategy":"upsert","value":{"k":{"trusted_hash":"sha256:x"}}}],"reloadUserConfig":true`) {
				fmt.Printf("{\"id\":%d,\"error\":{\"message\":\"bad edit\"}}\n", msg.ID)
				continue
			}
			fmt.Printf("{\"id\":%d,\"result\":{}}\n", msg.ID)
		case "hooks/list":
			switch mode {
			case "ok":
				cwd, _ := json.Marshal(msg.Params.Cwds[0])
				fmt.Printf(`{"id":%d,"result":{"data":[{"cwd":%s,"hooks":[{"key":"k","eventName":"preToolUse","matcher":null,"command":"downshift codex","sourcePath":%s,"source":"user","enabled":true,"currentHash":"sha256:x","trustStatus":"modified"}]}]}}`+"\n", msg.ID, cwd, cwd)
			case "error":
				fmt.Printf("{\"id\":%d,\"error\":{\"code\":-32601,\"message\":\"unknown method\"}}\n", msg.ID)
			case "timeout":
				time.Sleep(time.Minute)
			case "exit":
				os.Exit(1)
			case "oversized":
				fmt.Println(strings.Repeat("x", maxOutput+1))
			case "garbage":
				fmt.Printf("{\"id\":%d,\"result\":{}}\n", msg.ID)
			}
		}
	}
}

func list(t *testing.T, mode string, timeout time.Duration) ([]Hook, error) {
	t.Helper()
	t.Setenv(fakeEnv, mode)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return Client{Command: exe, Version: "test"}.List(ctx, "/some/dir")
}

func TestList(t *testing.T) {
	hooks, err := list(t, "ok", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	want := Hook{Key: "k", Event: "preToolUse", Command: "downshift codex", SourcePath: "/some/dir",
		Source: "user", Enabled: true, CurrentHash: "sha256:x", TrustStatus: Modified}
	if len(hooks) != 1 || hooks[0] != want {
		t.Fatalf("hooks = %+v", hooks)
	}
}

func TestListFailures(t *testing.T) {
	for mode, want := range map[string]string{
		"error":     "unknown method",
		"timeout":   "deadline exceeded",
		"exit":      "before answering",
		"oversized": "hooks/list",
		"garbage":   "unexpected result",
	} {
		t.Run(mode, func(t *testing.T) {
			timeout := 30 * time.Second
			if mode == "timeout" {
				timeout = 2 * time.Second
			}
			start := time.Now()
			_, err := list(t, mode, timeout)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("err = %v, want %q", err, want)
			}
			if d := time.Since(start); d > 20*time.Second {
				t.Fatalf("took %s", d)
			}
		})
	}
}

func TestListMissingBinary(t *testing.T) {
	if _, err := (Client{Command: "downshift-no-such-binary"}).List(context.Background(), "."); err == nil {
		t.Fatal("want error")
	}
}

func TestTrust(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := Client{Command: exe, Version: "test"}
	for mode, want := range map[string]string{"ok": "", "write-error": "read only"} {
		t.Setenv(fakeEnv, mode)
		err := c.Trust(context.Background(), map[string]string{"k": "sha256:x"})
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Fatalf("%s: err = %v", mode, err)
		}
	}
}

func TestMatch(t *testing.T) {
	ours := Hook{Event: "preToolUse", Matcher: "m", Command: "c", SourcePath: "/f"}
	other := ours
	other.Command = "other"
	if got := Match([]Hook{other, ours}, "/f", "PreToolUse", "m", "c"); len(got) != 1 || got[0] != ours {
		t.Fatalf("Match = %+v", got)
	}
	for _, args := range [][4]string{{"/g", "PreToolUse", "m", "c"}, {"/f", "PostToolUse", "m", "c"}, {"/f", "PreToolUse", "n", "c"}} {
		if got := Match([]Hook{ours}, args[0], args[1], args[2], args[3]); len(got) != 0 {
			t.Fatalf("Match%v = %+v", args, got)
		}
	}
}
