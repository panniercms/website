.DEFAULT_GOAL := help

.PHONY: help
help: ## List the targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

.env:
	cp .env.example .env
	go run . key:generate

.PHONY: setup
setup: .env ## Create the tables and load the site's content
	go run . migrate
	go run . pannier:migrate -n
	go run . pannier:seed site
	go run . pannier:user admin@example.com --role admin || true

.PHONY: dev
dev: setup ## Set up, then serve the site on http://localhost:8490 (admin at /admin)
	go run .

.PHONY: test
test: ## Run the Go tests
	go vet ./...
	go test ./...

.PHONY: check
check: ## Run every check (scripts/check.sh)
	scripts/check.sh

.PHONY: guides
guides: ## Copy the guides of the Pannier in go.mod into guides/
	go run . site:guides

.PHONY: docker
docker: ## Build the Docker image
	docker build -t panniercms .
