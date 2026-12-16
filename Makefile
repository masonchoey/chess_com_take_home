.PHONY: up down test e2e

up: ## Run the game on http://localhost:8080
	docker compose up --build

down: ## Stop it (saved games are kept)
	docker compose down

test: ## Go format check, vet and tests, against a throwaway PostgreSQL
	docker compose run --rm api-test; status=$$?; docker compose rm -sf test-db; exit $$status

e2e: ## Browser tests against the full stack
	docker compose up --build --detach --wait
	docker compose run --rm e2e
