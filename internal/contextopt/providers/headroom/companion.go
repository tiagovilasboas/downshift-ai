// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package headroom

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	neturl "net/url"
	"strconv"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/contextopt"
)

const (
	// DefaultPort is the port `headroom proxy` binds without --port.
	DefaultPort = 8787
	// PortEnv is the variable `headroom proxy` and `headroom doctor` read for the port.
	PortEnv = "HEADROOM_PORT"
	// livezPath is the proxy's own process-liveness route.
	livezPath = "/livez"
	// savingsSchema is the `headroom savings --json` schema this parser reads.
	savingsSchema = 2
	// savingsTimeout caps `headroom savings --json`. With a non-empty ledger
	// it took 2.06-2.08 s here (headroom-ai 0.40.0, 2026-12-21), so a 2 s cap
	// killed it every time.
	savingsTimeout = 4 * time.Second
)

// Recommendation is what setup prints when the headroom binary is missing.
func Recommendation() contextopt.Recommendation {
	return contextopt.Recommendation{
		Name:    "Headroom",
		Binary:  Binary,
		Purpose: "context compression proxy; compresses tool results before the model API",
		Install: `uv tool install --python 3.13 "headroom-ai[all]"`,
		Enable:  "headroom wrap <tool> for your harness (for example `headroom wrap claude`, `headroom wrap codex`), then `downshift context enable headroom`",
		Note:    PrivacyNote,
		Project: Project,
	}
}

// ProxyURL is the liveness URL on localhost: HEADROOM_PORT when it holds a
// valid port, else 8787. The host is always 127.0.0.1, so the probe never
// leaves the machine.
func ProxyURL(getenv func(string) string) string {
	port := DefaultPort
	if getenv != nil {
		if p, err := strconv.Atoi(strings.TrimSpace(getenv(PortEnv))); err == nil && p > 0 && p <= 65535 {
			port = p
		}
	}
	return fmt.Sprintf("http://127.0.0.1:%d%s", port, livezPath)
}

// CheckProxy asks the local proxy's /livez route whether it answers. A nil
// HTTPGet skips the probe (empty Endpoint). Any 2xx is up;
// it does not prove that the server is Headroom.
func (p *Provider) CheckProxy(ctx context.Context, getenv func(string) string) contextopt.ProxyStatus {
	if p.HTTPGet == nil {
		return contextopt.ProxyStatus{}
	}
	url := ProxyURL(getenv)
	st := contextopt.ProxyStatus{Endpoint: url}
	code, err := p.HTTPGet(ctx, url)
	switch {
	case err != nil:
		var ue *neturl.Error
		if errors.As(err, &ue) {
			err = ue.Err // the URL is already in the message
		}
		st.Err = fmt.Errorf("proxy does not answer at %s: %w", url, err)
	case code < 200 || code > 299:
		st.Err = fmt.Errorf("proxy port: something at %s answered HTTP %d", url, code)
	}
	if st.Err != nil {
		st.Fix = "start it with `headroom wrap <tool>` or `headroom proxy`; if it runs on another port, set " + PortEnv + "; `headroom doctor` checks the routing"
	}
	return st
}

// savingsReport is the part of `headroom savings --json` read here. Cost
// fields are ignored on purpose: Downshift reports tokens only.
type savingsReport struct {
	SchemaVersion int `json:"schema_version"`
	Lifetime      struct {
		TokensSaved  int64 `json:"tokens_saved"`
		TokensBefore int64 `json:"tokens_before"`
		Calls        int64 `json:"calls"`
	} `json:"lifetime"`
}

// OwnSavings runs `headroom savings --json` (it reads Headroom's local
// ledger; CommandRunner runs it with the beacon off, see runQuiet) and returns the lifetime token figure. An unknown schema is an
// error rather than a guess.
func (p *Provider) OwnSavings(ctx context.Context) (*contextopt.OwnSavings, error) {
	if p.LookPath == nil || p.CommandRunner == nil {
		return nil, errors.New("no command runner")
	}
	bin, err := p.LookPath(Binary)
	if err != nil || bin == "" {
		return nil, errors.New("headroom is not on PATH")
	}
	sctx, cancel := context.WithTimeout(ctx, savingsTimeout)
	defer cancel()
	out, err := p.CommandRunner(sctx, bin, "savings", "--json")
	if err != nil {
		return nil, fmt.Errorf("`headroom savings --json` failed: %w", err)
	}
	return parseSavings(out)
}

func parseSavings(out []byte) (*contextopt.OwnSavings, error) {
	if len(out) > maxOutput {
		return nil, errOutputTooLarge
	}
	var r savingsReport
	if err := json.Unmarshal(out, &r); err != nil {
		return nil, fmt.Errorf("`headroom savings --json` is not JSON: %w", err)
	}
	if r.SchemaVersion != savingsSchema {
		return nil, fmt.Errorf("`headroom savings --json` schema %d is not the one read here (%d)", r.SchemaVersion, savingsSchema)
	}
	l := r.Lifetime
	if l.TokensSaved < 0 || l.TokensBefore < 0 || l.Calls < 0 {
		return nil, errors.New("`headroom savings --json` has negative counts")
	}
	return &contextopt.OwnSavings{Source: "headroom savings --json", TokensSaved: l.TokensSaved, TokensBefore: l.TokensBefore, Calls: l.Calls}, nil
}
