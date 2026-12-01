// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Maven failed runs (mvn and mvnd, one module or a reactor). The shared
// grammar (maven_reactor.go) cuts goal chatter, the Reactor Build Order, the
// mvnd banner and downloads. Kept verbatim: every [ERROR] and [WARNING] line
// (compile errors "file:[l,c] msg", Surefire class and test failures, the
// Results list, "Failed to execute goal"), the exception message of each
// failed test with its first frame in the test class, BUILD FAILURE and Total
// time. The Reactor Summary becomes one line per module. Cut: the other stack
// frames, the Help and re-run boilerplate, and an [ERROR] line that repeats
// one already kept. This is lossy; CCR keeps the original of a failed run. Any
// [INFO] line or test output outside the grammar keeps the run raw.

var (
	reMavenFailedSignal = lazyre.New(`(?m)^\[INFO\] BUILD FAILURE$`)
	// reMavenAnyTotal is a Surefire Results total, passing or not.
	reMavenAnyTotal = lazyre.New(`^\[(?:ERROR|WARNING)\] Tests run: \d+, Failures: \d+, Errors: \d+, Skipped: \d+$`)
	// reMavenTestFailed opens the trace block of one failed test.
	reMavenTestFailed = lazyre.New(`^\[ERROR\] (\S+)\.[^.\s]+ -- Time elapsed: [0-9.,]+ (?:s|sec) <<< (?:FAILURE|ERROR)!$`)
	reMavenFrame      = lazyre.New(`^\tat \S`)
	reMavenFrameMore  = lazyre.New(`^\t\.\.\. \d+ more$`)
	// reMavenErrorCount is the javac count after a COMPILATION ERROR block.
	reMavenErrorCount = lazyre.New(`^\[INFO\] \d+ (?:errors?|warnings?)$`)
	// reMavenBoilerplate is Maven's generic help after a failure.
	reMavenBoilerplate = lazyre.New(`^\[ERROR\] (?:` +
		`-> \[Help \d+\]` +
		`|To see the full stack trace of the errors, re-run Maven with the -e switch\.` +
		`|Re-run Maven using the -X switch to enable full debug logging\.` +
		`|For more information about the errors and possible solutions, please read the following articles:` +
		`|\[Help \d+\] https?://\S+` +
		`|Please refer to dump files \(if any exist\) \[date\]\.dump, \[date\]-jvmRun\[N\]\.dump and \[date\]\.dumpstream\.)$`)
	// reMavenBanned is mvnd's note on a module skipped after a failure.
	reMavenBanned = lazyre.New(`^\[INFO\] (?:Skipping ` + mavenName + `|This project has been banned from the build due to previous failures\.)$`)
)

// plainFailedMavenText accepts a Maven transcript with colour removed that
// reports BUILD FAILURE. mvnd 1.0 cuts the last line of a failed build short
// and drops its newline ("mvn <args> -r"), so a missing final newline is
// added rather than refused: every kept line is still written as read.
func plainFailedMavenText(input []byte) ([]byte, bool) {
	if input[len(input)-1] != '\n' {
		input = append(input[:len(input):len(input)], '\n')
	}
	text, ok := colourFreeFailedText(input)
	if !ok || !isMaven(text) || !reMavenFailedSignal.Match(text) {
		return nil, false
	}
	return text, true
}

// mavenFailedWalk holds the output of a failed run while it is read.
type mavenFailedWalk struct {
	run       mavenRun
	kept      []string
	seenError map[string]bool
	block     []string // trace lines of the failed test being read
	class     string   // test class of that block
	summary   bool     // the Reactor Summary was written
}

// flushBlock keeps the message lines of a failed test's trace and its first
// frame in the test class (or its first frame when none is), in order.
func (w *mavenFailedWalk) flushBlock() {
	pick := -1
	for i, l := range w.block {
		if reMavenFrame.MatchString(l) {
			if strings.HasPrefix(l, "\tat "+w.class+".") {
				pick = i
				break
			}
			if pick < 0 {
				pick = i
			}
		}
	}
	for i, l := range w.block {
		if i == pick || (l != "" && !reMavenFrame.MatchString(l) && !reMavenFrameMore.MatchString(l)) {
			w.kept = append(w.kept, l)
		}
	}
	w.block, w.class = nil, ""
}

// keepError keeps an [ERROR] or [WARNING] line unless it is boilerplate or
// repeats one already kept.
func (w *mavenFailedWalk) keepError(line string) {
	if strings.TrimSpace(line) == "[ERROR]" || reMavenBoilerplate.MatchString(line) || w.seenError[line] {
		return
	}
	if reMavenAnyTotal.MatchString(line) {
		w.run.inTests = false
	}
	w.seenError[line] = true
	w.kept = append(w.kept, line)
}

// read consumes one line; it returns false when the line is outside the grammar.
func (w *mavenFailedWalk) read(line string) bool {
	if w.class != "" {
		if !strings.HasPrefix(line, "[") {
			w.block = append(w.block, line)
			return true
		}
		w.flushBlock()
	}
	r := &w.run
	switch {
	case reMavenTestFailed.MatchString(line):
		w.keepError(line)
		w.class = reMavenTestFailed.FindStringSubmatch(line)[1]
	case strings.HasPrefix(line, "[ERROR] "), line == "[ERROR]", strings.HasPrefix(line, "[WARNING] "):
		w.keepError(line)
	case reMavenBanned.MatchString(line):
	case reMavenErrorCount.MatchString(line):
		w.kept = append(w.kept, line)
	case r.inTests && reMavenClassTests.MatchString(line):
	case r.inTests && reMavenTotalTests.MatchString(line):
		r.inTests = false
	case reMavenOutcome.MatchString(line) && r.outcome == "":
		r.outcome = reMavenOutcome.FindStringSubmatch(line)[1]
		w.writeSummary()
		w.kept = append(w.kept, line)
	case reMavenTotalTime.MatchString(line) && r.outcome != "" && r.timeLine == "":
		r.timeLine = line
		w.kept = append(w.kept, line)
	case r.readCommon(line):
	default:
		return false
	}
	return true
}

// writeSummary writes the Reactor Summary, one line per module, before BUILD FAILURE.
func (w *mavenFailedWalk) writeSummary() {
	if len(w.run.results) == 0 {
		return
	}
	var b strings.Builder
	w.run.writeModules(&b)
	w.kept = append(w.kept, strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")...)
	w.summary = true
}

// compactFailedMaven cuts the noise of a failed Maven run. The reason is
// non-empty when the run stays raw.
func compactFailedMaven(text string) (string, string) {
	lines := stripMvndPreamble(strings.Split(strings.TrimSuffix(text, "\n"), "\n"))
	if len(lines) == 0 || lines[0] != mavenScanLine {
		return "", "maven_failed_run_raw_preserved"
	}
	w := &mavenFailedWalk{seenError: map[string]bool{}}
	w.run.tests = map[string]int{}
	for _, line := range lines[1:] {
		if !w.read(line) {
			return "", "maven_failed_run_unrecognized_preserved"
		}
	}
	if w.class != "" {
		w.flushBlock()
	}
	if w.run.outcome != "FAILURE" || !w.run.consistent() || (len(w.run.results) > 0) != w.summary {
		return "", "maven_failed_run_inconsistent_preserved"
	}
	return strings.Join(w.kept, "\n") + "\n", ""
}
