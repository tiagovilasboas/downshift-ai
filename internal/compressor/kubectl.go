// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
)

// kubectl logs compressor: repeated entries are deduplicated. kubectl get
// pods lives in kubectl_pods.go.

// compressKubectlLogs deduplicates repeated log lines.
// If the same line appears multiple times consecutively, show it once with a count.
func compressKubectlLogs(input []byte) ([]byte, bool, string) {
	lines := bytes.Split(input, []byte("\n"))
	if len(lines) < 5 {
		// Not worth compacting small outputs
		return input, false, "kubectl_logs_too_short"
	}

	var out bytes.Buffer
	var lastLine []byte
	repeatCount := 0
	totalLines := 0
	compactedLines := 0

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		totalLines++

		if bytes.Equal(line, lastLine) {
			repeatCount++
			continue
		}

		// Flush previous repeated line
		if repeatCount > 0 {
			out.Write(lastLine)
			if repeatCount > 1 {
				out.WriteString(" (×")
				out.WriteString(itoa(repeatCount))
				out.WriteString(")")
				compactedLines += repeatCount - 1
			}
			out.WriteString("\n")
		}

		lastLine = line
		repeatCount = 1
	}

	// Flush last line
	if repeatCount > 0 {
		out.Write(lastLine)
		if repeatCount > 1 {
			out.WriteString(" (×")
			out.WriteString(itoa(repeatCount))
			out.WriteString(")")
			compactedLines += repeatCount - 1
		}
		out.WriteString("\n")
	}

	// Only compact if we actually deduplicated something
	if compactedLines < 3 {
		return input, false, "kubectl_logs_no_duplicates"
	}

	return out.Bytes(), true, "kubectl_logs_deduplicated"
}

// itoa is a simple int to string conversion without importing strconv
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
