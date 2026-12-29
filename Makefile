SHELL := /bin/bash

COMPOSE_FILE := infra/docker-compose.yml
ENV_FILE := .env
PROTO_DIR := proto
GOBIN := $(shell go env GOPATH)/bin
BIN_DIR := bin

.PHONY: help env compose-up compose-infra-up compose-down compose-logs migrate-up migrate-down migrate-status fmt tidy build proto swagger test-all test-e2e

help: ## Показать доступные команды
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-16s %s\n", $$1, $$2}'

env: ## Создать .env из .env.example, если его ещё нет
	@if [ ! -f $(ENV_FILE) ]; then cp env.example $(ENV_FILE) && echo "Создан $(ENV_FILE)"; else echo "$(ENV_FILE) уже существует"; fi

kafka-render-topics:
	@jq -r \
		--argjson def_p 3 \
		--argjson def_r 1 \
		'(.defaults // {}) as $$d | ($$d.partitions // $$def_p) as $$dp | ($$d.replication_factor // $$def_r) as $$dr | ($$d.config // {}) as $$dc | (.topics // [])[] | (.config // {}) as $$tc | ($$dc + $$tc) as $$cfg | [.name, (.partitions // $$dp), (.replication_factor // $$dr), ([$$cfg | to_entries[] | "\(.key)=\(.value)"] | join(","))] | join("|")' \
		infra/kafka/topics.json > infra/kafka/.topics.generated

# ######### Compose #########
compose-up: env ## Поднять весь стек через Docker Compose
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) up -d --build

compose-infra-up: env kafka-render-topics ## Поднять только инфраструктуру через Docker Compose
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) up -d \
		kafka \
		kafka-init \
		kafbat-ui \
		gateway-redis \
		user-service-postgres \
		tag-service-postgres


compose-down: ## Остановить и удалить контейнеры
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) down -v

compose-logs: ## Смотреть логи контейнеров
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) logs -f


# ######### Миграции локально #########
migrate-up: env ## Накатить миграции локально через cmd/migrate
	@set -a && source $(ENV_FILE) && set +a && \
	go run ./services/user-service/cmd/migrate -dir=up -path=services/user-service/migrations
	go run ./services/tag-service/cmd/migrate -dir=up -path=services/tag-service/migrations

migrate-down: env ## Откатить последнюю миграцию локально
	@set -a && source $(ENV_FILE) && set +a && \
	go run ./services/user-service/cmd/migrate -dir=down -path=services/user-service/migrations
	go run ./services/tag-service/cmd/migrate -dir=down -path=services/tag-service/migrations

migrate-status: env ## Показать статус миграций локально
	@set -a && source $(ENV_FILE) && set +a && \
	go run ./services/user-service/cmd/migrate -dir=status -path=services/user-service/migrations
	go run ./services/tag-service/cmd/migrate -dir=status -path=services/tag-service/migrations


# ######### Go #########
fmt: ## Форматировать Go-код во всех модулях workspace
	gofmt -s -w .

tidy:
	for dir in \
		shared \
		proto \
		tests/e2e \
		services/gateway \
		services/user-service \
		services/tag-service \
	; do \
		go -C "$$dir" mod tidy; \
	done


build: ## Собрать все сервисы в ./bin
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/gateway ./services/gateway/cmd/api/v1
	go build -o $(BIN_DIR)/user-service ./services/user-service/cmd/api/v1
	go build -o $(BIN_DIR)/user-worker ./services/user-service/cmd/worker
	go build -o $(BIN_DIR)/tag-service ./services/tag-service/cmd/api/v1
	go build -o $(BIN_DIR)/tag-worker ./services/tag-service/cmd/worker

proto: ## Сгенерировать Go-код из .proto контрактов
	PATH="$(GOBIN):$$PATH" protoc \
		-I $(PROTO_DIR) \
		--go_out=$(PROTO_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/events/user/v1/user_registered.proto \
		$(PROTO_DIR)/events/tag/v1/tag_deleted.proto \
		$(PROTO_DIR)/user/v1/auth.proto \
		$(PROTO_DIR)/user/v1/profile.proto \
		$(PROTO_DIR)/user/v1/settings.proto \
		$(PROTO_DIR)/tag/v1/tag.proto \
		$(PROTO_DIR)/tag/v1/entity_tag.proto 


swagger: ## Сгенерировать Swagger/OpenAPI спецификацию для gateway
	PATH="$(GOBIN):$$PATH" swag init \
		--dir services/gateway,shared \
		--generalInfo cmd/api/v1/main.go \
		--parseDependency \
		--parseInternal \
		--output services/gateway/docs


test-all: ## Запустить тесты во всех модулях
	for dir in \
		services/gateway \
		services/user-service \
		services/tag-service \
	; do \
		echo "============== Тестирование $$dir =============="; \
		(cd "$$dir" && go test -v -race ./...) || exit 1; \
	done

test-e2e: build ## Собрать бинарники и запустить e2e-тесты
	cd tests/e2e && go test -v -count=1 -timeout=10m ./...
	rm -rf $(BIN_DIR)
