#!/bin/sh
# Asks HashiCorp's library what it says of the cases in tests/data, and prints where the
# answers of BinX differ:
#
#   ./run.sh               the cases of tests/data
#   ./run.sh 7 4000        4,000 cases of each kind made by chance, with 7 to start from
#
# Needs Go, and python3 for the second. What it builds stays in .binx/interop. Where we
# differ on purpose, the README says so.
set -eu
cd "$(dirname "$0")/.."

dir="$PWD/.binx/interop"
mkdir -p "$dir"
(cd interop/go && go build -o "$dir/gohcl" .)

if [ $# -eq 0 ]; then
  "$dir/gohcl" expressions tests/data/expressions.txt
  "$dir/gohcl" expressions tests/data/functions.txt
  for kind in files json layout; do
    "$dir/gohcl" "$kind" "tests/data/$kind.txt"
  done
  exit
fi

binx build tools/answers.bx -o "$dir/answers" >/dev/null
for kind in expressions files json layout; do
  python3 interop/chance.py "$kind" "$1" "${2:-1000}" "$dir/$kind.txt"
  "$dir/answers" "$kind" "$dir/$kind.txt"
  "$dir/gohcl" "$kind" "$dir/$kind.txt"
done
