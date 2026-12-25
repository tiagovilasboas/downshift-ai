// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/tiagovilasboas/downshift-ai/internal/installcount"
)

// Count is what setup does about counting this install.
type Count int

const (
	CountUnasked Count = iota // plan nothing
	CountOn                   // ask, unless the install already answered
	CountOff                  // keep it off
)

var installCountTarget = Target{Name: "count"}

func (o Options) installCountPath() string { return filepath.Join(o.StatePath(), installcount.File) }

// planInstallCount shows the count as one more file of the run, so the same
// question accepts it. An earlier answer is never changed, except by --no-count.
func planInstallCount(o Options) (Plan, bool) {
	if o.Count == CountUnasked {
		return Plan{}, false
	}
	p := Plan{Target: installCountTarget, Path: o.installCountPath()}
	var err error
	if p.Before, err = os.ReadFile(p.Path); err == nil {
		p.Existed = true
	} else if !errors.Is(err, fs.ErrNotExist) {
		p.Err = err
		return p, true
	}
	if o.Count == CountOff {
		p.After, p.Err = installcount.Refused()
		return p, true
	}
	if p.Existed {
		return Plan{}, false
	}
	p.After, p.Err = installcount.Accepted()
	return p, true
}

// undoInstallCount removes the answer. It never restores a backup: that could
// turn the count of an install that refused it on again.
func undoInstallCount(o Options) {
	path := o.installCountPath()
	if _, err := os.Lstat(path); err != nil {
		return
	}
	verb := "would be removed"
	if !o.DryRun {
		if err := os.Remove(path); err != nil {
			fmt.Fprintf(o.Err, "count: %v\n", err)
			return
		}
		verb = "removed"
	}
	fmt.Fprintf(o.Out, "count: %s %s; this install is no longer counted\n", Display(o.Home, path), verb)
}
