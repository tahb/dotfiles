package main

import (
	"fmt"
	"io"
	"os"

	"github.com/tahb/dotfiles/internal/hook"
)

const usage = "usage: dotfiles hook <name>\n"

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "hook" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	res, err := hook.Run(args[1], stdin)
	if err != nil {
		fmt.Fprintf(stderr, "dotfiles: %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, res.Stdout)
	fmt.Fprint(stderr, res.Stderr)
	return res.Code
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
