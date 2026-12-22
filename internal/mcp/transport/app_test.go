// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package transport

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const (
	withScreens    = `{"extensions":{"io.modelcontextprotocol/ui":{"mimeTypes":["text/html;profile=mcp-app"]}}}`
	withoutScreens = `{}`
)

func appInfo() Info {
	return Info{Name: "downshift-test", Version: "0.0.1", App: &App{
		Tool: "panel", Title: "Downshift", URI: "ui://t/panel.html", HTML: "<!doctype html><p>screen", IconSVG: "<svg/>",
		Offer: func(client string) bool { return client == "tabbed" },
		View: func(client string, meta map[string]any) any {
			if meta["threadId"] == "boom" {
				panic("secret task text")
			}
			return map[string]any{"client": client, "thread": meta["threadId"]}
		},
	}}
}

// open does the handshake of the older era and returns the server's
// capabilities; later requests then need no metadata.
func open(w *wire, client, caps string) map[string]any {
	w.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":%s,"clientInfo":{"name":%q,"version":"1"}}}`, caps, client))
	c, _ := result(w.t, w.recv())["capabilities"].(map[string]any)
	w.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	return c
}

// ask sends one request of the 2026-07-28 era, which carries its own metadata.
func ask(w *wire, method, params, client, caps string) map[string]any {
	sep := ""
	if params != "" {
		sep = ","
	}
	w.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":%q,"params":{%s%s"_meta":{"threadId":"t1","io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":%q,"version":"1"},"io.modelcontextprotocol/clientCapabilities":%s}}}`,
		method, params, sep, client, caps))
	return w.recv()
}

func listed(t *testing.T, m map[string]any, key, field string) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, x := range result(t, m)[key].([]any) {
		e := x.(map[string]any)
		out[e[field].(string)] = e
	}
	return out
}

// The client's menu connection does not declare screens and still gets the app.
func TestAppIsOfferedByClientName(t *testing.T) {
	w := startInfo(t, appInfo(), testTools())
	if _, ok := listed(t, ask(w, "tools/list", "", "tabbed", withoutScreens), "tools", "name")["panel"]; !ok {
		t.Error("the tool is not listed to a connection without the extension")
	}
}

func TestAppIsOfferedToAClientThatOpensIt(t *testing.T) {
	for _, era := range []string{"handshake", "per request"} {
		t.Run(era, func(t *testing.T) {
			w := startInfo(t, appInfo(), testTools())
			req := func(method, params string) map[string]any { return ask(w, method, params, "tabbed", withScreens) }
			if era == "handshake" {
				if c := open(w, "tabbed", withScreens); c["resources"] == nil {
					t.Fatalf("no resources capability: %v", c)
				}
				req = func(method, params string) map[string]any {
					sep := ""
					if params != "" {
						sep = ","
					}
					w.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":%q,"params":{%s%s"_meta":{"threadId":"t1"}}}`, method, params, sep))
					return w.recv()
				}
			} else if c := result(t, req("server/discover", ""))["capabilities"].(map[string]any); c["resources"] == nil {
				t.Fatalf("no resources capability: %v", c)
			}
			tool := listed(t, req("tools/list", ""), "tools", "name")["panel"]
			raw, _ := json.Marshal(tool)
			for _, want := range []string{`"resourceUri":"ui://t/panel.html"`, `"visibility":["app"]`, `"openai/ui":{"entrypoints":[{"type":"thread"}]}`, `"src":"data:image/svg+xml;base64,PHN2Zy8+"`, `"readOnlyHint":true`} {
				if !strings.Contains(string(raw), want) {
					t.Errorf("tool lacks %s: %s", want, raw)
				}
			}
			if _, ok := listed(t, req("resources/list", ""), "resources", "uri")["ui://t/panel.html"]; !ok {
				t.Error("the resource is not listed")
			}
			page, _ := json.Marshal(req("resources/read", `"uri":"ui://t/panel.html"`))
			if !strings.Contains(string(page), "screen") || !strings.Contains(string(page), "text/html;profile=mcp-app") {
				t.Errorf("page: %s", page)
			}
			got := result(t, req("tools/call", `"name":"panel","arguments":{}`))["structuredContent"].(map[string]any)
			if got["client"] != "tabbed" || got["thread"] != "t1" {
				t.Errorf("view got %v", got)
			}
		})
	}
}

// Every other client must see the server exactly as it is without the screen:
// a tool or a resources capability there would cost its model context.
func TestAppIsInvisibleToEveryOtherClient(t *testing.T) {
	plain := Info{Name: "downshift-test", Version: "0.0.1"}
	for _, c := range []struct{ name, client, caps string }{
		{"declares screens", "other", withScreens},
		{"declares none", "other", withoutScreens},
	} {
		t.Run(c.name, func(t *testing.T) {
			answers := func(info Info) string {
				w := startInfo(t, info, testTools())
				caps := open(w, c.client, c.caps)
				w.send(`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`)
				raw, _ := json.Marshal([]any{caps, result(t, w.recv()), result(t, ask(w, "server/discover", "", c.client, c.caps)), result(t, ask(w, "tools/list", "", c.client, c.caps))})
				return string(raw)
			}
			if with, without := answers(appInfo()), answers(plain); with != without {
				t.Errorf("the screen shows:\n%s\nwant\n%s", with, without)
			}
			w := startInfo(t, appInfo(), testTools())
			if n := len(listed(t, ask(w, "resources/list", "", c.client, c.caps), "resources", "uri")); n != 0 {
				t.Errorf("%d resources listed, want none", n)
			}
			if m := ask(w, "tools/call", `"name":"panel","arguments":{}`, c.client, c.caps); !isError(m) {
				t.Errorf("the call was answered: %v", m)
			}
		})
	}
}

func TestAppPanicIsAFailedResultWithoutItsMessage(t *testing.T) {
	w := startInfo(t, appInfo(), testTools())
	open(w, "tabbed", withScreens)
	w.send(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"panel","_meta":{"threadId":"boom"}}}`)
	if m := w.recv(); !isError(m) || strings.Contains(text(t, m), "secret") {
		t.Fatalf("got %v", m)
	}
}
