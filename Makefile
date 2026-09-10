.PHONY: db server web dev migrate seed test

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
