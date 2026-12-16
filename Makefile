.PHONY: up down test

up: ## Run the game on http://localhost:8080
	docker compose up --build

down: ## Stop it (saved games are kept)
	docker compose down

test: ## Go format check, vet and tests, against a throwaway PostgreSQL
	docker compose run --rm api-test; status=$$?; docker compose rm -sf test-db; exit $$status
