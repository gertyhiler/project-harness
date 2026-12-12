"""Synthetic fixtures only. Run with python3 -IB test_ph.py."""
import json
import os
from pathlib import Path
import runpy
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

CLI = Path(__file__).with_name("ph.py").resolve()
ph = runpy.run_path(str(CLI))
inspect = ph["inspect"]


class Inspector(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name) / "repo"
        self.root.mkdir()

    def put(self, path, text):
        file = self.root / path
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(text, encoding="utf-8")
        return file

    def facts(self, **args):
        r = inspect(self.root, **args)
        rows = {x["id"]: x for x in r["facts"]}
        self.assertEqual(len(rows), len(r["facts"]))
        return rows

    def cli(self, *args, status=0):
        proc = subprocess.run([sys.executable, "-IB", str(CLI), *args], cwd=self.root,
                              capture_output=True, text=True)
        self.assertEqual(proc.returncode, status, proc.stderr)
        return proc.stdout

    def test_empty_and_reproducible(self):
        result = inspect(self.root)
        self.assertEqual(len(result["audit"]), 35)
        self.assertTrue(result["audit"][-1]["question"].endswith("отдельно."))
        self.assertNotIn(str(self.root), json.dumps(result))
        other = self.root.parent / "other"
        other.mkdir()
        self.assertEqual(result, inspect(other))
        self.assertEqual(list(self.root.iterdir()), [])
        self.assertFalse(any(q["state"] == "pass" for q in result["audit"]))
        self.assertEqual(self.facts()["MAKE.setup"]["state"], "fail")

    def test_handbook(self):
        _, _, targets, roles, skills = ph["handbook"]()
        self.assertEqual(len(set(targets)), 12)
        self.assertEqual(len({r["name"] for r in roles}), 5)
        self.assertEqual(sum(r[0] == "required" for r in skills), 41)
        self.assertEqual(len({r[1] for r in skills}), 54)
        self.assertIn("worktree-setup", targets)

    def test_make(self):
        self.put("Makefile", "# test:\n.PHONY: build\ncheck verify \\\n setup:\n\t$(MAKE) check\n"
                 "ifdef A\nclean:\nendif\n")
        rows = self.facts()
        for name in ("check", "verify", "setup"):
            self.assertEqual(rows["MAKE." + name]["line"], 3)
        self.assertEqual(rows["MAKE.clean"]["state"], "unknown")
        self.assertEqual(rows["MAKE.test"]["state"], "fail")
        self.assertEqual(rows["MAKE.build"]["state"], "fail")
        self.assertIn("make.delegate", rows)
        self.put("Makefile", "include targets.mk\n")
        self.assertEqual(self.facts()["MAKE.test"]["state"], "unknown")

    def test_no_execution_or_ambient_imports(self):
        self.put("Makefile", "X := $(shell touch EXECUTED)\nverify:\n\ttouch EXECUTED\n")
        bad = "from pathlib import Path\nPath('EXECUTED').touch()\n"
        self.put("tomllib.py", bad)
        hook = self.put(".githooks/pre-push", "#!/bin/sh\ntouch EXECUTED\nexec scripts/checks/check-outgoing\n")
        hook.chmod(0o755)
        self.put("scripts/checks/check-outgoing", "touch EXECUTED\n")
        self.put(".env", "SENTINEL")
        self.put(".agents/local/token", "SENTINEL")
        before = {p: p.read_bytes() for p in self.root.rglob("*") if p.is_file()}
        with patch("subprocess.Popen", side_effect=AssertionError), patch("socket.socket", side_effect=AssertionError):
            self.assertEqual(self.facts()["hook.ref.githooks.pre-push"]["state"], "pass")
        result = self.cli("inspect", ".", "--format", "json")
        self.assertNotIn("SENTINEL", result)
        self.assertNotIn("EXECUTED", result)
        self.assertEqual(before, {p: p.read_bytes() for p in self.root.rglob("*") if p.is_file()})

    def test_untrusted_files(self):
        outside = self.root.parent / "outside"
        outside.mkdir()
        (outside / "AGENTS.md").write_text("outside")
        (self.root / ".agents").symlink_to(outside)
        os.link(outside / "AGENTS.md", self.root / "AGENTS.md")
        os.mkfifo(self.root / "Makefile")
        self.put("docs/TESTING.md", "x" * (ph["LIMIT"] + 1))
        rows = self.facts()
        for key in ("ROOT.01", "LAYER.01", "MAKE.verify", "DOC.05"):
            self.assertEqual(rows[key]["state"], "unknown")
        self.assertNotIn("outside", json.dumps(rows))

    def test_routes(self):
        self.put("AGENTS.md", "```\n[x](docs/workflows/fake.md)\n```\n"
                 "[y](docs/workflows/actual.md)\n[escape](docs/../../outside.md)")
        rows = self.facts()
        self.assertNotIn("route.root.docs/workflows/fake.md", rows)
        self.assertEqual(rows["route.root.docs/workflows/actual.md"]["state"], "fail")
        self.put("docs/workflows/actual.md", "ok")
        self.assertEqual(self.facts()["route.root.docs/workflows/actual.md"]["state"], "pass")

    def test_ignore(self):
        template = CLI.parent / "templates/agent-layer/.agents/.gitignore"
        self.put(".agents/.gitignore", template.read_text())
        rows = self.facts()
        self.assertTrue(all(v["state"] == "pass" for k, v in rows.items() if k.startswith("ignore.")))
        self.put(".agents/.gitignore", "/local/\n!/local/README.md")
        self.assertEqual(self.facts()["ignore.local.README.md"]["state"], "decision")
        self.put(".agents/.gitignore", "**/*")
        self.assertEqual(self.facts()["ignore.local.README.md"]["state"], "unknown")

    def test_roles(self):
        self.assertEqual(self.facts(runtime="codex")["ROLE.scan_lite.file"]["state"], "fail")
        file = "templates/codex-agents/scan_lite.toml"
        role = (CLI.parent / file).read_text()
        self.put(".codex/agents/reader.toml", role)
        self.assertEqual(self.facts()["ROLE.scan_lite.model"]["state"], "pass")
        self.put(".codex/agents/reader.toml", role.replace("read-only", "workspace-write"))
        self.assertEqual(self.facts()["ROLE.scan_lite.mode"]["state"], "fail")
        self.put(".codex/agents/again.toml", role)
        self.assertEqual(self.facts()["ROLE.scan_lite.file"]["state"], "fail")
        self.put(".codex/agents/again.toml", "invalid")
        self.assertEqual(self.facts()["ROLE.impl_spark.file"]["state"], "unknown")

    def test_registry(self):
        path = ".agents/skills.registry.json"
        self.put(path, '{"version": 1, "version": 1}')
        self.assertEqual(self.facts()["registry"]["state"], "unknown")
        reg = {"version": 1, "agents": {}, "categories": {},
               "sources": {"v": {"url": "https://github.com/vercel-labs/agent-skills.git", "ref": "main"}},
               "skills": {"react-best-practices": {
                   "source": {"id": "v", "path": "skills/react-best-practices"}}}}
        self.put(path, json.dumps(reg))
        rows = self.facts()
        self.assertEqual(rows["SK.vercel-react-best-practices"]["state"], "pass")
        self.assertEqual(rows["SK.commit"]["state"], "fail")
        self.assertEqual(rows["SK.review-design"]["state"], "decision")
        self.assertEqual(len([k for k in rows if k.startswith("SK.")]), 54)

    def test_external(self):
        file = self.root.parent / "evidence.json"
        reports = {"skillsx": {"version": "0.2.2", "exit": 0,
                               "result": {"ok": True, "findings": [], "warnings": []}},
                   "setup-workflows": {"version": "fixture", "exit": 1,
                                       "result": {"status": "needs-attention", "documents": [],
                                                  "skills": [], "findings": [{"reason": "SENTINEL"}]}}}
        file.write_text(json.dumps({"snapshot": inspect(self.root)["snapshot"], "reports": reports}))
        rows = self.facts(external=file)
        self.assertTrue(rows["external.skillsx"]["acceptedFormat"])
        self.assertTrue(rows["external.setup-workflows"]["acceptedFormat"])
        self.assertNotIn("SENTINEL", json.dumps(rows))
        self.put("Makefile", "test:")
        self.assertFalse(self.facts(external=file)["external.skillsx"]["acceptedFormat"])

    def test_cli_and_delta(self):
        path = self.root.parent / "report.json"
        path.write_text(self.cli("inspect", ".", "--format", "json"))
        self.assertEqual(json.loads(self.cli("brief", "--report", path, "--changed-since", path))["changes"], [])
        self.assertIn("A35", self.cli("inspect", "."))
        self.assertEqual(json.loads(self.cli("explain", "MAKE.test", "--report", path))["audit"]["id"], "A07")
        self.assertLessEqual(len(self.cli("brief", "--report", path, "--limit-bytes", "700").encode()), 700)
        self.cli("explain", "invalid", "--report", path, status=2)
        self.put("Makefile", "test:\n")
        old = json.loads(path.read_text())
        new = inspect(self.root)
        self.assertNotEqual(new["snapshot"], old["snapshot"])
        self.assertEqual(ph["brief"](new, old)["changes"][0]["id"], "MAKE.test")

    def test_design(self):
        self.assertEqual(self.facts()["DESIGN.01"]["state"], "decision")
        self.assertEqual(self.facts(frontend="no")["DESIGN.01"]["state"], "na")
        self.assertEqual(self.facts(frontend="yes")["DESIGN.02"]["state"], "fail")
        self.put("DESIGN.md", "# Demo")
        self.assertEqual(self.facts(frontend="yes")["DESIGN.02"]["state"], "pass")


if __name__ == "__main__":
    unittest.main()
