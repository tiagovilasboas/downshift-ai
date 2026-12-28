// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const transcriptTailBytes = 2 << 20

// FindLatestCodexTranscript returns the newest Codex rollout-*.jsonl file under
// the default sessions directory (~/.codex/sessions, or $CODEX_HOME/sessions
// when CODEX_HOME is set).
func FindLatestCodexTranscript() (string, error) {
	if codexHome := os.Getenv("CODEX_HOME"); codexHome != "" {
		return FindLatestCodexTranscriptIn(filepath.Join(codexHome, "sessions"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory for Codex sessions: %w", err)
	}
	return FindLatestCodexTranscriptIn(filepath.Join(home, ".codex", "sessions"))
}

// FindLatestCodexTranscriptIn walks sessionsDir for regular rollout-*.jsonl
// files and returns the one with the latest modification time.
func FindLatestCodexTranscriptIn(sessionsDir string) (string, error) {
	var bestPath string
	var bestMod time.Time
	err := filepath.WalkDir(sessionsDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if path == sessionsDir {
				return walkErr
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		name := d.Name()
		if !strings.HasPrefix(name, "rollout-") || !strings.HasSuffix(name, ".jsonl") {
			return nil
		}
		info, err := d.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}
		mod := info.ModTime()
		if bestPath == "" || mod.After(bestMod) || (mod.Equal(bestMod) && path > bestPath) {
			bestPath = path
			bestMod = mod
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("walk Codex sessions directory %s: %w", sessionsDir, err)
	}
	if bestPath == "" {
		return "", fmt.Errorf("no Codex rollout-*.jsonl transcript found under %s", sessionsDir)
	}
	return bestPath, nil
}

// CollectCodex reads only the bounded tail of an explicitly supplied local
// transcript. It preserves the event timestamp; reading an old file cannot
// renew a budget. Prompts, responses and credits are never retained.
func CollectCodex(path string, ttl time.Duration) (Snapshot, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return Snapshot{}, err
	}
	if !info.Mode().IsRegular() {
		return Snapshot{}, errors.New("transcript must be a regular file, not a pipe or symlink")
	}
	f, err := os.Open(path)
	if err != nil {
		return Snapshot{}, err
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil {
		return Snapshot{}, err
	}
	if !info.Mode().IsRegular() {
		return Snapshot{}, errors.New("transcript must be a regular file")
	}
	start := info.Size() - transcriptTailBytes
	if start < 0 {
		start = 0
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return Snapshot{}, err
	}
	b, err := io.ReadAll(io.LimitReader(f, transcriptTailBytes))
	if err != nil {
		return Snapshot{}, err
	}
	lines := bytes.Split(b, []byte{'\n'})
	if start > 0 && len(lines) > 0 {
		lines = lines[1:]
	}
	var latest Snapshot
	for _, line := range lines {
		var event struct {
			Timestamp time.Time `json:"timestamp"`
			Type      string    `json:"type"`
			Payload   struct {
				Type   string          `json:"type"`
				Limits json.RawMessage `json:"rate_limits"`
			} `json:"payload"`
		}
		if json.Unmarshal(line, &event) != nil || event.Type != "event_msg" || event.Payload.Type != "token_count" || len(event.Payload.Limits) == 0 || event.Timestamp.IsZero() {
			continue
		}
		var l struct {
			ID      string `json:"limit_id"`
			Primary *struct {
				Used  *float64 `json:"used_percent"`
				Reset int64    `json:"resets_at"`
			} `json:"primary"`
			Secondary *struct {
				Used  *float64 `json:"used_percent"`
				Reset int64    `json:"resets_at"`
			} `json:"secondary"`
		}
		decodeErr := json.Unmarshal(event.Payload.Limits, &l)
		if decodeErr == nil && l.ID != "" && l.ID != "codex" {
			continue
		}
		s := Snapshot{Version: 1, Harness: "codex", Source: "codex-transcript", ObservedAt: event.Timestamp, ExpiresAt: event.Timestamp.Add(ttl)}
		if l.Primary != nil {
			s.Windows = append(s.Windows, window("codex/primary", "harness", nil, l.Primary.Used, l.Primary.Reset))
		} else {
			s.Windows = append(s.Windows, window("codex/primary", "harness", nil, nil, 0))
		}
		if l.Secondary != nil {
			s.Windows = append(s.Windows, window("codex/secondary", "harness", nil, l.Secondary.Used, l.Secondary.Reset))
		} else {
			s.Windows = append(s.Windows, window("codex/secondary", "harness", nil, nil, 0))
		}
		if decodeErr != nil || l.ID == "" || s.Validate() != nil {
			// Keep the newer observation as UNKNOWN. Falling back to an older
			// healthy event would contradict the latest provider evidence.
			s.Windows = nil
		}
		if latest.ObservedAt.IsZero() || !s.ObservedAt.Before(latest.ObservedAt) {
			latest = s
		}
	}
	if latest.ObservedAt.IsZero() {
		return latest, errors.New("no Codex subscription quota event in transcript tail")
	}
	// A rollout file name ends with its session id.
	if name := strings.TrimSuffix(filepath.Base(path), ".jsonl"); strings.HasPrefix(name, "rollout-") && len(name) > 36 {
		latest.SessionID = name[len(name)-36:]
	}
	return latest, nil
}
