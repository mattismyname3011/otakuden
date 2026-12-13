# Shortcuts. Run `make <name>`, e.g. `make up`.

TAILWIND ?= tailwindcss

.PHONY: up down logs seed seed-reset generate css run tools

## Docker -----------------------------------------------------------

up:        ## build and start the site + database
	docker compose up -d --build

down:      ## stop everything (data is kept)
	docker compose down

logs:      ## watch the app's log
	docker compose logs -f app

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

run: generate css  ## run the app on http://localhost:8080 (reads .env)
	set -a; . ./.env; set +a; go run ./cmd/server
