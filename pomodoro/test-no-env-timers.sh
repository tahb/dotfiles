#!/bin/bash
# Timers must be fixed: POMODORO_*_SECS env vars must not change behaviour.
cd "$(dirname "$0")" || exit 1
fail=0

# 1. Behaviour: default total is 28800 / (3000 + 900) = 7. Overrides would change it.
got=$(POMODORO_WORK_SECS=60 POMODORO_BREAK_SECS=60 POMODORO_DAY_SECS=7200 ./pomodoro info | grep '^total=')
if [[ $got != total=7 ]]; then
  echo "FAIL: env overrides changed the timers (got '$got', want total=7)"
  fail=1
fi

# 2. No code reads a timer env var (comments excluded). Covers SNOOZE, TICK and
# DIALOG_WAIT, which `info` doesn't expose.
if grep -v '^[[:space:]]*#' pomodoro | grep -E 'POMODORO_(WORK|BREAK|SNOOZE|TICK|DIALOG_WAIT|DAY)_SECS'; then
  echo "FAIL: pomodoro still reads timer env vars"
  fail=1
fi

((fail == 0)) && echo "PASS"
exit $fail
