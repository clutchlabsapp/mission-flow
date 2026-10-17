.PHONY: db server web dev migrate seed test build-web serve-all docs-screenshots up down logs ps seed-docker rebuild

# Only for Postgres; SQLite is the default and needs no database server.
# Then export DATABASE_URL=postgres://missionflow:missionflow@localhost:5433/missionflow
db:
	docker compose --profile postgres up -d db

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

# --- containers -------------------------------------------------------------

up:
	docker compose up -d --build

down:
	docker compose down

rebuild:
	docker compose build --no-cache

logs:
	docker compose logs -f mission-flow caddy

ps:
	docker compose ps

seed-docker:
	docker compose run --rm mission-flow seed

# Builds the app image and publishes it, e.g. make push APP_IMAGE=yourname/mission-flow:1.0
APP_IMAGE ?= mission-flow

image:
	docker build -t $(APP_IMAGE) .

push: image
	docker push $(APP_IMAGE)
