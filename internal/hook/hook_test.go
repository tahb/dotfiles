package hook

import (
	"strings"
	"testing"
)

var hookNames = []string{
	"block-dangerous-git",
	"block-commit-message-noise",
	"enforce-worktree-path",
}

func TestRunAllowsUnusableInput(t *testing.T) {
	inputs := map[string]string{
		"malformed json":     `{not json`,
		"empty input":        ``,
		"missing command":    `{"tool_input":{}}`,
		"missing tool_input": `{}`,
		"non-string command": `{"tool_input":{"command":42}}`,
		"null command":       `{"tool_input":{"command":null}}`,
		"object command":     `{"tool_input":{"command":{"a":"git push"}}}`,
	}
	for _, name := range hookNames {
		for label, in := range inputs {
			t.Run(name+"/"+label, func(t *testing.T) {
				got, err := Run(name, strings.NewReader(in))
				if err != nil {
					t.Fatalf("Run(%q) error: %v", name, err)
				}
				if got != (Result{}) {
					t.Errorf("Run(%q, %q) = %+v, want allow", name, in, got)
				}
			})
		}
	}
}

func TestRunDispatchesCommand(t *testing.T) {
	in := `{"tool_input":{"command":"git push"}}`
	got, err := Run("block-dangerous-git", strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if got.Code != 2 {
		t.Errorf("Code = %d, want 2", got.Code)
	}
}

func TestRunUnknownHook(t *testing.T) {
	if _, err := Run("nope", strings.NewReader(`{}`)); err == nil {
		t.Error("want error for unknown hook")
	}
}
