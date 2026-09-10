.PHONY: db server web dev migrate seed test up down logs ps seed-docker rebuild

db:
	docker compose up -d db

server:
	cd server && swift run App serve --hostname 0.0.0.0 --port 8080

migrate:
	cd server && swift run App migrate --yes

seed:
	cd server && swift run App seed

web:
	cd web && npm run dev

test:
	cd server && swift test

# --- containers -------------------------------------------------------------

up:
	docker compose up -d --build

down:
	docker compose down

rebuild:
	docker compose build --no-cache

logs:
	docker compose logs -f api web

ps:
	docker compose ps

seed-docker:
	docker compose --profile seed run --rm seed
