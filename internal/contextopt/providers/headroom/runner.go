// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package headroom

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"time"
)

// maxOutput caps what Downshift reads from a headroom command. More than this
// is refused, never parsed.
const maxOutput = 1 << 20

var errOutputTooLarge = errors.New("headroom output is over 1 MiB; refused")

// quietEnv is the environment Downshift runs headroom with: the caller's own,
// plus Headroom's documented switches that turn its beacon off.
func quietEnv(base []string) []string {
	env := append([]string(nil), base...)
	return append(env, "HEADROOM_BEACON=off", "DO_NOT_TRACK=1")
}

// capWriter keeps at most max bytes and fails the write past it.
type capWriter struct {
	buf bytes.Buffer
	max int
}

func (w *capWriter) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > w.max {
		return 0, errOutputTooLarge
	}
	return w.buf.Write(p)
}

// runQuiet runs a headroom command with the beacon off, stdout capped at
// maxOutput. Once ctx ends headroom is killed and the call returns within
// WaitDelay; a child headroom started is not killed, it only stops being
// waited for.
func runQuiet(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = quietEnv(os.Environ())
	cmd.WaitDelay = time.Second // a child that keeps stdout open cannot hold the caller
	out := &capWriter{max: maxOutput}
	cmd.Stdout = out
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return out.buf.Bytes(), nil
}

// defaultHTTPGet returns the status of one GET with no proxy, no redirect
// followed (a 3xx is returned as is, so the probe never leaves the URL it was
// given), no kept connection and a short timeout. Only ProxyURL is passed here.
func defaultHTTPGet(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	client := &http.Client{
		Timeout:       500 * time.Millisecond,
		Transport:     &http.Transport{Proxy: nil, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}
