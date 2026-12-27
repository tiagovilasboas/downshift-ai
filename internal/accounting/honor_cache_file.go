// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// readHonorCacheFile reads the whole cache file; a missing, unreadable or
// unknown version file is an empty one.
func readHonorCacheFile(path string) honorCacheFile {
	raw, err := os.ReadFile(path)
	if err != nil {
		return honorCacheFile{}
	}
	var f honorCacheFile
	if json.Unmarshal(raw, &f) != nil || f.Version != honorCacheVersion {
		return honorCacheFile{}
	}
	return f
}

// writeHonorCacheFile writes it atomically (temp file, then rename).
func writeHonorCacheFile(path string, f honorCacheFile) error {
	f.Version = honorCacheVersion
	raw, err := json.Marshal(f)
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
