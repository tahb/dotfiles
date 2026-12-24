package main

import (
	"bytes"
	"strings"
	"testing"
)

func runCLI(args []string, stdin string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func TestUsage(t *testing.T) {
	tests := map[string][]string{
		"no args":            {},
		"unknown subcommand": {"bogus"},
		"hook without name":  {"hook"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := runCLI(args, "")
			if code != 2 {
				t.Errorf("code = %d, want 2", code)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			if !strings.Contains(strings.ToLower(stderr), "usage") {
				t.Errorf("stderr = %q, want usage", stderr)
			}
		})
	}
}

func TestHookUnknownName(t *testing.T) {
	code, _, stderr := runCLI([]string{"hook", "nope"}, "{}")
	if code != 1 {
		t.Errorf("code = %d, want 1", code)
	}
	if stderr == "" {
		t.Error("want error on stderr")
	}
}

func TestHookBlocksDangerousGit(t *testing.T) {
	code, stdout, stderr := runCLI(
		[]string{"hook", "block-dangerous-git"},
		`{"tool_input":{"command":"git push"}}`,
	)
	if code != 2 {
		t.Errorf("code = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "BLOCKED") {
		t.Errorf("stderr = %q, want BLOCKED", stderr)
	}
}

func TestHookAllowsGitStatus(t *testing.T) {
	code, stdout, stderr := runCLI(
		[]string{"hook", "block-dangerous-git"},
		`{"tool_input":{"command":"git status"}}`,
	)
	if code != 0 || stdout != "" || stderr != "" {
		t.Errorf("got (%d, %q, %q), want (0, empty, empty)", code, stdout, stderr)
	}
}

func TestHookWorktreeDenyJSON(t *testing.T) {
	code, stdout, stderr := runCLI(
		[]string{"hook", "enforce-worktree-path"},
		`{"tool_input":{"command":"git worktree add ../x"}}`,
	)
	if code != 0 {
		t.Errorf("code = %d, want 0", code)
	}
	if !strings.Contains(stdout, `"permissionDecision":"deny"`) {
		t.Errorf("stdout = %q, want deny JSON", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}
