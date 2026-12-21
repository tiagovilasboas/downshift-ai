// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func buildAtlassianJiraFixture() string {
	issues := make([]map[string]any, 4)
	for i := range issues {
		issues[i] = map[string]any{
			"id":     fmt.Sprintf("1000%d", i),
			"key":    fmt.Sprintf("ENG-%d", 100+i),
			"self":   fmt.Sprintf("https://acme.atlassian.net/rest/api/3/issue/1000%d", i),
			"expand": "renderedFields,names,schema,operations,editmeta,changelog,versionedRepresentations",
			"fields": map[string]any{
				"summary":     fmt.Sprintf("Fix webhook retry %d", i),
				"status":      map[string]any{"name": "In Progress", "statusCategory": map[string]any{"key": "indeterminate"}},
				"description": "",
				"labels":      []any{},
				"resolution":  nil,
				"customfield": map[string]any{},
				"project":     map[string]any{"id": "100", "key": "ENG", "name": "Engineering", "avatarUrls": map[string]any{"48x48": "https://acme.atlassian.net/avatar/48.png", "24x24": "https://acme.atlassian.net/avatar/24.png"}},
			},
		}
	}
	b, _ := json.Marshal(map[string]any{"issues": issues, "total": 4})
	return string(b)
}

func buildGitHubIssuesFixture() string {
	items := make([]map[string]any, 3)
	for i := range items {
		items[i] = map[string]any{
			"id":             500 + i,
			"node_id":        fmt.Sprintf("I_kwDOAbc%03d", i),
			"gravatar_id":    "",
			"avatar_url":     "https://avatars.githubusercontent.com/u/1?v=4",
			"html_url":       fmt.Sprintf("https://github.com/org/repo/issues/%d", i+1), // <= 80 chars, kept
			"url":            fmt.Sprintf("https://api.github.com/repos/org/very-long-organization-name/very-long-repository-name-here/issues/%d/extra", i+1),
			"followers_url":  "https://api.github.com/users/dev/followers",
			"following_url":  "https://api.github.com/users/dev/following{/other_user}",
			"labels_url":     fmt.Sprintf("https://api.github.com/repos/org/repo/issues/%d/labels{/name}", i+1),
			"_links":         map[string]any{"self": map[string]any{"href": "https://api.github.com/x"}},
			"title":          fmt.Sprintf("Bug %d: race on close", i+1),
			"status":         "open",
			"milestone":      nil,
			"assignees":      []any{},
			"repository_org": "acme-platform",
		}
	}
	b, _ := json.Marshal(items)
	return string(b)
}

func buildGrafanaDashboardsFixture() string {
	rows := make([]map[string]any, 4)
	for i := range rows {
		rows[i] = map[string]any{
			"id":          i + 1,
			"uid":         fmt.Sprintf("dash-%03d", i),
			"title":       fmt.Sprintf("Payments Latency %d", i),
			"type":        "dash-db",
			"url":         fmt.Sprintf("/d/dash-%03d", i), // short <= 100 chars, kept
			"folder_url":  fmt.Sprintf("https://grafana.internal.example.com/dashboards/f/folder-payments-team-observability-prod/sub-%d?orgId=1", i),
			"folderTitle": "Payments Observability",
			"orgName":     "Production",
			"tags":        []any{},
			"meta":        map[string]any{},
			"isStarred":   false,
			"description": nil,
		}
	}
	b, _ := json.Marshal(map[string]any{"dashboards": rows})
	return string(b)
}

func buildChromeNetworkFixture() string {
	reqs := make([]map[string]any, 4)
	for i := range reqs {
		reqs[i] = map[string]any{
			"id":           fmt.Sprintf("req-%d", i),
			"status":       200,
			"type":         "xhr",
			"url":          fmt.Sprintf("https://app.example.com/api/v2/checkout/orders/%d/confirm?include=items,discounts,taxes,shipping,metadata", i),
			"html_url":     fmt.Sprintf("https://trace.example.com/sessions/session-abcdef-123456-789012/requests/request-detail-view-%d", i),
			"error":        nil,
			"timings":      map[string]any{},
			"redirects":    []any{},
			"resourceType": "Fetch",
			"protocol":     "h2",
			"initiator":    map[string]any{"type": "script", "stack": "app.bundle.js"},
		}
	}
	b, _ := json.Marshal(map[string]any{
		"content": []map[string]any{{"type": "text", "text": func() string { s, _ := json.Marshal(reqs); return string(s) }()}},
	})
	return string(b)
}

func TestPruneMCP_GenericPayloads(t *testing.T) {
	cases := []struct {
		name     string
		toolName string
		input    string
		preserve []string
		absent   []string
	}{
		{
			name:     "atlassian jira search",
			toolName: "mcp__atlassian__jira_search",
			input:    buildAtlassianJiraFixture(),
			preserve: []string{"10000", "ENG-100", "ENG-103", "Fix webhook retry 0", "In Progress", "Engineering"},
			absent:   []string{"avatarUrls", `"expand":`, `"self":`, `"description":""`, `"labels":[]`},
		},
		{
			name:     "github list issues",
			toolName: "mcp__github__list_issues",
			input:    buildGitHubIssuesFixture(),
			preserve: []string{"Bug 1: race on close", "Bug 3: race on close", "https://github.com/org/repo/issues/1", "acme-platform"},
			absent:   []string{"node_id", "gravatar_id", "avatar_url", "followers_url", "labels_url", "_links", "very-long-organization-name"},
		},
		{
			name:     "grafana search dashboards",
			toolName: "mcp__grafana__search_dashboards",
			input:    buildGrafanaDashboardsFixture(),
			preserve: []string{"dash-000", "dash-003", "Payments Latency 0", "/d/dash-000", "Payments Observability"},
			absent:   []string{"folder-payments-team-observability-prod", `"tags":[]`, `"meta":{}`},
		},
		{
			name:     "chrome devtools network envelope",
			toolName: "mcp__chrome-devtools__list_network_requests",
			input:    buildChromeNetworkFixture(),
			preserve: []string{"req-0", "req-3", `"status":200`, `"error":null`, "Fetch", "h2"},
			absent:   []string{"include=items,discounts", "request-detail-view", `"timings":{}`},
		},
		{
			name:     "generic markdown with reKeepLine and protected empty fields",
			toolName: "mcp__confluence__get_page",
			input: strings.Join([]string{
				"# Runbook: Payment Gateway",
				"- **status**: \"\"",
				"- **error**: null",
				"- **Assignee**: None",
				"- **Reviewer**: N/A",
				"- **Permalink**: https://confluence.internal.example.com/display/PAY/Gateway+Runbook+Very+Long+Page+Title",
				"- **Web_url**: https://confluence.internal.example.com/pages/viewpage.action?pageId=12345678901234567890",
				"- See [Architecture Spec](https://confluence.internal.example.com/spaces/ENG/pages/998877665544/Architecture+Spec+Detailed+Notes)",
				"",
				"",
				"",
				"WARNING: retry queue depth exceeded 500",
				"error: upstream timeout on /v1/charge",
				"- **Metadata**: {}",
				"- **Tags**: []",
				"- **Share_url**: https://confluence.internal.example.com/x/AbCdEfGhIjKlMnOpQrStUvWxYz",
				"- **Notes**: None",
				"- **Owner**: null",
				"- **Extra**: \"\"",
				"- **Links**: []",
				"- **Archive**: {}",
				"- **URL**: https://confluence.internal.example.com/spaces/ENG/pages/998877665544/Very+Long+URL+Path+Beyond+100+Chars",
			}, "\n"),
			preserve: []string{
				"# Runbook: Payment Gateway",
				`- **status**: ""`,
				`- **error**: null`,
				"Architecture Spec",
				"WARNING: retry queue depth exceeded 500",
				"error: upstream timeout on /v1/charge",
			},
			absent: []string{
				"Assignee", "Reviewer", "Permalink", "Web_url", "Share_url",
				"Architecture+Spec+Detailed+Notes", "Metadata", "Tags", "Extra",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, ok := PruneMCP(tc.toolName, []byte(tc.input))
			if !ok {
				t.Fatalf("PruneMCP(%q) returned ok=false (len=%d)", tc.toolName, len(tc.input))
			}
			if len(out)*100 > len(tc.input)*85 {
				t.Fatalf("expected >=15%% reduction: %d -> %d", len(tc.input), len(out))
			}
			got := string(out)
			for _, want := range tc.preserve {
				if !strings.Contains(got, want) {
					t.Errorf("missing preserved token %q in:\n%s", want, got)
				}
			}
			for _, drop := range tc.absent {
				if strings.Contains(got, drop) {
					t.Errorf("expected %q to be stripped in:\n%s", drop, got)
				}
			}
		})
	}
}

func TestPruneMCP_GenericGuards(t *testing.T) {
	longPad := strings.Repeat("useful data ", 90)
	cases := []struct {
		name     string
		toolName string
		input    string
	}{
		{
			name:     "small payload under 512 bytes",
			toolName: "mcp__github__list_issues",
			input:    `{"id":1,"node_id":"abc","gravatar_id":"","_links":{"self":"x"},"title":"small"}`,
		},
		{
			name:     "non mcp tool name",
			toolName: "bash",
			input:    buildGitHubIssuesFixture(),
		},
		{
			name:     "json primitive string",
			toolName: "mcp__custom__echo",
			input:    fmt.Sprintf("%q", longPad),
		},
		{
			name:     "json primitive number",
			toolName: "mcp__custom__count",
			input:    strings.Repeat("1", 600),
		},
		{
			name:     "isError true envelope preserved",
			toolName: "mcp__github__get_issue",
			input:    fmt.Sprintf(`{"isError":true,"node_id":"abc","gravatar_id":"","_links":{},"error":%q}`, longPad),
		},
		{
			name:     "insufficient savings under 15 percent",
			toolName: "mcp__github__get_issue",
			input:    fmt.Sprintf(`{"id":1,"title":"keep","body":%q,"node_id":"123"}`, longPad),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if out, ok := PruneMCP(tc.toolName, []byte(tc.input)); ok {
				t.Errorf("expected ok=false, got ok=true (%d -> %d):\n%s", len(tc.input), len(out), out)
			}
		})
	}
}

func TestPruneMCPPayload_NonPrefixAndExtraBoilerplate(t *testing.T) {
	items := make([]map[string]any, 3)
	for i := range items {
		items[i] = map[string]any{
			"id":           fmt.Sprintf("item-%d", i),
			"key":          fmt.Sprintf("KEY-%d", i),
			"uid":          fmt.Sprintf("uid-%d", i),
			"code":         "E_RETRY",
			"name":         fmt.Sprintf("Item %d", i),
			"title":        fmt.Sprintf("Webhook retry %d", i),
			"summary":      fmt.Sprintf("Summary %d", i),
			"type":         "incident",
			"status":       "open",
			"error":        "",
			"message":      fmt.Sprintf("Retrying batch %d", i),
			"expand":       "operations,versionedRepresentations,editmeta,changelog,renderedFields",
			"_expandable":  map[string]any{"children": "/rest/api/content/1/child", "history": "/rest/api/content/1/history"},
			"self":         fmt.Sprintf("https://acme.atlassian.net/rest/api/3/issue/1000%d", i),
			"selfLink":     fmt.Sprintf("https://www.googleapis.com/storage/v1/b/bucket/o/obj-%d", i),
			"self_link":    fmt.Sprintf("https://api.example.com/v1/items/%d", i),
			"avatar_urls":  map[string]any{"48x48": "https://cdn.example.com/a48.png", "24x24": "https://cdn.example.com/a24.png"},
			"iconUrl":      "https://cdn.example.com/icon.png",
			"icon_urls":    map[string]any{"16x16": "https://cdn.example.com/16.png"},
			"gravatar_url": "https://www.gravatar.com/avatar/00000000000000000000000000000000",
		}
	}
	payload, err := json.Marshal(map[string]any{"items": items})
	if err != nil {
		t.Fatal(err)
	}

	for _, toolName := range []string{"call_mcp_tool", "github.list_issues", "atlassian.jira_search"} {
		if out, ok := PruneMCP(toolName, payload); ok {
			t.Fatalf("PruneMCP(%q) must preserve legacy behavior and return ok=false, got len %d", toolName, len(out))
		}
		out, ok := PruneMCPPayload(toolName, payload)
		if !ok {
			t.Fatalf("PruneMCPPayload(%q) returned ok=false (len=%d)", toolName, len(payload))
		}
		got := string(out)
		for _, want := range []string{
			`"id":"item-0"`, `"key":"KEY-2"`, `"uid":"uid-1"`, `"code":"E_RETRY"`,
			`"name":"Item 0"`, `"title":"Webhook retry 1"`, `"summary":"Summary 2"`,
			`"type":"incident"`, `"status":"open"`, `"error":""`, `"message":"Retrying batch 0"`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("PruneMCPPayload(%q) missing protected field %s in:\n%s", toolName, want, got)
			}
		}
		for _, drop := range []string{
			`"expand":`, `"_expandable":`, `"self":`, `"selfLink":`, `"self_link":`,
			`"avatar_urls":`, `"iconUrl":`, `"icon_urls":`, `"gravatar_url":`,
		} {
			if strings.Contains(got, drop) {
				t.Errorf("PruneMCPPayload(%q) should have stripped %s in:\n%s", toolName, drop, got)
			}
		}
	}
}

func TestPruneMCP_GenericXLPermissiveGain(t *testing.T) {
	acceptedInput := fmt.Sprintf(
		`{"id":1,"title":"doc","body":%q,"node_id":%q}`,
		strings.Repeat("a", 2100),
		strings.Repeat("n", 260),
	)
	if len(acceptedInput) < 2048 {
		t.Fatalf("fixture must be >= 2048 bytes, got %d", len(acceptedInput))
	}
	out, ok := PruneMCP("mcp__github__get_issue", []byte(acceptedInput))
	if !ok {
		t.Fatalf("expected >= 2 KiB payload with ~11%% savings to be accepted (len=%d)", len(acceptedInput))
	}
	savedPct := (len(acceptedInput) - len(out)) * 100 / len(acceptedInput)
	if savedPct < 8 || savedPct >= 15 {
		t.Fatalf("expected savings between 8%% and 14%%, got %d%% (%d -> %d)", savedPct, len(acceptedInput), len(out))
	}
	if strings.Contains(string(out), "node_id") || !strings.Contains(string(out), `"title":"doc"`) {
		t.Fatalf("unexpected pruned output: %s", out)
	}

	rejectedInput := fmt.Sprintf(
		`{"id":1,"title":"doc","body":%q,"node_id":%q}`,
		strings.Repeat("a", 2250),
		strings.Repeat("n", 100),
	)
	if len(rejectedInput) < 2048 {
		t.Fatalf("fixture must be >= 2048 bytes, got %d", len(rejectedInput))
	}
	if out, ok := PruneMCP("mcp__github__get_issue", []byte(rejectedInput)); ok {
		t.Fatalf("expected >= 2 KiB payload with < 8%% savings to be rejected, got ok=true (%d -> %d)", len(rejectedInput), len(out))
	}
}

func TestPruneMCP_ElidesBase64Blobs(t *testing.T) {
	blob := strings.Repeat("iVBORw0KGgoAAAANSUhEUgAA", 80) // 1920 bytes (>= 1.5 KB)
	if len(blob) < 1536 {
		t.Fatalf("blob must be >= 1.5 KB, got %d", len(blob))
	}

	t.Run("json payload with data uri", func(t *testing.T) {
		raw, err := json.Marshal(map[string]any{
			"id":      "shot-42",
			"title":   "Checkout error screenshot",
			"summary": "Rendered page after submit",
			"image":   "data:image/png;base64," + blob,
		})
		if err != nil {
			t.Fatal(err)
		}
		out, ok := PruneMCP("mcp__playwright__take_screenshot", raw)
		if !ok {
			t.Fatalf("expected JSON MCP payload with base64 blob to be pruned")
		}
		if !json.Valid(out) {
			t.Fatalf("pruned JSON is invalid:\n%s", out)
		}
		got := string(out)
		if strings.Contains(got, blob[:64]) {
			t.Errorf("base64 blob was not elided:\n%s", got)
		}
		for _, want := range []string{
			"[base64 image/png,",
			`"id":"shot-42"`,
			`"title":"Checkout error screenshot"`,
			`"summary":"Rendered page after submit"`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in:\n%s", want, got)
			}
		}
	})

	t.Run("mixed base64 and text payload", func(t *testing.T) {
		raw := strings.Join([]string{
			"# Browser Snapshot",
			"id: snap-99",
			"title: Payment confirmation",
			"screenshot: data:image/png;base64," + blob,
			"WARNING: slow network on /api/v1/checkout",
		}, "\n")
		out, ok := PruneMCP("mcp__chrome-devtools__take_snapshot", []byte(raw))
		if !ok {
			t.Fatalf("expected mixed MCP text payload with base64 blob to be pruned")
		}
		got := string(out)
		if strings.Contains(got, blob[:64]) {
			t.Errorf("base64 blob was not elided:\n%s", got)
		}
		for _, want := range []string{
			"# Browser Snapshot",
			"id: snap-99",
			"title: Payment confirmation",
			"[base64 image/png,",
			"WARNING: slow network on /api/v1/checkout",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in:\n%s", want, got)
			}
		}
	})
}

// TestPruneGenericExpandOnlyJiraString: Jira's `expand` is a comma-separated
// string of expandable fields and goes; any other `expand` is data and stays.
func TestPruneGenericExpandOnlyJiraString(t *testing.T) {
	prune := func(src string) string {
		t.Helper()
		var v any
		if err := json.Unmarshal([]byte(src), &v); err != nil {
			t.Fatal(err)
		}
		out, _ := pruneGenericValue(v)
		b, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, c := range []struct{ name, in, want string }{
		{"jira string", `{"expand":"renderedFields,names","key":"X-1"}`, `{"key":"X-1"}`},
		{"jira string any case", `{"Expand":"renderedFields","key":"X-1"}`, `{"key":"X-1"}`},
		{"jira single editmeta", `{"expand":"editmeta","key":"X-1"}`, `{"key":"X-1"}`},
		{"jira single versionedRepresentations", `{"expand":"versionedRepresentations","key":"X-1"}`, `{"key":"X-1"}`},
		{"jira single changelog", `{"expand":"changelog","key":"X-1"}`, `{"key":"X-1"}`},
		{"generic single schema kept", `{"expand":"schema","key":"X-1"}`, `{"expand":"schema","key":"X-1"}`},
		{"generic single names kept", `{"expand":"names","key":"X-1"}`, `{"expand":"names","key":"X-1"}`},
		{"generic single operations kept", `{"expand":"operations","key":"X-1"}`, `{"expand":"operations","key":"X-1"}`},
		{"generic single transitions kept", `{"expand":"transitions","key":"X-1"}`, `{"expand":"transitions","key":"X-1"}`},
		{"arbitrary comma list customer,invoice kept", `{"expand":"customer,invoice","key":"X-1"}`, `{"expand":"customer,invoice","key":"X-1"}`},
		{"arbitrary comma list orders,items kept", `{"expand":"orders,items","key":"X-1"}`, `{"expand":"orders,items","key":"X-1"}`},
		{"non-jira string all", `{"expand":"all","key":"X-1"}`, `{"expand":"all","key":"X-1"}`},
		{"prose with comma", `{"expand":"cannot expand, retry later","key":"X-1"}`, `{"expand":"cannot expand, retry later","key":"X-1"}`},
		{"error text", `{"expand":"failed to expand tree","key":"X-1"}`, `{"expand":"failed to expand tree","key":"X-1"}`},
		{"bool", `{"items":[{"id":1,"expand":true,"children":[1]}]}`, `{"items":[{"children":[1],"expand":true,"id":1}]}`},
		{"number", `{"expand":2,"key":"X-1"}`, `{"expand":2,"key":"X-1"}`},
		{"object", `{"expand":{"depth":2},"key":"X-1"}`, `{"expand":{"depth":2},"key":"X-1"}`},
		{"array", `{"expand":["a","b"],"key":"X-1"}`, `{"expand":["a","b"],"key":"X-1"}`},
	} {
		if got := prune(c.in); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

// TestPruneGenericKeepsExpandBool runs the case from the review through the
// whole JSON pass: an `expand` flag on a tree node survives.
func TestPruneGenericKeepsExpandBool(t *testing.T) {
	var v any
	if err := json.Unmarshal([]byte(`{"items":[{"id":1,"expand":true,"children":[]}]}`), &v); err != nil {
		t.Fatal(err)
	}
	out, _ := pruneGenericValue(v)
	item := out.(map[string]any)["items"].([]any)[0].(map[string]any)
	if item["expand"] != true {
		t.Errorf("expand flag dropped: %v", item)
	}
}
