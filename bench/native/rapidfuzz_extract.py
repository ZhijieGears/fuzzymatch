# Native benchmark of RapidFuzz 3.14.7's process.extract on tests/cases/match-strings.json, for devkit v0.10.3
# gearbench (bench/native.yaml): prints "value <ns> <cpu-ns> <B>" per sample, "mem <bytes>" when GEARBENCH_MEM=1,
# and "cases <passed>/<total>". Allocations come from tracemalloc, which sees what Python allocates.
import gc
import json
import os
import time
import tracemalloc

mem = os.environ.get("GEARBENCH_MEM") == "1"
if mem:
    tracemalloc.start()
    before = tracemalloc.get_traced_memory()[0]

from rapidfuzz import fuzz, process, utils  # noqa: E402
from rapidfuzz.distance import JaroWinkler  # noqa: E402

SCORERS = {
    "wratio": (fuzz.WRatio, 100),
    "ratio": (fuzz.ratio, 100),
    "token_set_ratio": (fuzz.token_set_ratio, 100),
    "jaro_winkler": (JaroWinkler.normalized_similarity, 1),
}


def load():
    with open(os.path.join("..", "tests", "cases", "match-strings.json"), encoding="utf-8") as f:
        return json.load(f)["cases"]


def run(case):
    p = case["params"]
    scorer, scale = SCORERS[p["metric"]]
    processor = utils.default_process if p.get("preprocess") == "default" else None
    return process.extract(case["query"], p["choices"], scorer=scorer, processor=processor, limit=p["limit"],
                           score_cutoff=p["cutoff"] * scale)


def passed(case):
    scale = SCORERS[case["params"]["metric"]][1]
    got = [{"index": i, "similarity": round(s / scale, 6)} for _, s, i in run(case)]
    return got == case["matches"]


cases = load()
if mem:
    for _ in range(100):
        for c in cases:
            run(c)
    del cases
    gc.collect()
    print(f"mem {tracemalloc.get_traced_memory()[0] - before}")
    tracemalloc.stop()
    cases = load()

print(f"cases {sum(passed(c) for c in cases)}/{len(cases)}")

tracemalloc.start()
allocated = 0
for c in cases:
    start = tracemalloc.get_traced_memory()[0]
    tracemalloc.reset_peak()
    run(c)
    allocated += tracemalloc.get_traced_memory()[1] - start
tracemalloc.stop()

count = int(os.environ.get("GEARBENCH_COUNT", "5"))
for _ in range(count):
    n, wall0, cpu0 = 0, time.perf_counter_ns(), time.process_time_ns()
    while time.perf_counter_ns() - wall0 < 1_000_000_000:
        for c in cases:
            run(c)
        n += len(cases)
    wall, cpu = time.perf_counter_ns() - wall0, time.process_time_ns() - cpu0
    print(f"value {wall / n:.0f} {cpu / n:.0f} {allocated / len(cases):.0f}")
