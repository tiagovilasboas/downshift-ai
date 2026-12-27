# Quickstart

Get Downshift running in 5 minutes.

## Prerequisites

- An AI coding agent (Claude Code, Codex, Grok Build (formerly Cursor), or KiroCrew)
- macOS, Linux, or Windows (amd64)

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.sh | sh
```

Windows (PowerShell, amd64):

```powershell
irm https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.ps1 | iex
```

If it reports that a release has no archive for your platform, choose another tag from [Releases](https://github.com/tiagovilasboas/downshift-ai/releases) (`sh -s <tag>`); see [install troubleshooting](install.md#404-when-downloading-no-archive-for-this-release).

## Configure

```bash
downshift setup
```

This auto-detects your installed harnesses and configures hooks.

## Verify

```bash
downshift doctor
```

Check that everything is working.

## Try It

Run a command through the compactor:

```bash
downshift compact -- go test ./...
```

Or see which models your harness offers:

```bash
downshift models available --harness claude-code
```

## Next Steps

- [Configuration Guide](config.md)
- [Feature Documentation](../features/)
- [CLI Reference](../reference/cli.md)
