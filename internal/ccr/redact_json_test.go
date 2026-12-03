// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

import (
	"strings"
	"testing"
)

func TestRedact_JSONCredentialMembers(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"oauth response, one line": {
			`{"access_token":"at_112233445566","expires_in":3600,"refresh_token":"rt_998877","scope":"repo"}`,
			`{"access_token":"[REDACTED]","expires_in":3600,"refresh_token":"[REDACTED]","scope":"repo"}`,
		},
		"pretty printed": {
			"{\n  \"client_secret\": \"cs_aabbccdd\",\n  \"name\": \"app\"\n}",
			"{\n  \"client_secret\": \"[REDACTED]\",\n  \"name\": \"app\"\n}",
		},
		"password with an escaped quote": {`{"password":"a\"b9f3c","user":"dev"}`, `{"password":"[REDACTED]","user":"dev"}`},
		"api key and db pwd":             {`{"apiKey":"k_77aa88","db_pwd":"hunter2","host":"db"}`, `{"apiKey":"[REDACTED]","db_pwd":"[REDACTED]","host":"db"}`},
		"upper case key":                 {`{"API_KEY": "k_77aa88"}`, `{"API_KEY": "[REDACTED]"}`},
	} {
		if got := string(Redact([]byte(tc.in))); got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", name, got, tc.want)
		}
	}
}

// A key that pages a listing or counts tokens keeps its value, and so does
// JSON with no credential member.
func TestRedact_JSONKeepsPagingAndPlainMembers(t *testing.T) {
	for _, in := range []string{
		`{"nextPageToken":"CAESBQj","items":[]}`,
		`{"next_token": "abc123", "token_count": "12", "token_type": "Bearer"}`,
		`{"max_tokens": "4096", "usage_tokens": "17"}`,
		`{"keyboard": "us", "name": "monkey", "tokens": 12, "secret": true}`,
		`{"sort_key": 3, "primary_key": null}`,
	} {
		if got := string(Redact([]byte(in))); got != in {
			t.Errorf("changed %s\n   to %s", in, got)
		}
	}
}

func TestRedact_JSONSecretNeverSurvives(t *testing.T) {
	in := `{"data":{"token":"tok_9c1d2e3f4a5b"},"note":"password: none"}`
	got := string(Redact([]byte(in)))
	if strings.Contains(got, "tok_9c1d2e3f4a5b") {
		t.Fatalf("secret survives: %s", got)
	}
}
