# Downshift README media kit

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

The assets in this directory support the English and Brazilian Portuguese project introductions. Robot scenes are SVG files, one per GitHub theme. Diagrams are available as editable SVG and PNG exports. The official logo marks remain in the [brand directory](../).

| Asset | Purpose |
| --- | --- |
| `hero-{en,pt}-{dark,light}.webp`, `hero-phone-…` | Covers for both READMEs. The first frame of the site's recorded Claude Code session shows the failing test and three subagents. Rebuild with `scripts/demo/export-media.cjs` in downshift-site. |
| `demo-<en\|pt>-<dark\|light>.svg`, `demo-phone-…` | Four moments of the session recorded for the site's home, cycling every seven seconds; the first types the request. Only the last one shows with reduced motion. The phone files show on screens up to 600 px. |
| `docs-install-dark.svg` / `-light.svg` | Get started: the hook is connected, then checked. |
| `value-error-kept-dark.svg` / `-light.svg` | Command output: the line that says what broke gets through the cut and reaches the agent. |
| `value-routing-dark.svg` / `-light.svg` | Routing: a small task on a low block, a large one on a tall block. |
| `readme-agents-dark.svg` / `-light.svg` | Agents: a lead coordinates independent work and brings the results together. |
| `docs-ab-results-dark.svg` / `-light.svg` | Controlled studies: the same tasks run two ways and are checked the same way; no side is marked as the winner. |
| `operating-surfaces` | The separate model-routing and command-output touchpoints. |
| `setup-flow` | Interactive setup, review, confirmation and verification. |
| `compaction` | A synthetic before-and-after example and optional CCR recovery. |
| `command-families` | Recognized command families and pass-through limits. |
| `routing` | Per-spawn policy, session models and harness behavior. |
| `agents-panel-dark.png` / `-light.png` | Drawing built with real rows and sprites of the agents panel, replaying a recorded Claude Code session with the task names translated; one file per GitHub theme. |
| `compatibility` | Snapshot of harness status and routing evidence; check the current [matrix](../../reference/harness-matrix.md) before reuse. |
| `evidence` | Separate benchmark results and their scope; see [compaction benchmark](../../reference/bench.md) and [routing study](../../evidence/four-arm-mechanical-2026-10-21.md). |
| `social-cover.svg` / `.png` | Social cover using the official mark, with its background also provided separately. |

The robot scenes have a transparent background and share one grammar: a blue line is work handed over, grey lines are raw output, green lines are what is kept, and height is hierarchy or model tier. They are drawings, not measurements: line and block counts are illustrative. In a README, use a `picture` element with the dark file as the `prefers-color-scheme: dark` source and the light file as the `img`, because GitHub's theme can differ from the system's. Do not edit these files by hand: from the root of the downshift-site repository, `node scripts/scenes/scenes.mjs --readme <this repository>/docs/brand/readme-media` draws them again.

The diagrams use a dark surface with white, gray and green accents. Both READMEs show five of them folded: `setup-flow`, `operating-surfaces`, `compaction`, `command-families` and `routing`. The example output in `compaction` is synthetic and illustrates the flow, not an actual measurement. Original screenshots and corporate material are not included in this directory.

Routing behavior and available models vary by harness and session. The routing trial predates decision O8; its result does not measure the implementation after O8. Measured bytes, estimated tokens, actual token usage and billing are distinct quantities.
