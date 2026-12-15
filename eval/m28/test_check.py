"""Run with python3 -m unittest discover -s eval/m28."""
import json
import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

os.environ.setdefault("PROJECT", "sympy")
import check


class RepairTests(unittest.TestCase):
    def test_reference_counts(self):
        for project, output in [("django", "Ran 8 tests"), ("sympy", "8 passed")]:
            with patch.object(check, "PROJECT", project):
                self.assertEqual(check.passed(0, output), 8)
                self.assertEqual(check.passed(1, output), 0)
                self.assertEqual(check.passed(0, ""), 0)

    def test_isolation_and_scoring(self):
        with tempfile.TemporaryDirectory() as tmp, patch.object(check, "ROOT", Path(tmp)):
            for project in ("django", "sympy"):
                with patch.object(check, "PROJECT", project):
                    self.check_project(project)

    def check_project(self, project):
        d = check.ROOT / project
        source = d / "src" / project / "impl.py"
        source.parent.mkdir(parents=True)
        source.write_text("before")
        (d / "count").write_text("2")
        (d / "testfile").write_text("tests/test_impl.py")
        (source.parent / "alias.py").symlink_to(source)
        results = {"after": (0, "2 passed Ran 2 tests"),
                   "fewer": (0, "1 passed Ran 1 test"),
                   "wrong": (1, "2 passed Ran 2 tests")}

        def fake_test(*_):
            return results[source.read_text()]

        for path, old, new, expected in [
            ("impl.py", "before", "after", "pass"),
            ("impl.py", "before", "fewer", "fail"),
            ("impl.py", "before", "wrong", "fail"),
            ("impl.py", "missing", "after", "unapplied"),
            ("../impl.py", "before", "after", "invalid"),
            ("alias.py", "before", "after", "invalid"),
            ("tests/test_impl.py", "before", "after", "invalid"),
        ]:
            edit = dict(path=project + "/" + path, old=old, new=new)
            (d / "m2").write_text(json.dumps(edit))
            with patch.object(check, "test", fake_test):
                self.assertEqual(check.score((project, "m2")), expected)
            self.assertEqual(source.read_text(), "before")
