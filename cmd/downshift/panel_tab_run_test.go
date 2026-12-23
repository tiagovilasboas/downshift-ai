// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// jsRuntime is looked up before TestMain narrows PATH.
var jsRuntime = func() string {
	for _, name := range []string{"node", "bun"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}()

// tabHost is the least of a browser and a host app the page's script needs.
// Timers run only when the script below asks; a host that is down says no.
const tabHost = `
let timers = [], hear, up = true, inits = 0;
const text = n => typeof n === "string" ? n : (n.kids || []).map(text).join(" ");
const node = () => ({ kids: [], style: {}, dataset: {}, append(...k) { this.kids.push(...k); }, replaceChildren(...k) { this.kids = k; },
  setAttribute() {}, querySelectorAll: () => [], get lastChild() { return this.kids[this.kids.length - 1]; }, get textContent() { return text(this); } });
const app = node();
globalThis.document = { getElementById: () => app, createElement: node, documentElement: node(), hidden: false, activeElement: null };
globalThis.addEventListener = (_, f) => { hear = f; };
globalThis.setTimeout = (f, ms) => { timers.push({ f, ms }); };
globalThis.setInterval = (f, ms) => { timers.push({ f, ms, again: true }); };
const row = { label: "", rows: [], all: [], items: [], alerts: [], counts: {}, root: {}, title: "", summary: "" };
const view = { status: "live", pill: "LIVE", offline: { pill: "WAITING", note: "OFFLINE NOTE" }, band: [], tasks: row, agents: row, tiles: [], details: [], buttons: {}, updated: "" };
globalThis.parent = { postMessage(m) {
  if (m.id == null) return;
  if (m.method === "ui/initialize") inits++;
  const result = m.method === "tools/call" ? { structuredContent: { view } } : {};
  hear({ source: parent, data: { jsonrpc: "2.0", id: m.id, ...(up ? { result } : { error: { message: "down" } }) } });
} };
const settle = async () => { for (let i = 0; i < 20; i++) await null; };
// tick runs what is due at the refresh interval; the 15 s answer limit stays.
const tick = async () => { const due = timers.filter(t => t.ms === 3000); timers = timers.filter(t => t.ms !== 3000 || t.again); due.forEach(t => t.f()); await settle(); };
const want = (what, ok) => { if (!ok) { console.log("FAIL " + what + ": " + text(app)); process.exit(1); } };
`

const tabSteps = `
(async () => {
  await settle();
  want("a failed start says so", inits === 1 && text(app).includes("down"));
  up = true; await tick();
  want("a failed start is tried again", inits === 2);
  await tick();
  want("live once it answers", text(app).includes("● LIVE"));
  up = false; await tick();
  want("a failed refresh is not live", !text(app).includes("LIVE") && text(app).includes("WAITING") && text(app).includes("OFFLINE NOTE"));
  up = true; await tick();
  want("live again", text(app).includes("● LIVE") && !text(app).includes("OFFLINE NOTE") && inits === 2);
})();
`

// webHost turns the fake host into a browser tab on the --web server: the page
// is its own parent, and fetch answers in place of the host.
const webHost = `
let status = 200, asked, posted = 0, light;
globalThis.location = { hash: "#token=T", search: "?harness=codex", reload() {} };
globalThis.parent = globalThis;
globalThis.postMessage = () => { posted++; };
globalThis.matchMedia = () => ({ matches: true, addEventListener: (_, f) => { light = f; } });
globalThis.AbortSignal = { timeout: () => null };
globalThis.fetch = async (url, o) => {
  asked = { url, auth: o.headers.Authorization };
  if (!up) throw new Error("down");
  return { ok: status === 200, status, json: async () => status === 200 ? { view } : { error: "unknown conversation" } };
};
`

const webSteps = `
(async () => {
  await settle();
  want("live from the server", text(app).includes("● LIVE") && posted === 0);
  want("asks with the token and the query", asked.url === "view?harness=codex" && asked.auth === "Bearer T");
  want("follows the system theme", document.documentElement.dataset.theme === "light");
  up = false; await tick();
  want("a failed refresh is not live", !text(app).includes("LIVE") && text(app).includes("WAITING") && text(app).includes("OFFLINE NOTE"));
  up = true; await tick();
  want("live again", text(app).includes("● LIVE"));
  status = 404; await tick();
  want("an unknown conversation clears the screen", text(app).trim() === "unknown conversation");
})();
`

func pageScript(t *testing.T) string {
	t.Helper()
	_, page, ok := strings.Cut(panelTabHTML, "<script>")
	page, _, end := strings.Cut(page, "</script>")
	if !ok || !end {
		t.Fatal("the page has no script")
	}
	return page
}

func TestPanelPageInABrowser(t *testing.T) {
	if jsRuntime == "" {
		t.Skip("needs node or bun")
	}
	runPage(t, tabHost+webHost+"{"+pageScript(t)+"}\n"+webSteps)
}

func TestPanelTabFollowsTheConnection(t *testing.T) {
	if jsRuntime == "" {
		t.Skip("needs node or bun")
	}
	page := pageScript(t)
	runPage(t, tabHost+"up = false;\n{"+page+"}\n"+tabSteps)
}

// runPage runs a script made of a fake browser, the page and the steps.
func runPage(t *testing.T, script string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "tab.cjs")
	if err := os.WriteFile(file, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(jsRuntime, file).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
