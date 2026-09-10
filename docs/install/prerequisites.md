[Documentation](../README.md) › [Installation](README.md)

# Prerequisites

What has to be on the machine before you start.

| Tool | Version | Check |
| --- | --- | --- |
| Swift | 5.9 or later (tested on 6.1) | `swift --version` |
| Node.js | 20 or later | `node --version` |
| Docker | any current version | `docker compose version` |
| Make | any | `make --version` |

On macOS, Swift comes with Xcode 16 or later. On Linux, install a toolchain
from [swift.org/install](https://www.swift.org/install/) — the release builds
for Ubuntu untar into `/opt/swift`, and you add `/opt/swift/usr/bin` to `PATH`.

If you already run Postgres 16 locally and would rather not use Docker, skip the database step in the
[Quickstart](quickstart.md) and see [Using your own Postgres](configuration.md#using-your-own-postgres).

**Check:** all four commands above print a version.

---

Next: [Quickstart](quickstart.md)
