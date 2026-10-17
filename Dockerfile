# The Mission Flow image: the API and the web app it serves, in one process.
#
#   docker build -t yourname/mission-flow:1.0 .
#   docker push yourname/mission-flow:1.0
#
# It carries no proxy and no deployment settings. TLS (Caddy), the database
# URL, credentials and the command to run all come from docker-compose.yml, so
# one published image serves every install.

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

RUN useradd --user-group --create-home --system --skel /dev/null --home-dir /app missionflow

# The SQLite file's home. A named volume mounted here starts with this owner.
RUN mkdir /data && chown missionflow:missionflow /data

WORKDIR /app
COPY --from=build --chown=missionflow:missionflow /staging /app
COPY --from=web --chown=missionflow:missionflow /web/dist /app/public

# Serving the built app is what makes this one process rather than two. This is
# where the image puts it, not a setting, so it is the one variable set here.
ENV WEB_ROOT=/app/public

USER missionflow:missionflow
EXPOSE 8080

# The binary checks itself, reading the same PORT the server listens on.
HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=5 \
    CMD ["./App", "health"]

ENTRYPOINT ["./App"]
# A default so `docker run` works on its own; compose states the command for
# each service itself. No --port: PORT decides, so the server and the health
# check cannot be told different things.
CMD ["serve", "--env", "production", "--hostname", "0.0.0.0"]
