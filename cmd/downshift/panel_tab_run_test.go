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
const attr = n => n.alt ? " " + n.alt : "";
const text = n => n.tag === "#" ? n.textContent : n.tag === "img" ? attr(n) : n.childNodes.map(text).join(" ");
const node = (tag = "div") => ({ tag, childNodes: [], style: {}, dataset: {}, clientWidth: 540,
  insertBefore(k, before) { const at = this.childNodes.indexOf(k); if (at >= 0) this.childNodes.splice(at, 1);
    const i = before ? this.childNodes.indexOf(before) : -1; this.childNodes.splice(i < 0 ? this.childNodes.length : i, 0, k); },
  removeChild(k) { this.childNodes.splice(this.childNodes.indexOf(k), 1); } });
const app = node();
const all = (n = app) => [n, ...(n.childNodes || []).flatMap(all)];
const press = label => all().find(n => n.tag === "button" && text(n).trim() === label).onclick();
globalThis.document = { getElementById: () => app, createElement: node, createTextNode: t => ({ tag: "#", textContent: t, childNodes: [] }), documentElement: { ...node(), style: { setProperty(k, v) { this[k] = v; } } }, hidden: false };
globalThis.CSS = { supports: (_, v) => /^#[0-9a-f]{6}$/.test(v) };
globalThis.addEventListener = (e, f) => { if (e === "message") hear = f; };
globalThis.setTimeout = (f, ms) => { timers.push({ f, ms }); };
globalThis.setInterval = (f, ms) => { timers.push({ f, ms, again: true }); };
const task = "<img src=x onerror=boom>";
const agent = { id: "a1", label: task, type: "coder", status: "running", startedAt: 1000, runs: 1, tools: 0, parentModel: "claude-opus-5-6", effectiveModel: "claude-haiku-5-5", peakContext: 212400, seenTurns: [] };
const state = { now: 61000, harness: "codex", agents: [agent], board: { source: "plan", tasks: [{ id: "0", subject: "ship it", status: "running", blockedBy: [] }] },
  panel: { switched: 0, held: 0, tokens: {}, below_session_by_harness: [{ harness: "codex", observed: true, billable: 100, below_billable: 40 }] } };
const view = { lang: "en", status: "live", notice: null, offline: { pill: "WAITING", note: "OFFLINE NOTE" }, state };
globalThis.parent = { postMessage(m) {
  if (m.id == null) return;
  if (m.method === "ui/initialize") inits++;
  const result = m.method === "tools/call" ? { structuredContent: { view } } : { hostContext: { theme: "dark", styles: { variables: { "--color-background-primary": "#0d0d0d" } } } };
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
  want("takes the app's background", document.documentElement.style["--bg"] === "#0d0d0d");
  want("live once it answers", text(app).includes("DOWNSHIFT AGENTS") && text(app).includes(" live"));
  up = false; await tick();
  want("a failed refresh is not live", text(app).includes(" not live") && text(app).includes("OFFLINE NOTE"));
  up = true; await tick();
  want("live again", !text(app).includes(" not live") && !text(app).includes("OFFLINE NOTE") && inits === 2);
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
  want("live from the server", text(app).includes(" live") && posted === 0);
  want("asks with the token and the query", asked.url === "view?harness=codex" && asked.auth === "Bearer T");
  want("a browser has its own background", document.documentElement.dataset.web === "" && !document.documentElement.style["--bg"]);
  want("follows the system theme", document.documentElement.dataset.theme === "light");
  for (const s of ["TASKS", "1 of 1".replace("1 of", "0 of"), "AGENTS", "orchestrator", "opus-5-6", "haiku-5-5", "ctx 212.4k", "40%", "1m 00s"])
    want("the pane shows " + s, text(app).includes(s));
  // an agent's words are text, never markup; its drawings are images
  want("the task is one text node", all().some(n => n.tag === "#" && n.textContent === task));
  want("drawings are data images", all().filter(n => n.tag === "img").every(n => n.src.startsWith("data:image/svg+xml") && !n.src.includes("onerror")));
  const kept = all().filter(n => n.tag === "img"), button = all().find(n => n.tag === "button");
  state.now += 3000; await tick();
  want("a refresh keeps the drawings and buttons", kept.every(n => all().includes(n)) && all().includes(button));
  press("Details");
  want("details adds the task list and the cards", ["ship it", "from the session plan", "COMPACTOR", "ROUTING", "EFFICIENCY", "Requested inherit · effective haiku-5-5"].every(s => text(app).includes(s)));
  state.agents = []; state.rootBusy = true; await tick();
  want("the orchestrator shows while it works alone", all().some(n => n.alt === "orchestrator running"));
  state.agents = [agent]; state.rootBusy = false; await tick();
  agent.touchedAt = state.now - 121000; await tick();
  want("the mod's sweep marks a silent agent stale", all().some(n => n.tag === "img" && n.alt === "stale"));
  up = false; await tick();
  want("a failed refresh is not live", text(app).includes(" not live") && text(app).includes("OFFLINE NOTE"));
  up = true; await tick();
  want("live again", !text(app).includes(" not live"));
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
