"""Makes cases by chance: chance.py KIND SEED COUNT TARGET

KIND is expressions (put together from all that the grammar has), or files, layout or json:
the cases of tests/data with letters added, taken out and doubled. No answers are in them:
tools/answers.bx writes those.
"""

import os
import random
import sys

kind, seed, count, target = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), sys.argv[4]
random.seed(seed)
data = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "tests", "data")

NAMES = ["city", "seats", "price", "open", "nothing", "cafes", "list", "set", "map", "later",
         "later_number", "later_list", "anything", "nosuch"]
PLAIN = ["1", "0", "2.5", "10", "-3", '"a"', '"b"', '"1"', '"true"', "true", "false", "null",
         '""', '"é"', "[]", "{}"]
SIGNS = "+ - * == != < <= > >= && || %".split()
ONE = ["tostring", "tolist", "toset", "tomap", "tonumber", "tobool", "keys", "values", "upper",
       "flatten", "reverse", "jsonencode", "can", "distinct", "compact", "sort", "abs", "length"]
TWO = ["concat", "merge", "try", "coalescelist", "setunion", "max", "min", "setproduct",
       "contains", "element", "zipmap", "join", "split", "setintersection"]
TYPES = ["string", "number", "bool", "list(string)", "set(number)", "map(string)", "list(any)",
         "map(any)", "object({a=string})", "tuple([string, any])"]


def expression(depth):
    if depth <= 0 or random.random() < 0.12:
        return random.choice(PLAIN + NAMES + PLAIN)

    def part():
        return expression(depth - 1)

    def some(most, make):
        return ", ".join(make() for _ in range(random.randrange(most)))

    pick = random.randrange(17)
    if pick < 4:
        return f"{part()} {random.choice(SIGNS)} {part()}"
    if pick == 4:
        return f"({part()})"
    if pick == 5:
        return f"{part()} ? {part()} : {part()}"
    if pick == 6:
        return "[" + some(4, part) + "]"
    if pick == 7:
        return "{" + some(3, lambda: f"{random.choice('abc')} = {part()}") + "}"
    if pick == 8:
        keep = random.choice(["", " if " + part()])
        return f"[for {random.choice(['', 'k, '])}v in {part()} : {random.choice(['v', 'k', part()])}{keep}]"
    if pick == 9:
        key = random.choice(["k", "v", '"${v}x"'])
        return ("{for k, v in " + part() + " : " + key + " => " + random.choice(["v", part()])
                + random.choice(["", "..."]) + "}")
    if pick == 10:
        ways = ["[0]", "[1]", ".a", "[*]", ".*.a", "[*].name", '["a"]', "[*].a[0]", ".0", f"[{part()}]"]
        return f"({part()}){random.choice(ways)}"
    if pick == 11:
        return random.choice("!-") + f"({part()})"
    if pick == 12:
        pieces = ["x ", "${" + part() + "}", "%{ if " + part() + " }y%{ else }z%{ endif }",
                  "%{ for v in " + part() + " }${v},%{ endfor }", " ${~ " + part() + " ~} "]
        return '"' + "".join(random.choice(pieces) for _ in range(random.randrange(1, 3))) + '"'
    if pick == 13:
        return f"{random.choice(ONE)}({part()})"
    if pick == 14:
        return f"{random.choice(TWO)}({part()}, {part()})"
    if pick == 15:
        return f"{random.choice(['concat', 'max', 'merge', 'coalesce'])}({part()}...)"
    return f"convert({part()}, {random.choice(TYPES)})"


def cases(names):
    for name in names:
        with open(os.path.join(data, name + ".txt"), newline="") as f:
            whole = f.read()
        for case in whole.split("\n----\n"):
            text = case.split("\n====\n")[0]
            if text and not text.startswith("## ") and (kind != "json" or text.startswith("{")):
                yield text


def spaced(c):
    if c == " " and random.random() < 0.5:
        return " " * random.randrange(3)
    return c + (" " if c in "=(){}[],?:+*!" and random.random() < 0.3 else "")


def damaged(sources, letters):
    s = random.choice(sources)
    if kind == "layout":
        s = "".join(spaced(c) for c in s)
    for _ in range(random.randrange(1, 3)):
        at = random.randrange(len(s) + 1)
        how = random.random()
        if how < 0.4:
            s = s[:at] + random.choice(letters) + s[at:]
        elif how < 0.8:
            s = s[:at] + s[at + random.randrange(1, 4):]
        else:
            other = random.randrange(len(s) + 1)
            s = s[:at] + s[min(at, other):max(at, other)] + s[at:]
    return s if kind == "json" or s.endswith("\n") else s + "\n"


out = set()
if kind == "expressions":
    while len(out) < count:
        out.add(expression(random.choice([2, 3, 3, 4])))
else:
    if kind == "json":
        letters = list(' \n"{}[],:0123eE+-.\\utrfalsn') + ["true", "null", '"a"', "${", "}", "\\u0041"]
    else:
        letters = list(' \n\t"${}[](),=.~*#:<-%\\eEOT01ax') + [
            "${", "%{", "<<EOT\n", "\nEOT\n", "<<-EOT\n", "$${", '"a"', " = ", "\r\n", "/*", "*/", "//",
            "...", "[*]", ".*", "=>", "for x in y", "é", "\\u00e9", "%{ if a }", "%{ endif }", "~}", "${~"]
    sources = list(cases(["json"] if kind == "json" else ["layout", "files"]))
    while len(out) < count:
        s = damaged(sources, letters)
        if s.strip() and "----" not in s and "====" not in s and len(s) <= 600:
            out.add(s)

between = "\n" if kind == "expressions" else "\n----\n"
with open(target, "w", newline="") as f:
    f.write(between.join(sorted(out)))
