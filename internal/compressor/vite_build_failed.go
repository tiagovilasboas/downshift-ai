// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// A failed vite build prints the bundler's diagnostic (the error, the file,
// a code frame) and then the JavaScript stack of the bundler itself: frames
// in node_modules (rollup, rolldown, vite) that say nothing about the
// project. Vite 8 (rolldown) also closes the stack with the error object's
// getters ("{ errors: [Getter/Setter] }").
var (
	reViteFrame        = lazyre.New(`^\s+at \S`)
	reViteErrorGetter  = lazyre.New(`^  \w+: \[Getter(?:/Setter)?\]$`)
	viteBuildFailedTag = "error during build:"
)

// compactFailedViteBuild drops the progress lines and the bundler's own stack
// frames (those in node_modules) of a failed vite build, leaving one line that
// counts them where they were. The diagnostic, frames in project code and
// every line it does not know stay byte for byte.
func compactFailedViteBuild(text string) (string, string) {
	body := string(dropScriptBanner([]byte(text)))
	lines := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	if len(lines) == 0 || !reViteBuildHeader.MatchString(lines[0]) {
		return "", "vite_build_failed_unrecognized_transcript"
	}
	failed := false
	for _, l := range lines {
		if l == viteBuildFailedTag {
			failed = true
			break
		}
	}
	if !failed {
		return "", "vite_build_failed_no_build_error"
	}

	var out []string
	dropped, marker := 0, -1
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		switch {
		case viteProgress[l]:
			continue
		case reViteFrame.MatchString(l) && strings.Contains(l, "/node_modules/"):
			if marker < 0 {
				marker = len(out)
				out = append(out, "")
			}
			dropped++
			if strings.HasSuffix(l, " {") {
				end := i + 1
				for end < len(lines) && reViteErrorGetter.MatchString(lines[end]) {
					end++
				}
				if end == i+1 || end >= len(lines) || lines[end] != "}" {
					return "", "vite_build_failed_unrecognized_error_object"
				}
				i = end
			}
		default:
			out = append(out, l)
		}
	}
	if dropped == 0 {
		return "", "vite_build_failed_no_bundler_frames"
	}
	noun := "frames"
	if dropped == 1 {
		noun = "frame"
	}
	out[marker] = fmt.Sprintf("    … %d node_modules stack %s dropped", dropped, noun)
	return strings.Join(out, "\n") + "\n", ""
}
