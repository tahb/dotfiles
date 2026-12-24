package hook

import "testing"

const worktreeDeny = `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"Worktrees must live under .agents/worktrees/<slug>. Use: git worktree add .agents/worktrees/<TS>-<slug> -b <ticket-number>-<desc>"}}` + "\n"

func TestWorktreePathDenies(t *testing.T) {
	tests := []string{
		"git worktree add ../x -b y",
		"rtk git worktree add /tmp/x",
		"cd r && git worktree add x",
		"git worktree add",
		"git\tworktree\tadd\tx",
	}
	for _, cmd := range tests {
		t.Run(cmd, func(t *testing.T) {
			got := WorktreePath(cmd)
			want := Result{Code: 0, Stdout: worktreeDeny}
			if got != want {
				t.Errorf("WorktreePath(%q) = %+v, want deny", cmd, got)
			}
		})
	}
}

func TestWorktreePathAllows(t *testing.T) {
	tests := []string{
		"git worktree add .agents/worktrees/20261224-x -b y",
		"git worktree list",
		"git worktree addx",
		"mygit worktree add x",
		"",
	}
	for _, cmd := range tests {
		t.Run(cmd, func(t *testing.T) {
			if got := WorktreePath(cmd); got != (Result{}) {
				t.Errorf("WorktreePath(%q) = %+v, want allow", cmd, got)
			}
		})
	}
}
