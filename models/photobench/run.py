"""Run from repository root against staged weights. Never touches a running Ghost."""
import argparse
import contextlib
import hashlib
import json
import os
from pathlib import Path
import socket
import subprocess
import time
from urllib.request import urlopen

HERE = Path(__file__).resolve().parent
VISION = {
    "smol": ("smolvlm2-500m-q8", "SmolVLM2-500M-Video-Instruct-Q8_0.gguf",
             "mmproj-SmolVLM2-500M-Video-Instruct-Q8_0.gguf"),
    "qwen": ("qwen3-vl-2b", "Qwen3VL-2B-Instruct-Q4_K_M.gguf",
             "mmproj-Qwen3VL-2B-Instruct-Q8_0.gguf"),
}


@contextlib.contextmanager
def server(exe, weights, port, projector=None):
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", port))
    args = [exe, "-m", weights, "--host", "127.0.0.1", "--port", str(port),
            "-ngl", "0", "-t", "8", "-tb", "8", "-c", "4096", "-np", "1",
            "-b", "512", "-ub", "128", "--offline", "--no-webui", "--jinja",
            "--reasoning", "off"]
    if projector:
        args.extend(["--mmproj", projector, "--no-mmproj-offload"])
    proc = subprocess.Popen(args, creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0))
    try:
        for _ in range(160):
            if proc.poll() is not None:
                raise RuntimeError("server exited before readiness")
            try:
                with urlopen(f"http://127.0.0.1:{port}/health", timeout=2) as reply:
                    if json.load(reply)["status"] == "ok":
                        break
            except OSError:
                pass
            time.sleep(.5)
        else:
            raise TimeoutError("local model startup")
        yield
    finally:
        if proc.poll() is None:
            proc.terminate()
        proc.wait()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("cache", type=Path, help="parent of bee-v1 and vision")
    parser.add_argument("out", type=Path, help="new result directory")
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--albums", action="store_true")
    modes.add_argument("--direct", action="store_true")
    modes.add_argument("--local", action="store_true")
    modes.add_argument("--replay", nargs="?", const="qwen-albums", choices=["qwen-albums", "qwen-local", "smol-local"])
    parser.add_argument("--model", choices=list(VISION))
    opts = parser.parse_args()
    cache, out = opts.cache.resolve(), opts.out.resolve()
    out.mkdir(parents=True, exist_ok=False)
    for case in [] if opts.replay else json.loads((HERE / "cases.json").read_text(encoding="utf-8")):
        name = case["file"]
        if Path(name).name != name:
            raise ValueError("invalid fixture name")
        cached = cache / "vision/public-v1" / name
        if (HERE / "fixtures" / name).exists():
            cached = HERE / "fixtures" / name
        if cached.exists():
            content = cached.read_bytes()
        else:
            with urlopen("https://raw.githubusercontent.com/scikit-image/scikit-image/v0.20.0/skimage/data/" + name,
                         timeout=30) as response:
                content = response.read(2 << 20)
        if hashlib.sha256(content).hexdigest() != case["sha256"]:
            raise ValueError("fixture bytes changed")
        (out / name).write_bytes(content)
    server_exe = cache / "bee-v1/cpu-b12977/llama-server.exe"
    failed = False
    with server(server_exe, cache / "bee-v1/granite-4.1-3b-Q3_K_S.gguf", 18931):
        if opts.replay:
            subprocess.run(["go", "test", "-count=1", "-run", "^TestAlbumReplay$", "./internal/photos"],
                           cwd=HERE.parents[1] / "src", check=True, encoding="utf-8",
                           env=dict(os.environ, GHOST_REPLAY_INPUT=opts.replay, GHOST_ALBUM_REPLAY=str(out / "replay.jsonl")))
            return
        for name in [opts.model] if opts.model else VISION:
            directory, weights, projector = VISION[name]
            root = cache / "vision" / directory
            with server(server_exe, root / weights, 18802, root / projector):
                result = subprocess.run(["go", "test", "-v", "-count=1", "-run", "^TestPublicPhotoBench$",
                                "-timeout", "16m", "./internal/photos"], cwd=HERE.parents[1] / "src",
                               env=dict(os.environ, GHOST_PHOTO_BENCH=str(out), GHOST_BENCH_VISION=name,
                                        GHOST_BENCH_LOCAL=str(int(opts.local)), GHOST_BENCH_DIRECT=str(int(opts.direct)), GHOST_BENCH_ALBUM=str(int(opts.albums))),
                               encoding="utf-8")
                failed |= result.returncode != 0
    if failed:
        raise SystemExit("At least one case failed. Review partial results.")


if __name__ == "__main__":
    main()
