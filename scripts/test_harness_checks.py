"""Regression tests for checks that must survive python -O."""
import ast
from contextlib import redirect_stdout
import io
from pathlib import Path
import runpy
import sys
import tempfile
import unittest


class HarnessChecks(unittest.TestCase):
    def test_recovery_rejects_output_containing_fixture_token(self):
        recovery = runpy.run_path(str(Path(__file__).with_name('test-recovery.py')))
        with tempfile.TemporaryDirectory() as scratch, redirect_stdout(io.StringIO()):
            with self.assertRaisesRegex(AssertionError, 'credential leaked'):
                recovery['run'](sys.executable, scratch, {},
                                ['-c', 'print(input())'], recovery['TOKEN'])

    def test_consumer_checks_cannot_be_compiled_away(self):
        for name in ('test-auth-terminal.py', 'test-recovery.py', 'test-task-editing-lifecycle.py'):
            with self.subTest(script=name):
                tree = ast.parse(Path(__file__).with_name(name).read_text(encoding='utf-8'), filename=name)
                stripped = [node.lineno for node in ast.walk(tree) if isinstance(node, ast.Assert)]
                self.assertEqual(stripped, [], 'Python -O drops these checks')


if __name__ == '__main__':
    unittest.main()
