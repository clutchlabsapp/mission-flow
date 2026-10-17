# The Mission Flow image: the API and the web app it serves, in one process.
#
#   docker build -t yourname/mission-flow:1.0 .
#   docker push yourname/mission-flow:1.0
#
# It carries no proxy and no deployment settings: TLS (Caddy), credentials and
# the rest come from docker-compose.yml or `docker run -e`, so one published
# image serves every install. It runs on its own, too:
#
#   docker run -d -p 8080:8080 -v missionflow:/data yourname/mission-flow:1.0
#
# Without a proxy in front it assumes HTTPS and marks the sign-in cookie Secure,
# which browsers only accept over plain HTTP on localhost. To use it as
# http://some-server:8080, add -e SESSION_COOKIE_SECURE=false.
#
# The first start sets up the database (tables, starter schema, first
# administrator); later starts apply new migrations. A host folder works as the
# volume too (-v ./data:/data): add -e PUID=$(id -u) -e PGID=$(id -g) and its
# files stay yours. One-off commands use the same image with the same volume:
#
#   docker run --rm -v missionflow:/data yourname/mission-flow:1.0 seed

# ------------------------------------------------------------- web build stage
FROM node:22-alpine AS web

WORKDIR /web

# npm ci needs the lockfile; installing before the sources keeps this cached.
COPY web/package.json web/package-lock.json ./
RUN npm ci

COPY web/ ./

# Type-checks, bundles, and writes the .br/.gz variants the server hands over.
RUN npm run build

# ---------------------------------------------------------- server build stage
FROM swift:6.1-noble AS build

RUN apt-get update && apt-get install -y --no-install-recommends \
        libssl-dev zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /build

# Resolve dependencies on their own layer so source edits don't re-fetch Vapor.
COPY server/Package.swift server/Package.resolved ./
RUN swift package resolve

COPY server/Sources ./Sources
COPY server/Tests ./Tests

# Static stdlib keeps the runtime image free of the Swift toolchain.
RUN swift build -c release --product App --static-swift-stdlib

WORKDIR /staging
# Stripped: the symbols are more than half the binary — 196 MB down to 91 MB —
# and nothing in production reads them. A crash report loses its symbol names;
# `swift test` and a debug build are untouched, since both build from source.
RUN BIN="$(swift build --package-path /build -c release --show-bin-path)" \
    && cp "$BIN/App" ./ \
    && strip -s ./App \
    && find -L "$BIN/" -regex '.*\.resources$' -exec cp -Ra {} ./ \;

# -------------------------------------------------------------- runtime stage
FROM ubuntu:noble

LABEL org.opencontainers.image.title="Mission Flow" \
      org.opencontainers.image.description="Mission Flow API and web app" \
      org.opencontainers.image.source="https://github.com/clutchlabsapp/mission-flow" \
      org.opencontainers.image.licenses="AGPL-3.0-only"

# No curl: the health check is a subcommand of the binary, so the image does
# not carry an HTTP client — and the TLS, Kerberos and LDAP libraries that come
# with one — for the sake of one request every ten seconds.
RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*

# /app is the user's home, which useradd makes private (750). It only holds the
# binary and the built web app, so it is opened up: a platform that runs the
# container as some other user ID (a NAS, Kubernetes, compose `user:`) must
# still be able to read them, or the app starts serving the API alone.
RUN useradd --user-group --create-home --system --skel /dev/null --home-dir /app missionflow \
    && chmod 755 /app

# The SQLite file's home. A named volume mounted here starts with this owner.
RUN mkdir /data && chown missionflow:missionflow /data

WORKDIR /app
COPY --from=build --chown=missionflow:missionflow /staging /app
COPY --from=web --chown=missionflow:missionflow /web/dist /app/public
COPY --chmod=755 entrypoint.sh /app/entrypoint.sh

# Where this image puts things, rather than settings: the built web app, which
# is what makes this one process rather than two, and the SQLite file, in /data
# so that a volume mounted there keeps it. DATABASE_URL can still point
# elsewhere — at Postgres, say.
ENV WEB_ROOT=/app/public \
    DATABASE_URL=sqlite:///data/mission-flow.sqlite

# No USER: the container starts as root so entrypoint.sh can make a mounted
# data folder writable, and then runs the app as PUID:PGID (default: the
# missionflow user). The app itself never runs as root.
EXPOSE 8080

# The binary checks itself, reading the same PORT the server listens on.
HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=5 \
    CMD ["./App", "health"]

ENTRYPOINT ["/app/entrypoint.sh"]
# Serving is the default; any other command replaces it (`… seed`, `… --help`).
# No --port: PORT decides, so the server and the health check cannot be told
# different things.
CMD ["serve", "--env", "production", "--hostname", "0.0.0.0"]
