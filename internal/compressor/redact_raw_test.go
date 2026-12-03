// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

// A fetch or an env listing the compressor keeps raw (not UTF-8, an escape
// byte, a non-zero exit, a CR) still prints no credential, and nothing else
// of it changes.
func TestRawOutputIsStillRedacted(t *testing.T) {
	const cookie = "sid=4f9a1c77e2b0"
	head := "HTTP/1.1 200 OK\r\nSet-Cookie: " + cookie + "\r\nContent-Type: text/plain\r\n\r\n"
	for _, tc := range []struct {
		name, in string
		f        Format
		exit     int
		secret   string
		reason   string
	}{
		{"latin-1 body", head + "caf\xe9\n", FormatHTTPFetch, 0, cookie, HTTPSecretsReason},
		{"escape in body", head + "\x1b[31mred\x1b[0m\n", FormatHTTPFetch, 0, cookie, HTTPSecretsReason},
		{"binary body, status 500", strings.Replace(head, "200 OK", "500 Oops", 1) + "\x00\x01\x02", FormatHTTPFetch, 0, cookie, HTTPSecretsReason},
		{"exit 28 after headers", head + "partial\n", FormatHTTPFetch, 28, cookie, HTTPSecretsReason},
		{"folded header", "HTTP/1.1 200 OK\r\nSet-Cookie: a=1;\r\n  " + cookie + "\r\n\r\nok\n", FormatHTTPFetch, 0, cookie, HTTPSecretsReason},
		{"env with a CR", "HOME=/home/dev\r\nGITHUB_TOKEN=tok_9c1d2e3f4a5b\r\nLANG=C\r\n", FormatEnvList, 0, "tok_9c1d2e3f4a5b", EnvRedactedReason},
		{"env not UTF-8", "NAME=caf\xe9\nAPI_KEY=k_77aa88bb99cc\n", FormatEnvList, 0, "k_77aa88bb99cc", EnvRedactedReason},
		{"env with an escape", "PS1=\x1b]0;t\x07$ \nDB_PASSWORD=hunter2hunter2\n", FormatEnvList, 0, "hunter2hunter2", EnvRedactedReason},
	} {
		res := CompressCommandOutputHint([]byte(tc.in), tc.f, tc.exit, CommandHint{HTTPHeaders: tc.f == FormatHTTPFetch})
		out := string(res.Output)
		if !res.Applied || res.Reason != tc.reason || strings.Contains(out, tc.secret) || !strings.Contains(out, redactedMark) {
			t.Errorf("%s: applied=%v reason=%q out=%q", tc.name, res.Applied, res.Reason, out)
		}
		if !IsRedactionReason(res.Reason) {
			t.Errorf("%s: reason %q is not a redaction reason", tc.name, res.Reason)
		}
	}
	// Nothing to redact: the run stays as it was.
	clean := "HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n\r\ncaf\xe9\n"
	if res := CompressCommandOutputHint([]byte(clean), FormatHTTPFetch, 0, CommandHint{HTTPHeaders: true}); res.Applied || string(res.Output) != clean {
		t.Errorf("clean raw output changed: %q", res.Output)
	}
	if res := CompressCommandOutputHint([]byte("a\x1b[0m\n"), FormatGrepRows, 0, CommandHint{}); res.Applied {
		t.Error("another format was redacted")
	}
}

func TestRedactSecretsShapes(t *testing.T) {
	for name, tc := range map[string]struct{ in, secret, keep string }{
		"password with @":      {"redis://u:p@ss@cache.internal:6379/0", "p@ss", "redis://[redacted]@cache.internal:6379/0"},
		"db password with /":   {"postgres://app:pa/ss@db.internal/app", "pa/ss", "postgres://[redacted]@db.internal/app"},
		"query token":          {"Location: https://x.test/cb?state=1&access_token=AbCdEf123456&n=2", "AbCdEf123456", "state=1&access_token=[redacted]&n=2"},
		"fragment id_token":    {"https://x.test/cb#id_token=zzzYYYxxx999", "zzzYYYxxx999", "#id_token=[redacted]"},
		"jwt":                  {"t eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dBjftJeZ4CVPmB92K27uhbUJU1p1r_wW1gFWFOEjXk end", "dBjftJeZ4CVP", "t [redacted] end"},
		"json access_token":    {`{"access_token": "at_112233445566", "expires_in": 3600}`, "at_112233445566", `"expires_in": 3600`},
		"json client_secret":   {`{"client_secret":"cs_aabbccdd","name":"app"}`, "cs_aabbccdd", `"name":"app"`},
		"json password escape": {`{"password":"a\"b9f3c","u":1}`, "b9f3c", `"u":1`},
	} {
		got, changed := RedactSecrets(tc.in)
		if !changed || strings.Contains(got, tc.secret) || !strings.Contains(got, tc.keep) {
			t.Errorf("%s: %q", name, got)
		}
	}
	for _, in := range []string{
		`{"nextPageToken":"CAESBQj","items":[]}`,
		`{"next_token": "abc123", "token_count": "12", "token_type": "Bearer"}`,
		"GET https://api.test:8080/users/@me",
		"https://x.test/list?page=2&sort=key",
	} {
		if got, changed := RedactSecrets(in); changed {
			t.Errorf("over-redacted %q to %q", in, got)
		}
	}
}

func TestEnvSecretNames(t *testing.T) {
	in := strings.Join([]string{
		"MYSQL_PWD=p1p1p1p1", "DB_PASS=p2p2p2p2", "GH_PAT=p3p3p3p3", "ENCRYPTION_KEY_B64=p4p4p4p4",
		"CONNECTION_STRING=Server=db;User Id=app;Password=p5p5p5p5;", "SENTRY_DSN=p6p6p6p6",
		"TLS_KEY=-----BEGIN PRIVATE KEY-----", "MIIEvQIBADANBgkqhkiG9w0BAQEFAASC", "p7p7p7p7p7p7p7p7p7p7p7p7p7p7p7==", "-----END PRIVATE KEY-----",
		"PWD=/home/dev/app", "OLDPWD=/home/dev", "GIT_AUTHOR_NAME=Dev", "XDG_SESSION_TYPE=wayland",
		"SESSION_MANAGER=local/host:@/tmp/.ICE-unix/1", "TOKENIZERS_PARALLELISM=false", "KEYBOARD_LAYOUT=us",
		"GOOGLE_APPLICATION_CREDENTIALS=/home/dev/.config/gcloud/key.json", "XAUTHORITY=/run/user/1000/xauth",
		"AWS_CREDENTIALS=inline-p8p8p8p8", "PASSENGER_ROOT=/opt/passenger", "PATTERN=a*",
	}, "\n") + "\n"
	out, ok, _ := compressEnvList([]byte(in))
	if !ok {
		t.Fatal("not rewritten")
	}
	got := string(out)
	for _, secret := range []string{"p1p1", "p2p2", "p3p3", "p4p4", "p5p5", "p6p6", "p7p7", "MIIEvQ", "END PRIVATE KEY", "p8p8"} {
		if strings.Contains(got, secret) {
			t.Errorf("secret %q survives:\n%s", secret, got)
		}
	}
	for _, kept := range []string{
		"PWD=/home/dev/app\n", "OLDPWD=/home/dev\n", "GIT_AUTHOR_NAME=Dev\n", "XDG_SESSION_TYPE=wayland\n",
		"SESSION_MANAGER=local/host:@/tmp/.ICE-unix/1\n", "TOKENIZERS_PARALLELISM=false\n", "KEYBOARD_LAYOUT=us\n",
		"GOOGLE_APPLICATION_CREDENTIALS=/home/dev/.config/gcloud/key.json\n", "XAUTHORITY=/run/user/1000/xauth\n",
		"PASSENGER_ROOT=/opt/passenger\n", "PATTERN=a*\n", "CONNECTION_STRING=[redacted]\n",
	} {
		if !strings.Contains(got, kept) {
			t.Errorf("lacks %q:\n%s", kept, got)
		}
	}
}

// A listing whose cut would save too little falls back to redaction alone:
// the secret is gone on that path too.
func TestEnvSmallGainStillRedacts(t *testing.T) {
	in := "HOME=/home/dev\nAWS_SECRET_ACCESS_KEY=abcd1234abcd1234abcd\nNOTE=" + strings.Repeat("n", envValueMax+10) + "\n"
	out, ok, reason := compressEnvList([]byte(in))
	if !ok || strings.Contains(string(out), "abcd1234") || !strings.Contains(string(out), "AWS_SECRET_ACCESS_KEY=[redacted]\n") {
		t.Fatalf("ok=%v reason=%q out=%q", ok, reason, out)
	}
}
