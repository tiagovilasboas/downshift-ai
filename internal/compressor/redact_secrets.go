// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "github.com/tiagovilasboas/downshift-ai/internal/lazyre"

// redactedMark replaces a secret in a compacted view.
const redactedMark = "[redacted]"

var (
	// A GitLab token: personal access, deploy, pipeline trigger, runner and
	// the other glXXX- prefixed kinds, followed by 20 or more token characters.
	reGitLabToken = lazyre.New(`\b(?:glpat|gldt|glptt|glrt|glcbt|glimt|glagent|glft|glsoat|gloas)-[A-Za-z0-9_\-]{20,}`)
	// A PRIVATE-TOKEN, JOB-TOKEN or DEPLOY-TOKEN header or assignment.
	reTokenHeader = lazyre.New(`(?i)\b((?:private|job|deploy)-token\s*[:=]\s*)[^\s"']+`)
	// An Authorization bearer value.
	reBearer = lazyre.New(`(?i)\b(bearer\s+)[A-Za-z0-9._~+/=\-]{8,}`)
	// user:token@ (or token@) in front of the host of a URL.
	reURLCredentials = lazyre.New(`(?i)\b([a-z][a-z0-9+.\-]*://)[^/\s@"']+@`)
	// Vendor tokens with a fixed prefix: GitHub (ghp_, gho_, ghu_, ghs_,
	// ghr_, github_pat_), AWS access key ids, sk- API keys (OpenAI,
	// Anthropic sk-ant-) and Slack xox tokens.
	reVendorToken = lazyre.New(`\b(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{22,}|(?:AKIA|ASIA)[A-Z0-9]{16}|sk-(?:ant-)?[A-Za-z0-9_\-]{20,}|xox[abposr]-[A-Za-z0-9\-]{10,})`)
)

// RedactSecrets replaces GitLab and other vendor tokens (GitHub, AWS, sk-,
// Slack), PRIVATE-TOKEN and Bearer values and the credentials of a URL by
// [redacted]. It reports whether anything changed.
// It is shared by every compressor whose command can print such a value.
func RedactSecrets(text string) (string, bool) {
	out := reURLCredentials.ReplaceAllString(text, "${1}"+redactedMark+"@")
	out = reGitLabToken.ReplaceAllString(out, redactedMark)
	out = reVendorToken.ReplaceAllString(out, redactedMark)
	out = reTokenHeader.ReplaceAllString(out, "${1}"+redactedMark)
	out = reBearer.ReplaceAllString(out, "${1}"+redactedMark)
	return out, out != text
}

// IsRedactionReason reports whether a rewrite only redacted secrets: it cut
// nothing, so the wrapper prints it as is, with no marker and whatever its
// length (the raw output would show the secret).
func IsRedactionReason(reason string) bool {
	return reason == HTTPSecretsReason || reason == EnvRedactedReason
}

// redactMinGain is the least a lossy cut that also redacts must save: the
// longest marker the wrapper adds ("[downshift compact: N to M bytes; original
// not kept]", N and M under MaxProcessableBytes) plus one. Under it the view
// and marker could be longer than the raw output, and the wrapper would print
// the raw output, secrets and all: the caller prints the redaction alone.
const redactMinGain = 66
