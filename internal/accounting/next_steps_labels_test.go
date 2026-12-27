// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// labelCases is, per step id, every shape of fact that builds the step. A new
// Step* constant without an entry fails TestEveryStepIDHasALabelCase.
func labelCases() map[string]map[string]NextStepsInput {
	tools := func(tokens int64) NextStepsInput {
		return NextStepsInput{UnusedTools: []UnusedToolsFact{{Harness: "h", Tools: 2, Sessions: 20, Chars: 4000, Tokens: tokens}}}
	}
	unused := func(tokens int64) NextStepsInput {
		return NextStepsInput{UnusedMCP: []UnusedMCPFact{{Harness: "h", Server: "s", Sessions: 20, Chars: 4000, Tokens: tokens}}}
	}
	rare := func(tokens int64) NextStepsInput {
		return NextStepsInput{RareMCP: []RareMCPFact{{Harness: "h", Server: "s", Sessions: 25, CalledSessions: 1, Chars: 6000, Tokens: tokens}}}
	}
	chains := func(postRun bool) NextStepsInput {
		return NextStepsInput{ShellChains: []ShellChainFact{{Harness: "h", Calls: 30, PostRun: postRun}}}
	}
	return map[string]map[string]NextStepsInput{
		StepDenyUnusedTools: {"calibrated": tools(1000), "uncalibrated": tools(0)},
		StepUnusedMCP:       {"calibrated": unused(1000), "uncalibrated": unused(0)},
		StepRareMCP:         {"calibrated": rare(1500), "uncalibrated": rare(0)},
		StepShellChains:     {"pre-run only": chains(false), "with post-run": chains(true)},
		StepMainWork:        {"count": {MainWork: []MainWorkFact{{Harness: "h", Frontier: 30}}}},
		StepEffort: {
			"suggestion":   {Effort: []EffortFact{{Harness: "h", TierKnown: 4, Small: 4, SmallHigh: 4}}},
			"distribution": {Effort: []EffortFact{{Harness: "h", ByLevel: map[string]int{"medium": 3}}}},
		},
		StepUncutOutput: {"bytes": {Uncut: []UncutFact{{Harness: "h", Families: []UncutFamily{{"other", 2 << 20, 5}}}}}},
		StepRepeatedOutput: {
			"repeats":  {Repeats: []RepeatFact{{Harness: "h", Outputs: 2, Repeats: 9, Bytes: 4096}}},
			"failures": {Repeats: []RepeatFact{{Harness: "h", Outputs: 2, Repeats: 3, Bytes: 4096, Failures: 1}}},
		},
	}
}

// declaredStepIDs reads the package source: the values of the Step* string
// constants, and every NextStep literal must take its ID from one of them.
func declaredStepIDs(t *testing.T) map[string]string {
	t.Helper()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	ids := map[string]string{} // value -> constant name
	names := map[string]bool{}
	var used []ast.Expr
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.GenDecl:
				if n.Tok != token.CONST {
					return true
				}
				for _, spec := range n.Specs {
					vs := spec.(*ast.ValueSpec)
					for i, name := range vs.Names {
						if !strings.HasPrefix(name.Name, "Step") {
							continue
						}
						var lit *ast.BasicLit
						if i < len(vs.Values) {
							lit, _ = vs.Values[i].(*ast.BasicLit)
						}
						if lit == nil || lit.Kind != token.STRING {
							t.Fatalf("%s is not a string literal; teach declaredStepIDs its form", name.Name)
						}
						v, err := strconv.Unquote(lit.Value)
						if err != nil {
							t.Fatal(err)
						}
						ids[v], names[name.Name] = name.Name, true
					}
				}
			case *ast.CompositeLit:
				if typ, ok := n.Type.(*ast.Ident); !ok || typ.Name != "NextStep" {
					return true
				}
				for _, el := range n.Elts {
					if kv, ok := el.(*ast.KeyValueExpr); ok {
						if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "ID" {
							used = append(used, kv.Value)
						}
					}
				}
			}
			return true
		})
	}
	if len(ids) == 0 || len(used) == 0 {
		t.Fatalf("found %d step ids and %d NextStep literals; the source scan is broken", len(ids), len(used))
	}
	for _, e := range used {
		if id, ok := e.(*ast.Ident); !ok || !names[id.Name] {
			t.Errorf("%s: a NextStep takes an ID that is not a Step* constant", fset.Position(e.Pos()))
		}
	}
	return ids
}

func TestEveryStepIDHasALabelCase(t *testing.T) {
	ids, cases := declaredStepIDs(t), labelCases()
	for id, name := range ids {
		if len(cases[id]) == 0 {
			t.Errorf("%s (%q) has no case in labelCases", name, id)
		}
	}
	for id := range cases {
		if _, ok := ids[id]; !ok {
			t.Errorf("labelCases has %q, which no Step* constant declares", id)
		}
	}
}

var (
	// savingWords are the ways a text can claim a saving.
	savingWords = regexp.MustCompile(`(?i)\b(sav(e|es|ed|ing|ings)|fewer|less|cheaper|reduc\w*|cuts? (your|the) )`)
	// savingDisclaimers are what lets a clause use one of them.
	savingDisclaimers = []string{"not measured", "not a promised saving", "not this machine's saving"}
)

func TestStepLabels(t *testing.T) {
	for id, shapes := range labelCases() {
		for shape, in := range shapes {
			t.Run(id+"/"+shape, func(t *testing.T) {
				steps := ApplicableSteps(in)
				if len(steps) != 1 || steps[0].ID != id {
					t.Fatalf("steps = %+v, want one %s", steps, id)
				}
				s := steps[0]
				switch s.Basis {
				case BasisMeasured, BasisEstimated, BasisStudy:
				default:
					t.Errorf("unknown basis %q", s.Basis)
				}
				switch s.Kind {
				case KindTokens, KindQuota, KindUnmeasured:
				default:
					t.Errorf("unknown kind %q", s.Kind)
				}
				if s.Unit == "" || s.Gain == "" {
					t.Errorf("empty unit or gain: %+v", s)
				}
				if !strings.Contains(s.Gain, s.Basis) {
					t.Errorf("gain %q does not name its basis %q", s.Gain, s.Basis)
				}
				if want := s.Basis == BasisEstimated || s.Basis == BasisStudy; s.Estimate != want {
					t.Errorf("Estimate = %v with basis %q", s.Estimate, s.Basis)
				}
				if s.Kind == KindTokens && s.Tokens <= 0 {
					t.Errorf("kind tokens with Tokens = %d", s.Tokens)
				}
				if s.Basis == BasisMeasured {
					for _, clause := range strings.Split(s.Title+";"+s.Gain, ";") {
						if savingWords.MatchString(clause) && !containsAny(clause, savingDisclaimers) {
							t.Errorf("measured step promises a saving: %q", clause)
						}
					}
				}
			})
		}
	}
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// The followed-steps block reads each id through followedSpec; the fallback
// prints the raw id, its own area and no token figure.
func TestEveryStepHasItsOwnFollowedSpec(t *testing.T) {
	for id, shapes := range labelCases() {
		for shape, in := range shapes {
			t.Run(id+"/"+shape, func(t *testing.T) {
				steps := ApplicableSteps(in)
				if len(steps) != 1 {
					t.Fatalf("steps = %+v, want one", steps)
				}
				ratio := 0.0
				if steps[0].Tokens > 0 {
					ratio = 4
				}
				sp := followedSpec(id, ratio)
				if sp.label == id || sp.area == id {
					t.Errorf("followedSpec(%q) is the fallback", id)
				}
				if sp.kind != steps[0].Kind {
					t.Errorf("followed kind %q, step kind %q", sp.kind, steps[0].Kind)
				}
			})
		}
	}
}
