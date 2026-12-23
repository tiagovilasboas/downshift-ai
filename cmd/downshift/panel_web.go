// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
)

// `downshift panel --web` serves the page of the app tab to a browser on this
// machine. Task names are private: it listens on 127.0.0.1 only, the data
// needs the token of this run, and no other origin can read it.

// panelWebIdle stops the server when no page has asked for data this long.
const panelWebIdle = 30 * time.Minute

type panelWeb struct {
	flags      panelFlags // the resolved harness and --session
	token      string
	hosts      []string // the Host headers accepted, against DNS rebinding
	page, csp  string
	watch      *binaryWatch
	mu         sync.Mutex // one view at a time, as the tab does
	lastServed atomic.Int64
}

func newPanelWeb(f panelFlags, port int, watch *binaryWatch) (*panelWeb, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	// A browser hashes the page with LF line ends, whatever the checkout had.
	page := strings.ReplaceAll(panelTabHTML, "\r\n", "\n")
	p := strconv.Itoa(port)
	w := &panelWeb{
		flags: f, token: base64.RawURLEncoding.EncodeToString(raw), page: page, watch: watch,
		hosts: []string{"127.0.0.1:" + p, "localhost:" + p},
		// No frame-ancestors: an app's built-in browser may frame the page, and
		// a framed page shows nothing without the token and has no action.
		csp: "default-src 'none'; script-src " + inlineHash(page, "script") + "; style-src " + inlineHash(page, "style") +
			"; img-src data:; connect-src 'self'; base-uri 'none'; form-action 'none'",
	}
	w.lastServed.Store(time.Now().UnixNano())
	return w, nil
}

// inlineHash is the CSP source of the page's one inline <tag> block.
func inlineHash(page, tag string) string {
	_, rest, _ := strings.Cut(page, "<"+tag+">")
	body, _, _ := strings.Cut(rest, "</"+tag+">")
	sum := sha256.Sum256([]byte(body))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

func (p *panelWeb) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", p.csp)
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	switch {
	case r.Host != p.hosts[0] && r.Host != p.hosts[1]:
		webError(w, http.StatusForbidden, "unknown host")
	case r.Method != http.MethodGet:
		h.Set("Allow", http.MethodGet)
		webError(w, http.StatusMethodNotAllowed, "GET only")
	case r.URL.Path == "/":
		h.Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, p.page) // the page itself holds no data
	case r.URL.Path != "/view":
		webError(w, http.StatusNotFound, "not found")
	case subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+p.token)) != 1:
		webError(w, http.StatusUnauthorized, "wrong or missing token: open the URL that downshift panel --web printed")
	default:
		p.lastServed.Store(time.Now().UnixNano())
		p.serveView(w, r.URL.Query())
	}
}

// serveView answers one frame for the harness and session of the query, the
// server's own when it names none.
func (p *panelWeb) serveView(w http.ResponseWriter, q url.Values) {
	f := p.flags
	f.state = true
	if h := q.Get("harness"); h != "" && h != f.harness {
		f.harness, f.session = h, conversationFromEnv(h)
	}
	src, ok := rosterSources[f.harness]
	if !ok {
		webError(w, http.StatusNotFound, "unknown harness")
		return
	}
	named := q.Get("session")
	if named != "" {
		f.session = named
	}
	found := true
	read := src.read
	src.read = func(conversation string, now time.Time) (agentpanel.Roster, bool) {
		roster, ok := read(conversation, now)
		found = ok
		return roster, ok
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	view := buildPanelView(f, src, time.Now(), p.watch.check())
	if named != "" && !found {
		webError(w, http.StatusNotFound, "unknown conversation")
		return
	}
	writeWeb(w, http.StatusOK, map[string]any{"view": view})
}

func webError(w http.ResponseWriter, code int, message string) {
	writeWeb(w, code, map[string]any{"error": message})
}

func writeWeb(w http.ResponseWriter, code int, body map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

// url is the address a person opens. The token is in the fragment, which a
// browser never sends to a server or in a Referer.
func (p *panelWeb) url() string {
	q := url.Values{"harness": {p.flags.harness}}
	if p.flags.session != "" && p.flags.pinned {
		q.Set("session", p.flags.session)
	}
	return "http://" + p.hosts[0] + "/?" + q.Encode() + "#token=" + p.token
}

// serve answers on l until ctx ends or no data was asked for idle.
func (p *panelWeb) serve(ctx context.Context, l net.Listener, idle time.Duration) error {
	s := &http.Server{
		Handler: p, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: time.Minute, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8 << 10,
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	tick := time.NewTicker(min(idle/4+time.Millisecond, 15*time.Second))
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-ctx.Done():
		case <-tick.C:
			if time.Since(time.Unix(0, p.lastServed.Load())) < idle {
				continue
			}
		}
		stop, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := s.Shutdown(stop); err != nil && !errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return nil
	}
}

// panelServe is `downshift panel --web`: it prints the URL and serves in the
// foreground.
func panelServe(f panelFlags, port int, stdout, stderr io.Writer) int {
	l, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		fmt.Fprintf(stderr, "downshift panel: %v\n", err)
		return 1
	}
	defer l.Close()
	p, err := newPanelWeb(f, l.Addr().(*net.TCPAddr).Port, newBinaryWatch(launchPath()))
	if err != nil {
		fmt.Fprintf(stderr, "downshift panel: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Fprintln(stdout, p.url())
	if err := p.serve(ctx, l, panelWebIdle); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(stderr, "downshift panel: %v\n", err)
		return 1
	}
	return 0
}
