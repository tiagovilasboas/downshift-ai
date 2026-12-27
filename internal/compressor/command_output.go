// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// CompressCommandOutput compacts the output of a command whose family the caller
// knows (ls, find, grep). The command names the format, not the text: a plain
// list of names has no shape that tells ls from find. The guards match
// CompressExit: a non-zero exit (outside failureKept), empty, oversized, binary
// or non-UTF-8 input stays raw, but for the binary body of an HTTP fetch, which
// becomes one summary line (http_fetch_binary.go). The text goes through the
// same colour and newline screen.
// Output the family's compressor does not recognise, or where nothing is gained,
// comes back unchanged with Applied false (fail open).
func CompressCommandOutput(input []byte, f Format, exitCode int) Result {
	return CompressCommandOutputHint(input, f, exitCode, CommandHint{})
}

// CommandHint is what the caller knows about the command that the output
// alone does not say. Only the file-read and path:text row formats read it.
type CommandHint struct {
	// Name is the file the command read, already shell-quoted for display in a
	// follow-up command; its extension decides whether the file is source.
	Name string
	// First is the file line number of the first output line (0 means 1).
	First int
	// Tail is true when the output is the end of the file (tail -n N): its line
	// numbers then count from the start of the output.
	Tail bool
	// Roots are the path operands of a grep or rg run. A row is read as
	// path:text only when its path is one of them or lies below one.
	Roots []string
	// Source is the command that printed the text when it is no file on disk
	// (git show REV:PATH), shell-quoted: the full-text note then pipes it
	// instead of naming a file, whose current text may differ.
	Source string
	// KeepJSON leaves a JSON response body as printed: the caller's path has
	// no marker to say that fields were dropped.
	KeepJSON bool
	// HTTPHeaders is true when a curl run prints the response headers (-i, -I).
	HTTPHeaders bool
	// JQ is true when the command was `jq . FILE`: its output is JSON whatever
	// the file's extension.
	JQ bool
}

// failureKept lists the command formats that also read a failed run: their
// rewrite keeps every line it does not know as printed, so a failure line
// (wget's ERROR 404, a refused connection) survives. wget exits non-zero on
// any failed transfer, and its log is still the same shape. ESLint exits 1
// when it reports an error, golangci-lint when it reports an issue: each
// rewrite keeps every problem and leaves the report raw on any line it does
// not know.
var failureKept = map[Format]bool{FormatWgetDownload: true, FormatEslint: true, FormatGolangciLint: true, FormatPrettierCheck: true, FormatPreCommit: true, FormatShellcheck: true,
	// pnpm outdated and pnpm audit exit 1 when they list a package or an advisory.
	FormatPnpmOutdated: true, FormatPnpmAudit: true}

// CompressCommandOutputHint is CompressCommandOutput for the formats that
// need a CommandHint (file_read, grep_rows); the others ignore it.
func CompressCommandOutputHint(input []byte, f Format, exitCode int, h CommandHint) Result {
	res := compressCommandOutput(input, f, exitCode, h)
	if !res.Applied {
		// A run kept raw (a failed transfer, a body that is not UTF-8, an
		// escape byte) still never prints a credential.
		if out, reason, ok := redactRawOutput(input, f, h); ok {
			res.Output, res.Applied, res.ReducedBytes, res.Reason = out, true, len(out), reason
		}
	}
	return res
}

// compressCommandOutput is CompressCommandOutputHint before the redaction of
// a run it keeps raw.
func compressCommandOutput(input []byte, f Format, exitCode int, h CommandHint) Result {
	res := Result{Output: input, Format: f, OriginalBytes: len(input), ReducedBytes: len(input)}
	switch {
	case exitCode > 0 && !failureKept[f]:
		res.Reason = "nonzero_exit_preserved"
		return res
	case len(input) == 0:
		res.Reason = "empty_input"
		return res
	case len(input) > MaxProcessableBytes:
		res.Reason = "input_exceeds_memory_bound"
		return res
	case f == FormatHTTPFetch:
		if out, ok := compressFetchBinary(input, h); ok && len(out) < len(input) {
			res.Output, res.Applied, res.ReducedBytes, res.Reason = out, true, len(out), FetchBinaryReason
			return res
		}
	}
	if bytes.IndexByte(input, 0) != -1 || !utf8.Valid(input) {
		res.Reason = "binary_or_invalid_utf8"
		return res
	}
	text, reason := screenCommandText(input, f)
	if reason != "" {
		res.Reason = reason
		return res
	}
	out, applied, reason := applyCommandFormat(text, f, h)
	res.Reason = reason
	if !applied {
		return res
	}
	res.Output, res.Applied, res.ReducedBytes = out, true, len(out)
	return res
}

// screenCommandText is screenText, except for HTTP responses and JSON payloads:
// JSON marshaled by tools or HTTP bodies need not end in a trailing newline,
// and CRLF whitespace is harmless for JSON parsing. Any escape byte stays raw.
func screenCommandText(input []byte, f Format) ([]byte, string) {
	if f != FormatHTTPFetch && f != FormatJSONPrune {
		return screenText(input)
	}
	if bytes.IndexByte(input, 0x1b) != -1 {
		return nil, "terminal_escape_preserved"
	}
	return input, ""
}

// commandLines splits text that ends in a newline into its lines.
func commandLines(text []byte) []string {
	return strings.Split(string(bytes.TrimSuffix(text, []byte("\n"))), "\n")
}

// applyCommandFormat routes the formats that read a CommandHint and sends the
// rest to applyFormatCompression.
func applyCommandFormat(text []byte, f Format, h CommandHint) ([]byte, bool, string) {
	switch f {
	case FormatGlab:
		return compressGlab(text)
	case FormatAgentDesktop:
		return compressAgentDesktop(text)
	case FormatHTTPFetch:
		return compressHTTPFetch(text, h)
	case FormatWgetDownload:
		return compressWgetDownload(text)
	case FormatFileRead:
		return compressFileRead(text, h)
	case FormatGrepRows:
		return compressGrepRows(text, h)
	case FormatGrepCounts:
		return compressGrepCounts(text)
	case FormatPsList:
		return compressPsList(text)
	case FormatDuSizes:
		return compressDuSizes(text)
	case FormatDfUsage:
		return compressDfUsage(text)
	case FormatBrewOutdated:
		return compressBrewOutdated(text)
	case FormatBunPmLs:
		return compressBunPmLs(text)
	case FormatPrettierCheck:
		return compressPrettierCheck(text)
	case FormatPipList:
		return compressPipList(text)
	case FormatPreCommit:
		return compressPreCommit(text)
	case FormatShellcheck:
		return compressShellcheck(text)
	case FormatPnpmOutdated:
		return compressPnpmOutdated(text)
	case FormatPnpmAudit:
		return compressPnpmAudit(text)
	case FormatBundleInstall:
		return compressBundleInstall(text)
	case FormatEnvList:
		return compressEnvList(text)
	}
	return applyFormatCompression(text, f)
}
