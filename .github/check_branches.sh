#!/bin/bash
# Lint and test every fix/* and add/* branch of this repository that falls in this shard.
#
#   bash check_branches.sh <shard> <number of shards>
shard=$1; of=$2; fail=0; i=0
heads=$(git ls-remote --heads origin 'refs/heads/fix/*' 'refs/heads/add/*') || { echo "cannot list the branches"; exit 1; }
list=$(echo "$heads" | awk '{print $2}' | sed 's#^refs/heads/##')
[ -n "$list" ] || { echo "no fix/* or add/* branches found: nothing checked"; exit 1; }
for r in $list; do
  n=$((i % of)); i=$((i + 1)); [ $n -eq "$shard" ] || continue
  git fetch -q --depth=1 origin "refs/heads/$r" || { echo "RESULT $r FETCH-FAILED"; fail=1; continue; }
  git checkout -q --force --detach FETCH_HEAD || { echo "RESULT $r CHECKOUT-FAILED"; fail=1; continue; }
  "$RUNNER_TEMP/bin/golangci-lint" run --timeout=20m --max-same-issues=0 --max-issues-per-linter=0 > lint.log 2>&1; l=$?
  go test ./backend/... ./internal/... ./pkg/gcs/... ./pkg/reactable/... > test.log 2>&1; t=$?
  echo "RESULT $r $(git rev-parse --short HEAD) lint=$l test=$t"
  [ $l -eq 0 ] || { echo "::group::lint $r"; cat lint.log; echo "::endgroup::"; fail=1; }
  [ $t -eq 0 ] || { echo "::group::test $r"; grep -v -E '^ok|no test files' test.log | tail -150; echo "::endgroup::"; fail=1; }
  rm -f lint.log test.log
done
exit $fail
