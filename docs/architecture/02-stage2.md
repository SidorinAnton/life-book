# Ядро MVP

## Текстовое описание

**Что здесь:** добавляем «мясо» — домен здоровья. Пять новых сервисов: `goal-service` (цели), `habit-service` (
привычки), `metric-service` (метрики), `food-service` (еда), `file-service` (файлы). Gateway превращается в полноценный
BFF: собирает дашборд параллельно из четырёх сервисов с общим таймаутом 500 мс, кэширует в Redis на 60 секунд, при
падении одного сервиса возвращает остальные виджеты + `warnings`.

**Как связаны сервисы:**

- **Синхронно (gRPC):** `gateway` → каждый сервис при сборке дашборда. Это «здесь и сейчас» — пользователь ждёт ответа,
  поэтому вызовы идут параллельно (`errgroup`) с общим таймаутом 500 мс и частичным отказом (если один сервис упал —
  возвращаем остальные виджеты + `warnings`, не 500). Также gRPC используется для внутренних типизированных
  вызовов: `goal-service` → `tag-service` (`ValidateTags`), `habit-service` → `goal-service` (`ExistsGoal`).
- **Асинхронно (Kafka):** доменные события. Например, `metric-service` при записи веса
  публикует `metric.logged` → `goal-service` пересчитывает прогресс цели, `habit-service` закрывает computed-привычку
  «взвеситься», `gateway` инвалидирует кэш дашборда. Партиционирование по `user_id` — гарантирует порядок событий для
  одного пользователя. Гарантия доставки — **at-least-once** (событие может прийти дважды).
- **Outbox (гарантия отправки):** каждый сервис-продюсер в **одной транзакции** БД пишет доменную запись + событие в
  таблицу `outbox`. Фоновый relay-воркер (`cmd/worker`) читает `outbox` через `SELECT ... FOR UPDATE SKIP LOCKED` (
  несколько реплик не мешают друг другу и не публикуют одно и то же дважды) и публикует в Kafka. После успешной
  публикации — помечает `published_at`. Если публикация упала — ретраит с экспоненциальной задержкой, после N попыток —
  в `*.dlq`. Гарантия: если транзакция закоммитилась — событие **обязательно** будет опубликовано.
- **Inbox (гарантия идемпотентности):** каждый сервис-консьюмер в **одной транзакции** БД делает
  бизнес-изменения + `INSERT INTO consumer_inbox (consumer_name, event_id) ON CONFLICT DO NOTHING`. Если `event_id` уже
  есть (повторная доставка) — транзакция выходит без изменений. Таблица `consumer_inbox` живёт в БД **каждого**
  консьюмера (не общая), PK `(consumer_name, event_id)`, TTL 7 дней (фоновый job чистит старые). Гарантия: эффект
  применится **ровно один раз**, даже если событие пришло дважды.
- **Вместе outbox + inbox дают exactly-once effect** поверх at-least-once транспорта Kafka: outbox гарантирует, что
  событие не потеряется при отправке; inbox — что не применится дважды при получении.

В каждом сервисе-консьюмере миграция:

```sql
CREATE TABLE consumer_inbox (
    consumer_name TEXT NOT NULL,
    event_id      UUID NOT NULL,
    completed_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer_name, event_id)
);
CREATE INDEX idx_consumer_inbox_completed_at ON consumer_inbox (completed_at);
```

```mermaid
sequenceDiagram
    autonumber
    participant P as Продюсер<br/>(metric-service)
    participant DB_P as metric_db
    participant R as Relay<br/>(cmd/worker)
    participant K as Kafka
    participant C as Консьюмер<br/>(goal-service)
    participant DB_C as goal_db

    Note over P,DB_P: Одна транзакция
    P->>DB_P: INSERT metric_entry
    P->>DB_P: INSERT outbox (metric.logged)
    DB_P-->>P: COMMIT

    loop каждые 5с
        R->>DB_P: SELECT ... FOR UPDATE SKIP LOCKED
        DB_P-->>R: пачка неопубликованных
        R->>K: publish metric.logged
        K-->>R: ack
        R->>DB_P: UPDATE outbox SET published_at = now()
    end

    K-->>C: deliver metric.logged (event_id=abc)
    Note over C,DB_C: Одна транзакция
    C->>DB_C: INSERT consumer_inbox (goal-service, abc)<br/>ON CONFLICT DO NOTHING
    alt inserted (первый раз)
        C->>DB_C: UPDATE goal SET progress_pct = ...
        DB_C-->>C: COMMIT
    else conflict (повтор)
        C->>C: return nil (пропуск)
    end
```

**Database-per-service:** у каждого сервиса своя БД (`goal_db`, `habit_db`, `metric_db`, `food_db`, `file_db`). Сервисы
не лезут в чужие БД. Если нужны данные — gRPC-вызов или событие. Денормализация (`tag_ids jsonb` в каждой сущности) —
для быстрого чтения без сетевых походов.

```mermaid
flowchart TB
    Client([Client])

    subgraph Edge["Публичная сеть"]
        GW["gateway (BFF)<br/>JWT, rate-limit,<br/>dashboard fan-out,<br/>Redis cache 60s"]
    end

    subgraph Svc["Приватная сеть (K8s)"]
        USR["user-service"]
        TAG["tag-service"]
        GOAL["goal-service<br/>цели, этапы,<br/>progress, eta"]
        HAB["habit-service<br/>привычки, логи,<br/>streak, computed"]
        MET["metric-service<br/>метрики,<br/>агрегации"]
        FOOD["food-service<br/>продукты, рационы,<br/>дневник"]
        FILE["file-service<br/>MinIO/S3,<br/>presigned URL"]
    end

    subgraph Data["Хранилища"]
        UDB[("user_db")]
        TDB[("tag_db")]
        GDB[("goal_db")]
        HDB[("habit_db")]
        MDB[("metric_db")]
        FDB[("food_db")]
        FLDB[("file_db")]
        MINIO[("MinIO")]
        REDIS[("Redis<br/>dashboard cache,<br/>streak, series")]
        KAFKA[("Kafka<br/>outbox relay")]
    end

    Client -->|"HTTP"| GW

    GW -->|"gRPC"| USR
    GW -->|"gRPC"| TAG
    GW -->|"gRPC parallel<br/>(errgroup, 500ms)"| GOAL
    GW -->|"gRPC parallel"| HAB
    GW -->|"gRPC parallel"| MET
    GW -->|"gRPC parallel"| FOOD
    GW -->|"gRPC"| FILE

    GW --- REDIS
    USR --- UDB
    TAG --- TDB
    GOAL --- GDB
    HAB --- HDB
    MET --- MDB
    FOOD --- FDB
    FILE --- FLDB
    FILE --- MINIO
    GOAL --- REDIS
    HAB --- REDIS
    MET --- REDIS
    FOOD --- REDIS

    USR -.->|"publish"| KAFKA
    GOAL -.->|"publish/consume"| KAFKA
    HAB -.->|"publish/consume"| KAFKA
    MET -.->|"publish"| KAFKA
    FOOD -.->|"publish"| KAFKA
    TAG -.->|"consume *.created"| KAFKA
    GW -.->|"consume: invalidate cache"| KAFKA

    classDef edge fill:#ffebee,stroke:#c62828,stroke-width:2px
    classDef core fill:#e3f2fd,stroke:#1976d2,stroke-width:2px
    classDef mvp fill:#e8f5e9,stroke:#388e3c,stroke-width:2px
    classDef store fill:#f3e5f5,stroke:#7b1fa2
    class GW edge
    class USR,TAG core
    class GOAL,HAB,MET,FOOD,FILE mvp
    class UDB,TDB,GDB,HDB,MDB,FDB,FLDB,MINIO,REDIS,KAFKA store
```

## Поток данных в MVP (кто кого слушает)

```mermaid
flowchart LR
    subgraph Producers["Producers (пишут события)"]
        MET["metric-service"]
        FOOD["food-service"]
        HAB["habit-service"]
        GOAL["goal-service"]
        USR["user-service"]
        FILE["file-service"]
    end

    subgraph Topics["Kafka topics"]
        T1["metric.logged"]
        T2["food.entry.created"]
        T3["habit.completed"]
        T4["goal.updated"]
        T5["user.updated"]
        T6["file.uploaded"]
        T7["*.created / *.deleted"]
    end

    subgraph Consumers["Consumers (читают события)"]
        C_GOAL["goal-service"]
        C_HAB["habit-service"]
        C_TAG["tag-service"]
        C_GW["gateway (cache invalidation)"]
        C_NOTIF["notification-service (этап 3)"]
    end

    MET --> T1
    FOOD --> T2
    HAB --> T3
    GOAL --> T4
    USR --> T5
    FILE --> T6
    GOAL --> T7
    HAB --> T7
    FOOD --> T7

    T1 --> C_GOAL
    T1 --> C_HAB
    T1 --> C_GW
    T2 --> C_HAB
    T2 --> C_GW
    T3 --> C_GOAL
    T3 --> C_GW
    T4 --> C_GW
    T4 --> C_NOTIF
    T5 --> C_GW
    T7 --> C_TAG

    classDef prod fill:#e8f5e9,stroke:#388e3c
    classDef topic fill:#fff8e1,stroke:#f9a825
    classDef cons fill:#e3f2fd,stroke:#1976d2
    class MET,FOOD,HAB,GOAL,USR,FILE prod
    class T1,T2,T3,T4,T5,T6,T7 topic
    class C_GOAL,C_HAB,C_TAG,C_GW,C_NOTIF cons
```

**Что здесь:** таблица «кто производит / кто потребляет» события. Видно, что одно событие (`metric.logged`) может иметь
несколько консьюмеров, и каждый обрабатывает его независимо. Например, `goal-service` пересчитывает
прогресс, `habit-service` закрывает computed-привычку, gateway сбрасывает кэш дашборда. Это ключевая идея event-driven:
продюсер не знает про консьюмеров, они подписываются сами.

### Виджеты дашборда (BFF)

```mermaid
flowchart TB
    subgraph BFF["gateway (BFF) GET /api/v1/dashboard"]
        AGG["fan-out via errgroup<br/>timeout 500ms"]
        CACHE{"Redis cache?<br/>dashboard:user:tag:date"}
        MERGE["merge widgets<br/>+ warnings"]
    end

    subgraph Widgets["Виджеты (данные, не хардкод)"]
        W1["weight_chart<br/>(7d moving avg,<br/>goal line, milestones)"]
        W2["habit_grid<br/>(week/month + streak)"]
        W3["goal_progress<br/>(progress bar,<br/>current milestone, status)"]
        W4["daily_kcal<br/>(eaten / target / remaining)"]
        W5["recent_foods<br/>(quick add)"]
    end

    subgraph Svc["Сервисы"]
        GOAL["goal-service"]
        HAB["habit-service"]
        MET["metric-service"]
        FOOD["food-service"]
    end

    CACHE -->|"hit"| MERGE
    CACHE -->|"miss"| AGG
    AGG -->|"gRPC"| GOAL
    AGG -->|"gRPC"| HAB
    AGG -->|"gRPC"| MET
    AGG -->|"gRPC"| FOOD
    GOAL --> W3
    HAB --> W2
    MET --> W1
    FOOD --> W4
    FOOD --> W5
    W1 --> MERGE
    W2 --> MERGE
    W3 --> MERGE
    W4 --> MERGE
    W5 --> MERGE
    MERGE -->|"set TTL 60s"| CACHE
```

**Что здесь:** BFF-логика. Сначала проверяем Redis. Если промах — параллельно (через `errgroup`) идём в 4 сервиса с
общим таймаутом 500 мс. Каждый сервис отдаёт свой виджет. Если один упал — возвращаем
остальные + `warnings: [{widget, error}]`, статус 200 (не 500). Ответ кэшируем на 60 секунд;
события `metric.logged`/`habit.completed`/`goal.updated`/`food.entry.created` инвалидируют кэш.
