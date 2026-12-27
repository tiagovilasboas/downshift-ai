// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

import (
	"strings"
	"testing"
)

const pemBody = "MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7"

// Split so that no scanner takes the fixtures for a real key.
const (
	pemKeyBegin  = "-----BEGIN " + "PRIVATE KEY-----"
	pemKeyEnd    = "-----END " + "PRIVATE KEY-----"
	pemCertBegin = "-----BEGIN CERTIFICATE-----"
	pemCertEnd   = "-----END CERTIFICATE-----"
)

// pemCutShapes are private keys whose block is cut or joined to another one.
var pemCutShapes = map[string]string{
	"no end line":           "before\n" + pemKeyBegin + "\n" + pemBody + "\n" + pemBody,
	"joined to a cert":      pemCertBegin + "\nAAAA\n" + pemCertEnd + pemKeyBegin + "\n" + pemBody + "\n" + pemKeyEnd,
	"joined, cert cut":      pemCertEnd + pemKeyBegin + "\n" + pemBody + "\n" + pemKeyEnd,
	"no begin line":         pemBody + "\n" + pemBody + "\nQw==\n" + pemKeyEnd,
	"no begin line, crlf":   pemBody + "\r\n" + pemBody + "\r\n" + pemKeyEnd + "\r\n",
	"no begin, diff":        "+" + pemBody + "\n-" + pemBody + "\n+" + pemKeyEnd,
	"no begin, cat -n":      "     7\t" + pemBody + "\n     8\t" + pemBody + "\n     9\t" + pemKeyEnd,
	"no begin, grep -n":     "k.pem-7-" + pemBody + "\nk.pem-8-" + pemBody + "\nk.pem:9:" + pemKeyEnd,
	"no begin, compose":     "app-1  | " + pemBody + "\napp-1  | " + pemBody + "\napp-1  | " + pemKeyEnd,
	"no begin, timestamps":  "app | 2026-12-27T10:00:09.99Z " + pemBody + "\napp | 2026-12-27T10:00:10.1Z " + pemKeyEnd,
	"no begin, then a cert": pemBody + "\n" + pemKeyEnd + pemCertBegin + "\nAAAA\n" + pemCertEnd,
	"no begin, body masked": pemBody + "\nASIAIOSFODNN7EXAMPLE\n" + pemKeyEnd,
}

func TestRedact_PEMCutOrJoined(t *testing.T) {
	for name, in := range pemCutShapes {
		t.Run(name, func(t *testing.T) {
			if got := string(redact([]byte(in))); strings.Contains(got, pemBody) {
				t.Errorf("key body kept: %q", got)
			}
		})
	}
}

// Only a private key is withheld without its BEGIN line, and only its body.
func TestRedact_PEMCutKeepsTheRest(t *testing.T) {
	for _, in := range []string{
		pemBody + "\n" + pemCertEnd + "\nafter",
		"AAAA\n-----END PUBLIC KEY-----",
	} {
		if got := string(redact([]byte(in))); got != in {
			t.Errorf("public block changed: %q", got)
		}
	}
	got := string(redact([]byte("two words\n" + pemBody + "\n" + pemKeyEnd + "\nafter")))
	if want := "two words\n" + redactedLine + "\n" + redactedLine + "\nafter"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// Behind a log prefix, only lines with that prefix and one word go.
	got = string(redact([]byte("web | " + pemBody + "\napp | server is up\napp | " + pemBody + "\napp | " + pemKeyEnd)))
	if want := "web | " + pemBody + "\napp | server is up\n" + redactedLine + "\n" + redactedLine; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// A whole key on one line says where it starts: the line above stays.
	got = string(redact([]byte("before\n" + pemKeyBegin + pemBody + pemKeyEnd + "\nafter")))
	if want := "before\n" + redactedLine + "\nafter"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// A certificate joined after a key reads as it did.
	got = string(redact([]byte(pemKeyBegin + "\nAAAA\n" + pemKeyEnd + pemCertBegin + "\n" + pemBody + "\n" + pemCertEnd)))
	if !strings.Contains(got, pemBody) {
		t.Errorf("certificate withheld: %q", got)
	}
}
