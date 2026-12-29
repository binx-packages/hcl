#!/bin/sh
# The same work with this package, Go and Rust: three runs each, taking turns, the
# best of each kept. Needs Go, Rust and python3. BINX=another ./run.sh builds with
# another compiler. What it builds stays in .binx/bench.
set -eu
cd "$(dirname "$0")"

binx=${BINX:-binx}
dir="$(cd .. && pwd)/.binx/bench"
mkdir -p "$dir/data"

$binx build speed.bx -o "$dir/speed" >/dev/null
$binx build --unchecked speed.bx -o "$dir/tuned" >/dev/null
(cd go && go build -o "$dir/go" .)
(cd rust && nice cargo build --release --quiet --target-dir "$dir/target")
python3 files.py "$dir/data"

turns() {
  for turn in 1 2 3; do
    nice "$dir/speed" "$dir/data"
    nice "$dir/tuned" "$dir/data" | sed 's/~hcl~/~hcl (tuned)~/'
    nice "$dir/go" "$dir/data"
    nice "$dir/target/release/hclbench" "$dir/data"
  done
}

uptime
turns > "$dir/all.txt"
uptime

python3 - "$dir/all.txt" <<'P'
import sys
best = {}
for line in open(sys.argv[1]):
    what, who, time = line.strip().split("~")
    best[what, who] = min(float(time), best.get((what, who), 1e12))
names = list(dict.fromkeys(w for _, w in best))
print("| ms | " + " | ".join(names) + " |")
print("|---" * (len(names) + 1) + "|")
for what in dict.fromkeys(w for w, _ in best):
    print(f"| {what} | " + " | ".join(f"{best[what, n]:,.1f}" if (what, n) in best else "-" for n in names) + " |")
P
