// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// FollowedStepsFile holds the shown steps' records: step ids, harness names,
// numbers and times only.
const FollowedStepsFile = "next-steps-followed.json"

// followedStepsVersion goes up when a step's measure changes, because an old
// record would compare two different measures. 2 (2026-12-23) leaves the runs
// kept whole on purpose out of the uncut output.
const followedStepsVersion = 2

type followedStepsFile struct {
	Version int          `json:"version"`
	Steps   []StepRecord `json:"steps"`
}

// FollowedStepsPath is the file in the state directory.
func FollowedStepsPath() (string, error) {
	events, err := execwrap.EventsPath() // the state directory, through internal/paths
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(events), FollowedStepsFile), nil
}

// LoadStepRecords reads the file; a missing, unreadable or other-version file
// is empty (the next report starts the records again).
func LoadStepRecords(path string) []StepRecord {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var f followedStepsFile
	if json.Unmarshal(raw, &f) != nil || f.Version != followedStepsVersion {
		return nil
	}
	return f.Steps
}

// SaveStepRecords writes the file atomically (temp file, then rename).
func SaveStepRecords(path string, recs []StepRecord) error {
	if recs == nil {
		recs = []StepRecord{}
	}
	raw, err := json.Marshal(followedStepsFile{Version: followedStepsVersion, Steps: recs})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), FollowedStepsFile+".*.tmp")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(raw)
	cerr := tmp.Close()
	if werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(tmp.Name())
		return werr
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}
