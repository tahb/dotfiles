package hook

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Result is the outcome of a hook: process exit code plus what to print.
type Result struct {
	Code   int
	Stdout string
	Stderr string
}

var hooks = map[string]func(string) Result{
	"block-dangerous-git":        DangerousGit,
	"block-commit-message-noise": CommitMessageNoise,
	"enforce-worktree-path":      WorktreePath,
}

// Run decodes the hook input from stdin and dispatches to the named hook.
// Unusable input is allowed, matching the shell hooks.
func Run(name string, stdin io.Reader) (Result, error) {
	fn, ok := hooks[name]
	if !ok {
		return Result{}, fmt.Errorf("unknown hook %q", name)
	}
	var in struct {
		ToolInput struct {
			Command any `json:"command"`
		} `json:"tool_input"`
	}
	if err := json.NewDecoder(stdin).Decode(&in); err != nil {
		return Result{}, nil
	}
	command, ok := in.ToolInput.Command.(string)
	if !ok {
		return Result{}, nil
	}
	return fn(command), nil
}

// anyLine reports whether re matches any line, as grep does.
func anyLine(re *regexp.Regexp, s string) bool {
	for _, line := range strings.Split(s, "\n") {
		if re.MatchString(line) {
			return true
		}
	}
	return false
}
