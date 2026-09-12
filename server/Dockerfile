# The build context is the repository root, because one image now carries both
# halves: the API and the web app it serves.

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
RUN BIN="$(swift build --package-path /build -c release --show-bin-path)" \
    && cp "$BIN/App" ./ \
    && find -L "$BIN/" -regex '.*\.resources$' -exec cp -Ra {} ./ \;

# -------------------------------------------------------------- runtime stage
FROM ubuntu:noble

RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates tzdata curl \
    && rm -rf /var/lib/apt/lists/*

RUN useradd --user-group --create-home --system --skel /dev/null --home-dir /app missionflow

WORKDIR /app
COPY --from=build --chown=missionflow:missionflow /staging /app
COPY --from=web --chown=missionflow:missionflow /web/dist /app/public

# Serving the built app is what makes this one process rather than two.
ENV WEB_ROOT=/app/public

USER missionflow:missionflow
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=5 \
    CMD curl -fsS http://localhost:8080/health || exit 1

ENTRYPOINT ["./App"]
CMD ["serve", "--env", "production", "--hostname", "0.0.0.0", "--port", "8080"]
