# Скелет системы

## Текстовое описание

**Что здесь происходит:** это фундамент. Мы ещё не делаем бизнес-фич (похудение, еда, тренировки), но строим весь
инфраструктурный каркас, на который потом «повесим» остальные сервисы. Три сервиса: `gateway` (точка
входа), `user-service` (регистрация/логин/профиль/настройки) и `tag-service` (теги/сферы жизни).

**Поток регистрации:** клиент шлёт `POST /api/v1/auth/register` в gateway → gateway проксирует в user-service →
user-service создаёт пользователя, хэширует пароль (bcrypt), сохраняет в `user_db`, и через outbox публикует
событие `user.registered` в Kafka. `tag-service` подписан на это событие и «сеет» пользователю стартовые теги (Здоровье,
Развитие, Финансы, Отношения, Быт, Творчество, Карьера).

**Поток логина:** клиент шлёт `POST /api/v1/auth/login` → gateway → user-service → проверка пароля → выдача JWT (
access + refresh). Access-токен короткоживущий (15 мин), refresh — длинный (7 дней), хранится в `user_db` (таблица
refresh_tokens).

**Поток авторизованного запроса:** клиент шлёт `GET /api/v1/profile` с `Authorization: Bearer <jwt>` → gateway
валидирует подпись и срок JWT, извлекает `user_id`, кладёт его в заголовок `X-User-Id` и проксирует в user-service.
Внутренние сервисы доверяют `X-User-Id` (они в приватной сети, снаружи недоступны).

**Наблюдаемость:** каждый сервис отдаёт `/metrics` (Prometheus), `/healthz` (liveness), `/readyz` (readiness). Логи —
JSON через `slog`. Трейсы — OpenTelemetry: `X-Request-Id` пробрасывается от gateway до БД и Kafka.

```mermaid
flowchart TD
    subgraph Client["🟦 Клиент"]
        UI[Frontend / Swagger UI]
    end

    subgraph Gateway["🟩 gateway"]
        GW_HTTP[HTTP Server<br/>JWT, rate-limit, request-id]
        GW_GRPC[gRPC Client]
    end

    subgraph UserSvc["🟩 user-service"]
        U_API[HTTP/gRPC API]
        U_SVC[Auth + Profile + Settings]
        U_REPO[Repo]
    end

    subgraph TagSvc["🟩 tag-service"]
        T_API[HTTP/gRPC API]
        T_SVC[Tag + EntityTag]
        T_REPO[Repo]
    end

    subgraph Infra["🟨 Инфраструктура"]
        PG_U[(user_db)]
        PG_T[(tag_db)]
        RDS[(Redis<br/>rate-limit)]
        PROM[Prometheus]
        GRAF[Grafana]
        LOKI[Loki]
        JAEG[Jaeger]
    end

    UI -- "HTTP/REST + JWT" --> GW_HTTP
    GW_HTTP -- "gRPC" --> GW_GRPC
    GW_GRPC -- "user.proto" --> U_API
    GW_GRPC -- "tag.proto" --> T_API

    U_API --> U_SVC --> U_REPO --> PG_U
    T_API --> T_SVC --> T_REPO --> PG_T

    GW_HTTP -. "rate-limit" .-> RDS

    GW_HTTP -. "/metrics" .-> PROM
    U_API -. "/metrics" .-> PROM
    T_API -. "/metrics" .-> PROM
    PROM --> GRAF
    GW_HTTP -. "логи" .-> LOKI
    GW_HTTP -. "трейсы" .-> JAEG
```

Другой вариант:

```mermaid
flowchart LR
    Client([Client])

    subgraph Public["Публичная сеть"]
        GW["gateway<br/>:8080<br/>JWT, rate-limit,<br/>request-id, routing"]
    end

    subgraph Private["Приватная сеть (K8s)"]
        USR["user-service<br/>:50051 (gRPC)<br/>:8081 (HTTP)"]
        TAG["tag-service<br/>:50052 (gRPC)<br/>:8082 (HTTP)"]
    end

    subgraph Data["Хранилища"]
        UDB[("user_db<br/>(PostgreSQL)")]
        TDB[("tag_db<br/>(PostgreSQL)")]
        RDS[("Redis<br/>(rate-limit)")]
        KFK[("Kafka<br/>(user.registered)")]
    end

    subgraph Obs["Observability"]
        PROM["Prometheus"]
        GRAF["Grafana"]
        LOKI["Loki"]
        TEMPO["Tempo/Jaeger"]
        OTEL["OTel Collector"]
    end

    Client -->|"HTTP/REST"| GW
    GW -->|"gRPC: Auth, Profile"| USR
    GW -->|"gRPC: Tags"| TAG
    GW --- RDS
    USR --- UDB
    TAG --- TDB
    USR -.->|"user.registered"| KFK
    KFK -.->|"consume: seed tags"| TAG

    GW -.->|"/metrics"| PROM
    USR -.->|"/metrics"| PROM
    TAG -.->|"/metrics"| PROM
    PROM --> GRAF
    GW -.->|"logs"| LOKI
    USR -.->|"logs"| LOKI
    TAG -.->|"logs"| LOKI
    GW -.->|"traces"| OTEL
    USR -.->|"traces"| OTEL
    TAG -.->|"traces"| OTEL
    OTEL --> TEMPO

    classDef svc fill:#e3f2fd,stroke:#1976d2,stroke-width:2px
    classDef store fill:#f3e5f5,stroke:#7b1fa2
    classDef obs fill:#fff8e1,stroke:#f9a825
    class GW,USR,TAG svc
    class UDB,TDB,RDS,KFK store
    class PROM,GRAF,LOKI,TEMPO,OTEL obs
```

## Внутренняя структура сервиса (этап 1)

```mermaid
flowchart TB
    subgraph Svc["services/user-service"]
        CMD["cmd/api/main.go<br/>(wiring)"]
        H["internal/handler<br/>(HTTP + gRPC)"]
        S["internal/service<br/>(бизнес-логика)"]
        R["internal/repository<br/>(PostgreSQL)"]
        B["internal/broker<br/>(Kafka producer)"]
        M["internal/model<br/>(домен)"]
    end

    H --> S
    S --> R
    S --> B
    S --> M
    R --> DB[("user_db")]
    B --> KFK[("Kafka")]

    subgraph Shared["shared/"]
        L["logger (slog + request_id)"]
        HT["httpx (middleware)"]
        GR["grpcx (interceptors)"]
        ER["errors (домен → HTTP/gRPC)"]
        CF["config (env)"]
    end

    H -.-> HT
    H -.-> GR
    H -.-> ER
    CMD -.-> CF
    S -.-> L
```

**Что здесь:** показана типичная внутренняя структура Go-сервиса. `cmd/api/main.go` — точка входа, вручную «проводит»
зависимости (DI). `handler` — тонкий слой, только парсинг запроса и вызов сервиса. `service` — вся бизнес-логика, знает
про `repository` и `broker`. `repository` — SQL-запросы. `broker` — публикация в Kafka. `shared/` — переиспользуемые
библиотеки без доменной логики.
