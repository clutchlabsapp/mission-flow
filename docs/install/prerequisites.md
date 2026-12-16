---
layout: "doc"
title: "Prerequisites"
source: "docs/install/prerequisites.md"
---

[Documentation](../) › [Installation](./)

# Prerequisites

What has to be on the machine before you start.

| Tool | Version | Check |
| --- | --- | --- |
| Go | 1.26 or later | `go version` |
| Node.js | 20 or later | `node --version` |
| Docker | any current version, only for containers or Postgres | `docker compose version` |
| Make | any | `make --version` |

Install Go from [go.dev/dl](https://go.dev/dl/). It's one download for
Windows, macOS, and Linux. An older Go, from 1.21 on, downloads the version the
server asks for by itself the first time it builds.

The default database is SQLite, which needs nothing installed. To use a
Postgres 16 you already run instead, see
[Using your own Postgres](configuration.html#using-your-own-postgres).

**Check:** all four commands above print a version.

---

Next: [Quickstart](quickstart.html)
