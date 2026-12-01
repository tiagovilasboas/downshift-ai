// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"os"
	"strings"
	"testing"
)

func readNgCorpus(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/corpus/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestKarmaGreenRunFoldsToItsFinalProgressLine(t *testing.T) {
	res := CompressExit(readNgCorpus(t, "karma_pass_clean.txt"), ModeSafe, 0)
	want := "PASS karma: 3 of 3 SUCCESS on Chrome Headless 158.0.0.0 (Mac OS 10.15.7) (0.056 secs / 0.046 secs)\n"
	if !res.Applied || res.Format != FormatKarma || string(res.Output) != want {
		t.Fatalf("applied=%v format=%s out=%q", res.Applied, res.Format, res.Output)
	}
}

func TestKarmaKeepsEverythingElseRaw(t *testing.T) {
	green := string(readNgCorpus(t, "karma_pass_clean.txt"))
	for name, in := range map[string]string{
		"failed spec":      string(readNgCorpus(t, "karma_fail.txt")),
		"launcher warning": strings.Replace(green, "TOTAL:", "01 12 2026 09:44:30.835:WARN [launcher]: ChromeHeadless has not captured in 60000 ms, killing.\nTOTAL:", 1),
		"console log":      strings.Replace(green, "TOTAL:", "LOG: 'debug value'\nTOTAL:", 1),
		"rewrite of a non-progress line": strings.Replace(green, "Chrome Headless 158.0.0.0 (Mac OS 10.15.7): Executed 0 of 3",
			"something else\n\x1b[1A\x1b[2KChrome Headless 158.0.0.0 (Mac OS 10.15.7): Executed 0 of 3", 1),
		"other cursor escape": strings.Replace(green, "TOTAL:", "\x1b[2Jcleared\nTOTAL:", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if res := CompressExit([]byte(in), ModeSafe, 0); res.Applied || string(res.Output) != in {
				t.Fatalf("must stay raw: applied=%v reason=%s", res.Applied, res.Reason)
			}
		})
	}
}

func TestNgBuildFoldsLazyChunksAndKeepsTheInitialTable(t *testing.T) {
	in := readNgCorpus(t, "ng_build_pass_clean.txt")
	res := CompressExit(in, ModeSafe, 0)
	if !res.Applied || res.Format != FormatNgBuild {
		t.Fatalf("applied=%v format=%s reason=%s", res.Applied, res.Format, res.Reason)
	}
	out := string(res.Output)
	for _, want := range []string{
		"main-OFK65ARL.js      | main             | 102.03 kB |                26.10 kB\n",
		"| Initial total    | 245.22 kB |                69.92 kB\n",
		"Lazy chunk files: 12 chunks, 3.68 kB raw, 3.68 kB estimated transfer\n",
		"Application bundle generation complete. [1.054 seconds]\n",
		"Output location: /home/dev/demo/dist/demo\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "Building...") || strings.Contains(out, "page7-component") {
		t.Errorf("spinner or lazy rows left in\n%s", out)
	}
}

func TestNgBuildKeepsFewLazyRowsAndDiagnosticsRaw(t *testing.T) {
	in := string(readNgCorpus(t, "ng_build_pass_clean.txt"))
	lines := strings.Split(in, "\n")
	var few []string
	lazy := 0
	for _, l := range lines {
		if strings.Contains(l, "-component ") {
			if lazy++; lazy > 2 {
				continue
			}
		}
		few = append(few, l)
	}
	res := CompressExit([]byte(strings.Join(few, "\n")), ModeSafe, 0)
	if !res.Applied || !strings.Contains(string(res.Output), "page10-component") {
		t.Fatalf("two lazy rows must be kept as printed: applied=%v out=%s", res.Applied, res.Output)
	}
	warn := readNgCorpus(t, "ng_build_budget_warning.txt")
	if res := CompressExit(warn, ModeSafe, 0); res.Applied {
		t.Fatalf("budget warning must stay raw, got %s", res.Output)
	}
}
