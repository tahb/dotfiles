package hook

import "testing"

const (
	coAuthorMsg = "BLOCKED: commit messages must not contain a Co-Authored-By trailer. Retry without it.\n"
	ticketMsg   = "BLOCKED: commit subjects must not start with a ticket number. Use a plain imperative message.\n"
	bodyMsg     = "BLOCKED: commit needs a non-empty description (body) after the subject. Add one.\n"
)

func heredocCommit(body string) string {
	return "git commit -m \"$(cat <<'EOF'\n" + body + "\n)\""
}

func TestCommitMessageNoiseBlocks(t *testing.T) {
	tests := []struct {
		name string
		cmd  string
		msg  string
	}{
		{"coauthor", `git commit -m a -m "Co-Authored-By: x"`, coAuthorMsg},
		{"coauthor lowercase", `git commit -m a -m "co-authored-by: x"`, coAuthorMsg},
		{"coauthor beats ticket", `git commit -m "BR-1 x" -m "Co-Authored-By: a"`, coAuthorMsg},
		{"ticket plain", `git commit -m "BR-1 Fix" -m body`, ticketMsg},
		{"ticket bracket", `git commit -m "[BR-1] Fix" -m body`, ticketMsg},
		{"ticket colon", `git commit -m 'BR-1: Fix' -m body`, ticketMsg},
		{"ticket unquoted", `git commit -m BR-1 x`, ticketMsg},
		{"ticket beats body", `git commit -m "BR-1 Fix"`, ticketMsg},
		{"single -m", `git commit -m "x"`, bodyMsg},
		{"single -am", `git commit -am "x"`, bodyMsg},
		{"single --message", `git commit --message x`, bodyMsg},
		{"git -C commit", `git -C /r commit -m x`, bodyMsg},
		{"rtk git commit", `rtk git commit -m x`, bodyMsg},
		{"heredoc closing tokens only", heredocCommit("subject\n\nEOF"), bodyMsg},
		{"heredoc quote tokens only", heredocCommit("subject\n\n\"\n'"), bodyMsg},
		{"whitespace-only line is blank", heredocCommit("subject\n  \n)"), bodyMsg},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CommitMessageNoise(tt.cmd)
			want := Result{Code: 2, Stderr: tt.msg}
			if got != want {
				t.Errorf("CommitMessageNoise(%q) = %+v, want %+v", tt.cmd, got, want)
			}
		})
	}
}

func TestCommitMessageNoiseAllows(t *testing.T) {
	tests := []struct {
		name string
		cmd  string
	}{
		{"not a commit status", "git status"},
		{"not a commit log grep", "git log --grep commit"},
		{"-F file", "git commit -F f"},
		{"--no-edit", "git commit --no-edit"},
		{"bare commit", "git commit"},
		{"two -m", "git commit -m a -m b"},
		{"-am and -m", "git commit -am a -m b"},
		{"--message= and -m", "git commit --message=a -m b"},
		{"ticket mid subject", `git commit -m "Fix BR-1 thing" -m body`},
		{"heredoc with body", heredocCommit("subject\n\nbody text")},
		{"body after second blank", heredocCommit("subject\n\nEOF\n\nbody")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CommitMessageNoise(tt.cmd); got != (Result{}) {
				t.Errorf("CommitMessageNoise(%q) = %+v, want allow", tt.cmd, got)
			}
		})
	}
}
