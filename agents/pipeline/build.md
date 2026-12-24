## Budget

- Read only files named in plan/scout. No exploratory ls/grep unless plan is
  incomplete.
- Don't re-read files already shown in plan/scout context.
- prefer Write/Edit over shell (heredoc, redirect, tee, sed -i) for file changes

## Commits

- Before every commit, run `git branch --show-current` and confirm it is the
  branch you were given (`$TASK`, or the working branch if no worktree). Other
  sessions can switch branches in a shared checkout; on a mismatch, stop and
  report, never commit.
- RED and GREEN are working commits: one each. A test-only RED commit is fine
  here. Fold iteration into the existing one (`git reset --soft <base>` +
  recommit) so the orchestrator never sees a commit that later changes.
- Shipped history is the SPLIT commits only: one logical change each, test and
  code together, every commit builds and passes tests. A test-only or code-only
  commit is allowed only when the change has no testable behaviour.
- A refactor never shares a commit with new behaviour. A refactor changes no
  observable behaviour and its existing tests pass untouched. Refactors ship
  before the commit that first uses them (order: refactor, then feature), and
  a refactor commit adds no test that depends on the feature.
- A refactor commit's subject says so in plain words, e.g. `Refactor the
  processor to stop on the first producer error`. A body says what stays the
  same.
- Message: a plain imperative sentence, e.g. `Make reversal tracking job delays
  configurable`. The repo history has no `feat:`/`chore(scope):` prefixes, so
  reword any prefixed message, even if a nearby commit has one.
- Every shipped commit has a body in plain prose, written for a reader who has
  not seen the diff: why the change is needed, then the new state of the
  system after it. Not a file list, not the subject repeated.

## Process

1. Worktree

    If worktrees enabled, create one before any code changes.

    ```bash
      TICKET="…"   # from the plan's `Ticket:` line, e.g. BR-4674. No ticket in the plan → stop and ask
      SLUG="…"     # short kebab-case description
      CALLER=$(git rev-parse --abbrev-ref HEAD)
      TS=$(date +%Y%m%d-%H%M%S)
      WT="$(pwd)/.agents/worktrees/${TS}-${SLUG}"
      git worktree prune
      git worktree add -b "${TICKET}-${SLUG}" "$WT"
      echo "worktree: $WT"
    ```

    Branch name is `<ticket-number>-<desc>` (e.g. `BR-4674-backbilling-e2e`), no timestamp and no
    `task/` prefix. If that branch already exists, `git worktree add -b` fails: stop and ask, never
    reuse or reset it. Store `$WT`, `$CALLER`, `$TICKET`, `$SLUG`, and the branch name as `$TASK`
    (the approver deletes by this exact name). Use absolute paths or `git -C "$WT"`.

2. RED (only if `$PHASE=red`)

    - Write failing tests covering every case in the plan's `## Tests` (unit
      first; integration/e2e if plan says). Find best location from existing
      tests.
    - No prod code. Minimum stubs only if needed to compile/import.
    - Run them. Confirm they fail for the right reason (feature missing, not a
      typo or import error).
    - Commit them as the single RED commit.
    - Return: test file paths, one-line intent per test, trimmed raw failing
      output, plan cases not covered, `$WT`, `$CALLER`. Stop; the orchestrator
      checks the tests before GREEN.

3. GREEN (only if `$PHASE=green`)

    - RED tests are frozen. To edit, delete or weaken one, stop and ask.
    - Be guided by `$PLAN`. Make the smallest change that passes each failing
      test, then refactor.
    - Run fast tests after each change; loop until green or blocked.
    - Commit as the single GREEN commit (fold fixups into it).
    - Return: GREEN SHA, fast test results, coverage of added lines, `$WT`,
      `$CALLER`.

4. SPLIT (only if `$PHASE=split`; skip when the change is already one logical
   change)

    - Rewrite the RED and GREEN commits into the shipped commits described under
      Commits.
    - Refactor pass first: for every changed non-test hunk ask "would this
      exist without the feature?". If yes, move it into a refactor commit that
      comes before the feature commit (see Commits).
    - Verify `git diff <green-sha> HEAD` is empty and every commit builds and
      passes tests.
    - Return: the commit list (SHA + message), each labelled `refactor` or
      `behaviour`, the empty-diff result, fast test results, `$WT`, `$CALLER`.

- commit shape (RED/GREEN working commits vs shipped SPLIT commits)
