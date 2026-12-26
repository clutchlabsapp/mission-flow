# MissionFlow with this plugin installed and turned off, for the tests only.
# build-image.ts builds it, and each scenario starts a container from it.
ARG MF_IMAGE
ARG MF_COMMIT

# People install plugins from public git addresses, which a test shouldn't
# depend on. MissionFlow's own test tool installs one from a folder instead,
# with the same checks. It comes from the commit MF_IMAGE was built from, so
# the two always agree about the database.
FROM golang:1.27-alpine AS tool
ARG MF_COMMIT
RUN CGO_ENABLED=0 go install "github.com/clutchlabsapp/mission-flow/server/cmd/usertesting@${MF_COMMIT}"

FROM ${MF_IMAGE}
COPY --from=tool /go/bin/usertesting /usr/local/bin/usertesting

# Test settings: email is logged and never sent, nothing is fetched from the
# plugin catalog, and the sign-in cookie works over plain http.
ENV ADMIN_EMAIL=admin@example.org \
    ADMIN_PASSWORD=Testing-only-1! \
    ENCRYPTION_KEY=testing-key-never-used-for-real-data \
    EMAIL_DELIVERY=log \
    PLUGIN_CATALOG_URL=off \
    SESSION_COOKIE_SECURE=false

# This plugin's objects look up initiatives and groups, so the starter objects
# go in before it does.
COPY . /plugin
RUN /app/App seed && usertesting install-plugin /plugin && chown -R missionflow:missionflow /data
