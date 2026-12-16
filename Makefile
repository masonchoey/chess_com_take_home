CLUSTER := connect4
KUBECTL := kubectl --context kind-$(CLUSTER)

.PHONY: up down test bench e2e k8s-up k8s-down

up: ## Run the game on http://localhost:8080
	docker compose up --build

down: ## Stop it (saved games are kept)
	docker compose down

test: ## Go format check, vet and tests, against a throwaway PostgreSQL
	docker compose run --rm api-test; status=$$?; docker compose rm -sf test-db; exit $$status

bench: ## Time per move and positions per second for each bot difficulty
	docker compose run --rm --no-deps api-test go test -run '^$$' -bench . ./internal/bot

e2e: ## Browser tests against the full stack
	docker compose up --build --detach --wait
	docker compose run --rm e2e

k8s-up: ## Create a local kind cluster and run the game on http://localhost:8081
	kind get clusters | grep -qx $(CLUSTER) || kind create cluster --name $(CLUSTER) --config k8s/kind.yaml
	docker build -t connect4-api:local api
	docker build -t connect4-web:local web
	kind load docker-image connect4-api:local connect4-web:local --name $(CLUSTER)
	$(KUBECTL) apply -k k8s
	$(KUBECTL) -n connect4 rollout restart deployment/api deployment/web
	$(KUBECTL) -n connect4 rollout status statefulset/db --timeout=180s
	$(KUBECTL) -n connect4 rollout status deployment/api --timeout=180s
	$(KUBECTL) -n connect4 rollout status deployment/web --timeout=180s
	@echo "Connect 4 is running on http://localhost:8081"

k8s-down: ## Delete the cluster and its data
	kind delete cluster --name $(CLUSTER)
