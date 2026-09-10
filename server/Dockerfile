# ---------------------------------------------------------------- build stage
FROM swift:6.1-noble AS build

RUN apt-get update && apt-get install -y --no-install-recommends \
        libssl-dev zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /build

# Resolve dependencies on their own layer so source edits don't re-fetch Vapor.
COPY Package.swift Package.resolved ./
RUN swift package resolve

COPY Sources ./Sources
COPY Tests ./Tests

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

USER missionflow:missionflow
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=5 \
    CMD curl -fsS http://localhost:8080/health || exit 1

ENTRYPOINT ["./App"]
CMD ["serve", "--env", "production", "--hostname", "0.0.0.0", "--port", "8080"]
