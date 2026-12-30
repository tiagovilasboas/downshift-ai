# Agents (layer 4, delegation)

One example subagent ships with the plugin: [`mechanical-worker`](../../agents/mechanical-worker.md),
scoped as `downshift:mechanical-worker` when installed. It is not the point of
Downshift; it shows the one rule that decides whether routing can act at all:

**A subagent is routable only when its model is not pinned.** With no `model`
in the frontmatter (and no `CLAUDE_CODE_SUBAGENT_MODEL` in the environment), a
Claude Code subagent inherits the session model, and the `PreToolUse` hook may
apply the orchestrator's per-call model choice (or your declared policy) to that spawn. A frontmatter
`model: opus` (or `sonnet`, `haiku`, `fable`, a full id) is an explicit choice:
Downshift sees it as the requested model and never overrides an explicit pick
that it cannot read as inherited. `model: inherit` behaves like no model.

So, for agents you write yourself:

| You want | Frontmatter |
|---|---|
| Downshift to pick the tier per task | omit `model` (or `model: inherit`) |
| One fixed model, always | `model: <alias or id>`; routing leaves it alone |

**Delegation has a cost of its own.** A spawn pays for the child's context, the
brief, the return and the parent's coordination; Downshift records that cost
as tokens per child on Claude Code (`downshift stats`, `downshift session --tree`) but
does not decide whether to delegate. A one-line edit is usually cheaper in the
main agent even on a frontier model. See
[delegation-boundaries-and-overhead-2026-11-07.md](../evidence/delegation-boundaries-and-overhead-2026-11-07.md)
for the empirical breakeven boundaries and the four-arm evaluation framework. The example agent shows what a routable
delegation looks like, not that every trivial task should become one.

**Bulk reads and pattern code.** The orchestrator skill asks the lead to send a question about more than about 2,000
lines it will not edit to a small-tier reader that returns bullets with `path:line`, and to have
a small model write a file that repeats an existing one. Debugging, design and exact edits stay in the lead. It is
guidance: Downshift blocks no read. The idea comes from Spotify's
[shunt plugin](https://engineering.atspotify.com/2026/9/portal-by-spotify-cut-my-claude-code-token-usage-by-90),
whose reported savings of about 90% cover bulk reads only, not a whole session. Its worker is a single call to a separate model; a
subagent also pays for its own starting context, so the rule applies only with many turns still ahead.
When the files are known, on Claude Code and Codex, the skill uses
[`downshift ask`](../reference/cli.md#downshift-ask) (experimental), which is that single call.
[`downshift write`](../reference/cli.md#downshift-write) (experimental) does the same for a new file: the reply is saved, not shown.

On those two harnesses the line Downshift adds at session start names both commands and tells the lead to decide by
itself. The harness still applies its own permission rules to both. In the six sessions below, which ran before that
line existed, the lead used `ask` only when it had loaded the skill. Whether the line alone is enough is not measured
yet.

Downshift has not measured a saving for this rule. In six short sessions on 2026-12-30 (one run each, one
question per session) the lead used `ask` in both reading tasks that loaded the skill, and in neither of the two bug
fixes. It did not pay on six files of 24 KB or 45 KB in total: context reads went up in both, because the lead opened
the files again to check the answer. The 2,000-line starting point is a judgement above those sizes, not a measured
breakeven.

The orchestrator chooses the model of each Task call; the agent file is read only for a pinned `model`.
Without a choice, a hint or a declared rule, the session model is kept. `downshift session --why` shows why
a spawn changed or not.

Other harnesses have no agent files in this format; the same rule applies to
whatever field pins a child's model there ([harness matrix](../reference/harness-matrix.md)).

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
