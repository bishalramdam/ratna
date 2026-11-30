#!/usr/bin/env python3
"""Benchmark रत्न against Python, Ruby, Go and Rust.

    python3 bench/run.py          # 5 timed runs per program
    python3 bench/run.py -n 10    # more runs = steadier numbers

How it measures:
  * Go and Rust are compiled first. Compile time is NOT counted.
  * Each program runs once as a warm-up (fills OS file caches), then N timed runs.
  * We report the MEDIAN wall-clock time (robust against one slow run)
    and the MIN (closest to "no noise").
  * Every language must print the same answer, or the benchmark stops.
    A fast wrong answer is worthless.
"""

import argparse
import os
import shutil
import statistics
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)
BIN = os.path.join(HERE, "bin")
BENCHES = ["fib", "loop", "list"]
WHAT = {
    "fib": "fib(30): ~1.6 million function calls",
    "loop": "while loop, 3 million steps of arithmetic",
    "list": "200,000 items: build, map, filter, sum",
}


def sh(cmd, **kw):
    return subprocess.run(cmd, check=True, capture_output=True, text=True, **kw)


def build():
    os.makedirs(BIN, exist_ok=True)
    print("building ratna ...", flush=True)
    sh(["go", "build", "-o", os.path.join(BIN, "ratna"), "./cmd/ratna"], cwd=ROOT)
    for b in BENCHES:
        print(f"building {b} (go, rust) ...", flush=True)
        sh(["go", "build", "-o", os.path.join(BIN, f"{b}_go"), os.path.join(HERE, b, f"{b}.go")])
        sh(["rustc", "-C", "opt-level=3", "-o", os.path.join(BIN, f"{b}_rs"), os.path.join(HERE, b, f"{b}.rs")])


def commands(bench):
    d = os.path.join(HERE, bench)
    cmds = {
        "रत्न VM": [os.path.join(BIN, "ratna"), os.path.join(d, f"{bench}.ra")],
        "रत्न eval": [os.path.join(BIN, "ratna"), "-engine=eval", os.path.join(d, f"{bench}.ra")],
        "Python": [sys.executable, os.path.join(d, f"{bench}.py")],
        "Go": [os.path.join(BIN, f"{bench}_go")],
        "Rust": [os.path.join(BIN, f"{bench}_rs")],
    }
    if shutil.which("ruby"):
        cmds["Ruby"] = ["ruby", os.path.join(d, f"{bench}.rb")]
    return cmds


def to_ascii_digits(s):
    return s.translate(str.maketrans("०१२३४५६७८९", "0123456789")).strip()


def time_once(cmd):
    start = time.perf_counter()
    out = subprocess.run(cmd, check=True, capture_output=True, text=True).stdout
    return time.perf_counter() - start, out


def fmt(sec):
    return f"{sec * 1000:8.1f} ms" if sec < 1 else f"{sec:8.2f} s "


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("-n", type=int, default=5, help="timed runs per program")
    args = ap.parse_args()

    build()
    versions = {
        "Python": sh([sys.executable, "--version"]).stdout.strip(),
        "Go": sh(["go", "version"]).stdout.split()[2],
        "Rust": sh(["rustc", "--version"]).stdout.split()[1],
    }
    if shutil.which("ruby"):
        versions["Ruby"] = sh(["ruby", "-e", "print RUBY_VERSION"]).stdout
    print("versions:", ", ".join(f"{k} {v}" for k, v in versions.items()))

    summary = {}
    for bench in BENCHES:
        print(f"\n## {bench}: {WHAT[bench]}  ({args.n} runs each)\n")
        rows, answers = [], {}
        for lang, cmd in commands(bench).items():
            _, out = time_once(cmd)  # warm-up
            answers[lang] = to_ascii_digits(out)
            times = [time_once(cmd)[0] for _ in range(args.n)]
            rows.append((lang, statistics.median(times), min(times)))

        if len(set(answers.values())) != 1:
            print("✗ the programs disagree:", answers)
            sys.exit(1)

        rows.sort(key=lambda r: r[1])
        fastest = rows[0][1]
        print(f"answer: {next(iter(answers.values()))} (all languages agree)\n")
        print(f"| {'language':<13} | {'median':>11} | {'min':>11} | vs fastest |")
        print(f"|{'-' * 15}|{'-' * 13}|{'-' * 13}|-----------:|")
        for lang, med, mn in rows:
            print(f"| {lang:<13} | {fmt(med)} | {fmt(mn)} | {med / fastest:9.1f}× |")
        summary[bench] = {lang: med for lang, med, _ in rows}

    print("\n## रत्न compared with the others (median time ratio)\n")
    for bench, t in summary.items():
        r = t["रत्न VM"]
        parts = [f"{r / t[l]:.1f}× slower than {l}" if r > t[l] else f"{t[l] / r:.1f}× faster than {l}"
                 for l in t if l != "रत्न VM"]
        print(f"- {bench}: " + ", ".join(parts))


if __name__ == "__main__":
    main()
