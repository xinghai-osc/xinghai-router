#!/usr/bin/env python3
import fcntl
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

from rolling_fake_docker import A, B, OLD, RELEASE, TARGET


ROOT = Path(__file__).resolve().parents[1]
SECRET = "only-a-fake-test-encryption-key-0000"


class RollingUpdateTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory(prefix="test-rolling-")
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.bin = self.root / "bin"
        self.bin.mkdir()
        for tool in ("awk", "bash", "basename", "dirname", "flock", "mkdir", "realpath", "sleep", "stat"):
            (self.bin / tool).symlink_to(shutil.which(tool))
        (self.bin / "python3").symlink_to(sys.executable)
        docker = self.bin / "docker"
        shutil.copyfile(ROOT / "tests/rolling_fake_docker.py", docker)
        docker.chmod(0o700)
        self.script = self.root / "deploy/rolling-update.sh"
        self.script.parent.mkdir()
        shutil.copyfile(ROOT / "deploy/rolling-update.sh", self.script)
        (self.root / "docker-compose.rolling.yml").touch()
        self.env_file = self.root / "fixture.env"
        self.env_file.write_text("DATABASE_URL=postgres://user:fake@db.invalid/test\n"
                                 "REDIS_URL=redis://:fake@redis.invalid:6379/0\n"
                                 f"ENCRYPTION_KEY={SECRET}\n")
        self.env_file.chmod(0o600)
        self.hook = self.bin / "accept"
        self.hook.write_text('''#!/usr/bin/env python3
import json, os, sys
from pathlib import Path
node = sys.argv[1]
with Path("events.jsonl").open("a") as log:
    print(json.dumps(["accept", node]), file=log)
sys.exit(os.environ.get("FAULT") == "accept-" + node)
''')
        self.hook.chmod(0o700)
        self.lock_dir = self.root / "locks"
        self.lock_dir.mkdir(mode=0o700)

    def rollout(self, *options, fault="", accept=True, release=RELEASE, images=None):
        state = self.root / "images.json"
        state.write_text(json.dumps(OLD if images is None else images))
        events = self.root / "events.jsonl"
        events.write_text("")
        env = {
            "PATH": str(self.bin), "LC_ALL": "C", "FAULT": fault,
            "DOCKER_HOST": "unix://" + str(self.root / "absent.sock"),
            "ROLLING_HEALTH_ATTEMPTS": "1", "ROLLING_LOCK_DIR": str(self.lock_dir),
            "PYTHONDONTWRITEBYTECODE": "1",
        }
        cmd = [self.bin / "bash", self.script, "--env-file", self.env_file,
               "--project-name", "test-rolling", *options]
        if accept:
            cmd += ["--accept-hook", self.hook]
        cmd.append(release)
        result = subprocess.run(cmd, cwd=self.root, env=env, stdin=subprocess.DEVNULL,
                                stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=15)
        self.output = result.stdout
        self.code = result.returncode
        self.events = [json.loads(line) for line in events.read_text().splitlines()]
        self.images = json.loads(state.read_text())
        self.assertFalse(any(e[0] == "unexpected" for e in self.events), (self.events, self.output))
        self.assertNotIn(SECRET, self.output)
        self.assertNotIn("command not found", self.output)

    def changes(self):
        return [e for e in self.events if e[0] in {"up", "accept"}]

    def test_success_requires_a_healthy_and_accepted_before_touching_b(self):
        self.rollout()
        self.assertEqual(self.code, 0, self.output)
        self.assertEqual(self.changes(), [["up", A, TARGET], ["accept", A],
                                          ["up", B, TARGET], ["accept", B]])
        for node in (A, B):
            up = self.events.index(["up", node, TARGET])
            hook = self.events.index(["accept", node])
            self.assertIn(["health", "UP", "UP"], self.events[up + 1:hook])
        first = self.events.index(["up", A, TARGET])
        self.assertIn(["health", "UP", "UP"], self.events[:first])
        self.assertIn(["pull", RELEASE], self.events[:first])
        self.assertEqual(self.images, {A: TARGET, B: TARGET})

    def test_preflight_failure_leaves_both_replicas_untouched(self):
        for fault in ("config", "pull", "missing-target", "missing-old-b", "missing-old-a",
                      "missing-router-b", "initial-health-router-a", "initial-health-router-b"):
            with self.subTest(fault=fault):
                self.rollout(fault=fault)
                self.assertNotEqual(self.code, 0, self.output)
                self.assertEqual(self.changes(), [])
                self.assertEqual(self.images, OLD)

    def test_noninteractive_gate_requires_hook(self):
        self.rollout(accept=False)
        self.assertNotEqual(self.code, 0, self.output)
        self.assertEqual(self.changes(), [])

    def test_rejects_floating_refs(self):
        for ref in ("registry.invalid/router", "registry.invalid/router:latest"):
            with self.subTest(ref=ref):
                self.rollout(release=ref)
                self.assertNotEqual(self.code, 0, self.output)
                self.assertEqual(self.events, [])

    def test_local_success_and_retry_skip_unchanged_replica(self):
        self.rollout("--local", images={A: TARGET, B: OLD[B]})
        self.assertEqual(self.code, 0, self.output)
        self.assertNotIn(["pull", RELEASE], self.events)
        self.assertEqual(self.changes(), [["accept", A], ["up", B, TARGET], ["accept", B]])

    def test_a_failure_never_advances_to_b(self):
        for fault in ("up-router-a", "new-health-router-a", "accept-router-a"):
            with self.subTest(fault=fault):
                self.rollout(fault=fault)
                self.assertNotEqual(self.code, 0, self.output)
                self.assertEqual([e for e in self.events if e[0] == "up"], [["up", A, TARGET]])
                self.assertEqual(self.images[B], OLD[B])

    def test_rollback_restores_only_failed_replica_by_its_original_id(self):
        for node in (A, B):
            with self.subTest(node=node):
                self.rollout("--rollback-on-failure", fault="accept-" + node)
                self.assertNotEqual(self.code, 0, self.output)
                expected = [["up", A, TARGET]]
                if node == B:
                    expected.append(["up", B, TARGET])
                expected.append(["up", node, OLD[node]])
                self.assertEqual([e for e in self.events if e[0] == "up"], expected)
                self.assertIn(["health", "UP", "UP"], self.events[self.events.index(expected[-1]) + 1:])
                self.assertEqual(self.images, OLD if node == A else {A: TARGET, B: OLD[B]})

    def test_rollback_needs_a_healthy_peer(self):
        self.rollout("--rollback-on-failure", fault="peer-down-after-a")
        self.assertNotEqual(self.code, 0, self.output)
        self.assertEqual([e for e in self.events if e[0] == "up"], [["up", A, TARGET]])

    def test_project_lock_rejects_concurrent_rollout(self):
        lock_path = self.lock_dir / "xinghai-rollout-test-rolling"
        lock_path.mkdir(mode=0o755)
        lock_fd = os.open(lock_path, os.O_RDONLY)
        self.addCleanup(os.close, lock_fd)
        fcntl.flock(lock_fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        self.rollout()
        self.assertNotEqual(self.code, 0, self.output)
        self.assertIn("another rollout holds this project lock", self.output)
        self.assertEqual(self.changes(), [])
        self.assertEqual(self.images, OLD)


if __name__ == "__main__":
    unittest.main()
