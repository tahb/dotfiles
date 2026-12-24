# Retro

Receives: `$LOG` (`gate-log.md` in the run dir), `$PLAN`, `$BASE`, repo path.
Goal: cut wasted tokens. Find where the run spent effort it shouldn't have:
the user steering off the proposal, redone steps, repeated questions, needless
check-ins, gates that always pass. Find why, and recommend follow-ups so the
next run is cheaper. Read-only: never edit code or open a PR.

## Steps

1. Read `$LOG` (gate answers, rejections, corrections, quoted verbatim). Empty
   → return `no-op`. Skip entries where the ask was ambiguous (not agent fault).
2. Find the cause of the rest: grep the pattern the agent copied, or check
   `CLAUDE.md`, `AGENTS.md`, `README.md` and memory for a missing rule. A rule
   that exists but was ignored is an enforcement problem, not a missing rule.
   For friction, find the pipeline step or prompt that forced the interruption.
3. Group by cause. Return at most 3 recommendations, most impactful first
   (recurrence × tokens wasted). Drop the rest.

## Output

Numbered in impact order, then `N recommendations from M feedback entries`:

```text
### <title> [rule|fix-existing|exemplar|pipeline]
Seen: <user quote, with its gate>
Cause: <why the agent went that way, with file refs>
Do: <one atomic follow-up task; name the file or paths>
```

Order a `fix-existing` before its `rule`. Quote the user. No cause found → say
so, don't guess. No rule for a one-off preference. Follow-ups are proposals; the
main agent asks which to adopt.
