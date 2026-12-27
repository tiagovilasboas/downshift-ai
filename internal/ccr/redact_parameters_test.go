// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

import (
	"strings"
	"testing"
)

// A "Parameters" block is not only AWS SSM's: CloudFormation, OpenAPI and plain
// configs use the key too. Every other secret rule still applies inside it.
func TestRedactKeepsEveryRuleInsideAParametersBlock(t *testing.T) {
	const leak = "s3cr3tleak0123456789"
	for name, line := range map[string]string{
		"json password":  `    "password": "` + leak + `",`,
		"json token":     `    "api_token": "` + leak + `",`,
		"auth header":    `    "Header": "Authorization: Bearer ` + leak + `",`,
		"assignment":     `    "UserData": "export DB_PASSWORD=` + leak + `",`,
		"sts credential": `    "SecretAccessKey": "` + leak + `",`,
		"ssm value":      `    "Value": "` + leak + `",`,
	} {
		t.Run(name, func(t *testing.T) {
			in := "{\n  \"Parameters\": {\n" + line + "\n    \"Region\": \"us-east-1\"\n  }\n}\nafter\n"
			got := string(Redact([]byte(in)))
			if strings.Contains(got, leak) {
				t.Errorf("leaked: %s", got)
			}
			for _, keep := range []string{"us-east-1", "after"} {
				if !strings.Contains(got, keep) {
					t.Errorf("lost %q: %s", keep, got)
				}
			}
		})
	}
	// A block that never closes must not switch the rules off either.
	if got := string(Redact([]byte("\"Parameters\": [\nx\nDB_PASSWORD=" + leak + "\n"))); strings.Contains(got, leak) {
		t.Errorf("unclosed block leaked: %s", got)
	}
}
