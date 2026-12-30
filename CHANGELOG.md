<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.52.2] - 2026-12-30

### Added

- `downshift tools deny-unused` also lists each MCP server with its size per turn and how many sessions called it.
  `--mcp` denies the ones no session called; without it nothing changes for them. `downshift doctor` warns when unused
  servers add up (`unused-mcp-servers`).

### Fixed

- `downshift tools deny-unused` and doctor's `unused-tools` row finish on a large history. A single log of gigabytes
  used to spend the whole time budget, so nothing was ever judged. Tool results and images are now skipped, four logs
  are read at once, and `--scope local` no longer reads the logs of other directories.

## [0.52.1] - 2026-12-30

### Fixed

- The answer of `downshift ask` is no longer cut by the output compactor. A long answer used to be shortened, so the
  session paid for a second call to read it back.

### Changed

- The orchestrator skill sends a bulk read to a small model from about 2,000 lines, not 350: in a small trial the
  smaller reads cost more context than reading inline. It also says not to reopen the files to check the answer.

## [0.52.0] - 2026-12-30

### Added

- `downshift ask --question "..." <file>...` (experimental) answers a question about files with the small model of
  the harness you are in (Claude Code or Codex). The files go to one separate call and only the short answer, with
  `path:line`, enters the conversation. It spends tokens of the same plan and says how many; no saving is claimed yet.
- The orchestrator skill now says when to send bulk reads and pattern code to a cheaper worker, and what stays in the lead. The `research` playbook asks readers for short bullets with `path:line` instead of file bodies. When the files are known, on Claude Code and Codex, it uses `downshift ask`. Guidance only: no read is blocked.

## [0.51.1] - 2026-12-29

### Security

- On harnesses where the shell rewrite also approves the command (Codex, Cursor, Kiro and Antigravity), `downshift compact` now runs it with git's `safe.bareRepository=explicit` (git 2.38 or later): git uses a bare repository only when the command names it with `--git-dir`. In a real bare repository, an approved `git` command now stops with git's own message.

## [0.51.0] - 2026-12-29

### Fixed

- `downshift export` now checks the compactor's cuts against the transcripts itself, as `report` does.
  Before, an export with no `report` run first counted cuts the model never saw as saved, so its total was too high.

### Changed

- The repeated-failure warning (the same failure 3 times in a session) now also says to ask the user
  for a stronger model. It only warns; no model changes by itself.

## [0.50.0] - 2026-12-29

### Added

- `upshift` skill: you type it when a delivery failed, and that turn runs on the strong model
  while the session stays on the mid one (Claude Code). See [upshift](docs/guides/upshift.md).

## [0.49.0] - 2026-12-28

### Added

- **Limit history**: `downshift report` shows how many points of each usage limit were drawn in the last 7 days and which sessions drew the most, for every harness that reports a limit. The total is a lower bound and the split by session is approximate. Readings stay on the machine, with no prompt and no path. The panel's Compactor card also shows the weekly limit used. This measures the limit; it does not reduce its use.

## [0.48.1] - 2026-12-27

### Changed

- **`report` no longer rereads every transcript each time**: it reads them in full once a day per harness and, in between, only the ones changed since. On one machine with 16.8 GB of transcripts in the window, a repeated report went from 21.6 s to 1.5 s, with the same verdicts. The daily full read takes as long as before and now says so in a terminal.

### Fixed

- **`downshift note` and `downshift capsule` find the session in Cursor and Antigravity**: neither exports a session id to the shell, so the note needed `--session` and the capsule fell back to the newest session. Their shell hook now adds it to the plain command. Checked with their documented payloads, not in a live session.
- **Older Cursor versions get a session in the logs**: they send only `conversation_id`, which the hook ignored, so their rows had no session and nothing was recognised as a repeat.
- **A direct `agent-desktop` read starts over after a compaction**: run through `downshift compact` from a script or an agent's shell, it could answer with a delta from a view the agent no longer had. It now follows the session the shell names or, when there is none, the last compaction on the machine.

## [0.48.0] - 2026-12-27

### Security

- **A password on the same line as an AWS credential is no longer stored in clear**: once the AWS value was masked, the other rules skipped the line (`docker inspect` of an environment, a one-line JSON).
- **The body of a private key with no `BEGIN` line is withheld behind a log prefix**: `docker compose logs` and timestamps put words before each line, and the key was stored in clear. Output already stored expires after 24 hours.

### Changed

- **`stats` is one figure per line by default**: tokens saved, commands, subagents, lighter-model share and quota estimate, then any note on how far to trust them. `stats --detail` prints every line, as before; `--export` did not change.
- **Commands opened in the terminal screen are no longer cut at the right edge**: text wraps to the width of the window, and the state marks (`✓`, `!`, `✗`) and `fix:` have colour. `NO_COLOR` still turns colour off.
- **`doctor` shows what needs attention first**: warnings and failures with their fix, then one line per harness with how many checks passed. `doctor --verbose` prints every check, as before; `--harness NAME`, `--quiet` and `--json` did not change.
- **`report` is short by default**: the plain report prints the summary, the next steps and the savings per harness. `report --full` prints every section, as before; `--json` and the report screen in a terminal did not change.
- **`setup` prints far less**: files already up to date are one line per harness, and so are new and updated files. With `--yes`, or after the wizard showed the changes, the diffs are not printed again; `--dry-run` still prints all of them. A first `setup --yes` for Claude Code and Codex went from about 7,000 lines to under 50.
- **`setup` says when T3 Code is already covered**: it runs Claude Code and Codex with the hooks they already have, so it needs no setup of its own.

### Fixed

- **`downshift setup` follows `CLAUDE_CONFIG_DIR`**: it always checked and wrote `~/.claude`, while the `claude` commands it runs followed the variable, so a second account's directory got no hooks and setup said it was up to date. It now plans, writes and undoes the hooks, instructions, skills, mods and MCP registration in the directory the variable names. `doctor` still reads `~/.claude`.
- **`curl` and `wget` replies are cut after the run only when the request is safe to repeat**: the reply to a POST, PUT or DELETE lost most of its text and ended in "rerun for all", which would send the request again. Only a plain GET or HEAD is cut now; `-v`, `--trace` and `-D -` output, which hid a 403, and JSON bodies, which lost fields with no sign of it, stay whole. `DOWNSHIFT_CCR=0` and `DOWNSHIFT_BALANCED=0` turn this cut off too.
- **`git show REV:path` in a pipe reads the file, not its outline**: `| wc -l`, `| grep` and `| head` counted and matched the outline, and a `| sed -n` slice came back folded and numbered from 1. The outline is made only when the command runs alone. `git show <commit> | grep` is no longer wrapped either.
- **The outline of an old revision names that revision**: its full-text note said `cat package.json`, which prints the working tree. It now says `git show REV:path | cat`, or `| sed -n` for source.
- **A server left in the background by a wrapped command keeps running**: the wrapper stopped reading after 5 s of silence and closed the pipe, so the server died on its next write. A detached reader now takes the pipe over, and the note says that later output is dropped.
- **`downshift uninstall` takes back every setup run**: it undid only the last one, said that all hooks were restored and deleted the session notes while another harness still ran Downshift. It now checks the hook files, and lists what is left and exits 1 if a backup already held the hooks.
- **`downshift setup` keeps the keys of `context-optimization.json`**: a file with only `"session_note": true`, as the guide shows, was replaced by the defaults on the next setup or update, and `exec` and `ccr` were lost the same way.
- **`downshift note` finds the session in OpenCode**: it ignored `OPENCODE_SESSION_ID` and asked for `--session`.
- **Text after the last hunk of a `git diff` is left whole**: what another command of the same call printed, and the messages of later commits in `git log -p`, lost their indented lines as unchanged context, with no mark.
- **`git show` of binary files says what happened to them**: `binary (deleted)`, `(new)` or `(rename)`, and it counts the message lines it leaves out.
- **The failure text of a long one-line reply stays in view**: a line of a `curl` or `wget` body of 64 KiB or more was cut to its first 240 bytes, which need not hold the failure word. The bytes around it are kept now.
- **A 500 stays visible in a run of 200s in the stored fold too**: the fold of near-identical log lines still masked the status.
- **An `agent-desktop` read after a compaction shows the whole view**: it could answer "no change" against a view that was no longer in the context.
- **`DOWNSHIFT_CCR=0` also stops the measurement samples**: `DOWNSHIFT_CCR_SAMPLES=1` won over it.
- **"Outcomes by origin" counts every accepted task**: those on a harness that cannot report a check were left out.
- **`poetry run` and `pdm run` watch forms are left as written**: `poetry run ruff check --watch` was wrapped and printed nothing.
- **A `diff` that finds differences is not listed as failing**: `session` counted it, and after the run it fed the retry-loop warning.

## [0.47.0] - 2026-12-27

### Changed

- **Fewer agent triggers**: `downshift full-power` (also `downshift full power`, `full power`, `full-power`), `potência total` / `potencia-total` and `downshift shift <squad>` stay. `força total`, `forca-total`, `downshift full force`, `full-force`, `squad <target>`, `time <squad>` and `convoca <squad>` are retired, so fewer ordinary phrases can start a squad by accident. Run `downshift setup` once to refresh the trigger block an earlier version wrote. The agent guide was rewritten from the current playbook.

### Added

- **`report` shows Downshift's agents one by one**: a new block, "Outcomes by agent", lists per agent the tier its tasks ran on and how they ended. `by_agent_type` and `outcome_matrix` in `--json`, `stats` and the `session` panel name Downshift's own agents (`coder`, `reviewer`) where they said `custom`. Another agent's name is still never stored.

## [0.46.1] - 2026-12-27

### Security

- **A private key cut or joined to another block stays out of the output store**: a key whose `BEGIN` shared a line with the previous `END` (`cat cert key` with no final newline), or whose `BEGIN` was not in the output (`tail key.pem`), had its body stored in clear.

### Fixed

- **`DOWNSHIFT_CCR=0` keeps nothing, whatever else is set**: `DOWNSHIFT_CCR_FAILURES=1` won over it, so failed runs were still stored after the store had been turned off.
- **`downshift compact` no longer waits for a background process**: a program that exited but left a child holding its output kept the wrapper running for as long as that child lived. It now stops after 5 s of silence, with a line on stderr and the program's own exit code; a slow reader still gets every byte.
- **`"exec": false` also applies to a direct `downshift compact -- cmd`**: only the hook read the file switch, so a direct call still compacted and stored the output. It now prints the raw output, as `DOWNSHIFT_EXEC=0` does.
- **Watch forms of allowlisted commands are left as written**: `npm test -- --watch`, `vite build --watch`, `ruff check --watch`, `pyright -w`, `gradle --continuous`, `playwright test --ui`, `kubectl get -Aw`, `sbt ~test` and the like were wrapped, and since output is held until the command exits, nothing was ever printed.
- **A `diff` that finds differences is not a repeated failure**: `diff` exits 1 when the files differ, and running the same one again was counted towards the retry-loop warning and the switch to raw output. Exit 2 still counts. The failure memory that picks a stronger model after a failed run skips such a `diff` too.
- **A 500 no longer folds into a run of 200s**: folding repeated lines masks every number, so an access log line with another HTTP status was counted as "similar" and hidden. Lines whose status class differs (2xx, 4xx, 5xx) now stay apart in all three folds: repeated lines, log file reads and streamed logs.

## [0.46.0] - 2026-12-27

### Security

- **Secrets inside a `"Parameters"` block are withheld from the output store**: the AWS SSM rule turned every other secret rule off until the block closed, so a password or token on another line was stored in clear for up to 24 hours. All rules now run on every line.
- **`curl` and the other refused commands stay out of the store behind a wrapper**: `timeout 10 curl ...`, `sudo curl ...` and `bash -c "curl ..."` were not recognised. The local compressor samples now refuse the same commands.

### Added

- **Session note (off by default)**: with `"session_note": true` or `DOWNSHIFT_SESSION_NOTE=1`, the agent can keep one short note per session with `downshift note '<text>'`. Claude Code gets it back by itself after a compaction; every other harness reads it with `downshift note` or `downshift capsule`. It stays on the machine, lines that look like a secret are withheld, and it expires 72 hours after the last save.
- **`report` says when the same output came back**: a new Next step, `repeated-output`, counts outputs a session got again unchanged within an hour, with the bytes of the extra copies, and calls out repeated failures. It reads the shared exec log, so every harness that records a session and stores the original gets it; nothing is blocked and no new data is kept.
- **`report` counts re-reads of changed files**: per harness, how often a file read hit a file that had changed since the session's previous read of it, the bytes delivered (measured) and what a diff would have taken (estimated, or unknown). Observation only: nothing the agent sees changes. The exec log gains two optional sizes, `reread_bytes` and `reread_diff_bytes`.
- **`session` says what happened**: a line under the tree, and `what_happened` in `--json`, with the session's runs, failures seen, outputs that came back unchanged and the largest output in the context with its retrieve id. Same rows, same line on every harness.

### Fixed

- **`git show` compaction**: `git show REV:path` returns an outline of the file, commits without a patch (`--stat`, renames, merges) are recognised, and `learning suggestions` no longer lists reads that were only too small to compact (`#619`).
- **"Already read in this session" starts over after a compaction or `/clear`**: a file, command output or MCP document read again right after a compaction could come back as a pointer to a copy the summary had dropped, costing a `downshift retrieve` turn. The next read now arrives whole.
- **A followed `rare-mcp-server` step reads in tokens**: the "Steps you followed" block printed its raw id and a bare number of characters; it now has a name, the calibrated token figure and the same area as the unused-server step. A test covers the labels of every Next step.

## [0.45.1] - 2026-12-27

### Fixed

- **`tools deny-unused --scope user` and `doctor` `unused-tools` now reuse `fixed-context-cache.json`**: `collectUnused` caches session reads incrementally when scanning all sessions (`keep == nil`), including partial reads interrupted by the time budget, so follow-up runs finish instead of starting over from zero (`#617`). Stops immediately on the first uncached file after the deadline (no newest-first gaps, never denies tools from a partial read), and keeps `--scope local` uncached so no directory paths enter the cache.
- **`cat -n FILE` file-read hint**: `fileReadHint` now takes the filename from `argv[len(argv)-1]` instead of `argv[1]`, so `cat -n path/to/file.go` keeps its real extension instead of being treated as `"-n"` (`#617`).
- **`git show` stored digest wired**: added `FamilyGitShow: compressor.FormatGitShow` to `digestOnlyFormats` so large `git show` commit+patch outputs emit the guarded stored digest and retrieve marker (`#617`). In `make bench-proof`, `diff_git_show.txt` drops from `3,003 B` (`92.1%`) to `898 B` (`97.6%`) with byte-exact `retrieve`.

### Changed

- **Stronger HTTP fetch compaction (`FormatHTTPFetch`) and store-free `postrun` fallback**: `compressHTTPFetchView` now elides base64 blobs (`>= minBase64Run`) and slims Markdown/prose bodies before `writeFetchBody`, and caps kept danger lines at `240` bytes on bodies `>= 64 KiB` while keeping the `< 64 KiB` `http_danger_lines_preserved` refusal intact (`#617`). `postrun.compactShell` now compacts unallowlisted `curl`/`wget` calls without pipes, chains, or stdout redirects using `FormatHTTPFetch` with `o.Keep = nil` (secrets redacted, nothing stored in CCR) (`#617`).

## [0.45.0] - 2026-12-26

### Added

- **Install count**: accepting `setup` or `update` also accepts sending one random id, at most once per day of use, to count installs and active installs. Setup shows it before its question; `downshift setup --no-count` turns it off for good. CI, `DO_NOT_TRACK=1` and `DOWNSHIFT_NO_NETWORK=1` are never counted ([what is sent](docs/features/telemetry.md#install-count)).

### Changed

- **Agent triggers**: the lead explores small scopes itself and delegates exploration only when it is broad or splits into independent parts. `squad`, `convoca` and `time` start a squad only with a squad or target after them. Run `downshift setup` to refresh the installed block.
- `AGENTS.md` points to the setup skill and the harness matrix instead of repeating them.

### Removed

- The plugin no longer ships two skills. `architecture-coverage` only serves work on this repository and moved to `.claude/skills/`. `harness-engineer` repeated `downshift-orchestrator`, so `/downshift:harness-engineer` is gone; use `/downshift:downshift-orchestrator`.

### Fixed

- **Agent instructions that contradicted each other**: the `documenter` agent and the docs playbook no longer credit this project's author in your documents; read-only agents are no longer told to write tests or fixes; workers report `path:line` instead of pasting the diff; the orchestrator skill chooses by tier like the MCP text and states the one default move down (`routing.by_class`); every squad list names all six squads; the tuning skill recommends `downshift compact` and states that Claude Code replaces long tool output.
- **`ponytail` and `agent-desktop` are installed by default again**: `downshift setup` writes them with the other three skills, as it did before 0.44.0. `ponytail` still starts only when you ask for it.
- **More agent text brought in line with the code**: `ponytail` starts only when you ask for it; the MCP, effort and tuning texts state the one default move to the small tier (`routing.by_class`); the installed steering says `downshift compact` instead of its older name; the research playbook follows the brief's limit; the audit skill runs `downshift policy check`; the docs playbook follows your repository's rule on commit authors.

## [0.44.1] - 2026-12-25

### Added

- **Santa hat on 25 December**: the orchestrator of the agents pane, the app tab and `panel --web` wears a Santa hat for the whole of 25 December, by the machine's local date, and takes it off by itself on the 26th.

### Fixed

- The session-start text now says the same as the MCP tools: call `providers` once per session, and again if quota is strained or a spawn fails. The orchestrator skill and the agents README name the `support` squad (`#607`).

## [0.44.0] - 2026-12-25

### Changed

- **Dynamic MCP tool surface & once-per-session `providers` (`#604`)**: `mcp serve` registers only the **6 info tools** when `workers=off`/`""` (2,479 B desc + 723 B instructions = 3,202 B, down from 13 tools / 7,160 B), **12 tools** (omits `diff`) when `workers=read`, and all **13 tools** when `workers=write`. `mcpInstructions`, `providersDesc`, and `downshift-orchestrator` now consistently instruct calling `providers` once per session (and again if quota is strained or a spawn fails).
- **Consolidated orchestration skill & leaner default setup (`#604`)**: merged `downshift-squad` into `downshift-orchestrator` (459 → 69 lines) without keyword-table over-delegation or `agents/config.toml`; `setup` now installs only the 3 core skills (`downshift-audit`, `downshift-orchestrator`, `downshift-effort`) by default while keeping `ponytail` and `agent-desktop` embedded as optional and cleaning legacy installs on `--undo`.
- **15 lean role-based agents (`#604`)**: kept all 15 agent roles (`mechanical-worker`, `researcher`, `coder`, `coder-back`, `coder-front`, `refactor`, `tester`, `debugger`, `reviewer`, `security`, `performance`, `documenter`, `architect`, `platform`, `ai`), rewritten into short ~24–27 line operational contracts (1,096 → 375 lines total) and aligned `docs/agents/README.md`, `docs/agents/routing.md`, `docs/guides/agents.md`, `docs/guides/companions.md`, and `doctor`'s `security-audit` check.
- **Playbooks without Mermaid & CLI drift fix (`#604`)**: removed Mermaid blocks from 6 playbooks (198 → 117 lines), replaced `downshift compactor --` with `downshift compact --`, and added regression test `TestShippedPlaybooksOmitMermaidAndCompactorCLI`.
- **CI runner scoping & fast paths (`#605`)**: added a `docs_md_only` fast path (runs `go test ./internal/docscheck` only on safe markdown-only PRs), dynamic `race_shards` and `os_matrix` (skips idle `race (core)`, `race (compressor)`, and `macos-latest` runners when unaffected), path-scoped `opencode-bun`/`node`/`compressor` checks, and per-language CodeQL analysis.
- **READMEs & docs (`#598`, `#600`, `#602`)**: explained the Downshift name and audience, added an animated demo, and dropped five extra robot scenes.
- **Removed Dependabot (`#603`)**: deleted `.github/dependabot.yml` and added CI guard `scripts/check-no-dependabot.sh`.

### Fixed

- A failed `go test` summary states the failure first (`Go test: FAIL (1 of 5 packages failed)`) instead of `ok: 4 pkgs`, also with `-v` and `-json` (`#599`).
- The "On a lighter model" tile of the agents pane has a caption that fits (`of subagent tokens`); the Routing note says what counts as a lighter model (`#599`).
- `setup` and `setup --undo` keep a key written right below Downshift's MCP block in Codex's `config.toml` in its own table; it could end up in another one (`#584`, `#597`).
- The token that `downshift panel --web --port` keeps is replaced at the first start after 7 days; it had no end date (`#584`, `#597`).

## [0.43.0] - 2026-12-24

### Added

- `setup` (and `update`, which runs it) lists the Downshift hooks Codex does not trust, shows each full command, and records trust only after the person types `trust` in a terminal; `--yes`, `--dry-run` and piped input never write it, and a hook with characters a terminal can hide is refused. `doctor` has a `hook trust` row for Codex that fails when Codex skips the model-routing hook because it is untrusted, modified or disabled (`#584`).
- `downshift panel --web` serves the agents panel to a browser on this machine, for example the one built into T3 Code, and `downshift panel --harness=claude-code` reads Claude Code conversations; without `--harness`, the panel follows the harness whose session variable is set (`#584`).

### Changed

- The Codex tab and the browser page run the Claude Code pane's own TypeScript (layout, copy, sprites, animation and stale sweeps) (`#584`).
- On the browser page, tokens saved and the other gains are emerald, and the agents figure is sky while at least one is running (`#585`).

### Fixed

- `setup` and `setup --undo` keep the tables Codex writes inside Downshift's MCP block in `config.toml`, hook trust included, and `setup` keeps the user's own keys in Downshift's entry (`#584`).
- `WebFetch` and `mcp__*` results are no longer cut for a subagent that has no tool to run `downshift retrieve`, such as Claude Code's built-in `web-fetch` agent or a definition whose `tools` list names no shell: the cut text was lost to it. The exec log records these results as `no_retrieve` (`#594`).
- The Codex hook approves a git command only when git itself would read it as a command that reads: abbreviated `fetch` options, words after `--`, `config` flags after a name and `grep` flag values are now read the way git reads them. In doubt the hook answers nothing and Codex asks as usual. Cursor uses the same check for its rewrite (`#589`).
- In Claude Code's auto mode, shell commands stay as written, so the approval check sees the command the agent wrote; the output is cut after the run instead (`#592`).
- A cut search output keeps the match and whole paths, a directory shared by every row is printed once, and tables and listings are no longer folded as if they were logs; the size limit still applies (`#594`).
- `report` charges a Codex MCP connection only for what Codex loads at the start of a session, and the uncut-output step no longer counts runs that are left whole on purpose (`#594`).
- On the light theme of the browser page, status pills are a pale tint with dark text (`#586`).

## [0.42.5] - 2026-12-23

### Added

- Added `gemini-helium` (`mid`) and `gemini-4-neon` (`frontier`) entries for `opencode` in the embedded catalog, matching neighboring Google Gemini entries (`#581`).

### Fixed

- Kept each harness's `<harness> mcp registered` check inside its own `downshift doctor` section (including OpenCode via `bridgeEvidence`) instead of listing other harnesses under `claude-code`, and prevented duplicate rows when filtering with `--harness` (`#580`).
- Excluded `resolved` and `child_ended` lifecycle rows from `last decision` in `downshift doctor` so they no longer mask the latest real routing decision while still updating `last hook event` timestamps (`#580`).
- Added a deterministic model-ID tie-breaker to `models list` so rows sharing a harness and tier never shuffle across runs (`#581`).
- Rechecked cached `unranked` discovery models against the embedded catalog in `models.Resolve`, preserving provider `efforts` while skipping `gateway: true` models, models with an explicit provider `tier`, and `explicit_only`/`shadow` entries (`#582`).

## [0.42.4] - 2026-12-22

### Changed

- Trimmed always-loaded steering assets (`compact-steering.md` and `agent-triggers.md`) by 47.8% (`3,497 B` → `1,825 B`) and updated the outdated shell-rewrite hook wording while keeping all required invariants (`#578`).

### Added

- Support for `go -C <dir>` and `go -C=<dir>` in `execwrap`, covering allowlisting and read-only checks for `version`, `doc`, `env`, and `list`, while rejecting malformed, repeated, or unsafe `-C` forms and preserving `go tool`, `-http`, `-w`/`-u`, and write-flag refusals (`#578`).
- Fail-closed read-only `gh api` GET support using a strict allowlist of safe flags and validation of a single REST endpoint (rejecting unknown flags, `--cache`, `-H`/`--header`, `--hostname`, `--`, non-GET methods, write/field/input/browser flags, GraphQL, full URLs, and double-encoded paths) (`#578`).

## [0.42.3] - 2026-12-22

### Fixed

- The Codex tab no longer shows another conversation when the app names none: it says that it has no conversation yet (`#576`).
- The Codex tab finds the agents of a conversation resumed more than a week after it began (`#576`).
- When a refresh fails, the Codex tab stops saying `LIVE` and gives the time of the figures it still shows. A failed start is tried again (`#576`).
- The details of an agent in the Codex panel name only the model that ran. They also gave it as the requested model, which Codex's logs do not say (`#576`).
- `downshift doctor --verify` no longer takes a command wrapped by hand as proof of the shell hook, where the harness has one (`#576`).
- The test suite passes when it runs inside Codex or another harness (`#576`).

## [0.42.2] - 2026-12-22

### Changed

- Reduced the vertical spacing between agents in the Codex desktop tab (`#574`).

## [0.42.1] - 2026-12-22

### Changed

- `downshift setup` says that the Downshift tab of the Codex app joins the shortcuts once you open it, instead of asking you to pin it (`#571`).
- The Codex tab uses the colors of the Claude Code panel: its green for what is live, Claude's orange for savings and warnings. The light theme has darker shades of them, so text stays readable (`#572`).

### Removed

- `mods/codex-monitor`, the macOS app with a band in the menu bar and a floating pane beside Codex: the tab inside the Codex app replaces it. If you built it, quit it and delete `dist/Downshift Monitor.app`. `downshift panel` stays for the terminal (`#572`).

## [0.42.0] - 2026-12-22

### Added

- The Downshift panel opens as a tab inside the Codex desktop app: agents, tasks and tokens saved of the conversation it is open in, refreshed every 3 seconds. It comes with the MCP server `downshift setup` already registers, so there is nothing to configure: open the app again, choose + and … in a conversation's side panel, and pick Downshift. Setup says where it is; pinning it is one step in the app (Customize). The tab adds nothing to the model's context (`#570`).

## [0.41.8] - 2026-12-22

### Fixed

- The floating Codex pane follows a Downshift update by itself. Its background process kept the version it was opened with, so it could show an old version and offer an update older than the one installed. If the installed binary does not start, the pane says so and keeps working; `downshift panel` in a terminal asks to be opened again. A pane opened before this version must be reopened once (`#567`).
- A cached release older than the installed version counts as out of date and is read again, instead of hiding a newer release for up to 24 hours (`#567`).
- Hardened Claude Code discovery: `claudeBin` now gates `CLAUDE_CODE_EXECPATH` and `exeOf(CLAUDE_PID)` on `trustedBinaryFn(p)` and rejects Linux ` (deleted)` paths; `processExe` invokes `/bin/ps` with a 2 s timeout and `LC_ALL=C` env (`#568`).
- Fixed Antigravity `StrictModelName` downshifts on mixed Claude + Gemini accounts by preferring candidates with non-empty `Native` within the same tier, and kept `ProviderID/` in OpenCode `sessionModelID` on cache miss so `sameProvider` holds across unlisted providers (`#568`).
- Rejected `AllowlistProvider` and `9router` prefixes in `discovery/inherit.go`, kept provider identity in `groupKey` when `Family` is empty, appended `.exe` on Windows in `resolveAntigravityBin`, normalized `session.ClientKey`, preserved `claude-code@*` cache entries when `CLAUDE_PID` is set, and added `./internal/discovery/` to cross-OS CI `test-os` (`#568`).
- Closed Codex `ContextTokens()` FIFO/symlink bypass (`SpawnedFromSubagent()` first, `.jsonl` + `Lstat`/`f.Stat` `IsRegular()`), deduped non-transcript `childend.Record` usage by `agentHash`, fixed `mods/downshift-agents` `spawnDenied` deleting settled agents via `pendingResume`, returned `{}` on oversized Antigravity `PreInvocation` payloads, capped panel peak tokens at `contextpeak.MaxTokens`, rejected positional args on `capsule`, and updated `capsule.LatestSession` to check `storedSize` across `Kept` + `KeptIDs` (`#568`).
- Fixed `playbook.Find` lookup by ID (`review-loop`) and duplicate rows in `playbook list`, fixed `evalrun` Windows `stepJob.assigned` race / read-only file cleanup / cancelled-`ctx` short-circuit, handled inline `#` comments / empty YAML literals / bounded single-open reads / `--project` validation in `contextbudget` (`#568`).
- Enforced flat `PreInvocation` shape in `setup`/`doctor`, separated `AgentTypeHint` from `AgentDefaultTier` (`AGENT_TYPE_HINT`, after explicit `[tier=...]` hints), rejected extra positional args on `models`/`context`/`learning` no-arg subcommands, extracted `doctor_types.go`, and moved `checkFixedContext`/`checkUnusedTools` after the per-harness loop to suppress orphan sections (`#568`).

## [0.41.7] - 2026-12-22

### Fixed

- `downshift doctor` finds the last hook event of a harness you use rarely. It read only the end of the event log, so a busy harness pushed the others out and doctor said their hook had never run, or left them out as inactive; it now names the age of the last event (`#565`).
- `downshift doctor` no longer warns when Downshift has not changed any model recently (`rewrite honored`): keeping the model that was asked for is not a fault. It still warns when rewrites were made and none was honored (`#565`).

### Changed

- Updated dependencies, among them the MCP Go SDK 1.9.1 and Bubble Tea 2.4.1 (`#564`).

## [0.41.6] - 2026-12-21

### Fixed

- Two hooks that report the end of the same subagent at the same moment no longer record its usage twice (`#561`).

## [0.41.5] - 2026-12-21

### Fixed

- Antigravity: a subagent never gets a model name Antigravity rejects. Its field takes `flash_lite`, `flash`, `pro` or a display name, and Downshift could write a Claude model id there; that spawn now runs unchanged (`#559`).
- Antigravity and Claude Code: an id from your own `session-models.json` that the catalog does not know is no longer written into a spawn, since both harnesses reject it (`#559`).
- Claude Code: the desktop app and the terminal keep separate lists of detected models, so an older build no longer replaces the models of a newer one. A build that has no list yet is detected at its first spawn, and a manual `downshift models discover` still reaches every build (`#559`).

## [0.41.4] - 2026-12-21

### Fixed

- `downshift eval` runs each task in a separate throwaway repository instead of a worktree of yours: the agent's `git config`, branches and commits no longer reach your repository or the next repeat, and `git worktree prune` no longer runs there.
- `downshift eval` passes no `GIT_*` variable to the agent or the check, and a deleted `.git` no longer resolves to a repository around the temp dir.
- `downshift eval` measures the diff in a private index, so a check such as `git diff --exit-code` sees the agent's own state; a failed measurement is reported in `error` instead of as zero changes.
- `downshift eval` stops at Ctrl-C, reports `interrupted`, exits 130 and does not count cancelled or unstarted runs as failures; a git filter that hangs no longer delays the stop.
- `downshift eval` on Windows stops a command's whole tree with a Job Object instead of `taskkill` on an ended pid.
- `downshift eval` removes read-only directories, warns when a temp dir stays, checks `--out` before the first run, always prints the summary, and rejects an empty check command and a `timeout_s` outside 0-86400.
- `downshift doctor`'s `companion proxy` row says that something answers on the port, not that it is Headroom; the companions guide lists every `headroom` command Downshift runs.
- `downshift capsule`, `session`, `session --pause`, `panel` and `watch` refuse an environment that names two different sessions (Codex started from a Claude Code shell) and ask for `--session`, instead of picking one; `capsule --session` accepts the hash prefix the compact marker prints and rejects a malformed id.
- The 200k context note on Antigravity is no longer lost when a spawn comes before `PreInvocation`; on Claude Code and Codex the context size resets after a compaction, and on every harness a subagent's own spawn no longer gets the orchestrator's note, and impossible token counts are dropped.
- `downshift context-budget` follows imports through dot directories and absolute paths, parent directories, `CLAUDE_CONFIG_DIR` and `CODEX_HOME`, nested commands and agents, and the Cursor and Antigravity rule files as documented; a category a harness does not declare prints `unknown` and stays out of the total.
- A stale context-peak or quota lock has a single new holder, a read-only state directory no longer adds about 200 ms to a spawn, and a FIFO in place of the state file no longer hangs it.
- The agents pane restores an agent after a denied resume and keeps its highest peak across resumes; the child-end note also appears when the peak first crosses the threshold on a later stop.

### Changed

- The context size is read from the end of the transcript and stops at the first valid row, and the Antigravity panel reads only what was added since the last refresh.

### Added

- Reason code `CONTEXT_PEAK` on the spawn's decision where the context note cannot reach the model (Codex).

## [0.41.3] - 2026-12-21

### Added

- OpenCode: Claude and GPT models listed through another provider, such as GitHub Copilot, now have a tier, newer versions included. Fable and Astra stay manual choices.

### Changed

- A spawn stays on its own provider: when a harness lists `provider/model` ids, a tier choice never moves it to another provider's account.

### Fixed

- Model detection finds a harness whose CLI is not on PATH: the OpenCode desktop app's own CLI and the default install directories of OpenCode, Cursor, Antigravity and Claude Code (`#556`).
- The OpenCode listing no longer leaves a background server running (v2) (`#556`).
- Codex detection follows `CODEX_HOME`, and Claude Code on Windows asks the binary running the session (`#556`).
- An OpenCode spawn on another provider's Claude model is no longer always held on its original model.
- `downshift doctor` now groups all global checks first, renders each harness heading once in order of first appearance (preserving internal order and leaving `--json` unmutated), and skips orphan `security skill` sections for harnesses already in `Inactive` or `NotDetected` unless `--harness NAME` is passed explicitly (`#555`).

## [0.41.2] - 2026-12-21

### Fixed

- Claude Code models are detected without an API key: discovery asks the `claude` binary running the session, so a new release appears with the tier of its line and without a Downshift update (`#552`). The hook still writes the name the Agent tool takes (`opus`, `sonnet`).
- On every harness, a list older than the session's own model is refreshed at the next spawn instead of after 24 h, and a hint reported through the MCP server no longer postpones a real detection (`#552`).

### Changed

- Claude Code now normally has a detected list, as the other harnesses do (`#552`). Two effects: a tier floor you declared (`min_tier`, `raise_complex`) can lift a spawn, to Opus and not Fable; and the detected list wins over a `claude-code` list in `session-models.json`. To keep some models out, use `only.claude-code` in that file.

## [0.41.1] - 2026-12-21

### Fixed

- `downshift setup <harness>` now honors the harness argument: filters the wizard to the requested harness(es) with `ForceSelected: true`, skips step 1 via `Options.SkipHarnesses` (falling back to the harnesses step if none are selected), and hides Claude Code-only components (`plugin`, `mods`, `session-policy`, `you-should-know`) when `claude-code` is not selected (`#550`).
- `context-budget`, `models available`, `models discover`, `plan`, `eval-outcome`, and `panel` now reject unexpected positional arguments with exit `2` and actionable stderr hints instead of ignoring them or failing silently (`#550`).
- Updated `downshift retrieve` usage text and plain golden fixture from `[--context N]` to `[-C|--context N]` (`#550`).

## [0.41.0] - 2026-12-21

### Added

- Added doubt-filling `AgentTypeHints` for Antigravity (`research`: small, `downshift-economy`: small, `downshift-strong`: frontier) wired through `defaultTierFor` in `cmd/downshift/apply_core.go` only when a prompt is unsure (`!cls.Decisive() && cls.Complexity != core.Complex && len(risk) == 0`), keeping explicit models and `COMPLEX` prompts untouched.
- Handled Antigravity `PreInvocation` events in `downshift antigravity` with the strict `injectSteps[].systemMessage.systemMessage` schema for 200k orchestrator context-peak notes (deduplicated once per threshold band per session), and wired flat `PreInvocation` entries into `downshift setup` and `downshift doctor`.
- Added `downshift panel --harness antigravity` reading `~/.gemini/antigravity/brain` (overrideable with `DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR`) to render the latest root conversation, subagent tree, models, status, and verified `PeakContext` with symlink/traversal guards and isolated `sessionEnvs`.

### Fixed

- `downshift capsule` without `--session` now uses the session id the harness puts in the environment, instead of the newest session with stored output on the machine, which could list another open session's commands. Without any id it still falls back to the newest session and says so (`#547`).

## [0.40.0] - 2026-12-21

### Added

- `downshift setup` recommends Headroom and a code-graph indexer (Graphify) when they are not on PATH; it prints the install command and never installs them (`#546`).
- `downshift doctor` warns when Headroom is recorded but its local proxy does not answer (one GET to `127.0.0.1`, no redirects), and shows which code indexer is on PATH (`#546`).
- `downshift context status` shows Headroom's own savings from `headroom savings --json` on a separate line, tokens only, not added to Downshift's totals (`#546`).
- Companions guide: "The full stack" (routing, compact, code indexer, Headroom) and a code-graph indexer section; combined savings pending a benchmark (`#546`).
- `downshift session --panel` exports `peak_context_tokens` per spawn and `context_peak_threshold`, and the `downshift-agents` Claude Code pane renders the verified peak (`ctx 212.4k`, `!` over threshold) in terminal, desktop, and Details views (refreshing `toolUseKey` on resumed agents and hiding the inline badge on ultra-narrow terminals).
- Antigravity `Event.ContextTokens()` reads `PLANNER_RESPONSE` token counts from the bounded tail of `transcript.jsonl` to track 200k context-peak bands without undocumented wire fields, and `downshift context-budget` includes `~/.gemini/config/GEMINI.md` alongside `~/.gemini/AGENTS.md`.

## [0.39.0] - 2026-12-21

### Added

- Context peak per agent: Claude Code subagents record their peak context in telemetry (`peak_context_tokens`), and the child-end line carries a note when it passed the threshold, and the orchestrator gets one note per 200k band when its own transcript grows past the threshold (`DOWNSHIFT_CONTEXT_PEAK_THRESHOLD`, default 200000; `DOWNSHIFT_CONTEXT_PEAK_NUDGE=0` turns both notes off) (`#544`).
- `downshift panel` shows each agent's peak context (`ctx 212.4k`, `!` over the threshold); Codex reads it from the rollout `token_count` (`#544`).
- `review-loop` playbook: implementer, an executable gate, then a fresh-context reviewer, a critic only for high risk, at most 3 rounds, never merges (`#544`).
- Experimental `downshift context-budget`: the fixed context each harness loads per session (instructions, rules, skills, agents, commands), against per-kind budgets (`#544`).
- Experimental compaction capsule: after a Claude Code compaction, SessionStart hands the model back the CCR outputs it still holds (`downshift capsule` prints it) (`#544`).
- Experimental `downshift eval`: deterministic agent evaluation in a throwaway worktree, gated by commands, with no LLM judge (`#544`).

## [0.38.1] - 2026-12-21

### Fixed

- Enforced `maxTier` on non-catalog fallbacks in `leastSessionModelAtOrAbove` and fell back to `d.Baseline.CurrentModel.Tier` in `downshiftTierCeiling` so `VerdictDownshift` never swaps sideways or upwards even when one session ID is unlisted.
- Added harness-agnostic `ModelPrefixes` on `quotamodel.Window` and populated prefix stems plus `EffortMap`-derived effort variants in `internal/quota/native_antigravity.go` so inherited/future models and `effort_map`-only entries match their quota pool.
- Stripped trailing effort suffixes in `catalog.lookupVersionEntry` so future versioned models with effort suffixes (e.g. `gemini-5-neon-medium`) resolve their line and pass `HarnessOwnsID` instead of triggering `HoldForeign`.
- Eliminated the 3-way TOCTOU race on expired `.reclaim` directories in `internal/quota/quota.go` via atomic `os.Rename` before `os.Remove`.
- Gated `appendCatalogWireModels` in `internal/discovery/antigravity.go` by reported providers and uncovered `native_name`s so Gemini wire models are not injected on Gemini-less accounts and `flash`/`pro` are not duplicated when already covered.
- Fixed Cursor `ccr-direct-unseen` double-counting between `preToolUse` and `beforeShellExecution`, and wired `postRunOn()` through `hookGetenv`.
- Replaced substring `IsWrapped` matching with quote-aware segment parsing (`UnwrapCommand`), added `\"` unescaping, fd-prefixed redirects (`2>`, `&>`, `2>&1`, `>|`, `<`), and clustered `sed -ni`/`-Ei`/`-ri` rejection in `internal/execwrap`.
- Replaced regex `tools.apply_patch(` matching with JS string/comment-aware scanning, recognized shell `apply_patch` in `turns_codex.go`, and added FIFO eviction + sequence tie-breaking in `missedsavings.reopenTracker`.
- Reserved budget for `reKeepLine` (`FAIL`/`ERROR`) lines in `CutDelimitedTable`, required all tokens in `isJiraExpand` to match Jira expand tokens (restricting single tokens to Jira-specific names), evicted oldest rollouts by mtime in Codex `metaCache` and `scanCache`, clamped future `Ended` timestamps in `agentpanel/view.go`, stripped `.cmd`/`.bat` with `PATHEXT`/`ComSpec` in `cli_exec.go`, and fixed whitespace untracked paths and `DOWNSHIFT_EXEC_DEPTH` in `cmd/devcheck`.

## [0.38.0] - 2026-12-21

### Fixed

- Restored Antigravity `TierSmall` (`flash_lite`) via catalog-driven wire metadata (`appendCatalogWireModels`) with no hardcoded model IDs in Go, blocked sideways/upward downshifts (`tier >= current.Tier`) in `internal/core/session_pick.go` and `session_select.go`, and removed cross-provider Gemini `native_name` (`"flash"` / `"pro"`) from Antigravity `claude-sonnet-5-5` and `claude-opus-5-5` (`#541`).
- Matched real `agy -p /usage` group names (`"Gemini Models"`, `"Claude and GPT models"`) to `Scope: "models"` windows with effort-suffixed model IDs (`id + "-" + effort`), and updated `quotamodel.Snapshot.Evaluate` so empty-model `quota status` evaluates model-scoped windows when no harness-scoped window is present (`#541`).
- Guarded stale `quota.json.lock` reclamation against concurrent TOCTOU removal via a sibling `.reclaim` directory lock and atomic `os.Rename` before `os.Remove` (`#541`).
- Coalesced `>>` redirects, added long search flags (`--regexp`, `--after-context`, `--before-context`, `--context`, `--file`, `--expression`) and attached `-e`/`-f` short-flag handling in `execwrap.StoreReads`, handled quoted/`.exe` paths in `IsWrapped`, and skipped prerun store-read tracking when `Advise != ""` or `!postRunOn()` (`#541`).
- Switched `missedsavings` reopen tracking from `StoreIDs` to `StoreReads`, tracked multiple keys per shared Codex `call_id` with cleanup on store hits, and scanned all `tools.apply_patch(` calls via `FindAllStringIndex` in `turns_codex.go` (`#541`).
- Preserved line order on delimited-table byte-budget cuts, restricted generic MCP `expand` pruning to Jira-style lists/tokens, evicted half of Codex `metaCache` at capacity instead of wiping all, ignored future `Ended` timestamps and stopped ticking zero-`Ended` finished agents in `agentpanel`, and hardened Windows/AGY env allowlisting in `internal/discovery/cli_exec.go` (`#541`).

### Changed

- Updated local CI gates to run tests once through a shared cache (`#540`).

## [0.37.1] - 2026-12-21

### Fixed

- Stopped rewriting producer-only pipelines containing `sed` or `nl` in `internal/execwrap/policy_pipe_text.go` so downstream line selection/numbering reads full producer stdout verbatim and keeps markers intact (`#537`).
- Rejected unambiguous abbreviated long-option prefixes of `--open-files-in-pager`, `--output` (len >= 2), `--ext-diff` (len >= 5), and `--textconv` (len >= 5, keeping `--text`) in `gitGrepReadArgs` before `--`, alongside `-O` / `-O*` (`#537`).
- Prevented older unlisted model versions from inheriting a newer line's tier via `compareVersion(version, best.version) <= 0` in `internal/catalog/catalog_version.go` (`#537`).
- Made `Catalog.IsExplicitOnly` consult `lookupVersionEntry` when `EntryFor` misses (non-gateway IDs) so new unlisted versions of `explicit_only` lines remain protected (`#537`).
- Advanced `r.Edit` on subagent tools and non-read-only shell commands, protected `updateReopen` with `sync.Mutex`, `paths.PrivateDir`, and cross-platform `telemetry.LockFile`, and gated `reopen(in)` behind `postRunOn()` (`#537`).
- Recognized Codex `tools.apply_patch(...)` inside `exec` JS and shell `apply_patch` commands as edits in `internal/missedsavings`, and deduplicated closed turns in resumed sessions under `--dedup` (`#537`).
- Transitioned agents with a non-zero `Ended` timestamp from `Running`/`Stale` to `Completed` and excluded them from `live` / `Active` in `internal/agentpanel/rules.go` (`#537`).
- Cleared `q.Context = 0` when `downshift retrieve` is called with `-C N` and no `--grep` so output stays verbatim and the 32 KiB unfiltered hint fires (`#537`).
- Ran `agy -p /usage` through discovery's spawner with an env allowlist and 2 s `WaitDelay`, stopped appending synthetic `flash_lite`/`flash`/`pro` aliases in Antigravity discovery, scoped Antigravity usage pools to catalog models (`Scope: "models"`), and pruned stale `quota.json.lock` directories older than 30 s (`#538`).
- Added `execwrap.StoreReads` and shared `postrun.StoreReadsAfterRun(caps)` so each CCR store read is netted once across harnesses, and pruned orphaned `.json.lock` files in `reopen-cuts/` (`#538`).
- Preserved non-row and error lines (up to 50 lines / 4 KB) on delimited-table cuts and restricted generic MCP `expand` pruning to Jira's string field (`#538`).
- Extended `doctor` exec-event scanning to the full 30-day window (bounded to 64 MiB), throttled `panel` full reports to once per minute with >64 KiB `--stream` lines, made Codex roster re-read grown rollouts with bounded caches, and cleaned up `codex-monitor`/orchestrator docs (`#538`).
- Bootstrapped Kiro model discovery without requiring a prior KiroCrew cache (`#532`).
- Fixed automatic discovery recovery after future-dated cache entries (`#530`).
- Updated all CodeQL analysis steps to `v4.39.7` together (`#531`).

## [0.37.0] - 2026-12-20

### Added

- Automatic Antigravity model discovery via `agy --output-format json models` (`internal/discovery/antigravity.go`, registered in `discovery.Defaults()`) with trusted-binary checks and effort-variant collapsing into family IDs (`#527`).
- Antigravity catalog entries and metadata: `gemini-4-neon`, `gemini-pro-orchestrator`, `claude-sonnet-5-5`, `claude-opus-5-5`, `native_name` mappings, `gemini-3.5-flash-lite` alias, `gemini-4-carbon` efforts (`#527`), and `gemini-helium` (`tier: mid`, `native_name: flash`, `efforts: low/medium/high/xhigh`, `#528`).
- Fail-closed `antigravity-usage` quota parser for `agy -p /usage --output-format json` with `gemini-5h` / `gemini-weekly` headroom window roles (`#527`).
- CLI quota collector `quota.CollectAntigravity`, `downshift quota collect --harness antigravity` (`cmd/downshift/quota_collect.go`), and fail-open detached background quota refresh (`maybeRefreshQuota` in `cmd/downshift/quota_refresh.go`, deferred from `runHookAdapter`) (`#528`).
- Antigravity transcript token calibration reader `antigravity.ReadTokenSteps` (`antigravity-jsonl` under `.gemini/antigravity/brain`) with `Model` attribution, model-switch off-chain detection, `transcript_full.jsonl` deduplication, symlink rejection, and 8 MiB line cap, plus `ParseShellEvent` wiring and parity updates (`compaction: partial`) (`#527`).

### Fixed

- Antigravity hook now routes flat top-level `invoke_subagent` / `spawn_agent` payloads alongside legacy `Subagents[]`, refuses non-spawn tools carrying a `Subagents` array via `isSubagentTool`, and reads parent `modelName`, `TypeName`, and `transcriptPath` (`#527`).
- `downshift doctor` now treats harnesses with recent `exec-events.jsonl` hook rows as active instead of reporting them `inactive` (`#527`).
- `parseAntigravityUsage` skips untouched `0%`-used rolling windows without `reset_time` when active windows carry a `reset_time`, so `quota status` reports `available` / `exhausted` instead of `unknown` while keeping partially used buckets without `reset_time` fail-closed (`#528`).

## [0.36.0] - 2026-12-20

### Added

- Semantic pruning and session deduplication for `WebFetch`/`Fetch` outputs (`compressor.PruneFetch`, `VerboseKindFetch` in `postrun/verbose.go`) across HTML, Markdown, JSON, and plain text while preserving structure (`#525`).
- Rare-MCP fixed-context audit (`fixedcontext.RareMCP`, `StepRareMCP` in `internal/accounting/next_steps.go`, wired in `cmd/downshift/next_steps_*.go`) flagging heavy MCP tool definitions rarely called across sessions, sharing `collectMCPUsage` and `sortMCPByChars` with `UnusedMCP` (`#525`).
- Automatic base64 blob elision (`elideBase64`, runs >= `minBase64Run`) inside generic MCP payloads (`mcp_prune_generic.go`) and fetch outputs (`fetch_prune.go`) (`#525`).
- Session deduplication for untruncated repeated `Grep`/search content outputs via `seenReadWith` (`internal/postrun/search.go`) (`#525`).

### Changed

- Tightened `SearchBudget` from `12 KiB` to `8 KiB` in `internal/postrun/search.go` (`#525`).
- Unified MCP and fetch deduplication through `dedupVerbose` in `internal/postrun/verbose.go` and removed unused `MCPServerUsage.Calls` (`#525`).

## [0.35.0] - 2026-12-20

### Added

- Safe last-segment pathspec globs for read-only `git` inspection commands (`git status`, `git diff`, `git log --`, `git show --`, `git ls-files`, `git grep`) in both `execwrap.Decide` and `execwrap.ReadOnly` across every harness (`#523`). `git log` and `git show` require wildcards strictly after `--`; `git add`, `-C` globs, and write flags (`--output`, `--ext-diff`, `--textconv`) stay refused.
- Safe stdin-only `sed -n <range>p` and `nl` pipe filter stages (`ValidSedPipeRange`, `ValidNlPipeArgs`) in `execwrap` and `postrun/piped_family.go` (`#523`), keeping file operands, in-place/substitution scripts, `-w 0`, and regex styles refused.

### Changed

- Large `Read` middle-cut hints (`buildReadCut`) now lead with `downshift retrieve <arg> --grep RE -C 3 (or --lines A:B)` and cap the suggested `Read(offset=..., limit=...)` to `min(omitted, 120)` instead of suggesting all omitted lines at once (`#523`).

## [0.34.1] - 2026-12-19

### Changed

- `readDedupTTL` (shared with `seenRead`) raised from 10 minutes to 1 hour to avoid re-sending unchanged files across longer sessions (still verified by mtime, size, and content hash).
- Large `Read` middle-cut budgets (`readHeadBudget`, `readTailBudget`) tightened from `8+8 KiB` to `4+4 KiB`, keeping head and tail verbatim for edits while saving up to 8 KiB more per large read (`retrieve --context` covers middle slices).
- `mcpDocAllowlist` extended with common static/read-only MCP doc, file, and metadata tools (`get_doc`, `get_page`, `confluence_get_page`, `get_file_contents`, `get_table_info`, `search_docs`, etc.), still strictly requiring identical content hash on hit.
- Generic MCP JSON pruning now accepts >=8% savings on payloads >=2 KiB (keeping 15% for 1..2 KiB and 20% for 512 B..1 KiB), instead of discarding 10–14% real reductions.

## [0.34.0] - 2026-12-19

### Added

- `PruneMCPPayload` prunes MCP outputs across all harnesses without requiring the `mcp__` tool-name prefix (wired in `postrun/verbose.go` for `VerboseKindMCP`), while keeping `PruneMCP` compatible.
- Safe generic MCP boilerplate keys extended (`expand`, `_expandable`, `avatar_urls`, `iconurl`, `icon_urls`, `gravatar_url`, `selflink`, `self_link`), keeping all protected keys intact.
- `retrieve` supports `--context N` / `-C N` (CLI), `context` (MCP schema), and `Context` (`ccr.Query`) to include surrounding lines around `grep` matches without duplicating overlapping windows.
- Large unfiltered `retrieve` hints (>16 KiB appended to MCP output; >32 KiB printed to CLI `stderr` keeping `stdout` clean) guide agents toward `--grep -C`, `--head`, `--tail`, or `--lines`.
- `downshift discover` counts, per harness, the cut output read back without `downshift retrieve`: bare reruns of a cut command with no file edit in between, and reads of a CCR store file (`reopen` in `--json`). `internal/missedsavings` is no longer frozen (owner decision, 2026-12-17).
- Cut output the agent reads back without `downshift retrieve` is subtracted from the saving: a bare rerun of the cut command (same command before its first pipe, within 30 minutes, no file edit in between) and any read of a CCR store file (`ccr/<id>.txt`). Claude Code nets the exact bytes after the run; every other harness nets a store read before it runs.
- `downshift discover` gives the uncut output size of each skip reason and refusal stage (`skipped_bytes`, `skipped_by_reason_bytes`, `skipped_by_stage_bytes` in `--json`), so the refusal that leaves the most output uncut is named first.

## [0.33.20] - 2026-12-16

### Added

- `only` in `session-models.json` keeps routing on the models you choose, per harness, as exact ids or patterns (`"codex": ["gpt-6*-sol"]`). It filters whatever list the harness offers (payload, discovery, file or the Claude Code catalog stand-in), never adds an id, and holds routing when nothing matches. It runs in the shared plan, so every harness gets it; `models available` lists only the kept models and names the hidden ones.

## [0.33.19] - 2026-12-16

### Added

- `models discover` routes models the harness offers before the catalog lists them. A model with no catalog row takes the tier of the model it succeeds: the one the harness says it replaces (Codex's `upgrade`), or an older version of the same id (`gpt-6.2-sol` after `gpt-6.1-sol`). Only the newest version of a line is routed. On a real Codex account the frontier target went from `gpt-6.1-sol` to `gpt-6.2-sol` and the mid tier gained `gpt-6.1-terra`; `explicit_only` rows pass nothing on, so the `astra` line stays out.
- `models available` marks a model whose tier was inherited (`[tier of <id>: successor|line, not in the catalog]`, `inherited_from` and `inherited_via` in `--json`), and the doctor `session list` row counts them.

## [0.33.18] - 2026-12-15

### Added

- `downshift stats` says how many file reads went through the shell instead of the harness's read tool, and how many `gh --json` results were printed without a filter (`--jq`, `--template`, a pipe into a program or a file). Reads come from rows already logged; the `gh` count starts with rows written by this version, as a fixed code in `exec-events.jsonl`, never command text.
- `downshift discover` counts Claude Code's advisor calls (`/advisor`): calls and tokens per advisor model, read from `usage.iterations[]` where the provider reports them apart from the message totals. On a real Sonnet session with an Opus advisor, two calls re-read 131k input tokens uncached at Opus's rate, none of them in the message totals.
- A Claude Code subagent's usage record carries its advisor calls (`advisor`: model, calls, tokens), apart from its own token fields, and the child-end line names them. A real subagent's one Opus advisor call re-read 58k input tokens uncached; the child's cost used to leave it out.
- The routing view (`report`, `stats`) adds a subagent's advisor calls to its billable tokens, never as tokens below the session model, and weighs them at the advisor's tier on both sides of the quota estimate, so they raise the spend without moving the estimated saving. The report notes the calls under the routing table (`advisor_calls`, `advisor_billable` in JSON).

### Fixed

- `git show REV:path` over the balanced threshold is cut like any other file read. It was cut as a diff, which has no hunk to shorten, so the whole file reached the model. The original stays in CCR.
- A delimited table (`a|b|c` or tab-separated rows) printed by a command no family covers no longer loses rows from its middle. Up to 16 KiB it is shown whole; a larger one keeps its first rows, a count of the rest and the `downshift retrieve` id. CI logs (`gh run view --log`) are still cut as logs.

## [0.33.17] - 2026-12-15

### Added

- `downshift panel`: the band and pane of the Claude Code `downshift-agents` mod for Codex, which has no mod API, with the same rules and copy (`internal/agentpanel`). The Codex adapter reads the conversation's subagents (parent, depth, role, task name), their start and end, and the latest `update_plan` from Codex's own rollouts, never message text. `--bar`, `--json`, `--stream`, `--all`, `--details`, `--once`. Codex only; the other harnesses are listed in the harness matrix.
- `mods/codex-monitor`: a macOS app with the band in the menu bar and a floating pane beside the Codex app, drawing `downshift panel --stream`.
- The Compactor's savings are split by harness and model (`by_model`), and Codex exec rows carry the session model.
- An o200k token audit gate in CI (`scripts/bench-proof/token_audit.py`, `token-audit.yml`).

### Fixed

- A token calibration applies only to the harness and model it was measured on: a legacy Claude Code calibration no longer scales Codex rows.

## [0.33.16] - 2026-12-14

### Added

- `downshift discover` reports how the main session's turns that edited code ended: the last recognised test, lint or type check after the last edit passed (`verified`), failed, did not run (`unchecked`), or has no result in the transcript (`unknown`), per harness, for Claude Code and Codex. The check allowlist moved to `internal/checkcmd`, so the subagent verification and these verdicts count the same commands.
- The same `downshift discover` line gives the median and 90th percentile of lines added to code files per edit turn, so the size of each turn's change can be compared over time.

## [0.33.15] - 2026-12-14

### Changed

- A Read result is cut from 32 KiB, not 64 KiB. The raw text is stored in CCR first, the 8 KiB head and tail stay verbatim, and a read-back is netted as before.
- Git object progress (`Counting`, `Compressing`, `Writing`, `Receiving objects`, `Resolving deltas`, with or without the `remote: ` prefix and the sideband erase-line) folds to its last frame, so a pushing run over a terminal-style stream compacts. Any other line, a danger word or a nonzero exit keeps the raw output.
- A patch log (`git log -p`, or a show of several commits) no longer stays raw because a danger word sits in a later commit's message. On 160 real outputs from this repository, 40 were refused for that reason and none now are. A danger word on the commit line, a header or any stray line, and a nonzero exit, still keep the raw output.

### Fixed

- A `downshift compact --harness=<name>` run (the form the steering setup writes for Codex, Cursor, KiroCrew and other harnesses whose hooks cannot rewrite the shell) takes the session that harness exports in its declared session variable. Its savings now count for that harness and session in `report` and `session`, the same session its installed steering is charged to; before, they landed under "direct calls, no session" and `session` showed none of them.
- MCP tool cuts no longer claim savings for the info tools (status, providers, ...): trimming their own envelope is not a saving, so only cuts of worker output (`collect`, `diff`) count. A cut row now carries the caller's harness and session, like the added rows, and counts for that session.
- The all-time report window shows the same added-context coverage note and missing-cost estimate as 7d and 30d, so an all-time net is no longer overstated silently.
- Hooks now record the transcript directory of their session (`transcript-roots.json` in the state directory: directories only), and the honor check and `downshift discover` read every recorded root. Sessions run by Claude Desktop under their own `CLAUDE_CONFIG_DIR` no longer leave their cuts "unverified, no transcript" when `report` runs from another environment.

## [0.33.14] - 2026-12-14

### Fixed

- The post-run honor check also reads the transcripts under `CLAUDE_CONFIG_DIR`, so a Claude Code instance with its own config directory (a second account) no longer leaves its cuts "unverified, no transcript" and subtracted from the net. On one day of real data the net went from -128k to +289k tokens, with 98% of post-run cuts verified instead of 28%.
- `downshift discover` also reads the Claude Code transcripts under `CLAUDE_CONFIG_DIR`, so the missed-savings scan covers a second instance's sessions too.
- A cached "not found" verdict now yields to a later "honored" one. Finding the emitted text is direct proof; "not found" can come from a read that missed where the session went on.
- Codex steering is keyed on `CODEX_SESSION_ID`, the root session id the hook payload carries, not `CODEX_THREAD_ID`: in Codex's child agents the thread id differs, so a `downshift compact` run there charged installed steering a second time.

## [0.33.13] - 2026-12-14

### Fixed

- `doctor`'s `plugin hooks` row no longer warns that the plugin lags behind the binary when the plugin already holds the binary's release (its CHANGELOG's newest release is at or above the binary version): the marketplace installs the newest commit, often ahead of the last tag.
- A search whose matches hold `error`, `fail`, `panic`, `warning`, `exception` or `fatal` (a `grep -rn error` pipeline) is now grouped by file like any other search, every row kept whole; before, it passed uncut as "no compressor".

## [0.33.12] - 2026-12-14

### Fixed

- Each `providers` MCP result is logged as an `added_mcp` row with `Part: providers` (byte count only); the missing-cost part estimates only spawns with no measured call, labelled `providers results (estimated, unsized)`. Before, measured results were also estimated, counting them twice.
- Codex declares `SessionEnv: CODEX_THREAD_ID`, so a `downshift compact` run on Codex charges installed steering once per thread without `--session`.

### Changed

- `harness-matrix.md` documents that Codex code-mode `exec` carries the shell command inside JavaScript, so no hook can rewrite it; a test pins that `exec` is not treated as shell.

## [0.33.11] - 2026-12-14

### Fixed

- The MCP fixed-context row on a harness that defers tool schemas (Claude Code, new `MCPDefersToolSchemas` capability) charges the instructions and tool names, not the full init payload; other harnesses keep the full charge.
- The MCP server no longer writes a fixed-context row it cannot attribute to a known harness; a known harness with no session id (Codex) still pays.
- Harnesses without hooks are charged their installed steering once per session, from the first `downshift compact` run that carries a session (`--session` or the harness's declared session variable), sharing the hook paths' per-session marker.
- The missing-cost estimate includes the `providers` tool results (spawns x model list plus envelope) where Downshift's MCP server ran; still an estimate, never subtracted.
- Read results split image (base64) bytes from text: the size classes count text only and images get their own report line (`image_bytes`, `read_image_bytes`). Older records are unchanged.

## [0.33.10] - 2026-12-12

### Fixed

- `report` now states the post-run check date from the verdicts actually kept (a final verdict reused from an earlier check keeps that check's time), so it matches `stats`, `session` and `export` instead of overstating freshness.
- A compaction on Claude Code charges the MCP server instructions again only from the session's own stamp, never from another session's newest one; `/clear`, which starts a new session id, keeps the fallback.

## [0.33.9] - 2026-12-12

### Added

- `doctor` has an `mcp servers` row: it warns when a Downshift MCP server still in use was started by an older binary than the installed one (read from the instructions stamps, which now also hold the writing release's version), with the fix "restart the harness sessions so their MCP servers run the new binary".
- The missing-cost estimate gains an "MCP results" part when Downshift's MCP server answered but the log has no `added_mcp` row: sized only from the measured `mcp_tool` bytes, the calls with no logged byte count named as unsized (`missing_cost_unsized`), never guessed or subtracted.

### Changed

- Shorter skill, agent and command descriptions, with every trigger phrase kept: the plugin's listing, which Claude Code pays in every session and again after `/clear`, drops from 5,268 to 3,134 bytes (-40%). A test caps a fresh install's listing (setup skills plus plugin, now 4,081 bytes) at 4,490.

## [0.33.8] - 2026-12-12

### Added

- `report` opens with one headline line (and a `headline` object in `--json`): net tokens and bytes for the window, the share of post-run cuts verified against the transcript, and the not-yet-logged own-context estimate.
- `report`, `stats` and `export` accept `--days 7` and `--since 2w` (space form) as well as `--days=7`.

### Changed

- Next steps: the `[tier=small]` delegation step says its gain is quota (rate-limit units), not tokens; the deny-unused-tools step names the sessions observed and how to re-allow a tool; the unused-MCP step says how to enable it again. The missing-cost note says when most of the estimate comes from sessions logged by an older Downshift (`missing_cost_older_bytes`), which shrinks as they leave the window.
- The "No row yet" note names the harnesses that owe the fixed context (`fixed_context_owed_by` in JSON), so rows on one harness are not reported as missing everywhere.
- Codex and OpenCode subagent context loads are documented from their source (harness matrix); no new per-spawn charge, as a child may already be charged as its own session.

## [0.33.7] - 2026-12-12

### Fixed

- On Codex, hook text that reaches the model is now netted: `additionalContext` and stderr on a block (read in openai/codex `codex-rs/hooks/src/events/pre_tool_use.rs`). Before, Codex declared no context channel and counted 0. Subagent reloads stay uncharged until verified.
- On Claude Code, Downshift's own fixed context (steering, skill and agent listing, MCP instructions) is charged again after `/clear` or a compaction, when the harness rebuilds the context: one row each with `scope: clear` or `scope: compact`, written by the SessionStart hook. A new session id after `/clear` is not charged a second time by its first hook, and the missing-cost estimate counts these rows as covering the session.

## [0.33.6] - 2026-12-11

### Added

- `doctor` prints Downshift's disk use in the state dir (size and file count); it warns only above 500 MB.

### Fixed

- A post-run cut is logged only once the hook's answer is on stdout, and when the adapter could not carry the replacement the row says nothing was cut (emitted = raw). Before, the row was written before the answer was built, so a failed encode or write counted a cut the model never got; only `report`'s transcript check caught it, not `stats` or the session panel.
- The missing-cost estimate is scoped per session: a session is covered only by its own fixed-context row, so one logged session no longer hides every older one. It now includes the skill and agent listing, and the "MCP results" check also fires on plan or delegate calls in telemetry. The text says "estimate" instead of "upper bound" (the JSON keys keep their names). The MCP instructions stamp is refreshed when a spawn reads it, so a long session keeps it past 14 days.
- `doctor`'s MCP probe no longer logs added-context rows or a stamp: it showed as costs that never reached a model and cleared the "no row yet" check.
- "Steps you followed" no longer claims a gain from a stale before or a quiet week: while a step applies its before is refreshed to the latest 7 days, "stopped applying" is decided on a fixed 7-day window independent of `--days` and needs the step's minimum activity, and the block says it is a before/after with no control for other changes.
- The program name on shell rows records `script` for user scripts (script extension, relative path, or a path outside the system bin dirs) and skips the values of wrapper flags (`sudo -u`, `env -C`, `timeout 5`, `nice -n`…), so a script or argument name no longer reaches the log.
- The uncut-output step no longer reads as two added figures ("…; of that, X in N runs had no compressor"), the `report` text table shows the `unknown (direct/MCP)` row so the rows add up to the headline, and `stats` says its net is provisional until `report` verifies the cuts.

## [0.33.5] - 2026-12-11

### Added

- `report` measures the Next steps you followed: when a step is shown it records the step's own metric over the 7 days before (numbers only), and once the step stops applying it compares an equal window after, per session or per turn, under "Steps you followed" (`followed_steps` in JSON). It says "too little data" under a minimum and "not attributable" when two steps of the same area stopped applying together. Not in `session`.
- Shell rows record the program name (`p`: basename of the first program, no arguments or paths), and the uncut-output step names the top programs among runs with no compressor.
- A compressor groups `grep -n`/`rg -n` output with context lines (`-A`/`-B`/`-C`) by file; the original stays in CCR.

## [0.33.4] - 2026-12-11

### Added

- Claude Code subagents are charged for Downshift's MCP instructions too: the MCP server records only their byte count at its first `tools/list`, and the per-spawn fixed-context row adds it (capability `SubagentLoadsMCPInstructions`). Tool definitions stay charged once per server.
- When a data-quality check says Downshift's own costs have no rows yet (older hook binary, no fixed-context or MCP rows), the report prints an estimated upper bound of what is missing beside the notes, and `--json` carries `missing_cost_upper_bytes` and `missing_cost_parts`. It is never subtracted from the measured net.
- The name and description lines of Downshift's own installed skills, agents and commands are netted on Claude Code, once per session (`added_fixed_context`, `part: listing`; capability `ListsSkillDescriptions`). About 1.7 KB for the six skills setup writes, about 5.3 KB through the plugin.

### Fixed

- The uncut-output Next step no longer counts runs with no compressor as a command family: it shows them apart and says no compressor exists for them. It skips direct rows, sizes post-run rows at the harness limit like the rest of the report, and sits under "Not measured here, or quota rather than tokens:".
- Report and `stats` labels say that the COMPACTOR line, Net and `tokens_saved_estimate` add every harness row plus direct runs, and that the direct row holds every run typed or scripted outside a hook. No figure changed.
- A harness that declares no output limit (Cursor, Kiro, KiroCrew, Antigravity) and `mcp_tool` rows are measured against the strictest limit known for that kind of output, like unnamed direct runs, instead of the whole raw output, so their savings are not overstated.
- Every file Downshift writes now has a purge policy that runs even when the writer is idle. A shared sweep, at most once an hour from the hook runner and SessionStart (any harness), expires the output store and samples, dedup records, session markers, the compaction log, per-session sensor totals (30 days, 500 sessions), the compressor learning store (90 days, 1000 entries), `report --clear` backups (30 days), desktop view snapshots (TTL, 20 MiB), pause flags (12 h), the probe log (14 days), and Downshift's own temp files left by a crash (24 h). Table in docs/guides/config.md ("Storage and purge").
- Smaller log caps: routing telemetry and main-work logs rotate at 20 MB with 3 backups (was 100 MB × 10), exec logs keep 3 generations of 10 MB (was 6, still over 30 days of history); rotated files older than 90 days are deleted. The monitor log (`agents.jsonl`) now rotates.
- Leftovers of old versions in the state directory are removed: old binaries under `backups/downshift-v*`, `diagnostics/`, `mode.json`, `adapt-memory.json`, `scores-refresh.lock`, `session-models.json.bak-*`; setup backups older than 30 days unless they are the newest copy of a path.
- `doctor` lists worker worktrees that are merged or older than 14 days, with the `git worktree remove` command; they are never deleted automatically.
- Tests no longer leave a temp directory per run (child `go` commands wrote a read-only module cache under the test HOME).

## [0.33.3] - 2026-12-11

### Added

- Next steps says which steps save tokens: each step carries a `kind` (`tokens`, `quota` or `unmeasured`), token-saving steps come first, and the rest sit under "Not a token saving (quota or unmeasured):". Delegating main-session work to a small tier is `quota`; running commands outside a pipe and lowering effort are `unmeasured`.
- A Next steps entry for the largest outputs Downshift did not cut: per harness, the top three command families by bytes the model saw uncut in the window (shown from 1 MiB), with `downshift learning suggestions`. Family names only; it is the size of what passed, not a promised saving. In `report`, not in `session`.
- Each row records the Downshift version that wrote it (`w`). When hook rows of the last 24 hours come from an older version than the one printing the report, or carry none, the data-quality note says so and names the fix (`downshift update`, then a new session); `hook_writers` in `--json`.

### Fixed

- Release pipeline: the keyless signing step retries up to five times with backoff. v0.33.2 was tagged but never published because the transparency log refused entries during a shard rotation.
- A subagent's copy of the installed steering block is subtracted: on Claude Code each spawn the hook lets through logs one `added_fixed_context` row (`scope: "spawn"`), sized as the block setup installed. It was charged once per session only, though every subagent loads it again (about 780 spawns in 30 days on the author's log). Other harnesses are unknown and not charged; MCP instructions and tool definitions are not charged per spawn.
- The "No row yet for" note no longer depends on an MCP cut being in scope: it also fires when a harness with steering installed has hook sessions in scope and no `added_fixed_context` row at all, so it shows in `session` too.
- A steering row whose append fails no longer leaves its once-per-session marker behind, so the next event of the session logs it.
- `report --json`: `by_harness[].report` no longer carries `compactor_saved_bytes`, `compactor_tokens_estimate` and `tokens_saved_estimate`, which were always 0 there; the whole report keeps them.

## [0.33.2] - 2026-12-11

### Fixed

- The steering block's `added_fixed_context` row is logged once per harness and session, not on every SessionStart firing (resume, clear and compact fired it again, up to 16 times in one session on the author's log). An empty marker named by a digest in `fixed-context-seen/` in the state directory holds the claim; markers older than 30 days are pruned.
- Harnesses with no SessionStart hook (Codex, OpenCode, Antigravity, KiroCrew) log the steering row too: the shared hook runner logs it on the first event of a session. The accounting reference said Codex was covered when it was not.
- `report` and `stats` say when a cost has no row at all: with Downshift MCP calls in scope and no `added_mcp` or `added_fixed_context` row in the log, the data-quality note reads "No row yet for: MCP results, fixed context; these costs are not subtracted" (`added_never_logged` in `--json`). The note, with the "logged from" dates, is now in the report text and markdown, not only in `stats` and JSON.
- The read-back share ("N% of cut", `retrieved_pct`) is a share of the gross cut against the harness default, the cut the Net line uses, not of the raw cut; it was understated (5.1% shown for 9.1% on the author's Claude Code log).

## [0.33.1] - 2026-12-11

### Security

- **Built with Go 1.27.5** for GO-2026-7049, GO-2026-7051 and GO-2026-7052 in the standard library's `net/http` and GO-2026-7038 in `encoding/json`, reachable from the 9router health check, self-update and the routing floor loader. govulncheck reports no vulnerabilities.

### Changed

- The Compactor headline is every cut Downshift made: direct runs (`downshift compact` with no hook session, `context compress`, Downshift's own MCP cuts) are inside it, and the direct line says how much of it they are ("Of which direct runs …, already in the figures above"). The headline line reads "Compactor, all runs". `downshift export` (schema 6) includes them in `tokens.compactor_avoided` and adds `tokens.compactor_avoided_direct`, so the harness rows plus it equal the total.
- A direct run that names no harness is measured against the strictest shell limit any harness declares (today Claude Code's: whole up to 30,000 B, else a 2,000 B preview), the smallest saving it could have made, not against its whole raw output.
- The fixed context Downshift puts in a session is subtracted from the net, once per session (the unit of a cut), as `added_fixed_context`: its MCP server logs its instructions plus tool definitions at the first `tools/list`, and the SessionStart hook logs the steering block setup installed in the harness's instructions file (for Claude Code the agent-trigger block in `~/.claude/CLAUDE.md`). The per-turn re-read stays in the own-context estimate, in cache reads.
- Direct runs of one harness logged in the same second are one shell call (a loop, a script, a chain): the burst is measured as one output, as the harness caps it once, and each run gets its share. On the author's 30-day log this lowers the direct runs' net from 1,098,806 B to 362,451 B (the 2026-12-01 benchmark loop was counted run by run).
- Codex MCP results (48,000 B) and OpenCode Read, search and MCP results (51,200 B) are measured against their harness's documented limit. Claude Code's Read, search and MCP rows stay unadjusted on purpose: its post-run hook gets those results after Claude Code's own limits (measured max raw 79,420 B for Read and 56,669 B for MCP over 30 days).
- Context a run put in beyond the harness default is subtracted from net savings (`over_baseline_bytes`, a new term in the report's Net line: "− over the harness default"). It was shown and not netted. On the author's 30-day log: 819,347 B on 121 runs (96 of them direct), 4.5% of the headline.

### Fixed

- The report headline says "N% of what the harnesses show by default cut", not "of output cut": the share is of the baseline. The family tables say everything their gross figure leaves out, the read-back line says only the charged part is subtracted, and the honor note says pre-run and direct runs are not checked against the transcript.
- `downshift stats` and `downshift report --text` print the Net line (gross cut minus each subtracted term), as the markdown report does.
- A run whose raw output fits the harness's inline limit while its emitted output does not is no longer charged a read-back it never had; a row with entry `unknown` is measured like a row with no entry. Neither shape occurs in the author's log.
- A large output printed through the harness's shell tool is counted as the model saw it: over the inline limit, the harness shows its preview of it too (`Event.SeenBytes`), so such a passthrough is neither a cut nor context over the default.

## [0.33.0] - 2026-12-10

### Added

- `downshift report` and `downshift session` print a Next steps block: at most five actions that would save the most tokens here (deny unused built-in tools, an MCP server never called, commands left unwrapped in a chain, main-session work on a frontier model, child effort), each with the command when verified and the gain with its unit and basis (measured here, estimated here or study evidence). `next_steps` in `report --json`. A step with no data is left out.
- `downshift report` shows the cost side next to the tool-deny estimate: the cache reads Downshift's own MCP tool definitions put in context (`own_context_estimated` in `--json`), labelled as an estimate, kept out of every total, with one net phrase when both sides have a token figure. Skills, MCP server instructions and the agents mod are not measured and the line says so. It shares the tool-deny transcript read.

### Changed

- Savings are measured against what the harness would have shown the model by default, not the whole raw output: Claude Code shows a successful Bash result whole up to 30,000 characters and only a ~2,000-character preview above that (10,000 for a failed one); Codex 40,000 bytes, OpenCode 51,200. The headline, per-harness, per-family, period and ledger figures fall for anyone with large outputs, because most of those bytes never reached the model anyway. The old figure stays visible (`uncapped_saved_bytes`, `raw_cut_bytes` in `--json`, one phrase in the text), runs whose summary was longer than the harness default are counted (`over_baseline_runs`), and cut shares are of that baseline. Limits per harness: docs/reference/harness-matrix.md.
- `stats`, `session`, the session panel (and `--brief`) and `export` show the same net as `report` once a report has run: `report` caches its post-run verdicts (`honor-cache.json`, hashed row keys only) and the fast surfaces subtract the unproven cuts and say "checked <when>"; before that they say "Not yet checked" in the same words, in `--brief` and `export` too (`data_quality` in the JSON; export schema 4).
- The label for a whole-log window is "retained log, since <date>", not "all time": the log is trimmed by rotation.
- The results of Downshift's own MCP tools (for example `providers` before each spawn) are logged as added context (`added_mcp`) and subtracted from net savings; `retrieve` is left out because its read-back is already netted. The added-context line names each kind (`added_by_kind` in `--json`). Each `added_mcp` row names its harness from the MCP client's `clientInfo.name` (new `HarnessCapabilities.MCPClientNames`: `claude-code`, `codex-mcp-client`), and its hashed session where the harness gives the server one (new `MCPSessionEnv`: Claude Code's `CLAUDE_CODE_SESSION_ID`); other clients stay `unknown` with no session.
- A `Read(offset, limit)` that brings back lines an earlier cut of the same file omitted, in the same session and agent, is netted like a `downshift retrieve`, never by more than the cut saved. The cut is remembered for 30 days in its own `read-cuts` store (hashed session and path, line numbers, byte counts and a sha256 of the file; at most 512 records, oldest dropped first), not the 10-minute read-dedup window, so a later re-read still counts; a file whose size or content changed no longer matches, and a touched file with the same bytes still does.
- README evidence table leads with the three December whole-session results, each with its study's caveat.
- Every token label and `token_ratio` in `--json` now carries the calibrated ratio's age and sample: the label ends `, measured 2 days ago`, or `, stale: measured 45 days ago` once the measurement is older than its 30-day window (a stale ratio is still used, and labelled). New `token_ratio` fields: `measured_at`, `age_days`, `freshness` (`fresh`/`stale`), `sessions` and `window_days` (the last two only in caches measured from this release on). The ratio stays one for every harness: only Claude Code's log has the per-step token counts to calibrate, so the docs say so instead of inventing a per-harness ratio.

### Fixed

- `downshift doctor` no longer cuts a check message in the middle of a word or path (an ellipsis inside `not… attributed`): a long detail wraps at spaces under its row, a path longer than the line stays whole, and a fix line is always printed whole. `--json` was never cut.
- `downshift doctor` fails on a machine where no detected harness has Downshift hooks (fresh install, hooks removed): a `hooks installed` row with the fix `downshift setup --dry-run`, exit 1, instead of an all-good report. A harness that is not installed does not count; per-harness rows are unchanged, and `--harness NAME` is not judged machine-wide.
- `downshift report` honor check: a `~/.claude/projects` that is a symlink is followed, and a read that sees no transcript at all (no directory, an unreadable one, no transcript file) no longer marks every post-run cut `no_transcript` and subtracts it (a 30-day headline went from 7.41M to −637k tokens with nothing on stderr). That harness's cuts stay unchecked (state `not_checked`), no verdict is cached for them, stderr names the harness and the reason, and `--json` lists it in `data_quality.transcripts_unread` (new).
- `downshift report` Next steps no longer change between identical runs when the context-log read runs out of time: each session log's facts (tool and MCP server names, counts, sizes; a hash of its path, never the path) are cached in `fixed-context-cache.json` under the state directory, keyed by mtime and size, dropped 90 days after the log last changed. A report reads only new or changed logs (10 s budget, was 3 s) and says how many came from the cache and when the oldest was read (`next_steps_facts` in `--json`, new).
- Next steps say what their evidence supports: the effort step names the study's mid-tier model and says the saving on small-tier children is not measured; the shell-chain and main-session-work steps say "token saving not measured" (delegation moves work to a cheaper tier, quota, not fewer tokens; each spawn has its own cost). Report wording: "no hook events" instead of "no events" for harnesses that may still have direct or skip rows; a harness with no main-session tool event in the window reads "unobserved", not "0 calls"; the direct-runs line reads "N runs, M compacted" instead of "N · M runs · compacted".
- Routing text a spawn hook puts in the model's context is now subtracted from net savings on every harness, not only Claude Code's advice note: the shared hook runner measures what it wrote in the channels the harness relays to the model and logs one added row (new entry `added_route`): Cursor's `agent_message` on a rewrite, and KiroCrew's whole stderr on a block (the respawn message plus the runner's own lines). The KiroCrew shell advise row (`exec-skips.jsonl`, reason `advised`) now carries the whole stderr, wrapper prefix included (about 60 bytes more each). Which channels reach the model is harness data: new `HarnessCapabilities.HookContextCaps` (`HookModelFields`, `HookStderrOnBlock`; also in the docs manifest JSON). Claude Code's `systemMessage` and stderr on exit 0 are shown to the user only and stay uncounted. Inventory: docs/reference/accounting.md.
- `retrieved_past_cut_bytes` (new in `--json`): how much of the charged `retrieve` read-back went past the runs' own counted cuts (on a run whose cut counts zero, or read back past its cut). An "of which", already subtracted: a read-back still costs its run in full and may take it below zero, since those bytes entered the context because of Downshift. The read-back phrase names it, and the default report prints the net as a sum a reader can check: "Net: gross cut … − read back … − added context … − not found … − unverified … = net …", replacing "Gross cut X bytes, read back Y, net Z", which did not add up on its face.
- The text `downshift compact` writes itself (a refusal, "command not found", the usage line, the timed-out note, the anti-loop warning) reaches the model and is now counted: carried as `added_bytes` on that row, kind `added_compactor_note` in `added_by_kind`, netted once; refused rows stay out of the run counts. Older rows logged it as 0 bytes and are not back-filled (239 refused rows on the author's log). `added_route` now sits with the other added entries in `execwrap`.
- `downshift export` used bytes/4 where every other surface uses the calibrated ratio, and folded direct runs into its `unknown` harness row. It now uses the same ratio (`tokens.compactor_avoided` equals report's Compactor tokens), carries the same `token_ratio` block, and leaves direct runs out of `harnesses` as report does. Export schema 5.
- The report's family detail (`families[].avoided_tokens`, "By family") is labelled gross but summed the net; it now sums the gross cut, so it is never negative.
- A cached post-run verdict (honored, not found) is no longer overwritten by a later check that could not read the transcript: the first final verdict stands in `honor-cache.json` and in the report's own figures. Delete the cache to check every row again.
- The partly-checked line said "N of M verified" while counting rows with any verdict, unverified included; it now says "N of M have a verdict". The report note no longer points at `downshift doctor` for how many post-run cuts the model used.
- Post-run honor check: a decorated transcript result (longer than the emitted cut) now counts as honored only when it is closer to the emitted size than to the uncut one (less than half the cut, at most 1,024 bytes), and the uncut size is the harness-capped baseline, not the raw output. A flat 1,024-byte window below the raw size could judge a result that was never replaced as honored when the cut was small or the harness capped the output. On the author's 30-day log 1 of 4,659 checked rows moved from honored to not found (a capped row with a zero cut, so no byte figure moved).
- `downshift report` compaction detail: `commands`, `families[].commands` and `not_compacted` no longer count refused and `retrieve` rows, which ran no program; they are listed apart in the new `not_runs` field ("Ran no program" in the text and markdown). A harness's family sum now equals the headline Compactor (and direct) command count; on the author's log the hook families summed 77 runs more (retrieves) and the direct block 110 more (refused).
- Telemetry: a decision row no longer records the tier's planned effort as the child's final effort when the adapter wrote none; it records `unknown`. Affects harnesses that cannot apply an effort and every Claude Code row from before 0.32.0.
- The exec log reader no longer stops at a line over 64 KiB or at an unreadable file, which dropped every newer row; it skips over-long (1 MiB) and malformed lines, keeps reading, and every surface that prints totals says when lines were skipped or a file could not be read (`data_quality.log_read`).
- A repeated Read of a file that was middle-cut is cut again; it no longer answers "unchanged, already read" for lines the model never received.
- MCP doc dedup compares content, not only tool and arguments, before answering "already loaded".
- `downshift report`: direct runs (`downshift compact` called by hand) no longer leak into per-harness figures. The family detail, the styled card (`tokens_by_harness`, `compaction_by_harness`), `--daily` and `--history` now keep them in their own `direct` group, as the per-harness row and the headline already did. On one 30-day log the claude-code family total went from 44.3M to 14.3M tokens, the same as the headline's source.
- `downshift report` Summary: the family line is labelled as gross and hook runs only, so it no longer reads as part of the net headline. The family captions name the calibrated bytes-per-token ratio the figures use, not "bytes / 4".
- `downshift doctor` unused-tools row: the fix names `--scope user`, the scope that matches the row's evidence (all sessions). A read cut short by the time budget is reported as partial and judges no tool unused.
- `downshift tools deny-unused`: writes nothing from a read the time budget cut short, and says when `--scope user` would look at more sessions.

## [0.32.0] - 2026-12-10

### Added

- `downshift tools deny-unused [--scope local|user] [--harness NAME] [--dry-run] [--yes] [--json]`: lists the built-in tools loaded but never called in the last sessions (at least 10), with tokens per turn and a diff of the settings file, and appends them to the harness deny list only after a yes. Append-only, backup before write, linked targets refused (`#415`).
- `downshift doctor` fixed-context rows: the context each session starts with, and an `unused-tools` row that warns with a fix (`downshift tools deny-unused --dry-run`, then `--yes`) when an unused tool is not yet denied (`#413`, `#417`).
- `downshift report` estimates the cache reads avoided by denied built-in tools (`tool_deny_estimated` in `--json`), labelled as an estimate and kept out of billable, compactor, routing and period totals (`#419`).
- Evidence: [tools-deny study](docs/evidence/tools-deny-study-2026-12-09.md) (cache reads −32.8% [25.8%, 39.3%], billable unchanged) and [effort study](docs/evidence/effort-study-2026-12-10.md) (`low` vs `medium`: billable −8.2% [3.1%, 12.8%]).

### Changed

- Claude Code: Downshift now applies effort through `updatedInput.effort` and respects the orchestrator's choice. It never raises a requested effort, lowers it only when the target model cannot run it, and writes none when none was requested, so the child inherits the session's. It no longer picks an effort by tier there, including on the mod entry. Codex keeps its tier effort but no longer raises a requested one. SubagentStop's `effort.level` is recorded as the child's final effort.

## [0.31.5] - 2026-12-09

### Changed

- `downshift report` no longer counts an unverified post-run cut as saved: like a not-found cut, it is left out of the net and shown apart (`unverified_bytes`, "not counted as saved: … bytes of unverified cuts"). Unverified rows are split into `unverified_no_key` (logged before rows carried a join key) and `unverified_no_transcript` (the session transcript is not on this machine), so every unverified row says why (`#405`).

## [0.31.4] - 2026-12-09

### Changed

- Large file reads (`cat`, `sed -n`, `head`, `tail`, `git show <rev>:<path>`) run through `downshift compact` are cut with loss once CCR stored the original, the same way as other large outputs; `downshift retrieve` returns the file byte-identical. Small reads, reads CCR did not store and secret-looking paths stay unchanged, and the cut is counted under the `file-read` family in `downshift report` (`#403`).

## [0.31.3] - 2026-12-08

### Added

- `downshift report` names the binary that built it: a `version` and `commit` field in `--json`, and a `downshift <version> (commit <sha>)` line in the text, markdown and styled forms (`#401`).

### Fixed

- Claude Code `auto` permission mode now counts as a prompting mode for the pre-run rewrite: its classifier reviews the rewritten command, so `git push`, `git -C <dir> ...` and other non-read-only allowlisted commands are wrapped there instead of being left as `not_read_only`. `bypassPermissions`, `dontAsk` and unknown modes still wrap only one read-only command.

## [0.31.2] - 2026-12-08

### Changed

- **Net savings subtract what Downshift adds and what never reached the model.** Text Downshift injects (advice notes, the main-work nudge, SessionStart context, the shell advise text) is logged in bytes per emission and subtracted. `report` checks every compacted post-run cut against the harness transcript and subtracts the cuts the harness did not use. Net = gross cut - read back - added context - not honored; it may be negative. Report text and JSON show `added_bytes`, `gross_cut_bytes`, `not_honored_bytes` and `honor: {honored, not_found, unverified, unverified_no_key}`. (#397, #398)
- **The honor check reads every transcript in the window.** `report` reads all transcripts modified inside it with no size cap and a 30 s deadline; hooks and `doctor` keep their bounded read. A cut delivered with harness decoration (Claude Code's Read line numbers, appended reminders) counts as honored; a row is not found only when its own session's transcript was read; rows with no kept id join by the hashed harness tool-call id. (#398)
- **Added-context rows carry their session.** SessionStart reads the payload's session id and the shell advise row keeps the session the adapter parsed, so a session-scoped report nets them. (#398)
- **`stats` and the session panel say they skip the honor check** and point at `downshift report` (`honor_checked: false` in the panel JSON). (#398)

## [0.31.1] - 2026-12-08

### Added

- **Token ratio calibrated on your sessions.** `downshift doctor` has a `token ratio` row: the median bytes of tool output per input token over the clean tool-result steps of your newest session logs (Claude Code today; 30 steps minimum, 1.5-6 band). Only the numbers are cached, in `token-calibration.json`, and measured again after 7 days or with `downshift stats --recalibrate`. Hooks never measure.
- **`downshift doctor` warns on failed ledger writes.** An append to the exec ledger that fails no longer vanishes: the failure is counted (numbers only, `ledger-write-failures.json`) and a `ledger writes` row warns with the count and a fix. The hook still fails open.

### Changed

- **Token estimates use the calibrated ratio.** The token ledger, `tokens_saved_estimate`, the per-harness, per-period and per-family tables, `report` (text and JSON), `stats` and `session --panel` divide saved bytes by the calibrated bytes per token instead of 4, and every label says which ratio was used (`calibrated: 2.3 bytes/token on 621 of your steps` or `estimate: saved bytes / 4, not calibrated`). The JSON ledger and the panel add `token_ratio`. Byte figures are unchanged. A measurement that did not calibrate is measured again after a day, not a week.

### Fixed

- **The sensor log stays out of the totals.** `context-compactions.jsonl` holds potential bytes (nothing is cut there). Its summary rows now carry `basis: "potential"`, `accounting` and `execwrap` may not import the sensor (architecture test), and a parity test shows a sensor record leaves the accounting totals unchanged.
- **The advise path is logged.** On harnesses that cannot rewrite in place (Cursor, KiroCrew) the blocked first call now writes a skip row with reason `advised` and the advice length in `bytes`, so the text Downshift added is counted. No command text is stored.
- **Downshift's own MCP cuts are logged.** `collect` (16,000-byte report cap, plus the bytes the worker tail dropped), `status` (240-byte summaries), `diff` (48,000-byte cap) and the info tools' 64 KiB shrink now write a ledger row (entry `mcp_tool`) when they cut. The server does not know the session, so these rows count as direct runs, outside the headline.

## [0.31.0] - 2026-12-08

### Added

- **Fixed context per turn in `downshift doctor`.** A new `fixed context` row reports how many tokens of system prompt and tool definitions are resent on every turn, split by kind, and their share of input tokens over the newest 20 main sessions. Sizes come from the Claude Code session log; tokens use a chars-per-token ratio calibrated on the user's own fresh sessions, and the row shows characters when nothing calibrates. Information only; nothing is stored (#389).
- **Hand back to the planner.** When the same delegated task text fails or times out twice in one server session, the `collect` delivery carries a `next` line that advises re-planning it. Advice only: no model, tier or spawn changes, and the count lives in memory.
- **Tier agent files.** `downshift setup` writes an economy and a strong custom agent for Antigravity, and `downshift doctor` flags a hook block whose matcher misses a tool; setup adds only the missing hooks.
- **Plan part roles.** `downshift plan` and the MCP `plan` tool take an optional `role` per part (`planner`, `executor`, `verifier`) that sets the suggested tier, and warn when a wave with 2 or more executors lacks verifiers. Advice only: the spawn guard is unchanged.

### Fixed

- **Compactor accounting.** The headline, the token ledger and `tokens_saved_estimate` count only hook-routed and session runs; direct runs with no session get their own `Direct runs` line. Every byte read back with `retrieve` is subtracted, refused and retrieve rows no longer count as runs, a resumed child counts as below per record, and sizes print in KiB/MiB (#387).
- **Repeat-read pointers per agent.** The "already read in this session" pointer is keyed on session plus agent, so a subagent no longer gets a pointer to a file only its parent read (Read, shell reads, output pointers and MCP doc dedup; Claude Code). `downshift context compress safe` now writes a ledger row, counted as a direct run (#388).
- **`setup --undo` takes back one run.** It used to restore the newest backup of every file, however old, across all harnesses. It now restores only the last run that changed the selected files and says what it left alone; `--undo --all` keeps the old behaviour for uninstalling. An MCP registration made through a harness CLI before this version is removed only by `--all`.
- **Antigravity hook file shape.** `downshift setup antigravity` now writes the documented named-hook shape (`downshift-model-router`, event, `matcher` with a `hooks` array), moves the flat entries an earlier setup wrote into it, and `downshift doctor` reports the flat shape as not wired. Run `downshift setup antigravity` again.
- **`scripts/bench-ab` off arm, loud failures and a verbose task.** On Claude Code the `off` arm passes `--settings` with `disableAllHooks: true`, empty `hooks` and the `downshift@downshift` plugin disabled, and both arms allow `Bash`; a `claude` run that exits non-zero with no usage raises `RuntimeError` instead of scoring zero tokens; `prepare_workspace` and `run_judge` handle subdirectories; and the new `debug-verbose-suite` task joins `refactor-clamp` and `debug-reverse` in `scripts/bench-ab/tasks.json`. In one operator run (n=3 per task, `claude-sonnet-5-5`, no evidence file) acceptance was 9/9 in both arms and cache reads fell 5.6% (95% CI [-13.9%, -0.4%]); the billable-token CI [-0.3%, +2.1%] includes zero, so that difference is not significant (#369).

### Documentation

- **Synced English docs with `v0.30.1`.** `mcp__*` post-run cut at 64 KiB, `Read` read-only threshold and repeat-`Read` dedup, `--since`/`--days` on `report`, `stats` and `discover`, optional `--transcript` for `quota collect --harness codex`, the single size-rotated `events.jsonl`, and removed command names (`try`, `why`, `--period`).

## [0.30.1] - 2026-12-06

### Added

- **Main-session frontier mechanical-work nudge.** `internal/mainwork` (`ObserveAndNudge`) emits a rate-limited (once per session, opt-out via `DOWNSHIFT_MAINWORK_NUDGE=0`, threshold via `DOWNSHIFT_MAINWORK_NUDGE_THRESHOLD`, default 25) `additionalContext` hint when a frontier main session accumulates repeated mechanical reads/searches/shell calls with zero subagent delegations (#361).
- **Codex transcript quota persistence and auto-discovery.** `codex.Handle` best-effort persists valid `CollectCodex` transcript readings to `quota.json`, and `downshift quota collect --harness codex` auto-discovers the newest `rollout-*.jsonl` when `--transcript` is omitted (#363).
- **`git-show` stored digest and piped-git `postrun` compaction.** Large `git show <sha>` runs stored in CCR now print a per-file patch digest, `internal/postrun` folds piped `git-log`/`git-diff`/`git-show`/`git-status` outputs and safe read-only git chains, and `scripts/bench-ab` wires full v0.30+ `PostToolUse` matchers plus stratified bootstrap 95% CIs (#365).
- **Diagnostic note when quota is 100% unknown.** `downshift stats --detail` surfaces why `claude-statusline` stays unknown outside interactive terminal sessions and points to `downshift doctor` / `downshift quota import` (#362).

### Changed

- **Unified `--since` and `--days` window flags across `report`, `stats`, and `discover`.** Passing both flags together or combining `--since` with `--history` exits 2 (#358).
- **Content-verified `Read` dedup and compound slice compaction in `internal/postrun`.** Duplicate session `Read` payloads above threshold are verified by full SHA-256 hash and trimmed with head/tail context lines; exit-0 compound `sed -n`/`cat -n`/`nl` and `grep`/`rg` outputs compact safely (#359).
- **Unlocked safe shell wrapping coverage in `internal/execwrap`.** Safe shaped `ReadOnly` single commands, `cd ~/...` and quoted `cd` forms, safe last-segment globs on `ls`/`grep`/`rg`/`head`/`tail`, safe quoted `echo`/`printf`/`cd` chain segments, and stdin-only `cat`/`tr` pipe filters are now wrapped without relaxing fail-closed security guards (#366).
- **MCP tool results are cut by the balanced cut only above 64 KiB.** In a 30-day log from one operator, the agent read back (`downshift retrieve`) 39% to 83% of the cut `mcp__*` results of 4 KiB and more, while none of 143 results under 4 KiB were read back. MCP JSON pruning still runs from 512 bytes; a configured `balanced_threshold_kb` still replaces the size.

### Fixed

- **Fallback to catalog `Lookup` for prefixed non-gateway models.** Models such as `opencode/big-pickle` no longer stay trapped in `GatewayTier` as `unknown` tier (#360).
- **Treat abandoned quota snapshots as idle in `downshift doctor`.** `checkQuotaSource` no longer emits `doctorWarn` once a snapshot is past `ExpiresAt + StaleGrace` and the quota gate ignores it (#363).
- **The balanced cut keeps a failed `go test -v` test's `file.go:N:` lines.** `go test -v` prints a test's `t.Error` and `t.Log` lines above its `--- FAIL:` header, so the rule that keeps lines after a failure never reached them; they are now kept for every failing test (#364).
- **Updated `scripts/bench-proof/run.py` balanced fixture commands** to use `| cat -` so `PostToolUse` evaluates them after `| cat` pre-run wrapping became supported.

### Documentation

- **Corrected the real-usage headline and published the five-study battery.** `docs/evidence/real-usage-studies-2026-12-06.md` replaces the 37% / about 21M tokens claim, which included development and bench traffic, with figures for hook-routed Claude Code agent runs; the summary page, README, release notes and evidence guide are updated.
- **Added HTTP fetch concentration breakdown and aligned `architecture.md`.** `docs/evidence/real-usage-2026-12-06.md` breaks down `curl`/`wget` share vs non-fetch runs, and `docs/design/architecture.md` aligns `PostToolUse` / `postrun` descriptions and refreshes internal package/file counts (#357).

## [0.30.0] - 2026-12-06

### Added

- **An `agent-desktop` skill for desktop apps.** `downshift setup` installs it with the other skills: read a native app with `downshift compact -- agent-desktop snapshot` or `find`, act with plain `agent-desktop click`, `type` or `set-value`, and fall back to the harness's own computer use only when the CLI is missing or the app has no accessibility tree. It never drives browsers. `downshift doctor` shows whether `agent-desktop` is on PATH; Downshift does not install it (#354).

### Documentation

- **Real-usage evidence from one operator, 30 days.** `docs/evidence/real-usage-2026-12-06.md`: the compactor cut 37% of command output (about 21M tokens, estimated) and the agent read back about 1% of it. One operator, not a controlled study (#355).
- Site links point at downshift-ai.app (#353).

## [0.29.7] - 2026-12-04

### Changed

- **The full report is `downshift report`, in a terminal; the agents mod no longer has one.** `/ds-agents report` and the pane's Full report button are gone, so a long session can no longer end in "no command.run hook answered it" there. The pane keeps Details for every agent's models, tools, tokens and Downshift's reason; `/ds-agents help` points to `downshift report`.
- **A failed `go test` run no longer counts its passed tests in the view.** The `Go test:` line keeps `ok: N pkgs` when other packages passed and drops `N passing tests cut`; the agent acts on the failures, which stay byte-identical, and CCR keeps every PASS line. `go test -v ./...` with one failure: 161 to 131 bytes (tokf: 137).

## [0.29.6] - 2026-12-04

### Changed

- **A repo-wide `find` listing folds its paths by directory when it is cut.** `find . -name '*.md'` on this repo drops from 2521 to 902 bytes (rtk: 1028); the full listing stays in CCR.
- **Plain `diff a b` is compacted.** It runs as `diff -U0`, which carries exactly the changed lines the plain form shows; the exit code stays the program's own, and a failing diff (exit 2) stays raw. Other flags are still refused.
- **A streamed text fetch of a big log folds repeated lines.** Lines equal once numbers and hex ids are masked print once with `(×N similar)`, followed by a `levels:` count; every failure line stays verbatim. A 3 MB log with one ERROR drops from 1018 to 397 bytes.

### Fixed

- **`/ds-agents report` no longer ends in "no command.run hook answered it" in a long session.** The report reads Downshift with its own call instead of waiting on a read another hook started (that wait counted against the hook's 10 s budget and could never settle), and a hook past its budget now answers with a line pointing to `/ds-agents summary` and `downshift report`.
- **A `git diff --stat` digest folds a file named like a failure (`errors.go`, `failed_run.go`) into its directory group.** A path is a file name, not a failure line; it no longer costs its own row.
- **`examples/run-all.sh` exits 0 when its checks pass.** Its cleanup retries while a detached discovery refresh still writes into the temp state dir, instead of failing on "Directory not empty".

## [0.29.5] - 2026-12-03

### Changed

- **The agents pane shows the orchestrator again as the root of the agents tree, and the band gets its blocked and Compact segments back.** On the terminal and the desktop, the main session is the first row of the Agents card (its model, running or idle), and each agent hangs under it, a child under its listed parent, with its type, model claim, task, status and time, as before 0.29.0. The band above the prompt counts blocked tasks again and names the Compactor's saving as `Compact ~X*` (or compacted/commands, `—` with no run, `Downshift n/a` when Downshift did not answer); it replaces the `Saved` segment, which showed the same number.
- **The agents pane footer says when Downshift was last read.** A muted `Updated hh:mm:ss` sits next to the estimate note, so a press of Refresh shows.

### Fixed

- **A narrow terminal band drops whole segments instead of cutting the Compact figure at the row's end.** The working task goes first, then blocked, then Compact.
- **Details lists a board of cancelled tasks** instead of saying there are none, in the terminal and on the desktop.
- **Two Downshift reads started together share one run**, and a failed read no longer leaves an unhandled rejection behind the Refresh button.
- **The agents pane no longer throws on an agent kept from an earlier load without a label.**

## [0.29.1] - 2026-12-03

### Changed

- **The `downshift-agents` pane gets its detail back, behind Details.** It still opens lean, and its five buttons are back: All agents / Active only, Details / Less, Hide band / Show band, Full report and Refresh. Details expands the pane in place with every task and its status, detail lines under each agent (requested and effective model, tools, tokens, Downshift's reason) and the Compactor, Routing and Efficiency cards, on the terminal and on the desktop, in English or Portuguese. All agents lists every agent of the session; Active only keeps the rows that need a look. `/ds-agents band` still hides the band.
- **A large `grep -rn` / `rg -n` / `git grep -n` result prints a per-directory summary once CCR stored it.** A search over 906 matches in 181 files printed 15,354 bytes grouped by file; the stored digest prints the totals, the 6 largest directories with their top 3 files and 2 rows each, and a count of what it left out (about 1.6 KB), and `downshift retrieve` returns every match. Rows with a danger word come first and print whole; the ones the caps leave out are counted. A grouped form under 2 KiB, and a run CCR did not store, print as before.

## [0.29.0] - 2026-12-03

### Security

- **The raw-output store redacts JSON credential members.** A stored line such as `{"access_token":"...","expires_in":3600}` kept its token: the line filter looks for `token:` or `token=`, and in JSON the closing quote sits between the name and the colon. The string value of a member whose key holds token, secret, password, pwd, api key or private key is now replaced by `[REDACTED]` in place, so the rest of a one-line API response is still retrievable. Keys that page a listing or count tokens (`nextPageToken`, `next_token`, `token_count`, `token_type`, `max_tokens`) keep their value. The store's redaction benchmark shows no slowdown (149 MB/s before, 155 MB/s after, one run each).
- **The output of curl, wget, glab, env, printenv and ps is never stored, in any form of the command.** The raw-output store was refused only for the allowlisted forms, so `curl -X POST`, `curl -H ...`, `curl -sv`, `env -u X` or `printenv -0` could have 512 bytes or more of raw output kept for the session's dedup and returned by `downshift retrieve`. The program now decides, not its flags; `http`, `https`, `xh` and `xhs` are refused too.
- **A fetch or an env listing that is kept raw is still redacted.** A `curl -i` response that was not UTF-8, held an escape byte, had a binary body under an error status, or came from a transfer that exited non-zero printed its `Set-Cookie` and `Authorization` values whole; an `env` listing with a CR, an escape or bytes that are not UTF-8 printed every secret. These runs still print whole, with only the credentials replaced.
- **More credentials are recognised.** In `env`: `MYSQL_PWD`, `DB_PASS`, `GH_PAT`, `ENCRYPTION_KEY_B64`, `*DSN*`, connection strings, a `Password=` inside any value, and every line of a private key (a base64 line ending in `=` no longer ends the secret). Everywhere the redactor runs: a URL password holding `@` (or `/` in a database URL), `access_token`, `id_token`, `sig` and similar in a URL query or fragment, JSON Web Tokens, the string value of a JSON member named like a credential (`"access_token"`, `"client_secret"`, `"password"`; paging keys such as `nextPageToken` stay), a folded `Set-Cookie` continuation line, and the `Location` shown with a binary body.
- **Less is redacted by mistake.** `GIT_AUTHOR_NAME`, `XDG_SESSION_TYPE`, `SESSION_MANAGER`, `TOKENIZERS_PARALLELISM` and the file path in `GOOGLE_APPLICATION_CREDENTIALS` or `XAUTHORITY` print as they are.
- Reading the header blocks of a response no longer rescans the rest of the body for each block (a 2 MB body of LF-only blocks took seconds).

### Changed

- **The `downshift-agents` pane is lean: about 20 rows instead of about 100.** It keeps what a developer needs at a glance: Downshift's state and an update line, the tasks (done of total, the meter, the task in progress, and blocked, failed or stale only when not zero), the agents (one row each: status, type · task, the model in short form with `⇄` when Downshift moved the spawn, the elapsed time; at most five, the rest counted), and the savings Downshift observed this session (tokens saved, the share on a lighter model, the quota estimate, and 30-day rework, labelled so). An unobserved figure is left out, never shown as 0. The orchestrator row, per-agent detail, the task list, the Compactor's runs, raw bytes, cut and families, direct calls, per-harness routing lines, skills and the rest of the efficiency block moved to `/ds-agents report`. The buttons are Full report and Refresh; the band hides with `/ds-agents band`. The band keeps one line: brand and version, the tasks meter, agents, the task in progress and tokens saved, only when there are some. The desktop variant keeps its cards, logo, LIVE pill, tiles and agent sprites, with one small Efficiency card for the quota estimate and rework.
- **`/ds-agents report` starts with the whole session.** A "This session" section, in the reader's language, comes first: the orchestrator, a table of every agent (type, task, status, requested and effective model, moved by Downshift, tools and the last one, work and cache-read tokens or "not reported yet", elapsed time, Downshift's reason), every task with its state, then the Compactor, routing and 30-day efficiency figures the pane no longer draws. The binary's `downshift report` follows unchanged, after one line saying it is the binary's English text. With no agent it says "No agent ran in this session yet."
- **The `downshift-agents` mod speaks English or Brazilian Portuguese.** Claude Code's `language` setting decides, then `LC_ALL`, `LC_MESSAGES` and `LANG`, then the runtime locale; anything unreadable falls back to English. Numbers follow the language (`~14.4k`, `~14,4 mil`). Every string lives in one catalog per language with the same keys.
- **`downshift report` opens with a short Summary.** In the markdown report (piped or read by a tool; the tabbed screen on a terminal is unchanged), under the title, 8 to 12 one-fact bullets: Compactor tokens saved and output cut, the top three command families, the share of subagent tokens on a lighter model per harness and the tokens Downshift moved, the quota estimate, and premium preserved, completion and rework. Built from figures the report already computes; absent data is skipped, unobserved figures read `unobserved`, and nothing is summed across Compactor and routing. The detail sections are unchanged.
- **The head-to-head bench (`make bench-h2h`) has a large-fetch row.** `curl -s .../big.log` fetches a 3 MB log with one failure line in the middle, the case the capped view of a large response was built for. Raw 3,024,071 bytes; Downshift prints 1,018 with the failure line kept, rtk 1.1.0 passes the body whole. One row this large dominates a total, so the bench README says to read it on its own.
- **A large text response from curl or wget is capped instead of printing whole.** Two cases passed raw: a text body over the 2 MiB hold limit (only a binary one was summarised there), and a held body with more than 30 lines holding a failure word (a bundle, a long log, a page of documentation). On one machine's last 30 days, 17 of 141 fetches passed the hold limit and printed 40.6 MB of the 115.4 MB those fetches produced; another 20 (26.9 MB) stayed raw as an unknown shape, a group the second case belongs to (the log does not say how many of them it was). Past the hold limit the body is now read as it streams and prints its first 512 and last 256 bytes, the first 30 lines with a failure word (each cut to 240 bytes, so a minified one-line bundle no longer prints megabytes), a count of the others, and the usual marker; a held body of 64 KiB or more with over 30 such lines is capped the same way, and a smaller one stays raw as before. Credentials are redacted in the view, nothing is stored, and a response with an error status or unreadable headers still prints whole.
- **A failed pytest run keeps its `file:line: Error` and `FAILED ... - message` lines whole once CCR stores it.** The stored digest had cut the exception type after `file:line:` when an E line implied it, and the ` - message` of a FAILED line when an E line repeated it. Those are the lines a reader greps a failed run for, so they now stay as pytest printed them; the digest still drops the `> source` lines and the lone test header. On the head-to-head, failure lines kept go from 37/45 to 45/45 (Token-Saver keeps 43/45). Bench: pytest with CCR 71.2% to 67.9%, the corpus 73.0% to 72.8%.
- **The HTTP fetch marker is about 60 bytes shorter.** `[downshift fetch: text/html body, N bytes; as text without scripts, styles, navigation and tags; M bytes of that text cut; not stored, run the command again for the whole response]` is now `[downshift fetch: text/html, N bytes; as text, no scripts/styles/nav/tags; M bytes cut; not kept, rerun for all]`; a plain-text body says `trailing and repeated blanks dropped`. Same facts, and the compact marker that follows still says `original not kept`. Bench: 73.0% with CCR (was 72.9%).
- **`git log -p` folds to one row per changed file once CCR stores it.** It was cut only by the generic head-and-tail fold, which kept the first and last bytes of whatever patch landed there. Now each commit keeps its `hash [refs] subject` line with the patch totals (`[15 files +580 -16]`), then one `path +A -D` row per file, marked `binary`, `(new)` or `(deleted)`; 12 files per commit, the rest counted; the first 10 commits, the rest counted. The counts match `git show --numstat`. Any line outside the commit header, the message and a `diff --git` section (a gpg signature, a combined merge diff) keeps the old fold. The hunks come back with `downshift retrieve`. On the head-to-head row `git log -p -3` (71,551 bytes raw) the output falls from 6,027 to 1,132 bytes plus its marker.
- **`composer install`, `bundle install`, `pnpm outdated` and `pnpm audit` are compacted.** None was allowlisted (and the composer compressor replaced an install with a summary that kept at most three warnings and dropped every line it did not know). Now: `composer install` drops each package's `Locking`, `Downloading` and `Installing ... Extracting archive` row, the progress bars and the fixed progress lines and closes with `composer: N locked, N downloaded, N installed`; its stderr, where composer prints, is read. `bundle install` drops each gem's `Fetching`, `Installing` and `Using` row and the resolution progress and closes with `bundle: N installed, M already present`. In both, warnings, upgrades, removals, scripts, post-install messages and every unknown line stay, and a failed run stays raw. `pnpm outdated` loses only its box borders (every package, version and column stays); `pnpm audit` prints each advisory box as one line (severity, package, title, vulnerable and patched ranges, every path, the advisory URL) and keeps the totals. pnpm exits 1 on a finding, and that run is compacted with its exit code. `composer update`, `pnpm audit --fix`, `--json` and other shapes are not wrapped. Real runs (composer 2.11, bundler 1.17, pnpm 9.15), raw / rtk 1.1.0 / Downshift bytes (Downshift includes its marker line): `composer install` with downloads 4,582 / 4,582 (passed raw) / 669, re-run 428 / 428 (raw) / 291; `bundle install` of 35 gems 2,190 / 63 / 213, re-run 985 / 63 / 212 (rtk prints one `ok bundle: complete` line and a recall id); `pnpm outdated` 1,651 / 234 (rtk exits 0) / 278; `pnpm audit` with 48 advisories 110,027 / 110,027 (raw) / 10,517. Bench: new rows `bundle_install` 86.6%, `pnpm_outdated` 84.0%, `pnpm_audit` 90.1%, `composer` 80.5% on three fixtures; the corpus goes to 202 fixtures, 57.6% with CCR off, 72.9% with it on, 57.5% on the 131 lossless fixtures.
- **`git log` and `git diff --stat` fold harder once CCR stores the output.** A default-format, `--stat` or one-line log keeps its first 10 commits, one line each, and counts the rest; a `git diff --stat` folds each directory of 3 or more files into one row. On this repository: `git log -20` 28,524 to 745 bytes, `git log --oneline -n 200` 16,073 to 713, `git log --stat -5` 2,969 to 466 (Token-Saver 3.0.1 prints 898, 891 and 477 on the head-to-head dumps). With CCR off the output is unchanged.
- **Healthy containers and pods, and a green `make`, fold once CCR stores the output.** `docker ps -a` printed every container and `kubectl get pods -A` every pod, even when nearly all were up. With the raw table stored, healthy containers (`Up`, `Exited (0)`) and settled pods (Running and ready, Completed) become counts, per namespace for pods with their restarts; every other row stays whole, and a pod restarted 5 or more times too. A successful `make` prints one `make ok, N lines cut` line, every line with a warning or error word, and its last line. On the head-to-head dumps: `docker ps -a` 2,080 to about 335 bytes (Token-Saver 3.0.1: 1,669), `kubectl get pods -A` 1,760 to about 450 (Token-Saver: 330, with no namespace), `make` 274 to 99 (Token-Saver: 147). With CCR off the output is unchanged.
- **Secrets are redacted even when the output stays whole.** A `curl -i` response that was short, carried a status of 400 or more, or gained nothing from the capped view reached the agent raw, `Set-Cookie` and `Authorization` values included. The value of every credential header is now replaced by `[redacted]` in each header block (a redirect hop too), and the rest of the response is printed as is, with no marker. The redactor also knows GitHub (`ghp_`, `github_pat_`), AWS access key, `sk-` and Slack tokens, wherever they appear in a fetch. A bare `env` or `printenv` is newly allowlisted: every credential variable (TOKEN, SECRET, PASSWORD, API_KEY, AUTH, COOKIE, ...) is redacted, `PATH` loses its repeated entries and a value over 256 bytes is cut. Neither listing is ever stored.
- **`find DIR/` and `tar tf ARCHIVE` listings are grouped.** `find` prints its starting point as given, so `find src/` opened with `src/`, and the find grouping refused the empty name after the slash: the whole listing stayed raw. A directory's trailing slash is now read as a mark, which also lets `tar tf` (and `-tf`, `tzf`, `tjf`, `tJf`), newly allowlisted, use the same grouping. `find internal/compressor/` went from 51,464 to 1,021 bytes (rtk 1.1.0: 1,044); a `tar tf` of the same tree from 51,489 to 3,729 (rtk prints it raw). `tar tvf`, extract, create and a member argument stay raw.
- **`rails test` and `bin/rails test` are compacted like `rake test`.** They print the same Minitest report but were not allowlisted, so a green Rails suite reached the agent with every progress dot. `rails test`, `bin/rails test`, `bundle exec rails test` (with only test paths, no option) and `bin/rake test` now fold a green run to its summary line; a failure, an error or any unknown line keeps the run raw. A 214-test parallel run went from 425 to 81 bytes.
- **`shellcheck` findings are grouped.** It was not allowlisted, so each finding reached the agent with its echoed source line, a caret row, the full message every time it recurred, and a closing list of wiki links. Each flagged line is now one `FILE:N: SC2086@12 SC2116@20` row (code and column), each `Did you mean:` fix stays as `fix:`, and each distinct message is printed once with its count. Any line it does not know is kept, the exit code is kept, and `-f gcc`/`json`/`diff` output stays raw. A run over this repository's scripts went from 5,358 to 1,788 bytes; rtk 1.1.0 prints 4,769. CCR keeps the original.
- **`pre-commit run` is compacted.** It was not allowlisted, so every hook's dotted `Passed` and `Skipped` row reached the agent. The passed and skipped rows and the one-off `[INFO]` environment setup now become one `pre-commit: N passed, M skipped, K failed` line; a failed hook keeps its row and its whole report (hook id, exit code, the tool's output, "files were modified by this hook"), and the exit code is kept. A 12-hook run went from 960 to 66 bytes when all pass and from 1,937 to 1,133 with a shellcheck failure; rtk 1.1.0 prints both raw. CCR keeps the original.
- **`gh api ENDPOINT` reads are pruned.** `gh api` was allowlisted with no format, so a REST payload reached the agent whole (or, above 16 KB, as the head and tail of one JSON line). A plain read now goes through the existing JSON pruner: hypermedia links, `node_id`, `gravatar_id` and `_links` go, arrays past 20 items are counted, and every other value stays. A pull request payload went from 20,202 to 7,917 bytes; rtk 1.1.0 prints all 20,202. `--jq`, `--template`, `--include`, `--paginate`, fields and any method but GET pass through. CCR keeps the original.
- **A failed `vite build` drops the bundler's own stack.** The error, its file and code frame, and any frame in project code stay byte for byte; the frames inside `node_modules` (rollup, rolldown, vite) and rolldown's `{ errors: [Getter/Setter] }` tail become one line that counts them. Real failed builds: 1,901 to 637 bytes (vite 8) and 829 to 377 (vite 6). CCR keeps the original.
- **`vite build` and `npm`/`pnpm`/`yarn run build` running vite are compacted.** They were allowlisted with no format, so the asset table stayed raw (a real build printed about 4 KB for 54 files). A successful build now prints one header line (version, modules, file count, total size, time), each code bundle (`.js`, `.css`, `.html`, twelve at most, largest first) with its gzip size, and one line counting the other files by extension. Warnings and other lines stay verbatim; a failed, colour-coded or unrecognized build stays raw, and CCR keeps the original. Bench baseline gains a `vite_build` row (80.6% on the new fixture).
- **`pip list` and `uv pip list` are compacted.** Both were allowlisted with no format (`uv pip list` now shares the `pip-list` family), so the table stayed raw. Each row now prints as `name version` with one space. The two-column list drops its header and dashes; `--outdated` keeps its `Package Version Latest Type` header. Every name and version is kept, so there is no marker. The editable-location column, a row that is not a name and versions, or any other line keeps the table raw. A 23-package list: 825 bytes to 431. Bench corpus 188 -> 190 fixtures with this and the `prettier --check` fixture: 55.1% without CCR, 72.0% with it, 51.9% on 120 lossless fixtures.
- **`prettier --check` is compacted.** The family was allowlisted but had no format, so its output stayed raw. Its run exits 1 when it lists a file and prints each path on stderr. The wrapper now holds both streams. It drops `Checking formatting...`, the `[warn] ` prefixes and the closing advice, prints each path bare and ends with one `prettier: N files not formatted (--write fixes)` line. Every path is kept, so there is no marker. `[error]` lines and their code frames stay as printed; a run with no listed path, or no closing sentence, stays raw. Head-to-head, 8 files: 260 bytes raw, 152 now (rtk 1.1.0: 260). The head-to-head now checks only the part of a failure line its row pattern captures, the path for prettier, so a dropped `[warn] ` prefix is not counted as a lost failure.
- **A failed `go build` is compacted, and a failed `go test -v` drops two redundant lines.** A failed build kept its whole transcript raw, since its errors go to stderr. It now drops the `# package` markers and the `go: downloading` status and keeps every `file:line:col:` error and its tab-indented `have`/`want` lines byte for byte. Each path already names its package directory, so nothing is lost and the output carries no marker. Any other line (a linker message, `too many errors`) keeps the run raw. On a failed `go test` run, the `=== RUN` header of a failed test is dropped when the next marker is its own `--- FAIL` line; a run with parallel tests (PAUSE, CONT or NAME markers) keeps every header. The bare `FAIL` lines are dropped too, since a `--- FAIL` or `FAIL<tab>package` line already says the run failed. Head-to-head against rtk 1.1.0: a three-package build failure is 186 bytes (rtk 214, raw 236). One failure among 31 `go test -v` tests is about 160 bytes (rtk 186, was 196).
- **The head-to-head bench (`make bench-h2h`) covers seven more commands** (rows 50-56): `prettier --check .`, `npm ls`, `pnpm list`, `go build ./...` and `go vet ./...` with errors, `go test -v ./...` with one failure, and `uv pip list` in an offline venv. Each runs on a local fixture and is skipped when its tool is missing. Against rtk 1.1.0 rtk prints fewer bytes on `go build` (214 vs 236) and `go test -v` (186 vs 196); Downshift keeps every failure line on every new row (rtk drops the `--- FAIL` line).
- **A failed pytest run prints a stored digest once CCR keeps the raw output.** It starts from the failed-run rewrite and drops what another kept line repeats: the `_ test _` header of a run with one failure (its `FAILED` line names it), the `> source` lines (the `E` line shows the values), the exception type after `file:line:` when the `E` line already names it, and the ` - message` of a `FAILED` line when an `E` line says the same. Every `FAILED` and `ERROR` node id, every `E` line and every `file:line` stay. With CCR off (`DOWNSHIFT_CCR=0`) and on an anti-loop rerun the full failed-run rewrite prints. One failure in 41 tests: 239 bytes before, now about 160 with the retrieve marker (rtk 1.1.0: 178, without the `FAILED` node id). Bench: the six failed pytest fixtures (`preserve`) were left out of the report, since no command rewrite applies to a failed run; with a digest they now count, the CCR-off column measuring the failed-run rewrite the wrapper prints. Corpus 182 -> 188 fixtures: 55.2% without CCR, 72.0% with it (was 55.0% and 72.1% over 182), 52.0% on 118 lossless fixtures; the `pytest` family 61.4% without CCR and 71.2% with it.
- **Five head-to-head rows where rtk 1.1.0 printed fewer bytes get tighter, with every failure line kept.** (1) A failed pytest run drops the short test summary heading: its `FAILED`, `ERROR`, `SKIPPED` and `XFAIL` lines name themselves; the heading stays only right after captured output, where a `FAILED` line could read as printed text. (2) A failed `cargo test` run drops the compiler warnings printed before the tests ran (a failed build keeps them, and its errors). (3) The eslint and golangci-lint stored digests stop at 576 bytes (`LintDigestBudget`, was 768): about five issue rows, every issue still counted. (4) The `git branch -a` digest lists six remote-only branches (was ten), then the count. (5) `bun pm ls` prints its header as `6 deps` when the project is the cwd (was `node_modules (6)`). CCR keeps the raw output of each. Corpus with CCR: 107,366 -> 106,786 bytes (72.0% -> 72.1%); eslint 82.5% -> 83.6%, golangci_lint 60.5% -> 63.7%, git_branch 65.3% -> 67.9%; CCR off unchanged at 55.0%.
- **The head-to-head bench (`make bench-h2h`) covers nine more commands.** It adds `du -sh *`, `du -h -d1`, `git branch -a`, `git log --oneline -n 200`, `golangci-lint run` (on a one-file module, skipped when the binary cannot lint), `eslint .`, `bun pm ls` (local `file:` deps, offline) and `curl -s` / `wget -qO-` against a loopback `python3 -m http.server` serving a fixture page. The lint rows count their issue summary line (`N issues:`, `✖ N problems`) as the failure line: both tools rewrite each issue row, so a literal issue line would read as lost for both. Against rtk 1.1.0, 43 rows run: Downshift prints 68,493 bytes (85.6% cut) and keeps 29 of 29 failure lines; rtk prints 245,659 (48.4%) and keeps 14 of 29. Exit codes are kept in 43 of 43 for both. rtk is smaller on 8 rows: the four failing pytest rows (178 against 320 bytes, with 0 of 3 failure lines kept against 3 of 3), `cargo test` (382 against 384), `git branch -a` (381 against 391), `eslint .` (655 against 782) and `bun pm ls` (169 against 179).
- **A failed pytest run heads its kept short test summary with `== short test summary info ==`.** pytest pads that heading to the terminal width (81 bytes at 80 columns); the short form still names the section and saves 51 bytes per failed run. The `FAILED` and `ERROR` lines under it, and every `E` line, stay verbatim. The bench corpus holds only clean runs, so its figures are unchanged.
- **`du -sh *`, a short `git branch -a` digest and a shorter `bun pm ls` header.** Three gaps found against rtk 1.1.0 (`make bench-h2h`). (1) `du -sh *` was never wrapped: the policy refused the bare `*`, so the raw 120-row listing (2,160 bytes) reached the agent. `du` now takes the one bare wildcard `*` (as `wc -l f*` takes a glob in its last path segment); the shell expands it before Downshift runs, and the expanded argv is checked again as any `du` call (an option file name such as `-a` or `--exclude=x` keeps the command raw), so the existing size cut applies: 120 files of 4.0K, raw 2,160 -> before 2,160 (not rewritten) -> now 209 with CCR, 581 with CCR off (rtk 787). The CCR-off cut was already lossy (largest 25 rows and a count, "original not kept"). (2) The `git branch -a` digest needed 40 lines; it now starts at 20, so a listing of a few locals and many remote-only branches prints the locals, ten remote names and `... +N more` once CCR stored the raw output (every local branch stays). A fixture of 66 lines (3 locals, 60 remote-only): raw 2,355 -> before 352 with CCR (the digest already fired at that size; between 20 and 39 lines it did not) -> now 352, CCR off 1,433 (the lossless grouped form, every branch kept), rtk 342. (3) `bun pm ls` drops the project directory from its header when it is the cwd: `/work/app node_modules (6)` becomes `node_modules (6)`; packages, versions and depths are unchanged and the lossless check still compares them. Six packages, raw 185 -> before 123 -> now 90, same with CCR off (rtk 82). Anything but the cwd, or a header with a danger word, keeps its directory. Corpus: 182 fixtures (+`du_many_small`, `gitbranch_all_remote_only`, `bun_pm_ls_small`); 72.0% fewer bytes with CCR (was 71.8%), 55.0% with it off, 51.3% on the 112 lossless fixtures (was 51.6%). A detached HEAD (`* (HEAD detached at <sha>)`) no longer keeps a listing out of the digest: the line prints as the current one.
- **The eslint and golangci-lint stored digests print about a third of what they did.** With CCR keeping the raw report, the digest now stops at 768 bytes (`LintDigestBudget`): the counts, top linters and files, about ten rows, then the count of the rest and the retrieve marker. Every problem is still counted. Fixture bytes: golangci-lint 40 issues 2,079 → 825, eslint 228 problems 2,118 → 815 (marker line included); rtk 1.1.0 prints 662 and 814. The lossless form with CCR off and the anti-loop rerun are unchanged. Corpus total with CCR 71.1% → 71.8%.
- **Failed pytest and cargo test runs keep every failure line as written.** The head-to-head bench (`make bench-h2h`) showed Downshift keeping 19 of 28 failure lines against the raw output; the lost lines were real information, not metric noise. A failed pytest run now keeps the `E` lines with their original spacing (they were re-indented), and the short test summary's `FAILED <nodeid> - <message>` lines, which carry the node id an agent reruns (a `-v` `nodeid FAILED` line is cut only when that summary is present). A failed cargo test run keeps each `test x ... FAILED` line. Head-to-head totals: downshift 61,252 bytes (86.0%, 19/28 failure lines) before, 61,908 bytes (85.9%, 28/28) after, rtk 1.1.0 221,644 bytes (14/28). The pytest and cargo rows are failed runs, which the bench corpus (clean runs) does not contain, so its figures are unchanged. The `>` source line still loses its code indent.
- **Long `git log --oneline` and `git branch -a` print a stored digest when CCR keeps the raw output.** A one-line log (also `--graph`) of more than 40 commits prints the 40 newest, each cut at 80 characters, and `... +N more commits`; `git branch -a` of 20 or more lines prints every local branch (the current one always) and, of the remote branches, only the ones with no local twin (the first 10, then a count). Both go through `compressor.StoredDigest` and the retrieve marker, so the full list comes back; with CCR off the output is unchanged (the oneline log has no lossless rewrite, `git branch -a` keeps its lossless form). Measured on this repo, bytes raw -> before -> now (rtk 1.1.0): `git log --oneline` (379 commits) 29,422 -> 5,975 -> 2,725 (3,379); `git log --oneline -n 200` 16,406 -> 16,406 -> 2,725 (16,289); `git branch -a` (127 lines) 4,745 -> 3,734 -> 2,175 (2,685). Short logs (`-n 20`: 1,246) and `git branch -vv` (12,386 -> 11,213, rtk 16,110) were already at or below rtk and are unchanged. Bench: 179 fixtures, 55.0% raw and 71.1% with CCR (was 56.4% and 71.2%): the new 120-line log fixture is counted whole in the raw column because no lossless form exists, while the CCR column shrinks it to a digest; `git_branch` CCR saving goes from 13.6% to 50.2%.
- **A large failed `cargo build`, `cargo check` or `cargo clippy` run prints a digest once CCR stored it.** Error frames are still kept whole when the run is small, with CCR off (`DOWNSHIFT_CCR=0`) and on an anti-loop rerun of the failed command, and the exit code is kept. With CCR on, a failed run whose lossless rewrite passes 3 KiB prints instead: the counts (`cargo clippy: 37 errors, 0 warnings`), the top five error kinds (error code, clippy lint, or the message with its `names` cut), the first frames whole up to about 1 KiB, then one `file:line:col message` row per remaining error while the 3 KiB budget lasts, `… N more errors` for the rest, the cargo roll-up line and the retrieve marker. Every error is counted, and `downshift retrieve` returns the original. The same shared hook as the ESLint digest (`compressor.StoredDigest`, `internal/execwrap/stored_digest.go`), so it serves every harness. The 37-error clippy fixture (8,302 bytes raw) printed 7,541 and now prints 2,722 with the retrieve line, all 37 errors listed (CCR off still 7,541; rtk 1.1.0: 3,590 and shows 10 of 37 frames). Bench corpus: 177 fixtures, 56.4% without CCR and 71.2% with it (from 69.9%); `cargo_build` 12,320 to 7,467 with CCR.
- **`golangci-lint run` compacts when it reports issues (exit 1), with a digest for large runs.** golangci-lint exits 1 whenever it finds an issue, and the failed-run rule kept that run raw; its source and caret lines also failed the old grammar, so even an exit-0 run with issues stayed raw. The new rewrite is lossless: each file's path prints once, then one `line:col linter message` row per issue in line order, with its source and caret lines under it (the indentation they share dropped, the caret moved left with its line; a source and caret identical to the previous issue's print once). The v2 summary (`N issues:` and `* linter: n`) stays as printed; v1 output has none. Any line outside that grammar (a `level=` log line, a typecheck error spread over lines, text after the summary) keeps the whole report raw, and so does a run that wrote to stderr. Paths lose the cwd prefix. Once the rewrite is over 2 KiB and CCR stored the raw output, the run prints a digest instead: the summary (or, for v1, the issue count and top linters), the top files, the first issue rows up to 2 KiB without their source lines, `… N more issues in M files` and the retrieve marker; with `DOWNSHIFT_CCR=0` or on an anti-loop rerun the full lossless rewrite prints. The exit code is kept. Real golangci-lint v2 runs, raw → before → after (`DOWNSHIFT_CCR=0`; rtk 1.1.0): 40 issues in 3 files 4,783 → 4,783 → 2,079 (4,230; 662); default linters on `./...` 2,722 → 2,722 → 1,663 (2,379; 537); one package, 4 issues 441 → 441 → 402 (402; 133). rtk prints counts and one sample line per linter; Downshift keeps the position, linter and message of every issue it shows, and CCR keeps the rest. Bench corpus: 177 fixtures, 56.4% without CCR and 69.9% with it (from 57.3% and 70.4%: the golangci_lint family is now lossless and its new real fixtures keep their source lines, so it saves 8.9% without CCR and 41.9% with it; the bench baseline is rewritten to accept it).
- **`brew outdated` and `bun pm ls` compact, losslessly.** Both were refused as not allowlisted. `brew outdated` (`-v`/`--verbose`, `-q`, `--formula(e)`, `--cask(s)`, `--greedy*`, names) writes each `name (installed) < latest` row as `name installed<latest` (`!=` for a cask); a pinned row or one with several installed versions stays as printed. Off a terminal, without `--verbose`, brew prints names only, which stay raw. `bun pm ls` and `bun pm list` (alone or with `--all`) keep the header, turn the tree drawing into two spaces per level and put a run of two or more childless packages of one scope on one line as `@scope/{a@1,b@2}`; bun's own scope groups (`--all`) read the same way, every package keeps its version and depth, and any other line keeps the tree raw. No marker: an invariant checks every name, version and depth survives. `--json`, `--fetch-HEAD`, `bun list` and every other option stay refused, and a filter after either in a pipe (`| grep`) is refused, since it would read the rewritten rows. `npm run <script>` stays refused for any script outside `test`, `build`, `lint`, `typecheck`, `type-check` and `check`: its body is not visible from the command line, and a dev server or watcher would hold its output until it exits. Measured on macOS, raw → before → after (rtk 1.1.0): `brew outdated --verbose` with 75 rows 2,079 → 2,079 → 1,787 (2,079); `bun pm ls` with 66 packages 2,466 → 2,466 → 1,536 (1,680); `bun pm ls --all` with 501 packages 18,312 → 18,312 → 11,179 (11,053, which drops the nesting). Bench corpus: 174 fixtures, 57.3% without CCR and 70.4% with it (from 57.9% and 71.4%: the brew rows cut less than the corpus mean, and the bench baseline is rewritten to accept it).
- **A failed `cargo build`, `cargo check` or `cargo clippy` compacts, and error frames stay whole.** A build that failed (exit 101) passed through raw, because cargo prints its diagnostics on stderr. It now goes through the failure compressor: `Compiling`/`Checking`/`Downloaded` progress, the `generated N warnings`, `Some errors have detailed explanations` and `For more information` roll-ups and `warning: build failed, waiting for other jobs` go; every error frame is kept as written, code, message, `--> file:line:col`, source lines and carets included, and only a clippy lint link or `-D warnings` note that an earlier frame already printed is cut; a line the reader does not know (a build script's output) stays in place. Warnings become a digest, as on a clean run, and warnings that differ only in their `quoted` names now collapse into one entry (``warning: unused variable: `…` (3x)``) whose locations carry the names; the raw output is in CCR. On a clean run an error frame used to lose its source lines and carets; it now keeps them. A clean `cargo build` that downloaded crates was read as `pip install` and kept raw; it now compacts. Real cargo 1.99 runs, raw → before → after (rtk 1.1.0): failed build 2,325 → 2,325 → 1,332 (2,106); failed check 2,325 → 2,325 → 1,332 (2,106); clean build with 28 warnings and a download 4,823 → 4,823 → 629 (4,449); `cargo clippy` with 37 warnings 8,074 → 1,711 → 1,016 (1,529); `cargo clippy -- -D warnings` with 37 errors 8,302 → 8,302 → 7,541 (3,590, which prints 10 of the 37 error frames and digests the rest). Bench corpus: 163 fixtures, 53.1% without CCR and 69.1% with it (from 53.1% and 70.6%: error frames are now kept whole, so the new failed-build fixtures cut less with CCR than the corpus mean, and the bench baseline is rewritten to accept it).
- **A large text body of `curl` or `wget -O -` is shaped before it is cut.** A body of 2 KiB or more that sniffs as HTML is shown as its text: the title, `#` headings, one line per block, `- ` list items and links as `[text](href)`; scripts, styles, `<nav>`, comments, every other tag and repeated whitespace go, except a line of a dropped block that holds a danger word. Any other text body loses trailing blanks and repeated blank lines. The view then keeps the first 512 and last 256 bytes of that text (was 1 KiB and 512 B of the raw body), plus every danger line of the cut stretch as before; when that stretch holds more than 30 danger lines, the whole shaped text is shown instead of the raw page. The marker now names the body's type and size, what was dropped and how many bytes were cut, and says the body was not stored: the fetch families still never offer their output to CCR, so what is cut is gone. A body under 2 KiB prints byte-identical, the status line and key headers (with `-i`) stay with credentials redacted, a status of 400 or more stays raw, and a JSON body still gets the JSON pruning. On invented pages served locally, `curl -s` of an 86,474-byte HTML page went from 1,709 to 1,043 bytes (rtk 1.1.0 `curl`: 584 on a terminal, the raw page in a pipe; `rtk wget -O -`: 500) and of a 93,708-byte text file from 1,709 to 1,040 (rtk: 583 and 447); an 84,138-byte JSON body stays at 8,505 (rtk: the raw body).
- **Failed pytest runs print less, every failure kept.** A run whose `pytest.ini` sets `testpaths` printed a `testpaths:` header line the grammar did not know, so the whole failed run stayed raw; that line is now part of the header. Inside each failure, the outer frames of a traceback lose their source and keep their file:line (pytest prints the `_ _ _` frame separator with a trailing space, so the old innermost-frame cut never ran on real output), blank `E` lines and pytest's `Use -v to get more diff` hints go, `Omitting N identical items, use -vv to show` keeps only its count, a `where X = X` line that explains nothing goes, the `>` source line and the `E` block lose their shared indent, a location drops the exception type its first `E` line already names, and the captured-output ruler becomes `-- Captured stdout call --`. Every failing test, assertion, error message, diff line and file:line stays. On a real run of 12 failures and 10 passes (pytest 9.2.0, new corpus fixture `pytest_fail_many.txt`), 8,435 bytes printed 8,435 (raw, testpaths) and now print 2,663 with the retrieve line; without testpaths 8,418 printed 3,629 and now 2,663. rtk 1.1.0 prints 2,715 and lists 10 of the 12 failures.
- **`ps`, `du` and `df` compact.** Three new read-only families; before, each was refused as not allowlisted. `ps aux`, or a mix of `-e`, `-f`, `-ef`, `-A`, `-o FIELDS`, `-eo FIELDS`, `-p PIDS`, `-u USERS`, loses its column padding; a table of more than 30 processes keeps the top 15 by `%CPU` and the top 15 by `%MEM` (by `C` and `TIME` for `ps -ef`) in ps's own order, each command capped at 120 characters, then `… N more processes`. Credentials in arguments are redacted, and ps output is never stored, so that cut has no recall and the count line says so. `du` (`-h -s -c -k -d N`, paths) keeps its 25 largest rows, largest first (`1.5M` and `1,5M` both read), then its last line (the total), then `… N more entries`; its raw listing is stored for recall. `df` (`-h -k`, paths) loses only its padding, with no marker; a filesystem or mount point with a space stays as printed. Width (`-w`, `auxww`), `du -a`, `df -i` and every other option stay refused, a row that does not parse leaves the output raw, and a pipe after `ps` or `du` (`ps aux | grep node`, `du -h | sort -h`) is refused, since the stage would read the cut table. Measured on macOS, raw → default → `DOWNSHIFT_CCR=0` (rtk 1.1.0): `ps aux` 246,872 → 4,332 → 4,268 (3,519); `ps -ef` 228,036 → 3,150 → 3,150 (2,560); `du -h -d 2 .` in this repository 2,602 → 607 → 631 (1,016, which shows the first rows unsorted and may hide the largest); `df -h` 1,235 → 919 → 919 (1,156). ps rows differ between runs, so its figures are separate snapshots. Bench corpus: 158 fixtures, 56.5% without CCR and 71.0% with it.
- **ESLint reports compact, failed runs included.** `eslint` (bare, through `npx`, `pnpm exec` or `yarn`) printed its stylish report whole: ESLint exits 1 whenever it reports an error, and a failed run went to the failure compressor, which had no ESLint grammar; a warnings-only run with the "potentially fixable with the `--fix` option" line was refused too. The report now prints each file path once, relative to the working directory, then one `line:col severity rule message` row per problem with the column padding gone; rows of a file with the same severity, rule and message share a line that lists every position. The summary and fixable lines stay as printed, the exit code is kept, and nothing is dropped, so there is no marker and nothing is stored. When that rewrite passes 2 KiB and CCR stores the raw output (the default), the run prints a digest instead: the summary and fixable lines, `top rules:` and `top files:` (five each, `name ×N`), then the first problems in the same per-file form, each with its `line:col` and message, up to 2 KiB, then `… N more problems in M files` and the retrieve marker. With `DOWNSHIFT_CCR=0`, or on an anti-loop rerun of the same failing command, the whole lossless rewrite prints. A stack trace, a config error, the `--max-warnings` notice or any stderr keeps the run raw. On a 57-file project: `eslint .` (171 errors) 19,113 to 2,118 bytes with 32 problems shown, 9,821 with `DOWNSHIFT_CCR=0` (rtk 1.1.0 `rtk lint`: 814, no positions or messages); `eslint bad.js` 369 to 205 (rtk 204); a warnings-only run with a fixable line 507 to 317 (rtk 186). Bench corpus: 154 fixtures, 54.1% without CCR and 72.3% with it. The five eslint fixtures (19,763 bytes) print 15,205 bytes without CCR, where eslint counts as lossless, and 4,756 with it.
- **`gh run list`, `gh pr list` and `gh issue list` compact.** In a pipe gh prints these as tab-separated rows, and they passed through whole: a run list was kept raw whenever a title held a danger word (the old summary dropped titles, so the check failed on any `fail` in a commit subject), and pr and issue rows were read as a `gh run view --log` transcript, a format those families do not accept. The command now names the format. A run list prints a count line, then each title and branch once with one `state workflow #id elapsed` line per run under it (event and timestamp dropped; a failed run keeps them and its whole title). A pr list prints `#N state title (branch)` and an issue list `#N state title [labels]`; dates are dropped and titles over 80 characters (60 for runs) are cut unless they carry a danger word. Rows of any other column count keep the output raw. On this repository with `-L 30`: run list 3,966 to 1,694 bytes (1,719 with `DOWNSHIFT_CCR=0`; rtk 1.1.0: 871, which drops titles and branches), pr list 3,118 to 2,612 (2,637; rtk 1,741, which drops branches), issue list 1,384 to 1,139 (1,164; rtk 983). CCR keeps the original. Bench corpus: 156 fixtures, 55.4% without CCR and 70.1% with it (from 56.6% and 71.8%: the four new list fixtures keep their titles, so they cut less than the corpus mean, and the bench baseline is rewritten to accept it).
- **`wget -O -` compacts its stderr log.** The log wget writes on stderr while the body goes to stdout now gets the `wget-download` rewrite: one line per transfer with URL, status (or `ERROR 404: ...`, `resolve failed: ...`, `connect failed: ...`), redirect, content type and `-> STDOUT [bytes]`. Only timestamps, rates, progress dots and connection lines go; every other line stays as printed, so the log carries no marker, and the exit code is kept. The log is rewritten whether or not the body was compacted (a 404 with an empty body included), and past the 2 MiB hold limit too: while a binary body is digested the log stays held, up to the hold limit, instead of passing straight through. Body handling is unchanged, and the raw output is still never stored. Measured with wget 1.25 against a local server, raw → before → now (rtk 1.1.0): a 92 KB text body 92,321 → 2,140 → 1,785 (682); a 300 KB binary body 300,753 → 920 → 257 (1,952); a 2 MiB binary body 2,100,566 → 3,587 → 259 (1,948); a 404 204 → 204 → 55 (1, which drops the error); a DNS failure 206 → 206 → 86 (1).
- **A binary body of `curl` or `wget -O -` prints one line.** When the body a fetch family prints is binary (a NUL byte, or bytes that are not UTF-8 and do not sniff as text, in its first 8 KiB), it is replaced by `[downshift fetch: binary body not shown: N bytes, sha256 <16 hex>, type <sniffed type>]` and the marker; with `-i` the status and key headers stay above it, redacted as before. A body past the 2 MiB hold limit is digested as it streams, so its size no longer releases it raw. The text wget and curl write on stderr (status, progress, errors) is kept, a failed run or a status of 400 or more stays raw, UTF-8 text with accents stays text, and every other family still keeps binary output raw. The raw response is still never stored, so the summary is lossy by design. On a 2 MiB random file, `wget -O - URL` printed 2,100,566 bytes and now prints 3,587 (rtk 1.1.0: 1,948); `curl -s URL` printed 2,097,152 and now prints 173 (rtk: 2,097,152); `curl -s` of a 1.9 MB PNG prints 157 and of a 1.6 MB gzip 167 bytes. Text bodies print exactly as before.
- **`ls -R` compacts.** `ls -R`, `ls -lR`, `ls -1R` and `-R` with the other flags plain `ls` accepts are no longer refused, and take any number of paths. A new lossless format, `ls_recursive`, drops the blank lines, keeps every `dir:` header, writes each block's names on one line and a run of names with a common prefix once in shell brace form (`balance{.go,_bytes.go,_test.go}`); a name with a space, quote, brace or comma is single-quoted and a name with a single quote leaves the listing raw. `-lR` blocks take the `ls -l` rows. When the raw listing passes the 16 KB balanced threshold, the view is cut even if it fell under it, as `ls -l` already was, and CCR keeps the original. `ls -R internal/compressor`: 18,425 bytes raw, 2,983 by default, 14,960 with `DOWNSHIFT_CCR=0` (every name kept); rtk 1.1.0 prints 1,135 by capping the listing. Bench corpus: 149 fixtures, 55.8% without CCR and 71.4% with it.
- **`wc` prints a shared directory once.** When every file row of `wc -l dir/*.go` sits in the same directory, that directory prints once on the first line and the rows keep the file name; counts and the `total` row stay as printed, with no loss. Three or more file rows are needed. On 26 files under `internal/compressor/`, the output goes from 1,153 to 620 bytes (raw 1,263; rtk 1.1.0, which drops the directory, 596).
- **`wget` downloads compact.** `wget URL...` saving to files (`-q`, `--spider`, `-r`, `-np`, `-nd`, `-nH`, `-N`, `-c`, `-nc`, `-l N`, `-T N`, `-t N`, `-O FILE`, `-P DIR`) is a new family, `wget-download`; before, only `wget -O - URL` was wrapped. `-O` and `-P` must stay under the working directory, and `-i`, `-e`, `--config`, `--post-*`, `--header`, `--user`, cookies, `-S`, `-o` and `-b` are refused. wget's stderr log becomes one line per transfer: URL, status (or `ERROR 404: Not Found.`, `resolve failed: ...`, `connect failed: Connection refused.`), redirect target, content type, saved file and byte count. Timestamps, rates, progress dots and connection lines go; every other line stays as printed, so there is no marker, and a failed run (exit 4, 8) compacts with its exit code kept. The family is not read-only and its raw output is never stored. Measured with wget 1.25 against a local server, raw → before → now (rtk 1.1.0): a 2 MiB `wget URL` or `-O out.bin` 3,416 → 3,416 → 86 (45); `wget -r -np` of 4 files 1,894 → 1,894 → 501 (1,894); `--spider` 268 → 268 → 100 (268); a 404 208 → 208 → 59 (47); a redirect 516 → 516 → 127 (41); two URLs 771 → 771 → 167 (43, which lists only the first); connection refused 107 → 107 → 61 (45); DNS failure 210 → 210 → 90 (47); `-q` 0 for all. Bench corpus: 150 fixtures, 56.9% without CCR and 72.2% with it.
- **Tighter psql records and `\d` sections.** An expanded (`-x`) record now prints as `[N] key=value key=value`, and the items under a `\d` section such as `Indexes:` lose their 4-space indent. On a real PostgreSQL 14 database, `-x` with 5 records goes from 531 to 490 bytes and `\d orders` from 571 to 554, the same as rtk 1.1.0.
- **`poetry run`, `uv run` and `pdm run` reach the Python families.** `poetry run pytest` (and `uv run`, `pdm run`, with no runner option) now uses the pytest family, as do `ruff`, `mypy`, `black`, `pyright`, `pylint` and `bandit` through those runners, with their own refusals. Before, these runs fell into the runner's generic family and passed through: a failing `poetry run pytest` went from 968 bytes raw to 178 with this change, its exit code kept. Any other `run` keeps the runner's family.
- **Head-to-head bench: `diff -ru` row.** The polyglot suite now diffs two generated trees of Python views (row 40). Downshift cuts it from 6,392 to 4,720 bytes; rtk 1.1.0 passes `diff` through whole. Polyglot totals: 81.0% cut against rtk's 20.8%, smallest on 17 of 17 rows.
- **`psql` tables compact.** psql's aligned output loses its padding, its rule and its `(N rows)` footer; cells are joined with `|`. A table over 21 rows keeps its first 15 and last 5 rows and counts the rest (the original stays in CCR), and each `-x` record prints on one line. NOTICE, ERROR and command-tag lines stay in place. A wrapped cell, a row off its rule or a wide (CJK) character keeps the output raw. `psql -c` now also wraps one describe meta-command (`\d`, `\dt`, `\d+ orders`, `\l`); `\copy`, `\o`, `\!` and `\i` stay refused. Measured on a real PostgreSQL 14 database, CCR off: a 50-row select 9,893 to 3,279 bytes (rtk 1.1.0: 3,269), 200 rows 39,202 to 3,246 (rtk 3,293), `\d orders` 1,202 to 571 (rtk 554). Before, all of them passed through whole. Bench corpus: 143 fixtures, 53.9% without CCR and 70.5% with it.
- **Maven reactor builds and `mvnd` compact.** `mvnd` joins `mvn` with the same goals, `compile` and `test-compile` are allowlisted, and `mvn -B test` (a flag before the goal) is no longer refused. A clean multi-module or mvnd build prints one line per module with its time and test count, the summed Surefire totals, BUILD SUCCESS and Total time. A failed build (exit non-zero) keeps every `[ERROR]` line, each failed test's message with its first frame in the test class, the module summary and BUILD FAILURE; the other stack frames and the Help and re-run boilerplate are cut, and CCR keeps the original. On a 3-module project: `mvn test` 4608 to 218 bytes, failing `mvn test` 5782 to 1233, `mvnd` compile error 3825 to 640 (rtk 1.1.0: 1118, 2093, 1165).
- **`pnpm list` compacts.** `pnpm list` and `pnpm ls` (`--depth N`, `--prod`, `--dev`, `--no-optional`, `-r`, package names) form a new family, `pnpm-list`. Every direct dependency stays, with its version, and its own tree becomes a child count (`next 15.5.28 (+17)`). The legend and blank lines go. Any line the grammar does not know, such as an `ERR_PNPM_*` line, keeps the output raw. On a 31-dependency project, `pnpm list --depth 1` went from 8,321 bytes to 886 with the footer and CCR off. rtk prints 1,140 bytes and hides 111 of the packages. `--json`, `--parseable`, `--long` and `pnpm ll` are not wrapped.
- **`diff -u` compacts.** `diff -u a b` and `diff -ru dirA dirB` (with `-N`, `-w`, `-b`, `-B`, `-i`, `-a` or their long forms) form a new family, `diff`; rtk passes them through whole. Exit 1, which means the files differ, is diff's answer: the run compacts and still exits 1. Exit 2 stays raw. Unchanged context shrinks to two lines around each change, and every change line, file header, hunk header and `Only in` note stays. A diff over 8 KB becomes the per-file summary that `git diff` prints, with the original in CCR: in a lab, a 16,319-byte `diff -u` became 98 bytes plus the footer. A line that looks like a secret keeps the whole output raw. Context (`-c`), side-by-side (`-y`), `-U N`, stdin and `--from-file` forms are not wrapped.
- **Graphite (`gt`) compacts.** `gt status` and `gt diff` drop Graphite's two-line pass-through preamble and then compact as `git status` and `git diff` (a clean `gt status` goes from 115 to 41 bytes; rtk prints 40). `gt log` (bare, `--stack`, `--reverse`, `--all`) is a new lossless family, `gt-log`: blank rail lines are dropped and each age line joins its branch line (`◯ auth-api · 1 second ago`); every branch and commit line stays as printed. On the five-branch fixture that is 438 to 373 bytes before the footer; a small stack that saves less than the footer passes through raw. Every other `gt` command, including all that write, is not wrapped.
- **`paratest` and `ecs check` compact.** ParaTest (`vendor/bin/paratest`, bare or through `php`) uses the PHPUnit family: its green run, with the ParaTest banner and the `Processes:` line, folds to one `ParaTest: PASS` line; a failure stays raw. `ecs check` (Easy Coding Standard) folds a clean run, progress bars and verdict, to `✓ ecs: no errors in N files`; any finding keeps the diff raw, and `--fix` is refused. On a 40-test lab, 412 bytes to 98 with the retrieve line; a clean `ecs check` on two files, its stderr progress included, 277 to 64. rtk 1.1.0 leaves both whole. Bench corpus: 136 fixtures, 71.2% with CCR on.
- **`ng test` and `ng build` compact.** `ng test --watch=false` (or `--no-watch`), bare, through `npx` or a package-manager runner, folds a green Karma run to its final progress line: Karma rewrites that line with a cursor-up and line-erase sequence even when piped, and the compressor now renders exactly that rewrite (no other escape). A 400-spec green run goes from 41,002 bytes to 101. `ng build` keeps the initial chunk table and its total, drops the spinner lines and folds three or more lazy chunk rows into one count line with summed sizes (the full table stays retrievable); on a 12-route app the output goes from 1,636 bytes to 702. A failed spec, a WARN, ERROR or console LOG, and any build warning, error or budget message keep the output raw; `ng test` without watch off and `ng build --watch` are not wrapped. Bench corpus: 134 fixtures, 71.2% with CCR on.
- **`rake test` and `bundle exec rake test` compact.** A green Minitest run (the seed, the dots, the timing and the summary, including Rails' parallel banner and skips) folds to one `PASS minitest:` line with the run, assertion and skip counts. Any failure, error, warning or other line keeps it raw, and every other rake task is not wrapped. A 400-test green run goes from 562 bytes to 84.
- **`oc`, `bunx` and `bundle exec` compact.** `oc get`, `oc describe`, `oc logs` and `oc top` (the OpenShift CLI prints kubectl's tables) use the kubectl families and keep their refusals (`-w`, `--follow`, any write verb). `bunx <tool>` runs the JS tools `pnpm exec` and `yarn` already cover, and `bundle exec rspec` and `bundle exec rubocop` the Ruby ones. These forms ran raw before; `oc get pods -A` on the 64-pod stand-in goes from 7,068 to 1,785 bytes.
- **Healthy pods fold into one count line.** In `kubectl get pods` (with or without `-A`), when three or more pods are Running with every container ready, or Completed, and never restarted, they print as one line such as `9 pods Running and ready, no restarts: kube-system 8, local-path-storage 1`; every other pod keeps its row above it. On a fresh kind cluster (9 pods) the table goes from 1,100 bytes to 75 plus the retrieve marker, where it was 522.

### Fixed

- **`/ds-agents` always answers.** A failure inside the command (seen with `/ds-agents report` in a long session) left it unanswered, and Claude Code printed `no command.run hook answered it`. The command now replies with what failed and points at `/ds-agents summary` and `downshift report`. A field missing from the state an earlier load of the mod kept prints as an empty cell in the report instead of stopping it.
- **The `make` and `git log -p` stored digests refuse shapes they cannot prove, and two package flags no longer swallow the next option.** (1) Any `make` that exited 0 printed `make ok, N lines cut`, so `make help`, `make -n`, `make --version`, `make -p` or `make print-X` lost the text the user asked to read. Only a plain build is now digested: a dry run, `-p`, `-q`, `-v`, `-h` (also in a group such as `-np`, or as a long-option prefix) and a `help`, `list`, `targets`, `var(s)`, `info`, `version`, `usage`, `print*` or `show*` target keep the output as before. (2) The digest of a green `make` cut lines that signal a problem in an exit-0 run, such as a Python traceback, a TAP `not ok`, `Killed`, a segmentation fault, `No such file or directory`, a duplicate symbol or make's own `Circular ... dependency dropped`. Those words, and every `make:` or `make[N]:` message except the Entering/Leaving directory lines, now stay. (3) The `git log -p` digest read a quoted (non-ASCII) `diff --git` header as part of the previous file, so that file's counts were wrong and the quoted file vanished, and a path holding ` b/` got the wrong name. A header now always opens a file section; a quoted or ambiguous one takes its name from the `+++`, `---` or `rename to` line, unquoted to UTF-8. An unknown line before the first hunk, a hunk whose line count does not match its `@@` header, a name that cannot be established or a combined diff keeps the old fold. Rows now show `(renamed from OLD)` and `(mode changed)`. Over the last 200 commits of this repository, every one of the 199 commits with a patch matches `git show --no-renames --numstat` file by file. (4) `pnpm audit --audit-level --fix` and `bundle install --jobs --deployment` were wrapped, the value flag taking the next option as its value. `--audit-level` now takes only `low`, `moderate`, `high` or `critical`, and `--jobs`/`--retry` only digits; anything else is not wrapped.
- **The head-to-head bench no longer counts a changed thread id as a lost failure line.** The failure-line check now ignores durations and the `(12345)` thread ids that differ between the raw run and the compacted one, for both tools. `cargo test` panics no longer count as lost; Downshift 23/28, rtk 14/28.
- **A project policy from `policy init` routes again when it covers several harnesses.** `policy init` writes an `explore` profile for each harness it has a model list for, and the policy check refused a profile name used twice, so the whole file was invalid and every spawn in the project kept its model. A profile name is now unique per harness: the project replaces the user's profile of the same name for the same harness only, and routing reads the profile of the spawn's own harness.
- **OpenCode compacts shell commands again.** The bridge plugin checks that a rewrite is exactly the wrapper Downshift emits, and its pattern did not allow the `--harness=` flag the shell policy adds to every rewrite, so the plugin refused them all and every command ran raw. The pattern now allows it, and the plugin test feeds it the rewrite in the form the policy sends. Verified live on OpenCode 2.4.3: `go test` and `git status` compact and log as `opencode`.

## [0.28.0] - 2026-12-01

### Added

- **`tree` compacts.** A plain `tree` (`-a`, `-d`, `-F`, `--dirsfirst`, `--gitignore`, `-L N`, `-I PAT`, `-P PAT`, one directory at most) is a read-only listing family. Each entry prints indented two spaces a level instead of the drawn prefix (`│   ` costs 6 bytes, `├── ` 10), a directory ends in `/`, and a run of more than 24 sibling files folds to the first 12 and a count unless a name holds a danger word. tree's own error notes keep the output whole. The `internal/` tree of this repository goes from 90,976 to 12,399 bytes, where rtk 1.1.0 prints 90,947.
- **The head-to-head bench compares a third tool and runs every row.** `scripts/bench-proof/standins/` holds a fixed `tree`, `docker` and `kubectl`, so the rows that were skipped without a daemon or cluster run for both tools. `head_to_head.py --dump` also saves each raw output, and `headroom_compare.py` passes them through headroom 0.40.0 (`headroom.compress`, telemetry off). Over the 37 rows: Downshift 62,148 bytes (86.1% cut, smallest alone on 32), rtk 1.1.0 226,677 (49.3%, none), headroom 394,156 (11.9%, none; its local embedding model was not cached).

### Changed

- **`kubectl get pods -A` compacts.** The pods table with a leading `NAMESPACE` column (`-A`, `--all-namespaces`) was not recognised and stayed whole. It now prints like the single-namespace table (NAME, READY, STATUS, RESTARTS, tab-separated; AGE and the restart note dropped), with each run of one namespace under one `[namespace]` line: 64 pods go from 7,068 to 2,536 bytes, where rtk 1.1.0 prints 7,136.
- **A log read groups interleaved lines by shape.** When a `.log` read (`cat`, `tail -n`, `sed -n`) has no run long enough to collapse because levels or workers alternate, each shape seen 3 times or more prints once as `Nx <first line> (lines A-B)`, and every line with a danger word or of a rarer shape prints whole with its line number. The polyglot head-to-head `cat logs/app.log` goes from 17,034 to 609 bytes (rtk: unchanged); the polyglot suite now cuts 87.1% against 23.1%, and all suites 86.9% against 50.2%, smallest alone on 29 of 34 rows.
- **A lone cargo warning is one compiler-style line.** `cargo build`, `check` and `clippy` print a single warning at a single place as `src/lib.rs:2:9: warning: unused variable: ...`, the form editors and agents jump to. In the head-to-head suite Downshift now prints the smallest output on 28 of 34 rows and rtk on none (`cargo clippy`: 85 bytes against 87).

## [0.27.0] - 2026-11-30

### Added

- **`node --test` and `npm test` running it.** `node --test [PATH...]` (bare path operands only; `--eval`, `--require`, `--watch` and every other flag stay unwrapped) is a compacted test runner. The TAP report drops passing results, their duration blocks and `# Subtest:` lines, leads with `node --test: N passed, M failed`, and keeps every `not ok` block and the `# tests`..`# duration_ms` summary verbatim (`npm test`: 3.2 KB to about 1.2 KB). New bench baseline row `node_test`.
- **`wc` counts.** `wc -l|-w|-c|-m FILE...` (also a join such as `-lw`; never `--files0-from`) has its alignment padding stripped, and `wc -l file_*.txt` is wrapped: the one unquoted glob the policy accepts, with the wildcard in the last path segment and a literal first byte so no expansion can read as an option.
- **`make` echoed recipe lines.** A zero-exit `make` run drops an `echo X` recipe line when the next line is exactly `X`; errors, warnings and failed runs are untouched.
- **Polyglot head-to-head suite.** `scripts/bench-proof/head_to_head.py --suite go|polyglot|all` adds about 20 offline rows over generated Python, Rust and Node projects and generic commands (`pytest`, `cargo build|test|clippy`, `npm test`, `node --test`, `wc`, `make`, `git log --stat`, `cat` of a log); a row whose tool, daemon or cluster is missing is reported as skipped.

### Changed

- **A short `git status` prints no marker.** A status of 30 lines or fewer keeps the branch or detached header, every notice, every path and every XY code, and drops only git's advice text, so it prints with no pointer and nothing is stored: a detached HEAD with one untracked folder prints 61 bytes (217 raw, 95 before). Larger statuses and statuses with ignored files keep the pointer.
- **`--stat` blocks compacted.** `git diff --stat`, `git log --stat` and `git show --stat` drop the `+++---` bars and column padding and group files by directory (`dir: a.go 12, b.go 3`); renames, binary lines and the `N files changed` summary stay. A stat block with an unknown line stays raw. `git log --stat -5` on the polyglot fixture prints 1,911 bytes (12,428 raw; rtk does not cut it). The raw output stays in CCR.
- **A plain passing pytest run prints its closing line.** `40 passed in 0.02s`, with no marker: only the session header (platform, rootdir, plugins) and progress dots go. A run with warnings, skips beyond the count, `deselected`, `xfailed` or any unknown line keeps the summary and the pointer. A failing `pytest -x` drops the `stopping after N failures` notice, and `pytest -v` drops a `FAILED` line whose test has its own header in the failures section.
- **Failing pytest keeps the innermost frame.** Each failure keeps its test name, the innermost frame's `>` line, the `E` lines and the `file:line: Error` location; outer frames and the `=== FAILURES ===` rule go. Collection errors and captured output stay whole. `pytest` on the polyglot fixture prints 177 bytes (326 before; rtk 178).
- **cargo drops code frames.** Diagnostics keep the `error[Exx]:`/`warning:` headline, the `-->` location, label text and `note`/`help` lines; the gutter source lines and `^^^` underlines go, and a lone warning prints as one line. A failing `cargo test` keeps the panic line, assertion and `left`/`right` lines and the `test result:` line, and drops `running N tests`, captions and the `RUST_BACKTRACE` note. `cargo test` prints 352 bytes (660 before; rtk 383). The raw output stays in CCR.
- **A passing `go test` prints one short line.** An all-pass plain run whose lines fold no further is rewritten without loss: the module prefix (from the nearest `go.mod`) and padding go, every package, time and coverage figure stays, and no-test packages share one line. `go test ./internal/lazyre` prints `ok internal/lazyre (cached)`, 28 bytes against 69 raw, with no marker and nothing stored. FAIL, panic, `-v` and stray lines are unchanged.
- **`find` and path lists grouped by directory.** A listing of plain paths (`find`, and `git ls-files`, `rg -l`, `rg --files`, `grep -l` when shorter) prints one `dir/ name name …` line per directory under a `#root:` header; a large `find` keeps about 1 KB of whole directory lines and a `+N more dirs, M more paths` count. `find: …` diagnostics stay verbatim; output with a line that is not a plain path keeps the tree form. The raw listing stays in CCR.
- **Large `ls -l` listings condensed before the cut.** A wrapped `ls -la` over the 16 KiB threshold is condensed to `size name` rows first, then cut to 20 head and 5 tail rows (`ls -la internal/execwrap`: 16,765 to about 1,350 bytes). Time-sorted listings keep their columns.
- **`git status` short form for detached HEAD and conflicts.** `HEAD detached at X` becomes `* HEAD detached at X`, unmerged paths become `UU`/`AA`/`DD`/`AU`/`UA`/`DU`/`UD`, and merge, rebase, cherry-pick, revert and bisect notices are kept verbatim. Any unrecognised line still leaves the status raw.
- **pytest failed runs.** The session header (banner, platform, rootdir, cachedir, plugins, collected), progress lines and `-v` PASSED/SKIPPED/XFAIL lines are cut; a `Pytest: 1 failed, 40 passed in 0.03s` lead line comes first, and the FAILURES and ERRORS sections, FAILED lines, warnings summary and stop notice stay verbatim. Collection errors, `INTERNALERROR`, `no tests ran` and unknown lines keep the run raw.
- **cargo diagnostics.** `cargo build`, `check` and `clippy` read stderr, drop progress lines and group warnings by message (`warning: <msg> (Nx)` with up to 3 locations) under a `cargo build: 0 errors, 1 warning` header. Error frames stay verbatim; an error next to an unknown line (a panic or ICE) keeps the whole run raw. A failed `cargo test` condenses its build prefix the same way.
- **Short retrieve marker on small outputs.** A kept output under 16 KiB (the pre-run threshold) ends with `[downshift retrieve <id>]` (the id is found across sessions); larger outputs keep the full marker. A cut that saves under 64 bytes with no stored original stays raw. Bench corpus with CCR: 71.3%.

### Fixed

- **Relative paths into `/dev`, `/proc` and `/sys`.** A read operand that climbs with `..` and then names a `dev`, `proc` or `sys` segment (`cat ../../../../dev/zero`) is no longer wrapped, as absolute `/dev/...` already was. On harnesses where a rewrite implies approval this kept a never-ending read from running unapproved.

## [0.26.0] - 2026-11-30

Release notes: [docs/releases/v0.26.0.md](docs/releases/v0.26.0.md).

### Added

- **Head-to-head compaction benchmark (`make bench-h2h`, `#258`).** `scripts/bench-proof/head_to_head.py` runs 18 read-only commands in a clone of this repository at a pinned commit, raw and in the form each tool's own rewrite prints (Downshift, and `rtk` when on `PATH`), and reports bytes, tokens as bytes/4, exit code, failure lines and recovery of the original. Method and the 2026-11-30 run: [scripts/bench-proof/README.md](scripts/bench-proof/README.md).
- **`ls -l` condensing and grep block folding (`#256`).** `ls -l`/`ls -la` listings keep `size name` per row (permissions, owner, date, `total`, `.` and `..` dropped; the original stays in CCR). Eight or more `path:line:text` rows sharing a file are folded losslessly, printing the path once.
- **Git revision suffixes and a third pipe stage (`#257`).** `git show HEAD~3`, `git diff HEAD^ HEAD` and similar `~N`/`^` forms are rewritten (single-quoted in the rewrite), and a read-only pipe may have three stages. Output-writing flags (`--output`, `-O`, `--ext-diff`, `sort -o`) stay refused.
- **Refusal stage on skipped commands (`#255`).** Each skip record carries the stage that refused it, so `downshift discover` and missed-savings reports show where coverage is lost.

### Changed

- **Post-run cut threshold by output kind (`#259`).** Unclassified shell output is cut at 2 KiB for searches, git reads and listings, 8 KiB for a ranged single-file read, 16 KiB for two or more files, and 4 KiB otherwise (unchanged). Chosen from 30 days of re-read data; a configured `balanced_threshold_kb` still overrides every kind.

## [0.25.0] - 2026-11-28

Release notes: [docs/releases/v0.25.0.md](docs/releases/v0.25.0.md).

### Added

- **`Read` 8 KiB threshold for lock/log files & verified sub-range dedup (`#245`).** Added `ReadOnlyFileThreshold = 8 KiB` (`read_readonly.go`) for lockfiles, `go.sum`, `*.jsonl`, `*.log`, `*.min.*`, and `*.map` (leaving source code untouched at `64 KiB`) plus line-hash-verified sub-range read deduplication in `read_dedup.go`.
- **Doctor plugin commit lag check & unambiguous harness inference (`#244`).** `doctor_plugin_hooks.go` warns when the installed plugin's commit lags behind the running binary commit; `exec.go` (`inferExecHarness`) infers the harness via `core.AllHarnessCaps()` only when a single harness matches unambiguously.
- **Expanded read-only pre-run policy (`#247`).** Stripped validated `git -C <dir>` prefixes consistently in `policy_readonly.go` and added guarded read-only forms for `FamilyGitTag`, `FamilyGitConfig`, `FamilyGitGrep`, read-only git inspection commands, bare `ls`/`find`, `FamilyDockerPS`/`Images`/`Logs`, and `FamilyGlab` while explicitly blocking `docker exec`.

### Fixed

- **Multi-line EOF newline compaction & PTY non-interactive harness runs (`#246`).** Allowed multi-line outputs lacking only a trailing `\n` to compact cleanly in `colour.go` (preserving single-line `no_final_newline_preserved` and truncated-duration safety) and treated explicit `--harness=<name>` invocations as non-interactive in `execwrap.Run` / `cmd/downshift/exec.go`.

## [0.24.1] - 2026-11-26

Release notes: [docs/releases/v0.24.1.md](docs/releases/v0.24.1.md).

### Added

- **Detached `latest_release.json` cache refresh (`#241`).** `downshift session --panel` spawns a throttled detached background refresh (1 h cooldown via `latest_release.attempt`, disabled when `DOWNSHIFT_NO_NETWORK=1`) when the 24 h release cache is missing or expired, keeping `downshift-agents` update notices fresh automatically.
- **Tight stderr-redirect pipes, safe `/dev/null` chain segments & `|| :` (`#242`).** Allowed tight `|` after `2>&1` and `2>/dev/null`, kept non-guarded chain segments ending in `>/dev/null`, `2>/dev/null`, or `&>/dev/null`, and supported `|| :` alongside `|| true`.

## [0.24.0] - 2026-11-26

Release notes: [docs/releases/v0.24.0.md](docs/releases/v0.24.0.md).

### Added

- **Generic MCP payload pruner & unnumbered `search_cap` (`#233`).** Added `pruneGenericMCP` in `internal/compressor` for oversized generic JSON/object MCP responses and extended `search_cap.go` to handle unnumbered `path:text` match lines.
- **Running version & cached update notice in `session --panel` and `downshift-agents` (`#236`, `#237`).** Added `version`, `latest`, and `update_available` (read strictly offline from `latest_release.json`) to `session --panel`; the agents band now displays `Downshift - vX.Y.Z` (plus `↑ vY.Z.W` when outdated), and the pane and `/ds-agents summary` surface a one-line `downshift update` notice.
- **`git -C`, tight/2-stage pipes & `cat -n` / `sed -n 'A,$p'` (`#238`).** Extracted `gitFamilyOf` into `internal/execwrap/policy_git.go` with safe `git -C <dir>` support, added `unquotedPipes` and 2-stage read-only pipe tails (`policy_pipe_chain.go`), and allowed `cat -n` and `sed -n 'A,$p'` in `policy_read.go`.

### Changed

- **Quote-aware chains, safe read-only families & targeted quoted rules (`#235`).** Made `splitChain` quote/escape-aware and raised `maxChainSegments` from `8` to `32`; added guarded read-only support for `FamilyWc`, `FamilyFind`, `FamilyGrep`, `FamilyRg`, `FamilyFileRead`, and `FamilyGitFetch`; scoped `quoted_rules.go` to matching command binaries.
- **Post-run stderr routing, scaled verbose fallback, widened pipes & 512 B read dedup (`#234`).** Compacted family stderr reports (`git fetch`/`pull`/`push`, test runners), added `BalanceBytesScaled` fallback for verbose `WebFetch`/MCP results, widened `grep`/`sort`/`uniq`/`cat` piped extractors, and lowered repeat-read dedup floor to `512` B.
- **`FamilyNone` non-zero exit fallback (`#239`).** Allowed unclassified failing commands over the balanced threshold to use `BalanceFailed` when CCR stores raw output (keeping `CompoundRefusesRawStore` and `anti_loop_bypass` guards intact).

### Fixed

- **Discover zero-timestamp leak & background Bash classification (`#232`).** Fixed zero-timestamp leakage in `internal/missedsavings/scan.go` and classified `run_in_background` Bash tool calls as `KindSkipped` (`background`).

## [0.23.0] - 2026-11-25

Release notes: [docs/releases/v0.23.0.md](docs/releases/v0.23.0.md).

### Added

- **Sentry & Datadog MCP payload pruners (`#226`).** Added semantic JSON pruners in `internal/compressor` for `mcp__sentry__search_issues`, `mcp__sentry__search_events`, and `mcp__datadog__execute_code`, cutting fixture payloads from `4,682 -> 2,497` bytes (`-46.7%`).
- **Idempotent MCP doc deduplication (`#230`).** Deduplicates identical idempotent MCP doc/skill reads within the same session into a short CCR pointer.

### Changed

- **Slimmer `providers` MCP response (`#222`).** Omits static `agent_default_tiers` unless `include_agent_tiers: true` is passed, cutting the default payload from `1,089 -> 176` bytes (`-83.8%`).
- **Docs standardized on `downshift compact` (`#221`).** Updated `skills/downshift-orchestrator/SKILL.md` and 13 documentation files to use `downshift compact`.

### Fixed

- **Discover postrun coverage (`#223`).** `downshift discover` now counts postrun compaction (`exec-events` and `[downshift compact: X to Y bytes]`) separately for bash and MCP tools.
- **No re-compaction on `retrieve` (`#224`).** Exempted CLI and MCP `retrieve` outputs from postrun compaction (`PassthroughRetrieve`).
- **Sensor & telemetry accuracy (`#225`, `#229`).** Recorded real `applied` and `reduced_bytes` with rotation in `context-compactions.jsonl`, added tool/family + windowing to `exec-retrievals.jsonl`, and propagated `childend` effort/complexity/verification fields into `events.jsonl`.
- **Unified reporting & doctor hygiene (`#227`, `#228`).** Unified `report`/`stats` compaction windows, classified inner families of compound shell commands (`cd &&`, `for`, shell functions), collapsed inactive harness warnings (>30d), and flagged stale `scores.json` (>7d) in `doctor`.

## [0.22.0] - 2026-11-23

Release notes: [docs/releases/v0.22.0.md](docs/releases/v0.22.0.md).

### Added

- **Compactor execution timeout (`DOWNSHIFT_EXEC_TIMEOUT`, `#219`).** Optional Go duration (such as `30s` or `2m`) bounds `downshift compact` child execution and exits `124` on timeout (unset or invalid means no timeout).
- **Non-TTY prompt guard in `downshift compact` (`#219`).** Injects `GIT_TERMINAL_PROMPT=0` and `GH_PROMPT_DISABLED=1` when `stdin` is not a terminal so background `git`/`gh` commands fail fast instead of hanging on interactive prompts.

### Changed

- **Telemetry readout split & explicit startup wiring (`#218`).** Split readout helpers into `internal/telemetry/readout` and moved cross-package runtime hook registration into explicit `wireRuntime()` startup wiring in `cmd/downshift`.
- **Dependencies (`#216`, `#217`).** Bumped `charm.land/bubbletea/v2` (`2.1.1 -> 2.1.2`) and `actions/setup-go` (`7.0.0 -> 7.1.0`).

## [0.21.0] - 2026-11-23

Release notes: [docs/releases/v0.21.0.md](docs/releases/v0.21.0.md).

### Added

- **Prompt-cache health & CCR retrieval share telemetry (`#212`).** `downshift report` and `downshift stats` track `cache_write` and uncached `input` alongside `cache_read` to surface per-harness `cache hit %`, and expose CCR retrieval share (`% of cut`) as a loss-of-signal sensor.
- **1-command offline proof benchmark & public live A/B kit (`#213`).** Added `make bench-proof` (`scripts/bench-proof/`) to verify compaction + lossless CCR recovery (89.2% byte cut across 4 fixtures), debug signal + active `anti_loop_bypass`, prompt-cache prefix invariance, and `.downshift/policy.json` risk floors offline, alongside `scripts/bench-ab/` and [docs/guides/reproduce-benchmark.md](docs/guides/reproduce-benchmark.md).
- **Prompt-cache safety & vendor-neutral documentation (`#214`).** Added [docs/features/prompt-cache-safety.md](docs/features/prompt-cache-safety.md) and documented active anti-loop safeguards, native `/compact` coexistence, and local proof verification across [docs/features/compaction.md](docs/features/compaction.md), `README.md`, and `docs/pt-br/README.md`.

### Fixed

- **Active anti-loop bypass on repeated failures (`#211`).** After 2 consecutive identical failing CCR digests in the same session within 30 minutes, lossy compaction steps aside (`anti_loop_bypass`) and delivers verbatim raw output until a passing run clears the streak.

## [0.20.1] - 2026-11-22

Release notes: [docs/releases/v0.20.1.md](docs/releases/v0.20.1.md).

### Fixed

- **Zero-allocation prompt word count (`#209`).** `internal/classify` counts prompt words without allocating a `[]string` via `strings.Fields`, eliminating ~130k-element allocations on 900 KB prompts and stabilizing `TestClassify900KBUnder500ms` under CI load.

## [0.20.0] - 2026-11-21

Release notes: [docs/releases/v0.20.0.md](docs/releases/v0.20.0.md).

### Added

- **Lossless pass and shapes for unclassified output (`#184`, `#196`, `#197`, `#202`).** Output with no family loses ANSI codes, progress lines and exact repeats; grep rows group by file, diffs and path lists get compact shapes with repeated directory prefixes factored out. Shapes also run inside an agent's own `head`/`tail` limit, where the byte cut stays off.
- **Byte-budget cut stored in CCR (`#190`, `#198`, `#203`).** Unclassified output over the threshold keeps its head and tail within a byte budget once CCR stored the raw text; long path listings take the shorter cut, and output just over the 4 KiB post-run threshold is cut proportionally.
- **rtk-style passes (`#207`).** Lines over 300 bytes are capped, runs of near-identical lines fold to first, count and last, shell JSON is pruned, and diffs over 8 KiB keep one context line per side. Each pass stores the original in CCR first and never touches lines with error words.
- **Family fallback cut (`#206`).** When a family compressor cannot parse its output (an unrecognized `go test -v`, a failing `make`), the balanced cut runs instead; a failed run keeps every failure line plus three after it.
- **Piped and chained family commands (`#204`, `#205`).** `go test ./... | tail -20` reaches the Go test compressor after the run, and each allowlisted segment of a `&&`/`;` chain (up to 8) is wrapped before the run.
- **Session dedup (`#194`, `#201`).** A repeated file read or any repeated unclassified output in the same session becomes a pointer to the first copy.
- **More families and pipes (`#167`–`#172`).** `swift test`, `ctest`, `mix test`, `git branch`, `git remote`, `git ls-files`, `ls`, safe redirects and text pipes; MCP JSON results (including escaped JSON, `#195`) and Grep/Glob tool results are pruned.
- **Measurement (`#175`–`#183`, `#186`, `#187`, `#191`, `#199`, `#200`).** `downshift report` breaks the `other` family down by program, line bucket and net saving, explains unknown-harness rows, and shows subagent outcomes by spawn origin, tier and agent type; Claude Code subagent API-error and interrupt ends are recorded; a local opt-in sample of raw output measures the next gains.

### Changed

- **Fetch output stays out of CCR (`#176`).** Commands that may print credentials are never stored, so their output is never cut with loss.
- **Experimental surfaces (`#189`).** `gateway` and `discover` are marked experimental; frozen packages reject new importers.
- **Cursor quota bridge extension moved out of `internal/` (`#192`).**

## [0.19.0] - 2026-11-19

Release notes: [docs/releases/v0.19.0.md](docs/releases/v0.19.0.md).

### Added

- **Quota estimate and skill parity across `stats`, `report`, and the `downshift-agents` pane (`#155`).** Per harness, `downshift stats` and `downshift report` (markdown, `--text`, and `--json`) weigh the subagent tokens placed against the session model at the session tier and at the tier they ran on (weights small 0.05, cache read 0.1, mid 1, frontier 2, Claude API list rates 2026-11-16) and print how much lower the quota use was. Unitless, never summed across harnesses, labelled as assuming the same tokens. `report --json` carries it as `routing_tokens.quota_by_harness` and `tokens_by_harness[].quota_estimate`; `downshift session --panel` and the `downshift-agents` pane expose and display the harness `quota_short` estimate plus 30-day `skills` (`ponytail`) and `adoption_line` parity.
- **Shell completions (`#158`).** `downshift completion [bash|zsh|fish|powershell]` generates shell completion scripts for all commands, subcommands, and top-level flags (covered by `docscheck`).
- **Windows installer and Homebrew documentation (`#159`).** Added `install.ps1` with SHA-256 verification and documented `brew install tiagovilasboas/tap/downshift` alongside the PowerShell one-liner.
- **Open-source community, security, and CI hygiene (`#157`).** Added `.github/FUNDING.yml`, `SUPPORT.md`, `.github/dependabot.yml`, `.devcontainer/devcontainer.json`, `.github/workflows/codeql.yml`, `.github/workflows/scorecard.yml`, `actionlint` in `lefthook.yml`/`Makefile`, and `internal/archtest/workflows_test.go`.

### Changed

- **Documentation clarity (`#156`).** Highlighted practical daily workflows across `README.md`, `docs/pt-br/README.md`, and guides.
- **Dependencies (`#160`).** Bumped `charm.land/lipgloss/v2` from `2.0.6` to `2.1.1`.

## [0.18.1] - 2026-11-18

Release notes: [docs/releases/v0.18.1.md](docs/releases/v0.18.1.md).

### Fixed

- **Post-tool-use rewrites in suppressed permission modes and background runs.** Postrun now evaluates full `WouldRewriteEvent` against the parsed hook payload instead of command-only `WouldRewrite`, so commands rejected as `not_read_only` in PreToolUse still compact and log in PostToolUse (#149).
- **Accounting and retention fixes.** Direct compactor correctly classifies entries by `Entry == "direct"`, secondary CCR `KeptIDs` and Routing tokens are preserved across postrun and retrieval matching, and log rotation retains up to 6 rotated generations (`.1`..`.6`) across Windows and Unix (#149, #150).

### Added

- **`agent-desktop` read-only snapshots and cross-harness parity.** Added `agent-desktop` (`snapshot`/`find`) to read-only families, added SessionIdentifier for `antigravity`, wired `kiro.HandlePostToolUse`, set `SkillsDir` for `opencode` and `antigravity`, and wired Cursor's skills directory (#149, #150).
- **Honest skill adoption telemetry (`ponytail`).** Added `OutcomeSkillUsed`, strict skill name allowlisting, Claude Code PostToolUse skill observation, and `Adoption.Skills` summary display (#149).
- **Compositor-friendly `web-motion` skill and `coder-front` guidance.** Added plugin-only `skills/web-motion/SKILL.md` with compositor-only motion rules, updated `agents/coder-front.md` to drop Canvas 2D / Web Worker motion defaults in favour of DOM + WAAPI/CSS, and added matching frontend playbook guidance (#152).

## [0.18.0] - 2026-11-17

Release notes: [docs/releases/v0.18.0.md](docs/releases/v0.18.0.md).

Projected effect: about 3.5x to 4.5x more tokens cut per month on the same workload, from about 1.0M to about 3.5M to 4.5M (saved bytes / 4). A projection over one operator's last 30 days of Claude Code transcripts, not measured after the release: [compaction projection](docs/evidence/compaction-projection-2026-11-17.md).

### Added

- **WebFetch and MCP results are compacted after the run on Claude Code.** `mcp__*` results (answered with `updatedMCPToolOutput`) and `WebFetch` results (`updatedToolOutput`) over 4 KB go through the balanced cut with the raw output kept in CCR. Errors (`isError`) and image or other non-text blocks stay whole; Read keeps its 64 KB rule. `downshift setup` and the plugin wire a new `WebFetch|mcp__.*` PostToolUse matcher; run `downshift setup --yes` or `claude plugin update downshift@downshift` to get it (#145, #147).
- **Nine more command families compress.** `terraform plan`, `cargo clippy`, `cargo tree`, `docker logs`, `kubectl logs`, `composer`, `artisan` and `sail artisan`, and `az pipelines` are wired to their compressors, each with a fail-open guard on danger words and with clean and preserve corpus fixtures (#144).
- **JSON pruning for `gh api` and `curl`.** Valid JSON over 512 bytes drops `*_url`, `node_id`, `gravatar_id`, `_links` and `url` values over 80 bytes, and arrays over 20 items keep 20 and a count. IDs stay exact. Malformed JSON, a failed run and `agent-desktop` snapshots pass through (#143).
- **`gh pr checks`, `gh pr diff`, git lists and `wc`.** `gh pr checks` becomes a FAIL / PENDING / SKIP / PASS table with a summary; `gh pr diff` over 120 lines becomes per-file stats and hunk headers; `git ls-files`, `ls-tree`, `branch`, `worktree`, `remote` and `wc` over 40 lines keep the first 25 lines and a count (`wc` keeps its `total`); `ls -l` without directories is recognised (#143).
- **Read-only `downshift` subcommands are compacted**: `stats`, `discover`, `report`, `doctor`, `version`, `help`, `session` and `models`. `compact`, `exec`, `compactor`, `setup`, `enable`, `uninstall` and `retrieve` are never wrapped (#141).
- **`downshift discover --dedup`** counts each tool result once by `tool_use_id`, and the report splits coverage into Bash and non-Bash output (#139).
- **Very large file reads are cut after the run on Claude Code.** A Read result over 64 KB (`postrun.ReadThreshold`) keeps its head and tail verbatim and cuts whole middle ranges, with the raw text kept in CCR, so later edits still match. Smaller reads are never touched (#138).

### Changed

- **Post-run cut from 4 KB.** The Claude Code post-run hook applies the balanced cut above 4 KB (`postrun.PostRunBalanceThreshold`) instead of 16 KB, and safe chained, quoted, `VAR=x` and absolute-path commands use their inner family's compressor. An explicit `balanced_threshold_kb` sets both thresholds. `downshift doctor` reads `outputs over 16 KB (post-run over 4 KB)` (#140, #147).
- **More commands are wrapped before the run.** `;` and `&&` chains, quoted globs, binaries under known bin directories (`/opt/homebrew/bin`, `/usr/bin`, `/usr/local/bin` and others; the deny and ask rules see the bare name), and bare `| head` / `| tail` (10 lines). The command size limit goes from 512 to 2,048 bytes. Arbitrary absolute paths, redirects, substitutions, `||` and pipes to anything else are still refused (#137, #142, #147).
- **Large `git diff`, `git show` and `git status` are summarised.** A diff over 120 lines keeps per-file `+add -del` stats and hunk headers (secret lines fail open); `git status` over 30 lines is grouped into staged, unstaged and untracked with counts and the first five of each, with conflicts kept raw (#146).
- **The MCP `providers` tool returns a smaller payload**: empty fields are omitted and the history is capped (#141).

## [0.17.2] - 2026-11-16

Release notes: [docs/releases/v0.17.2.md](docs/releases/v0.17.2.md).

### Fixed

- **`downshift doctor` counts only hook-written events as proof the hook ran.** The `last hook event` check accepted any event with the harness name, so a `git` or `mcp` event could report OK for a harness whose hook never fired. It now warns and says how many events came from other sources.

### Added

- **`downshift doctor` reads the event log for bridge harnesses such as OpenCode**: `last hook event`, completion and `rewrite honored` now run for a harness whose glue is a bridge plugin, not a hook file. No tier changes.

### Changed

- **Hooks stay fast as the event log grows.** Plain tool calls return before the child-end recorder reads the log, and record paths read only its last 4 MiB. The MCP instructions (1,950 → 897 B), the largest tool descriptions, the SessionStart context (735 → about 250 B) and the longest skill descriptions are shorter, with every trigger phrase kept.
- **Git hooks no longer re-run a gate that already passed.** The pre-push hook now runs `make check` instead of `make check-changed` then `make test-changed`. It covers the same ground (gofmt, `go vet` for host, Windows and Linux, and the tests of the changed packages and their dependents, selected by the script CI uses), but runs the stages at once, through the Go test cache, and skips a tree that the last green `make check` already passed. Measured on a one-package change: 142 s before, 4 s on a new edit, 1 s on a push right after a green `make check`. Over the last 25 sessions, pushes had taken 433 minutes in total (p90 160 s). The pre-commit tests use the Go test cache as well. CI and `make check-full` still run uncached.

## [0.17.1] - 2026-11-12

Release notes: [docs/releases/v0.17.1.md](docs/releases/v0.17.1.md).

### Fixed

- **The search cut no longer cuts text that is not search rows.** In 0.17.0 a command led by `grep`, `rg` or `git grep` was cut whatever followed the search, so `grep -n x f && sed -n 1,60p f` or `grep x; cat f` lost file text the agent asked for, and a `grep -l` file list, a `uniq -c` count or Windows paths (`C:\…`) were grouped as one file and cut to 25 lines. The cut now runs only when at least nine lines in ten are search rows (`path:N:text`, `grep -C` context lines kept beside their match, Windows drive kept in the path). It respects an explicit `| head -n N` or `| tail -n N` that the output fits, and it looks past a leading `cd dir &&`. Re-measured over the same 14 days: 13 outputs cut, 22 KB saved. One later call needed a dropped row and can run `downshift retrieve`. The 0.17.0 figure (183 cuts, 210 KB) counted the wrong cuts above as savings.

### Changed

- **`rg` output under 16 KB is cut in `downshift compact` too**, on every harness, with the same rows per file and the raw output kept for `downshift retrieve`. `grep` and `git grep` already kept 20 matches per file there. A cut row now ends with ` …` instead of ` … (N more bytes)`.

## [0.17.0] - 2026-11-11

### Security

- **Built with Go 1.27.4** for GO-2026-6859 in the standard library's `net/http`, reachable from the OpenCode adapter. govulncheck reports no vulnerabilities.

### Changed

- **Search output led by `grep`, `rg` or `git grep` is cut at any size once its raw output is kept.** A command such as `grep -rn x . | head` or `git grep -n x | grep -v y` has no family, so until now its rows reached the model whole under 16 KB and were cut as a log above it. After the run (post-run hook, CCR on, balanced cut on), the rows are grouped by file in the order the search printed them, with the first 25 kept per file and 200 in all. Once a row is dropped, every kept row is cut at 80 bytes and says how many it lost. Each file that lost rows ends with a count, and `downshift retrieve` returns everything. Commands led by a file read (`cat f | grep x`) are never cut, nor is a run that exited with 2 or more. Over 14 days of real transcripts, this cut 183 of 1,312 search outputs under 16 KB and saved 210 KB (10% of their bytes). A later tool call needed a dropped row in none of the 183.

### Fixed

- **kiro-cli 3.x subagent spawns are recorded.** kiro-cli spawns through a `subagent` tool that names no model, which the KiroCrew adapter did not recognise, so those spawns left no row. They are now observed like Kiro IDE spawns: the decision is recorded with reason `observation-only`, the spawn is never blocked (there is no model to ask a respawn with), and `downshift setup` adds a `subagent` postToolUse matcher for the child end. Run `downshift setup` again to add it. The observation logic Kiro IDE and KiroCrew share now lives in `core.ObserveSpawn`.

## [0.16.0] - 2026-11-11

Release notes: [docs/releases/v0.16.0.md](docs/releases/v0.16.0.md).

### Changed

- The RSpec, dotnet test, Cypress and `go test -v` pass lines drop their duration when the raw output is kept, as Pytest and the others already did: `PASS rspec: 12 examples, 0 failures`, `Cypress: PASS (4 tests: 4 passing, 0 pending, 0 skipped)`. Zero exit only; any other shape stays whole. Bench with CCR on: 69.3% to 69.4% (59,774 to 59,719 bytes).
- A passing `make` or script log now folds a complete `go test -v`, pytest or vitest run inside it to that runner's own pass summary, not only plain `go test` package rows; every other line stays verbatim and in order. A failure of any runner anywhere, a truncated block, or a line inside a block that the runner did not print (console output, `t.Log`, a warning) keeps that output as today. jest and `pytest -q` are left out: their runs have no certain first line. A 48-line `make test` fixture goes from 1,690 to 476 bytes before the marker.
- A passing test run has a shorter summary when its raw output is kept (CCR on, the default). `go test` rows (`ok pkg 71.4%`, `? pkg [no test files]`) and their ` under <prefix>` are cut: the header keeps the package and no-test counts and states the coverage range (`coverage min 59.2% max 100.0%`), which is the lowest package, not every one; the trailing duration (` in 0.42s`, ` in 98ms`, ` in 00:02`) is cut from the Pytest, Cargo test, Playwright, Vitest and dart/flutter test count lines. Names, timings and per-package coverage come back with `downshift retrieve <id>`. Zero exit only; a line the compressor did not recognise stays verbatim; with no kept copy (CCR off, store refused) the summary is today's, rows and timing included. The raw count never changes. Bench with CCR on: 68.3% to 69.3% (61,717 to 59,774 bytes); `go_test` 52.7% to 66.1%, `pytest` 82.9% to 84.4%; CCR off is unchanged (52.6%).
- The compaction marker is shorter and says whether the cut is final. A kept copy reads `[downshift compact: N to M bytes; downshift retrieve <id>]` (23 bytes shorter: no `compacted ` or `full output: `); with no copy (CCR off, a clean run with `"ccr": false`, `curl`, `wget`, `glab`, or a failed store) it reads `[downshift compact: N to M bytes; original not kept]`, so the agent knows the cut cannot be undone. Corpus marker bytes with CCR on (the default) fall from 10,772 to 8,200 (about 643 tokens); with CCR off they rise from 5,429 to 6,446 (about 254 tokens, the cost of the note). Bench: 52.6% with CCR off (was 53.1%), 68.3% with CCR on (was 67.0%), 59.3% on lossless families (was 59.9%); `baseline.tsv` is re-accepted for that reason. Outputs of a few dozen bytes whose marker no longer fits pass through raw. The older spelling is still read, never printed. The docs no longer say CCR off keeps outputs lossless: only the balanced log, diff and search cut needs stored output; family summaries still cut.
- The retrieve hint in a compacted output names the session when one is known: `downshift retrieve --session=<12 hex> <id>` (also on post-run markers and the spooled-output line). `downshift retrieve` accepts `--session=` and records it on its row, and a read is then charged only to the runs of that session that kept the id. Without a session the hint is unchanged. A read made through the MCP `retrieve` tool, and rows written before this change, stay per id; the tool takes the last word of a pasted hint as the id.

### Fixed

- The notes `compact` appends after a compacted output (`2>/dev/null`, `|| true`) now count in the "never longer than the raw output" check and in the emitted bytes, so a small output can no longer leave longer than the program printed it.
- A saved-bytes figure no longer loses savings to a retrieval made by another session that kept the same output.
- The session hint cannot make a folded output longer than the raw one.
- `docs/guides/ccr.md`, `docs/features/compaction.md` and `docs/design/architecture.md` quoted stale or wrong figures and claims (bench totals, retrievals not subtracted, `curl` and `wget` not allowlisted, a function that does not exist). The cited-figure test now covers the first two.

### Added

- **The bench report cannot go stale.** `go test ./internal/compressor` now fails when `docs/reference/bench.md` differs from what `make bench` would write, so a compressor change ships with its figures.
- **Post-run rows name the program inside a compound command.** A post-run row of a shell command the wrapper refuses for a metacharacter (a pipe, a redirect, a list, a substitution) now carries `inner`, the first allowlisted program found in its segments (`go-test` for `cd x && go test ./... | tail`), and `kind`, its shape (`pipe_other`, `redirect`, `subst`, ...). Both are fixed codes, never command text, and are absent on every other row. They measure where widening the wrapper would cut tokens; nothing is wrapped or compacted differently.
- **Post-run honor check in `downshift doctor`.** A `post-run replacement` row per harness counts, over the latest 200 compacted post-run rows, how many the harness used (honored), could not be found, mismatched in length, or could not be verified. Honored means a transcript result carries the row's kept id in its retrieve hint at the emitted length or one byte less, each result used once. Rows without a kept id, without a transcript reader, or outside the transcript coverage stay unverified, and a harness warns only when it has checked rows and none honored. On Claude Code the read is offline, in memory and bounded (60 files, 8 MiB each, 64 MiB, 3 s), one pass per line. The report note now calls post-run figures output offered to the model. New `postrun.ClassifyHonor` and `hookport.Port.ReadToolResults`.

## [0.15.0] - 2026-11-11

Release notes: [docs/releases/v0.15.0.md](docs/releases/v0.15.0.md).

### Added

- **`downshift update`** installs the latest release and refreshes every harness in one command, on macOS, Linux and Windows. It reads the tag from the releases page (no API call), downloads the archive for this platform, checks its sha256 against `checksums.txt` (and the build provenance when `gh` is installed), and replaces the binary in place; a failed check leaves the old binary untouched. Then the new binary runs `setup` (diff, then a question; `--yes` skips it) and `doctor`. A current binary skips the download and still runs setup. `--check` only reports, `--version vX.Y.Z` installs a named release. New package `internal/selfupdate`.

### Changed

- The README and docs diagrams (21 SVGs and their PNG copies) and the four README raster artworks are drawn in a symmetric pencil-sketch style. Colours, text and logos are unchanged. The scripts live in `docs/brand/sketch/` (`sketch_svg.py`, `sketch_raster.py`).

## [0.14.0] - 2026-11-10

Release notes: [docs/releases/v0.14.0.md](docs/releases/v0.14.0.md).

### Added

- **Quoted commands inside compound shapes and chains are compacted.** The command a shape (`cd <dir> && …`, `… 2>&1 | tail -N`) or a chain (`;`, `&&`) wraps may now hold quoted words, lexed by the quoted policy, as in `go test -run 'A|B' ./... 2>&1 | tail -20`. Every part kept as written (other segments, the `cd` dir, the tail/head pipe) stays on the strict safe-byte gate, and a quoted part that is not allowlisted refuses the whole line. `|| true` and a `2>/dev/null` before a `2>&1` merge stay refused there, deny and ask rules still apply to every part, and the exit code is the program's own. Measured by replaying one week of local Bash commands in memory: 419 more commands wrap, about 3.9% of metachar refusals. `maxCommandBytes` stays 512: with no limit, 11 of 4,133 long commands would wrap.
- **Post-run compaction, on by default on Claude Code.** The `PostToolUse` hook now answers `updatedToolOutput` where a hook can replace a tool's result (new capability `ReplacesToolOutput`; Claude Code only). A shell command the pre-run rewrite did not wrap (a pipe, a redirect, a long command) gets the wrapper's own compaction after the run: its family's compressor when it is one plain allowlisted program, otherwise the balanced cut once CCR stored the raw output; stderr is cut only when it alone is over 16 KB. A Grep or Glob result over 16 KB keeps the first matches of each file and a count of the rest, or the head of a file list, under 13 KB, with the raw text in CCR. Only `stdout`, `stderr`, `content` and `filenames` are rewritten, and only when the result carried them; every other field is sent back as received. Read results are never changed. A command the pre-run hook wraps and an output that already carries the wrapper's marker are left alone. Each call is logged with entry `post_tool_use`, so `report` counts it. Measured: `go test -v ./internal/compressor/ 2>&1 | cat` 592 KB → 12 KB (the wrapper gives 11 KB on the plain command); a 2,000-match Grep 157 KB → 12 KB. `DOWNSHIFT_POST_COMPACT=0` turns it off; `DOWNSHIFT_EXEC=0` or `"exec": false` too. Design and measurements: [post-run compaction](docs/design/post-run-compaction.md).
- `downshift compact --harness=<name>` names the harness a run belongs to. The shell-rewrite hook of every harness and the steering `downshift setup` writes add it, so runs from a harness whose shell exports no session variable (Antigravity, Kiro, Cursor) are no longer counted as `unknown` in `report`. Run `downshift setup` again to refresh the steering.
- **Balanced compaction, on by default in every harness.** An output over 16 KB whose raw output CCR stored is cut to what the agent acts on first: a log keeps its head, tail and failure lines; a diff keeps every file and hunk header and the first lines of each hunk; a search keeps the first matches of each file and counts the rest. The marker names the `downshift retrieve` id for everything cut. Measured on this repository: `go test -v` 591 KB → 33 KB, `git grep` 1.35 MB → 20 KB, a 216 KB `git diff` → 63 KB. `DOWNSHIFT_BALANCED=0` or `"balanced": false` keeps outputs lossless; `downshift doctor` shows the mode. The compact steering setup writes for harnesses without a rewrite hook explains the cut and `retrieve`.
- Output over the Compactor's 2 MB hold limit is no longer printed whole when CCR keeps every run and balanced compaction is on: stdout past the limit goes to a private temporary file, memory keeps only its first 24 KB and last 8 KB, and the run prints the head, `… N bytes cut (downshift retrieve <id>)`, the tail and the marker. The exit code is the program's own. Measured on this repository: `git grep -n "[est] "` 13,647,888 bytes printed 32,876 bytes, and `downshift retrieve` returned every line (171 secret-looking lines withheld by the CCR redaction). With CCR or balanced off, past 32 MiB, or when the store refuses it, the run streams raw as before.
- Balanced limits in `context-optimization.json`: `balanced_threshold_kb`, `balanced_log_head`, `balanced_log_tail`, `balanced_hunk_lines`, `balanced_diff_lines`, `balanced_matches_per_file` and `balanced_match_lines`, read once by the command and passed to the Compactor; an absent or zero key keeps its default. The `downshift doctor` `compactor mode` line prints the values in effect.
- `report` names why a run streamed raw: `too_large` (over the hold limit, raw output not kept), `stderr_output` (stderr while a terminal is on stdin) and `hold_timeout` (held past the hold bound). Those runs used to show as `reason not recorded`.
- `downshift doctor` reads the feature flags a harness needs from its own config, declared as data on the setup target (`setup.Target.FeatureFlags`): for Codex, `[features] hooks` (or the older `codex_hooks`) and `multi_agent_v2` in `~/.codex/config.toml`, reported as `feature hooks` and `feature multi_agent_v2`. When the hooks are wired but no event from that harness was ever recorded, `last hook event` names the exact fix from the target's data: set the flag, run `/hooks` in Codex to trust the hooks, open a new session.
- Support tiers in the harness matrix: **Supported** (`doctor` verified the hook in a real session), **Beta**, **Experimental**, each harness with its evidence and what moves it up. The README tables (English and Portuguese) follow them: Claude Code Supported; Codex, OpenCode, KiroCrew and Kiro IDE Beta; Cursor and Antigravity Experimental.
- A Codex wire conformance test checks every PreToolUse answer the Codex adapter emits (shell rewrite, spawn rewrite, neutral) against the rules of the Codex hooks engine: `updatedInput` only with `permissionDecision: "allow"`, no bare `allow`, no `ask`, no unknown field. The adapter already met them; the test keeps it so.

### Changed

- The `downshift-agents` band shows a muted `Compact 0/45` (compacted/commands) when the session cut nothing, and `Compact —` with no runs, instead of `Compact ~0*` in the warning colour. The pane card says "N runs, none cut: outputs were small, compound, or outside the allowlist" in place of `Output cut 0 B (0%)`, and a zero tokens-saved row is muted.
- The post-run hook reads a payload up to 16 MiB where the harness can replace tool output (Claude Code), so a large result such as a 1.2 MB `git log -p | cat` is compacted instead of passing whole. Every other hook keeps the 1 MiB cap; the read keeps its 2 s deadline and any failure still leaves the result as it was. Owner decision, 2026-11-10.
- Faster start: the classifier's signal tables, risk signals and domain lexicon are built on first use instead of at process start. Every hook call and every wrapped command starts the binary, and most never classify a task. Measured on one machine: `downshift version` 36 ms to 19 ms, the Bash hook 36 ms to 20 ms, `compact -- git status` 47 ms to 30 ms.
- Faster start, part two: the ~390 package-level regular expressions (internal/compressor alone took ~9 ms of init) now compile on first use through the new `internal/lazyre`, so package init dropped from about 14.7 ms to 1.3 ms. Median of 30 runs in an isolated home on one machine: `downshift version` 20 ms to 4.6 ms, a Bash PreToolUse payload piped into `downshift claude-code` 20 ms to 5.5 ms, `compact -- git status` 30 ms to 16 ms. A startup guard in `internal/archtest` fails on a new regexp compiled at package init, and every package that declares lazy expressions compiles them all in a test.
- `downshift help` leaves out commands `internal/clispec` marks experimental (`context`, `learning`, `loop`) and the maintainer tools (`eval-outcome`, `probe`); `downshift help --all` lists them under Experimental or Maintainer, now including `learning` and `loop`. They stay callable, and `docs-manifest` flags them `"experimental": true`.
- The package behind `downshift discover` is renamed to `internal/missedsavings`, so its name no longer reads like `internal/discovery`, which does a different job. The command is unchanged.
- A docs check compares the compaction figures that README (EN and PT), the PT benchmark page, `llms.txt`, the true north and the evidence guide cite with `docs/reference/bench.md`; refreshing `bench.md` without them fails `make check`.
- Balanced diff cut: 30 lines per hunk and 250 in all (was 40 and 600). `bench.md` gains a **Balanced: large outputs** section on four real outputs of this repository over 16 KB: 76.3% fewer bytes with balanced, 35.0% with the lossless compressor alone. The synthetic corpus totals are refreshed after #60 (113 fixtures: 67.0% with CCR, 53.1% without, 59.9% lossless) and every citation is updated.
- The `downshift report` screen (in a terminal) shows one block per harness: **Compactor** (tokens kept out, share of output cut with the bytes, runs and compacted, hook against direct runs, read back with `retrieve`, the top three families) and **Routing** (subagents routed and their verdicts, share on a cheaper model, moved by Downshift, premium preserved, rework), plus quota. Bars show real shares; a harness with nothing measured says so in one line. The Savings tab drops the repeated Compactor line.
- `downshift setup` wizard: it draws in place below the command instead of full screen, so the choices stay in the terminal history; a new **Profile** step after the harnesses offers *Essential* (hooks, plugin, steering, project policy; the default), *Complete* (every component on by default, then the worker question) and *Custom* (the full list, as before); each component's line says what it does for you; and the run ends with a summary (a green check, harnesses, profile, components, the equivalent command and the next steps). A profile never selects a component a flag turned off or a destructive one. Flags and `--yes` are unchanged.
- `downshift report` opens with what the agents pane shows, per harness: tokens saved, share of raw output cut, runs and compacted, hook against direct calls, bytes read back with `retrieve`, spawns by model change, effort change and held, and the share of subagent tokens on a cheaper model (`summary_by_harness` in `--json`). The family table gains a `cut` column.
- `downshift report --daily` and `--history` add `runs` and `compacted` per harness, so a day with runs and nothing compacted reads apart from a day with no runs.
- A run that writes on stderr no longer streams its whole output raw. Both streams are held in write order; the compressor reads stdout as before and the stderr lines follow the compacted stdout whole, on stderr, and output that stays raw is replayed in the order it was written. Measured: a 147 KB `make` run with one stderr warning printed 11 KB plus the warning (147 KB before); the same run failing printed 6.4 KB with its failure line, its warning and its exit code. With a terminal on stdin the first stderr byte still releases the output, so a prompt is never hidden.
- A failure line longer than the 300-byte line cap of the balanced cut keeps its first 300 and its last 200 bytes, cut on a character boundary: an assertion often ends the line.
- The CCR store keeps up to 32 MiB per entry and 128 MiB in all (8 MiB and 64 MiB before), so a spooled output fits.

### Fixed

- `downshift doctor` no longer says quota routing "runs on a stale reading". It asks the gate's own rule and says what happens: the gate holds model rewrites for an hour after the reading expires, then routes as if there were no quota reading. The quota guide documents that the Claude Desktop Code tab and `claude -p` never run the statusline, and how to refresh the reading.
- `downshift version` typed in a terminal prints its line and exits; it no longer opens the console. The console still lists it (new `Plain` flag on a console command).
- The README intro (EN and PT) cited 67.1% on 110 fixtures, `llms.txt` 62 lossless fixtures and the PT benchmark page 110 fixtures and an old lossy row; they now match `bench.md` (67.0% on 113, 64 lossless).
- `downshift report --daily` and `--history` no longer count bytes read back with `retrieve` as saved; they now match `report`, `stats` and the pane.
- Text no longer says a hook cannot replace tool output on Claude Code: Claude Code's PostToolUse accepts `updatedToolOutput` for built-in tools, Codex's accepts no replacement. `doctor`, `context status`, `context enable`, the native provider notes, the context-optimization and architecture docs and the harness matrix (new "Tool output replacement" section) say which harness allows it and that Downshift's native hook does not use it. The persisted contract token `hook_cannot_replace_tool_output` is unchanged for existing configs.

## [0.13.0] - 2026-11-09

Release notes: [docs/releases/v0.13.0.md](docs/releases/v0.13.0.md).

### Added

- Desktop reads: `agent-desktop snapshot` and `agent-desktop find` are a Compactor family (`agent-desktop`). A successful envelope is re-encoded one line per element with every field kept: refs as `eN` under a legend, the common action list written once, short forms for states, bounds, native ids and DOM classes. A decoder test reads the view back to the same JSON. In every harness, a repeat read of the same window within 10 minutes is sent as the lines that changed (scoped to the hook session, or to the working directory for a direct `downshift compact` call), when the raw output is kept by CCR (`downshift retrieve` gives the full read) and the delta is under 60% of the view. Previous views live under `<state dir>/desktopview/` (0600, secret-looking lines withheld); `DOWNSHIFT_DESKTOP_DELTA=0` sends every read whole. Synthetic fixtures: first read 53.1–59.8% fewer bytes; a repeat read after one action 97.2%; three reads of one window 84.9%. Every read is logged and counted like any family (`report`, `stats`, session panel, pane). Guide: [agent-desktop](docs/guides/agent-desktop.md).

### Changed

- The benchmark corpus now has 110 compacted fixtures (the three agent-desktop reads are counted in TOTAL and the lossless class). The current figures are 67.1% fewer bytes with CCR on, 53.0% with it off, and 60.3% on the 62 lossless fixtures; the README, `llms.txt`, the evidence guide and the pt-BR benchmark page cite them. They were 72.0%, 51.1% and 65.2% on 107 fixtures: the change is the added fixtures, no family got worse. The summary lines of `docs/reference/bench.md` are now computed by `make bench` instead of written by hand. The baseline rows of a few other families were refreshed to the current output.
- A compacted run whose raw output is kept by CCR no longer has its same-shape lines folded when its family is `agent-desktop`: each line carries a ref the agent acts on.

## [0.12.0] - 2026-11-08

Release notes: [docs/releases/v0.12.0.md](docs/releases/v0.12.0.md).

### Security

- CCR in-place credential redaction (`internal/ccr`): structured AWS STS temporary credentials (`AccessKeyId`, `SecretAccessKey`, `SessionToken`, and `ASIA...` access keys across JSON, CLI table, text, and key-value outputs), AWS SSM Parameter Store values (`Value` inside `Parameter`/`Parameters` JSON blocks, CLI text, and table rows), and AWS environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_SECURITY_TOKEN`) are now redacted in place to `[REDACTED]` while preserving surrounding JSON syntax and non-secret `Value` fields. Whole-line withholding and PEM-block redaction remain active alongside in-place sanitization. Updated [CCR guide](docs/guides/ccr.md) and [known limitations](docs/reference/known-limitations.md).

### Changed

- Cursor is now listed as Experimental, not Functional, in the README and the harness documentation (English and Portuguese). Its rewrite is emitted on a real spawn but never confirmed honored, and it is silently discarded on Free and legacy Pro plans. The harness matrix definition of Experimental now covers that case; Codex stays Functional (honored inferred).
- `downshift doctor` lists a harness's declared capability limits (the `limitations` row and the two Claude Desktop surface rows) as `ok` instead of `warn`: they describe what the harness cannot do, not a fault on this machine. They stay in the output and the JSON, and now point to the new [known limitations](docs/reference/known-limitations.md) page.
- The README maturity table no longer lists Antigravity as Functional (the harness matrix and the harness table already said Experimental), and a new [release policy](docs/contrib/release-policy.md) says who may cut a release and when a patch is warranted.
- `README.md` and `docs/pt-br/README.md` lead on the first screen with Claude Code token optimization, a clear summary of where tokens are wasted versus how Downshift acts, and scoped empirical evidence separating synthetic corpus compaction (72.0% with CCR on) from controlled subagent routing trials (24.1% fewer tokens per accepted mechanical run) and combined directional trials (~53% fewer tokens per task).
- Reconciled benchmark and routing evidence across documentation, adding [Anthropic references & benchmark reconciliation](docs/evidence/anthropic-references-benchmark-reconciliation-2026-11-07.md), [effort, retries & prompt cache analysis](docs/evidence/effort-retries-cache-analysis-2026-11-07.md), and [RouteLLM router comparison](docs/evidence/router-comparison-routellm-2026-11-07.md), clarifying operator export privacy guarantees in [operator.md](docs/guides/operator.md), and removing `.github/dependabot.yml`.

### Fixed

- The `[0.10.0]` heading was missing from this file (its entries sat under `[0.11.0]`); it is restored.
- A model rewrite the harness refuted is now counted on the model the linked `resolved` record reports. `downshift stats` (`Models:`) and the statusline assumed the harness kept the requested model, which is wrong when another hook on the same call set a third model and won: a child served sonnet was shown as opus. The requested model is used only when the record names none. Token attribution is unchanged (a refuted rewrite still saves nothing for routing). Evidence: [refuted-rewrite-third-model-2026-11-08.md](docs/evidence/refuted-rewrite-third-model-2026-11-08.md).
- `downshift stats --detail` counts refuted rewrites on their own (`Honor observed N  refuted N  unobserved N`); they were added to `unobserved`, though a resolved record had observed them.
- `downshift setup` no longer offers a project policy when run from the directory that holds the state directory (usually HOME): there `.downshift/policy.json` is the user policy, and through the nearest-file search it would have applied to every project below. It prints `policy: skipped:` with the reason. `downshift policy init` still writes it when asked.
- `make check`, `make check-changed` and the lefthook pre-commit hook run the gofmt of the toolchain `go.mod` selects (`go env GOROOT`), the one CI runs, not the first gofmt on PATH. An older system gofmt listed `internal/telemetry/report_test.go` as unformatted, and the pre-commit hook would have rewritten files into a form CI rejects.
- OpenCode plugin test suite (`hooks/opencode_plugin_test.go`, `hooks/opencode/wire.ts`): scaled Bun subprocess timeouts under parallel test load (`TEST_CALL_TIMEOUT_MS`, `TEST_SHELL_TIMEOUT_MS`, `DOWNSHIFT_TEST_TIMEOUT_SCALE`) and synchronized stub capture-file reads to prevent flaky fail-open timeouts on loaded machines.
- MCP instruction evaluation harness (`scripts/mcp-eval/`): prepared isolated file fixtures (`internal/telemetry/stats_test.go`, `internal/core/route_test.go`, `docs/guides/mcp.md`) and native multi-agent settings (`CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`) for evaluation cases C01 and C02.

## [0.11.2] - 2026-11-07

Release notes: [docs/releases/v0.11.2.md](docs/releases/v0.11.2.md).

### Fixed

- `install.sh` now replaces the downshift already on PATH (a regular file in a writable directory, such as `~/go/bin` after `go install`) instead of installing a second copy in `/usr/local/bin` or `~/.local/bin`, where one copy shadowed the other. A linked copy is left alone, and `DOWNSHIFT_INSTALL_DIR` still wins.

### Changed

- `downshift doctor`'s `hook overlap` check names only cheap-subagents, for the subagent model. Any other hook on the same tool is counted under `--verbose`, as before, and the shell half of the check stays in place for a recognised shell rewriter. The guide section and the evidence page on hook coexistence no longer name a shell-rewriting product; the raw run files of 2026-11-06 are removed.
- The `downshift-agents` band reads `Agents N active`, the agents running now, instead of `N/total` (the total counted every subagent of the session, finished ones too; the pane still shows it, labelled). In the pane's active view a stale agent, one whose end never arrived, now drops out after 10 minutes of silence, and the idle orchestrator row goes with it. It stays in the full list, so nothing is deleted.

## [0.11.1] - 2026-11-07

### Added

- `downshift policy init` (and `downshift setup`, unless `--no-policy`) now proposes one `explore` profile per harness whose hook can rewrite a subagent's model and whose model list is known: the agent type of that name (Claude Code's `Explore`) runs on the small tier. The plan names the model each profile resolves to today and its source; a harness with no detected list gets a note naming `downshift models discover` and no profile. `--bare` writes the version only. Nothing is written before the yes, and the profile is declared policy the user can delete. Test: the generated file routes a COMPLEX `Explore` spawn to the small tier through the Claude Code hook, and the same spawn without the file is kept.

### Changed

- `downshift doctor` reports one `hook overlap` warning per rewriter, not two: the `hook conflict` check that landed beside it in 0.10.0 is gone. With the compact wrapper off (`"exec": false` or `DOWNSHIFT_EXEC=0`) a shell rewriter beside Downshift is no longer reported, since Downshift then rewrites no command; a model rewriter still is.

## [0.11.0] - 2026-11-07

### Added

- Lossless test failure folding for `go test` and `pytest`:
  - `go test`: Folds standard library runtime and testing panic stack frames, shortens headers, condenses multiple passing packages without coverage into a single summary line, and preserves 100% of user stack frames and assertion failures (15/15 facts preserved).
  - `pytest`: Counts passing dots on mixed progress lines, strips non-error test body lines in failure blocks, deduplicates short summaries, and preserves 100% of user stack frames and failure reasons (12/12 facts preserved).
- Dirty `git status` formatting: Compresses dirty working tree status into a short/porcelain view with branch tracking information, stripping git advice hints, upstream boilerplate, and empty lines for a ~66% token cut.
- Listing commands compaction: Compresses `ls -l` and `ls -la` long listings by filtering permissions, link counts, owner, and group columns while preserving file sizes, timestamps, and target paths (~58% token cut). Repeat folding threshold is calibrated to prevent over-folding on listings under 60–100 items.
- Natural language context triggers: Conversational squad dispatch support (`downshift full-power`, `potência total`, `força total`, `downshift shift <squad>` for `security`, `quality`, `core`, and `leadership`) across agent harnesses.
- Dedicated Portuguese (PT-BR) documentation hub under `docs/pt-br/` with complete guides, CLI references, benchmark summaries, and architectural overviews.

### Changed

- Compactor benchmark baseline: Achieved 51.1% raw corpus reduction across 107 test fixtures (from 130,570 raw bytes down to 63,861 bytes) and 72.0% token reduction (down to 36,559 bytes) with Command Context Recovery (CCR) repeat folding enabled by default.
- Maturity updates:
  - Setup wizard (`downshift setup`) promoted to Stable with non-destructive backups under `~/.downshift/backups/`, symlink preservation, and hook collision checks in `downshift doctor`.
  - Token Accounting (`downshift report`, `downshift discover`) promoted to Functional.
  - Compressor Learning (`downshift learning`) promoted to Functional.
  - Antigravity harness promoted from Experimental to Functional status with verified setup wizard support, MCP server tools, and hook integration.
- Language switcher added to `README.md` linking English and Brazilian Portuguese documentation.

## [0.10.0] - 2026-11-07

Release notes: [docs/releases/v0.10.0.md](docs/releases/v0.10.0.md).

### Changed

- CCR is now on by default (owner decision, 2026-11-06). `downshift compact` keeps the raw output of every compacted command under `~/.downshift/ccr/` (0600, 24 h, 8 MiB per entry, 64 MiB total, secret-looking lines withheld), so repeated lines fold and `downshift retrieve <id>` reads any cut line back; before, only failed runs were kept. This is the one place Downshift writes command output to disk. `DOWNSHIFT_CCR=0` turns it off completely; `"ccr": false` in `context-optimization.json` goes back to keeping failed runs only (`"ccr_failures": false` turns that off too); `DOWNSHIFT_CCR=1` forces every run on. A config file that cannot be read never turns on keeping every run. To drop output already kept, remove `~/.downshift/ccr`. Redaction is a line heuristic: do not leave CCR on for commands that print secrets in other shapes. See `docs/guides/ccr.md`.

### Added

- Dirty `git status` compaction: `compressGitStatus` now strips git's `(use "git ...")` advice hints, `"Your branch is up to date..."` boilerplate, blank separator lines and `"no changes added to commit..."` / `"nothing added to commit but untracked files present..."` footers when the working tree has staged, unstaged or untracked files, while keeping the branch header, ahead/behind tracking lines, section headers and every file line verbatim. Unmerged paths, detached HEAD, rebase/merge states and diverged branches continue to pass through raw.
- `downshift compact` and the shell rewrite now accept project-local binary paths (`./node_modules/.bin/<tool>`, `node_modules/.bin/<tool>`, `./.venv/bin/<tool>`, `.venv/bin/<tool>`, `./venv/bin/<tool>`, `venv/bin/<tool>`) for allowlisted JS/TS and Python tools (`vitest`, `jest`, `tsc`, `playwright`, `cypress`, `next`, `vite`, `turbo`, `eslint`, `prettier`, `biome`, `pytest`, `ruff`, `mypy`, `flake8`, `pylint`, `black`, `isort`, `pyright`, `bandit` and `python -m <module>`), matching the existing `./vendor/bin/` support for PHP. Watch, server and write forms (`vitest watch`, `vite preview`, `prettier --write`) and package-manager binaries under those paths stay refused.
- `downshift doctor` reports a `hook overlap` warning, with a fix, when another `PreToolUse` hook in the same hook file rewrites the same field as an active Downshift hook: a recognised shell-command rewriter, or cheap-subagents on the subagent model, on a matcher that selects the same tool. Measured on Claude Code 2.1.319: the harness keeps one rewrite (the hook that returns last, whatever the file order) and drops the other with no error; nothing is double-wrapped. The check is shared code driven by the new `setup.Hook.Rewrites` data. Guide: [companions.md](docs/guides/companions.md#hook-coexistence-two-hooks-that-rewrite-the-same-input). Evidence: [hook-coexistence-2026-11-07.md](docs/evidence/hook-coexistence-2026-11-07.md).
- Bytes read back with `downshift retrieve` are subtracted from the compaction saving. Compacted runs that kept their output record the CCR id (a hash) in the exec log; the CLI and the MCP tool `retrieve` append the id and the bytes returned to `exec-retrievals.jsonl` (no query, no output, no path). `report`, `session`, the panel, the context summary and `stats` show the net saving, floored at zero per run, with a `Read back with retrieve: N bytes` figure, and a session counts only its own runs. Older logs are unchanged. This closes the known gap in `docs/guides/ccr.md`, which matters now that CCR is on by default.

### Fixed

- `pytest -q` and CCR marker overhead: `compressPytest` and `compactFailedPytest` now recognise quiet (`-q`) transcripts whose dot-progress lines omit the filename prefix and whose closing summary omits the `===` banner. In `execwrap`, `keepRaw` and `keepUncompacted` skip storing in CCR and keep the plain compaction marker when adding `; full output: downshift retrieve <id>` would make the emitted output as large as or larger than the raw command output.
- Claude Code: a spawn issued from inside a subagent (a nested spawn) read its parent model from the main session's transcript, because Claude Code hands every hook the main `transcript_path`. A nested spawn that named no model was then logged and "downshifted" from the main model, not from the model it would inherit from its spawner. It now has an unknown baseline and is held, and no `parent_model` is recorded for it. A model the call names, or a parent model the mod reports, routes as before. Nested spawns could not be produced on 2.1.319 (a subagent has no `Agent` tool), so the fix rests on the documented `agent_id` hook input; see the harness matrix.

## [0.9.1] - 2026-11-06

### Fixed

- Release signing now uses a cosign bundle (`checksums.txt.sigstore.json`), because cosign v3 refused the detached `.sig`/`.pem` flags and the v0.9.0 release never published. Release notes: [docs/releases/v0.9.1.md](docs/releases/v0.9.1.md).

### Security

- Claude Code: in `bypassPermissions` or `dontAsk` mode Claude Code runs a shell call without asking, so its deny rules are the only guard. A rule Downshift cannot read (`--disallowedTools`, Agent SDK `disallowedTools`, `--settings <file>`, server-managed policy, MDM) did not match the wrapped command, and a denied command such as `gh pr merge` could run. In those modes, and in any mode Downshift does not know, the shell rewrite is now limited to one read-only command (`git status`, `gh pr view` and the like); everything else runs as typed and meets Claude Code's rules unchanged.
- Background and never-ending commands: the compactor shows output only when the command exits, so a background call or a follow, watch or server command showed nothing while it ran and lost its output if killed. A Bash call with `run_in_background` set is no longer wrapped, and these forms are left as typed: `docker logs -f`, `kubectl logs -f`, `journalctl -f`, `aws logs tail --follow`, `logcli query --tail`, `jest --watch`/`--watchAll`, `vitest watch`/`dev`/`--watch`, `tsc --watch`, `vite preview` and `flutter run`. Their one-shot forms are still compacted.

## [0.9.0] - 2026-11-06

First public beta, tagged but not published (its release job failed at signing). The repository starts a fresh history at this release. The notes live in [docs/releases/v0.9.1.md](docs/releases/v0.9.1.md).

### Security

- Compact refused nothing on `cargo clippy`, so `cargo clippy --fix` (which writes source files) was wrapped. `--fix`, `--allow-dirty`, `--allow-staged` and `--allow-no-vcs` now keep it unwrapped.
- Release pipeline: GoReleaser now creates a draft. `verify-release` downloads every asset on Linux, macOS and Windows runners, checks sha256 against `checksums.txt` and asserts `downshift version` shows the tag; only then `publish-release` publishes. `checksums.txt` is signed keyless with cosign (a `checksums.txt.sigstore.json` bundle) and an SPDX SBOM is attached, next to the existing build-provenance attestation. Verification: [install guide](docs/guides/install.md#verify-a-release).
- Codex: a shell rewrite also approves the command, so Codex never asked. Now Codex rewrites only one read-only command (`git status`, `git log`, `gh pr view`, `go version`, `ls` and the like, with no shell metacharacter, no `NAME=value` prefix and no flag that writes or runs a program). Chains such as `go version ; perl x.pl`, runners such as `make` or `go test`, and mutating subcommands pass through untouched, and Codex asks as usual (`RewriteImpliesApproval`).
- Cursor: the `beforeShellExecution` hook answered `allow` to every shell command, including ones Downshift did not touch, which could switch off Cursor's own approval. It now answers the neutral `{}` (or an `agent_message` with no permission). Cursor's rules cannot be read, so its `Shell` rewrite is limited to the same read-only set (`UnknownUserRules`).
- Compressor learning stored the first three words of a command, which could hold paths, tokens or branch names. It now stores the command's base name and, only for a command that takes subcommands, one subcommand word in a fixed lowercase shape. An existing store is cleaned the next time it loads.
- Worker `diff`: an untracked file named like a git option (`--output=…`) was parsed as one, symlinks were followed, and the worktree's git config could run a program (`core.fsmonitor`, `diff.external`, textconv) on the host. Paths now follow `--`, only regular files are read, and those programs are off.
- Claude Desktop: setup writes `DOWNSHIFT_WORKERS=off` into its MCP entry, because Chat starts the server from `/`. Rerun `downshift setup` to update an existing entry.

### Added

- `ShellDialect` harness capability (A6): the compound (`cmd | tail -N`, `cd d && cmd`) and chain (`a && b`, `a ; b`) rewrites now run only for a harness that declares a POSIX shell (Claude Code, Cursor, Codex, Antigravity, OpenCode). A harness with no declared dialect keeps those shapes unwrapped; one plain command is wrapped as before.
- Codex read-only evidence and event fixture (D5/S2): one real `codex exec --sandbox read-only` run on codex-cli 0.163.0 refused a write and left the directory empty; its JSONL events are a test fixture for `codexSession` and `codexTokens` (`docs/evidence/mcp-codex-2026-11-06.md`).
- `glab` read-only family (F2): `glab mr list|view|diff`, `glab issue list|view`, `glab ci status|list` and `glab pipeline list` are wrapped and their output has GitLab tokens, `PRIVATE-TOKEN` and `Bearer` values and URL credentials shown as `[redacted]`; nothing else is cut, since the output formats are undocumented (corpus fixtures are synthetic). `-w`/`--web`, `--show-token`, `--live` and every other subcommand stay unwrapped, and the raw output is never stored in CCR. The bench baseline gains a `glab` row (new family, no existing row changed).
- Antigravity shell rewrite (F3): a `run_command` call is answered `allow` plus `overwrite.CommandLine` so one read-only command (`git status`, `ls` and the like) runs through `downshift compact`; setup adds the `run_command` hook entry. Documented by the vendor hooks page, not live-verified.
- Main-session work log: a Read result now records its byte count (`result_bytes`) and size class (`result_bytes_bucket`: `<1K`, `1-4K`, `4-20K`, `20-100K`, `>100K`; never content or path), and `downshift report` shows the share of Read results and bytes per class (Claude Code), to measure how much Read output sits above 20 KB before shortening any (#892).
- RuboCop compressor (F2): `rubocop` offences are grouped by file and by cop with counts, every error and fatal offence is kept whole, the summary line is kept as written and a clean run is cut to that line. `-a`, `-A`, `--auto-correct*`, `-o` and a non-default `--format` stay unwrapped.
- `curl` and `wget -O -` caps (F1): a response of 2 KiB or more keeps the status line, key headers and the ends of the body. Only read-style forms are wrapped (no output file, upload, form, header, credential or config option, no method but GET or HEAD, no credentials in the URL), credential-looking response headers such as `Set-Cookie` and `Authorization` are shown as `[redacted]`, and the raw response is never stored in CCR, not even for a failed run. The bench baseline gains an `http_fetch` row (new family, no existing row changed).
- Log repeat dedup (F1): `cat`/`tail` of a `.log` file of 40+ lines collapses runs of lines that differ only in timestamps and numbers, with a count. A run of similar lines that holds a danger word is kept whole.
- JSON schema view (F1): `cat x.json` and `jq . FILE` of a JSON document of 4 KiB or more print its schema (keys, types, array lengths, the shape of the first element; never values). A cut document, several documents and invalid JSON stay raw.
- `downshift discover` and the exec skip log split the `metachar` skip into kinds (`heredoc`, `subst`, `redirect`, `or_list`, `background`, `pipe_grep`, `pipe_other`, `quote`, `glob`, `other`), so the shapes worth supporting can be counted before the grammar widens. `skips_by_kind` joins the exec metrics; the reason stays `metachar`.
- CCR on failure: when `downshift compact` compacts a command that exited non-zero, the raw output is now kept by default and the marker names the id for `downshift retrieve <id>` (and the MCP `retrieve` tool). Successes are stored only with full CCR. Turn it off with `"ccr_failures": false` or `DOWNSHIFT_CCR_FAILURES=0`. See [ccr.md](docs/guides/ccr.md).
- `downshift report --daily` (one row per day of the `--days` window) and `--history` (the whole retained history by week, or `--by=day`): per harness, the tokens the Compactor kept out of the context and the billable tokens that ran below the session model, with `--json`. Tokens only; the default report is unchanged.
- Per-worker reports: `status` lists a report for every worker that ended, released ones too (wave, state, result bytes, tokens, whether its session transcript is still on disk, and `unmarked`, `used` or `discarded`). `release` takes `mark` to record the verdict. A report holds sizes and flags only, never task text, result text or a path.
- Token budgets for delegated workers: `delegate` takes `budget_tokens` for its wave (once spent, `send` and `steer` refuse for that wave's workers and `collect` marks it `over_budget`), and `orchestration.budget_tokens` (env `DOWNSHIFT_BUDGET_TOKENS`) caps the whole session: past it `delegate` refuses with code `budget`. A worker that reported no usage never counts.
- `downshift discover` scans Claude Code transcripts and Codex sessions in memory for shell commands the compactor would have changed but that ran bare, and reports commands seen, already compacted, compactible but bare (with result bytes), skipped by reason, and the top missed command groups. It prints families, program names, counts and sizes only, never arguments or paths (`--since`, `--harness`, `--top`, `--json`).
- Four worker playbooks (`scout-then-build`, `cascade`, `audit-at-scale`, `best-of-n`) and a quota stop line for `delegate`: it refuses with code `quota` when a provider is rate limited or at or past `orchestration.quota_stop_pct` (default 90, env `DOWNSHIFT_QUOTA_STOP_PCT`). The `strain` code is gone: a rate limited provider now refuses the whole call instead of halving it.
- Compact reads files: `cat FILE`, `head`/`tail -n N FILE`, `sed -n 'A,Bp' FILE` and `wc -l FILE...` (one regular file, no other option; `tail -f`, `sed -i`, devices and secret-looking names are refused or left raw). A source or Markdown file of 300+ lines folds to its outline (first and last lines, every declaration and danger-word line, with file line numbers) and a note gives the exact `sed -n` range or the CCR id for the whole text.
- Compact groups wider searches: `rg` and `grep -r` without `-n`, `-l` (paths) and `-c` (counts per file). Grouped rows are capped at 20 per file and 200 in all, with the cut counted. `make bench-baseline` was regenerated for the new `file_read`, `grep_rows` and `grep_counts` rows (they pull the lossless aggregate from 65.8% to 64.2% because `grep_rows` saves 32%; the total rises from 48.1% to 50.8%).
- Compact wraps commands with quoted words: single quotes, and double quotes with no `$`, backtick, `\` or `!`. An exact trailing ` 2>/dev/null` or ` || true` becomes the new `--discard-stderr` or `--exit-zero` flag, and a note at the end of a compacted output says so (uncompacted output is left byte-identical). Every word is single-quoted again in the rewrite; any other metacharacter is still refused, and so are quotes inside a chain and the two forms zsh reads differently (an unquoted word starting with `=`, two touching single-quoted pieces). The Codex and Cursor read-only path is unchanged; user deny and ask rules are matched on the command as typed and on its unquoted words, and while any of them holds a quote the quoted path is off (skip `quoted_rule`). Threat note: `docs/design/compactor-default-on-adr.md`.
- Eight more families compact: `rspec`, `dotnet test`, `phpstan`, `docker build`, `docker ps`, `docker images`, `kubectl get` (pod table) and `git stash list`. Their compressors were present but unreachable. Each keeps the output raw on any line it does not recognise, and writing forms (`docker build --push`, `kubectl get -w`, `phpstan --fix` and others) are refused.
- `downshift doctor` checks that the binary, the Claude Code plugin and the OpenCode bridge are the same version, and warns when the first `downshift` on PATH is not the newest copy. `doctor --check-latest` also compares with the latest release (one GitHub request, 2 s timeout, cached 24 h; offline reads as unknown). Without the flag doctor makes no network call.
- Exec events carry a `passthrough_detail` code (`danger_word`, `ansi`, `cr`, `no_final_newline`, `unknown_shape`, `no_compressor`, `compressor_panic`) and skip rows carry the metacharacter class and family that stopped the rewrite. The report lists both. Only codes are stored, never command text or output.
- A routing `fail_open` names the payload field that failed validation (the name only, never the value). `doctor` says since when each open circuit has been open, the error and field, and whether it is half-open.

### Changed

- `downshift doctor` now warns when Claude Code has no quota snapshot and the Claude Desktop app is installed, since the desktop Code tab never runs the statusline that writes Claude quota.
- `downshift report` (markdown): routing now has its own section right after the Compactor one, `Routing: tokens on a lighter model, per harness`. One row per harness: subagent tokens, the part that ran on a lighter model than the session's (with agents), its share, and the part a Downshift rewrite moved (`-` when none; `unobserved` for a harness with no rankable spawn). It replaces `### Routing tokens, by harness` under Routed spawns. Same work on a lighter model, not fewer tokens; tokens only, never summed across harnesses or added to Compactor tokens. `--json` is unchanged.
- Large test output compacts: a `go test -v` run over several packages and `go test -json` fold passing tests (a failure or a stretch the parser cannot account for stays verbatim); `npm`, `pnpm` and `yarn test` read jest or vitest behind a workspace prefix, a yarn banner, or an "Error:" a passing test logged; a failed `make` cuts the passing go tests of its transcript and keeps every other line byte for byte.
- Setup's config-file primitives (order-keeping JSON object, raw-member JSON edit, unified preview, atomic write, ownership marker) moved from `cmd/downshift` to `internal/setup/configfile`, the first of three steps that take setup out of the command package ([plan](docs/design/setup-extraction.md)). No behaviour change.
- Setup's target table and plan types moved to `internal/setup`: `Targets`, `Target`, `Options`, `Plan`, the steering text (`assets/` moved with it), linked-path refusal, binary-path guard, harness bridge files and backup naming. No behaviour change.
- Setup's hook-file merge, backed-up write, summary and the MCP file planners (JSON and Codex TOML) moved to `internal/setup`; `setupUndo` and the process side effects stay in `cmd/downshift` until the last step. No behaviour change.
- The rest of `downshift setup` moved to `internal/setup` (`setup.Run`): the remaining planners, MCP registration, plugin install, undo and binary prune. `cmd/downshift` keeps argument parsing, the terminal UI, the smoke check and model discovery. No behaviour change.
- Adapter policy moved into shared layers: the Cursor muse-spark pool gate and rejected-slug rewrite now read the catalog flags `pool_gated` and `rejected_name` through `core` (`PlanSession`, `SpawnWriteName`), the guessed-baseline downshift hold is one `Decision.HoldGuessedDownshift` that Claude Code and Cursor share, and the bounded transcript wait lives in `hookutil.TranscriptWait`. Routing behavior is unchanged, and the archtest model id baseline is empty.
- CI: the required `test` check now also waits for `test-os` (Windows and macOS), `race` and a new `opencode-bun` job that runs the OpenCode plugin tests with bun. The Windows job runs the `cmd/downshift` setup, path and linked-path tests, which ran nowhere before. Every change to a `.go` file also runs `internal/archtest`, `internal/docscheck` and `internal/limits`.
- archtest enforces rules that were only prose: the copyright header on every Go file, no model id literal outside the catalog, no harness name compared in shared packages, at most ten functions per production file, and at most 300 lines per TypeScript file. Existing exceptions are a baseline that may only shrink.
- `cmd/downshift` tests set the home folder through `testenv.SetHome` (USERPROFILE too) and run with a PATH that holds no harness CLI, so they no longer read the real profile or run `grok` and `system_profiler`.
- Hook telemetry records the same resolved version `downshift version` prints, so a `go install` release is no longer logged as `dev`. Pre-release versions compare per semver 2.0.
- The `downshift-agents` mod shows direct compactor calls and the share of below-session spawns that came from a Downshift rewrite.
- `gh pr view` keeps the url, labels, reviewers and the body (cut after 30 lines, with a count). The generic cap keeps lines with `skip`, `missing`, `vulnerab`, `outdated`, `pending` and similar words from the region it cuts. `ls -l` is no longer compacted. These give up savings to keep facts: the bench baseline moves from 69.6% to 65.9% saved on lossless families and from 49.3% to 48.1% overall.
- vitest and jest runs with console output fold instead of passing through raw: up to 20 unknown console lines stay verbatim and in order; above that they are dropped and counted (`[N console output lines dropped]`). Lines with a danger word, `warn`, a failure mark, `did not exit`, `force exiting`, `open handle` or `obsolete` (and a jest coverage table row) always stay.
- Wave 3 review fixes: `docker build` output with an `ERROR`/`failed` line on a clean exit stays raw (no more `docker build: FAILED`); `kubectl get pods` keeps the READY column; `rspec` keeps indented warnings and `DEPRECATION` lines raw; `docker build` also refuses bare git hosts, scp-style and `.git` contexts, `--iidfile` and `--metadata-file`.
- The report line "routed to a cheaper tier" now reads "ran below the session model", because it counts every spawn below the session model, and a new line says how many of those were a Downshift rewrite.
- The `session --panel` compactor block names its scope, and direct `downshift compactor` calls with no session show on their own line instead of being dropped.
- AGENTS.md and the architecture docs name the real routing path: `core.Route` asks the `routing/decide` decider, and `routing/guard` holds doubt (R7) and refuses any move above the requested tier (R8). A hook test through the shared runner covers both for Claude Code and Cursor. No routing behaviour changes.
- The compound and chain grammar of the rewrite policy (`cd`, pipes to `tail`/`head`, `;`/`&&` chains, the 512-byte and safe-byte gates) is pinned by an adversarial table of refused and wrapped lines, with exit-code checks against a real `sh`. Test-only: no behaviour changes.

### Fixed

- Worker (Codex, write mode): the launch argv used `codex exec -a never`, which codex-cli 0.163.0 rejects (`-a` exists only on the top-level `codex`). It now passes `-c approval_policy="never"`, as the resume path already did. A test checks every flag the recipes emit against `codex exec --help` when `codex` is installed.
- Setup: when Claude Desktop is running, setup no longer writes its `claude_desktop_config.json` (the app drops the entry within minutes); it reports the MCP entry as held, says to quit Claude fully (Cmd+Q) and rerun setup, and exits 0. `--dry-run` shows the same. Where running cannot be detected, setup writes and notes as before.
- Setup: a linked file (for example `~/.gemini/AGENTS.md` into a dotfiles repository) now skips only that file, with one line that names it and says how to fix it. Before, it held back the whole harness, including its MCP registration. The skip is no longer an exit-1 failure. Setup still never writes through a link.
- Setup: the "did not exist" undo marker, and the backup of a file inside a plugin, skill or mod folder, now live in `~/.downshift/backups/<stamp>/` (the path below your home folder is mirrored) instead of beside the file, so harness plugin folders no longer hold zero-byte `.downshift-bak-*.new` files. `--undo` and the backup pruning read both the new place and the old files beside the target. Other backups (`settings.json` and the like) stay beside the file.
- Setup: the lines that report a write now name the file (`opencode: ~/.config/opencode/plugins/downshift/index.ts written (new file).`), so a dry run's file list can be checked against what the real run wrote.
- `downshift doctor` checked the MCP registration for Claude Code only. It now checks every target `setup` registers it for (read from the same target table, config read only, no server started): registered, missing (fix `downshift setup <target>`), or skipped when the harness is not installed.
- `downshift cursor-touch` now goes through the hook read guards (1 MiB cap, read timeout) and recovers from a panic, so it always exits 0 with `{}`.
- Compressor learning lost counts when two compactions ran at once: `Record` read and rewrote its store with no cross-process lock. It now holds a lock file beside the store and, if it cannot get it within 200 ms, skips that observation instead of delaying the command.
- `exec-events.jsonl` and `exec-skips.jsonl` grew without bound. Past 10 MiB the file now moves to `.1` (one generation kept) before the next append, and every reader (`report`, `session`, the context summary) sums `.1` with the current file, so totals do not drop at a rotation. `report clear` also moves `exec-skips.jsonl` and the `.1` files. `context-compactions.jsonl` already prunes itself (90 days, newest 5000 rows) and is unchanged.
- State in `~/.harness-downshift` was orphaned once an empty `~/.downshift` existed (the installer suggests `mkdir ~/.downshift`). `downshift setup` now moves the legacy files in when the new directory is absent or empty, leaves a `MOVED.txt` note, and reports it (`--dry-run` lists what would move). A non-empty `~/.downshift` is never touched: setup names both directories instead. Hooks never move files.
- `downshift doctor` on Windows reports a stale hook binary. A `C:\...` path has no `/`, so it was resolved through PATH and always read as current.
- A clean push keeps a hook box line that carries a warning or a danger word.
- `downshift version` reports the module version for a `go install` build instead of `dev`.
- Failures from a `dev` build older than a day no longer hold a routing circuit open.
- A clean `git commit` that ran hooks is compacted like `git push`: the hook runner's banner boxes, step lines and rules are cut, and the commit line, the hook summary and any failure are kept. Before, only a go test run inside the hooks folded, so a commit with lefthook output stayed raw (`unrecognized_output`).

### Removed

- `internal/orchestration`: about 2,600 lines with no importer.
- Dead routing seams no production path called: `core.TierFloorHook` and its `policyfile` init registration, `core.MemoryAdjustHook`, `core.Check` with `Decision.RaiseTier`, and `policy.ApplyFloor`. The floor tests now run the production decider. The R-rule ids stay as telemetry reason codes.

## [0.8.1] - 2026-11-05

### Security

- `send` and `steer` now pass the same limits as `delegate`. A follow-up turn on a finished worker waits for a free slot instead of starting past the concurrency limit, it is refused once the CLI's token budget (`DOWNSHIFT_WORKER_TOKEN_BUDGET`) is spent, and a session runs at most 4 follow-up turns per allowed worker (128 by default). Before, a looping orchestrator could run every finished worker at once, for any number of turns, past the budget. A timed-out turn's late exit also no longer settles the follow-up turn that resumed after it.
- Claude workers start with `--setting-sources user`, so a `.claude/settings.json` in the directory a worker runs in (a repository, or a dependency folder it was pointed at) no longer runs hooks, sets env such as `ANTHROPIC_BASE_URL`, or widens permissions. In print mode Claude skips the trust dialog, so those files used to load unasked. A read worker also gets only `--tools Read,Grep,Glob` with `--permission-prompts none`. Checked on Claude Code 2.1.318: a project `SessionStart` hook ran under the old flags and not under the new ones.
- Workers inherit a filtered environment instead of the whole parent environment: what the CLI needs passes, unrelated tokens (GitHub, npm, cloud, database) stay out. New variable `DOWNSHIFT_WORKER_ENV` names extra variables to pass, for example a Codex provider key.
- A worker-mode policy file that exists but cannot be used (a symlink, over the size limit, invalid JSON or an invalid value) now sets workers to `off` with a note in `downshift doctor`. Before, such a file was skipped silently and workers fell back to the default `read`, so a user's `"off"` in a symlinked or malformed file was ignored.
- Under a broad MCP server root (the filesystem root, your home or an ancestor of it), a read worker's `dir` is refused when it is broad itself or sits below a hidden (dot) directory such as `~/.aws` or `~/.ssh`. Before, a read worker could be pointed at any directory inside the broad root. The rule covers the worker's working directory, not every file its CLI can read.
- The MCP tool annotations now say which tools act: `delegate`, `send` and `steer` are destructive and open-world, `cancel` and `release` are destructive. Before, every tool claimed to be non-destructive and closed-world, which let a client auto-approve starting a worker.
- The OpenCode bridge checks `DOWNSHIFT_BIN`: when set it must be an absolute path to an existing file, or the bridge stays off. When it is unset, the bridge resolves `downshift` from PATH once at startup (skipping relative entries and files without an execute bit), pins it and runs it; if none is found the bridge stays off. A shell rewrite is applied only when it is the original command with Downshift's wrapper added in command position (at the start, or after `;`, `&&`, `||` or `|`, optionally after `NAME=value` words), only runs of ASCII spaces differ, the original has no quote, `$`, backtick, backslash or control character, and every wrapper names the pinned binary. Any other answer leaves the command unchanged.
- The OpenCode shell guard reads more of the config sources OpenCode reads: `OPENCODE_CONFIG`, `OPENCODE_CONFIG_DIR`, `OPENCODE_CONFIG_CONTENT`, the managed config directory and the macOS managed profile, and `opencode.json(c)` and `.opencode` folders in every ancestor of both the shell's and the session's directory, with agent and mode files that declare `permission` in their frontmatter. A permission rule in any of them keeps the compactor off, and so does any doubt: an unknown or relative directory, a linked agent or mode folder, a config file over 1 MiB or not a regular file, or a frontmatter the scan cannot read. Before, only the project and global `opencode.json` were read.
- `downshift setup` and `setup --undo` refuse a harness file that is a link, or sits under a linked directory (for example `~/.config/opencode` linked into a dotfiles repository), and leave it alone. Windows junctions count. Since 0.8.0 setup resolved the link and wrote into its target; undo also restored and removed files through links and unlinked a linked folder. When one file of a harness is refused, setup changes nothing else of that harness, MCP registration included. Project and state directories outside the home are checked the same way.

### Fixed

- A resumed Codex worker turn keeps its report file (`-o`), so `send` and `steer` on a Codex worker return the turn's final message instead of the raw JSON event stream.
- The OpenCode bridge drops a pending shell session tag after 30 s, so a shell call denied or failed before the shell existed no longer tags a later identical command forever. Parallel shell calls of one session keep their tags. Within the 30 s, another session's identical command can still take the tag (telemetry only). A shell call also waits at most 2 s for the hook, matching the Go read deadline (was 3 s). At most 500 pending tags are held in total, oldest dropped first.
- The OpenCode bridge validates a retry call like a route or shell call (wire version, harness id, event, child id, provider and model caps) and retries only on attempt 2, the first retry opportunity. Before, an absent or first attempt also undid the route.
- The OpenCode bridge keeps a session model whose id contains a slash (for example `deepseek/deepseek-v4.1-flash` listed as `openrouter/deepseek/deepseek-v4.1-flash`). The match dropped everything up to the last slash, so such a model was never routed.
- `downshift setup` on a commented `opencode.jsonc` (or any harness JSON file that is not strict JSON) now prints the MCP entry to add by hand and why the file was left untouched, instead of a bare "not a valid JSON object".
- On Windows a worker starts suspended, joins its Job Object, and only then runs. Before, it joined the job after it had started, so a program it spawned in that window was outside the job and was stopped only by the `taskkill /T` fallback.
- The OpenCode bridge plugin is split into modules (`models.ts`, `shell_sessions.ts`, `shell_trust.ts`, `wire.ts`) that `downshift setup opencode` installs next to `index.ts` in the same plugin folder; run it again after upgrading. `downshift doctor` reports one bridge row for the folder.

## [0.8.0] - 2026-11-05

### Added

- OpenCode support (Beta): `downshift setup opencode` installs a bridge plugin in `~/.config/opencode/plugins/downshift/` and registers the MCP server. Routing, the honored model, shell compaction, child end and usage were observed live on OpenCode 2.2.5; the retry fallback is not verified yet.
- Read-only workers are on by default for Claude. Codex is not enabled by default (no evidence yet), and on Windows the default is `off` until the worker process-tree kill is verified in CI. Write mode is never the default.
- One worker-mode resolver (`off`, `read`, `write`): env `DOWNSHIFT_WORKERS`, then user `orchestration.workers`, then project `orchestration.workers` (it can only lower the default), then the default. New key `orchestration.max_workers_per_session` (default 32, 0 = no cap; a project file can only lower it).
- `downshift setup --workers off|read|write` and an interactive setup question write `orchestration.workers` to the user file. `--yes` alone writes nothing about workers.
- `downshift doctor` shows a `workers` row (mode, agents, source) and warns when the gateway is on but workers are off. The MCP `status` tool reports `worker_mode`.
- `plan` (MCP and CLI) emits delegate steps only for enabled agents; otherwise a native spawn step with a warning.
- `delegate` refuses up front with `workers_off`, `write_off`, `dir`, `cap` or `strain`, each with a fix line.
- Session job cap: at most `orchestration.max_workers_per_session` jobs per session.
- `delegate` refuses a `dir` with a `..` element (a symlink followed by `..` could leave the project), runs the worker in the resolved directory, and refuses to resume a session whose id could read as a flag.
- Recursion guard: a worker gets `DOWNSHIFT_WORKER=1`, and a server started with it runs with workers off. Codex workers also start with `-c mcp_servers={}`.
- `downshift report` and `stats` show a planner and workers line (plans, steps, delegated, done, refused by code, gateway). Events hold counts and a refusal code only.
- MCP tool `plan`: the orchestrator sends the same plan JSON as `downshift plan` and gets back the filled plan (tier, wave, route, warnings, next steps) and its markdown table. An invalid plan returns every problem. The tool is read-only and stores nothing. The `downshift-orchestrator` skill now writes the parts as a plan, calls `plan` (or `downshift plan` from the shell) and follows its next steps wave by wave.

- Compactor saving guard: `internal/compressor/testdata/bench/baseline.tsv` holds the per-family baseline, and `TestBenchGuard` (never skipped) fails when a family's saving drops past its tolerance, a family loses fixtures or vanishes, or the total, lossless or lossy figure drops. `make bench-baseline` rewrites the table; a lowered floor needs a reason in the PR and a CHANGELOG line ([bench-baseline.md](docs/contrib/bench-baseline.md)).
- Lossless invariants: every failure line, pass total and `file:line` match of a lossless family's input must survive compaction. Every runner format needs a failing fixture that stays byte-identical at a non-zero exit. A fixture coverage report lists clean and failing fixtures per family.
- Docs guards in `internal/docscheck`: every cited test exists, every documented default endpoint matches the code, every documented `DOWNSHIFT_*` variable is read by the code (and the reverse), the MCP tool list and count match the registry, `cli.md` has a section for every command and only flags each command has, and the harness matrix grid matches `HarnessCapabilities`.
- Command registry as data (`internal/clispec`), read by help, the docs guards and a hidden `downshift docs-manifest` command that prints commands, flags, variables, MCP tools, default endpoints and harness capabilities as JSON. Each release attaches `docs-manifest.json`.
- The Compactor guards also run on Windows and macOS in CI. `.gitattributes` keeps fixture bytes unchanged on checkout.

### Changed

- Docs now mark each feature's maturity (stable, beta, in development, experimental).
- `make bench` no longer runs an external comparison tool by default: its output changed between runs and made `docs/reference/bench.md` nondeterministic.

### Removed

- `testdata/bench/baseline.txt` (one total figure no test read); `make bench-baseline` writes the per-family table instead.
- `DOWNSHIFT_LOG_LEVEL` from the docs: no code read it.
- The OmniRoute gateway. 9router is the only gateway: `gateway status`, `doctor`, the setup report and the help list only 9router, `gateway on` accepts only `9router` (or no name), and the catalog no longer accepts `omniroute/*` model ids. A `gateway.json` left over from OmniRoute now reads as off, so workers go direct, and `gateway status` says to run `downshift gateway on 9router`.

### Fixed

- A resumed worker turn (`send`, `steer`) keeps its first turn's mode, model and effort.
- A worker `dir` must stay inside the project directory, with symlinks resolved.
- Windows: the worker process tree is killed on cancel.
- Codex resume: `exec resume` rejected `--sandbox`; the sandbox is now passed with `-c`.
- The 9router endpoint is the same everywhere: `http://localhost:20128`. Claude workers get it as `ANTHROPIC_BASE_URL`, and codex workers get it with `/v1` appended as `OPENAI_BASE_URL`. The help used to say `:20128/v1`.

## [0.7.2] - 2026-11-05

### Changed
- `downshift setup` in a terminal opens a full-screen wizard instead of two yes/no prompts: choose harnesses (claude-desktop included) and components with space, `a` and `n`, scroll the diff file by file, then confirm once. Removing other `downshift` binaries is now a separate, unchecked choice. The wizard prints the equivalent command at the end. New flags `--no-skills` and `--no-steering`. Without a terminal and without `--yes`, setup asks `[y/N]` and writes nothing on empty input (before, a nil input applied).
- `downshift report` in a terminal opens a report screen: a summary per harness with bars, then Savings, Routing, Efficiency and Quota tabs. `--text`, `--json` and `--markdown` are unchanged and pinned by golden tests. In the console, `report` shows the text form instead of raw markdown.

- "Downshift full power" sizes the squad to the task, at most 5 agents at once, checks the `providers` strain block before spawning, and delegates the exploration instead of forbidding it.
- The compactor records `folded` apart from `compacted`: a lossy fold (raw kept in CCR) is now told apart from the lossless compressor, and the summary counts `folded_runs` and `folded_saved_bytes`. Totals are unchanged; the savings arithmetic lives once in `execwrap.SummarizeEvents`.
- The bench labels each family lossless or lossy, splits the total (69.4% lossless, 38.0% lossy) and measures cargo_test, tsc and eslint on 3 fixtures each. Default saving is now 48.9% (76.1% with CCR).

### Fixed
- `downshift setup` no longer writes through a symlinked file: it reports the link and leaves it alone, as the setup rule says. Backups are written atomically.
- The markdown report summed routed spawns across harnesses (126 against 125 in `--text`); it now prints one row per harness. The duplicate commands line and the verdict-only "Top reasons" are gone.
- Console: rows and output lines are clipped to the terminal width, the last output line is reachable, the spinner animates, `esc` cancels a running command, a failed session load shows its error, the header tab names the active view, and the output pane shows its scroll position.

## [0.7.1] - 2026-11-05

### Fixed
- CCR redaction kept every line that merely mentioned `token`, `secret`, `cookie` or `authorization` out of the retrieved output (a `--- PASS: TestTokenBudget` line, a `secret.go` path, a "saved 12400 tokens" figure). Those words now count only as the name of an assignment or header; the key prefixes, URLs with credentials, JWTs, PEM blocks and `*_PASS=` forms are unchanged. <!-- docscheck:history -->
- The bench (`docs/reference/bench.md`) now counts the marker line the compactor appends at runtime, so its figures match what a session sees: the default total is 47.2% (was 50.7%), with CCR 76.2% (was 83.2%). The header says that a one-file family is a sample, not a rate.
- AGENTS.md and the architecture doc no longer claim a 1.5 s hook deadline (the harness's own hook timeout bounds a hook) or that `internal/archtest` enforces the behavioural invariants; it enforces the import, layer and file-size ones.
- `downshift setup` keeps one backup per file instead of one per run. Undo only ever restored the newest, so the older `.downshift-bak-*` copies piled up next to each file; the `downshift-agents` mod folder held 171 of them, inside a folder Claude Code watches and reloads. Each write now removes the older backups of that file and keeps the "did not exist" marker.

## [0.7.0] - 2026-11-04

### Added

- CCR (compress-cache-retrieve), opt-in and off by default (`"ccr": true` in the context config or `DOWNSHIFT_CCR=1`; `DOWNSHIFT_CCR=0` wins). `downshift compact` stores the raw output under `~/.downshift/ccr/<id>.txt` (0600, 24 h, 8 MiB per entry, 64 MiB total, secret-looking lines withheld), adds `full output: downshift retrieve <id>` to the marker and folds runs of 8 or more same-shape lines. `downshift retrieve <id> [--grep RE] [--head N] [--tail N] [--lines A:B]` and the MCP tool `retrieve` read it back. Bench total saving goes from 47.2% to 76.2%. Bytes later retrieved are not yet subtracted from savings. See `docs/guides/ccr.md`.
- The `security` agent uses Cloudflare's `security-audit` skill (MIT) in guidance mode when it is installed, and never starts its full audit mode. Downshift does not bundle or install it; `docs/guides/companions.md` gives the one-line install, and `downshift doctor` prints a `security skill` row per harness with a skills directory (found, or optional with the install command).
- `downshift compact` shrinks `rg -n`, `rg --files` and `git grep -n` output with the existing compressors: matches group by file losslessly like `grep -rn` (6% to 42% on this repository), and `rg --files` prints as a path tree like `find`. Forms that read stdin (`rg` with no path), run a program (`--pre`, `-z`, `git grep -O`) or reshape the output stay unwrapped (#845).
- Bare `downshift` in a terminal opens a full-screen console: a list of every command (type to filter, enter to run, extra words are passed as arguments) and a home view with the health of the install (#821).
- Running a read-only command in a terminal (`downshift session`, `doctor`, `stats`, `report`, ...) opens the console on its output; `r` reruns it, `q` or `esc` quits and prints the output with the command's own exit code (#834, #836). Output stays plain, byte for byte, when `DOWNSHIFT_PLAIN` is set, a machine flag is present (`--json`, `--brief`, `--plain`, `--panel`, `--export`, `--quiet`, `-o`), the command writes or takes over the terminal, stdin or stdout is not a terminal, `CI` is set, `TERM=dumb`, or a harness agent shell variable is set. `--plain` is the escape hatch for a person. The decision lives in one shared place and the console's child commands always run plain (#824, #826, #839); plain output is pinned by golden tests (#830). See `docs/reference/cli.md`.
- `downshift-agents` mod: an Efficiency card in the pane, on the terminal and the desktop, per harness: premium preserved or unobserved, spawns by tier, completed of ended and rework. `session --panel` carries the same `efficiency` block as `report --json` (#832).
- `downshift doctor` reports the Claude Desktop MCP entry as missing when a setup backup proves `mcpServers.downshift` was written and the app has since dropped it, and `downshift setup` warns when Claude Desktop is running, because the app rewrites its config from memory and removes the entry minutes later (#828).
- `downshift setup` writes the agent triggers (`downshift full power`, `potência total`, `downshift shift <squad>`) into each harness's always-loaded instructions: a marked block in `~/.claude/CLAUDE.md` for Claude Code, and after the compact steering for Codex, Antigravity, OpenCode and KiroCrew. The text says the phrase means dispatching subagents in the same turn, with the exploration delegated too. Before, the trigger lived only in the `downshift-orchestrator` skill, which loads only when the model opens it, so a session could miss it and work alone. Cursor has no global instructions file setup can write; the install guide says how to add it by hand.
- `/ds-agents report` in the `downshift-agents` mod prints `downshift report` inside the Claude Code session, so the Compactor per harness and family and the routing figures are read without leaving it. A failed run or a missing binary says so.
- The `/ds-agents` Compactor card draws a "Top families" block: for up to five command families of this session, the share of tokens cut as a bar, the percent and the estimated tokens avoided, on the terminal and on the desktop. Families that cut nothing are left out. `downshift session --panel` carries the figures in `compactor.families`, and `/ds-agents summary` adds a "Top families" line.
- OpenCode bridge. `downshift setup` installs `~/.config/opencode/plugins/downshift/index.ts`, an OpenCode plugin that routes each subagent to a smaller tier when the task allows it, rewrites allowlisted shell commands through `downshift compact`, retries a routed child once on the model it asked for after a provider failure, and reports each child's end and token usage to the telemetry. Every call fails open. The adapter (`internal/adapters/opencode`) answers route, retry and shell calls; the decisions stay in the shared core. Live-verified on OpenCode 2.2.5 for routing, the honored model chain, the shell rewrite, the child end and usage; the retry fallback is not live-verified yet. This reopens the OpenCode plugin surface that the 2026-10-29 mod removal closed (owner request: OpenCode fully supported). `downshift doctor` reports the bridge as missing, foreign, stale or current.
- Stack families for `downshift compact`. CSS, HTML and Tailwind: `stylelint`, `htmlhint`, `html-validate`, `tailwindcss`, `sass`, `postcss` (no `--watch`, `-w`, `--fix`, `--init`). JS and TS: `next lint`, the `lint`, `typecheck`, `type-check` and `check` scripts of npm, pnpm, yarn and bun (no npm flags before `--`), `knip`, `depcheck`, `madge --circular`; `node`, `tsx` and arbitrary `npx` stay refused. Python: `flake8`, `pylint`, `python -m pytest|unittest|mypy|flake8|pylint`, `tox` (allowlisted subcommands only), `nox`, `coverage run -m pytest|unittest` and `coverage report`. Django: `manage.py test|check|showmigrations`, `makemigrations --dry-run --noinput`, `migrate --plan`, `django-admin check|test`. React Native: `detox test|build`; `xcodebuild`, `pod`, `expo`, `react-native` and `adb` now refuse never-exiting forms (`start`, `log-*`, streaming `logcat`, `--watch*`, `--inspect*`) and acting ones (`xcodebuild archive|clean|-exportArchive|-allowProvisioning*`, `pod repo push|trunk`, `expo upgrade`), and `npx` runs only `expo`, `react-native` and `detox` with a plain version. All new families go through the generic chain. A security review found allowlist forms that run arbitrary code (`tox e`, `tox -x`, `npx pod`); they are refused, and env prefixes such as `PIP_INDEX_URL`, `PYTHONHOME` and `npm_config_*` are now reserved.
- Failed runs of jest, pytest and cargo test are compacted like go test, vitest and playwright: only the lines of passing tests and passing crates are cut, every failure line stays byte for byte, and anything unknown keeps the run raw. A direct `jest` failure compacts too (its report is on stderr). tsc is left raw: a failing tsc prints only errors.
- `downshift compact` turns absolute paths under the working directory into relative ones on clean compacted output (POSIX and Windows forms); danger and secret lines, git diff and git show keep their bytes. Timing noise is not stripped: the only durations left after compaction are contract summary lines.
- Corpus benchmark: `make bench` writes `docs/reference/bench.md` (raw vs compacted bytes per family, tokens approximated as bytes/4); `DOWNSHIFT_BENCH_BASELINE=1 make bench` records the total saving in `internal/compressor/testdata/bench/baseline.txt`. No test fails on a drop yet.
- `downshift compact` shrinks `pip install` output to its installed count. A run with a `WARNING:`, an error or a danger word keeps its output verbatim: the summary never replaces a finding.
- `downshift-agents` mod: agents and in-progress tasks silent for 120 s are marked `stale` by a 30 s sweep and shown apart from running in the pane and `/ds-agents summary`, so counts no longer stick at "1 running" when an end event never arrives; a turn under an unnamed id closes the single open provisional agent, and a refresh dropped by the 3 s gap is repeated once. The statusline "N subagents" is still a cumulative spawn count (Go side, unchanged); a Go-side liveness package is deferred.
- Git log and git diff compact further. `git log` becomes one line per commit (7-char hash, decorations, subject verbatim; author, date and bodies dropped, signed or non-default shapes stay raw), and the `git diff`/`git show` danger gate now ignores unchanged context lines, so a danger word in untouched code no longer keeps the diff raw (`+`/`-` lines, headers and stray lines still do). See `docs/features/compaction.md`.
- Deno and Zig (#813, 4.11 and 4.13): `deno test|check|lint` and `zig build|test` are allowlisted and compacted by the generic chain only (danger word or non-zero exit keeps the run raw). `deno run|install|task|compile`, `--watch`, `lint --fix`, remote URLs, `zig run`, `run*` build steps and `--test-cmd*` are refused. Fixtures are hand-written (neither tool was installed). jupyter (4.1) stays a non-goal: no allowlisted command prints notebook JSON. See `docs/features/compaction.md`.
- Stack-trace fold in the generic chain: on exit 0, a run of more than 12 contiguous JS, Java, Python or Go frames keeps its first and last 5 and shows `[N frames elided]`; the frames no longer trip the danger gate, every other line still does, so a trace with an error message stays raw. See `docs/features/compaction.md`.
- Git hooks check only what a change touches. Pre-commit vets and staticchecks the staged packages instead of the whole repo; the pre-push targets (`make check-changed`, `make test-changed`, `make test-mods`) vet and test the packages `scripts/ci-test-packages.sh` selects, the same script CI uses. That script now maps markdown and `docs/` to `internal/docscheck`, TypeScript under `mods/` to the `mods` package (plus `claude plugin test` in the hook), `examples/` to nothing, and any other file to its nearest Go package and dependents, instead of `./...`. Tests stretch child-process deadlines by `DOWNSHIFT_TEST_TIMEOUT_SCALE` (`testenv.Scaled`); the hooks set it to 4 and run at most 4 test binaries at once, so parallel worktrees no longer fail on 2 s deadlines. `make check` still runs everything.
- Listing and search compaction (PR #823): `ls` lists names only (lossy, danger words keep it raw), `find` prints a path tree and `grep` groups matches by file (both lossless). Acting `find` primaries (`-exec`, `-delete`, `-fprint*`, ...) are refused and never run through `compact`. See `docs/features/compaction.md`.
- Observability notes (#815, Phase 6): not built. sentry-cli, datadog-ci and aws logs have no confirmed output shape (corpus fixtures are placeholders; `datadog-ci` is allowlisted for `version` only), and a stack-trace fold would conflict with the generic compressor keeping every frame raw. They stay pass-through. See `docs/features/compaction.md`.
- Infrastructure and cloud (#814, Phase 5): no compressor built. pulumi, cdk and ansible are not allowlisted (their commands apply or deploy). helm `list` and `status`, `aws` describe/list/get, `gcloud` read verbs and `az` list/show are allowlisted, but helm is not installed here and no fixture or doc in the repo confirms its table, and the aws, gcloud and az shapes are user-selected JSON, table or text with no common structure to compact safely. Those commands stay pass-through. See `docs/features/compaction.md`.
- Nx summary (#813, 4.5): an `nx run|build|test|lint|e2e|affected` that exits 0 and prints only the command echo, rule lines and the `NX   Successfully ran target` banner compacts to one line. Any task output line, warning, error, failure or unknown line keeps the run raw. `nx` is now a compactible family. Not built from #813: jupyter-strip (4.1, `jupyter` is not allowlisted and stripping an `.ipynb` is a file transform, not command output), deno (4.11) and zig (4.13), whose commands are not allowlisted. See `docs/features/compaction.md`.
- Turborepo summary (#813, 4.6): a `turbo run build|test|lint|typecheck|check` that exits 0 and whose tasks print nothing but the cache notice and the script echo compacts to `[x] turbo: N successful, N total (C cached) in T`. Any task output line, warning, error, failed task or unknown line keeps the run raw. `turbo-run` is now a compactible family. See `docs/features/compaction.md`.
- Bazel summary (#813, 4.3): a `bazel build` or `bazel test` that exits 0 compacts to one line with the action count and elapsed time, plus the up-to-date targets, their output paths and the test summary. A WARNING, ERROR, DEBUG, FAILED row, progress line, danger word or any unknown line keeps the run raw. `bazel` is now a compactible family and its stderr is part of the report. See `docs/features/compaction.md`.
- Markdown slimming (#812, 3.1): the body of `gh issue view` and `gh release view` loses blank-line runs, whole-line HTML comments, shields.io badge lines and a repeated heading; code fences, tables and link targets stay verbatim. A danger word, stack frame, unknown header line or open fence keeps the run raw. `gh issue` and `gh release view` are now compactible. web-md (3.2) and toon (3.5) are not built: no allowlisted command emits HTML or TOON-able JSON as its output.
- Package install summaries (#811, 2.4-2.6): `npm`, `pnpm`, `yarn` and `bun` installs that exit 0 compact to one summary line. Warnings, deprecation notices, errors and any line not recognised keep the run raw (they were counted before); audit findings stay verbatim.
- npm audit summary (#811, 2.3): a run that exits 0 lists low and moderate packages by name and keeps every high or critical block verbatim. Unknown lines keep the report raw. `npm install` and `npm audit` are now compactible families.
- Progress collapse (#811, 2.2): carriage-return progress frames collapse to the last frame, only for printable ASCII with non-shrinking frames and no danger word; anything else stays raw. See `docs/features/compaction.md`.
- Lockfile compaction (#811, 2.1): `git diff` of `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml` or `Cargo.lock` only is summarised to the packages added, removed and changed. A danger word, deprecation notice, secret or unknown line keeps the change lines. See `docs/features/compaction.md`.
- Generic compaction (#810): successful runs of test runners, build tools, linters, package scripts and `make` with no known output shape lose base64 runs of 1 KB or more, collapse 3+ identical adjacent lines to `line [xN]` and keep the first 50 and last 200 lines of output over 252 lines. Any danger word, stack frame or failure marker keeps the run raw. See `docs/features/compaction.md`.
- `downshift report`: an Efficiency section per harness, after the Compactor (`EFFICIENCY PER HARNESS` in `--text`, `efficiency` in `--json`). It shows the completed tasks that ran on a non-frontier tier ("N of M", `unobserved` when no completed task has a known tier), the routed spawns by the tier they ran on, and the routed table's completed and rework figures. Built from data already logged; no money, no tokens repeated, no cross-harness total. See `docs/guides/report.md`.
- `downshift plan`: reads the parts the lead LLM wrote (JSON on stdin), checks ids, agents, points (1, 2, 3, 5), dependencies and cycles, fills tier, playbook, wave and route, and prints a markdown table (`--json` for JSON). Agent files gain a `playbook:` frontmatter field. `downshift playbook save <name>` writes a playbook from stdin. See `docs/guides/plan.md`.

### Changed

- `downshift setup` opens the setup wizard by default in a terminal, with or without harness names; naming harnesses narrows the wizard instead of skipping it. Only `--yes`, `--dry-run`, `--undo` and `--no-tui` keep the plain flow. Help, docs, the doctor hint and `install.sh` lead with plain `downshift setup` (#841).
- The `downshift-orchestrator` skill description names the full-power triggers, and the squad skill points full power to it: harnesses pick a skill from its description, so saying "downshift full power" did not load the orchestrator before (#820).
- Internal: make check static stages run concurrently, fake-server probe tests use a guard deadline instead of the production one (#831, #837).
- `make check` checks only what changed: gofmt, vet (host, windows, linux) and tests of the packages changed since origin/main and their dependents (the `scripts/ci-test-packages.sh` selection), all at once and with the Go test cache, and exits at once when the tree is unchanged since its last green run. It prints only failing tests with a rerun command. `make check-full` keeps the old full run with `-count=1`.
- downshift-agents: every agent sprite wears the same Claude orange (`#d97757`) instead of a ramp from pale salmon to deep terracotta, so no row looks washed out; the tool in its hand tells the agents apart. The active orchestrator wears a stronger orange (`#e8590c`) to stand out as the lead.
- downshift-agents: progress bars and their numbers grow step by step instead of jumping. When a task finishes or the Compactor's percent cut changes, the band, the terminal pane and the desktop pane ease the bar, the task count and the percent to the new value over 0.9 s, redrawn ten times a second until they settle. Every desktop bar now has the same height (8 px): the band's, the task progress's and the Compactor's.
- The agents pane of the `downshift-agents` mod draws a new agent sprite. Hats, crowns and blinking eyes are gone. The figure holds a tool that names its kind of agent (laptop for coder, magnifier for researcher, shield for security, and so on), and an agent of unknown type has free hands. A waiting agent drinks coffee, thinks, reads a log, waits or stretches; the choice is fixed per agent id. Done and failed show a ✓ or ! bubble. The orchestrator wears a headset instead of a crown. Animation still stops under reduced motion.
- `downshift gateway on|off` routes delegate workers (claude, codex) through a local gateway such as 9router by setting their base URL environment; native subagents are not affected. The 9router default endpoint is now `http://localhost:20128` (was 3000).
- Agents pane (desktop): the task progress bar keeps 2 px of room above the NOW row while a task is running.
- Repository root tidied: `CODE_OF_CONDUCT`, `SECURITY`, `GOVERNANCE` and `CODEOWNERS` move to `.github/`; `ROADMAP` becomes `docs/roadmap.md`; `COMMERCIAL` and `MONETIZATION` merge into `docs/reference/commercial.md`; the BUSL archive moves to `docs/reference/`; `benchmark/` to `docs/benchmark/`; `catalog.sample.json` to `examples/` (release archives still ship it at their root); the installer test to `internal/installer`.
- Agents pane: shorter button labels, so the row takes less width: All agents / Active only, Details / Less, Refresh, Hide band / Show band.
- `downshift report` prints markdown by default; `--text` gives the plain columns. The Compactor section now breaks each harness down by command family (commands, compacted, output tokens, tokens avoided), by why a run was not compacted and by why the hook left a command unwrapped (`compaction_detail` in `--json`).

### Fixed

- `downshift-agents` mod: the session plan is cleared from the agents pane when the turn wraps up (`mcp__ccd_turn__wrap_up`), so a finished or abandoned list no longer stays on screen (#844).
- KiroCrew: the `postToolUse` hook for `spawn_run` uses the `*spawn_run*` glob matcher. KiroCrew matches with fnmatch, so the bare name never matched the MCP-qualified `mcp_kirocrew_core_spawn_run` and the child-end event did not fire when subagents completed (#808).

## [0.6.0] - 2026-11-03

### Added

- `downshift compact` shrinks `git push`, `git pull` and `git fetch` output: transfer progress, hook banner frames and clean `go test` package lines are cut, while ref updates, `error:`/`rejected`/`fatal:`/`remote:` lines, failing tests with their output and the hook summary are kept verbatim. A box line with text in it (`│ FAIL: lint error`) is kept on a failed run; on a clean run the hook's title box goes too.
- The shell-rewrite hook counts why it left a Bash command unwrapped (`not_allowlisted`, `metachar`, `denied`, `disabled`, `abs_path`) in `exec-skips.jsonl`, shown as `skips_by_reason` in the exec metrics; reason codes only, no command text.
- Decision events carry `parent_model` and `parent_model_source`, the session model the spawn came from, for Claude Code, Codex and Cursor; data only, routing is unchanged.

### Changed

- **Breaking: routing is reported as tokens per harness, with one definition.** "Tokens saved by routing" is replaced by `routing_tokens`: per harness, the billable tokens (input, output, cache write) that ran on a lower tier than the session model, with the requested model as a separate labelled fallback when a spawn has no usable session model, and cache read in its own field. Never summed across harnesses; no dollars. The wording is "below the session model" in every view. Changed keys:
  - `stats --export`: `schema_version` is `4`; `tokens_rerouted` (`cheaper`, `pricier`, `unchanged`, `unattributed`, `by_pair`, `by_model`, `totals`) is removed and replaced by `routing_tokens` (one row per harness: `spawns`, `below_spawns`, `billable`, `below_billable`, `fallback_spawns`, `fallback_billable`, `fallback_below_billable`, `unobserved_spawns`, `cache_read`).
  - `report --json`: `tokens_saved` and `effect` are removed, replaced by `routing_tokens`; `tokens_by_harness` loses `moved_observed`, `tokens_moved_to_smaller_model`, `below_session_observed`, `below_session` and `compactor_tokens_avoided`, and gains `routing_observed` and `routing`; `compaction_by_harness` is now the only place with the Compactor tokens per harness; `numbers.routing` is the per-harness view and `numbers.ledger` loses `spent` and `routing_saved`.
  - `report` text: the `Effect:` line, the closing `Tokens saved (estimate): N` line and the `TOKENS PER HARNESS` table are removed; the routing rows print once per harness under `Routing tokens, by harness`, the Compactor tokens print once (leading section), and the quota moves to `QUOTA USED PER HARNESS`.
  - `session --panel` and `--brief`: `tokens` (and each spawn's `tokens`, the session tree and the live views) now carry the `routing_tokens` fields instead of `children`, `saved_children`, `work_tokens`, `work_saved`, `cache_tokens`, `cache_saved`, `work_pricier`, `cache_pricier`, `at_floor`, `gateway_unpriced`, `saved_inferred` and `saved_without_rewrite`; per-spawn `saved_total` and `saved_short` are replaced by `below_billable`, `below_short` and `baseline` in `--brief`; `below_session_by_harness` rows gain the fallback and cache-read fields.
  - Operator export: schema `3`; `tokens.moved_to_smaller_model` (a cross-harness sum) is removed and the per-harness `moved_to_smaller_model` is replaced by `session_billable`, `below_session_billable`, `fallback_billable`, `fallback_below_billable`, `unobserved_spawns` and `cache_read`.
  - `downshift stats`: one routing line per harness instead of the `% of work · % of cache on a lower tier` headline; the ledger line no longer carries `spent` or `on a lower tier`.
  - Agents pane: the ROUTING card lists the below-session rows first and says "below the session model"; "Lower-tier work tokens" is now "Billable below session".
- Claude Code: PostToolUse now also matches `Read|Grep|Glob` (setup and plugin), so `downshift report` counts the main session's read and search calls, not only shell. Run `downshift setup` again, or `claude plugin update downshift@downshift`. The context sensor ignores these tools.
- The all-agents trigger is `downshift full-power` (alias `potencia-total`), named in the setup summary; the old "full force" wording is gone (#794).
- Squad fan-out now scales with the number of independent ready parts, up to a cap (default 6, was a fixed 4). Set it with `orchestration.max_parallel` in `policy.json` or `DOWNSHIFT_MAX_PARALLEL`; the MCP playbook returns the effective `max_parallel` per harness, with a halved `when_strained` value.
- The pane names the only tokens saved and plainer routing: the tiles read AGENTS, TOKENS SAVED ("by the Compactor") and ON A CHEAPER MODEL (the share of claude-code tokens); the Compactor rows read "Output cut" and "Tokens saved"; ROUTING is titled "N of M agents on a cheaper model", lists one row per harness (`claude-code  12.0k of 30.0k tokens (40%)`, `codex · vs requested`) and drops the "unobserved" rows; the notes read "Same tokens, cheaper model. Routing doesn't save tokens." and "* estimate: bytes cut ÷ 4".
- `downshift report --markdown` prints the report as headings and tables, so it renders in a harness chat. It uses the same figures and wording as the text report: per harness, never summed, no money.
- The routing line now reads "routed to a cheaper tier", with its share: `report` prints `routed to a cheaper tier  2.6M of 2.9M billable (89%; 19 of 21 spawns)` and the pane `Cheaper tier · <harness>  2.6M of 2.9M billable (89%)`. The figures and JSON keys are unchanged; a cheaper tier is still not fewer tokens.
- The agents pane shows this session only. The Compactor block and the below-session rows of `session --panel` use the session scope, so a Claude Code pane no longer lists other harnesses or sums every session; `report` and the panel's `report` block keep every session and harness. The pane drops the "Billable below session" row that repeated the session row, labels a desktop plan "from the session plan", and leaves a 2px gap under every section title.
- A failed `git push`, `git pull` or `git fetch` is now compacted instead of left raw: only the noise above is cut, and every other line stays, in order, with the exit code.
- The compressor reads `npm test` and `pnpm test` runs: it drops the `> pkg@x test` script banner around a passing vitest or jest run and around a failing vitest run, and keeps every failure, diff, stack frame and the summary.

### Fixed

- Compactor runs from Codex and OpenCode are attributed to their harness instead of `unknown`; each harness declares the shell variable it sets (`ShellEnv`), and Cursor and Antigravity stay `unknown` until one is documented.

## [0.5.3] - 2026-11-03

### Fixed

- `downshift setup` updates an already-installed Claude Code plugin (`claude plugin marketplace update` and `claude plugin update`), so a new release's agents and skills reach the session; before, an install stayed on the commit it first fetched and `downshift full force` found only `mechanical-worker` (#789).

### Changed

- The `downshift-agents` logo sits closer to its title, in the band and the pane, with 4 px of room on its left (#787).
- `downshift-agents` warnings and the Compactor figures use Claude's orange instead of yellow, and the pane's borders are dimmed, in the terminal and on desktop (#787).

## [0.5.2] - 2026-11-03

### Added

- `downshift doctor` warns when another `downshift` on PATH shadows the installed one (#782).
- `install.sh` warns when an older `downshift` earlier on PATH shadows the new one, and prints the fix (#780).

### Changed

- Agent instructions install when `downshift version` is older than the latest release, not only when it is missing, and name setup's MCP, skills and mod extras; `GEMINI.md` added (#779, #781).
- The `/ds-agents` pane on desktop is shorter and follows the sketch: a one-row header with the
  current logo, task progress first, colored section titles and icons, and the Compactor and
  Routing counts behind Expand details (#784).
- The `downshift-agents` band draws its logo at 12 px instead of 20 (#783, #785).

## [0.5.1] - 2026-11-03

### Fixed

- **Release tags publish again.** On a tag build the `e2e` job was skipped, so `build-cross-platform` and `release` were skipped with it and `v0.5.0` published no binaries. `e2e` now runs on `v*` tags (#777).
- The band's logo in the `downshift-agents` mod is drawn at 20 px instead of 24 (#776).

## [0.5.0] - 2026-11-03

### Added

- **`downshift-agents` mod** (#770, #773, #775): a Claude Code mod with a band above the prompt and a `/ds-agents` pane for task progress, the live subagent list, Compactor figures and routing decisions. It only observes. `downshift setup` installs it with the Claude Code plugin (`--no-mods` skips it); the band draws no rounded frame, so its row keeps its columns, and its logo is drawn bare and theme-aware at 24 px.
- `downshift setup` installs the `ponytail` skill with the other Downshift skills (#772). The agent guide has a parallel-slices protocol for disjoint-file builds (#771).
- **Agent orchestration** (#758, #759): a roster of programming agents in `agents/` (core, quality, security, performance and support squads), the `internal/orchestration` topology with its validator, and the `downshift-squad` skill. The staff agents (`ai`, `platform`, `architect`, `reviewer`, `security`, `documenter`) carry simple names.
- **Implicit routing** (#764): the orchestrator skill picks the agent without a `squad` prefix. Escalation patterns (auth, payment, migration) are checked first, then the keyword table, then complexity; the decision prints inline. Breaking: the explicit `squad <target> "task"` form still works but is no longer needed.
- **`downshift full-force` and `downshift shift <squad>`** (#765): context-triggered activation. The trigger reads the recent chat for the task; `forca-total` is the Portuguese alias for full-force. The agent guide and README have a section for them (#760, #766).
- Compactor: failing vitest (3, 4, 5) and playwright runs are compacted without losing a failure; only passing-test lines are cut, and any line outside the reporter's grammar keeps the run raw (#738). On the real fixtures a failing run shrinks 3% to 6%, since almost all of its bytes are the failures.
- `downshift report` shows rework per routing verdict next to the control group. A verdict with at least 20 completed tasks and more rework than control is flagged, with the policy key that turns it off; Downshift does not change the policy. `report --json` adds `rework_by_verdict`, with the `correlation_id` of every decision that was followed by rework (#743).
- `downshift context metrics` counts passthrough runs by reason, raw bytes passed through by family, and failing runs split into compacted and passed raw (#744).
- `downshift export [--days=N]`: the one artefact an outside operator shares after a measurement week (issue #104). It prints counts and token totals only, as JSON, reusing the same windowed aggregation `downshift report` reads; it carries no prompts, file paths, session ids, model free text, hostnames or usernames. The only free string in the export is a harness name bound to an allowlist. `internal/operatorexport.Check` is the sensor that proves it: it walks the export and fails on any field name or string value not on a strict allowlist, and the command runs that check at runtime and refuses to emit a leaky export. `--days` defaults to 30 and `--days=0` is all time. It is a sibling of `downshift learning export` (the compressor-learning store dump), which is unchanged. Tested in `internal/operatorexport`.
- A one-page operator guide, `docs/guides/operator.md` (issue #104): an outside operator installs a build with `downshift export`, sets the control share to 0.5, works a normal week and shares one export. Linked from the docs index, the pilot guide and the stats-export reference.

### Changed

- Internal: the 20 production files that were over the 300-line limit are split by responsibility, with no behaviour or exported API change, and the file-size baseline in `internal/archtest` is empty: every production Go file is now within the limit.
- **`downshift doctor` proves the MCP server returns a result and the installed Claude Code plugin carries the hooks this binary expects.** The MCP probe now calls the read-only `playbook` tool after `tools/list` and checks for a valid tool result (not an error result, with text content) within the same 2 s timeout; the new `mcp tool call` row warns otherwise. The new `plugin hooks` row reads `~/.claude/plugins/installed_plugins.json`, resolves the `downshift@downshift` install, reads its `hooks/hooks.json`, and warns on a missing, extra or retired command (for example the retired `dci` hook), naming the installed commit. The `hooks wired` row still counts this binary's own hooks.
- **Class routing gets two safety rules and an opt-in raise** (owner request 2026-11-01: a middle ground between never raising and Ruflo's automatic escalation). (1) When a spawn Downshift moved down in a session ended in error or was interrupted in the last 10 minutes, the class does not move the next spawn of that session down (routing note `reason: "held_after_failure"`); the hook reads it from the last 512 KB of the event log. (2) When the orchestrator asks for the small tier on a decisive `COMPLEX` task and nothing else decided, the spawn runs as asked and Claude Code gets a PreToolUse `additionalContext` note suggesting the mid tier (probe on Claude Code 2.1.316: the note reaches the model, with or without a `permissionDecision`); the advice sets no permission and changes no input. (3) `routing.raise_complex: true` moves that spawn one tier up, to mid and never past it (verdict `class_up`); Claude Code writes it only when the session's model list holds the mid model, and sends the note otherwise. On the eval sets a decisive `COMPLEX` call is labelled `COMPLEX` in 92% to 100% of cases on four sets and 61% (11 of 18) on blind-vitrine, so the raise stays off by default. The control arm gets neither the note nor the raise.
- **Routing now decides by task class, on by default** (owner request 2026-11-01: route by task complexity as Ruflo does, and apply it, not only advise). When no pin, profile, rule or tier hint decided a spawn, a decisive `TRIVIAL` or `SIMPLE` class with no risk category moves it down to `small` (routing note `verdict: "class"`). Decisive means the classifier's top class clearly won, a content signal fired and no risk rule lifted or cleared it (`Classification.Decisive`). `MEDIUM` never moves: on the eval sets a decisive MEDIUM call still landed on frontier work once. The class never raises a tier, and a tier floor still applies after it. `routing.by_class: false` in `policy.json` turns it off. Until now the class was computed for every spawn and used only by the tier floor, so with no declared policy and no hint the requested model was always kept. The decision now classifies with the semantic boost (`ClassifyWithSemantic`, which only raises), the same classifier the eval gate measures. This reverses owner decision O8 on one point: the binary carries one routing default again, the class-to-small step.
- `downshift report` now opens with a "COMPACTION SAVINGS PER HARNESS" section, in tokens only, per harness and never summed, before the routed vs control comparison. The Compactor leads because it runs on every harness and OS with no model-rewrite channel, so it carries no platform risk; the per-harness rows come from the same exec-log data the routing table reuses below. `downshift report --json` gains a `compaction_by_harness` field carrying those same per-harness rows, read for their Compactor token column only.
- `make`, `git commit` and `git push` now compact the go test run inside their output. These families passed through untouched, and they carry some of the largest clean outputs: in the compact log for 2026-10-20 to 2026-11-01, 237 clean `git push` runs printed 1.37 MB (the pre-push hook runs the tests of the changed packages), 195 clean `make` runs 620 kB (143 of them `make check`) and 136 `git commit` runs 332 kB. On a zero exit, each run of 3 or more consecutive clean package lines now folds into the go test summary, and every other line (make's own lines, the hook's lines, git's `To ...` and ref lines) is kept verbatim, in order. git prints its hooks' output and its own lines on stderr, so `git commit` and `git push` have stderr merged. `make` does not: a target can run as long as a server does, so any stderr byte still releases its output, as before. A failed run, `\r` progress output or any non-colour escape keeps the output raw, each stream replayed as written. The compaction helpers move from `internal/execwrap/run.go` to `compact.go`.
- Real vitest runs now compact. The line grammar only knew vitest 1 output (`✓ file (5)`), so a clean vitest 3, 4 or 5 run (`✓ file (6 tests) 2ms`, `Duration 97ms (transform 70%, ...)`, skipped and todo counts, a skipped file) was always kept raw; and any stderr byte released the output, which every run printing a Node `ExperimentalWarning` hit. Vitest's stderr is now read with its report, like Jest's, and a clean run folds into `Vitest: PASS (N passed[, M skipped] across F files in T)`, followed by each Node or jsdom notice it printed, once, with its count (the process id does not make a notice distinct). Console output a test printed, any other unknown line, a failure marker or a second run still keeps the output raw, each stream replayed as written. Measured on three real projects: 31,455 to 512 bytes (vitest 4, 99 files, 99 repeated warnings), 13,198 to 51 (stdout only), 454 to 47 (vitest 5, coloured). The vitest code moves to `internal/compressor/vitest.go`, and `stderrIsReport` to `internal/execwrap/expected_format.go`.
- The compactor reads coloured output. vitest prints SGR colour codes even when its output is piped, and so do the lefthook lines of a git commit or push; a coloured clean run was kept raw, because no line grammar matched it (a real `vitest run` was even detected as search output). When colour codes are the only escape sequences, detection and compaction now read the text without them, and the summary is plain text. Raw output is still the original bytes, and any other escape (cursor movement, line erase, hyperlink) keeps it raw. The colour fixtures `gotest_ansi`, `maven_ansi`, `gradle_ansi` and `dart_pass_ansi` now compact; `gitstatus_ansi` (untracked files) stays raw. Two property tests run over the whole corpus: a coloured fixture compacts to exactly what its plain text compacts to, and a non-colour escape keeps every clean fixture raw.
- `docs/reference/beta-exit.md` marks P3.4 met, with its count: 365 usage events linked to 315 distinct prior decisions between 2026-10-21 and 2026-11-01 (12 of 377 had no link). P3.1 no longer names the `CostUSD` / `FillRealCost` plumbing, which was removed with the price fields. Pillar 3 stays open on P3.7, the seven-day comparison.
- Output names tiers, not prices or savings. Tokens that ran on a lower tier than requested were shown as "saved" and as "cheaper" or "pricier" models; a lower tier is not fewer tokens, and only `downshift report` compares routed with control. The live views, `stats`, the ledger line, the child-end line and the held-move reasons now say `N% of work · N% of cache on a lower tier`, `lower tier than <model>`, `higher tier than <model>`, `on a higher tier`, `already on the lowest tier` and `nothing on a lower tier yet`; the ledger says `on a lower tier` and `cut by the compactor`. JSON keys (`work_saved`, `work_pricier`, `cheaper`, `pricier`, `tokens_saved_estimate`) and every number are unchanged.

### Removed

- **The control group and `DOWNSHIFT_NO_ROUTE` are removed** (#757, owner decision 2026-11-02): every spawn is routed. `DOWNSHIFT_CONTROL_SHARE` and `DOWNSHIFT_NO_ROUTE` no longer have any effect, and only `downshift session --pause` leaves spawns unrouted. Old `outcome: baseline` lines still load and are excluded from routed figures.
- **`downshift policy economy` is gone, with economy mode.** The command wrote a top-level `"mode"` key to `policy.json`, and the help said it lowered each default profile one tier; no routing step read the key (only a test did), and there are no default profiles since O8, so it never changed a model. `DOWNSHIFT_MODE` and the `mode.json` state file were read into a config field that nothing read either. The command now prints a one-line removal notice, exits 1 and writes nothing. A `"mode"` key already in `policy.json` is still accepted by both loaders and ignored, so an old file keeps loading (regression tests `TestLegacyModeKeyStillLoads` and `TestPolicyEconomyIsRemovedAndItsKeyStillLoads`).
- `playbook.Block`, which composed the rules a delegated worker would receive. `delegate` never took a playbook name and nothing called it, so no worker ever got playbook text; the orchestrator still reads playbooks through the `playbook` MCP tool. The O8 AppSec review and the MCP delegation spec now say so.
- Production code that only its own tests reached (29 functions, found with `deadcode ./cmd/...` and a per-caller review): the report printer of the removed `downshift benchmark` command (`Print`, `Build`, `FalseDownshiftRate`, `AbstentionSplit`, `DatasetHealth`), `cascade.ClearSession`, six environment accessors in `core` whose fields production reads through `internal/session`, the helper-command runner in `hookctx` (`RunCommand`, its 1.5 s `HookBudget` deadline and the hook context, unused since the last helper command was removed), `limits.HasFullSupport` and `SummaryLine`, three state paths of removed features, `policy.CheckProfile` (a stricter copy of what the decider already refuses), `sensor.RecordToolOutput` and `SummarizeCompaction`, and `telemetry.Summarize` and `SavingsCredit`. Tests that used them now call the production path (`ClearTask`, `RecordToolResult`, `ProjectQuota`).
- The shell-wrap decision copy in `cmd/downshift` (`shellWrapDecision`). Three tests checked the copy instead of `internal/shellwrap`, which had no test of its own; `internal/shellwrap` now tests its `decide` directly, and the hook-runner table gained the depth-guard case.
- Dead code that no command reached, found with `deadcode`. The disabled Codex lifecycle observer POC (`internal/lifecycleobserver`, DS-04) and the Claude Code adapter that fed it (`internal/adapters/claudecode/lifecycleadapter.go`): it read only synthetic fixtures and was never registered as a hook. The escalation intent (`core.EscalationIntent`, `IntentFor`, `Decision.Intent`): nothing in production set it, so the `[review]` and `[preserved]` suffixes of `Decision.Summary` never printed. Eleven functions nothing called, not even a test, among them `transport.Server.ServeStdio`, `telemetry.ReasonBrief` and `core.CurrentMode`. No output or behaviour changes.
- Code intelligence (DCI) and `internal/codeintel` are gone: the `downshift dci` commands, the Claude Code `UserPromptSubmit` hook that ran it, `downshift stats --dci`, the DCI section of `downshift report` and the `dci` object in `downshift stats --export`. It was off by default and no measurement showed it lowered cost (bytes and latency only). `downshift dci hook <harness>` still exits 0 with no output, so a harness configured by an older setup keeps accepting prompts; every other `downshift dci` form prints a one-line notice. Old `dci` lines in `events.jsonl` are skipped, and `downshift report clear` still moves an old `dci-events.jsonl`.
- The `E5Shadow` and `E5Fuse` fields of `telemetry.Event` and their record types. Nothing has written `e5_shadow` or `e5_fuse` since the multilingual E5 code was removed on 2026-10-17, and nothing read them. Old `events.jsonl` lines that carry them still decode and still enter every report, because the decoder ignores unknown keys (regression test `TestReadLegacyE5FieldsStillParses`). The written event format is unchanged. The docs also stop listing `DOWNSHIFT_INFER_SESSION`, which has had no effect since the inferred session layer was removed on 2026-10-26; `docs/guides/config.md` now records that removal, names `DOWNSHIFT_SEMANTIC_BOOST=0` as the semantic boost opt-out (the legacy spelling `DOWNSHIFT_MINILM=0` still works, and the other docs that named only the legacy spelling now name both), and lists the three classifier evaluation switches (`DOWNSHIFT_DOMAIN_SIGNALS`, `DOWNSHIFT_DOMAIN_INTERACTIONS`, `DOWNSHIFT_DOMAIN_DEDUP`).
- The legacy aggregations in `internal/accounting` (`BuildGlobalSummary`, `BuildComparisonReport`, `BuildDailyTrend`, `AggregateByHarness`, `CalculateSavings`, `FormatSavings`, `BuildSessionSummary` and the types only they used) and the `internal/worktree` package. Nothing outside their own tests called them: every surface already reads `accounting.Compute`, and workers create their own worktree. No output changes.
- The web dashboard code: the Svelte app in `dashboard/` and the HTTP API in `internal/api` that it read. No command had served them since the dashboard commands were removed; only a parity test still started the API. `downshift watch`, `session --panel` and `report` are unchanged. Removing `dashboard/` also removes its npm dependency tree and the Dependabot alerts that came with it.
- The naive-Bayes TRIVIAL downshift opinion and `DOWNSHIFT_NB_DOWNSHIFT`: `internal/nbtier`, `core.NBTrivialHook` and the `NBDownshift` shadow on a decision. No package ever registered the hook, so the opinion never ran in a released binary and no spawn changes. `DOWNSHIFT_NB_DOWNSHIFT` is now ignored. Old logs that carry `nb_downshift` or `NB_DOWNSHIFT_APPLIED` still decode.

### Fixed

- **`go test` compacts when the go command writes a note on stderr.** Any stderr byte used to release the held output, so a clean run that printed `go: downloading ...` while fetching a module passed through whole. go test now reads stderr with its report, like Jest and Vitest: the package lines fold and every note is kept verbatim. A danger line on stderr (a linker `ld: warning`, a panic) still keeps the run raw, each stream as written. A failed run that wrote anything to stderr is now always replayed raw, each stream on its own writer, so the failure compressor never folds a stderr line it does not know (regression tests `TestRun_GoTestStderrNotes` and `TestRun_FailedGoTestKillSwitchAndStderrStayRaw`).
- Failing `pnpm test`, `yarn test` and `make check` runs are now in the conformance corpus (`pnpm_test_fail.txt`, `yarn_test_fail.txt`, `make_check_fail.txt`): the compressor leaves each byte for byte, and the wrapper prints each one whole with its exit code (`TestRun_FailingRunsOfPassThroughFamiliesStayWhole`). They were the only allowlisted families with no failing case.
- Every routing v2 decision logged `complexity: "TRIVIAL"`, whatever the task: the decider never set the decision's complexity, so `events.jsonl` carried the zero value, and the tier floor reapplied after a decision (`min_tier_by_class`) keyed on TRIVIAL for every spawn. The decision now carries the class the caller classified.
- The classifier regression gate runs again, in this repository's own tests. The labs CI ran `downshift benchmark --gate`, removed in #589, so the job failed with `unknown command` and nothing guarded classifier changes. `TestClassifierEvalGate` runs the same two labelled sets (`internal/benchmark/testdata/eval/seed.json` and `holdout.json`, copied from downshift-labs) with the same bars: tier accuracy at least 0.60 and 0.80, no FRONTIER task routed to MID or SMALL. `TestClassRoutingNeverRoutesHarderWorkToSmall` fails if the class step would send work labelled above small to small; `DOWNSHIFT_EVAL_DIR` adds the eval-only sets of downshift-labs.
- The rework link no longer crosses the routed and control groups. A failed attempt in one group that was redone by a task in the other group added its tokens to that task, so with the control share at 0.5 about half of the redos mixed the two arms of the billable-tokens-per-task comparison. The failed attempt still counts as rework of its own group; its tokens follow a redo only inside one group (`BuildTasks`).
- The `downshift report` Effect no longer credits the routing with children it did not move. A routed child with verdict OK and no applied rewrite that still ran on a lower tier (its own agent definition or the harness chose it) counted in the Effect, while the same child in the control group counts zero by construction, so a routed and a control group with identical billable tokens on the same tier showed an Effect of 100%. The Effect now counts only rewritten children; the rest is shown apart (`; N more ran on a lower tier with no rewrite and is not counted`, `effect.billable_tokens_without_rewrite` in `--json`). `saved_without_rewrite` gains `cache_write` so the billable part can be told apart. `docs/reference/beta-exit.md` states the definition. Tests: `internal/telemetry/report_effect_test.go`.
- The go test fold inside `make`, `git commit` and `git push` keeps the output raw when it carries `--- FAIL`, `FAIL`, `panic:` or a data race. With a zero exit (`| tee`, `|| true`, an ignored make error) it printed `Go test: PASS` next to the failure.
- `downshift setup` removes the retired `downshift dci hook claude-code` entry from Claude Code `settings.json` on every run, with or without the plugin, and leaves the user's own prompt hooks alone. `downshift stats --help` no longer lists `--dci`, which exits 2 since DCI was removed.
- Docs and help catch up with the removals: DCI is no longer listed as a feature (`when-to-use.md`, `ROADMAP.md`, `docs/README.md`, `help --all`), `stats-export.md` marks `e5_shadow`/`e5_fuse` as legacy keys the reader ignores, `install.md` says `DOWNSHIFT_INFER_SESSION` has no effect, and the report footer and `report.md` say the Compactor figure covers the same window, not all time.
- `downshift honor`, `downshift usage` and `downshift end` exit 0 on a wrong argument count, as they already did for every other observation problem; they still print the usage line on stderr. They exited 2, which Claude Code reads from a SubagentStop hook as "keep the subagent running" and from PostToolUse as feedback for the model. The hooks `downshift setup` registers always pass one harness, so only a hand-written or mismatched hook entry could hit this. Regression test `TestObserverUsageErrorExitsZero`.
- `downshift report` measures what the seven-day comparison defines (`docs/reference/beta-exit.md`, pillar 3). Tokens per completed task and their 95% interval counted cache reads, which are about 96% of a real Claude Code session's tokens and follow the context a child rereads, not its tier, so they buried any difference routing makes. The comparison now counts billable tokens (input, output and cache write): the table column is `billable/completed`, `--json` adds `billable_tokens_per_completed_task` and a `basis` field in `tokens_interval`, and `tokens_per_completed_task` keeps the total with cache reads for reference. The report also prints the effect: the share of the routed group's billable tokens that ran on a lower tier than requested (`effect` in `--json`).

### Security

- The compact wrapper's `psql`, `gcloud` and `ast-grep` families accept only the read shapes they can prove, like `mysql` and `redis-cli`. `psql` was wrapped for any use, writes included; it now takes exactly one plain read statement (`-c`) or `-l`/`--version`, with a closed flag list, no `-f`/`-o`/`-L`/`-v`, no connection string and no leading `NAME=value` assignment. `gcloud` was wrapped when `config`, `auth`, `list`, `get` and the like appeared anywhere in the line (`gcloud auth revoke`, `gcloud config set`, `gcloud compute ssh vm --command=...`); the first verb of the command path must now be a read verb, and `--command` refuses. `ast-grep` and `sg` refuse `-U`/`--update-all`, `-i`/`--interactive` and `-c` (the Linux `sg` runs a program under another group). A raw segment of a `;`/`&&` chain that names an infrastructure, cloud or remote-shell program (`kubectl`, `terraform`, `helm`, `aws`, `docker`, `ssh`, `curl`, `dd`, `chmod` and similar) is no longer carried into the rewritten line. Tests: `internal/execwrap/policy_guard_cloud_test.go`.
- The redis-cli and valkey-cli guard accepts only a closed list of flags. A flag it did not know left its value to be read as the command, so `redis-cli -i get flushall`, `-s`, `-d`, `--sni` or `--cacert get flushall` were wrapped as a read, and `--eval get` and `--rdb get` ran a script or wrote a file; any other flag, or a value flag with no value, is now refused. `mysql`, `redis-cli` and `valkey-cli` are never wrapped behind a leading `NAME=value` assignment, because `HOME`, `MYSQL_HOME`, `MYSQL_TEST_LOGIN_FILE` and `REDISCLI_*` can point the client at an option file or another server. Tests: `internal/execwrap/policy_guard_db_test.go`.
- Guarded commands (a recursive `rm`, `mysql`, a `redis-cli`/`valkey-cli` write) are no longer wrapped behind a runner: `direnv exec` and `lerna exec` are named by their inner command, `uv`/`poetry`/`pdm run` refuse a command line that names a guarded program, and `adb shell` leaves the allowlist. A `;`/`&&` chain whose raw segment names a guarded program (also as `sudo rm`, `/bin/rm`, `FOO=1 rm`) is not rewritten (reason `guarded_segment`); on Codex the rewrite is pre-approved, so the raw segment rode along. Tests: `internal/execwrap/policy_guard_runner_test.go`.
- The `downshift export` sensor checks every key against the schema of the export, derived from its struct, not only string values: a map keyed by a repo, a model or a host is refused even with numeric values, `generated_at` must be an RFC3339 timestamp at the root, and `note` and `harness` accept only their own values. A struct field that is a map, an interface or a string without a rule fails the schema test. A harness name outside the adapter table is folded into `unknown`, so an old log no longer makes the export refuse to print.
- The compact wrapper's own guards cover more spellings (the entries below close the gaps a final review found). A recursive `rm` was refused only as `-rf`, `-fr` or `--recursive`, so `rm -r -f`, `rm -R`, `rm -Rf`, `rm -rfv` and the GNU prefix `rm --rec` were wrapped; now any short-option cluster with `r` or `R` and any prefix of `--recursive` is refused. The `mysql-query` family checked only the first word of the first `-e`, so the direct `downshift compact --` call (whose argv comes from the caller's shell, past the hook's safe-byte gate) also accepted `-e "select 1; drop table t"`, a second `-e`, `--init-command`, `--plugin-dir`/`--default-auth`, `--defaults-file`, `--tee`, `--pager`, `INTO OUTFILE`/`DUMPFILE`, `EXPLAIN ANALYZE` and a new line or `\!` client command; it now takes exactly one plain read statement with connection and output options only, and refuses everything else. `redis-cli --pipe`, which sends whatever stdin holds, is refused whatever the keyword. A refused command still runs without the wrapper, so a false refusal only means one unwrapped run; the hook leaves such a command unrewritten. Adversarial tests: `internal/execwrap/policy_guard_test.go`. The filesystem families move to `internal/execwrap/policy_filesystem.go`.

## [0.4.3] - 2026-11-01

### Fixed

- A long Codex worker keeps its thread id. Codex prints the id on the first line of `codex exec --json` (checked against codex-cli 0.163.0), but the worker kept only the last 64 000 bytes of output, so a run that wrote more lost that line: the worker could not be resumed with `send`, and `release` or `cancel` could not delete its rollout under `~/.codex/sessions`. The worker now also keeps the first 8 KiB of output and reads the id from there when the tail has no thread id.

## [0.4.2] - 2026-11-01

### Fixed

- When the MCP server exits, it now deletes the session transcript of every worker that finished and was never released. Before, `Queue.Close` only stopped workers still running, so a client that closed the server without calling `release` left a Claude transcript under `~/.claude/projects` (seen live on v0.4.1). The release notes for v0.4.0 already promised this cleanup on server close. The same change stops a worker released between its cancel and its process exit from crashing the server when that late exit lands.

## [0.4.1] - 2026-10-31

### Fixed

- `send` (and `steer`) now resume a worker that has already finished, instead of refusing every finished worker. The MCP server builds its worker queue through `Routes(read, write)`, and `routes` implemented `Launch` and `CleanupSession` but not `LaunchResume`, so `canResume`'s launcher check was always false: a settled `done` worker that had captured a real session id was still refused a second turn with `that worker cannot take another turn: ... captured no session to resume`, even though its inner launcher could resume it. The continuation unit tests passed a resume-capable launcher directly and so never exercised `routes`, which hid the gap until a live Claude Code run (`docs/evidence/claude-code-v0.4.0-real-session-2026-11-01.md`). `routes` now forwards `LaunchResume` to the launcher of the worker's mode (read or write), the same way it forwards `CleanupSession`; a nil write launcher is refused as `ErrWriteOff`, and a route whose launcher cannot resume is refused like its launch. Proved live: a finished Claude read worker resumed and a follow-up turn answered remembering the first turn, on the same session id. A new regression test (`TestRoutesForwardsResumeSoASettledWorkerResumes`, unhappy-path first) builds the queue through `Routes` like the real server and fails before this fix.
- Release binaries are built from a clean tree again. `cmd/downshift/setup.go` imports `github.com/mattn/go-isatty` directly, but `go.mod` listed it under `// indirect`. goreleaser's `before.hooks` run `go mod tidy` and `go generate ./...` during the release build, and `go mod tidy` promoted the dependency to the direct `require` block, rewriting `go.mod` mid-build. That stamped `vcs.modified=true` into the released binary, so `downshift doctor` reported `build provenance: built from a dirty tree` (observed on v0.4.0). `go.mod` is now tidy, so the hooks are a no-op, and the `release` job fails before goreleaser runs if `go mod tidy` or `go generate ./...` leaves any tracked file changed, so a dirty-tree release can no longer ship.

## [0.4.0] - 2026-10-31

### Added

- New MCP tool `release`: it lets go of workers that have finished and deletes the on-disk session transcript each one left behind (fifth piece of worker continuation, task T5 of the worker-continuation plan in the internal plans directory), so a resumable session no longer lingers in the user's resume list once the orchestrator is done with it. It takes the ids `collect`, `cancel`, `diff` and `send` already use, or no ids to release every finished worker at once, and calls `Queue.Release`: each finished worker is dropped from the queue and its transcript deleted; a worker that is still running is refused (stop it with `cancel` first, do not release a live worker) and an unknown id is refused, each reported per id without stopping the rest, and a transcript that could not be deleted is reported as a warning per id, not a failure. The deletion is the isolation counterpart to session persistence and runs on `release`, on `cancel` (for the worker it kills, once an id has been captured) and on server `close`; a write worker's git worktree is never deleted (the diff and the merge depend on it), only the CLI's session transcript. Safety is the whole point: the per-CLI deletion lives inside each launcher (the same owner split as the launch and the resume), so the queue only asks and never learns where a CLI stores a session; a session id is validated to a plain token (no `/`, `..`, `~`, `*` or any separator) before it is ever put in a path, the CLI's session root is resolved under the user's home and the target is confirmed to stay inside it, a symlink is never followed, and only the exact file is removed (plus, for Claude, the `session-env/<id>` directory the CLI keys by that same id), never a wide glob and never a recursive wipe of a project directory; a missing file is success. The server now lists eleven MCP tools; `diff`, `send`, `steer` and `release` are unit-tested but not yet exercised in a real Claude Code session, and the server instructions, the `doctor` MCP check and the capability registry reflect the count.
- New MCP tool `steer`: it corrects a worker in the middle of a turn without losing its conversation (fourth piece of worker continuation, task T4 of the worker-continuation plan in the internal plans directory), running the correction first instead of waiting for the turn to finish. The spike proved a second message on a live stream is not an interrupt, it is enqueued as the next turn, so there is no native mid-turn steer for the recipes Downshift runs; `steer` is built generically, the same way for every agent, out of two pieces the queue already owns: it stops the live turn with the same kill `cancel` uses but keeps the job and its session, and it puts the correction at the front of the inbox so the resumed session runs it before anything `send` already queued. The interrupted turn settles as a resumable end, not a failure, so the conversation survives; if it had captured no session id yet (killed before its CLI wrote one), the correction is dropped and the worker's delivery says so. On a worker that is not on a live turn, `steer` is a front-of-queue `send`: the correction jumps ahead and runs first. It reuses the worker's own dir, tier, effort and mode, never climbs a tier, and never changes the mode. The reply says `steering` (the correction runs now, position 0) or `queued` with its position when the worker has no turn to interrupt yet. Work the stopped turn had not yet saved to the conversation is lost; writes it already made to its worktree stay, and worktree isolation is unchanged. The Codex CLI also shows a native `turn/steer` in its help, but the spike ran no paid turn against it, so it is left as a future improvement rather than taken without proof. Each queue refusal maps to a clear, task-free message: an unknown id, a worker that cannot be steered (cancelled, failed, or finished with no session to resume), an empty or oversized message, and a full inbox. Steering never blocks `collect`, `cancel` or `status`, and `cancel` still wins after a steer. The server now lists eleven MCP tools; `steer`, `send` and `diff` are unit-tested but not yet exercised in a real Claude Code session, and the server instructions, the `doctor` MCP check and the capability registry reflect the count.
- New MCP tool `send`: it gives an existing worker more work on the same conversation (third piece of worker continuation, task T3 of the worker-continuation plan in the internal plans directory), so a related follow-up reuses the context the worker already built instead of re-reading it. It takes the worker id `collect`, `cancel` and `diff` already use and a task string, and calls `Queue.Continue`: if the worker is still working the task waits and runs as its next turn, and if it has finished the worker is resumed to run it. The reply says whether the task was `queued` behind a running turn, with its 1-based position in that worker's inbox, or `resumed` a finished worker, with position 0 (it runs now, it is not waiting); the state is read from the worker after the turn is accepted, so it stays honest even when a live worker settles between the call and the read. The description tells the orchestrator to use `send` for a related follow-up (shared context) and `delegate` for unrelated work (a fresh worker), speaks only in tiers and never names a model, and states that `send` is not idempotent (each call adds one turn). The result comes back through `collect` like any worker turn. Each queue refusal maps to a clear, task-free message: an unknown id, a worker that cannot take another turn (cancelled, failed, or no captured session to resume), an empty or oversized task, and a full inbox. Enqueuing never blocks `collect`, `cancel` or `status`. The server now lists nine MCP tools; `send` and `diff` are unit-tested but not yet exercised in a real Claude Code session, and the server instructions, the `doctor` MCP check and the capability registry reflect the count.
- The worker queue now holds the state that lets a worker run another turn on the same conversation (second piece of worker continuation, task T2 of the worker-continuation plan in the internal plans directory), without re-paying to re-read its context. It is in-queue state, not a new worker: each job gains an `inbox` of pending turns and a `blocked` state (a worker paused on a question), and `Queue.Continue(id, task)` is the internal "queue one more turn for worker X". A worker still running (or blocked) collects the turn in its inbox and runs it when the current turn settles; a worker that already settled on its own and captured a session id resumes that session at once, and the result comes back through `collect` as a new delivery on the same job id. A resumed turn reuses the original spec with only the task replaced, so it runs in the same directory with the same model, effort and permission mode and never climbs a tier or widens a mode; the queue holds only the opaque session id and task text, and the per-CLI resume recipe stays inside each launcher (a `LaunchResume` built on T1's resume args), so the queue never learns whether the worker is Claude or Codex. The inbox runs one turn at a time in arrival order, and enqueuing during a live turn never blocks `collect`, `cancel` or `status`. Limits mirror `delegate`: at most 8 queued turns per worker and 4,000 bytes per turn; `Continue` refuses an unknown id, a worker that cannot resume (cancelled, failed, or no captured session id), an empty or oversized turn, and a full inbox, each with a clear error and no change to the queue. The `status` worker line gains a `pending` count of queued turns. No MCP tool is wired yet: the `send`, `steer` and `release` tools (tasks T3-T5) build on this base.
- Delegated workers now persist their session so a later turn can resume the same conversation (first piece of worker continuation, task T1 of the worker-continuation plan in the internal plans directory). The launch recipes drop `--no-session-persistence` (Claude) and `--ephemeral` (Codex), and each launcher captures the opaque `session_id` its CLI writes: Claude's `session_id` from the `--output-format json` result object, Codex's `thread_id` from the `thread.started` event of `--json`. The id is surfaced on each `collect` delivery and on the `status` worker line as an optional `session_id`, absent when the CLI wrote none (an older CLI, an error, or a malformed line) so the job still works exactly as before, it is simply not resumable. The resume-and-capture logic lives inside each launcher next to the `report` and `tokens` parsers; the queue stores only the opaque value and never learns which agent produced it (no agent-name `switch` outside the launcher). Each launcher also knows how to build its own resume args (`claude -p --resume <id>` / `codex exec resume <id>`), ready for the tool that calls resume in a later task. Isolation is unchanged: `--strict-mcp-config`, the plan/bypass permission modes, the read-only/workspace-write sandboxes and the worktree-only writes all still apply, and a resume reuses the original spec's model and effort so a continued turn never climbs a tier. A write worker's session is keyed by its own `.downshift/worktrees/<id>` directory, so it does not appear in the user's `/resume` in their own project directory; a read worker runs in the directory the caller named, so its transcript lands in that project's folder (deletion on release is a later task, T5).
- New MCP tool `diff`: it returns the unified diff a write worker has produced in its own git worktree so far, so the orchestrator can review the change without asking the worker to paste code. It takes the worker id `collect` and `cancel` already use and does not block: it reads the worktree as it stands. The diff is the tracked changes against the commit the worktree was created from, then every new file rendered as an addition; it reads the worktree without touching its index (`git diff <base>` for tracked changes, `git ls-files --others` plus `git diff --no-index` per new file), reads only inside that worker's own worktree (never a path from the caller), names binary content instead of dumping it, and is cut at a 48,000-byte cap with the dropped count reported. The result also carries the worker's state. A read-only worker (no worktree) or an unknown id is a clear error; a finished worker still returns its diff while the worktree exists. The tool is marked idempotent like `collect`. The server now lists eight MCP tools, and the server instructions and `doctor` MCP check reflect the count.
- The MCP `status` tool now lists the workers this session has delegated, so the orchestrator can see what is running without calling `collect` and waiting. Each worker reports its id, state (queued, running, done, failed, cancelled or timeout), agent and the harness its strain block names, whether it writes (its own git worktree) or only reads, elapsed time (ticking while it runs, frozen once it ends), the tokens it reported once known, and a short trimmed summary of its result or error. The view lists the active workers plus the most recent finished ones (newest first, capped) and counts any it left out; it never shows a model name, since a job records the agent it ran, not the model. The read is non-blocking (it holds the queue lock only long enough to copy the fields), so a `status` call never serializes behind a waiting `collect` or a `cancel` (spec R22). The quota part of `status` and its result shape are unchanged; the workers section is added, and absent when the server runs no worker queue. `collect` and `cancel` are untouched.
- The exec compactor now compacts the `gh-run` and `gh-pr` families, the two largest GitHub CLI outputs an agent reads: `gh run view --log` (CI logs), `gh run list`, `gh pr view` and `gh pr checks`. `internal/execwrap/expected_format.go` now maps a family to a set of formats, so one family can compact more than one shape. On a real `gh run view --log` sample (2026-10-31, a green CI run), the wrapper cut 378,879 bytes to 3,787 (99.0%) while keeping every job, every annotated error or warning, and every other danger-word line verbatim. A failing run (non-zero exit) still passes through raw and red, and any unparsed danger line keeps the whole log raw, so no failure is ever summarised away.
- `downshift report clear` starts the measurement from zero: it moves every measurement log (routing and child-end events, exec and compaction records, context sensor, loop, DCI and probe logs, and the compressor learning store) to `backups/report-clear-<time>` in the state directory. Nothing is deleted, so a clear is undone by moving the files back. Config, policy, session models, model discovery and quota are kept. It asks first (default No), refuses without a terminal unless `--yes` is passed, and `--dry-run` lists the files and their sizes without moving them.

### Changed

- The Downshift now knows a worker's session id before the process starts, whenever the CLI allows it, so a worker cancelled on its very first turn still deletes its transcript (closing a gap left by task T5). Before, the id was read only from the CLI's output after the run; a `cancel` on the first turn SIGKILLs the worker before its CLI writes that output, so no id was captured and the transcript lingered. For a read worker, which runs in the user's own project directory, that transcript showed in the user's `/resume`. The Claude launcher now generates a version-4 UUID, passes it with `--session-id <uuid>` (confirmed in claude 2.1.316: the flag works with `-p --output-format json` and the result object returns the same id, and `~/.claude/projects/<dir>/<id>.jsonl` is written with it) and records it on the job at start; `cancel` uses that upfront id to run the T5 cleanup, and a resumed turn keeps the existing id with `--resume <id>` rather than opening a new session. The Codex CLI has no equivalent flag (`codex exec` can only `resume <id>` an id it already assigned), so Codex is unchanged: a `cancel` on a Codex worker's first turn can still leave a rollout under `~/.codex/sessions/<yyyy>/<mm>/<dd>/rollout-<ts>-<thread_id>.jsonl` until the thread id is known. All of this stays inside the launcher (`internal/workers/launch_agents.go`); the queue only holds the opaque id. Isolation is unchanged: `--strict-mcp-config`, the plan/bypass permission modes and the read-only/workspace-write sandboxes all still apply.
- Docs describe the eleven MCP tools that ship today. The README, the routing feature page and the `downshift-orchestrator` skill name `diff`, `send`, `steer` and `release` beside `delegate`, `collect` and `cancel`, and the skill gains a short section on working with a running worker. The worker-continuation plan and the proof-of-value roadmap mark P6 delivered, with `answer` still deferred.
- Docs no longer describe upshift as a Downshift feature (owner decision 2026-10-31: Downshift never raises a tier on its own; the only lift is the operator tier floor). Updated `docs/reference/capability-matrix.md`, `docs/reference/session-models.md` (the `## explicit_upshift` section is now `## explicit_only models` with a dated removal note), `docs/reference/harness-matrix.md`, `docs/reference/complexity-weights.md`, `docs/reference/stats-export.md`, `docs/guides/config.md`, `docs/guides/install.md`, `docs/guides/quota.md`, `docs/guides/claude-code.md` and `docs/guides/evidence.md` to say the only `UPSHIFT` verdict is an operator floor lift, that an `explicit_only` model is never selected in any direction, and that the legacy `explicit_upshift`/`DOWNSHIFT_EXPLICIT_UPSHIFT`/`DOWNSHIFT_NB_UPSHIFT`/`--explicit-upshift` opt-ins were removed. `docs/design/router-generalization.md` keeps the NB design history under a dated note. The `NB_UPSHIFT_APPLIED` reason code stays documented as a legacy code old events carry.
- The `cost-reducer` skill is renamed to `downshift-tune` (owner decision, 2026-10-31: the Downshift product does not control cost or measure money). The skill and its `references/*` drop every cost, price, billing and money-savings word and speak only in tokens, quota and context; routing guidance speaks in tiers and the `[tier=small]` hint, not model names. Every reference is updated (plugin manifests, README, `skills/README.md`, `docs/`, `llms.txt`). The skill is shipped by the Claude Code plugin, which reads `skills/` in place, and is not among the skills `downshift setup` copies into a harness directory, so no existing installation carries a stale `cost-reducer` folder; a user who copied it by hand removes the old `skills/cost-reducer` (or `.claude/skills/cost-reducer`, etc.) folder manually.
- The tier-hint guidance (SessionStart, MCP server instructions, the `providers` tool's next step, the orchestrator skill and the `mechanical-worker` agent) is now consistent: it defines mechanical work (a search, a read, a rename, running one command and reporting it, or a small well-specified edit), says the hint only moves down and a pinned model or a declared policy wins, speaks in tiers rather than model names, and drops the stale claim that the hook picks a model from the task text.
- Routing no longer computes a price saving (owner decision 2026-10-31: the Downshift product uses no price). The `SavingsRatio` method is gone from the `Resolver` interface and from the catalog and session-resolver implementations; `compareToCurrentModel` returns only the verdict and the current model. `Decision.Savings` now stays 0 and is still carried to the `estimated_savings` field of `events.jsonl`; that field, and the `Savings` struct field, are removed with the event-contract change. Also removed: the unused `catalog.PriceBook` type and its `PriceFor`/`AsOf` lookups, the unused `catalog.PricesAge`, and the unused `discovery.SnapshotPrice`. Catalog price data (`input_cost_per_1m` and the rest) and the discovery price fields are removed separately.
- Price fields and data are gone from the catalog and the model types (owner decision 2026-10-31). Removed: the per-1M price fields on `core.Model` and `catalog.Entry` (`InputM`/`OutputM`/`CacheReadM`/`CacheWriteM` and the `*_cost_per_1m` keys), the top-level `prices_as_of`, the `PricesAsOf` accessor, the price values in `catalog.json` and `catalog.sample.json`, the OpenRouter price conversion (`openRouterPerMillion`) and the price fields on the discovery and session-list model types. Discovery no longer orders same-tier models by price; it orders them by id. A user catalog override written before this change still loads: the decoder ignores the old price keys. The weekly `sync-prices` workflow, `scripts/sync_catalog_prices.py` and its test, and `docs/reference/prices.md` are removed. `upshift_cost_ratio` is no longer written to `events.jsonl` (it was computed from the removed prices); the struct field stays until the event-contract change, and `estimated_savings` and `gateway_price` are the only price-named event fields left for it.
- Measurement no longer depends on, computes or shows a price (owner decision, 2026-10-31): the report counts a completed task from observed usage (a model resolved to a known catalog tier, not a price), so the task field is renamed `Priced`→`Observed`; `downshift report` drops the gateway "price source" line and the `norm_baseline`/`norm_routed` cost-unit lens; `downshift stats --detail` drops the "Normalised units"/"A count, not money" block; `dsmon` shows a `↓` glyph on a DOWNSHIFT instead of a price-derived `-N%`; and `downshift doctor` drops the price-table age check. Savings stay in tokens (moved to a smaller tier, cut by the compactor) and quota. The `events.jsonl` format is unchanged: `estimated_savings` and `gateway_price` are still written, only no longer read or displayed. On the maintainer's 14-day log the completed-task counts did not change (routed 278, control 33), because the old `Priced` criterion already meant "has token usage"; this removes the price dependency and the price lines, not a reclassification of this log. Removing price data (catalog fields, `catalog.json`, sync scripts, the `estimated_savings` field) is a later PR; price decisions in `internal/core` routing are a separate parallel change.

### Removed

- **The legacy upshift path is gone (owner decision 2026-10-31: Downshift never raises a tier on its own; raising is always the orchestrator's choice).** Downshift now only applies the orchestrator's model choice, accepts a `[tier=...]` hint that moves down or keeps, and refuses to go up; the one allowed lift is the operator-declared floor in `policy.json` (`min_tier`, `min_tier_by_class`, `min_tier_by_risk`), which is untouched. Removed: the naive-Bayes upshift second opinion (`internal/core/nb_upshift.go`, the `NBUpshift` shadow field, the `nbtier.Suggest`/`Suggestion` upshift opinion); the `DOWNSHIFT_NB_UPSHIFT` environment variable and its `NBUpshift`/`NBUpshiftEnabled` config (it had no effect since `nbopinion` was removed, and never raised a tier on its own even when on); the `DOWNSHIFT_EXPLICIT_UPSHIFT` environment variable, the `explicit_upshift` key in `session-models.json`, the installer `--explicit-upshift` flag, and the `ExplicitUpshiftEnabled`/"strongest session model" selection they fed. An `explicit_only` catalog model (Cursor `claude-fable-5-1-thinking-high`, Codex `gpt-6-astra`) is now never selected by routing in any direction: it is the owner's deliberate choice, left in place. If `DOWNSHIFT_NB_UPSHIFT` or `DOWNSHIFT_EXPLICIT_UPSHIFT` was set, or `--explicit-upshift` was passed, or `session-models.json` carried `"explicit_upshift": true`, it no longer has any effect (the installer now rejects the removed flag). The `VerdictUpshift` verdict, the `R8_UNCONFIDENT_UPSHIFT` guardrail, and the `upshift_not_applied` counter stay: they describe real facts (an operator floor raised the tier, or Downshift refused to raise on doubt), and old `events.jsonl` lines with `verdict: "UPSHIFT"` or `nb_upshift` stay readable in every report.
- **Event-format contract change (owner decision 2026-10-31: the Downshift product uses no price).** The three price fields are removed from the `events.jsonl` format: `estimated_savings` (always 0 since routing stopped computing a saving), `gateway_price` (still written until now) and `upshift_cost_ratio` (no longer written). The `telemetry.Event` struct fields `EstimatedSavings`, `GatewayPrice` and `UpshiftCostRatio` and the `core.Decision.Savings` field are gone. Old `events.jsonl` lines that still carry these keys stay readable: the event decoder ignores unknown keys, so those lines still enter every report (regression test `TestReadLegacyPriceFieldsStillParses`). The `--export` summary schema is unchanged by this change (none of the three were export keys), so `schema_version` stays `3`. Docs updated: `docs/reference/stats-export.md`, `docs/features/telemetry.md`, `docs/reference/session-models.md` and `docs/guides/evidence.md`.
- The optional `classes` field on `routing` rules is removed before any release (owner decision, 2026-10-31). It was added on 2026-10-31 to let a routing rule send a confident, risk-free class down a tier against the model the LLM chose; it never reached a tag. Downshift stays simple and model-agnostic: the LLM picks the model, and Downshift only applies the `[tier=small]` hint (down only), the limits the user declares (a floor that only raises, the session allowlist, quota) and measures in tokens. A `policy.json` with a `classes` field is now refused as an unknown field, like any other invalid field.
- Billing and money comparisons are removed from the documentation (owner decision, 2026-10-31): Downshift does not control cost and does not measure money, and routing does not use price, only tier/complexity and the LLM choice. The `docs/guides/billing-comparison-template.md` is deleted and beta-exit pillar P3, the proof-of-value roadmap, the capability matrix, the evidence ladder's top rung and the pilot and public-beta guides now describe a routed-versus-control comparison in tokens (effect, tokens per completed task, rework), tracked in issue #103. Dated evidence files and old task folders keep their historical money wording.

### Fixed

- The `gh run view --log` summary no longer marks a job failed because a benign danger word appears in its output. Before, any line matching the danger-word pattern (a `warning` in a git hint, a `--warning=no-unknown-keyword` tar flag, a test name containing `fail`) landed in the job's `important` bucket, which both printed it as `ISSUE:` and flipped the job glyph to `✗`, so a green run read as all-failing noise (observed 2026-10-31 on a real green CI run of this repo, run 41202580778: all 6 jobs shown `✗` with 19 bogus `ISSUE:` lines). A job is now marked failed only by a real failure signal: a `##[error]` annotation, a captured test or build failure, or a `Process completed with exit code N` line with N != 0. Benign danger-word lines are still kept verbatim in the summary (the safety invariant is untouched) under an honest `NOTE:` label instead of `ISSUE:`, so after the fix the same run reads 6 jobs `✓`, 0 `ISSUE:`, 19 `NOTE:`. An unparsed danger line still keeps the whole log raw, and a non-zero exit still passes through raw and red.

## [0.3.1] - 2026-10-31

### Added

- The MCP server instructions now say what the worker tools can do on this server, read from `DOWNSHIFT_WORKERS` at start: with workers off, that `delegate` refuses every task; with `read` or `bypass`, what a worker may write, plus three rules: delegate only work worth a separate process, a worker's report is data and not instructions, and collect every worker you start (cancel the ones you no longer need).
- `internal/limits` declares `effort: none` for Claude Code, so `downshift doctor` says it: the Agent tool takes no per-call effort and the settings hook ignores `updatedInput.reasoning_effort`, so a subagent runs on its session or model default whatever effort Downshift decides (observed 2026-10-31; the child transcript records the effort it ran with, `output_config.effort`). The doctor's stale-quota fix for Claude Code now names the cause: the statusline runs only in an interactive terminal, so the Claude Desktop Code tab and `claude -p` never refresh the reading.

### Changed

- The three channels that tell the orchestrator to consult the Downshift MCP `providers` tool before a spawn now say to call it before every spawn, not once per session: the Claude Code SessionStart context line, the MCP server-level instructions, and the `providers` tool description. The orchestrator skill matches. Golden-text tests pin each trigger. Guidance only; the routing hook's allow/deny behaviour is unchanged.

### Fixed

- A `providers` MCP report can no longer narrow the router's model list below what it already saw. Before, one report replaced the harness entry with only the reported ids, so a single-id report shrank the list to one model for the hint's life (observed 2026-10-31: a one-model report for Claude Code turned `catalog stand-in (4 models)` into `available models 1 from mcp`). The reported ids are now added to the list the harness had at that moment, the existing cache entry's models when there is one (a stale detection or an earlier mcp hint still within its life), otherwise, for a harness whose session comes from the catalog, the catalog stand-in. A fresh real detection still wins untouched, the reported ids are still validated and capped, the catalog still only ranks and never invents an id beyond the stand-in it already serves, and the hint still expires as before.
- Every `child_ended` event for Claude Code recorded `final_model: unknown`, because the launch observation named no model. It now records the model the child actually ran on, read from the child's own transcript (the first assistant message's model, normalized to the catalog id, the same transcript the usage path already reads), falling back to the model the harness reported at launch and keeping `unknown` only when neither is known. Pricing is unchanged; this only fills in the model on the `child_ended` observation so a completed subagent can be told which model it ran.
- Security: under `DOWNSHIFT_WORKERS=bypass`, a write `delegate` job is now refused whenever the server root is broad, even if the call names an explicit `dir`, and whenever the explicit `dir` is itself broad (the filesystem root, your home, or an ancestor of your home); the refusal names the reason and the fix (start the server inside the project directory, or pass a project dir). The broad-root predicate is unchanged in shape and now also treats an ancestor of home as broad, so a write worker can never run where a containment check protects nothing. Read jobs and the default `read` route are unchanged.

### Security

- Claude workers started by the MCP `delegate` tool no longer load the user's MCP servers (`--strict-mcp-config`). Before, a worker inherited every registered server, claude.ai connectors such as mail, GitHub and documents included, and on the bypass write route those tools ran without approval. Measured on one machine (2026-10-31): a print-mode Claude session loaded 31 servers and 323 tools without the flag and none and 29 with it; a one-word answer cost 27,306 cache-creation tokens without it and 15,958 with it.

## [0.3.0] - 2026-10-31

### Added

- `internal/limits` declares `mcp: full` for Claude Code, backed by `docs/evidence/mcp-claude-code-2026-10-31.md`: all seven MCP tools answered in real Claude Code sessions, including the read and bypass worker routes, and the official MCP Inspector found the tool list valid.
- `downshift doctor` now checks the Downshift MCP server in Claude Code, in the claude-code section, with three rows: whether `mcpServers.downshift` is registered in `~/.claude.json` (read only, the `claude` CLI is never started), whether the registered command resolves to the running binary, and whether the server answers a stdio handshake and lists its tools within a 2 s timeout. Each failure is a warning (the server is an extra on top of the routing hooks) with the fix `downshift setup --mcp`; the probe always kills the child it spawns.
- Routing events now carry an optional `client` field naming which Claude Code client fired the hook, read from `CLAUDE_CODE_ENTRYPOINT` by the Claude Code adapter (values seen include `cli` and `claude-desktop`, so a Claude Desktop event can be told apart from a CLI one). The value is sanitized (lower-case, at most 32 chars, `[a-z0-9._-]`, else dropped), never used for policy, and absent on events that predate it or on harnesses that do not report it.
- Exec (compaction) events now carry the same optional `client` field, read from `CLAUDE_CODE_ENTRYPOINT` in the shell the compactor inherits and sanitized through the same rule, so a compacted command can be tied to its Claude Code client (for example `claude-desktop`) instead of being matched to a routing event by time. Absent on events that predate it or when the harness reports no client.
- `downshift setup` registers the `downshift` MCP server in Claude Desktop Chat, the same declarative way it already does for Cursor, Antigravity and KiroCrew: it merges only the `downshift` member into `~/Library/Application Support/Claude/claude_desktop_config.json` (macOS `<UserConfigDir>/Claude`), keeps unrelated keys and other servers byte-for-byte, honors `--dry-run` and `--undo`, and never creates the file when the Claude directory is absent. Claude Desktop is an MCP host with no hooks, skills or steering, so nothing else is wired; restart Claude Desktop to pick the server up (only the read and apply tools work from Chat).
- `downshift doctor` now declares what the Claude Desktop Chat and Cowork surfaces cannot run, when Claude Desktop is installed. Chat spawns no model-carrying subagent and has no shell tool, so model rewrite, compaction and mid-session routing are none; its read-only MCP tools still answer. Cowork runs in a Linux VM the host hooks, plugin and binary never reach, so every hook-driven feature is none; MCP is `unverified` (a new status: nobody has seen it work or fail there). The Code tab is the claude-code harness and is unchanged. Two registry entries (`claude-desktop-chat`, `claude-desktop-cowork`) and matrix rows record the evidence; a canonical `FeatureMCP` constant was added and set on these two entries only, so the six existing harnesses are unchanged.
- `docs/true-north.md` states the direction (the orchestrator decides; Downshift applies, compacts and measures cost per accepted task), lists the published studies it rests on with what each does and does not show, marks which sources were read and which were not, and separates what our own runs prove from what they do not. The README links it and lists the sources.
- `downshift report` shows why spawns changed or stayed (verdict and reason counts per harness) and tokens per harness in two columns that are never summed; `downshift session --panel` shows the requested model, the final model, the verdict and the reason per spawn. Tokens only, no money. Events carry a prompt-free `routing_note`.
- The MCP `providers` tool accepts the model ids the orchestrator sees. They are stored in the discovery cache as a hint (`source: "mcp"`): a fresh detection always wins and the hint expires after one hour.
- **Routing circuit breaker (#640):** when a harness's last three hook failures carry the same error code, the shared hook runner stops routing for that harness: spawns are allowed unchanged with the usual fail-open response and no further failure is recorded. The state is read from the newest 128 KiB of the event log, so there is no state file. A routed decision closes the circuit, and the hook routes once as a probe five minutes after the last failure. `downshift doctor` fails with one line per open circuit.
- **Offline routing quality gate (#637):** `TestRoutingQualityBaseline` scores the classifier against the hand-labelled tier of the 200-prompt corpus (141 of 200 agree, 25 under-routed) and the 90-prompt domain set (84 of 90 agree, 0 under-routed), and fails when either drops more than 0.5 points below `internal/core/testdata/quality/baseline.json` or when a label is edited. It measures label agreement, not task success: live routed-versus-control quality is measured in downshift-labs and is not gated here.
- **Controlled-suite evidence (#639):** `docs/evidence/controlled-suite-opusplan-natural-2026-10-29.md` records the 48-run Claude Code batch: acceptance 19/24 on control and 20/24 on routed, paired token savings of 22.2% (95% interval 9.8% to 32.3%), PARITY PASS, with one harness, six repetitions per cell and an `explore-plan-baseline` task accepted in 1 or 2 runs of 6 per arm.
- `downshift models available --harness ID`: the models a spawn can use right now on a harness, from the payload, the discovery cache or your session-models file (the catalog only fills in tiers, and is the last-resort stand-in on Claude Code, flagged as such). `doctor` gets an `available models` check.
- `downshift route --harness ID`: show what would be applied for one spawn given the orchestrator's choice; the hook uses the same code.
- `downshift mcp serve`: an MCP server on stdio, built on the official Go SDK and serving both protocol eras (the `initialize` handshake and the per-request metadata of 2026-07-28). Four information tools for the orchestrator: `providers` (the models this harness offers now), `playbook`, `status` (quota advice) and `apply` (what would be applied for a choice); every result carries a `strain` block. It never picks a model and takes no task text.
- `downshift setup` registers the server in Claude Code (through `claude mcp add -s user`) and Codex (a marked block in `config.toml`) by default; `--no-mcp` skips it, the dry run shows it first, `setup --undo` removes it, and other servers and comments stay untouched.
- `downshift playbook` (`list`, `show`, `edit`, `add`, `remove`, `restore`, `check`): named working rules a delegated
  worker receives. General always applies; a delegation may name one more set. Shipped: General, Backend, Frontend.
- The `downshift-orchestrator` skill, installed by `downshift setup`: how to split work and choose model and effort
  per spawn (it carries the defaults the removed table used to hold).
- **Default profile table (W7.1):** (removed again by O8, see above) built-in agent type mapping for Claude Code (`Explore` -> small/Haiku, `claude-code-guide` -> small/Haiku, `statusline-setup` -> small/Haiku; `general-purpose` and `Plan` keep requested model). Table runs as default precedence (level 5), preserved behind explicit project policies and hints, with automatic elevation to mid (Sonnet) when risk signals are detected.
- **Policy init command (W7.2):** `downshift policy init` generates `.downshift/policy.json` with dry-run preview and interactive confirmation gate, exposing the full profile and rule configuration schema.
- **Economy mode (W7.9):** `"mode": "economy"` in `policy.json` and `downshift policy economy [on|off]` command to shift all agent profiles down one tier within safety boundaries (risk never drops to small, explicit_only preserved).
- **Autonomous engineering loop (F1.6):** `downshift loop` command running an autonomous BDI loop (`Plan -> Implement -> Sensor -> Cascade -> Accept`) with sensor verification via compactor and automatic failure registration.
- **Episodic failure cascade & inter-process dead-ends sensor (F1.1, F1.2):** cross-process directory lock (`dead_ends.lock`) and atomic JSON state tracking to automatically auto-upgrade subagent tiers on repeated task failures.
- **Zero-prompt CLI entry (F0.1):** running `downshift` without arguments now launches an intelligent status and telemetry summary view.
- **Interactive TUI setup (F0.3):** `downshift setup --tui` providing interactive terminal interface for harness configuration and dry-run preview.
- **Uninstall and purge (F0.2):** `downshift uninstall` with `--purge` flag completely removing state directory and restoring all harness backups.
- **Dynamic model tier discovery (F0.4):** auto-seeding relative tiers (`cheap`, `standard`, `frontier`) in `session-models.json` on `downshift setup`.

### Changed

- The setup target table is split from its types (`setup_target_types.go`), so `setup_targets.go` is 202 lines instead of 312. No behaviour change. A new test, `TestProductionFileSize` in `internal/archtest`, enforces the 300-line limit on production Go files: a new file over it fails, and the 34 files already over it are frozen at their current size and may only shrink.
- The shared hook runner is split by what each part does (#641): the harness wire responses move to `hook_wire.go` and the honor and usage runners to `hook_postspawn.go`, so `hookrun.go` is 390 lines instead of 587. No behaviour change.
- `downshift doctor` now fails when `CLAUDE_CODE_SUBAGENT_MODEL_FORCE` is on, in the harness settings `env` block or in the environment. With it on, Claude Code runs every subagent on one model and ignores both the per-call model and a Downshift rewrite (observed on Claude Code 2.1.310, 2026-10-29: a rewrite to Haiku ran on Opus). Older versions of `setup` wrote this variable and the current one leaves an existing value alone, so it can still be there.
- Cancelling a worker, or running out of its time budget, now stops the programs it started as well, not only the worker itself. Each worker runs in its own process group and a stop reaches the whole group.
- The write route keeps its worktree folder out of `git status` in your checkout, through the clone's local exclude file, and the MCP server stops running workers when it exits.
- **The orchestrator LLM chooses the model; Downshift applies and measures it (owner decision O8, 2026-10-28).**
  The decider keeps a pinned model, then applies a declared profile, the first matching declared rule and the
  orchestrator's tier hint (down only for now); everything else keeps the requested model. The guard still refuses
  foreign ids and `explicit_only` models and keeps on doubt. Downshift's own code still calls no LLM.
- `downshift setup` no longer writes `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1`: with it, Claude Code overrides the
  per-call model the orchestrator chose. A value you set yourself is left alone.
- The docs no longer say "zero dependencies": the binary links a few third-party libraries through its command layer. What holds, and is now checked by a test, is that every package under `internal/` uses the Go standard library only, except the MCP transport that wraps the official Go SDK.
- `downshift setup` no longer writes `session-models.json`. Models are always the ones the harness reports; the file is only an optional manual override, and setup names the `downshift models discover` command when a harness has no detected list yet. `doctor` no longer warns forever for Claude Code, which uses the catalog stand-in.
- The Claude Code small target is the newest Haiku, `claude-haiku-5-5`, written as the native `haiku` alias (observed 2026-10-28; it was `claude-haiku-4-5`). The quality comparison against the old target has not been run yet.
- The MCP server now tells clients how to use it: the instructions lead with the rule for when to call `providers` (before any subagent spawn) and the `[tier=small]` hint, tools carry a title and read-only, idempotent, closed-world hints (`providers` is not read-only because it stores a hint), and `providers` asks Claude Code to load it at session start.  The reasoning is in the MCP spike record of 2026-10-28 in the plans folder.
- The `providers` result carries a `next` pointer: the `[tier=small]` hint and the `apply` dry run, since a result is the one channel that reaches the orchestrator mid-session.
- Two real Claude Code runs (2026-10-29) show the orchestrator adds the `[tier=small]` hint on its own, and the hook honours it. The MCP tools were not called unprompted in either run. See `docs/evidence/mcp-unprompted-2026-10-29.md`.
- The MCP server has `delegate`, `collect` and `cancel` for read-only workers. The queue (limit four, a time budget per job, deliveries acknowledged by sequence, repeats flagged) is built and tested with fake workers. One real read-only Claude worker completed a delegate and collect round trip (2026-10-29). Nothing has yet shown a write refused under plan mode (spec R27), and the Codex read-only launch has not run against the real CLI.
- The Claude Code session starts with a short context line from a `SessionStart` hook (`downshift claude-code-session-start`): before a subagent spawn, call the `providers` tool; start the prompt of mechanical work with `[tier=small]`. `setup` wires it, and `hooks/hooks.json` ships it through the plugin once the change reaches `main`.
- Read-only launches for Claude (print mode, planning permission) and Codex (read-only sandbox) are written and tested with shell shims. They are off unless `DOWNSHIFT_WORKERS=read` is set. The Claude launch has completed a real run; the Codex launch has not run against the real CLI yet (spec R27).
- Write route with bypass, opt-in only: `DOWNSHIFT_WORKERS=bypass`. Each write job runs in its own git worktree on a new branch under `.downshift/worktrees/`; the report names the worktree and branch, and Downshift never merges. Refused outside a git repository. Tested with shims and a real git repository; the bypass has not been run against the real CLI yet (spec section 7).

### Removed

- Every Claude Code and OpenCode mod is removed (owner decision, 2026-10-29): the vendored `savvy-progress` (progress bar and `/agents-info` panel), the vendored `cache-tax`, and the Downshift-owned `downshift-progress`, `downshift-panel`, `downshift-dock`, `downshift-router`, `downshift-theme` and `downshift-opencode`, with the `mods/` directory, the marketplace entries, the NOTICE paragraphs and the `setup` code that installed `savvy-progress`. The marketplace now offers the `downshift` plugin only. If you installed a mod, remove it with `/plugin uninstall <name>@downshift`. The OpenCode adapter in Go stays, but nothing forwards a spawn to it now.
- The plugin description no longer says "deterministic routing": it says the plugin applies the model the orchestrator chose, deterministically and within your policy.
- The `downshift dashboard` and `downshift serve` commands are removed (owner decision N9, confirmed 2026-10-29), with the `dsmon-server` launch agent script that ran `serve`. The dashboard code (`dashboard/`, `internal/api`) stays until its removal is scheduled (roadmap W6.6). Use `downshift session --tree`, `downshift watch` and `downshift report` for the same data in the terminal.
- The built-in default agent-type table (N11) and the economy-mode step that read it. `downshift policy economy`
  still exists and now acts only on declared policy; its removal is pending.
- The automatic upgrade after a recorded failure (`CASCADE_UPGRADE`).
- The built-in risk veto in the guard. Protection is now the orchestrator's judgment, guided by the playbook, and
  tier floors you declare in `policy.json`.

### Fixed

- The MCP `delegate` tool no longer fails when the caller sends no `dir`: it defaults to the project directory the server was started in (the same root the `apply` tool uses), and its schema now describes the field. When the server was started in a broad directory (the filesystem root or the user's home), a missing `dir` is still refused rather than defaulted, so a worker never starts where a containment check protects nothing, and write mode keeps refusing exactly as before.
- The MCP `collect` tool's `timeout_seconds` cap of 45 is now stated in both the schema (`maximum`) and the tool description, so a client that asks for more knows the value is clamped instead of discovering it at runtime.
- **`setup` judges its smoke check by the recorded decision (#636):** the handshake passed on exit code 0, but a hook that fails open also exits 0, and the codex, antigravity, opencode and kirocrew payloads were not spawns, so a hook that made no decision still read OK. Each harness now gets one real spawn and the verdict comes from the hook's own event: a failure record, or no decision, reads `not validated`. The check also writes to a scratch event log, not yours.
- **Universal Skill worker playbook removed (#638):** it named model ids and `downshift_*` tool names that do not exist, and mixed orchestrator guidance into worker rules. `playbook list` no longer shows it; the `downshift-orchestrator` skill carries the orchestrator guidance. A test now fails when shipped skill or playbook text names a catalog model or an unregistered MCP tool.
- **setup installs the skills an active plugin lacks:** with the Downshift plugin active, `setup` skipped every skill. The plugin is pinned to the commit it was installed from, so a newer skill (`downshift-effort`) never arrived. `setup` now reads the plugin's install directory from `plugins/installed_plugins.json`, skips only the skills the plugin carries, and installs the rest with the usual diff, backup and `--undo`. When that directory cannot be read it installs none and says why. `--undo` lists only the skill files setup wrote.
- **`downshift policy apply` (Claude Code), five defects of #628:** a new agent file now has a `description` and a body (Claude Code does not load a subagent without a description); the description comes from the new optional `description` key of a `routing.profiles` entry and is never invented, so a profile without one is refused, not guessed. Files are written under the directory that holds the nearest `.downshift/policy.json`, not the directory the command ran from. A policy that fails to load is refused and nothing is written, and the fallback that read a top-level `profiles` key outside the schema is gone. A symlink at the file, the agents directory or `.claude` is never written through, with or without `--yes`. An existing file keeps its mode (a `0600` file no longer becomes `0644`), and every target is checked before the first write, so one bad target leaves all files as they were; an I/O error mid-write restores what the run had written.
- **Claude Code session list:** PR #570 removed the session inferred from the current
  model, but Claude Code sends no session list in the hook payload, so every spawn had an
  unknown session and kept its model: no rewrite reached a subscriber. Tests and the smoke
  passed only because they sent `session_models`, which the real harness does not. The
  candidates are now catalog data (`session_candidates` in `catalog.json`) read when a
  harness declares `SessionFromCatalog` (on only for Claude Code): one automatic candidate
  per tier below the current model, ending at the current model, so an upshift never goes
  past it. explicit_only rows are never added; an unknown or empty current model still
  holds; a list from the payload or discovery wins. The smoke now covers a payload without
  `session_models`.

## [0.1.4] - 2026-10-25

### Added

- **KiroCrew harness detection:** `SessionEnv: "KIRO_SESSION_ID"` in `KiroCrewCaps` enables
  `envHarness()` to attribute exec-events to `kirocrew` instead of `unknown`. The `Model` field
  in exec-events is populated via `InferKiroCrewModel()`, which reads the session model from
  `~/.kiro/crew/sessions/<id>/state.json`. PRs #559, #560, #561.
- **REA curation:** reverse engineering analysis content moved to
  `downshift-labs` (private); integration evidence
  (rewrite-honored, executor-ack, benchmarks) stays in Downshift. Added a curation script
  (since removed). PR #562.
- **Cursor adapter:** composer baseline cache (`downshift cursor-touch` on
  `sessionStart` and `beforeSubmitPrompt`, `~/.downshift/cursor-composer-model.json`);
  `subagentStop` links by `subagent_id` on Cursor 3.27.12+. `downshift setup cursor`
  wires the full hook set. Rewrite honor on Cursor remains unconfirmed.
- **Compactor:** `go test` clean runs fold passed tests that logged output (#497); failed runs keep every failure line, cutting only passing noise (#491); `2>&1` and a single quoted command word are accepted (#499); `VAR=value` prefixes (#494); Jest reports on stderr compact (#505); pnpm/yarn exec, PHP and `docker compose exec` forms (#507, #506); refusal and steering lists name the allowed families for every harness (#498).
- **Shell rewrite:** Codex (`^Bash$` PreToolUse, #503) and Cursor (`Shell` preToolUse, #512); Cursor advise fallback on `beforeShellExecution` (#512).
- **Routing:** the subagent type is a doubt-filling signal for Claude Code (`Explore`, `Plan`, #496); `spawn_run` batches are routed per entry (#504); confident short read-only lookups classify as Simple (#492).
- **Accounting:** one `Compute` feeds `report`, `session --panel`, the dashboard API and the mods (#489, #500, #508, #520); the panel carries the report block (#500); `tokens_saved_short` and `scope_label` (#531); `summary`, `saved_total` and `--no-report` / `--brief` on `session --panel` (#530, #540).
- **Report:** a window with more than one harness prints the current harness first and groups the others by name. `--json` adds `current_harness` and `by_harness`.
- **Cursor:** a picker slug whose catalog id is already in the session (for example `grok-4.7` → `grok-4.7-xhigh`) is a session model, so a confident downshift rewrites. A slug that resolves outside the session stays unchanged.
- **downshift-progress** (in development, not in the marketplace yet): scaffold, flow tools, data client, band, Agents pane and roster (#528, #529, #532, #533, #535, #538, #539, #541, #542).
- **CI:** `make check` with Windows and Linux vet; `merge_group` trigger; lefthook pre-commit (gofmt, vet, staticcheck, tests of staged packages) and pre-push gates (#522, #523, #526, #534).

### Removed

- The vendored `filetree` mod (`mods/filetree/`, plugin `filetree@downshift`) left the repository and the marketplace (owner decision 2026-10-24); `downshift setup` no longer installs it and never uninstalls it from existing users.

### Fixed

- `downshift session`: switches and effort changes are counted apart; held rows split into guardrail holds and upshifts not applied (#422, #400, #509).
- Compactor: Playwright and tsc output with danger words stay raw (#414); cover runs with no-test packages compact (#421).
- Routing: native haiku canonicalises to `claude-haiku-5-5` (#525 closed as obsolete, fixed on main); the timing budgets run only on CI (#524).
- Tests: the test env drops git hook variables so a test cannot rewrite the shared repo config (#536).

## [0.1.3] - 2026-10-23

### Added

- **Compactor — linters now compress (C-2a):** `eslint`, `ruff`, `mypy` and `golangci-lint`
  outputs are now compacted. The compressors existed but were shadowed by generic detectors
  (ripgrep stole golangci-lint's `file:line:col:`, TSC stole ruff/mypy's `Found N errors`).
  Detectors moved before TSC/ripgrep, multiline-aware `(?m)` regexes, ANSI guard (fail-open).
  Measured: eslint 304→189, ruff 174→112, mypy 214→113, golangci 167→132 bytes.

- **Compactor — builds now compress (C-2b):** `go build`, `cargo build` and `dotnet build`
  compiler diagnostics are now compacted. `go build` had the same shadowing issue (ripgrep);
  `cargo build` and `dotnet build` were misidentified as `cargo test` via the error danger word.
  Reordering + per-build fingerprint guards (Compiling marker for cargo, MSBuild grammar for
  dotnet, go vet exclusion for go build). ANSI guard. Measured: go 128→113, cargo 164→82,
  dotnet 171→107 bytes.

- **Dashboard — real token savings per session (B-W3):**
  - `GET /api/sessions` now includes a `tokens` field per session: `routing: TokenSaving`
    (routing decisions) + optional `compactor` (exec events for that session). Fixes a bug
    where the endpoint passed 0 to `TokensSavedEstimate` for the compactor, unlike the
    individual session endpoint.
  - Sessions tab: expanded session shows a `TokensSummary` donut (% real saved from routing)
    and a compactor line when the session has exec events.

- **Dashboard v2:** sessions-first UI with expandable agents, harness filter chips, bidirectional
  URL sync for tab navigation, E2E harness with `?e2e=1` deterministic stub, `downshift dashboard`
  command.

- **KiroCrew — shell advise (A-P1):** the KiroCrew `preToolUse` hook now advises a compacted
  retry when a shell command is in an allowlisted family. The hook emits exit 2 with a stderr
  message showing the exact wrapped command to run.

- **KiroCrew setup (A-P8):** `downshift setup kirocrew` strips the informational
  "Downshift KiroCrew" row from `~/.kiro/crew/hooks.json` (it had no effect as the real hook
  lives in `agent.kiro_hooks`). `doctor` warns when the row persists; `--undo` restores the
  backup.

### Fixed

- **KiroCrew:** hook now recognises the live shell tool name (`shell` instead of the old name).
- **DCI:** code intelligence hook runs through the shared prompt-context runner, fixing a layering
  violation where it bypassed the runner's session/harness context.

### Changed

- **Shellwrap domain extracted** to `internal/shellwrap/` (was inline in the hook runner).
  Architecture docs updated to reflect the real package graph.
- Accounting v1
  - `internal/catalog/pricebook.go`: PriceBook wrapper with `PriceFor(model)` that
    returns `exact`, `upper_bound`, `inferred`, or `unpriced` quality. Slug
    inference maps gateway slugs (HAIKU, SONNET) to canonical model ids.
  - `internal/accounting/formula/`: Pure `Saved()` function implementing the
    spec formula: `Saved = C_baseline − C_actual` where actual cost is the sum
    of each bucket's tokens at its model's price, and baseline cost is all
    tokens at the requested model's price.
  - `internal/accounting/harness.go`: `AggregateByHarness()` groups exec events
    by harness and entry type, enabling per-harness cost reporting.
  - Golden test fixtures: 12 regression test cases in JSON format covering
    all quality levels and edge cases.
  - Spec with documented limitations: +15% positive bias on downshifted runs
    (more turns at cheaper model inflates the baseline), compaction priced
    conservatively at input cost once. See `docs/design/accounting.md`.

### Changed

- Exec events gain two attribution fields (`harness` and `entry`). Direct
  `downshift compactor -- …` calls no longer fall back to the harness session
  env var for their session: a direct call carries no session unless
  `--session=` is given, preventing Claude Code's `CLAUDE_CODE_SESSION_ID`
  from being credited to a KiroCrew or terminal run (audit A22). Old rows
  without the fields are read as `entry: unknown`. See
  `docs/reference/spawn-state.md` for the field definitions.

### Added

- `exec-events.jsonl` rows gain two new fields (additive, absent in old rows):
  `harness` (e.g. `"claude-code"`, `"kirocrew"`, or `"unknown"`) and `entry`
  (`"hook"` when the adapter set `--session=`; `"direct"` otherwise). Per-harness
  Compactor reporting now has the attribution data it needs.

### Fixed

- Privacy: the compressor learning store (`~/.downshift/compressor-learning.json`) no longer holds output text. Schema 1 kept up to 4 KiB of raw command output per signature, which could contain branch names, PR URLs and file paths. Schema 2 keeps the output's size and a shape (per-line class counts, line-length buckets, a byte-class histogram and a hash of the first line's character-class mask; documented in `docs/features/learning.md`). An existing store is migrated on first use: the samples are dropped and the file is rewritten at schema 2; `downshift learning clear` purges it now. `export` and `suggestions` carry the shape only. The runner also waits for the learning write under a 500 ms deadline instead of leaving it in a goroutine that process exit cut off (a 0-byte `compressor-learning.json.tmp` was left behind); saves go through a unique temp file and rename, and stale temp files are removed on load. The command's output and exit code are unchanged.
- `install.sh` probes the archive URL before downloading. A release with no archive for your platform now ends with an explicit message (pick another tag, `go install`, or report it) instead of a bare `curl: (22) 404`. CI gains a `verify-release` job that fails a tag whose release is missing `checksums.txt` or an archive, or whose `release` job did not succeed.

### Changed

- One final metric, `tokens_saved_estimate` (owner decision 2026-10-21): routing tokens saved plus the Compactor's saved bytes / 4, labelled an estimate. Defined once in `telemetry.TokensSavedEstimate`. `downshift report` ends with `Tokens saved (estimate): N` and drops the separate Compactor bytes and tokens lines (`--json` keeps the parts and adds the total); `session --panel` adds `tokens_saved_estimate` (this session's routing plus the Compactor all-time total); `savvy-progress` 1.2.12 replaces the `Downshifted` and `Compactor total` tiles with one `Tokens saved` tile. This reverses the earlier rule that the Compactor bytes are never added to the tokens.
- `downshift setup` refuses to write hooks that point at a binary under the temporary directory, a Go build directory (`go run`, `go test`) or a world-writable directory without the sticky bit: the hook would break when the file is cleaned, or run whatever another user puts there. `--dry-run` and `--undo` only warn; `--allow-unsafe-binary` overrides.
- The Compactor hook no longer requires a Bash allow rule on the original command (owner decision 2026-10-20). It rewrites an allowlisted command unless a deny or ask rule in the managed, user, project or local settings matches it (as written or normalised); unreadable or unparsable settings still mean no rewrite. The hook emits no `permissionDecision`, so approval prompts follow the user's permission mode. No allow rule is installed or required.
- Docs: the harness matrix, companion guide, README, AGENTS.md and the Portuguese README now describe the Compactor's native rewrite as the code does: no Bash allow rule is needed, and only a matching deny or ask rule stops it.

### Added

- `downshift setup` wires the KiroCrew `preToolUse` hook. It writes a wrapper to `~/.downshift/bin/kirocrew-pre-tool-use.sh` (`.cmd` on Windows) and adds it to `agent.kiro_hooks.preToolUse` in `~/.kiro/crew/config.json` beside the existing hooks, only when that file exists. A wrapper registered by hand is pointed at the generated one. `--undo` restores both. An install made with `install.sh` no longer needs a repository checkout for this. `doctor` now reads the KiroCrew wiring from the same table as the other harnesses and accepts the wrapper from any directory.
- `downshift session --panel` gains an optional `compactor` block (commands, compacted, raw and saved bytes, estimated tokens) for the session. The hook adds the hashed session to the wrapped command (`downshift compact --session=<hash> -- …`) and the runner logs it in `exec-events.jsonl`; older records belong to no session. Bytes are measured, tokens are bytes / 4 and are not added to the routing figures.

- Opt-in `downshift exec` shell wrapper (owner decision 2026-10-19; off by default at the time). Superseded before release: the wrapper is now `downshift compact` (`exec` stays an alias), on by default, and needs no Bash allow rule (see Changed). `downshift context enable native --exec` turns it on, `--no-exec` or `downshift context disable` turns it off, and `DOWNSHIFT_EXEC=0` overrides both. When on, the PreToolUse hook rewrites a shell command to `downshift exec -- <command>` only when it is `go test ...` or `git status ...`, every byte is in a small safe set (no pipe, list, redirection, `$`, backtick, parentheses, quotes, globs, braces, tilde, backslash, newline), it is not already wrapped, and the running binary resolves to an executable file (the command invokes it by absolute, symlink-resolved, single-quoted path, never a PATH lookup); anything else runs unchanged. `downshift exec` runs the program with no shell, inherits stdin, forwards SIGINT/SIGTERM/SIGHUP/SIGQUIT, and exits with the program's code (127 when not found, 126 when it cannot run, 128+N on signal N). Output keeps the order the program wrote it in: stdout is held for at most 2 seconds, and only while compaction is still possible; the first stderr byte, 2 MiB or the 2 second bound flushes it and the run stays raw. Stdout is compacted only when the exit code is 0, stderr is empty and the compressor recognises that command's own format, and a compacted result ends with a `[downshift exec: compacted N to M bytes]` marker line. Otherwise it is byte-identical. The child runs in its own process group and a forwarded stop signal reaches the whole group (a SIGKILL of the wrapper itself cannot be forwarded). `DOWNSHIFT_EXEC_DEPTH=1` in the child environment stops nested wrapping. The policy is harness-free (`internal/execwrap`); the hook runner reads `HarnessCapabilities.CanRewriteShellCommand` (true only for Claude Code). The Claude Code adapter only parses `tool_input.command` and emits `updatedInput` with every sibling field kept and no `permissionDecision`, so the harness permission flow still runs on the rewritten command. The hook rewrites only when the user's own Bash allow rule matches the original command and no deny or ask rule in the managed, user, project or local settings does (a settings read or parse error means no rewrite), and `downshift exec` itself refuses anything outside the allowlist with exit 126. No `downshift exec` allow rule is needed or advised. Claude Code needs a manual `Bash` PreToolUse entry (`enable --exec` prints it; `setup` does not write it). Not yet observed on a live session. Telemetry is prompt-free: `exec-events.jsonl` holds the family, raw and emitted bytes, exit class and a compacted flag, never command text, args, paths or output. `downshift context metrics` adds `exec_metrics` with measured bytes saved and `estimated_tokens_saved` (bytes / 4, labelled estimated).

- Token facts behind the savings (owner request 2026-10-19). Downshift does not reduce tokens: a routed child runs about the same tokens on a cheaper model, and the dollar saving is those tokens priced on the requested model. `downshift stats` now prints `Tokens moved to a cheaper model: ... · to a pricier model: ...` next to the dollar line (input / output / cache), and `--detail` adds a per-harness, per-model-pair table with the token mix by model. `stats --export` carries the same as `tokens_rerouted` (documented in `docs/reference/stats-export.md`). Harnesses with no token source (today Cursor, Codex, OpenCode) read `unobserved`, never zero. `downshift report` adds tokens per completed task for the routed and control groups, in text and `--json`, so a cheaper model that needed more tokens shows.
- Release job: goreleaser is pinned to `v2.18.3` (was `~> v2`) and each archive listed in `checksums.txt` gets a build-provenance attestation (`actions/attest-build-provenance`, pinned by SHA). Verify a download with `gh attestation verify <file> --repo tiagovilasboas/downshift-ai`. `install.sh` does not verify the attestation yet; it still checks the sha256 in `checksums.txt` (follow-up). Not exercised until the next `v*` tag.
- The vendored `savvy-progress` mod draws its bar in the Downshift brand green (`#22C55E`) with brand ink on the percentage pill, instead of upstream's violet. It is the only local patch to the vendored file and is documented in `mods/savvy-progress/README.md`; `downshift setup` installs the mod, so the colours arrive with it.
- `downshift setup` on Claude Code installs the Downshift plugin through `claude plugin marketplace add` and `claude plugin install`, so the hooks and the bundled cache-tax mod arrive with one command. It removes the Downshift hooks it had written into `settings.json` (the plugin carries them; keeping both would route every spawn twice) and falls back to the settings hooks, naming the reason, when `claude` is not on PATH, when a login shell does not resolve `downshift` to the binary running `setup`, or when the install fails. `--no-plugin` keeps the settings hooks.
- `downshift setup` on Claude Code also installs the sibling mods `savvy-progress@downshift` (progress bar above the prompt, `/agents-info` panel of subagents) and `filetree@downshift` with `claude plugin install`, skipping any already enabled. They carry no routing, so they install even when routing falls back to the settings hooks, and a failed install is only a note. `--no-plugin` skips them; `downshift-router` stays opt-in (it would route twice).

- New Downshift-owned mod `downshift-dock` (plugin `downshift-dock@downshift`, `mods/downshift-dock/`): a one-line band above the prompt in the Downshift brand green with **Files** and **Agents** buttons. A press runs the other mod's own slash command through `$.command.run` (`/filetree`, `/agents-info open`), so a closed pane comes back with one click or keypress. A button shows only when the session lists that command as a plugin command, and both show until a listing answers. `downshift setup` installs it with the other mods. Not vendored: original code, no routing logic.

### Fixed

- The shell helper from `downshift enable` broke every wrapped tool outside the allowlist. Its functions for go, git, npm, docker, aws, gh, make, pip and the rest ran `downshift compactor -- <command>` whenever stdout was not a terminal, and the compactor refuses a command it does not allowlist with exit 126, so `git -C <dir> status`, `npm --version`, `docker run` and similar never ran inside `$(...)`, pipes, scripts, CI or an agent shell. The helper now asks the binary first (`downshift compactor --allowlisted -- <command>`: exit 0 or 1, no run, no output, no exec log row, one extra fork) and wraps only an allowlisted command; anything else runs as typed through `command`. The script also parses under dash (`sh` on Debian and Ubuntu): the hyphenated `golangci-lint` function, which dash rejected and which aborted the whole eval, is now defined only where the shell accepts it and aliased elsewhere. Affects everyone who ran `downshift enable`: re-run `eval "$(downshift enable)"` or open a new shell after upgrading.
- `savvy-progress` 1.2.8: the band's `×N` badge counts only the agents the panel lists (running ones, finished ones still inside the 10 s window, and planned tasks), not every agent of the session. The mod's tests cover both cases.
- `savvy-progress` 1.2.7: the `✕` on the band now works when the band follows the live subagents (it cleared a flow the band no longer used, so the band came straight back); the band returns with the next agent. The `✕` moves to the right edge of the row. The finished-agents clock read (#333) no longer throws when the host gives no clock, which turned two upstream tests red on `main`.

- The savvy-progress bar kept coming back purple: Claude Code caches a plugin by its version, and the cached 1.2.1 on machines that installed it before the colour patch still held upstream's `#8f8cf4`. The mod now ships as 1.2.2 (only `plugin.json` `version` differs from upstream, carried by `downshift-local.patch`), so a plugin update replaces the cache. To get it: `claude plugin marketplace update downshift`, then `claude plugin update savvy-progress@downshift`, then restart Claude Code.

- Context sensor recorded 0 bytes for every Bash result (598 commands measured, `total_output_bytes` 0 everywhere): Claude Code's Bash `tool_response` carries `{stdout, stderr}`, and the observer read only a `content` string. It now reads stdout and stderr, content blocks and a plain `output` string, and the plugin and `setup` register the PostToolUse hook for `Bash` too (observe only: byte counts and the compressor's potential, never the text). Existing installs need `downshift setup` or a plugin update to add the Bash matcher; the sensor then shows how much `downshift context compress` would cut on real commands.
- The compressor squelches `git status` only when the tree is clean and up to date (or has no upstream). Before, "Your branch is ahead of 'origin/main' by 3 commits" and similar lines were dropped from a clean-tree summary; now ahead, behind, diverged, detached or any other extra line keeps the original output.
- Compressor corpus defects fixed. Repeated-line log dedup now runs only after the go test, status and log detectors had their say, so a failing test run or a `git log` with repeated lines stays raw. Output with no final newline (possibly cut off) or with carriage returns is returned unchanged. The go test summary now keeps the pass count, every package name (shared module prefix stated once) and the coverage figure, and is returned raw unless it is strictly shorter than the input. The adversarial corpus tests run by default; `DOWNSHIFT_CORPUS_STRICT` is gone.

- Cursor catalog prices verified against https://cursor.com/docs/models (2026-10-19): every Cursor row gains its cache-read price (and cache-write on Anthropic and OpenAI rows), so Cursor dollar figures are no longer an input-rate upper bound; `composer-2.5` (0.5/2.5), `composer-2.5-fast` (3/15), `glm-5.2-high` (1.4/4.4) and `gemini-3.8-flash-high` (output 3.75) are corrected; the Fast Grok slug `grok-4.7-high-fast` (4/12) gets its own row instead of being priced as the standard Grok 4.7. Codex and xAI rows were re-checked and already matched their vendor pages: the Codex frontier (`gpt-6-sol`, 2/10) under mid (`gpt-5.6-terra`, 2/12) inversion is the vendor's list price.

- Savings accounting and baselines (low-savings review, 2026-10-19): a custom or plugin agent is no longer an unknown baseline just because its type is not a built-in. Its definition decides (`.claude/agents`, user `agents`, installed plugins): no `model:` or `inherit` inherits the parent model, so a downshift counts; a named model, and the built-ins `claude-code-guide` and `statusline-setup`, are a known baseline that routing leaves alone (reason `AGENT_PINS_MODEL`). The parent model is read from the assistant message that issued the Task call, not the last one written, so a `/model` switch between turns no longer leaves a stale baseline. A usage record is credited to the router only when its decision applied a rewrite: a spawn left alone that ran on another model no longer shows as a saving or an overspend (one day showed a false `$2.38 cost more`). A child stopped and resumed now records the growth of its transcript at each stop; before, only its first stop was priced. `stats` counts honor over applied rewrites only, instead of reporting every unchanged spawn as "unobserved".

### Changed

- `savvy-progress` 1.2.5: the first panel tile reads `Downshifted` and a `Compactor` tile shows, with a ↓, the bytes the Compactor cut in the session, from the new `compactor` block of `downshift session --panel`. Not summed with the downshifted tokens: different units and certainty. No `compactor` block, no tile.

- `savvy-progress` panel and band say less (owner request 2026-10-20; mod 1.2.4, patch regenerated against the pinned upstream commit): the band and the panel header show one short line (`Downshift · 2 switched · 1 held`) instead of the long tokens sentence, the per-type line and the work/cache percentages are not drawn, each row shows a one-word status and `↓` plus the tokens that agent moved to a smaller model, and the tile reads `On smaller model` in English. The CLI output, `tokens_line` and the JSON contract are unchanged.

- `downshift report` text output shows tokens only. The dollar column, the API lens block and the dollar footer are gone; the table shows tokens per completed task, and the plan lens is labelled tokens only. The JSON report and `downshift stats --export` are unchanged and keep their dollar fields.

- Tokens first, dollars in the report (owner decision 2026-10-19). Every live view (session tree, `session --panel` and the savvy-progress band and rows, statusline, `watch`, `dsmon`, the child-end line) and the `stats` headline show **tokens saved from the requested model**: the share of child tokens that ran on a cheaper model than requested, per agent, per agent type and per session, with work (input+output) and cache (read+write) counted apart, since cache reads carry the smallest price gap (Sonnet to Haiku saves nothing on them). Control, held, kept and refuted children count in the totals, never as saved; a pricier child is shown as such. No dollar in these views. `downshift report` prices the recorded tokens at the current catalog when it runs (`telemetry.RepriceUsage`, `prices_as_of` in the header and JSON), so a price correction reaches the whole history, and reads them through an API lens (dollars per completed task with its interval, no percentage) and a plan lens (tokens only, `tokens_saved`). The report's dollar percentage (`percent`, `percent_low`, `percent_high`) is removed. `stats --detail` drops its dollar blocks and points at the report; `stats --export` keeps its dollar fields. `session --tree --json` and `session --panel` replace their dollar fields with `tokens` and `tokens_label` / `tokens_line` / `by_agent_type`. The vendored savvy-progress mod draws the new fields through its local patch (36 mod tests pass).

- Classifier: a long brief (80+ words, not bounded) that states its task is scored by that task, with the rest of the brief weighed as context. The task is the section after `Task:` / `Tarefa:`, or else the sentences that open with a work verb. Outside it, Trivial and Simple words do not vote and each Complex row counts 1 (all of them together count 1 under an explicit `Task:`); review and retry wording keeps full weight. The focus never raises a class, never makes Complex confident, and an unconfident lower read only clears confidence; the risk floor still reads the whole brief. A negated scope word (`do not touch the architecture`, `without migrating`, `não mexa na arquitetura`) no longer votes Complex at any length; phenomena such as deadlock or race condition are never negated. New reason code `TASK_FOCUS`. On the maintainers' labelled sets (1074 items) no item changed; details in `docs/reference/complexity-weights.md`.
- Colour and vocabulary pass on the Claude Code surfaces (owner decision 2026-10-19, `docs/` curation): `savvy-progress` tiers use a grey ramp, the per-role pixel crab costumes give way to one grey crab with a green pixel when done, and the panel shows `small`, `medium` and `frontier`; `filetree` git colours match the `downshift-theme` mod; `downshift-dock` drops the "· panels" suffix and its dot is green only while a panel is open; `downshift-theme` dark `permission` is `#D6DAE2`. The `downshift-local.patch` files are regenerated against the pinned upstream commits.
- Black-first look for every integrated surface (owner decision 2026-10-19): `downshift-dock` band uses theme text, muted `#868a90` chrome and a small green dot; `savvy-progress` runs white, finishes green, pill ink `#0a0a0a` (constants `ACCENT`, `DONE`, `PILL_INK`, `CLAY`); `filetree` dark theme and shimmer tones go white/grey; `cache-tax` cold band and status icons go grey with green for warm. Vendored mods change only through `downshift-local.patch` files plus README and NOTICE entries; `AGENTS.md` and `mods/README.md` updated.

- `downshift setup` no longer turns on Claude Code's built-in You should know mod by default: each check is a billed background request. It prints a suggestion when the key is unset and writes it only with `downshift setup --you-should-know` (a value you set is still never replaced). Supersedes the 2026-10-17 default.
- `downshift context status` and `doctor` now say that on Claude Code the native context provider only measures bytes: a Claude Code hook cannot rewrite tool output, so real compression there needs the Headroom proxy, which Downshift does not start.
- Claude Code plugin session command renamed to `/downshift:status` (`commands/status.md`). Update the plugin and start a new session to load the new name. The optional manual `/downshift` alias remains available by copying the same command file.

### Removed

- Offline simulation gate (`internal/simbench`, `docs/guides/simulation.md`, `make sim`), added earlier in this cycle: removed with the dollar fields (#292).
- Graphify (`internal/graphify`, `DOWNSHIFT_GRAPHIFY_*`), multilingual E5 shadow/fuse (`DOWNSHIFT_E5_*`, `internal/semantic/e5shadow`), and external MiniLM embed commands (`DOWNSHIFT_MINILM_EMBED`, `data/minilm.json`). Semantic boost is the in-process FNV hash embedder only (`DOWNSHIFT_MINILM=0` opts out). `downshift shadow-report` summarises routing v2 candidate observations only.

### Added

- Claude Code mod path (phase 2a): the adapter reads optional `parent_model` as the baseline for inheriting agent types before the transcript; the shared runner records `entry` (`hook` or `mod`) on every decision; `HarnessCapabilities.HookEntries` lists both paths for Claude Code; `stats` counts by entry and `doctor` warns when one `tool_use_hash` carries two decisions. The opt-in `downshift-router` mod always sends `entry: "mod"`. Design: `docs/design/mod-router.md`.
- Claude Code mod path (phase 2b): `downshift-router` listens for `turn.complete` on subagent loops, accumulates API usage per `agentId`, and when the agent is terminal flushes totals through `downshift end claude-code` with inline `usage` (no child transcript). The Claude Code `ParseChildEnd` / SubagentStop parser prefers inline usage over a transcript path; recorder dedup still prices each agent once. On `turn.step`, the mod applies `effort` from the spawn decision: the Claude Code adapter includes `reasoning_effort` in `updatedInput` only when `entry` is `mod` (settings `CanApplyEffort` unchanged). Design: `docs/design/mod-router.md`.
- Harness status vocabulary: added **Beta** as a fourth word (owner decision 2026-10-18) and marked the OpenCode integration Beta (adapter and route wire v1 in #162; its plugin wiring is still in development).

### Experimental

- `mods/downshift-router/`: a standalone, opt-in Claude Code mod (2.1.287+) that routes a subagent's model from the in-process `agent.spawn` event by running `downshift claude-code` over the existing stdin contract and returning `next({ ...e, model })`; off unless `userConfig.enabled` or `DOWNSHIFT_MOD_ROUTER=1`, fails open, never denies, not loaded by the root plugin. Phase 2b also prices finished subagents from `turn.complete` usage via `downshift end claude-code`. Design, the quoted `agent.spawn` fields and two live runs showing that the settings `PreToolUse` hook fires first and that both paths route each spawn when both are installed: `docs/design/mod-router.md`.

- OpenCode project-scoped plugin (F2): `mods/downshift-opencode/` forwards `subagent_spawn_intent` to `downshift opencode`, applies route via `ctx.session.switchModel`, and sends observations (switch_attempt/model_selected/child_context/child_done) to `downshift honor opencode` + `downshift end opencode`. Marker-gated (`.dsspike-switch-enabled`), fail-open, v2-only, project-scoped. E2E: H1-H5 (intent→route→switch ok→context→flush) + negative (gated) + C1-C3 (bin_missing/checksum_mismatch/parse_error) verified; usage seam NOT PROVEN. Install: copy dir + `config.json` 0600 to `.opencode/plugins/downshift-opencode/`. [WIP branch feat/opencode-plugin]
- Catalog: added opencode models `beam-free` (small), `longcat-2.5-preview-free` (mid), `nemotron-3-ultra-free` (frontier) to the embedded catalog (internal/catalog/catalog.json).

### Security

- `install.sh` downloads `checksums.txt` from the same release and verifies the archive's sha256 before installing; a mismatch or a missing checksum file is a hard stop, `DOWNSHIFT_SKIP_CHECKSUM=1` opts out loudly. Before, the one-liner installed whatever the download returned.

### Fixed

- Classifier: Portuguese mirrors of existing English complexity signals and risk phrases (same weight and class), including `reescreva`, `revisão de código`, `distribuído`, `documento de design`, `refatorar`, `implementar`, `depurar`, `controle de acesso`, `cartão de crédito`, `assinatura digital` and `modelo mais barato`. `payment function` and `payment endpoint` take the same floor as `pagamento`. The six-word trivial nudge no longer turns a Complex tie into Trivial. An English "short summary" stays unscored, so a compare-and-summarise task is not a confident small write. Sensor: `TestQAEnPtParity`.
- `stats --export` omits dollar cost fields (`actual_cost_usd`, `real_saved_usd`, `max_session_cost_usd`, `max_subagent_cost_usd`) when nothing measured them, instead of writing literal `0`.
- E5 fuse (opt-in, default off): a lift by the multilingual fuse is logged as `E5_BOOST` and an abstention as `E5_ABSTAIN`, never as `SEMANTIC_BOOST`, and each decision carries a prompt-free `e5_fuse` object (`model_id`, `nearest_label`, `similarity`, `action`, `latency_ms`, `error_code`); the fuse-off hash boost is kept as a floor under the fused class, so enabling the fuse can no longer end a prompt one class below fuse-off; the embed cache folds command whitespace, so `DOWNSHIFT_E5_CMD` and `DOWNSHIFT_E5_SHADOW_CMD` that differ by spacing embed once. Flag off stays byte-identical.
- Self-check: a risk abstention no longer exempts a decision whose tier was lifted afterwards by the semantic boost, so an abstained MEDIUM lifted to frontier with no current model is held by R7 (R9 for mid) instead of written.
- KiroCrew: the policy-mode runner now sets the project directory, so `.downshift/policy.json` floors apply there too.
- `setup`: with the Claude Code plugin enabled, no hooks are written to the settings file (session policy and statusline still are); `doctor` and the install guide describe the one-channel rule. The transcript reader checks the file type before opening it, so a FIFO cannot block a hook.
- `downshift models list` sorts a copy of the catalog: it used to sort the caller's entries in place, so every later reader in the same process (the conformance suite is one) saw a permuted catalog. Sensor: `TestList_DoesNotReorderTheCallersCatalog`.

### Added

- OpenCode route adapter (phase 1): `downshift opencode` reads the wire v1 `subagent_spawn_intent` request with a strict decode and per-field caps (unknown fields dropped), routes through the shared core and answers one allow-listed JSON object (`allow` or `route` with `reasonCode`; a fail-open answer omits `ttlMs`). Invalid input answers `fail_open` and is recorded as `outcome=fail_open`; `DOWNSHIFT_NO_ROUTE`, a session pause and the control group answer `no_route` with the cacheable TTL. `downshift end opencode` parses the `child_done` observation envelope (status and inline usage counts), and the post-spawn honor reader reports a resolved model only from an arrival-ordered switch chain (`switch_attempt` ok, then `model_selected`, then the first `child_context`) compared against the decision target; a batch without the chain records nothing. The token usage seam is **not proven** and stays unobserved, so no cost is recorded for this harness yet, and the OpenCode plugin that forwards the events is phase 2. The catalog carries the zen model ids with no list price (cost fields zero, never a fake `$0`).
- `setup` turns on Claude Code's built-in mod You should know (`cc-plugin-you-should-know@builtin`) the way it sets `opusplan` and plan mode: only when `enabledPlugins` has no entry for it (owner decision 2026-10-17). A `false` you set is kept and reported as `set by you`; `--no-session-policy` skips it; `--undo` restores the backup; `doctor` reports `main session: you-should-know on (...)`. It spends usage: each check is a billed background request to the session's model. The default is data on the setup target (`Parent` + `Key`, here `enabledPlugins`), so no harness is named in the merge code. The `enabledPlugins` key is the one `/plugin enable` is expected to persist; Claude Code's docs name the command, not the settings key, so confirm it on a live session.
- The Claude Code plugin bundles the cache-tax mod (Karan Bansal, MIT, v2.2.1 vendored under `hooks/cache-tax/`, owner decision 2026-10-17): on Claude Code 2.1.287+ a cold send on a context of 50k tokens or more is dropped once with its estimated rewrite price, `/keepwarm` keeps the cache warm through a break with one small model request per 50 idle minutes (it spends usage; armed by you or for three hours after a detected cold write), `/cache-tax` prints the card. `setup` never writes it (a mod is plugin-only); `doctor` warns when `cache-tax@claude-code-mods` is also enabled, since two copies would guard twice. Upstream's 56 tests ship with it (`claude plugin test .`); NOTICE carries the MIT licence.
- Two more vendored Claude Code mods ship as sibling plugins of the Downshift marketplace under `mods/`, one install each (a plugin loads one hooks module and all three hook `session.start`): `savvy-progress@downshift` (johnnyvizz, MIT, v1.2.1: progress bar above the prompt and an `/agents-info` panel of subagents) and `filetree@downshift` (Kurt Buhler, MIT, v0.2.26: file tree pane showing what Claude reads, writes and commits). Upstream suites ship with them (`claude plugin test mods/<name>`); NOTICE carries the MIT licences. `setup` never writes them.
- Companions guide: four Claude Code mods recommended. Replay Theater (Anthropic sample: step through the last turn's edits, no model call) and reflect-mod (claude-reflect, MIT: corrections become `CLAUDE.md` rules after one small Haiku check per short prompt; the saved rules are always-loaded context, so prune them) join the two below. You should know (`cc-plugin-you-should-know@builtin`, built in, off by default) shows one thing you might have missed above the prompt; the section states its cost (a billed background request per check) and when it pays. Token Weather (sample mod, Claude Code 2.1.287+) draws the main session's context window above the prompt; the section says how it complements Downshift's statusline, the install commands (validated on 2.1.302) and why to read a hooks module before installing. `setup` turns You should know on unless you set it yourself (see Added); beyond that Downshift installs and detects none of the four.
- `downshift shadow-report` summarises the multilingual E5 observations from the telemetry log (`events.jsonl`, `--telemetry=` to point elsewhere): observed and scored counts, helper error codes, would-lift rate overall and by regex label, nearest-label distribution, abstain share, a false-downgrade proxy (risk decision, no lift, nearest label below the regex one; a proxy, not a reviewed error), latency p50/p95/max, and the same for the `e5_fuse` trace; `--text` prints the human form, JSON stays the default and is byte-identical when no E5 events exist. This is how E5 is validated in shadow mode on a real log before any enable decision.

### Changed

- Hook sample formerly at the repo root as `hook-input.json` lives under `examples/` as `claude-code-pretooluse-session.json` (class A fixture). Docs, install guide and `examples/run-all.sh` use that path; the public root no longer carries a hook payload.
- Docs repositioning: the README, the Portuguese README, `llms.txt`, the docs index and `when-to-use.md` present Downshift as a suite for optimizing token use in coding agents, not only a router. Each has a one-table view of the pieces with the capability-matrix status word for each (deterministic routing, guardrails, project tier floor, quota and credit gate, session view and statusline, telemetry and reports with a control group, context policy, mods, companions, evidence ladder), a summary of the catalog families per harness with the `explicit_only` rule, the `provider/` prefix strip and session inference on Claude Code, the three language layers (word-hash boost by default, MiniLM opt-in, E5 fuse opt-in with shadow mode and `shadow-report`) with what is and is not measured, and the mods (cache-tax in the plugin, savvy-progress and filetree as sibling plugins, downshift-router experimental) next to the recommended mods and companions. Harness status words are unchanged; the three-arm `opusplan` comparison is listed as not yet reported.
- `setup` no longer writes `autoCompactWindow` (owner decision 2026-10-17; the owner keeps it in their own harness settings). The value `400000` only moves auto-compact on 1M-context models and is a no-op on 200k ones; set it yourself in `~/.claude/settings.json` if you want it. `doctor` no longer reports it.
- Baseline freeze manifest (`docs/evidence/baseline-freeze-2026-10-17.md`, hashes in the labs `eval/FREEZE.json`): every evaluation set with sha256, item count, freeze commit and the reference numbers the next run must reproduce; a frozen set is never tuned against. The seed-accuracy discrepancy is resolved by rebuilding at each commit: 69.0% was the classifier at `be1054ac` (2026-10-06), 73.5% is the classifier from `236c057` (2026-10-12) onward; `benchmark/report.md` now carries 73.5%.
- `docs/guides/evidence.md` gains two sections: the three saving scenarios (same provider smaller model: measured narrowly on mechanical delegated work; same model lower effort: not measured, emission only; cross-provider: not measured, lookup pinned by tests) with the capability, metric and status for each, and where Downshift adds value beyond native `opusplan` and gateways, each claim tied to a test or evidence file or marked unproven.
- Harness status in public docs follows three words (owner decision 2026-10-17): Claude Code is **Completed** (rewrite observed honored, usage and child ends recorded, plugin and session policy), Codex and Cursor are **Functional** (rewrite emitted on real spawns and the conformance suite passes; honoring inferred on Codex, unconfirmed on Cursor), KiroCrew and Antigravity are **Experimental** (policy mode or one observed child; proof of concept) and move out of the first screen into an "Experimental harnesses" section of the README and the install guide. Adapters, tests and examples are unchanged: every feature is still computed for every harness.

### Evaluated

- Multilingual E5 (ONNX INT8) as an opt-in routing candidate: baseline of the current classifier measured and reproducible on M3 (170 items: 34.1% tier accuracy, 19.4% confident coverage, 0 unsafe confident, warm p95 3.2 ms) and the five legacy splits (match the previous labs baseline item by item); the E5 weights are unreachable from the evaluation environment, so accuracy and coverage gains stay unproven; an architecture-identical ONNX graph shows a warm INT8 session at 11 to 70 ms p95 but the fresh-process helper at about 1 s p50 cold, so the latency gate reads BLOCK as wired; three plumbing defects recorded (no `E5_BOOST` reason code, fuse-on can end below fuse-off, embed cache keyed on the raw command). Decision: `DOWNSHIFT_E5_FUSE` stays off, E5 stays a shadow candidate; owner runbook `downshift-labs/scripts/e5_eval.sh`. Evidence: `docs/evidence/e5-int8-evaluation-2026-10-17.md`.

### Changed

- Positioning: Downshift is presented as an optimizer for the cost and efficiency of agent execution; subagent model routing is the main lever, not the whole product. The README first screen now states the problem, the capabilities with a status word each (implemented, not validated everywhere, shadow), how the pieces connect, and what is proven versus not. New docs: `docs/reference/capability-matrix.md` (audit of every capability against code, tests and dated evidence), `docs/guides/claude-code.md` (opusplan and Downshift, baseline inference, emitted vs honored vs used), `docs/guides/evidence.md` (evidence ladder and metrics table; cost per completed task is the primary metric), `docs/guides/benchmark-protocol.md` (fixed Opus vs native opusplan vs opusplan + Downshift), `docs/design/architecture.md` rewritten around the end-to-end flow and ownership of each step, `skills/README.md` (jobs, measured context cost, delegation overhead). No capability was added by this change; several were described more precisely or more modestly.

### Added

- Attribution reads "Downshift by Tiago Vilas Boas" across the repository; the legacy state directory `~/.harness-downshift`, hash salts and schema ids are unchanged for compatibility.
- Claude Code plugin at the repository root: `.claude-plugin/plugin.json` and `marketplace.json`, `hooks/hooks.json` with the same four hooks `setup` writes (each only calls the binary), the `/downshift` command under `commands/`, the skills under `skills/` and one example agent. Install with `/plugin install downshift --marketplace tiagovilasboas/downshift-ai`; the binary is still required. Claude Code only; `setup` stays the path for every other harness.
- `doctor` and `setup` know the plugin (`Plugin` on the setup target): hooks count as wired via the plugin, both channels at once warn that every spawn is routed twice, and `setup` prints the note before writing.
- Skills `downshift-setup` (install or repair hooks on any harness, dry-run first, remove after install) and `cost-reducer` (fixed diagnosis order, then one lever at a time from `references/`: context diet, compress output, project tier floor, misroute triage), next to `downshift-audit`.
- `agents/mechanical-worker.md`, an example subagent with no pinned model, and `docs/guides/subagents.md` on when a subagent is routable.
- `docs/design/architecture.md` gains the packaging layers table (memory, skills, hooks, agents, plugin) and which of them are harness-neutral.
- Companions: `internal/contextopt` distinguishes the in-process native provider from external companions (`contextopt.Companion`, `Config.Companion`). Headroom is the default companion: `downshift context enable` records it when the `headroom` binary is on PATH, `context enable headroom` / `context disable headroom` manage the record, `context status` shows it, and `downshift doctor` prints a `companion` row (warn with the exact fix when detected but not recorded, or recorded but missing). Downshift never installs, launches, wraps or configures the companion, and hooks are unchanged; its metrics stay `unavailable`. Guide: `docs/guides/companions.md`.
- Provider-prefixed ids: tests pin that an Anthropic-family id behind any `provider/` prefix (`cc/claude-opus-4-8`) resolves by the OpenRouter rule, and that ids outside the catalog (`glm/glm-5.2`, `claude/combo/...`) stay unknown so the spawn is left unchanged.
- Docs: Claude Code is named the primary harness (most complete, most verified) in the README, `when-to-use.md`, `install.md` and the Portuguese README; every harness with an adapter still gets every feature. `when-to-use.md` gains a Headroom row; `context-optimization.md` gains a providers-and-companions section.

### Fixed

- Multilingual eval (M3): **unsafe confident recommendations are 0** on the frozen 170-row set after mixed English-helper language guard, bounded delegation risk abstention, and narrow parallel high-stakes patterns; legacy benchmark `cls-after` splits unchanged locally.
- Mixed English trivial stubs with foreign risk prose (`rename this helper; …`) set `UnsupportedLanguage` instead of a confident small-tier route.
- Confident MEDIUM (or SIMPLE) prompts with risk on long agent delegation briefs or M3 parallel payment/permission wording clear confidence via `RiskAbstain` without changing complexity; guardrails treat that as a deterministic lift for R7/R9.
- Claude Code: the small tier is `claude-haiku-4-5`, the model the native `haiku` alias runs (Claude Code 2.1.289, observed 2026-10-15). It was `claude-haiku-5-5` ($0.10/$0.50), so a downshift was recorded at Haiku 5.5 prices, about 10x too low, and the decision note promised "~95% cheaper". The note now shows the list-price saving: about 50% from Sonnet, 75% from Opus. Haiku 5.5 keeps its own catalog entry on its exact id and is never the native small target. A session file that lists only `claude-haiku-5-5` no longer downshifts to Haiku, because Claude Code cannot address 5.5 by alias; add `claude-haiku-4-5` to the list.
- Telemetry: cache-creation tokens are priced at the cache-write price when the catalog has one (Haiku 4.5: $1.25 per 1M, not the $0.10 read price). Claude Code's own cost for one observed Haiku 4.5 run is reproduced exactly.
- Bounded delegation briefs no longer default to COMPLEX by length alone: a prompt of 80+ words with at least two of a scope limit, a test command and a reply budget drops the length point and counts toward MEDIUM; two different COMPLEX keywords still win, and the risk floor is unchanged. On 79 held-out agent-written briefs COMPLEX fell from 25 to 13 and confident MEDIUM rose from 0 to 26; the five benchmark splits are identical item by item.
- Language coverage checks now inspect the full task, including unsupported-language text after the 32 KB scoring cap, and record guard hits even when no scoring signal matches.
- Language-guard abstentions carry the prompt-free `UNSUPPORTED_LANGUAGE` reason code in routing events, `stats` and `why` for every harness.
- Claude Code: with an empty transcript, the bounded wait for the session model ran twice per hook call (about 850 ms); it now runs once.
- A downshift held because its baseline was guessed (Claude Code settings, Cursor parent `model_id`) now carries the reason code `HELD_GUESSED_BASELINE` instead of an unexplained `allow`.
- A prompt that mixes an English trivial verb with a risk written in another language (ES, FR, DE, JA) is no longer downshifted: `Classify` marks prompts with non-Latin script or Spanish/French/German markers unconfident, so the guardrails keep the requested model. Portuguese gains risk terms for access control, vulnerabilities, personal data and prompt injection.
- Cursor: `tool_input.model` of `inherit` now uses the parent `model_id` as the routing baseline, same as a missing model, so trivial spawns downshift instead of logging an unknown baseline.
- Hook failure telemetry (`INVALID_EVENT`, `READ_ERROR`, and other fail-open paths) now records the harness id on each error row so `events.jsonl` can be filtered by adapter.
- Codex: `gpt-6.1-sol` is in the embedded catalog for identity and frontier tier (from `models_cache.json`); list prices stay absent until a vendor snapshot matches exactly, so routing baselines are known while cost telemetry remains unknown for that id.
- Long delegation briefs that are not bounded (fewer than two scope, test, or reply limits) no longer treat negated or quoted TRIVIAL keywords (`no git commit`, `` `git log` ``, `git branch` labels, rename-in-path segments) as one-step jobs.
- `hookctx` timing test: a background helper no longer inherits the hook stdout pipe under `go test ./...`, so CI does not hit the 5 s command timeout on loaded runners.

### Changed

- One hook runner for every harness: `runHookAdapter` takes a wire strategy (rewrite: JSON response, exit 0; policy: deny message on stderr, exit 2). The hand-copied KiroCrew runner is gone, so KiroCrew gets the project floor, session pause (once its payload carries a session id) and the same telemetry path as the other harnesses.
- Shared-layer conformance suite (`cmd/downshift/conformance_test.go`): eight routing scenarios driven through the runner for every registered harness, with payload builders and response decoders as data. The per-adapter copies of those tests (556 lines) are removed; adapter packages keep only wire-specific tests.
- Adapters share one child-status mapper (`telemetry.ChildStatusFromText`, synonym table plus per-harness fallback) and one transcript model reader (`hookutil.TranscriptModel`); Cursor now also maps `succeeded`/`done` and `errored`/`failure`.
- CI: the cross-platform build matrix runs on every Go change, and plugin files trigger the Go job; a parity test keeps `hooks/hooks.json` equal to the setup target.
- Scores refresh backs off for six hours after a refresh that reached no source.
- Docs: BDI agentic router diagram (`docs/img/bdi-agentic-*.svg`) and README section map perception → beliefs → desires → deliberation → intentions → action for every harness adapter.
- Optional `DOWNSHIFT_E5_SHADOW=1` records multilingual E5 ONNX observations on `Route()` without changing tier (Phase D shadow); see `downshift doctor` and initiative doc §14.
- Optional `DOWNSHIFT_E5_FUSE=1` runs the same encoder inside `ClassifyWithSemantic` (Phase E plumbing, default off, fail-open). It does not reuse `DOWNSHIFT_E5_SHADOW_CMD`; reserved centroids `ABSTAIN`/`FOREIGN` may clear confidence only. Owner enable still waits on labs M3 + legacy gates (initiative §15).
- Confident upshifts pick the least session model at the needed tier (same target a downshift of that task would use); guessed baselines and `explicit_upshift` still keep the strongest tier.
- Session lists can carry per-id metadata (tier, supported effort, optional list prices) via `core.ResolveSessionModels`; native or operator order ranks capability but does not invent prices, and a missing rate stays unknown for cost and savings.
- The risk scan runs each category's regex only when the text holds a literal every match needs. Routing a 1 MiB prompt fell from about 2.9 s to 78 ms in the worst measured case; the categories found are identical (differential test against the previous scan).

## [0.1.0-beta.14] — 2026-10-15

### Fixed

- Risk floor reads the full prompt. A risk signal past the 32 KB classification cap no longer lets a trivial head write the small model.
- Risk signals: `drop the users table` (named table), PT-BR phrasings (charging the card, production data, access token, certificate check), and a new `concurrency` category (race, mutex, atomic, deadlock).
- Codex: a decision held by the guardrails (R1, R8) no longer raises `reasoning_effort`; a held change leaves the spawn as requested.
- Claude Code: on a baseline guessed from settings (`BASELINE_FROM_SETTINGS`), a downshift is written only to the small tier; a mid-tier target could be a hidden upshift.
- Telemetry: a rewrite refuted by a linked `resolved` record is not applied, saves nothing and is never inferred honored. Usage priced on an inferred baseline carries `baseline_source: inferred`, and `stats` says how many events rest on it.
- `benchmark` prints confident coverage, accuracy when confident and abstentions apart from errors. Accuracy and gates are unchanged.
- Upshift ranks the session by catalog tier and never writes a model weaker than the current one; an unordered session list once wrote haiku over sonnet for a risky COMPLEX task. Opt-in score routing never picks below the decision tier.
- Risk patterns narrowed (bare race/atomic, `cobra` CLI, course certificates, `base de produtos`) and widened (SQL truncate/`DELETE FROM`, PT table drops, key rotation, thread-safe); `sync.WaitGroup` now matches. The full-prompt risk scan runs once per prompt.
- Cursor: with the parent's `model_id` as baseline, a downshift is written only to the small tier.
- Codex: an unconfident decision changes effort only alongside a model rewrite. Antigravity logs a rewrite only for the child it rewrote and records the written model. KiroCrew's respawn message names the target's tier.
- Telemetry: a refuted rewrite is priced on the model that ran and adds no saving, model-mix entry or frontier-on-doubt count in stats, statusline or session tree. Export adds `real_cost_inferred_baseline`; the session tree and child-end line mark inferred baselines. A spawn with no observed and no requested model is unpriced in both report groups.
- Post hooks: the context-sensor lock gives up after 500 ms, and SubagentStop no longer blocks on a FIFO transcript path.

### Changed

- **Documentation brought up to date with the first measurements.** README gains "What the evidence shows", the quickstart says that `setup` also sets `opusplan` and plan mode (and `--no-session-policy`), and the status names the open beta-exit pillars. New [evidence page](docs/evidence/subagent-routing-ab-2026-10-15.md): routed versus control on real and mechanical tasks, what it supports and does not, the defects the runs exposed. `beta-exit.md` P2, P3 and P4 statuses and the pilot lessons are updated.

## [0.1.0-beta.13] — 2026-10-15

### Changed

- **Claude Code: parallel Agent calls in a session's first assistant message are routed again.** When the transcript has no model yet (4 of 5 spawns per run in 3 runs of 5 parallel Agent calls, all held as `HELD_UNCONFIDENT_UNKNOWN_MID`), an inheriting agent type now falls back to the configured model: `ANTHROPIC_MODEL`, then the `model` setting (`.claude/settings.local.json`, `.claude/settings.json`, user `settings.json`), with `opusplan` and the `sonnet`/`opus`/`haiku`/`fable` aliases resolved through the catalog. The decision carries the new reason code `BASELINE_FROM_SETTINGS`. The `--model` flag and `/model` are not visible to a hook, so the baseline is an inference; a model in the transcript always wins.
- Documented a limit of the Claude Code baseline: several Agent calls in the first assistant message of a session leave all but the last without a baseline (see `docs/harness-matrix.md`).

## [0.1.0-beta.12] — 2026-10-15

### Fixed

- **Claude Code: the first spawn of a session often had no baseline, so it was never routed.** Claude Code writes the transcript asynchronously, and the PreToolUse hook can run before the assistant message that carries the session model is on disk (measured: no assistant line at the hook in 2 of 3 fresh `claude -p` runs, and one 0.5 s later). The decision then read `unknown` and was held (`HELD_UNCONFIDENT_UNKNOWN_MID`). The hook now re-reads an existing transcript for up to 400 ms when it holds no model yet. A missing file is not waited for, so sessions run without persistence (`--no-session-persistence`) are not delayed; they still have no baseline and are not routed.

### Added

- **The subagent type on every Claude Code decision, and unknown baselines counted by type.** Each decision records `agent_type` as a label: a built-in name, `unspecified`, or `custom` (a custom agent's own name is never stored, because `stats --export` is pasted into public issues). `stats --detail` gains "Baseline by agent type" (decisions and unknown baselines per type, most unknown first) and the export gains `agent_types`. It turns "the unknown rate dropped" into a number that can be attributed, such as the `Explore` and `Plan` fix. Events written before this have no type and are not counted per type.

### Added

- **`downshift probe <event>` (maintainer tool).** Wired as a harness hook, it records the field names of a payload, the values of a short list of non-sensitive fields (model ids, tool name, agent type) and an 8-character hash of each id to `probe.jsonl`, and always answers allow. It never records prompts, task text, paths or e-mail addresses. Built to answer, from real payloads, whether Cursor exposes the session model to a hook, which decides the baseline for `inherit` spawns. See `docs/probe.md`.

### Fixed

- **Published adapt numbers refreshed to match the code.** `benchmark/REPORT.md` now reports the classifier and shared-memory floor as 37/40 (was 38/40), with the recomputed move counts, matching the values pinned in `internal/adapt/outcome_eval_test.go`.

## [0.1.0-beta.11] — 2026-10-15

### Fixed

- **Antigravity: a spawn of several subagents paired one child's task with another child's model.** The routing row's decision and requested model come from the last subagent that has a `Prompt`, but its task text (what the training and feedback record stores) came from the first subagent. A payload of a trivial child followed by a heavy one recorded the trivial task with the heavy child's tier. Task text now follows the same child. Single-subagent payloads are unchanged.
- **Claude Code `Explore` and `Plan` spawns were never routed.** The hook inferred the session model only for `general-purpose` and `claude`, so for the built-in `Explore` and `Plan` the baseline stayed `unknown` and the guardrail held every one (`HELD_UNCONFIDENT_UNKNOWN_MID`). They run on the session model (sub-agents docs), so they now inherit it like `general-purpose`. `CLAUDE_CODE_SUBAGENT_MODEL` reaches them only with `CLAUDE_CODE_SUBAGENT_MODEL_FORCE` on, and `Explore` under a Fable session stays `unknown` because Claude Code may run it on Opus there. Custom types and the built-ins with their own model (`statusline-setup`, `claude-code-guide`) are unchanged. Before and after, on a trivial `Explore`/`Plan` task under a Sonnet session: no rewrite, then `haiku`.

## [0.1.0-beta.10] — 2026-10-15

### Changed

- **`downshift help` shows eight commands** (`setup`, `doctor`, `try`, `stats`, `report`, `session`, `config`, `feedback`), one per step of install, check, use and fix. `watch`, `models`, `quota` and `stats --detail`/`--export` move to `downshift help --all`; nothing is removed or renamed. `help --all` now lists `stats --detail`.
- **`downshift help --all` is grouped** into Everyday, More about what happened, Models and quota, Plumbing, Maintainer and Experimental. `downshift setup`, missing from the flat list, is now in it. `context`, `serve` and `dsmon` are marked experimental: kept and unchanged, but not part of the routing pitch, and `downshift watch` is named as the supported live view. No command was removed or renamed.
- **`stats` says what its number is.** The headline ends with "Estimated at list price, not an invoice. Measured against a control group: downshift report".
- **`downshift setup` ends with "What changes for you":** who picks subagent models, the control-group share (and `DOWNSHIFT_CONTROL_SHARE=0` to turn it off), and, only when it was written, the Claude Code session policy with `--no-session-policy` to skip it.
- **`downshift setup` also starts Claude Code sessions in plan mode.** Next to `"model": "opusplan"`, it sets `"permissions": {"defaultMode": "plan"}` when no `defaultMode` is set, so every session plans before it edits and the opusplan split applies. This replaces Claude Code's built-in starting mode (auto mode on recent versions). Existing values are never replaced, and `downshift doctor` reports both. Opt out with `downshift setup --no-session-policy`, which wires the hooks only. See `docs/session-models.md`.

## [0.1.0-beta.9] — 2026-10-15

### Added

- **Main-session policy: opusplan on Claude Code.** `downshift setup` writes `"model": "opusplan"` (Opus in plan mode, Sonnet for execution) when `~/.claude/settings.json` has no model; a pinned model is kept and setup prints how to switch. `downshift doctor` reports it as `main session`. Downshift keeps routing the subagents underneath. See `docs/session-models.md`.

### Changed

- **New installs now get `"model": "opusplan"`.** Plan mode runs on Opus, which costs more than a Sonnet-only session; execution stays on Sonnet. The saving is not measured yet. To opt out, pin a model (`"model": "claude-sonnet-5-5"`, `/model` or `--model`) before running `downshift setup`.

### Fixed

- `downshift setup` no longer adds a second hook when an Antigravity hook already lives inside a named group of `~/.gemini/config/hooks.json`: it repoints the binary path there.

## [0.1.0-beta.8] — 2026-10-14

### Added

- **Control group and `downshift report`.** A hash-chosen share of spawns is left unrouted on purpose (`outcome: baseline`, reason code `CONTROL`) in every shared runner. `downshift report [--days=N] [--json]` compares routed and control spawns by cost per completed task and rework rate, with a 95% bootstrap interval, and prints `not enough data` below 20 completed, priced tasks per group. See `docs/report.md`.
- **Team pilot protocol.** `docs/pilot.md` (two weeks, control share 0.5, Claude Code) and the "Pilot weekly report" issue template.
- `downshift setup [--dry-run]` wires the hooks into every harness found (backup, diff, `--undo`); `downshift doctor` is now a checklist (`--verbose`, `--json`).
- `downshift watch`: the session tree, live. Children with no end after 2 h show `?`.
- `downshift config [--json]`: every effective setting with its value and source.

### Changed

- **The control group is on by default.** `DOWNSHIFT_CONTROL_SHARE` defaults to `0.10`, so about 1 in 10 spawns now runs on the model the harness asked for. Set it to `0` to route every spawn. `DOWNSHIFT_NO_ROUTE=1` and session pauses are unchanged and are not counted as control.
- A stale quota snapshot holds rewrites for at most 1 h past expiry, then counts as absent (required mode keeps holding); `doctor` and the statusline say so.

### Fixed

- `TestSession_FastOnALargeLog` skips its wall-clock bound under `-race`, which failed the scheduled full CI.
- **Silent overspend on upshift.** The "doubt must not spend money" gate in `ShouldRewriteModel` had no production caller, so an unconfident UPSHIFT on a known session list was written (a Haiku parent on `"help"` went to Opus). Guardrail R8 (`R8_UNCONFIDENT_UPSHIFT`) now holds it in `Check`; R7 (`R7_UNCONFIDENT_UNKNOWN_FRONTIER`) holds an unconfident frontier recommendation when no current model is known. Deterministic lifts (risk floor, graph escalation, opted-in NB upshift) stay writable. See `docs/session-models.md`.
- **Semantic boost over-classified to COMPLEX.** The hash-embedder boost lifted prompts with no regex signal to the frontier tier (the word "hook", web research, 8 of 40 trivial eval tasks). The boost is now ignored for no-signal prompts and can never produce COMPLEX without regex evidence. On the recorded outcome runs the pinned classifier floor moves from 38/40 to 37/40; the pin is explicit in `internal/adapt/outcome_eval_test.go`.
- Hard Portuguese work no longer sits on MEDIUM: PT-BR mirror of the COMPLEX vocabulary (arquitetura, migração, redesenho, auditoria de segurança, sem downtime) and of the TRIVIAL/SIMPLE vocabulary, plus PT-BR risk terms (pagamento, reembolso, estorno, segredo, criptografia).

### Added

- **One child-end layer for every harness (N5).** `hookport.ChildEnd` is the shared contract and `internal/childend` the single recorder for `resolved`, `child_ended` and `usage` records (catalog pricing, linking to the decision by tool-call id or session, dedup, the child-end line), so the report, cost per completed task, rework and the tree's status work beyond Claude Code. `downshift end <harness>` reads a harness's post-spawn or stop payload; adapters only parse it (`ParseChildEnd`). Claude Code is moved onto the contract with no behaviour change (`claude-code-post-tool-use` and `claude-code-subagent-stop` stay as aliases). Codex records the end and status from PostToolUse for `spawn_agent`, but no cost: its usage source stays `none` until a real payload proves `transcript_path` is the child's rollout (parent tokens would corrupt cost per completed task), and the recorder refuses usage for any harness whose source is `none`. Cursor `subagentStop` has a status-only parser. Both are unverified until a real payload is captured. New capability data `HarnessCapabilities.ChildEndEvent` and `UsageSource`; `setup` wires the end hook from it; `report` and `doctor` print whether completion is measurable per harness. See `docs/harness-matrix.md`.
- **Session view (U3).** `downshift session [--tree|--why|--pause|--resume] [--session=<id>] [--json]` shows the session's subagents as an aligned tree (model, status, cost, short reason; a loss reads `over $x`, a redo `↻`), explains the latest decision in plain words, and pauses routing for one session (control-group behaviour, reason `PAUSED`, 12 h expiry). Claude Code also gets the `/downshift` command (`.claude/commands/downshift.md`). New capability `HarnessCapabilities.SessionEnv`. See `docs/session-view.md`.
- **Public capability scores (shadow by default).** `downshift models scores` (`--refresh`, `--status`, `--quiet`, `--json`) keeps a local `scores.json` of public scores for the enabled session models of every harness: Epoch AI ECI (CC BY 4.0) and the Artificial Analysis index via OpenRouter (local cache only, never in `catalog.json`). Install, doctor and a hook trigger refresh it at most once a day, in a detached process that never blocks a hook. `DOWNSHIFT_SCORES=off` disables all network. The capability pick is recorded as `score_would`, `score_differs` and `score_would_cost_ratio`; it changes the routed model only with `DOWNSHIFT_SCORE_ROUTING=1` (reason code `SCORE_ROUTED`). See `docs/scores.md`.
- **Inferred session (Claude Code).** With no hook list, native export, discovery cache or operator file, the session list is inferred from the current model: the catalog tier ladder below it, ending at the model itself. Downshift can descend; upshift never passes the current model. New capability `HarnessCapabilities.InferSession` (on for Claude Code only); `DOWNSHIFT_INFER_SESSION=off` disables it. `RewritePlan.Session` carries the planned list to the write guard.
- **Semantic-boost provenance.** `Decision.SemanticLift` and the reason code `SEMANTIC_BOOST` mark a tier raised by the embedder, not a rule. `downshift stats` prints `Frontier decisions N (on doubt, no deterministic lift: M)`, the semantic-boost share, and a WARNING when M is above zero.
- `docs/harness-matrix.md`: what each harness exposes for session discovery and quota (hook payload, model listing, quota source, session-start hook).
- Tests: 178-prompt EN/PT-BR corpus, guardrail truth table, cost sweep, adversarial semantic cases, 63 PT-BR cases, provenance tests.

### Changed

- Guardrail R9 (`R9_UNCONFIDENT_UNKNOWN_MID`): with no known current model and an unconfident classification, a mid-tier recommendation is no longer written (it could be an unnecessary upshift). Confident results and deterministic lifts (risk floor, graph escalation, NB upshift, operator tier floor) still apply. Previously an unrecognised trivial prompt fell to MEDIUM and was written as Sonnet.

- `downshift help` now shows only the commands a user needs, grouped by task; `downshift help --all` lists every command, including maintainer tools. No command was renamed or removed.

### Added

- Decision trace on every routing event: `routing_policy` (`deterministic-v1`) and `reason_codes`, sorted stable codes for the signals and guardrails behind the decision (for example `RISK_FLOOR`, `HELD_UNCONFIDENT_UNKNOWN_MID`, `TIER_FLOOR`, `NO_SIGNAL`). Prompt-free, recorded by the shared runner for every harness, counted in the export. No probability is logged; older events parse unchanged. See `docs/stats-export.md`.
- `downshift stats --by-harness`: Markdown review table of spawns, tier, effort, held-by-guardrail and linked tokens per harness (prompt-free).
- Prompt corpus harness (`internal/core/prompt_corpus_test.go`) reading hand-labelled files from `internal/core/testdata/corpus/`.

- Test that `Route` is a fixed point on its own output (hook coexistence).
- `docs/evidence/vendor-hook-docs-2026-10-11.md`: vendor hook docs compared with the adapters.
- Classifier signals for mechanical edits and commands (EN + PT-BR), refined with a development/control split; see docs/contrib/prompt-corpus.md.
- `adapt.CountPredictor` (shrinkage adapted from BerriAI/litellm, MIT; see NOTICE) and evaluator policy `adapt_counts_loo`. Shadow-only.
- `telemetry.RespawnAfterFailure` and a "Respawned after a failure" line in `stats` (hint only, prompt-free, harness-agnostic). Anchoring on the newest event is inspired by the LiteLLM stall detector (MIT); the code is independent.
- First held-out outcome tasks and a smoke run recorded (see gap-tasks GAP-SUITE).
- Evidence note: Workflow-created agents bypass PreToolUse (GAP-WORKFLOW-AGENTS).
- Test that an empty hook stdin fails open in the shared runner.

### Changed
- **Architecture:** session and quota planning is one shared step (`Decision.PlanSession`); harness-name branches in `quota` and native sessions are capability fields; one harness registry in `cmd/downshift`. No behaviour change for existing harnesses.
- **CLI:** `downshift honor|usage <harness>` no longer appear in `help` (still work; documented in `docs/contrib/agent-reference.md`).
- **Catalog:** Claude Haiku 5.5 (`claude-haiku-5-5`, $0.10/$0.50 per 1M tokens for
  prompts up to 100k; $0.50/$2.50 above) is the Claude Code small tier (KiroCrew keeps `claude-haiku-4-5`: the Kiro account list offers no 5.x model).
  Older `claude-haiku-4-5` ids in `session-models.json` still match through the
  `claude-haiku` family (not an alias: KiroCrew owns that canonical id). The small-vs-frontier price gap is now ~97% (was ~75%) at list price for prompts up to 100k tokens; above that Haiku 5.5 costs $0.50/$2.50 and the gap is ~87%.

### Added
- **Project tier floor:** optional `.downshift/policy.json` raises the minimum tier per project, class or risk category. Raise-only and fail-open; applied once in the core, so every adapter inherits it. `stats` and the export count decisions it raised (`policy_floor`). See `docs/config.md`.
- **How a child ended:** `child_ended` events record a closed status (`completed`, `launched`, `interrupted`, `error`, `stopped`, `unknown`) for Claude Code Agent/Task children, shown in `stats` and the export (`child_status`). The error text is never stored; the event never counts as a decision. Needs `claude-code-post-tool-use` registered under `PostToolUseFailure`; field names are from the vendor docs, not yet captured from a real session.
- **Cost per session and subagent** in `stats` and the export (`cost_sessions`, `cost_subagents`, `max_session_cost_usd`, `max_subagent_cost_usd`); report only, no budget enforcement.
- **`baseline_source`** on cost events (`requested` today).
- **`doctor`** reports model-override variables that a harness declares (`HarnessCapabilities.ModelOverrideEnv`), without claiming the override is verified.
- **`eval-adapt`** adds leave-one-task-out, cost per completed task, `--price-*`, `--ref-in/--ref-out` and `--fail-penalty` (evaluation only; routing unchanged).
- **Skill** `skills/downshift-audit`: read-only audit of hook wiring, stats and fixed context size.
- **Docs:** layering rule (`docs/contrib/layering.md`), agent reference, Portuguese telemetry chapter updated.
- **Session discovery:** `downshift models discover` asks each harness which models the
  account can use (Codex `models_cache.json`, `kiro-cli chat --list-models`, `grok models`,
  the Anthropic Models API with a key) and writes a ranked cache that hooks read after the
  hook payload and `session-models.json`. Newest model per family, ranked by catalog tier
  and price, never by name. Hooks stay offline. See `docs/session-discovery.md`.
- **CLI:** `downshift verification-report [--events=<file>]` prints, per tier, how many
  usage events were verified (`passed`/`failed`/`none`), how many predate the field,
  and the priced cost. Read-only. Coverage counts a missing field as unrecorded, never none.
- **Telemetry:** `verification` (`passed`/`failed`/`none`) on Claude Code `usage`
  events. `SubagentStop` reads the subagent transcript for a recognised test or
  lint command and its `is_error` result; the command and output are never stored.
  It is a local signal, not a quality guarantee: a subagent that runs no check
  reads as `none`.

### Changed
- **Docs:** Slim [README.md](README.md) (hero + quickstart + index). Full install,
  per-harness hooks, dsmon, plan compatibility, and troubleshooting moved to
  [docs/install.md](docs/guides/install.md). [AGENTS.md](AGENTS.md) and [llms.txt](llms.txt)
  point agents at INSTALL. Added [examples/run-all.sh](examples/run-all.sh) adapter smoke.

## [0.1.0-beta.7] — 2026-10-06

### Changed
- **Benchmarks & training ops:** Public repo no longer ships benchmark JSON,
  outcome suite, or `tools/minilm` / `tools/baseline`. Curated metrics:
  [benchmark/REPORT.md](docs/benchmark/report.md). Maintainer eval and regression gates
  run in private **downshift-labs** (PR #57).
- **README / docs:** Messaging aligned with labs split (REPORT, not in-repo outcome
  CI); [BETA-EXIT](docs/reference/beta-exit.md) P4.5 note; `Makefile report` no longer
  overwrites README (PR #58 hygiene).
- **Docs:** Maintainer shadow/engineering/v2 long form stubbed in OSS; full copies
  in downshift-labs. classifier-shadow.md shortened (file since removed).
- **CI:** Public `ci` / `ci-full` run `go test` and adapter smoke only (sample
  fixture). Removed obsolete outcome-scope scripts.

### Added
- **Docs:** [content-classification.md](docs/reference/content-classification.md) (A/B/C/D
  inventory, code vs docs policy for competitive content).
- **Docs:** [internal/doc-audit.md](docs/internal/doc-audit.md) (use vs inside vs
  MOAT flags for README, docs, benchmarks, examples).
- **Docs:** [benchmark/EVAL-PRIVATE.md](docs/benchmark/eval-private.md) policy for
  public vs maintainer eval.
- **Docs:** [docs/brand/social-preview.md](docs/brand/social-preview.md) (W1-5 upload steps).

## [0.1.0-beta.6] — 2026-10-06

### Changed
- **Docs:** Maintainer backlog/checklist stubs; competitive sensitivity matrix in
  [publishing-boundaries.md](docs/reference/publishing-boundaries.md); public
  [engineering-loop.md](docs/design/engineering-loop.md) trimmed (detail in
  `docs/internal/engineering-loop-maintainer.md`).
- **Docs:** [publishing-boundaries.md](docs/reference/publishing-boundaries.md) (public vs
  `docs/internal/` vs private). Launch waves and test coverage moved under
  `docs/internal/` with stubs at old paths.
- **Docs (wave 2):** Public capability-router-v2.md condensed (file since removed);
  full design moved to [docs/internal/capability-router-v2-full.md](docs/internal/capability-router-v2-full.md).
  Contributor classifier guide: [docs/contrib/classifier.md](docs/contrib/classifier.md).
  ROADMAP and CONTRIBUTING aligned with Downshift branding.
  `examples/` hook fixtures; GitHub issue template for beta stats exports (P2.3).
- **Rename:** GitHub repository and Go module are `tiagovilasboas/downshift-ai`
  (`go install github.com/tiagovilasboas/downshift-ai/cmd/downshift@latest`). State
  directory: `~/.downshift` with legacy fallback `~/.harness-downshift`; `downshift doctor`.
  See [docs/config.md](docs/guides/config.md).
- **Docs:** README repositioned as **Downshift** (deterministic model router hero),
  plus [docs/when-to-use.md](docs/guides/when-to-use.md) (vs LiteLLM, OpenRouter, direct SDK).
  `llms.txt` and `docs/pt/README.md` aligned.
- **Licence:** project relicensed from BUSL 1.1 to **Apache License 2.0**
  (2026-10-06). Archived BUSL text: `LICENSE-BSL-1.1-ARCHIVE.md`. Contributor
  terms: contributions are under Apache 2.0 (see CONTRIBUTING.md).

### Fixed
- Claude Code: a spawn that requested a model explicitly was never rewritten. The Task schema only accepts the native names (`haiku`/`sonnet`/`opus`), the hook did not recognise them as catalog models and held the spawn as foreign. `native_name` now resolves like an alias, so explicit requests are routed like the full id.
- Claude Code: the hook wrote the full catalog id (`claude-haiku-4-5`) into `updatedInput.model`, but the Task/Agent schema accepts only family names, so the harness rejected the rewrite and blocked the spawn. The adapter now writes the catalog's `native_name` and allows the spawn unchanged when an entry has none.

### Added
- `downshift claude-code-subagent-stop` (SubagentStop hook): prices a finished Claude Code subagent from its own transcript (tokens, API-reported model, real cost) and links it to the routing decision through a hashed agent id. Fail-open, idempotent.
- Claude Code PostToolUse records an `outcome: "resolved"` observation from `tool_response.resolvedModel` (the model the harness chose for the child), linked to the decision and compared through the catalog; `stats` counts a match as honored. The launch payload of an async subagent carries no token usage, so the `usage` path (P3.4) stays idle until a harness reports tokens.
- Catalog field `native_name` (family-level, inherited across versions and by `models pull` overrides) and `core.Model.Native`.
- `RewritePlan.WriteName` and `HarnessCapabilities.StrictModelName`: every adapter writes the plan's name (native name, else id) and a strict harness never writes a target without one. Claude Code is the only strict harness today.
- Opt-in classifier shadow: `DOWNSHIFT_SHADOW_WEIGHTS` records a candidate beside the production recommendation, and `downshift shadow-report` compares those observations with explicit reviewed labels. Guide: `docs/classifier-shadow.md`.

### Changed
- `downshift feedback <id> success` no longer writes an implicit minimum-tier label. Supervised training still requires `--required-tier`.

## [0.1.0-beta.5] — 2026-10-03

### Added
- Telemetry field `rewrite_honored: bool` to distinguish emission from honor.
- Smoke test for adapter golden payloads (E2E verification that hook fires).
- Evidence protocol for manual testing (Codex rewrite honored on real session).
- `downshift stats --days=N --export` for multi-user aggregation without prompts.
- Billing comparison template (`docs/billing-comparison-template.md`).
- Harness matrix (`docs/harness-matrix.md`) tracking adapter status per harness.

### Changed
- Improved guardrail R1 to preserve explicit-only models when already assigned.
- README reorganized for clarity on harness-level limitations vs router readiness.
- Classifier now includes MiniLM semantic scoring (enabled by default).

### Fixed
- Route caching respects per-session model allowlists.
- PostToolUse hook integration for usage event linkage (Claude Code path complete).

## [0.1.0-beta.4] — 2026-10-03

### Added
- `downshift benchmark --report` and `--gate` for offline evaluation.
- CapabilityRouter v2 pipeline: 13-signal extractor, deterministic safety floor, risk-weighted softmax.
- Graphify library for knowledge graph integration (command-fetcher mode).
- `DOWNSHIFT_MINILM=0` to opt out of semantic scoring.

### Changed
- Expanded curated benchmark dataset from 30 to 200 tasks.
- Holdout split (300 tasks) for regression gating, not generalization proof.
- Catalog v2 with version-agnostic family matching.

### Fixed
- OpenRouter model ID normalization (strips `provider/` prefix).

## [0.1.0-beta.3] — 2026-10-03

### Added
- Support for Antigravity (flash_lite, flash, pro).
- Deterministic classifier covering 40+ documented prompts.
- Event schema with cost normalization (CostUSD field).
- Multi-process JSONL lock and rotation policy.

### Changed
- Adapters now return `Task` struct with explicit fields for model/effort rewrite.
- Catalog entries support `routing:"explicit_only"` to prevent auto-downshift.

## [0.1.0-beta.2] — 2026-09-30

### Added
- Initial Claude Code, Cursor, and Codex adapters.
- Embedding in binary via `go:embed` for zero external model list dependencies.
- `downshift try` for local testing.
- `downshift models list|check|pull` for catalog inspection and override.

### Changed
- Classifier signals extracted and tunable in `internal/core/signals.go`.
- Hook output format: correlation ID + decision summary + stderr.

## [0.1.0-beta.1] — 2026-09-21

### Added
- Initial release: harness-downshift router core.
- PreToolUse hook integration for Claude Code.
- Deterministic complexity classifier.
- Tier assignment and model selection.
- Install script and basic CLI.

---

## Development

### Versioning

- **Beta** (v0.1.0-betaX): Router built, adapters tested, harnesses evolving. API may change.
- **Release Candidate** (v0.1.0-rcX): Beta exit criteria met, production-ready.
- **Stable** (v1.0.0+): API stable, harnesses broadly supported, real multi-user evidence.

### Before v1.0.0

Beta exit requires:
1. **Real-spawn verification** (P1): Hook rewrite honored on Claude Code (paid) and Cursor (Pro/Ultra).
2. **Multi-user evidence** (P2): ≥2 external contributors or non-maintainer sessions.
3. **Billing proof** (P3): ≥50 usage events with real provider costs.
4. **Benchmark generalization** (P4): New test set, blind, no tuning leakage.
5. **Harness coverage** (P5): Support matrix up-to-date with no stale TBDs.

See [docs/beta-exit.md](docs/reference/beta-exit.md) for detailed tracking.

---

**License:** Apache License 2.0 (from 2026-10-06). Prior: BUSL 1.1 — see LICENSE-BSL-1.1-ARCHIVE.md
