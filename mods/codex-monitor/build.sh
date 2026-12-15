#!/bin/sh
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Builds "Downshift Monitor.app": the Codex band (menu bar) and pane. macOS only.
set -eu
cd "$(dirname "$0")/../.."
app="${1:-dist/Downshift Monitor.app}"
target="$app/Contents"
mkdir -p "$target/MacOS" "$target/Resources"
cp mods/codex-monitor/Info.plist "$target/"
# Everything shown is decided by `downshift panel` (internal/agentpanel); the app only draws it.
swiftc -warnings-as-errors -O mods/codex-monitor/*.swift -o "$target/MacOS/DownshiftMonitor"
codesign --force --sign - "$app"
codesign --verify "$app"
