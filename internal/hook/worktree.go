package hook

import "regexp"

var (
	worktreeAddRe = regexp.MustCompile(
		`(^|[[:space:]])(rtk[[:space:]]+)?git[[:space:]]+worktree[[:space:]]+add([[:space:]]|$)`)
	worktreeDirRe = regexp.MustCompile(`\.agents/worktrees/`)
)

const worktreeDenyJSON = `{"hookSpecificOutput":{"hookEventName":"PreToolUse",` +
	`"permissionDecision":"deny","permissionDecisionReason":` +
	`"Worktrees must live under .agents/worktrees/<slug>. Use: git worktree add ` +
	`.agents/worktrees/<TS>-<slug> -b <ticket-number>-<desc>"}}` + "\n"

// WorktreePath denies git worktree add outside .agents/worktrees/.
func WorktreePath(command string) Result {
	if !anyLine(worktreeAddRe, command) || anyLine(worktreeDirRe, command) {
		return Result{}
	}
	return Result{Stdout: worktreeDenyJSON}
}
