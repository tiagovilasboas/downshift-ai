// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// HonorCacheFile is the cache's name under the state directory.
const HonorCacheFile = "honor-cache.json"

const honorCacheVersion = 1

type honorCacheFile struct {
	Version int               `json:"version"`
	Rows    HonorVerdictCache `json:"rows"`
}

// HonorCachePath is where the verdict cache lives.
func HonorCachePath() (string, error) {
	events, err := execwrap.EventsPath() // the state directory, through internal/paths
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(events), HonorCacheFile), nil
}

// LoadHonorCache reads the verdict cache. A missing, unreadable or unknown
// version file is an empty cache: the surfaces then say "not yet checked".
func LoadHonorCache() HonorVerdictCache {
	path, err := HonorCachePath()
	if err != nil {
		return nil
	}
	return loadHonorCacheAt(path)
}

func loadHonorCacheAt(path string) HonorVerdictCache {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var f honorCacheFile
	if json.Unmarshal(raw, &f) != nil || f.Version != honorCacheVersion {
		return nil
	}
	return f.Rows
}

// mergeVerdict keeps a final verdict: once a row was found honored or not
// found in its transcript, a later check that cannot see the transcript (no
// transcript root, a rotated or compacted log, a key outside the read) proves
// nothing about the row and never replaces it. Honored is the one exception
// to "first final verdict wins": finding the emitted text is direct proof,
// while not found can come from a read that missed where the session went on
// (another transcript, another Claude config directory). A cached unverified
// or no-transcript verdict (or none) takes the fresh one.
func mergeVerdict(cached, fresh CachedVerdict) CachedVerdict {
	honored, notFound := verdictCodes[execwrap.HonorHonored], verdictCodes[execwrap.HonorNotFound]
	if cached.V == notFound && fresh.V == honored {
		return fresh
	}
	if cached.V == honored || cached.V == notFound {
		return cached
	}
	return fresh
}

// KeepFinalVerdicts returns evs with the cached final verdict (honored, not
// found) on every post-run row that has one, so a check that could not read a
// transcript this time reports what an earlier read proved, and the report
// and the cache agree (mergeVerdict's rule: the first final verdict wins, except that honored replaces not found). evs is not changed; a nil cache changes
// nothing.
func KeepFinalVerdicts(evs []execwrap.Event, cache HonorVerdictCache) []execwrap.Event {
	if len(cache) == 0 {
		return evs
	}
	out := make([]execwrap.Event, len(evs))
	copy(out, evs)
	for i, ev := range out {
		if !isPostRunCut(ev) {
			continue
		}
		c, ok := cache[honorRowKey(ev)]
		if !ok {
			continue
		}
		if kept := mergeVerdict(c, CachedVerdict{V: verdictCodes[ev.Honor]}); kept.V != verdictCodes[ev.Honor] {
			out[i].Honor = verdictFromCode(kept.V)
		}
	}
	return out
}

// SaveHonorCache merges fresh verdicts into the cache (a final verdict is
// never replaced, mergeVerdict) and writes it atomically (temp file, then rename). Verdicts of rows that left the log are
// dropped, so the file stays about as large as the log has post-run rows. It
// holds counts, hashed row keys and times: no path, prompt or id.
func SaveHonorCache(fresh HonorVerdictCache, logRows []execwrap.Event) error {
	path, err := HonorCachePath()
	if err != nil {
		return err
	}
	return saveHonorCacheAt(path, fresh, logRows)
}

// StoreHonorVerdicts merges fresh into the cache file (best effort) and returns
// the merged cache: the one the fast surfaces will read, so the report states
// the check time from it and not from fresh, whose times are all "now" even
// for the final verdicts the cache kept.
func StoreHonorVerdicts(fresh HonorVerdictCache, logRows []execwrap.Event) HonorVerdictCache {
	merged := mergeHonorCache(LoadHonorCache(), fresh, logRows)
	_ = SaveHonorCache(fresh, logRows)
	return merged
}

// mergeHonorCache keeps the cached verdicts of rows still in the log and lays
// fresh over them by mergeVerdict.
func mergeHonorCache(cached, fresh HonorVerdictCache, logRows []execwrap.Event) HonorVerdictCache {
	live := map[string]bool{}
	for _, ev := range logRows {
		if isPostRunCut(ev) {
			live[honorRowKey(ev)] = true
		}
	}
	merged := HonorVerdictCache{}
	for k, v := range cached {
		if live[k] {
			merged[k] = v
		}
	}
	for k, v := range fresh {
		if live[k] {
			merged[k] = mergeVerdict(merged[k], v)
		}
	}
	return merged
}

func saveHonorCacheAt(path string, fresh HonorVerdictCache, logRows []execwrap.Event) error {
	merged := mergeHonorCache(loadHonorCacheAt(path), fresh, logRows)
	raw, err := json.Marshal(honorCacheFile{Version: honorCacheVersion, Rows: merged})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), HonorCacheFile+".*.tmp")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(raw)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = os.Remove(tmp.Name())
		if werr != nil {
			return werr
		}
		return cerr
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}
