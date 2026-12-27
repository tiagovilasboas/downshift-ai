// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package sessionnote keeps one short note per session: text the agent chose
// to write down (constraints, next steps) so it can be handed back after the
// harness compacted the conversation. It is the only store of text an agent
// wrote; it is off unless the user turned it on, never read by telemetry, and
// never holds a prompt or a transcript. Harness-agnostic: a session is a hash.
package sessionnote

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/tiagovilasboas/downshift-ai/internal/ccr"
	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

const (
	// MaxBytes is the longest note: enough for constraints and next steps, too
	// short to be a copy of the conversation.
	MaxBytes = 2000
	// TTL is how long a note lives after its last write.
	TTL = 72 * time.Hour

	maxClockSkew = 10 * time.Minute

	dirName = "session-notes"
	ext     = ".txt"
)

// Errors a caller can explain.
var (
	ErrSession = errors.New("no valid session")
	ErrEmpty   = errors.New("the note is empty")
	ErrTooLong = fmt.Errorf("the note is over %d bytes", MaxBytes)
)

// Store holds the notes under Dir, one file per session hash.
type Store struct{ Dir string }

// Default is the store in the state directory.
func Default() (Store, error) {
	dir, err := paths.Join(dirName)
	return Store{Dir: dir}, err
}

// Save replaces the session's note. Text that looks like a credential is
// withheld first (withheld is then true); an empty or over-long note is
// refused, never cut, so the agent knows what was kept.
func (s Store) Save(session, text string) (withheld bool, err error) {
	path, err := s.path(session)
	if err != nil {
		return false, err
	}
	text = clean(text)
	if text == "" {
		return false, ErrEmpty
	}
	if len(text) > MaxBytes {
		return false, ErrTooLong
	}
	masked, _ := compressor.RedactSecrets(text) // vendor token shapes, in place
	kept := string(ccr.Redact([]byte(masked)))
	if err := paths.PrivateDir(s.Dir); err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(s.Dir, ".note-*.tmp") // 0600
	if err != nil {
		return false, err
	}
	_, err = tmp.WriteString(kept)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return false, err
	}
	return kept != text, nil
}

// Load returns the session's note and its age; ok is false when there is none,
// it expired (it is then deleted) or it cannot be trusted.
func (s Store) Load(session string, now time.Time) (text string, age time.Duration, ok bool) {
	path, err := s.path(session)
	if err != nil {
		return "", 0, false
	}
	info, err := paths.RegularFile(path)
	if err != nil || !paths.OwnedByCaller(info) {
		return "", 0, false
	}
	age = max(now.Sub(info.ModTime()), 0)
	if expired(info.ModTime(), now) {
		_ = os.Remove(path)
		return "", 0, false
	}
	f, err := os.Open(path)
	if err != nil {
		return "", 0, false
	}
	defer func() { _ = f.Close() }()
	// Redaction can lengthen a line, so a stored note may pass MaxBytes a little.
	raw, err := io.ReadAll(io.LimitReader(f, 4*MaxBytes))
	if err != nil {
		return "", 0, false
	}
	text = clean(string(raw))
	return text, age, text != ""
}

// expired reports whether a note last written at has outlived TTL. A time well
// in the future (a clock since corrected) would never expire, so it counts too.
func expired(at, now time.Time) bool {
	age := now.Sub(at)
	return age > TTL || age < -maxClockSkew
}

// Clear deletes the session's note; none is not an error.
func (s Store) Clear(session string) error {
	path, err := s.path(session)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Sessions lists the session hashes that have a note.
func (s Store) Sessions() []string {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if id, ok := strings.CutSuffix(e.Name(), ext); ok {
			out = append(out, id)
		}
	}
	return out
}

// Sweep deletes expired notes and leftovers of interrupted writes.
func (s Store) Sweep(now time.Time) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		ours := strings.HasSuffix(e.Name(), ext) || strings.HasPrefix(e.Name(), ".note-")
		if info, err := e.Info(); err == nil && ours && info.Mode().IsRegular() && expired(info.ModTime(), now) {
			_ = os.Remove(filepath.Join(s.Dir, e.Name()))
		}
	}
}

// path is the note's file. Only a full session hash names one, so an id can
// never point outside Dir.
func (s Store) path(session string) (string, error) {
	if s.Dir == "" || len(session) != 64 || strings.Trim(session, "0123456789abcdef") != "" {
		return "", ErrSession
	}
	return filepath.Join(s.Dir, session+ext), nil
}

// clean drops control and invisible format characters (terminal escapes,
// direction marks), keeping line breaks and tabs, and trims the ends.
func clean(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if r == unicode.ReplacementChar || unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return -1
		}
		return r
	}, text)
	return strings.TrimSpace(text)
}
