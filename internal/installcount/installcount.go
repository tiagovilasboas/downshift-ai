// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package installcount counts installs that accepted it in setup. At most once
// per day of use, it sends one random id and nothing else.
package installcount

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

const (
	// URL receives {"id": "<random uuid>"}.
	URL = "https://downshift-ai.app/api/installs/"
	// File holds the answer given in setup, in the state directory.
	File      = "install.json"
	stampFile = "install.sent"
	timeout   = 5 * time.Second
)

// about explains the file inside the file, so the diff setup shows before its
// question says it in every mode, the wizard included.
const about = "Counts this install. On a day you use Downshift, it sends this random id to " + URL +
	" once, and nothing else. Off: downshift setup --no-count"

var uuid = lazyre.New(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

type record struct {
	About string `json:"about,omitempty"`
	Count bool   `json:"count"`
	ID    string `json:"id,omitempty"`
}

// Allowed reports whether this environment may be counted at all: never in CI,
// nor where the user turned network calls or tracking off.
func Allowed(getenv func(string) string) bool {
	ci := getenv("CI")
	return (ci == "" || ci == "false" || ci == "0") && getenv("DOWNSHIFT_NO_NETWORK") != "1" &&
		(getenv("DO_NOT_TRACK") == "" || getenv("DO_NOT_TRACK") == "0")
}

// Accepted is the file setup writes when the install is counted. It is the same
// for the whole process: the id shown in the diff is the id written.
var Accepted = sync.OnceValues(accepted)

func accepted() ([]byte, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return nil, err
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return encode(record{About: about, Count: true, ID: fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])})
}

// Refused is the file that keeps the count off, also after an update.
func Refused() ([]byte, error) { return encode(record{}) }

func encode(r record) ([]byte, error) {
	raw, err := json.MarshalIndent(r, "", "  ")
	return append(raw, '\n'), err
}

// ID is the id of an install that accepted the count, or "".
func ID(stateDir string) string {
	raw, err := os.ReadFile(filepath.Join(stateDir, File))
	var r record
	if err != nil || json.Unmarshal(raw, &r) != nil || !r.Count || !uuid.MatchString(r.ID) {
		return ""
	}
	return r.ID
}

// Claim reports whether today's send is due, and marks it done. A failed send
// is not tried again that day: the next day of use counts.
func Claim(stateDir string, now time.Time) bool {
	stamp, today := filepath.Join(stateDir, stampFile), now.UTC().Format(time.DateOnly)
	if raw, err := os.ReadFile(stamp); err == nil && string(raw) == today {
		return false
	}
	return ID(stateDir) != "" && os.WriteFile(stamp, []byte(today), 0o600) == nil
}

// Send posts the id of an install that accepted the count.
func Send(client *http.Client, url, stateDir string) error {
	id := ID(stateDir)
	if id == "" {
		return nil
	}
	body, err := json.Marshal(map[string]string{"id": id})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "downshift")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("install count: %s", resp.Status)
	}
	return nil
}
