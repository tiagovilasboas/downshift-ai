// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"fmt"

	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// ApplyPlans shows every plan, asks once when a change would be written, then
// writes the changed plans. proceed is false when the caller must stop here: a
// dry run, nothing to change, or the question was declined. failed reports a
// plan that could not be planned or written; a declined question counts as
// failed, so the exit code is 1.
func ApplyPlans(o Options, plans []Plan) (failed, proceed bool) {
	plans = RefuseLinkedPlans(o.LinkBases(), plans)
	pending := 0
	unwritable := map[string]bool{} // files that failed to write
	said := map[string]bool{}       // skip reasons already printed (one linked folder, one line)
	same := fileTally{one: "%s: %s already up to date\n", many: "%s: %d files already up to date\n"}
	created := fileTally{one: "%s: %s written (new file).\n", many: "%s: %d new files written.\n"}
	replaced := fileTally{list: true, one: "%s: %s\n", many: "%s: %d files updated. A backup of each was kept: downshift setup --undo\n"}
	for _, p := range plans {
		shown := Display(o.Home, p.Path)
		switch {
		case p.Err != nil:
			failed = true
			fmt.Fprintf(o.Err, "%s: %s: %v\n  nothing was written for %s\n\n", p.Target.Name, shown, p.Err, p.Target.Name)
		case p.Skip != "":
			unwritable[p.Path] = true // a config must not point at a file left unwritten
			if key := p.Target.Name + p.Skip; !said[key] {
				said[key] = true
				fmt.Fprintf(o.Out, "%s: skipped: %s\n\n", p.Target.Name, p.Skip)
			}
		case !p.Changed():
			if len(p.Notes) == 0 {
				same.add(p.Target.Name, shown)
				continue
			}
			fmt.Fprintf(o.Out, "%s: %s already up to date\n", p.Target.Name, shown)
			PrintNotes(o.Out, p.Notes)
			fmt.Fprintln(o.Out)
		default:
			pending++
			if !o.showsDiff() {
				if len(p.Notes) > 0 {
					fmt.Fprintf(o.Out, "%s: %s\n", p.Target.Name, shown)
					PrintNotes(o.Out, p.Notes)
				}
				continue
			}
			verb := "will change"
			if o.DryRun {
				verb = "would change"
			}
			fmt.Fprintf(o.Out, "%s: %s %s\n", p.Target.Name, shown, verb)
			fmt.Fprint(o.Out, configfile.UnifiedDiff(DiffName(shown, p.Existed, "a"), DiffName(shown, true, "b"), string(p.Before), string(p.After)))
			PrintNotes(o.Out, p.Notes)
			fmt.Fprintln(o.Out)
		}
	}

	same.print(o.Out)

	if pending == 0 || o.DryRun {
		if o.DryRun && pending > 0 {
			fmt.Fprintln(o.Out, "Dry run: nothing was written.")
		}
		return failed, false
	}
	if !Confirm(o, "Write these changes? A backup of each existing file is kept. [y/N] ") {
		fmt.Fprintln(o.Out, "Not applied. Re-run with --yes to skip this question.")
		return true, false
	}
	stamp := o.runStamp()
	for _, p := range plans {
		if !p.Changed() {
			continue
		}
		if dep := failedCompanion(p, unwritable); dep != "" {
			failed = true
			unwritable[p.Path] = true
			fmt.Fprintf(o.Err, "%s: %s not written: %s could not be written, and the config would point at it\n",
				p.Target.Name, Display(o.Home, p.Path), Display(o.Home, dep))
			continue
		}
		bak, err := Write(p, stamp)
		if err != nil {
			failed = true
			unwritable[p.Path] = true
			fmt.Fprintf(o.Err, "%s: write failed: %v\n", p.Target.Name, err)
			continue
		}
		if bak != "" {
			replaced.add(p.Target.Name, fmt.Sprintf("%s written. Backup: %s", Display(o.Home, p.Path), Display(o.Home, bak)))
		} else {
			created.add(p.Target.Name, Display(o.Home, p.Path))
		}
	}
	replaced.print(o.Out)
	created.print(o.Out)
	return failed, true
}
