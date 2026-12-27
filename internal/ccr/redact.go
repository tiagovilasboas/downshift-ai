// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

import (
	"bytes"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// RedactedMark is the placeholder used when redacting secret values in place.
const RedactedMark = "[REDACTED]"

const redactedLine = "[downshift ccr: line withheld, it looked like a secret]"

// reSecret flags a line that looks like it carries a credential: auth
// headers, cookies, credentials in a URL, JWTs, well-known key prefixes and
// assignments to secret/token/pass/auth/key names.
var reSecret = lazyre.New(`(?i)(\bsecrets?\s*[=:]|_secret\s*[=:]|\btokens?\s*[=:]|_token\s*[=:]|password\s*[=:]|passwd\s*[=:]|\bapi[_-]?keys?\s*[=:]|\bprivate[_-]?keys?\s*[=:]|\baccess[_-]?keys?\s*[=:]|\baccess[_-]?key_?id\s*[=:]|aws_secret\w*\s*[=:]|bearer |\bauthorization\s*:|cookie\s*[=:]|PRIVATE KEY|://[^/\s:@]+:[^@\s]+@|\beyJ[\w-]{10,}\.|\bgh[pousr]_[A-Za-z0-9]|\bsk-[A-Za-z0-9]|\b(?:AKIA|ASIA)[0-9A-Z]{16}|[_.-]pass(wd|word)?\s*[=:]|\bpass(wd|word)?\s*=|_auth\s*[=:])`)

// rePEMBegin and rePEMEnd bound a PEM block; every line between them, the
// base64 body included, is withheld.
var (
	rePEMBegin = lazyre.New(`-----BEGIN [A-Z0-9 ]+-----`)
	rePEMEnd   = lazyre.New(`-----END [A-Z0-9 ]+-----`)
)

// AWS STS regexes.
var (
	reSTSJSON            = lazyre.New(`(?i)("(?:AccessKeyId|SecretAccessKey|SessionToken)"\s*:\s*)"(?:[^"\\]|\\.)*"`)
	reSTSCLIKeyValue     = lazyre.New(`(?i)\b((?:AccessKeyId|SecretAccessKey|SessionToken)\s*[:=]\s*)(?:"[^"\r\n]*"|'[^'\r\n]*'|[^\s\r\n]+)`)
	reSTSTable           = lazyre.New(`(?i)(\|\s*(?:AccessKeyId|SecretAccessKey|SessionToken)\s*\|\s*)[^|\r\n]+?(\s*\|)`)
	reSTSCredentialsText = lazyre.New(`(?i)^(CREDENTIALS\s+)(\S+)(\s+\S+\s+)(\S+)(\s+)(\S+)(.*)$`)
	reASIAKey            = lazyre.New(`\bASIA[0-9A-Z]{16}\b`)
)

// AWS SSM parameter regexes.
var (
	reSSMBlockBegin     = lazyre.New(`(?i)"Parameters?"\s*:\s*[{\[]`)
	reSSMJSONValue      = lazyre.New(`(?i)("Value"\s*:\s*)"(?:[^"\\]|\\.)*"`)
	reSSMTableValue     = lazyre.New(`(?i)(\|\s*Value\s*\|\s*)[^|\r\n]+?(\s*\|)`)
	reSSMTableSecure    = lazyre.New(`(?i)(\|\s*Secure(?:String)?\s*\|\s*)[^|\r\n]+?(\s*\|)`)
	reSSMTextParameters = lazyre.New(`(?i)^(PARAMETERS\s+.*?)(SecureString|String|StringList)(\s+\S+\s+)(\S+.*)$`)
	reSSMTextSingle     = lazyre.New(`(?i)^(arn:aws:ssm:.*?)(SecureString|String|StringList)(\s+\S+\s+)(\S+.*)$`)
)

// AWS environment-like output regexes.
var (
	reAWSEnvQuotedDouble = lazyre.New(`(?i)\b(export\s+)?(AWS_SESSION_TOKEN|AWS_SECRET_ACCESS_KEY|AWS_SECURITY_TOKEN|AWS_ACCESS_KEY_ID)\s*=\s*"[^"\r\n]*"`)
	reAWSEnvQuotedSingle = lazyre.New(`(?i)\b(export\s+)?(AWS_SESSION_TOKEN|AWS_SECRET_ACCESS_KEY|AWS_SECURITY_TOKEN|AWS_ACCESS_KEY_ID)\s*=\s*'[^'\r\n]*'`)
	reAWSEnvUnquoted     = lazyre.New(`(?i)\b(export\s+)?(AWS_SESSION_TOKEN|AWS_SECRET_ACCESS_KEY|AWS_SECURITY_TOKEN|AWS_ACCESS_KEY_ID)\s*=\s*[^\s\r\n]+`)
)

// Redact withholds whole lines that look like credentials or PEM blocks,
// and redacts AWS STS credentials, AWS SSM parameter values, and AWS
// environment variables in-place to [REDACTED].
func Redact(raw []byte) []byte {
	return redact(raw)
}

// redact withholds every line that looks like a secret and every line of a PEM
// block, from its BEGIN line through its END line; of a private key whose BEGIN
// line is missing, the body lines above its END (redact_pem.go). Specific structured credentials
// (AWS STS, AWS SSM parameters, and AWS environment-like outputs) are sanitized
// in-place to [REDACTED] preserving surrounding syntax and non-secret fields.
func redact(raw []byte) []byte {
	if len(raw) == 0 {
		return raw
	}
	lines := bytes.Split(raw, []byte("\n"))
	var orig [][]byte // raw's lines, split again only for withholdCutKey
	inPEM := false
	inSSMBlock := false
	ssmBraceDepth := 0

	for i, l := range lines {
		flags := scanLineHints(l)
		if !inPEM && flags&hintPEMEnd != 0 && endsCutKey(l) {
			orig = withholdCutKey(lines, orig, raw, i)
		}
		if !inPEM && flags&hintPEMBegin != 0 && rePEMBegin.Match(l) {
			inPEM = true
		}
		if inPEM {
			if flags&hintPEMEnd != 0 && rePEMEnd.Match(l) {
				inPEM = pemKeyReopens(l)
			}
			lines[i] = []byte(redactedLine)
			continue
		}

		if !inSSMBlock && flags&hintQuote != 0 && flags&hintParam != 0 && reSSMBlockBegin.Match(l) {
			inSSMBlock = true
		}

		current := l
		if inSSMBlock {
			ssmBraceDepth += bytes.Count(current, []byte("{")) + bytes.Count(current, []byte("[")) -
				bytes.Count(current, []byte("}")) - bytes.Count(current, []byte("]"))
			if flags&hintQuote != 0 && flags&hintValue != 0 && reSSMJSONValue.Match(current) {
				current = reSSMJSONValue.ReplaceAll(current, []byte(`${1}"`+RedactedMark+`"`))
			}
			if ssmBraceDepth <= 0 && (bytes.Contains(current, []byte("}")) || bytes.Contains(current, []byte("]"))) {
				inSSMBlock = false
				ssmBraceDepth = 0
			}
			// The block only adds the Value rule: "Parameters" is a common key,
			// so every other rule below still runs on its lines.
			lines[i] = current
		}

		lineModified := false
		if flags&hintAWSMask != 0 {
			current, lineModified = redactAWSStructured(current, flags)
			if lineModified {
				lines[i] = redactBesideAWS(current, flags)
				continue
			}
		}

		// A JSON credential member is redacted in place first: what is left
		// of the line is withheld only if it still looks like a secret.
		if red, ok := redactJSONSecrets(current, flags); ok {
			current, lines[i] = red, red
		}

		if flags&hintSecretMask != 0 && mayBeSecretWithFlags(current, flags) && reSecret.Match(current) {
			lines[i] = []byte(redactedLine)
		}
	}

	return bytes.Join(lines, []byte("\n"))
}

func redactAWSStructured(current []byte, flags uint32) ([]byte, bool) {
	lineModified := false
	hasPipe := flags&hintPipe != 0
	if hasPipe && flags&hintValue != 0 && reSSMTableValue.Match(current) {
		current = reSSMTableValue.ReplaceAll(current, []byte(`${1}`+RedactedMark+`${2}`))
		lineModified = true
	} else if hasPipe && flags&hintSecure != 0 && reSSMTableSecure.Match(current) {
		current = reSSMTableSecure.ReplaceAll(current, []byte(`${1}`+RedactedMark+`${2}`))
		lineModified = true
	} else if flags&hintParam != 0 && reSSMTextParameters.Match(current) {
		current = reSSMTextParameters.ReplaceAll(current, []byte(`${1}${2}${3}`+RedactedMark))
		lineModified = true
	} else if flags&hintArnSSM != 0 && reSSMTextSingle.Match(current) {
		current = reSSMTextSingle.ReplaceAll(current, []byte(`${1}${2}${3}`+RedactedMark))
		lineModified = true
	}

	// The STS order matters: each replacement reads the previous one's output
	// (a CREDENTIALS row holding "SessionToken: v" redacts differently).
	if flags&hintSTSKey != 0 && flags&hintQuote != 0 && reSTSJSON.Match(current) {
		current = reSTSJSON.ReplaceAll(current, []byte(`${1}"`+RedactedMark+`"`))
		lineModified = true
	}
	if flags&hintCreds != 0 && reSTSCredentialsText.Match(current) {
		current = reSTSCredentialsText.ReplaceAll(current, []byte(`${1}`+RedactedMark+`${3}`+RedactedMark+`${5}`+RedactedMark+`${7}`))
		lineModified = true
	}
	if flags&hintSTSKey != 0 {
		if hasPipe && reSTSTable.Match(current) {
			current = reSTSTable.ReplaceAll(current, []byte(`${1}`+RedactedMark+`${2}`))
			lineModified = true
		}
		if reSTSCLIKeyValue.Match(current) {
			current = reSTSCLIKeyValue.ReplaceAll(current, []byte(`${1}`+RedactedMark))
			lineModified = true
		}
	}

	if flags&hintAWS != 0 {
		if reAWSEnvQuotedDouble.Match(current) {
			current = reAWSEnvQuotedDouble.ReplaceAll(current, []byte(`${1}${2}="`+RedactedMark+`"`))
			lineModified = true
		} else if reAWSEnvQuotedSingle.Match(current) {
			current = reAWSEnvQuotedSingle.ReplaceAll(current, []byte(`${1}${2}='`+RedactedMark+`'`))
			lineModified = true
		} else if reAWSEnvUnquoted.Match(current) {
			current = reAWSEnvUnquoted.ReplaceAll(current, []byte(`${1}${2}=`+RedactedMark))
			lineModified = true
		}
	}

	if flags&hintASIA != 0 && reASIAKey.Match(current) {
		current = reASIAKey.ReplaceAll(current, []byte(RedactedMark))
		lineModified = true
	}
	return current, lineModified
}
