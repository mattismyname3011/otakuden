# Shortcuts. Run `make <name>`, e.g. `make up`.

TAILWIND ?= tailwindcss

.PHONY: up down logs seed seed-reset generate css run web tools

## Docker -----------------------------------------------------------

up:        ## build and start the site + database
	docker compose up -d --build

down:      ## stop everything (data is kept)
	docker compose down

logs:      ## watch the Go and Next.js logs
	docker compose logs -f app web

seed:      ## add sample posts, subscribers and statistics (development only!)
	docker compose exec app /app/seed

seed-reset: ## delete all posts/subscribers/statistics, then add the sample data
	docker compose exec app /app/seed -reset

## Local development (without Docker for the app) ---------------------

tools:     ## install sqlc (templ comes with the project)
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

generate:  ## after editing .templ or .sql files
	go tool templ generate
	sqlc generate

css:       ## rebuild the CSS (needs the Tailwind standalone tool on your PATH)
	$(TAILWIND) -i web/styles/input.css -o web/static/css/app.css --minify

run: generate css  ## run the Go backend on http://localhost:8080 (reads .env); admin at /admin
	set -a; . ./.env; set +a; go run ./cmd/server

web:       ## run the Next.js public site on http://localhost:3000 (needs `make run` too)
	cd frontend && npm install && npm run dev
