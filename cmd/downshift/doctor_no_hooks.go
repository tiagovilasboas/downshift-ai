// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

// checkAnyHooks fails a whole-machine run in which no harness has Downshift
// wired: nothing is compacted or routed, so an all-ok report would mislead. A
// harness that is simply not installed is skipped (rep.NotDetected) and never
// counts; the failure needs every one of them to be absent. A --harness run
// asks about one harness, so it is left to that harness's own checks.
func checkAnyHooks(rep *doctorReport, env doctorEnv) {
	if env.Harness != "" || rep.anyHarnessChecked() || len(rep.Inactive) > 0 {
		return
	}
	rep.add(doctorCheck{ID: "hooks installed", Status: doctorFail,
		Detail: "no detected harness has Downshift hooks: nothing is being compacted or routed",
		Fix:    "downshift setup --dry-run\nthen, once the diff looks right: downshift setup --yes" + pluginInstallHint()})
}
