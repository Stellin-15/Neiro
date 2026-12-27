import tempfile
import unittest
from pathlib import Path

from check_docs import broken_links


class BrokenLinksTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.page = Path(folder.name) / "page.md"
        (Path(folder.name) / "real.md").write_text("x", encoding="utf-8")

    def test_reports_missing_target(self):
        self.assertEqual(broken_links(self.page, "[a](missing.md)"), ["missing.md"])

    def test_accepts_existing_target_with_anchor(self):
        self.assertEqual(broken_links(self.page, "[a](real.md#part)"), [])

    def test_ignores_web_links_anchors_and_code_blocks(self):
        text = "[a](https://example.com) [b](#here)\n```\n[c](missing.md)\n```\n"
        self.assertEqual(broken_links(self.page, text), [])


if __name__ == "__main__":
    unittest.main()
