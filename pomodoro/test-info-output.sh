#!/bin/bash
# `info` output is parsed by pomodoro-menu.swift: key order and values must hold.
cd "$(dirname "$0")" || exit 1
fail=0

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export POMODORO_STATE=$tmp/state
export POMODORO_STREAK=$tmp/streak
echo "focus $(($(date +%s) + 300))" >"$POMODORO_STATE"

today=$(date +%F)
yesterday=$(date -v-1d +%F)

# Streak today: 4 done.
echo "$today 4" >"$POMODORO_STREAK"
out=$(./pomodoro info)

# T1. Exactly 6 lines, keys in order.
keys=$(echo "$out" | cut -d= -f1 | tr '\n' ',')
if [[ $keys != running,phase,left,done,total,stage, ]]; then
  echo "FAIL: keys are '$keys', want running,phase,left,done,total,stage,"
  fail=1
fi
if [[ $(echo "$out" | wc -l | tr -d ' ') != 6 ]]; then
  echo "FAIL: info printed other than 6 lines"
  fail=1
fi

# T2. Fixed total.
if ! echo "$out" | grep -q '^total=7$'; then
  echo "FAIL: missing line total=7"
  fail=1
fi

# T3. phase/left agree with running (launchd state is machine-dependent).
running=$(echo "$out" | sed -n 's/^running=//p')
left=$(echo "$out" | sed -n 's/^left=//p')
case $running in
1)
  if ! echo "$out" | grep -q '^phase=focus$'; then
    echo "FAIL: running=1 but phase is not focus"
    fail=1
  fi
  if ! [[ $left =~ ^[0-9]+$ ]] || ((left > 300)); then
    echo "FAIL: running=1 but left='$left', want integer 0..300"
    fail=1
  fi
  ;;
0)
  if ! echo "$out" | grep -q '^phase=$' || [[ $left != 0 ]]; then
    echo "FAIL: running=0 but phase/left are not empty/0"
    fail=1
  fi
  ;;
*)
  echo "FAIL: running='$running', want 0 or 1"
  fail=1
  ;;
esac

# T4. Streak today.
for want in done=4 stage=3; do
  if ! echo "$out" | grep -q "^$want\$"; then
    echo "FAIL: streak today: missing line $want"
    fail=1
  fi
done

# T5. Stale streak resets.
echo "$yesterday 4" >"$POMODORO_STREAK"
out=$(./pomodoro info)
for want in done=0 stage=0; do
  if ! echo "$out" | grep -q "^$want\$"; then
    echo "FAIL: stale streak: missing line $want"
    fail=1
  fi
done

# T6. Missing streak file.
export POMODORO_STREAK=$tmp/does-not-exist
out=$(./pomodoro info)
for want in done=0 stage=0; do
  if ! echo "$out" | grep -q "^$want\$"; then
    echo "FAIL: missing streak: missing line $want"
    fail=1
  fi
done

((fail == 0)) && echo "PASS"
exit $fail
