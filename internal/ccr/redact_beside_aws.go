// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

import "github.com/tiagovilasboas/downshift-ai/internal/lazyre"

// reMaskedAWS is an AWS credential redactAWSStructured already masked. Its name
// alone (AWS_SECRET_ACCESS_KEY=) reads as a secret, so it is left out when the
// rest of the line is checked.
var reMaskedAWS = lazyre.New(`(?i)(?:AWS_\w+|AccessKeyId|SecretAccessKey|SessionToken)["']?\s*[:=]\s*["']?\[REDACTED\]["']?`)

// redactBesideAWS runs the other rules on a line whose AWS values are masked:
// `docker inspect` prints a whole environment on one line, so a password can
// sit next to them. A line with nothing else to hide keeps its masked form.
func redactBesideAWS(line []byte, flags uint32) []byte {
	if red, ok := redactJSONSecrets(line, flags); ok {
		line = red
	}
	rest := reMaskedAWS.ReplaceAll(line, nil)
	if flags&hintSecretMask != 0 && mayBeSecretWithFlags(rest, flags) && reSecret.Match(rest) {
		return []byte(redactedLine)
	}
	return line
}
