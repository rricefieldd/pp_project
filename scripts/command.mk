MODULES := ./game_service/... ./level_service/... ./player_service/...

.PHONY: test race vet build integration cov generate-api up down offline
test:
	go test -count=1 $(MODULES)

race:
	go test -race -count=1 $(MODULES)

vet:
	go vet $(MODULES)

build:
	@set -e; for dir in game_service player_service level_service; do \
		(cd $$dir && GOWORK=off CGO_ENABLED=0 go build -mod=readonly -o ../bin/$$dir ./cmd/app); \
	done

integration:
	sh scripts/integration.sh

cov:
	sh scripts/coverage.sh

generate-api:
	sh scripts/generate.sh

up:
	docker compose up --build -d

down:
	docker compose down

