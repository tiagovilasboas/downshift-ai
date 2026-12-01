// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Maven reactor and mvnd transcripts. A closed grammar reads a multi-module
// build (Reactor Build Order, one section per module, Reactor Summary) and the
// mvnd daemon client lines around it. A clean run becomes one line per module,
// the summed Surefire totals, BUILD SUCCESS and Total time
// (compressMavenReactor). A failed run keeps its failure lines
// (maven_failed.go). Any line outside the grammar keeps the input raw.

const (
	mavenName      = `[A-Za-z0-9_.\-]+`
	mavenOrderLine = "[INFO] Reactor Build Order:"
)

var (
	// The mvnd client prints these before Maven's own first line.
	reMvndJavaHome = lazyre.New(`^\[main\] WARNING org\.mvndaemon\.mvnd\.client\.DaemonParameters - Falling back to finding JAVA_HOME by running java executable available in PATH\.`)
	reMvndDaemon   = lazyre.New(`^\[INFO\] Processing build on daemon [0-9a-f]+$`)
	// reMavenNoise is reactor and mvnd chatter that carries no result.
	reMavenNoise = lazyre.New(`^\[INFO\] (?:BuildTimeEventSpy is registered\.` +
		`|Using the SmartBuilder implementation with a thread count of \d+` +
		`|Average project wall time: [0-9.]+s|Total concurrency: \d+%` +
		`|Bottleneck projects that decrease concurrency: \(run build with -Dsmartbuilder\.profiling=true for further details\)` +
		`|\t- ` + mavenName + `:` + mavenName + `:` + mavenName +
		`|Recompiling the module because of (?:changed source code|changed dependency|added or removed source files)\.` +
		`|Download(?:ing|ed) from ` + mavenName + `: https?://[^\s()]+(?: \([0-9.]+ [kMG]?B(?: at [0-9.]+ [kMG]?B/s)?\))?)$`)
	reMavenOrderEntry = lazyre.New(`^\[INFO\] (` + mavenName + `) +\[(?:jar|pom|war|ear|maven-plugin|bundle)\]$`)
	reMavenModule     = lazyre.New(`^\[INFO\] Building (` + mavenName + `) (\d+(?:\.[0-9A-Za-z]+)*(?:-[0-9A-Za-z.]+)?)(?: +\[\d+/\d+\])?$`)
	reMavenSummary    = lazyre.New(`^\[INFO\] Reactor Summary for ` + mavenName + ` [0-9A-Za-z.\-]+:$`)
	reMavenSumEntry   = lazyre.New(`^\[INFO\] (` + mavenName + `) \.+ (SUCCESS|FAILURE|SKIPPED)(?: \[ *([0-9.]+ s|\d+:\d\d min)\])?$`)
	reMavenOutcome    = lazyre.New(`^\[INFO\] BUILD (SUCCESS|FAILURE)$`)
)

// mavenModuleResult is one Reactor Summary entry.
type mavenModuleResult struct{ name, status, time string }

// mavenRun is what the walk over a reactor transcript collects.
type mavenRun struct {
	order    []string            // Reactor Build Order names
	built    []string            // "Building" names, in order
	version  string              // version of the last "Building" line
	results  []mavenModuleResult // Reactor Summary entries
	tests    map[string]int      // Surefire total per module
	total    int                 // summed Surefire totals
	classSum int                 // class "Tests run" of the current module
	outcome  string              // SUCCESS or FAILURE
	timeLine string
	inTests  bool // between the T E S T S header and the Results total
	sawOrder bool // the Reactor Build Order header was read
}

// hasMvndPreamble reports whether text starts with an mvnd client line.
func hasMvndPreamble(text string) bool {
	first, _, _ := strings.Cut(text, "\n")
	return reMvndJavaHome.MatchString(first) || reMvndDaemon.MatchString(first)
}

// stripMvndPreamble drops the mvnd client lines ahead of "Scanning for projects".
func stripMvndPreamble(lines []string) []string {
	for i := 0; i < 2 && len(lines) > 0; i++ {
		if !reMvndJavaHome.MatchString(lines[0]) && !reMvndDaemon.MatchString(lines[0]) {
			break
		}
		lines = lines[1:]
	}
	return lines
}

// readCommon consumes one line of the grammar both outcomes share. It returns
// false when the line is not one of them.
func (r *mavenRun) readCommon(line string) bool {
	switch {
	case reMavenBlank.MatchString(line), reMavenRule.MatchString(line), line == mavenScanLine,
		reMavenNoise.MatchString(line), reMavenProject.MatchString(line), reMavenFrom.MatchString(line),
		reMavenPackaging.MatchString(line), reMavenGoal.MatchString(line), reMavenPostTests.MatchString(line),
		reMavenSummary.MatchString(line), reMavenFinished.MatchString(line):
	case !r.inTests && reMavenChatter.MatchString(line):
	case line == mavenOrderLine:
		r.sawOrder = true
	case reMavenOrderEntry.MatchString(line):
		r.order = append(r.order, reMavenOrderEntry.FindStringSubmatch(line)[1])
	case reMavenModule.MatchString(line):
		m := reMavenModule.FindStringSubmatch(line)
		r.built, r.version, r.classSum = append(r.built, m[1]), m[2], 0
	case reMavenTestsHeader.MatchString(line):
		r.inTests = true
	case r.inTests && (reMavenRunning.MatchString(line) || reMavenResults.MatchString(line)):
	case reMavenSumEntry.MatchString(line):
		m := reMavenSumEntry.FindStringSubmatch(line)
		r.results = append(r.results, mavenModuleResult{m[1], m[2], m[3]})
	case reMavenOutcome.MatchString(line) && r.outcome == "":
		r.outcome = reMavenOutcome.FindStringSubmatch(line)[1]
	case reMavenTotalTime.MatchString(line) && r.outcome != "" && r.timeLine == "":
		r.timeLine = line
	default:
		return false
	}
	return true
}

// consistent checks the module lists against each other: the Reactor Summary
// names the modules of the Build Order in the same order, and every module
// that did not skip printed its "Building" line in that order.
func (r *mavenRun) consistent() bool {
	if r.outcome == "" || r.timeLine == "" || len(r.built) == 0 {
		return false
	}
	if len(r.order) == 0 && len(r.results) == 0 {
		return len(r.built) == 1 && !r.sawOrder
	}
	if len(r.order) != len(r.results) || len(r.built) > len(r.order) {
		return false
	}
	for i, m := range r.results {
		if m.name != r.order[i] || (i < len(r.built) && r.built[i] != m.name) {
			return false
		}
		if m.status != "SKIPPED" && i >= len(r.built) {
			return false
		}
	}
	return true
}

// writeModules writes one line per module: its status, time and test count.
func (r *mavenRun) writeModules(out *strings.Builder) {
	if len(r.results) == 0 {
		fmt.Fprintf(out, "Maven: %s %s\n", r.built[0], r.version)
		return
	}
	fmt.Fprintf(out, "Maven reactor: %d modules\n", len(r.results))
	for _, m := range r.results {
		out.WriteString("  " + m.name + " " + m.status)
		if m.time != "" {
			out.WriteString(" [" + m.time + "]")
		}
		if n, ok := r.tests[m.name]; ok {
			fmt.Fprintf(out, ", %d tests", n)
		}
		out.WriteString("\n")
	}
}

// compressMavenReactor compacts a clean multi-module or mvnd build. Every
// module must succeed, every Surefire class must pass with nothing skipped,
// and each module's Results total must equal the sum of its classes.
func compressMavenReactor(input []byte) ([]byte, bool, string) {
	lines := stripMvndPreamble(strings.Split(strings.TrimSuffix(string(input), "\n"), "\n"))
	if len(lines) == 0 || lines[0] != mavenScanLine {
		return input, false, "maven_unrecognized_output_preserved"
	}
	r := &mavenRun{tests: map[string]int{}}
	for _, line := range lines[1:] {
		switch {
		case r.inTests && reMavenClassTests.MatchString(line):
			m := reMavenClassTests.FindStringSubmatch(line)
			if m[2] != "0" || m[3] != "0" || m[4] != "0" {
				return input, false, "maven_inconsistent_tests_preserved"
			}
			n, _ := strconv.Atoi(m[1])
			r.classSum += n
		case r.inTests && reMavenTotalTests.MatchString(line):
			m := reMavenTotalTests.FindStringSubmatch(line)
			n, _ := strconv.Atoi(m[1])
			if m[2] != "0" || m[3] != "0" || m[4] != "0" || n != r.classSum || len(r.built) == 0 {
				return input, false, "maven_inconsistent_tests_preserved"
			}
			r.tests[r.built[len(r.built)-1]] += n
			r.total += n
			r.inTests, r.classSum = false, 0
		case r.readCommon(line):
		default:
			return input, false, "maven_unrecognized_output_preserved"
		}
	}
	if r.inTests || r.outcome != "SUCCESS" || !r.consistent() || (len(r.results) > 0 && len(r.results) != len(r.built)) {
		return input, false, "maven_incomplete_or_inconsistent_success_preserved"
	}
	for _, m := range r.results {
		if m.status != "SUCCESS" {
			return input, false, "maven_incomplete_or_inconsistent_success_preserved"
		}
	}
	var out strings.Builder
	r.writeModules(&out)
	if len(r.tests) > 0 {
		fmt.Fprintf(&out, "Tests run: %d, Failures: 0, Errors: 0, Skipped: 0\n", r.total)
	}
	out.WriteString("[INFO] BUILD SUCCESS\n" + r.timeLine + "\n")
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, fmt.Sprintf("compressed Maven reactor build (%d modules)", max(len(r.results), 1))
}
