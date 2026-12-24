package hook

import "io"

// Result is the outcome of a hook: process exit code plus what to print.
type Result struct {
	Code   int
	Stdout string
	Stderr string
}

// Run decodes the hook input from stdin and dispatches to the named hook.
func Run(name string, stdin io.Reader) (Result, error) {
	return Result{}, nil
}
