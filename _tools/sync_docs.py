#!/usr/bin/env python3
"""Copy the docs and changelog from a checkout of main into this website.

Usage: python3 _tools/sync_docs.py PATH_TO_MAIN PATH_TO_WEBSITE

main is the source. Everything under docs/ in the website is replaced on
every run, so never edit those files here: edit them on main instead.

What changes on the way:
- Each page gets front matter with its layout, its title (from its first
  "# " heading), and the path of the file it came from on main.
- README.md becomes index.md, so docs/install/README.md is served at
  /docs/install/.
- Links to other pages end in .html instead of .md. Links to other files
  outside docs/, such as ../caddy/Dockerfile, point at the file on GitHub.
- CHANGELOG.md becomes the changelog page.
- _data/docs_nav.json lists the sections and pages for the docs sidebar, in
  the order docs/README.md and each section's README.md give them.
- Links to CHANGELOG.md and LICENSE go to this site's own changelog and
  license pages.
"""

import json
import os
import posixpath
import re
import shutil
import sys

REPO = "https://github.com/clutchlabsapp/mission-flow"
# Files on main that have a page of their own on this site.
SITE_PAGES = {"CHANGELOG.md": "/changelog/", "LICENSE": "/license/"}
LINK = re.compile(r"\]\(([^)\s]+)((?:\s+\"[^\"]*\")?)\)")
FENCE = re.compile(r"^(```|~~~)")


def title_of(text, fallback):
    for line in text.splitlines():
        if line.startswith("# "):
            return line[2:].strip()
    return fallback


def rewrite_target(target, file_dir):
    """Rewrite one link target found in docs/<file_dir>/<file>."""
    if re.match(r"^[a-z]+:", target) or target.startswith("#") or target.startswith("/"):
        return target
    path, _, anchor = target.partition("#")
    anchor = "#" + anchor if anchor else ""
    resolved = posixpath.normpath(posixpath.join("docs", file_dir, path))
    if not resolved.startswith("docs/") and resolved != "docs":
        if resolved in SITE_PAGES:
            return SITE_PAGES[resolved] + anchor
        return f"{REPO}/blob/main/{resolved}{anchor}"
    if path.endswith("README.md"):
        path = path[: -len("README.md")] or "./"
    elif path.endswith(".md"):
        path = path[:-3] + ".html"
    return path + anchor


def rewrite_links(text, file_dir):
    out, in_code = [], False
    for line in text.splitlines(keepends=True):
        if FENCE.match(line.lstrip()):
            in_code = not in_code
        if not in_code:
            line = LINK.sub(lambda m: "](" + rewrite_target(m.group(1), file_dir) + m.group(2) + ")", line)
        out.append(line)
    return "".join(out)


def front_matter(fields):
    lines = ["---"] + [f"{k}: {json.dumps(v)}" for k, v in fields.items()] + ["---", ""]
    return "\n".join(lines) + "\n"


def protect_liquid(text):
    """Stop Jekyll reading {{ or {% in a page as template code."""
    if "{{" in text or "{%" in text:
        return "{% raw %}\n" + text + "\n{% endraw %}\n"
    return text


def site_url(rel_md):
    """docs-relative .md path -> URL on the site."""
    if rel_md.endswith("README.md"):
        return "/docs/" + rel_md[: -len("README.md")]
    return "/docs/" + rel_md[:-3] + ".html"


def build_nav(docs):
    def page_title(rel):
        with open(os.path.join(docs, rel), encoding="utf-8") as f:
            return title_of(f.read(), rel)

    sections = []
    with open(os.path.join(docs, "README.md"), encoding="utf-8") as f:
        index = f.read()
    # Split the index at its "## [Section](target)" headings. Pages are listed
    # in the order the index gives them, then any others the section's own
    # README.md links to.
    parts = re.split(r"^## \[([^\]]+)\]\(([^)]+)\)", index, flags=re.M)
    for title, target, body in zip(parts[1::3], parts[2::3], parts[3::3]):
        section = {"title": title, "url": site_url(target), "pages": []}
        if target.endswith("README.md"):
            folder = posixpath.dirname(target)
            listed = [posixpath.basename(link) for link in re.findall(r"\]\(([a-z0-9/-]+\.md)(?:#[^)]*)?\)", body)
                      if posixpath.dirname(link) == folder]
            with open(os.path.join(docs, target), encoding="utf-8") as f:
                listed += re.findall(r"\]\(([a-z0-9-]+\.md)(?:#[^)]*)?\)", f.read())
            seen = []
            for link in listed:
                if link != "README.md" and link not in seen:
                    seen.append(link)
            for link in seen:
                rel = posixpath.join(folder, link)
                if os.path.exists(os.path.join(docs, rel)):
                    section["pages"].append({"title": page_title(rel), "url": site_url(rel)})
        else:
            # A section with no README.md of its own: the pages the index lists.
            folder = posixpath.dirname(target)
            for link in dict.fromkeys(re.findall(r"\]\(([a-z0-9/-]+\.md)(?:#[^)]*)?\)", body)):
                if posixpath.dirname(link) == folder:
                    section["pages"].append({"title": page_title(link), "url": site_url(link)})
        sections.append(section)
    return sections


def main(main_dir, site_dir):
    src = os.path.join(main_dir, "docs")
    dst = os.path.join(site_dir, "docs")
    if os.path.exists(dst):
        shutil.rmtree(dst)
    shutil.copytree(src, dst)

    for root, _, files in os.walk(dst):
        for name in files:
            if not name.endswith(".md"):
                continue
            full = os.path.join(root, name)
            rel = os.path.relpath(full, dst).replace(os.sep, "/")
            with open(full, encoding="utf-8") as f:
                text = f.read()
            body = protect_liquid(rewrite_links(text, posixpath.dirname(rel)))
            head = front_matter({
                "layout": "doc",
                "title": title_of(text, name),
                "source": "docs/" + rel,
            })
            os.remove(full)
            out = os.path.join(root, "index.md" if name == "README.md" else name)
            with open(out, "w", encoding="utf-8") as f:
                f.write(head + body)

    with open(os.path.join(main_dir, "CHANGELOG.md"), encoding="utf-8") as f:
        changelog = f.read()
    changelog = re.sub(r"\A# [^\n]*\n+", "", changelog)
    with open(os.path.join(site_dir, "changelog.md"), "w", encoding="utf-8") as f:
        f.write(front_matter({
            "layout": "page",
            "title": "Changelog",
            "permalink": "/changelog/",
            "source": "CHANGELOG.md",
        }) + protect_liquid(rewrite_links(changelog, "..")))

    os.makedirs(os.path.join(site_dir, "_data"), exist_ok=True)
    with open(os.path.join(site_dir, "_data", "docs_nav.json"), "w", encoding="utf-8") as f:
        json.dump(build_nav(src), f, indent=2)
        f.write("\n")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(sys.argv[1], sys.argv[2])
