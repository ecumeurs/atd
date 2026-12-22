#!/bin/bash
# Replays the sync commits of fixtures/sync-commits.txt: for each, checks out
# the commit in a throwaway worktree and runs the old and the new atd check.
# The file does not record where each sync's batch of work started, so the
# base used here is a guess: the previous commit whose subject says
# "post-task sync" (or the parent commit when there is none).
# Usage: replay.sh <atd-old> <atd-new>
set -u
OLD=$1; NEW=$2
FIX=/home/bastien/work/atd_fable/fixtures
WT=/home/bastien/work/atd_fable/replay/wt
printf '%-18s %-9s %8s %8s | %9s %6s | %8s %6s %8s %6s\n' project commit listed shown old-plain exit since exit whole untagged
grep -v '^#' $FIX/sync-commits.txt | while read proj sha listed shown; do
  rm -rf $WT; git -C $FIX/$proj worktree prune
  git -C $FIX/$proj worktree add -q --detach $WT $sha 2>/dev/null || { echo "$proj $sha: cannot check out"; continue; }
  cd $WT
  oldplain=$($OLD check 2>/dev/null); oldexit=$?
  oldn=$(echo "$oldplain" | grep -c ' \(OK\|NO_IMPL\|NO_TESTS\|DEPRECATED\) *$')
  base=$(git log --grep='post-task sync' -n 2 --format=%H HEAD | sed -n 2p)
  [ -z "$base" ] && base=HEAD~1
  ncommits=$(git rev-list --count $base..HEAD)
  new=$($NEW check --since $base 2>&1); newexit=$?
  newn=$(echo "$new" | sed -n 's/.*; \([0-9]*\) atoms in scope/\1/p')
  whole=$($NEW check --since $base --whole-files 2>&1)
  wholen=$(echo "$whole" | sed -n 's/.*; \([0-9]*\) atoms in scope/\1/p')
  unt=$(echo "$new" | sed -n 's/^Changed declarations no tag covers: \([0-9]*\) .*/\1/p')
  plain=$($NEW check 2>&1); plainexit=$?
  printf '%-18s %-9s %8s %8s | %9s %6s | %8s %6s %8s %6s  (%s commits; new plain exit %s)\n' $proj $sha $listed $shown $oldn $oldexit "$newn" $newexit "$wholen" "${unt:-0}" $ncommits $plainexit
  cd /
done
rm -rf $WT; for p in arch_gm retro-hamsters-ds; do git -C $FIX/$p worktree prune; done
