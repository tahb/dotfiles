#!/bin/bash
# Reject git commit commands whose message carries a Co-Authored-By trailer
# or a ticket-number prefix (e.g. "BR-1234 ..."). Exits 2 to block.

INPUT=$(cat)
COMMAND=$(echo "$INPUT" | jq -r '.tool_input.command')

echo "$COMMAND" | grep -qE 'git( +-[^ ]+( +[^ -][^ ]*)?)* +commit' || exit 0

if echo "$COMMAND" | grep -qiE 'co-authored-by'; then
  echo "BLOCKED: commit messages must not contain a Co-Authored-By trailer. Retry without it." >&2
  exit 2
fi

if echo "$COMMAND" | grep -qE -- "-m +[\"']?\[?[A-Za-z]+-[0-9]+\]?[: ]"; then
  echo "BLOCKED: commit subjects must not start with a ticket number. Use a plain imperative message." >&2
  exit 2
fi

# Require a body: a second -m, or a blank line followed by real text (heredoc).
# Skipped when there is no inline message (-F, editor, --no-edit).
MSG_FLAG='(^| )(-[a-zA-Z]*m|--message)( |=)'
echo "$COMMAND" | grep -qE -- "$MSG_FLAG" || exit 0
[ "$(echo "$COMMAND" | grep -oE -- "$MSG_FLAG" | wc -l)" -ge 2 ] && exit 0
echo "$COMMAND" | awk '
  /^[[:space:]]*$/ { blank = 1; next }
  blank && !/^[[:space:]]*(EOF|\)|"|'"'"')+[[:space:]]*$/ { found = 1 }
  { blank = 0 }
  END { exit !found }' && exit 0

echo "BLOCKED: commit needs a non-empty description (body) after the subject. Add one." >&2
exit 2
