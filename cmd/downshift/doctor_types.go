// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

const (
	doctorOK   = "ok"
	doctorWarn = "warn"
	doctorFail = "fail"
)

type doctorCheck struct {
	ID      string `json:"id"`
	Harness string `json:"harness,omitempty"`
	Status  string `json:"status"` // ok | warn | fail
	Detail  string `json:"detail"`
	Fix     string `json:"fix,omitempty"` // exact command or edit, set for warn and fail
}

type doctorReport struct {
	Version             string        `json:"version"`
	Commit              string        `json:"commit,omitempty"`
	OK                  bool          `json:"ok"`
	Failed              int           `json:"failed"`
	Warnings            int           `json:"warnings"`
	Checks              []doctorCheck `json:"checks"`
	Inactive            []string      `json:"inactive,omitempty"`
	NotDetected         []string      `json:"not_detected,omitempty"`
	EffortUnknownCount  int           `json:"effort_unknown_count"`
	EffortUnknownModels []string      `json:"effort_unknown_models,omitempty"` // --verbose only

	// home and width shape the text output only (doctor_text.go). Remediation
	// commands remain intact even when they exceed the terminal width.
	home    string
	width   int
	harness string
	// short makes the text one line per section plus the checks that need
	// attention (doctor_text_short.go). --verbose and --harness turn it off.
	short bool
	// wired counts harnesses whose hooks or generated files were checked. A row
	// tagged with a harness is not proof: context checks carry one too.
	wired int
}
