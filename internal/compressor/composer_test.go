// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

const composerInstallRun = `Installing dependencies from lock file (including require-dev)
Verifying lock file contents can be installed on current platform.
Package operations: 2 installs, 1 update, 1 removal
  - Downloading psr/log (3.0.0)
  - Upgrading monolog/monolog (2.9.1 => 3.5.0)
  - Removing symfony/polyfill-php72 (v1.28.0)
  0/2 [>---------------------------]   0%
  2/2 [============================] 100%
  - Installing psr/log (3.0.0): Extracting archive
  - Installing acme/tool (dev-main abc1234): Cloning abc1234 from cache
Package swiftmailer/swiftmailer is abandoned, you should avoid using it. Use symfony/mailer instead.
Generating optimized autoload files
> post-autoload-dump: Illuminate\Foundation\ComposerScripts::postAutoloadDump
3 packages you are using are looking for funding.
Use the ` + "`composer fund`" + ` command to find out more!
`

func TestComposerInstallDropsPackageRowsAndKeepsTheRest(t *testing.T) {
	r := CompressExit([]byte(composerInstallRun), ModeSafe, 0)
	if !r.Applied || r.Format != FormatComposer {
		t.Fatalf("not compacted as composer: %s %s", r.Format, r.Reason)
	}
	want := `Installing dependencies from lock file (including require-dev)
Package operations: 2 installs, 1 update, 1 removal
  - Upgrading monolog/monolog (2.9.1 => 3.5.0)
  - Removing symfony/polyfill-php72 (v1.28.0)
  - Installing acme/tool (dev-main abc1234): Cloning abc1234 from cache
Package swiftmailer/swiftmailer is abandoned, you should avoid using it. Use symfony/mailer instead.
> post-autoload-dump: Illuminate\Foundation\ComposerScripts::postAutoloadDump
composer: 1 downloaded, 1 installed
`
	if string(r.Output) != want {
		t.Errorf("got:\n%s\nwant:\n%s", r.Output, want)
	}
}

func TestComposerFailedInstallStaysRaw(t *testing.T) {
	failed := "Installing dependencies from lock file (including require-dev)\n" +
		"Your lock file does not contain a compatible set of packages. Please run composer update.\n\n" +
		"  Problem 1\n    - psr/log is locked to version 3.0.0 and an update of this package was not requested.\n"
	if r := CompressExit([]byte(failed), ModeSafe, 2); r.Applied {
		t.Errorf("failed run compacted: %q", r.Output)
	}
}
