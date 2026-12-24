package hook

import (
	"regexp"
	"strings"
)

var (
	commitRe   = regexp.MustCompile(`git( +-[^ ]+( +[^ -][^ ]*)?)* +commit`)
	coAuthorRe = regexp.MustCompile(`(?i)co-authored-by`)
	ticketRe   = regexp.MustCompile(`-m +["']?\[?[A-Za-z]+-[0-9]+\]?[: ]`)
	msgFlagRe  = regexp.MustCompile(`(^| )(-[a-zA-Z]*m|--message)( |=)`)
	blankRe    = regexp.MustCompile(`^[[:space:]]*$`)
	closingRe  = regexp.MustCompile(`^[[:space:]]*(EOF|\)|"|')+[[:space:]]*$`)
)

const (
	coAuthorBlocked = "BLOCKED: commit messages must not contain a Co-Authored-By " +
		"trailer. Retry without it.\n"
	ticketBlocked = "BLOCKED: commit subjects must not start with a ticket number. " +
		"Use a plain imperative message.\n"
	bodyBlocked = "BLOCKED: commit needs a non-empty description (body) after the " +
		"subject. Add one.\n"
)

// CommitMessageNoise blocks commit messages with trailers, ticket prefixes or no body.
func CommitMessageNoise(command string) Result {
	if !anyLine(commitRe, command) {
		return Result{}
	}
	switch {
	case anyLine(coAuthorRe, command):
		return Result{Code: 2, Stderr: coAuthorBlocked}
	case anyLine(ticketRe, command):
		return Result{Code: 2, Stderr: ticketBlocked}
	case messageFlags(command) == 1 && !hasBody(command):
		return Result{Code: 2, Stderr: bodyBlocked}
	}
	return Result{}
}

func messageFlags(command string) int {
	n := 0
	for _, line := range strings.Split(command, "\n") {
		n += len(msgFlagRe.FindAllString(line, -1))
	}
	return n
}

// hasBody mirrors the awk rule: a non-blank line after a blank one that is
// not just closing tokens.
func hasBody(command string) bool {
	blank := false
	for _, line := range strings.Split(command, "\n") {
		if blankRe.MatchString(line) {
			blank = true
			continue
		}
		if blank && !closingRe.MatchString(line) {
			return true
		}
		blank = false
	}
	return false
}
