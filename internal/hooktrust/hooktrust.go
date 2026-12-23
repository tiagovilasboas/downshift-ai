// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package hooktrust reads and records what a harness says about the trust of
// its hooks, by asking `<command> app-server` (JSON-RPC, one object per line
// over stdio): `hooks/list` to read, `config/batchWrite` to record the hash of a
// hook the user accepted. Asking the user is the caller's job. Every error means
// "not verified", never that a hook is untrusted.
package hooktrust

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Status is the trust a harness reports for one hook.
type Status string

const (
	Trusted   Status = "trusted"
	Modified  Status = "modified"
	Untrusted Status = "untrusted"
	// Managed hooks come from an administrator's policy and need no review.
	Managed Status = "managed"
)

// Hook is one entry of `hooks/list`.
type Hook struct {
	Key         string `json:"key"`
	Event       string `json:"eventName"` // camelCase, e.g. "preToolUse"
	Matcher     string `json:"matcher"`
	Command     string `json:"command"`
	SourcePath  string `json:"sourcePath"`
	Source      string `json:"source"`
	Enabled     bool   `json:"enabled"`
	CurrentHash string `json:"currentHash"`
	TrustStatus Status `json:"trustStatus"`
}

// Client talks to one app-server binary. The child inherits this process's
// environment, so CODEX_HOME is honored.
type Client struct {
	Command string // binary name or path; looked up on PATH
	Version string // reported as clientInfo.version
}

const (
	maxOutput = 1 << 20     // bytes read from the server in one call
	exitGrace = time.Second // wait after closing stdin before killing
	initID    = 1
	callID    = 2
)

// List returns the hooks the server sees from dir. ctx bounds the whole call;
// the server is always reaped before it returns.
func (c Client) List(ctx context.Context, dir string) ([]Hook, error) {
	raw, err := c.call(ctx, "hooks/list", map[string]any{"cwds": []string{dir}})
	if err != nil {
		return nil, err
	}
	var res struct {
		Data []struct {
			Hooks []Hook `json:"hooks"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &res); err != nil || res.Data == nil {
		return nil, errors.New("hooks/list: unexpected result")
	}
	var hooks []Hook
	for _, entry := range res.Data {
		hooks = append(hooks, entry.Hooks...)
	}
	return hooks, nil
}

// Trust records, for each hook key, the hash the user accepted. It upserts
// those entries only and leaves every other setting as it is.
func (c Client) Trust(ctx context.Context, hashes map[string]string) error {
	state := map[string]any{}
	for key, hash := range hashes {
		state[key] = map[string]any{"trusted_hash": hash}
	}
	_, err := c.call(ctx, "config/batchWrite", map[string]any{
		"edits":            []map[string]any{{"keyPath": "hooks.state", "value": state, "mergeStrategy": "upsert"}},
		"reloadUserConfig": true,
	})
	return err
}

// Match returns the listed entries for one wired hook: same source file, event,
// matcher and exact command. Another tool's hook never matches.
func Match(listed []Hook, file, event, matcher, command string) []Hook {
	var out []Hook
	for _, h := range listed {
		if h.Command == command && h.Matcher == matcher && strings.EqualFold(h.Event, event) && sameFile(h.SourcePath, file) {
			out = append(out, h)
		}
	}
	return out
}

// sameFile compares the files, not the spelling: symlinks and, on Windows,
// letter case and separators differ between the two sides.
func sameFile(a, b string) bool {
	if a == b {
		return true
	}
	ai, aerr := os.Stat(a)
	bi, berr := os.Stat(b)
	return aerr == nil && berr == nil && os.SameFile(ai, bi)
}

// call starts a server, completes the handshake, makes one request and reaps it.
func (c Client) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	cmd := exec.Command(c.Command, "app-server")
	ownProcessGroup(cmd)
	cmd.WaitDelay = exitGrace
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	// A blocked read or write ends when the group is dead and the pipes closed.
	stop := context.AfterFunc(ctx, func() {
		killGroup(cmd)
		_ = stdout.Close()
		_ = stdin.Close()
	})
	defer func() {
		stop()
		shutdown(cmd, stdin)
	}()

	raw, err := c.converse(stdin, stdout, method, params)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	return raw, err
}

// shutdown closes stdin, which makes the server exit, kills it if it does not,
// and reaps it.
func shutdown(cmd *exec.Cmd, stdin io.Closer) {
	_ = stdin.Close()
	kill := time.AfterFunc(exitGrace, func() { killGroup(cmd) })
	defer kill.Stop()
	_ = cmd.Wait()
}

// converse runs the handshake and one request. stdin stays open until the reply
// arrives: the server exits when it closes.
func (c Client) converse(w io.Writer, r io.Reader, method string, params any) (json.RawMessage, error) {
	out := bufio.NewScanner(io.LimitReader(r, maxOutput))
	out.Buffer(nil, maxOutput)

	if err := send(w, map[string]any{"id": initID, "method": "initialize", "params": map[string]any{
		"clientInfo":   map[string]any{"name": "downshift", "version": c.Version},
		"capabilities": map[string]any{"experimentalApi": true},
	}}); err != nil {
		return nil, err
	}
	if _, err := reply(out, initID, "initialize"); err != nil {
		return nil, err
	}
	if err := send(w, map[string]any{"method": "initialized"}); err != nil {
		return nil, err
	}
	if err := send(w, map[string]any{"id": callID, "method": method, "params": params}); err != nil {
		return nil, err
	}
	return reply(out, callID, method)
}

func send(w io.Writer, msg map[string]any) error {
	line, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = w.Write(append(line, '\n'))
	return err
}

// reply reads lines up to the response with this id, skipping notifications,
// server requests and non-JSON noise.
func reply(out *bufio.Scanner, id int, method string) (json.RawMessage, error) {
	for out.Scan() {
		var msg struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(out.Bytes(), &msg) != nil || msg.Method != "" || string(msg.ID) != fmt.Sprint(id) {
			continue
		}
		if msg.Error != nil {
			return nil, fmt.Errorf("%s: %s", method, clip(msg.Error.Message))
		}
		return msg.Result, nil
	}
	if err := out.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", method, err)
	}
	return nil, fmt.Errorf("%s: the server closed or exceeded %d bytes before answering", method, maxOutput)
}

// clip keeps a server message to one short line.
func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "")
	}
	return s
}
