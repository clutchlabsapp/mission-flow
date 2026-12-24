# The MissionFlow website

This branch holds the website at <https://getmissionflow.org> and nothing else.
GitHub Pages builds it with Jekyll from this branch's top folder.

## What's here

| Path | What it is |
| --- | --- |
| `index.md` | The home page, in plain markdown. Its front matter says how each part of it is laid out |
| `get-started.md`, `compare.md`, `ai-use.md`, `license.md` | The pages written only for the site |
| `docs/`, `changelog.md`, `_data/docs_nav.json` | Copied from `main`. Don't edit them here |
| `_layouts/` | The page frames: `default` (top bar and footer), `home` (turns `index.md` into the home page), `page`, and `doc` (with the docs sidebar, and a list of headings on pages of 1,000 words or more) |
| `assets/` | The site's CSS, JavaScript, and WEBP icons |
| `logo.svg` | The logo. The other logo files are made from it (see below) |
| `_includes/logo.svg`, `favicon.svg` | Copies of the logo for the top bar and the browser tab. Their darkest part turns light in dark mode |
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

## Changing the logo

`logo.svg` is the source. If it changes, these need to change with it:

- `_includes/logo.svg`: the same shapes, with each color written as `var(--logo-back)`, `var(--logo-mid)`, or `var(--logo-front)`. The colors are set at the top of `assets/css/site.css`.
- `favicon.svg`: the same shapes, with the colors in its `<style>` block.
- `assets/img/*.webp`: the icon at 32 and 192 pixels, and a 180 pixel version on white for phone home screens.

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
