#!/usr/bin/env python3
import json
import os
from pathlib import Path
import sys


A = "router-a"
B = "router-b"
OLD = {A: "sha256:" + "a" * 64, B: "sha256:" + "b" * 64}
TARGET = "sha256:" + "c" * 64
RELEASE = "registry.invalid/xinghai/router:release-test"


def record(*event):
    with Path("events.jsonl").open("a") as log:
        print(json.dumps(event), file=log)


def fake_docker(args):
    state = json.loads(Path("images.json").read_text())
    aliases_path = Path("image-aliases.json")
    aliases = json.loads(aliases_path.read_text()) if aliases_path.exists() else {}
    fault = os.environ.get("FAULT", "")
    if args[:2] == ["image", "tag"]:
        assert len(args) == 4, args
        source, tag = args[2:]
        assert source in {RELEASE, *OLD.values(), TARGET}, args
        aliases[tag] = source
        aliases_path.write_text(json.dumps(aliases))
        record("tag", source, tag)
        return 0
    if args == ["pull", RELEASE]:
        record("pull", RELEASE)
        return fault == "pull"
    if args[:2] == ["image", "inspect"]:
        ref = args[-1]
        ref = aliases.get(ref, ref)
        assert ref in {RELEASE, *OLD.values(), TARGET}, args
        if ref == OLD[B] and fault in {"missing-old-b", "missing-old-router-b"}:
            return 1
        if ref == OLD[A] and fault in {"missing-old-a", "missing-old-router-a"}:
            return 1
        if ref == RELEASE and fault == "missing-target":
            return 1
        print(TARGET if ref == RELEASE else ref)
        return 0
    if args[0] == "inspect":
        node = args[-1].removeprefix("cid-")
        assert node in state and ".Image" in " ".join(args), args
        print(state[node])
        return 0

    assert args.pop(0) == "compose", args
    options = {}
    while args and args[0] in {"-p", "-f", "--env-file"}:
        key, value, *args = args
        options[key] = value
    root = Path.cwd()
    assert options["-p"] == "test-rolling", options
    assert Path(options["-f"]).resolve() == root / "docker-compose.rolling.yml", options
    assert Path(options["--env-file"]).resolve() == root / "fixture.env", options
    if args == ["config", "--quiet"]:
        record("config")
        return fault == "config"
    if args[:2] == ["ps", "-q"]:
        node = args[-1]
        assert node in state, args
        if fault != "missing-" + node:
            print("cid-" + node)
        return 0
    if args[:2] == ["exec", "-T"]:
        assert args[2] in {A, B} and args[3] == "wget", args
        assert args[-1] == "http://haproxy:8404/stats;csv", args
        statuses = {A: "UP", B: "UP"}
        for node in statuses:
            if fault == "initial-health-" + node or (
                fault == "new-health-" + node and state[node] == TARGET
            ):
                statuses[node] = "DOWN"
        if fault == "peer-down-after-a" and state[A] == TARGET:
            statuses[B] = "DOWN"
        record("health", statuses[A], statuses[B])
        print("# pxname,svname," + "," * 15 + "status,")
        for node, status in statuses.items():
            print(",".join(["routers", node, *([""] * 15), status, ""]))
        return 0
    if args[0] == "up":
        node = args[-1]
        flags = args[1:-1]
        assert node in state and len(flags) == 8 and set(flags) == {
            "-d", "--no-deps", "--no-build", "--pull", "never", "--wait",
            "--wait-timeout", "180",
        }, args
        assert flags[flags.index("--pull") + 1] == "never", args
        assert flags[flags.index("--wait-timeout") + 1] == "180", args
        image_ref = os.environ["ROUTER_IMAGE"]
        image = TARGET if image_ref == RELEASE else aliases.get(image_ref, image_ref)
        assert image in {TARGET, OLD[node]}, (node, image)
        record("up", node, image)
        state[node] = image
        Path("images.json").write_text(json.dumps(state))
        return fault == "up-" + node and image == TARGET
    raise AssertionError(args)


if __name__ == "__main__":
    try:
        result = fake_docker(sys.argv[1:])
    except Exception as exc:
        record("unexpected", repr(exc), sys.argv[1:])
        raise
    sys.exit(result)
