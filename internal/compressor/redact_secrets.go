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
	// user:token@ (or token@) in front of the host of a URL; the password may
	// hold an "@".
	reURLCredentials = lazyre.New(`(?i)\b([a-z][a-z0-9+.\-]*://)[^/\s@"']+(?:@[^/\s@"']+)*@`)
	// The same for a database or broker URL, whose password may also hold a
	// "/" (an http URL is left out: "host:8080/users/@me" is a path).
	reDBURLCredentials = lazyre.New(`(?i)\b((?:postgres(?:ql)?|mysql|mariadb|mongodb(?:\+srv)?|rediss?|amqps?|mssql|sqlserver)://)[^\s@"':]+:[^\s"']*@`)
	// A credential in a URL query or fragment: "?access_token=x", "#id_token=x".
	reURLParamSecret = lazyre.New(`(?i)([?&#](?:access_token|id_token|refresh_token|token|sig|signature|api_?key|client_secret|password|x-amz-security-token|x-amz-signature|x-amz-credential)=)[^&#\s"']+`)
	// A JSON Web Token: three base64url parts, the first two opening "eyJ".
	reJWT = lazyre.New(`\beyJ[A-Za-z0-9_\-]{8,}\.eyJ[A-Za-z0-9_\-]{8,}\.[A-Za-z0-9_\-]*`)
	// A JSON string member whose key names a credential.
	reJSONSecret = lazyre.New(`(?i)("([\w\-]*(?:token|secret|passw(?:or)?d|pwd|api_?key)[\w\-]*)"\s*:\s*")(?:[^"\\]|\\.)+(")`)
	// reJSONPagingKey is a key with "token" in it that pages a listing: the
	// reader needs its value to ask for the next page.
	reJSONPagingKey = lazyre.New(`(?i)(page|next|prev|cursor|continuation|sync|count|type|max|usage)`)
	// Vendor tokens with a fixed prefix: GitHub (ghp_, gho_, ghu_, ghs_,
	// ghr_, github_pat_), AWS access key ids, sk- API keys (OpenAI,
	// Anthropic sk-ant-) and Slack xox tokens.
	reVendorToken = lazyre.New(`\b(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{22,}|(?:AKIA|ASIA)[A-Z0-9]{16}|sk-(?:ant-)?[A-Za-z0-9_\-]{20,}|xox[abposr]-[A-Za-z0-9\-]{10,})`)
)

// RedactSecrets replaces GitLab and other vendor tokens (GitHub, AWS, sk-,
// Slack), JSON Web Tokens, PRIVATE-TOKEN and Bearer values, the credentials
// of a URL (its userinfo and its token parameters) and the string value of a
// JSON member named like a credential by [redacted]. It reports whether
// anything changed.
// It is shared by every compressor whose command can print such a value.
func RedactSecrets(text string) (string, bool) {
	out := reDBURLCredentials.ReplaceAllString(text, "${1}"+redactedMark+"@")
	out = reURLCredentials.ReplaceAllString(out, "${1}"+redactedMark+"@")
	out = reURLParamSecret.ReplaceAllString(out, "${1}"+redactedMark)
	out = reJWT.ReplaceAllString(out, redactedMark)
	out = reJSONSecret.ReplaceAllStringFunc(out, redactJSONMember)
	out = reGitLabToken.ReplaceAllString(out, redactedMark)
	out = reVendorToken.ReplaceAllString(out, redactedMark)
	out = reTokenHeader.ReplaceAllString(out, "${1}"+redactedMark)
	out = reBearer.ReplaceAllString(out, "${1}"+redactedMark)
	return out, out != text
}

// redactJSONMember redacts the value of one matched JSON member, unless its
// key pages a listing.
func redactJSONMember(m string) string {
	g := reJSONSecret.FindStringSubmatch(m)
	if reJSONPagingKey.MatchString(g[2]) {
		return m
	}
	return g[1] + redactedMark + g[3]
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
