#!/bin/sh
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Builds (when sources changed) and opens the Codex band and pane.
# Usage: mods/codex-monitor/run.sh [codex-conversation-id]
# With no id the monitor follows the latest Codex conversation.
set -eu
cd "$(dirname "$0")/../.."
app="dist/Downshift Monitor.app"
bin="$app/Contents/MacOS/DownshiftMonitor"
if [ ! -x "$bin" ] || [ -n "$(find mods/codex-monitor -newer "$bin" -type f 2>/dev/null | head -1)" ]; then
  mods/codex-monitor/build.sh "$app"
fi
downshift="${DOWNSHIFT_BIN:-$(command -v downshift)}"
pkill -f "$bin" 2>/dev/null || true
open -n "$app" --args "$downshift" "$@"
