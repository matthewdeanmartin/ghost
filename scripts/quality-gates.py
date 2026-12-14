"""Select CI areas and affected Go tests for a push or PR, from the repo root."""

import os
from pathlib import PurePosixPath
import subprocess
import sys


def changed_paths(base):
    if not base or set(base) == {"0"}:
        return None  # A new branch or manual deployment has no previous tree.
    if subprocess.run(["git", "cat-file", "-e", base + "^{commit}"],
                      stderr=subprocess.DEVNULL).returncode:
        return None  # A force-push can leave its previous tip unreachable.
    diff = subprocess.check_output(
        ["git", "diff", "--no-renames", "--name-only", "-z", base, "HEAD"]
    )
    return [PurePosixPath(os.fsdecode(name)) for name in diff.split(b"\0") if name]


def areas(paths):
    if paths is None:
        return True, True
    names = {str(p) for p in paths}
    shared = {"Makefile", ".github/workflows/pages.yml", "scripts/quality-gates.py"}
    go_inputs = {"scripts/review-photos.ps1", "config.json", "compose.yaml", ".github/workflows/epic.yml", "BUDDHA_NATURE.template.md", "spec/catalogue.json",
                 "ui/src/app/api/types.ts", ".github/workflows/go.yml"}
    ui_inputs = {"models/hp-mini/hardware.json", "models/beebench/scaling-browser.json", "src/ui_rules_test.go", "src/internal/runbook/workflows.json",
                 "docs/index.html", "docs/frontier.html", "docs/report.html",
                 ".github/workflows/angular.yml"}
    go = any(p.parts[0] == "src" or p.is_relative_to("deploy/linux") or p.is_relative_to("models/photobench") or is_bee_result(p) for p in paths) or bool(names & (shared | go_inputs))
    ui = any((p.parts[0] == "ui" and p.suffix != ".md") or
             p.match("models/beebench/results/v2/*.json") or
             p.match("models/ghostbench/results/*.free.json") for p in paths) or bool(names & (shared | ui_inputs))
    return go, ui


def is_bee_result(path):
    return path.is_relative_to("models/beebench/results") and path.suffix == ".json"


def packages_for(paths):
    if paths is None:
        return ["./..."]
    module = subprocess.check_output(["go", "list", "-m"], cwd="src", text=True).strip()
    template = '{{.ImportPath}} {{join .Deps " "}}|{{join .TestImports " "}} {{join .XTestImports " "}}'
    graph = subprocess.check_output(
        ["go", "list", "-f", template, "./..."], cwd="src", text=True
    )
    deps = {}
    test_imports = {}
    directories = {}
    for line in graph.splitlines():
        production, tests = line.split("|")
        package, *imports = production.split()
        deps[package] = set(imports)
        test_imports[package] = set(tests.split())
        directories[PurePosixPath("src" + package.removeprefix(module))] = package

    # Root tests inspect source files across package boundaries.
    selected = {module}
    changed = set()
    for path in paths:
        if path.parts[0] != "src":
            if path.is_relative_to("models/photobench") or str(path) == "scripts/review-photos.ps1":
                selected.add(module + "/internal/photos")
            elif is_bee_result(path):
                selected.add(module + "/cmd/beebench")
            elif str(path) in {"BUDDHA_NATURE.template.md", "spec/catalogue.json"}:
                selected.add(module + ("/internal/ghost" if path.suffix == ".md" else "/internal/quiet"))
            elif str(path) in {"Makefile", "scripts/quality-gates.py", ".github/workflows/go.yml"}:
                return ["./..."]
            continue
        if path.name in {"go.sum", "go.mod"}:
            return ["./..."]
        owner = next((directories[p] for p in path.parents if p in directories), module)
        if owner == module and path.parent != PurePosixPath("src"):
            return ["./..."]  # Includes removed packages.
        selected.add(owner)
        if not path.name.endswith("_test.go"):
            changed.add(owner)
    affected = changed | {package for package, imports in deps.items() if imports & changed}
    selected.update(affected)
    selected.update(package for package, imports in test_imports.items() if imports & affected)
    return sorted(selected)


if __name__ == "__main__":
    paths = changed_paths(os.environ.get("BASE", ""))
    if sys.argv[1:] == ["areas"]:
        go, ui = areas(paths)
        print(f"go={str(go).lower()}")
        print(f"ui={str(ui).lower()}")
    elif sys.argv[1:] == ["go-tests"]:
        packages = packages_for(paths)
        print("Testing", *packages, flush=True)
        subprocess.run(["go", "test", "-count=1", *packages], cwd="src", check=True)
    else:
        sys.exit("Choose areas or go-tests.")
