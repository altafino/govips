#!/usr/bin/env python3
"""Split a Go coverage profile into handwritten and generated statements."""

import re
import sys


def main() -> None:
    path = sys.argv[1] if len(sys.argv) > 1 else "coverage.out"
    hand = gen = hand_cov = gen_cov = 0
    for line in open(path, encoding="utf-8"):
        if line.startswith("mode:"):
            continue
        match = re.match(r"(.+\.go):\d+\.\d+,\d+\.\d+ (\d+) (\d+)", line)
        if not match:
            continue
        filename, stmts_s, count_s = match.group(1), int(match.group(2)), int(match.group(3))
        covered = stmts_s if count_s > 0 else 0
        base = filename.rsplit("/", 1)[-1]
        if base.startswith("generated"):
            gen += stmts_s
            gen_cov += covered
        elif filename.endswith("_test.go"):
            continue
        else:
            hand += stmts_s
            hand_cov += covered

    def pct(covered: int, total: int) -> str:
        if total == 0:
            return "n/a"
        return f"{100 * covered / total:.1f}%"

    print(f"handwritten statements {hand_cov}/{hand} = {pct(hand_cov, hand)}")
    print(f"generated statements   {gen_cov}/{gen} = {pct(gen_cov, gen)}")


if __name__ == "__main__":
    main()
