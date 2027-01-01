#!/usr/bin/env python3
"""Write the plugin listing page from the catalog MissionFlow reads.

Usage: python3 _tools/build_plugins.py PATH_TO_WEBSITE [CATALOG]

CATALOG is the address of plugins.yaml, or a local file to read instead.
The default is the catalog the app downloads once a day:
https://raw.githubusercontent.com/clutchlabsapp/mission-flow-plugins/main/plugins.yaml

plugins.md holds the listing. Everything under the marker line is rewritten
on every run, so the text above it is the only part to write by hand. The
listing keeps the order the catalog gives it, which is the order the app
shows plugins under Browse plugins.

An entry the app couldn't install is left out, so one bad line doesn't hide
the rest of the list. If the catalog can't be read at all, the script stops
and the page on the site stays as it was.
"""

import os
import re
import sys
import urllib.request

import yaml

CATALOG_URL = "https://raw.githubusercontent.com/clutchlabsapp/mission-flow-plugins/main/plugins.yaml"
PLUGINS_REPO = "https://github.com/clutchlabsapp/mission-flow-plugins"
MARKER = "<!-- build_plugins.py writes everything below this line. -->"
MAX_CATALOG_SIZE = 1 << 20
COMMIT = re.compile(r"[0-9a-f]{40}\Z")
# The keys one entry holds. See the catalog's README.md.
KEYS = ("id", "name", "summary", "author", "category", "repo", "version", "commit", "requires")


def read_catalog(source):
    if "://" in source:
        with urllib.request.urlopen(source, timeout=15) as response:
            data = response.read(MAX_CATALOG_SIZE + 1)
    else:
        with open(source, "rb") as f:
            data = f.read(MAX_CATALOG_SIZE + 1)
    if len(data) > MAX_CATALOG_SIZE:
        sys.exit("The catalog is bigger than 1 MB, so it doesn't look like a catalog.")
    return data


def catalog_entries(data):
    doc = yaml.safe_load(data.decode("utf-8"))
    if not isinstance(doc, dict) or doc.get("format") != 1:
        sys.exit("The catalog isn't format 1, so this script can't read it.")
    entries, seen = [], set()
    for raw in doc.get("plugins") or []:
        if not isinstance(raw, dict):
            continue
        entry = {key: str(raw.get(key) or "").strip() for key in KEYS}
        if (not entry["id"] or not entry["name"] or not entry["repo"] or not entry["version"]
                or not COMMIT.match(entry["commit"]) or entry["id"] in seen):
            continue
        seen.add(entry["id"])
        # The catalog writes a repository as "github.com/owner/repo".
        entry["url"] = "https://" + entry["repo"].split("://", 1)[-1].strip("/")
        entries.append(entry)
    return entries


def cell(text):
    """One value as one table cell: one line, no pipe taken as a column break."""
    return " ".join(text.split()).replace("|", r"\|")


def listing(entries):
    lines = ["## Plugins you can install", ""]
    if entries:
        lines.append("| Plugin | What it does | Category | Author | Version | Needs MissionFlow |")
        lines.append("| --- | --- | --- | --- | --- | --- |")
        for entry in entries:
            name = f"[{entry['name']}]({entry['url']})"
            version = f"[{entry['version']}]({entry['url']}/commit/{entry['commit']})"
            needs = entry["requires"] or "Any version"
            category = (entry["category"] or "other").capitalize()
            lines.append("| " + " | ".join((
                cell(name), cell(entry["summary"]), cell(category), cell(entry["author"]),
                cell(version), cell(needs),
            )) + " |")
        count = len(entries)
        lines += ["", f"The catalog lists {count} {'plugin' if count == 1 else 'plugins'}, "
                      "in the order the app shows them."]
    else:
        lines.append("The catalog lists no plugins right now.")
    lines += ["", "To add your own, follow the steps in [the catalog's README]"
              f"({PLUGINS_REPO}/blob/main/README.md) and open a pull request. We read "
              "each plugin's code before adding it to the catalog.", ""]
    return "\n".join(lines)


def main(site_dir, source):
    path = os.path.join(site_dir, "plugins.md")
    with open(path, encoding="utf-8") as f:
        page = f.read()
    head, marker, _ = page.partition(MARKER)
    if not marker:
        sys.exit(f"{path} has no marker line, so this script won't guess where the listing goes.")
    body = listing(catalog_entries(read_catalog(source)))
    with open(path, "w", encoding="utf-8") as f:
        f.write(head + marker + "\n\n" + body)


if __name__ == "__main__":
    if len(sys.argv) not in (2, 3):
        sys.exit(__doc__)
    main(sys.argv[1], sys.argv[2] if len(sys.argv) == 3 else CATALOG_URL)
