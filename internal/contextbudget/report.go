// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package contextbudget reports the fixed context a harness loads into every
// session before the first prompt: always-loaded instruction files and what
// they import, the listing (name and description) of skills, subagents and
// slash commands, and always-on rule files. Per category it gives the count,
// an estimated token figure, the largest items and a budget with an
// over-budget flag. It reads files only to measure them: no text is kept,
// printed or recorded, and nothing goes to telemetry. Where a harness keeps
// these files is data (core.ContextFiles); this package names no harness.
//
// Downshift by Tiago Vilas Boas
// https://github.com/tiagovilasboas/downshift-ai
package contextbudget

import (
	"slices"
	"sort"

	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// Category names one part of the fixed context.
type Category string

const (
	CatInstructions Category = "instructions"
	CatSkills       Category = "skills"
	CatAgents       Category = "agents"
	CatCommands     Category = "commands"
	CatRules        Category = "rules"
)

// Categories is the report order.
var Categories = []Category{CatInstructions, CatRules, CatSkills, CatAgents, CatCommands}

// DefaultBudgets are the per-category ceilings in estimated tokens. They are
// review thresholds, not harness limits: crossing one says "look here first".
var DefaultBudgets = map[Category]int64{
	CatInstructions: 5000, // a few always-loaded files of ~200 lines each
	CatRules:        3000, // always-on rules compete with the instructions
	CatSkills:       2000, // ~8,000 characters of name + description listing
	CatAgents:       1500, // about a dozen agent descriptions
	CatCommands:     1000, // slash-command descriptions
}

// EstimateLabel says how every token figure was made.
const EstimateLabel = "est. tokens = bytes / 4 (not calibrated)"

// LargestN is how many of the largest items a category keeps.
const LargestN = 3

// Item is one measured file or listing entry. Bytes is what the harness loads
// for it: the whole file for instructions and rules, name + description for a
// listing. Path is where it was read (shown only on the user's own terminal).
type Item struct {
	Category Category `json:"-"`
	Name     string   `json:"name"`
	Path     string   `json:"path"`
	Bytes    int64    `json:"bytes"`
	Tokens   int64    `json:"est_tokens"`
}

// CategoryReport is the read-out of one category.
type CategoryReport struct {
	Category Category `json:"category"`
	Count    int      `json:"count"`
	Bytes    int64    `json:"bytes"`
	Tokens   int64    `json:"est_tokens"`
	Budget   int64    `json:"budget_tokens"`
	Over     bool     `json:"over_budget"`
	Largest  []Item   `json:"largest"`
	// Unknown is true when the harness data does not say where these files
	// are: nothing was measured, so 0 is not a reading and Budget is 0.
	Unknown bool `json:"unknown,omitempty"`
}

// Report is the fixed context of one harness for one project.
type Report struct {
	Harness    string           `json:"harness"`
	Estimate   string           `json:"estimate"`
	Categories []CategoryReport `json:"categories"`
	Items      int              `json:"items"`
	Tokens     int64            `json:"est_tokens"`
	Budget     int64            `json:"budget_tokens"`
	OverCount  int              `json:"over_budget_categories"`
}

// EstimateTokens is the token estimate of n bytes with the uncalibrated ratio.
func EstimateTokens(n int64) int64 { return n / int64(tokencalib.Fallback) }

// Build sums items per category against budgets (DefaultBudgets when nil).
// Every category appears, empty ones too, so the JSON shape is fixed; one of
// unknown is marked so and has no budget to count toward the total.
func Build(harness string, items []Item, budgets map[Category]int64, unknown ...Category) Report {
	if budgets == nil {
		budgets = DefaultBudgets
	}
	r := Report{Harness: harness, Estimate: EstimateLabel}
	for _, c := range Categories {
		cr := CategoryReport{Category: c, Budget: budgets[c], Largest: []Item{}}
		if slices.Contains(unknown, c) {
			cr.Unknown, cr.Budget = true, 0
		}
		var mine []Item
		for _, it := range items {
			if it.Category == c {
				it.Tokens = EstimateTokens(it.Bytes)
				mine = append(mine, it)
				cr.Count++
				cr.Bytes += it.Bytes
			}
		}
		cr.Tokens = EstimateTokens(cr.Bytes)
		cr.Over = cr.Budget > 0 && cr.Tokens > cr.Budget
		sort.SliceStable(mine, func(i, j int) bool { return mine[i].Bytes > mine[j].Bytes })
		if len(mine) > LargestN {
			mine = mine[:LargestN]
		}
		cr.Largest = append(cr.Largest, mine...)
		r.Categories = append(r.Categories, cr)
		r.Items += cr.Count
		r.Tokens += cr.Tokens
		r.Budget += cr.Budget
		if cr.Over {
			r.OverCount++
		}
	}
	return r
}
