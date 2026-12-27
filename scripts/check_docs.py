"""Check that relative links in tracked Markdown files point at something real."""

import re
import subprocess
import sys
from pathlib import Path

LINK = re.compile(r"\[[^\]]*\]\(([^)\s]+)\)")
FENCE = re.compile(r"^```.*?^```", re.MULTILINE | re.DOTALL)


def broken_links(path, text):
    """Return the relative link targets in text that do not exist beside path."""
    broken = []
    for target in LINK.findall(FENCE.sub("", text)):
        if target.startswith(("#", "http://", "https://", "mailto:")):
            continue
        if not (Path(path).parent / target.split("#")[0]).exists():
            broken.append(target)
    return broken


def main():
    listed = subprocess.run(
        ["git", "ls-files", "-z", "*.md"], capture_output=True, check=True
    ).stdout.decode("utf-8")
    failures = 0
    for name in filter(None, listed.split("\0")):
        for target in broken_links(name, Path(name).read_text(encoding="utf-8")):
            print(f"{name}: broken link {target}")
            failures += 1
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
