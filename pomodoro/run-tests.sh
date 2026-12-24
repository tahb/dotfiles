#!/bin/bash
# Run every test-*.sh in this folder; exit 1 if any fail or none are found.
cd "$(dirname "$0")" || exit 1

runs=0
failed=0
for t in test-*.sh; do
  [[ -e $t ]] || continue
  echo "== $t"
  runs=$((runs + 1))
  ./"$t" || failed=$((failed + 1))
done

if ((runs == 0)); then
  echo "ERROR: no tests found"
  exit 1
fi

echo "$((runs - failed))/$runs passed"
((failed == 0)) || exit 1
