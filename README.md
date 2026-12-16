# The Mission Flow website

This branch holds the website at <https://getmissionflow.org> and nothing else.
GitHub Pages builds it with Jekyll from this branch's top folder.

## What's here

| Path | What it is |
| --- | --- |
| `index.html` | The home page |
| `get-started.md`, `license.md` | The two pages written only for the site |
| `docs/`, `changelog.md`, `_data/docs_nav.json` | Copied from `main`. Don't edit them here |
| `_layouts/` | The page frames: `default` (top bar and footer), `page`, and `doc` (with the docs sidebar) |
| `assets/` | The site's CSS and JavaScript |
| `_tools/sync_docs.py` | The script that copies the docs from `main` |
| `CNAME` | The domain name, for GitHub Pages |

## How the docs get here

The documentation lives on `main`, in `docs/`. When a change to `docs/` or
`CHANGELOG.md` lands on `main`, the workflow `.github/workflows/website-docs.yml`
on `main` runs `_tools/sync_docs.py` and commits the result to this branch.
GitHub Pages then rebuilds the site.

To fix something in the docs, change it on `main`. A change made here is
overwritten by the next copy.

To copy the docs by hand, with `main` checked out in `../mission-flow`:

```bash
python3 _tools/sync_docs.py ../mission-flow .
```

## Previewing the site

You need Ruby and Bundler. Then, in this folder:

```bash
bundle install
bundle exec jekyll serve
```

Open <http://localhost:4000>.

## Writing for the site

Follow [STYLE.md](https://github.com/clutchlabsapp/mission-flow/blob/main/STYLE.md)
on `main`.
