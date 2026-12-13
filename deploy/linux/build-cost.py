"""Run in src on Linux. Output aggregate cost only, with scratch canary state."""
import json
import os
from pathlib import Path
from statistics import median
import subprocess
import tempfile
import time


def measure(work, env, observe):
    start = time.monotonic()
    build = subprocess.Popen(["go", "build", "-o", work / "product", "./cmd/ghost"],
                             env=env, encoding="utf-8")
    ghost = None
    try:
        if observe:
            ghost = subprocess.Popen([work / "observer", "run", "--once", "--canary"],
                                     env=env, stdout=subprocess.DEVNULL, encoding="utf-8")
        if build.wait() != 0:
            raise RuntimeError("build failed")
        elapsed = time.monotonic() - start
        if ghost is None:
            return elapsed, {}
        _, status, usage = os.wait4(ghost.pid, 0)
        ghost.returncode = os.waitstatus_to_exitcode(status)
        if ghost.returncode:
            raise RuntimeError("canary did not complete")
        return elapsed, {
            "cpu_ms": 1000 * (usage.ru_utime + usage.ru_stime),
            "peak_KiB": usage.ru_maxrss,
            "input_blocks": usage.ru_inblock,
            "output_blocks": usage.ru_oublock,
        }
    finally:
        build.wait()
        if ghost is not None:
            ghost.wait()


def compare(work):
    env = dict(os.environ, GHOST_PROFILE="go-only", GHOST_REALM="canary",
               GHOST_STATE=str(work / "private"), CGO_ENABLED="0")
    subprocess.run(["go", "build", "-o", work / "observer", "./cmd/ghost"],
                   check=True, env=env, encoding="utf-8")
    measure(work, env, True)  # Populate the database and warm the build cache.
    timings = {False: [], True: []}
    costs = []
    for flag in (False, True, True, False, False, True):
        elapsed, cost = measure(work, env, flag)
        timings[flag].append(elapsed)
        if flag:
            costs.append(cost)
    return {"baseline_s": median(timings[False]), "observed_s": median(timings[True]),
            **{key: median(row[key] for row in costs) for key in costs[0]}}


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as directory:
        print(json.dumps(compare(Path(directory)), indent=2))
