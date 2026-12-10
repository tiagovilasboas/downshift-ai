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

// SaveHonorCache merges fresh verdicts into the cache and writes it
// atomically (temp file, then rename). Verdicts of rows that left the log are
// dropped, so the file stays about as large as the log has post-run rows. It
// holds counts, hashed row keys and times: no path, prompt or id.
func SaveHonorCache(fresh HonorVerdictCache, logRows []execwrap.Event) error {
	path, err := HonorCachePath()
	if err != nil {
		return err
	}
	return saveHonorCacheAt(path, fresh, logRows)
}

func saveHonorCacheAt(path string, fresh HonorVerdictCache, logRows []execwrap.Event) error {
	live := map[string]bool{}
	for _, ev := range logRows {
		if isPostRunCut(ev) {
			live[honorRowKey(ev)] = true
		}
	}
	merged := HonorVerdictCache{}
	for k, v := range loadHonorCacheAt(path) {
		if live[k] {
			merged[k] = v
		}
	}
	for k, v := range fresh {
		if live[k] {
			merged[k] = v
		}
	}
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
