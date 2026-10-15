[Documentation](../README.md) › [Installation](README.md)

# Prerequisites

What has to be on the machine before you start.

| Tool | Version | Check |
| --- | --- | --- |
| Swift | 5.9 or later (tested on 6.1) | `swift --version` |
| Node.js | 20 or later | `node --version` |
| Docker | any current version; only for containers or Postgres | `docker compose version` |
| Make | any | `make --version` |

On macOS, Swift comes with Xcode 16 or later. On Linux, install a toolchain
from [swift.org/install](https://www.swift.org/install/) — the release builds
for Ubuntu untar into `/opt/swift`, and you add `/opt/swift/usr/bin` to `PATH`.

The default database is SQLite, which needs nothing installed. To use a
Postgres 16 you already run instead, see
[Using your own Postgres](configuration.md#using-your-own-postgres).

**Check:** all four commands above print a version.

---

Next: [Quickstart](quickstart.md)
