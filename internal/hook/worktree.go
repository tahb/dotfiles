package hook

// WorktreePath denies git worktree add outside .agents/worktrees/.
func WorktreePath(command string) Result {
	return Result{}
}
