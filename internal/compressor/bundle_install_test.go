// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const bundleInstallRun = "Fetching gem metadata from https://rubygems.org/.........\n" +
	"Resolving dependencies...\n" +
	"Fetching rake 13.4.2\nInstalling rake 13.4.2\n" +
	"Using bundler 2.5.6\n" +
	"Fetching nokogiri 1.16.0 (arm64-darwin)\nInstalling nokogiri 1.16.0 (arm64-darwin)\n" +
	"Fetching bcrypt 3.1.20\nInstalling bcrypt 3.1.20 with native extensions\n" +
	"Using rails 7.1.3 from https://github.com/rails/rails.git (at main@abc1234)\n" +
	"Post-install message from rubyzip:\nRubyZip 3.0 is coming!\n" +
	"Bundle complete! 3 Gemfile dependencies, 5 gems now installed.\n" +
	"Use `bundle info [gemname]` to see where a bundled gem is installed.\n"

func TestBundleInstallCountsGemRowsAndKeepsTheRest(t *testing.T) {
	r := CompressCommandOutput([]byte(bundleInstallRun), FormatBundleInstall, 0)
	if !r.Applied {
		t.Fatalf("not compacted: %s", r.Reason)
	}
	want := "Installing bcrypt 3.1.20 with native extensions\n" +
		"Using rails 7.1.3 from https://github.com/rails/rails.git (at main@abc1234)\n" +
		"Post-install message from rubyzip:\nRubyZip 3.0 is coming!\n" +
		"Bundle complete! 3 Gemfile dependencies, 5 gems now installed.\n" +
		"bundle: 2 installed, 1 already present\n"
	if string(r.Output) != want {
		t.Errorf("got:\n%s\nwant:\n%s", r.Output, want)
	}
}

func TestBundleInstallFailedOrRowlessStaysRaw(t *testing.T) {
	failed := "Fetching gem metadata from https://rubygems.org/...\n\n\nResolving dependencies...\n" +
		"i18n-1.15.2 requires ruby version >= 3.1, which is incompatible with the current\nversion, ruby 2.6.10p210\n"
	if r := CompressCommandOutput([]byte(failed), FormatBundleInstall, 0); r.Applied {
		t.Errorf("rowless output compacted: %q", r.Output)
	}
	if r := CompressCommandOutput([]byte(bundleInstallRun), FormatBundleInstall, 5); r.Applied || !strings.Contains(string(r.Output), "Installing rake") {
		t.Errorf("failed run compacted: %q", r.Output)
	}
}
