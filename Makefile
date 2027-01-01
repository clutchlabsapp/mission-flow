.PHONY: db server web dev migrate seed test build-web build-docs build serve-all demo docs-screenshots image push

# Only for Postgres; SQLite is the default and needs no database server.
# Then export DATABASE_URL=postgres://missionflow:missionflow@localhost:5433/missionflow
db:
	docker start mission-flow-db 2>/dev/null || docker run -d --name mission-flow-db \
		-p 127.0.0.1:5433:5432 -v mission-flow-pgdata:/var/lib/postgresql \
		-e POSTGRES_USER=missionflow -e POSTGRES_PASSWORD=missionflow -e POSTGRES_DB=missionflow \
		postgres:18-alpine

# The server. Pure Go, so it builds the same on Windows, Linux and Mac.
server: build-docs
	cd server && go run . serve --hostname 0.0.0.0 --port 8080

migrate:
	cd server && go run . migrate

seed:
	cd server && go run . seed

web:
	cd web && npm run dev

# Builds the web app and copies it into the server, which embeds it.
build-web:
	cd web && npm run build
	find server/internal/webapp/site -mindepth 1 ! -name README.md -exec rm -rf {} +
	cp -R web/dist/. server/internal/webapp/site/

# Copies docs/ into the server, which embeds it as the help pages a new
# install starts with.
build-docs:
	find server/internal/help/shipped -mindepth 1 ! -name .placeholder -exec rm -rf {} +
	cp -R docs/. server/internal/help/shipped/

# One binary holding the API, the web app and the docs: bin/mission-flow.
# The commit and release number go into the binary, so `mission-flow version`
# names the build.
VERSION_PKG := github.com/clutchlabsapp/mission-flow/server/internal/version
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null)
# The release number: the commit's release tag (v1.2.3 gives 1.2.3) if it has
# one, else the number in the server's version package. Or set it:
#   make push APP_VERSION=2026.12.21
APP_VERSION ?= $(or $(patsubst v%,%,$(shell git describe --tags --exact-match --match 'v[0-9]*' 2>/dev/null)),$(shell sed -n 's/^var Number = "\(.*\)"/\1/p' server/internal/version/version.go))

build: build-web build-docs
	cd server && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X $(VERSION_PKG).Commit=$(COMMIT) -X $(VERSION_PKG).Number=$(APP_VERSION)" -o ../bin/mission-flow .

# Serves the built web app from the API, the way the container does.
# One process, one port — no Vite, no proxy.
serve-all: build-web build-docs
	cd server && go run . serve --hostname 0.0.0.0 --port 8080

# SQLite always; Postgres too when TEST_DATABASE_URL is set. Then the
# browser's formula evaluator, against the same cases as the server's.
# It first rewrites the server's words for the browser, so a new or reworded
# message doesn't fail TestServerWords; GitHub still checks they match.
test:
	cd server && UPDATE_WORDS=1 go test ./internal/app -run TestServerWords
	cd server && go vet ./... && go test ./...
	cd web && npm test

# Retakes every image in docs/images from a throwaway database filled with the
# docs' sample organisation. Needs Playwright's Chromium once:
#   cd web && npx playwright install chromium
# Pass names to retake only some: make docs-screenshots SHOTS="home view-builder"
docs-screenshots: build-web build-docs
	cd server && go build -o ../bin/mission-flow .
	node web/scripts/docs-screenshots.mjs $(SHOTS)

# --- the image --------------------------------------------------------------
# Builds the image people pull from Docker Hub, and publishes it:
#   make push                                       # clutchlabsapp/mission-flow:latest and :2026.12.21, the release
#   make push APP_IMAGE=yourname/mission-flow:1.0   # under another name
# Running it is docs/docker-compose.example.yml; see docs/install/containers.md.
APP_IMAGE ?= clutchlabsapp/mission-flow:latest

image:
	docker build --build-arg COMMIT=$(COMMIT) --build-arg VERSION=$(APP_VERSION) -t $(APP_IMAGE) -t $(firstword $(subst :, ,$(APP_IMAGE))):$(APP_VERSION) .

push: image
	docker push $(APP_IMAGE)
	docker push $(firstword $(subst :, ,$(APP_IMAGE))):$(APP_VERSION)

# The browser demo in demo/dist: the web app and the server compiled to
# WebAssembly, for any static host. Its database lives in the visitor's tab.
# The help pages ship without their pictures, which would double the download.
# DEMO_BASE=/demo/ builds it for the website, at getmissionflow.org/demo/.
demo:
	find server/internal/help/shipped -mindepth 1 ! -name .placeholder -exec rm -rf {} +
	cp -R docs/. server/internal/help/shipped/
	rm -rf server/internal/help/shipped/images
	cd demo && npm ci && node build.mjs
