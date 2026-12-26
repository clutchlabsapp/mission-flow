# The MissionFlow image: the API and the web app it serves, in one process.
#
#   docker build -t yourname/mission-flow:1.0 .
#   docker push yourname/mission-flow:1.0
#
# It carries no proxy and no deployment settings: TLS (your reverse proxy,
# or Setup > Overview), credentials and the rest come from docker-compose.yml or
# `docker run -e`, so one published image serves every install. It runs on its
# own, too:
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
# Both build stages run on the building machine's own processor, whichever
# one the image is for: the web files are the same everywhere, and Go compiles
# for the other. Under emulation, npm can hang for hours.
FROM --platform=$BUILDPLATFORM node:22-alpine AS web

WORKDIR /web

# npm ci needs the lockfile; installing before the sources keeps this cached.
COPY web/package.json web/package-lock.json ./
RUN npm ci

COPY web/ ./

# Type-checks, bundles, and writes the .br/.gz variants the server hands over.
RUN npm run build

# ---------------------------------------------------------- server build stage
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build

WORKDIR /build

# Download modules on their own layer so source edits don't re-fetch them.
COPY server/go.mod server/go.sum ./
RUN go mod download

COPY server/ ./
# The web build is embedded in the binary, so the image needs no WEB_ROOT.
COPY --from=web /web/dist/ ./internal/webapp/site/
# So are the docs, as the help pages a new install starts with.
COPY docs/ ./internal/help/shipped/

# Pure Go (the SQLite driver included), so the binary is static and the
# runtime image needs no compiler libraries. -s -w drops debug symbols.
# VERSION is the release number (1.2.3, from the release's tag); left empty,
# the binary reports the number in its version package.
# Docker sets TARGETOS and TARGETARCH to what the image is for.
ARG TARGETOS
ARG TARGETARCH
ARG COMMIT=""
ARG VERSION=""
RUN pkg=github.com/clutchlabsapp/mission-flow/server/internal/version; \
    flags="-s -w -X $pkg.Commit=${COMMIT}"; \
    if [ -n "${VERSION}" ]; then flags="$flags -X $pkg.Number=${VERSION}"; fi; \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="$flags" -o /staging/App .

# -------------------------------------------------------------- runtime stage
FROM ubuntu:noble

LABEL org.opencontainers.image.title="MissionFlow" \
      org.opencontainers.image.description="MissionFlow API and web app" \
      org.opencontainers.image.source="https://github.com/clutchlabsapp/mission-flow" \
      org.opencontainers.image.licenses="AGPL-3.0-only"

# No curl: the health check is a subcommand of the binary, so the image does
# not carry an HTTP client — and the TLS, Kerberos and LDAP libraries that come
# with one — for the sake of one request every ten seconds.
RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*

# The app's own user, with a fixed ID so it is the same in every build and on
# every host. 10001 sits above the IDs hosts give people (1000 and up) and
# their system accounts (below 1000), so it rarely matches one. To use another:
#   docker build --build-arg APP_UID=20001 --build-arg APP_GID=20001 .
ARG APP_UID=10001
ARG APP_GID=10001
# /app only holds the binary, so anyone may read it: a platform that runs the
# container as some other user ID (a NAS, Kubernetes, compose `user:`) must
# still be able to run it.
RUN groupadd --gid "$APP_GID" missionflow \
    && useradd --uid "$APP_UID" --gid missionflow --no-create-home --home-dir /app \
        --shell /usr/sbin/nologin missionflow \
    && mkdir -m 755 /app

# The SQLite file's home. A named volume mounted here starts with this owner.
RUN mkdir /data && chown missionflow:missionflow /data

WORKDIR /app
COPY --from=build --chown=missionflow:missionflow /staging /app
COPY --chmod=755 entrypoint.sh /app/entrypoint.sh

# Where this image puts the SQLite file, rather than a setting: in /data, so
# that a volume mounted there keeps it. DATABASE_URL can still point
# elsewhere — at Postgres, say.
ENV DATABASE_URL=sqlite:///data/mission-flow.sqlite

# Beside it, the certificates it gets once HTTPS is on. Kept in the volume so a
# new container uses the ones there are: Let's Encrypt limits how many it gives.
ENV CERTIFICATES_DIR=/data/certificates

# No USER: the container starts as root so entrypoint.sh can make a mounted
# data folder writable, and then runs the app as PUID:PGID (default: the
# missionflow user). The app itself never runs as root.
EXPOSE 8080

# The binary checks itself, reading the same PORT the server listens on.
HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=5 \
    CMD ["./App", "health"]

ENTRYPOINT ["/app/entrypoint.sh"]
# Serving is the default; any other command replaces it (`… seed`, `… version`).
# No --port: PORT decides, so the server and the health check cannot be told
# different things.
CMD ["serve", "--env", "production", "--hostname", "0.0.0.0"]
