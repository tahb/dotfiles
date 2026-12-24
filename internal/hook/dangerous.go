package hook

import (
	"fmt"
	"regexp"
)

type dangerousPattern struct {
	raw string
	re  *regexp.Regexp
}

var dangerousPatterns = compilePatterns(
	"git push",
	"git reset --hard",
	"git clean -fd",
	"git clean -f",
	`git checkout \.`,
	`git restore \.`,
	"push --force",
	"reset --hard",
	"gh pr create",
	"gh stack submit.*--auto",
	"gh api .*pulls",
)

func compilePatterns(raws ...string) []dangerousPattern {
	patterns := make([]dangerousPattern, len(raws))
	for i, raw := range raws {
		patterns[i] = dangerousPattern{raw: raw, re: regexp.MustCompile(raw)}
	}
	return patterns
}

// DangerousGit blocks risky git and gh commands.
func DangerousGit(command string) Result {
	for _, p := range dangerousPatterns {
		if anyLine(p.re, command) {
			return Result{
				Code: 2,
				Stderr: fmt.Sprintf("BLOCKED: '%s' matches dangerous pattern '%s'. "+
					"The user has prevented you from doing this.\n", command, p.raw),
			}
		}
	}
	return Result{}
}
