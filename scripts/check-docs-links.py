
"""Verify internal links in the documentation.

Checks every Markdown file listed below for:
- relative links whose target file does not exist,
- #fragment anchors that do not match a heading (GitHub slug rules),
- <img src="..."> references to missing local files.

External URLs are not fetched. CHANGELOG.md is excluded: it is a
historical record and its old links are not maintained.

Run: python3 scripts/check-docs-links.py
Exit: 0 when clean, 1 with one line per problem otherwise.
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
FILES = [ROOT / "README.md", ROOT / "CONTRIBUTING.md", ROOT / "SECURITY.md",
         ROOT / "CODE_OF_CONDUCT.md", ROOT / ".github" / "SUPPORT.md",
         ROOT / ".github" / "PULL_REQUEST_TEMPLATE.md"]
FILES += sorted((ROOT / "docs").glob("*.md"))


def slug(heading: str) -> str:
    h = re.sub(r"<[^>]+>", "", heading.strip().lower())
    h = re.sub(r"[^\w\s-]", "", h, flags=re.UNICODE)
    return h.replace(" ", "-")


def headings(path: Path) -> set:
    seen = {}
    out = set()
    in_fence = False
    for line in path.read_text(encoding="utf-8").splitlines():
        if line.strip().startswith("```"):
            in_fence = not in_fence
            continue
        if in_fence:
            continue
        m = re.match(r"#{1,6}\s+(.*)", line)
        if m:
            s = slug(m.group(1))
            if s in seen:
                seen[s] += 1
                s = f"{s}-{seen[s]}"
            else:
                seen[s] = 0
            out.add(s)
    return out


def main() -> int:
    problems = []
    cache = {}
    for f in FILES:
        if not f.exists():
            problems.append(f"{f}: file missing")
            continue
        text = f.read_text(encoding="utf-8")
        for m in re.finditer(r"\]\(([^)]+)\)", text):
            url = m.group(1).strip()
            if url.startswith(("http://", "https://", "mailto:")):
                continue
            if url.startswith("#"):
                if url[1:] not in headings(f):
                    problems.append(f"{f.relative_to(ROOT)}: bad anchor {url}")
                continue
            path, _, anchor = url.partition("#")
            target = (f.parent / path).resolve()
            if path and not target.exists():
                problems.append(f"{f.relative_to(ROOT)}: missing file {url}")
            elif anchor and target.suffix == ".md":
                if target not in cache:
                    cache[target] = headings(target)
                if anchor not in cache[target]:
                    problems.append(f"{f.relative_to(ROOT)}: bad anchor in {url}")
        for m in re.finditer(r'<img[^>]+src="([^"]+)"', text):
            u = m.group(1)
            if not u.startswith("http") and not (f.parent / u).exists():
                problems.append(f"{f.relative_to(ROOT)}: missing image {u}")
    for p in problems:
        print(p)
    if problems:
        print(f"{len(problems)} problem(s) found")
        return 1
    print(f"docs links OK ({len(FILES)} files)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
