// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"strings"
)

// minUncutBytes is the least a harness must have passed uncut (what the model
// saw) before the step is shown: below it the list is noise.
const minUncutBytes = 1 << 20

// uncutShown is how many families the step names.
const uncutShown = 3

// UncutCandidatesCommand lists the shapes the compressors did not recognise.
const UncutCandidatesCommand = "downshift learning suggestions"

// UncutFamily is one command family's output that reached the model uncut:
// the bytes it saw (baseline-aware) and the runs. Never a command or a path.
type UncutFamily struct {
	Family string
	Bytes  int64
	Runs   int
}

// UncutProgram is one program's uncut bytes inside the no-compressor bucket.
type UncutProgram struct {
	Name  string
	Bytes int64
}

// UncutUnknownProgram names rows whose program is not known: no code for it, or
// only the setup word a compound command starts with (`cd x && tool`).
const UncutUnknownProgram = "unknown program"

// UncutFact is a harness's uncut output, families largest first.
type UncutFact struct {
	Harness  string
	Families []UncutFamily
	// OtherPrograms splits the "other" family by program, largest first; a row
	// with no known program is UncutUnknownProgram.
	OtherPrograms []UncutProgram
}

// UncutFamilyOther labels runs no command family claimed: no compressor exists
// for them, and the exec log keeps no finer program name to split them by.
const UncutFamilyOther = "other"

// uncutStep names the families whose output Downshift did not cut. The figure
// is the size of what passed, not a promised saving, so the step is unmeasured.
// "other" is not a family: it is counted and shown apart, in the total only.
func uncutStep(f UncutFact) (NextStep, bool) {
	var total int64
	var named []UncutFamily
	var other UncutFamily
	for _, fam := range f.Families {
		total += fam.Bytes
		if fam.Family == UncutFamilyOther {
			other = fam
			continue
		}
		named = append(named, fam)
	}
	if total < minUncutBytes {
		return NextStep{}, false
	}
	n := min(len(named), uncutShown)
	parts := make([]string, n)
	for i, fam := range named[:n] {
		parts[i] = fmt.Sprintf("%s (%s, %s)", fam.Family, FormatBytes(fam.Bytes), stepPlural(fam.Runs, "run"))
	}
	return NextStep{
		ID: StepUncutOutput, Harness: f.Harness,
		Title:   fmt.Sprintf("%s: %s", f.Harness, uncutTitle(total, named, parts, other, f.OtherPrograms)),
		Command: UncutCandidatesCommand,
		Gain:    fmt.Sprintf("%s seen by the model, %s; the size of what passed, not a promised saving", FormatBytes(total), BasisMeasured),
		Unit:    "bytes", Basis: BasisMeasured, Kind: KindUnmeasured,
	}, true
}

// uncutTitle is the step sentence after the harness name. Runs with no
// compressor are said plainly: the command lists them by program, the log
// does not.
func uncutTitle(total int64, named []UncutFamily, parts []string, other UncutFamily, progs []UncutProgram) string {
	noComp := ""
	if other.Runs > 0 {
		noComp = fmt.Sprintf("%s in %s had no compressor", FormatBytes(other.Bytes), stepPlural(other.Runs, "run"))
		if len(progs) == 0 {
			noComp += " (no compressor exists for these; the command ranks them by program)"
		} else {
			noComp += ": " + programsText(progs)
		}
	}
	if len(named) == 0 {
		return fmt.Sprintf("%s passed uncut: %s", FormatBytes(total), noComp)
	}
	t := fmt.Sprintf("%s passed %s uncut: %s", familiesText(len(named)), FormatBytes(total), strings.Join(parts, ", "))
	if noComp != "" {
		t += "; of that, " + noComp
	}
	return t
}

func familiesText(n int) string {
	if n == 1 {
		return "1 command family"
	}
	return fmt.Sprintf("%d command families", n)
}

// programsText lists the largest programs of the no-compressor bucket.
func programsText(progs []UncutProgram) string {
	parts := make([]string, min(len(progs), uncutShown))
	for i := range parts {
		parts[i] = fmt.Sprintf("%s (%s)", progs[i].Name, FormatBytes(progs[i].Bytes))
	}
	return strings.Join(parts, ", ")
}
