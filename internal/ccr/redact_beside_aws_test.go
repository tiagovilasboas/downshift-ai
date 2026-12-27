// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

import (
	"strings"
	"testing"
)

const fakeAWSID = "AKIA" + "IOSFODNN7EXAMPLE"

func TestRedact_SecretBesideAWSValues(t *testing.T) {
	for name, in := range map[string]string{
		"docker inspect env": "[PATH=/usr/bin DB_PASSWORD=hunter2 AWS_ACCESS_KEY_ID=" + fakeAWSID + " AWS_SECRET_ACCESS_KEY=abc]",
		"after the values":   "AWS_SESSION_TOKEN=abc API_TOKEN=hunter2",
		"json member":        `{"SecretAccessKey":"abc","password":"hunter2"}`,
		"url credentials":    "AWS_ACCESS_KEY_ID=" + fakeAWSID + " DB=postgres://u:hunter2@db/x",
	} {
		if got := string(redact([]byte(in))); strings.Contains(got, "hunter2") {
			t.Errorf("%s: secret kept: %q", name, got)
		}
	}
}

func TestRedact_AWSValuesAloneKeepTheirLine(t *testing.T) {
	for in, want := range map[string]string{
		"export AWS_SECRET_ACCESS_KEY=abc":                 "export AWS_SECRET_ACCESS_KEY=[REDACTED]",
		"REGION=x AWS_ACCESS_KEY_ID=a AWS_SESSION_TOKEN=b": "REGION=x AWS_ACCESS_KEY_ID=[REDACTED] AWS_SESSION_TOKEN=[REDACTED]",
		`{"SecretAccessKey":"abc","Expiration":"2026"}`:    `{"SecretAccessKey":"[REDACTED]","Expiration":"2026"}`,
	} {
		if got := string(redact([]byte(in))); got != want {
			t.Errorf("redact(%q) = %q, want %q", in, got, want)
		}
	}
}
