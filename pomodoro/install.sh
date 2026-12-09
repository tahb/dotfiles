#!/usr/bin/env bash
set -euo pipefail
# Install and (re)start the pomodoro LaunchAgent. Safe to re-run.

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LABEL=com.thipkin.pomodoro
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"

mkdir -p "$HOME/Library/LaunchAgents" "$HOME/.local/state/pomodoro"
sed "s|__HOME__|$HOME|g" "$DIR/$LABEL.plist" >"$PLIST"

launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
launchctl bootstrap "gui/$(id -u)" "$PLIST"
