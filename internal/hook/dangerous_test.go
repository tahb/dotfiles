package hook

import "testing"

func blockedMsg(cmd, pattern string) string {
	return "BLOCKED: '" + cmd + "' matches dangerous pattern '" + pattern +
		"'. The user has prevented you from doing this.\n"
}

func TestDangerousGitBlocks(t *testing.T) {
	tests := []struct {
		cmd     string
		pattern string
	}{
		{"git push origin main", "git push"},
		{"git reset --hard HEAD", "git reset --hard"},
		{"git clean -fd", "git clean -fd"},
		{"git clean -f", "git clean -f"},
		{"git checkout .", `git checkout \.`},
		{"git restore .", `git restore \.`},
		{"git -C x push --force", "push --force"},
		{"git -C x reset --hard", "reset --hard"},
		{"gh pr create", "gh pr create"},
		{"gh stack submit --auto", "gh stack submit.*--auto"},
		{"gh api repos/o/r/pulls", "gh api .*pulls"},
		{"git push --force", "git push"},
		{`echo "git push"`, "git push"},
		{"echo hi\ngit push", "git push"},
	}
	for _, tt := range tests {
		t.Run(tt.cmd, func(t *testing.T) {
			got := DangerousGit(tt.cmd)
			want := Result{Code: 2, Stderr: blockedMsg(tt.cmd, tt.pattern)}
			if got != want {
				t.Errorf("DangerousGit(%q) = %+v, want %+v", tt.cmd, got, want)
			}
		})
	}
}

func TestDangerousGitAllows(t *testing.T) {
	tests := []string{
		"git status",
		"git checkout main",
		"git restore a.go",
		"git clean -n",
		"gh pr view",
		"gh stack submit",
		"",
		"gh api x\npulls",
	}
	for _, cmd := range tests {
		t.Run(cmd, func(t *testing.T) {
			if got := DangerousGit(cmd); got != (Result{}) {
				t.Errorf("DangerousGit(%q) = %+v, want allow", cmd, got)
			}
		})
	}
}
