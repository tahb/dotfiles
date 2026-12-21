#!/usr/bin/env bash
set -euo pipefail
# Build the menu bar app and (re)start its LaunchAgent. Safe to re-run.
# Separate from install.sh so `pomodoro start` (run from the menu) never kills the menu.

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LABEL=com.thipkin.pomodoro-menu
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"
BIN="$HOME/.local/state/pomodoro/pomodoro-menu"

mkdir -p "$HOME/Library/LaunchAgents" "$HOME/.local/state/pomodoro"
swiftc -O "$DIR/pomodoro-menu.swift" -o "$BIN"
sed "s|__HOME__|$HOME|g" "$DIR/$LABEL.plist" >"$PLIST"

launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
launchctl bootstrap "gui/$(id -u)" "$PLIST"
