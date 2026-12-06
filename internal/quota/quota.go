// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package quota supplies offline budget evidence for harness-downshift by
// Tiago Vilas Boas, https://github.com/tiagovilasboas/downshift-ai.
package quota

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/quotamodel"
)

// Aliases keep adapters and commands on quota.Snapshot after the pure model
// moved to quotamodel. Methods stay on the aliased type.
type (
	Status   = quotamodel.Status
	Window   = quotamodel.Window
	Snapshot = quotamodel.Snapshot
)

const (
	MaxTTL     = quotamodel.MaxTTL
	StaleGrace = quotamodel.StaleGrace
	Available  = quotamodel.Available
	Exhausted  = quotamodel.Exhausted
	Unknown    = quotamodel.Unknown
	Stale      = quotamodel.Stale
)

// SourceName is the fixed provenance vocabulary safe for prompt-free logs.
func SourceName(source string) string { return quotamodel.SourceName(source) }

// Register wires quota's readers and native source parser onto core and
// publishes each harness's native export source. The returned function restores
// the previous hooks.
func Register() (restore func()) {
	return core.RegisterQuota(core.QuotaHooks{
		Load:           Load,
		LoadNative:     LoadNative,
		ParseNative:    ParseNative,
		RegisterNative: RegisterNativeSource,
	})
}

func Path() (string, error) {
	if p := os.Getenv("DOWNSHIFT_QUOTA_FILE"); p != "" {
		return p, nil
	}
	return paths.Join("quota.json")
}

type File struct {
	Version   int                 `json:"version"`
	Harnesses map[string]Snapshot `json:"harnesses"`
}

// CacheState describes the state of quota.json for a specific harness.
type CacheState int

const (
	CacheMissing       CacheState = iota // quota.json does not exist
	CacheHarnessAbsent                   // quota.json is valid, but has no snapshot for this harness
	CacheMalformed                       // quota.json cannot be read or fails schema/version validation
	CachePresent                         // snapshot for this harness was loaded
)

// LoadDetailed reads quota.json for harness and distinguishes missing file,
// missing harness key, malformed file, and present snapshot.
func LoadDetailed(harness string) (*Snapshot, CacheState) {
	p, err := Path()
	if err != nil {
		return nil, CacheMissing
	}
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil, CacheMissing
	}
	if err != nil {
		return nil, CacheMalformed
	}
	var f File
	if json.Unmarshal(data, &f) != nil || f.Version != 1 || f.Harnesses == nil {
		return nil, CacheMalformed
	}
	s, ok := f.Harnesses[harness]
	if !ok {
		return nil, CacheHarnessAbsent
	}
	return &s, CachePresent
}

// Load distinguishes missing evidence from malformed evidence; neither
// case permits a quota claim. No network or credential access occurs here.
func Load(harness string) (*Snapshot, bool) {
	s, state := LoadDetailed(harness)
	if state == CacheMissing {
		return nil, false
	}
	return s, true
}

// Store atomically replaces one harness's snapshot, preserving the others.
func Store(path string, s Snapshot) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	// Directory lock is portable and never used by the hook reader. A crashed
	// writer leaves a visible lock rather than silently losing another harness.
	deadline := time.Now().Add(time.Second)
	for {
		if err := os.Mkdir(path+".lock", 0700); err == nil {
			break
		} else if !os.IsExist(err) {
			return err
		}
		if time.Now().After(deadline) {
			return errors.New("quota cache busy; retry or inspect abandoned .lock directory")
		}
		time.Sleep(10 * time.Millisecond)
	}
	defer os.Remove(path + ".lock")
	f := File{Version: 1, Harnesses: map[string]Snapshot{}}
	if b, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(b, &f) != nil || f.Version != 1 || f.Harnesses == nil {
			return errors.New("invalid quota cache; refusing to overwrite")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if previous, exists := f.Harnesses[s.Harness]; exists && previous.ObservedAt.After(s.ObservedAt) {
		return errors.New("quota observation is older than the cached observation")
	}
	f.Harnesses[s.Harness] = s
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".quota-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// StoreBestEffort persists a valid, non-future snapshot to the default quota
// cache when it is newer than any cached observation for the same harness.
// Errors are ignored so hook hot paths stay strictly fail-open.
func StoreBestEffort(s Snapshot) {
	if len(s.Windows) == 0 || s.Validate() != nil || s.ObservedAt.After(time.Now()) {
		return
	}
	if existing, state := LoadDetailed(s.Harness); state == CacheMalformed || (state == CachePresent && existing != nil && !s.ObservedAt.After(existing.ObservedAt)) {
		return
	}
	p, err := Path()
	if err != nil {
		return
	}
	_ = Store(p, s)
}
