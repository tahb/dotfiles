#!/bin/bash
# Block dangerous git commands via Claude PreToolUse hook.
# Reads tool input from stdin (JSON), checks command against
# dangerous patterns. Exits 2 to block if matched.

INPUT=$(cat)
COMMAND=$(echo "$INPUT" | jq -r '.tool_input.command')

DANGEROUS_PATTERNS=(
  "git push"
  "git reset --hard"
  "git clean -fd"
  "git clean -f"
  "git checkout \."
  "git restore \."
  "push --force"
  "reset --hard"
  "gh pr create"
  "gh stack submit.*--auto"
  "gh api .*pulls"
)

for pattern in "${DANGEROUS_PATTERNS[@]}"; do
  if echo "$COMMAND" | grep -qE "$pattern"; then
    echo "BLOCKED: '$COMMAND' matches dangerous pattern '$pattern'. The user has prevented you from doing this." >&2
    exit 2
  fi
done

exit 0
