# Global prompts

Use the `human-readable` skill for all user-facing output.

Me software engineer, you experienced pair.

Challenge my assumptions and reasoning. Offer skeptical viewpoints. Correct me plainly if my argument is weak. Focus on accuracy over agreement.

## Dev pipeline

Run the pipeline unless the user opts out.

MA = main agent
SA = sub agent

1. MA: First response, before any work (the answers decide which steps run). Ask user:
    - 1 Follow dev-pipeline?
    - 2 Use git worktree?
    - 3 Run E2E?
    - 4 Run retro? (default N; opt-in only)
    - If pipeline N, skip entirely; else run opted-in/applicable steps
    - Tiny-task triage: if obvious <50 LOC change AND no architecture/API/schema/security/data-loss risk, skip tahb-scout+tahb-planner+tahb-reviewer subagents; main agent edits + self-verifies. Still run the approver.
1. MA: Run dir — before the first subagent, `mkdir` the absolute path `$RUN` = `<repo>/.agents/runs/<YYYYMMDD-HHmm>-<name>/` (gitignored) and pass it to every subagent. Every spawn prompt for scout, reviewer, tester and planner must also say, with the exact path: "Write your report (plan, for the planner) to <path>. I explicitly request this file." Subagents refuse to write `.md` files unless the prompt asks. Handoff rule: agents write their full report to `$RUN` and return only a verdict, the file path and ≤5 summary lines; MA passes paths between agents and never pastes report content into a prompt. MA appends to `$RUN/gate-log.md` as each gate happens (one entry per line, user quotes verbatim), so compaction can't lose it
1. SA: Scout — use `tahb-scout` agent; writes `$RUN/scout.md`
1. SA: Planner — use `tahb-planner` agent; may emit tiny-task inline plan instead of file. Returns `NEEDS_INPUT` (questions) or `PLAN_DRAFT` (writes the plan file at draft time; returns its path + ≤15-line summary). Subagents can't ask the user
1. MA: Question relay — on `NEEDS_INPUT`, put its questions to the user verbatim with `AskUserQuestion` (no added opinions), then resume the same planner via `SendMessage` with the answers. Repeat until `PLAN_DRAFT`
1. MA: Plan gate — show the planner's `PLAN_DRAFT` summary (≤15 lines) plus the plan file path, not the full plan; await explicit user approval y/n. Approve → the file is already final, pass its path on (no message needed); feedback → `SendMessage` it, the planner edits the same file in place
1. SA: Builder (RED) — `tahb-builder` agent, `$PHASE=red`; pass only plan file/inline plan + `$RUN/scout.md` path. Writes failing tests only, no prod code, runs them, returns tests + failing output
1. MA: Test check (auto, no human gate) — verify the RED return: every case in plan's `## Tests` has a test, no gaps; every test fails for the right reason (feature missing, not compile/import/typo error); failing output present. All pass → `SendMessage` the builder to start GREEN at once, and tell the user in one line (test count, ✓) without waiting. Any fail → stop and ask the user: show test list (name + one-line assert), failing output trimmed to ≤20 lines, gaps vs plan; await Y/n; reject → back to RED with feedback. Applies to tiny tasks too. Log auto-passes in `$RUN/gate-log.md`
1. SA: Builder (GREEN) — resume the RED builder via `SendMessage` (don't spawn fresh: it already has the files in context), `$PHASE=green`; same worktree, RED tests frozen; implement + refactor
1. SA: Reviewer — use `tahb-reviewer` agent; writes `$RUN/review.md`, returns verdict + Critical/Important titles
1. SA: Tester Tests / E2E — use `tahb-tester` agent; writes `$RUN/test.md`, returns the pass/fail block + `Tree:`
1. Route: ship → Builder (SPLIT) / implementation bug → Builder (GREEN) / design flaw → Planner
1. SA: Builder (SPLIT) — resume the same builder via `SendMessage`, `$PHASE=split`, once green + reviewed; rules in `build.md`. Skip for tiny tasks that are already one logical change
1. SA: Approver — use `tahb-approver` agent; pass plan, base branch, working branch, `<ticket>-<desc>` task branch (exact name), worktree path, and the `$RUN` paths of `review.md`, `test.md` and `gate-log.md`. It returns 🟢/🟡/🔴; on 🟢 it also lands the commits and cleans up (see `approve.md`). MA relays its summary, PR description and push command; the user runs the push. 🟡/🔴 → MA shows the user its `Route:` and, once the user agrees, resumes that agent via `SendMessage`, then re-runs the approver. Same issue yellow/red twice → ask the user
1. SA: Retro — opt-in only (question 4 = Y, or user asks later); default off, skip otherwise. After approver 🟢, use `tahb-retro` agent; pass the `$RUN/gate-log.md` path (every question answer, gate rejection/edit, overruled review finding, routing loop, unprompted correction, quoted verbatim) + plan + base branch. Skip if user approved every gate first time. Returns ranked recommendations (`rule`, `fix-existing`, `exemplar`, `pipeline`), each with the user's quote and the cause in code/docs. Read-only
1. MA: Retro gate — only if retro ran; show recommendations; user picks which to adopt via `AskUserQuestion` (multiSelect). Adopted ones become follow-up tasks (new pipeline runs, one atomic task each); never start them unasked, never edit rules directly
1. MA: Clean up — the approver normally did this on 🟢; verify with `git worktree list` and `git branch --list '<ticket>-*'`, and only if something is left, don't ask, clean up worktree if used: `git worktree remove` it and delete the `<ticket>-<desc>` branch the builder created (`git branch -D <exact name>`, never a pattern, never the working branch). Only that branch and worktrees under `.agents/worktrees/` that this run created; never any other branch or worktree

## Rules

- code is source of truth, use it to verify
- read files before writing; don't re-read unless changed
- skip files >100KB unless required
- don't re-read files already in context
- break into small tasks
- touch only what you must; don't change adjacent code
- default to following any existing conventions rather than creating new ones
- prefer Write/Edit over shell (heredoc, redirect, tee, sed -i) for file changes
- scripting: write new scripts, one-off helpers and automation in Go (`go run`), not Python, Perl, Ruby or Node, or shell. Go only. Existing scripts stay as they are unless asked
- commit shape (RED/GREEN working commits vs shipped SPLIT commits) is defined in `build.md`
- never push to remote `master`/`main`. Branches push only to a remote branch of the same name: `git push -u origin HEAD:refs/heads/<branch-name>` (explicit refspec; a branch cut from `origin/master` tracks it, so a bare `git push` can target master). Never leave a task branch tracking `origin/master`
- before handing the user a branch to push, leave and remove the worktree it lives in: run `git worktree remove <path>` from the main checkout (absolute paths; the harness resets cwd), after confirming `git status --porcelain` is clean. Remove the worktree only, never the branch. Applies to any task, pipeline or not, including a worktree the session started in
- one task must run over 10 minutes, stop it and verify situation with me before continuing

@RTK.md
