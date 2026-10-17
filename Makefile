.PHONY: db server web dev migrate seed test build-web serve-all docs-screenshots image push

# Only for Postgres; SQLite is the default and needs no database server.
# Then export DATABASE_URL=postgres://missionflow:missionflow@localhost:5433/missionflow
db:
	docker start mission-flow-db 2>/dev/null || docker run -d --name mission-flow-db \
		-p 127.0.0.1:5433:5432 -v mission-flow-pgdata:/var/lib/postgresql/data \
		-e POSTGRES_USER=missionflow -e POSTGRES_PASSWORD=missionflow -e POSTGRES_DB=missionflow \
		postgres:16-alpine

server:
	cd server && swift run App serve --hostname 0.0.0.0 --port 8080

migrate:
	cd server && swift run App migrate --yes

seed:
	cd server && swift run App seed

web:
	cd web && npm run dev

# Builds the web app and serves it from the API, the way the container does.
# One process, one port — no Vite, no proxy.
build-web:
	cd web && npm run build

serve-all: build-web
	cd server && WEB_ROOT=$(CURDIR)/web/dist swift run App serve --hostname 0.0.0.0 --port 8080

test:
	cd server && swift test

# Retakes every image in docs/images from a throwaway database filled with the
# docs' sample organisation. Needs Playwright's Chromium once:
#   cd web && npx playwright install chromium
# Pass names to retake only some: make docs-screenshots SHOTS="home view-builder"
docs-screenshots: build-web
	cd server && swift build
	node web/scripts/docs-screenshots.mjs $(SHOTS)

# --- the image --------------------------------------------------------------
# Builds the image people pull from Docker Hub, and publishes it:
#   make push                                       # clutchlabsapp/mission-flow:latest
#   make push APP_IMAGE=yourname/mission-flow:1.0   # under another name
# Running it is docs/docker-compose.example.yml; see docs/install/containers.md.
APP_IMAGE ?= clutchlabsapp/mission-flow:latest

image:
	docker build -t $(APP_IMAGE) .

push: image
	docker push $(APP_IMAGE)
