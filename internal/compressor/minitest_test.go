// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

const minitestGreen = "Run options: --seed 31415\n\n# Running:\n\n..........S.........\n\n" +
	"Finished in 0.034512s, 579.5086 runs/s, 1159.0172 assertions/s.\n\n" +
	"20 runs, 40 assertions, 0 failures, 0 errors, 1 skips\n\n" +
	"You have skipped tests. Run with --verbose for details.\n"

func TestCompressMinitestFoldsGreenRun(t *testing.T) {
	for name, in := range map[string]string{
		"rake test":  minitestGreen,
		"rails test": "Running 20 tests in a single process (parallelization threshold is 50)\n" + minitestGreen,
		"crlf":       "Run options: --seed 1\r\n\r\n# Running:\r\n\r\n..\r\n\r\nFinished in 0.1s, 20.0 runs/s, 20.0 assertions/s.\r\n\r\n2 runs, 2 assertions, 0 failures, 0 errors, 0 skips\r\n",
	} {
		t.Run(name, func(t *testing.T) {
			if f, _ := detectFormat([]byte(in)); f != FormatMinitest {
				t.Fatalf("detected %q, want minitest", f)
			}
			out, applied, _ := compressMinitest([]byte(in))
			if !applied || len(out) >= len(in) {
				t.Fatalf("want a shorter summary, got applied=%v %q", applied, out)
			}
		})
	}
	out, _, _ := compressMinitest([]byte(minitestGreen))
	if want := "PASS minitest: 20 runs, 40 assertions, 0 failures, 0 errors, 1 skips (0.034512s)\n"; string(out) != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestCompressMinitestKeepsEverythingElseRaw(t *testing.T) {
	tail := "\nFinished in 0.1s, 10.0 runs/s, 10.0 assertions/s.\n\n"
	for name, in := range map[string]string{
		"failure": "# Running:\n\n.F\n\n  1) Failure:\nFooTest#test_bar [test/foo_test.rb:5]:\nExpected: 1\n  Actual: 2\n" +
			tail + "2 runs, 2 assertions, 1 failures, 0 errors, 0 skips\n",
		"error": "# Running:\n\nE\n\n  1) Error:\nFooTest#test_bar:\nNameError: boom\n" +
			tail + "1 runs, 0 assertions, 0 failures, 1 errors, 0 skips\n",
		"warning": "# Running:\n\n/app/foo.rb:3: warning: method redefined\n.\n" +
			tail + "1 runs, 1 assertions, 0 failures, 0 errors, 0 skips\n",
		"two suites": "# Running:\n\n.\n" + tail + "1 runs, 1 assertions, 0 failures, 0 errors, 0 skips\n" +
			"# Running:\n\n.\n" + tail + "1 runs, 1 assertions, 0 failures, 0 errors, 0 skips\n",
	} {
		t.Run(name, func(t *testing.T) {
			out, applied, _ := compressMinitest([]byte(in))
			if applied || string(out) != in {
				t.Fatalf("must stay raw: applied=%v out=%q", applied, out)
			}
		})
	}
}
