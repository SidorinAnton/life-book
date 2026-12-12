SHELL := /bin/bash

COMPOSE_FILE := infra/docker-compose.yml
ENV_FILE := .env
PROTO_DIR := proto
GOBIN := $(shell go env GOPATH)/bin

.PHONY: help env compose-up compose-infra-up compose-down compose-logs migrate-up migrate-down migrate-status fmt proto swagger test-all

help: ## Показать доступные команды
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-16s %s\n", $$1, $$2}'

env: ## Создать .env из .env.example, если его ещё нет
	@if [ ! -f $(ENV_FILE) ]; then cp .env.example $(ENV_FILE) && echo "Создан $(ENV_FILE)"; else echo "$(ENV_FILE) уже существует"; fi


# ========== Compose ==========
compose-up: env ## Поднять весь стек через Docker Compose
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) up -d --build

compose-infra-up: env ## Поднять только инфраструктуру через Docker Compose
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) up -d user-service-postgres 

compose-down: ## Остановить и удалить контейнеры
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) down -v

compose-logs: ## Смотреть логи контейнеров
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) logs -f


# ========== Миграции локально ==========
migrate-up: env ## Накатить миграции локально через cmd/migrate
	@set -a && source $(ENV_FILE) && set +a && \
	go run ./services/user-service/cmd/migrate -dir=up -path=services/user-service/migrations

migrate-down: env ## Откатить последнюю миграцию локально
	@set -a && source $(ENV_FILE) && set +a && \
	go run ./services/user-service/cmd/migrate -dir=down -path=services/user-service/migrations

migrate-status: env ## Показать статус миграций локально
	@set -a && source $(ENV_FILE) && set +a && \
	go run ./services/user-service/cmd/migrate -dir=status -path=services/user-service/migrations


# ========== Go ==========
fmt: ## Форматировать Go-код во всех модулях workspace
	gofmt -s -w .

proto: ## Сгенерировать Go-код из .proto контрактов
	PATH="$(GOBIN):$$PATH" protoc \
		-I $(PROTO_DIR) \
		--go_out=$(PROTO_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/user/v1/auth.proto


swagger: ## Сгенерировать Swagger/OpenAPI спецификацию для gateway
	PATH="$(GOBIN):$$PATH" swag init \
		--dir services/gateway,shared \
		--generalInfo cmd/api/v1/main.go \
		--parseDependency \
		--parseInternal \
		--output services/gateway/docs


test-all: ## Запустить тесты во всех модулях с их инфраструктурой
	@for dir in \
		services/gateway \
		services/user-service \
	; do \
		echo "=== Тестирование $$dir ==="; \
		if [ -f "$$dir/tests/docker-compose.yml" ]; then \
			echo "Поднимаю тестовую инфраструктуру для $$dir..."; \
			docker compose -f $$dir/tests/docker-compose.yml up -d; \
			echo "Ожидание готовности сервисов..."; \
			for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do \
				if docker compose -f $$dir/tests/docker-compose.yml ps --format json | grep -q '"Health":"healthy"'; then \
					if ! docker compose -f $$dir/tests/docker-compose.yml ps --format json | grep -q '"Health":"starting"'; then \
						echo "Все сервисы готовы!"; \
						break; \
					fi; \
				fi; \
				if [ $$i -eq 15 ]; then \
					echo "Предупреждение: не все сервисы стали healthy, но продолжаем..."; \
				fi; \
				echo "Попытка $$i/15 - ждем..."; \
				sleep 2; \
			done; \
			echo "Запускаю тесты..."; \
			(cd $$dir && go test ./...) || exit 1; \
			echo "Опускаю тестовую инфраструктуру..."; \
			docker compose -f $$dir/tests/docker-compose.yml down -v; \
		else \
			echo "Нет тестовой инфраструктуры, запускаю тесты напрямую..."; \
			(cd $$dir && go test ./...) || exit 1; \
		fi; \
	done
