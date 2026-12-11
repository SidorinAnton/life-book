# Создание цели с тегами

## Текстовое описание

**Пользователь создаёт цель** «Похудеть на 30 кг» с тегом «Здоровье». Клиент
шлёт `POST /api/v1/goals {title, metric_key: "weight", direction: "down", start: 110, target: 80, deadline, tag_ids: [health_tag_id]}`.
Gateway валидирует JWT → `X-User-Id` → `goal-service`.

**`goal-service`:**

1. Валидирует вход (`target < start` для `direction=down`, `deadline` в будущем, корректность `tag_ids`).
2. Без синхронного похода в `tag-service` в одной транзакции БД делает: `INSERT Goal`, `INSERT GoalLink` (связь
   с `metric_key=weight`), `INSERT outbox(goal.created)` (включая `tag_ids`).
3. Отвечает `201 Created`.

**Асинхронно:** outbox-relay публикует `goal.created` в Kafka (партиционирование по `user_id`). `tag-service` потребляет
событие (с проверкой идемпотентности через `consumer_inbox`) и делает upsert в `entity_tags` (связь `goal` ↔ `tag`). При
необходимости `habit-service` также может реагировать на `goal.created` для автосоздания привычек по шаблону.

**Почему асинхронно:** мы не блокируем запись цели сетевым вызовом в другой сервис и не роняем создание цели `503`-й
ошибкой при временной недоступности `tag-service`. Связи `entity_tags` догоняют асинхронно через Kafka, а при удалении
тега (`tag.deleted`) сервисы чистят `tag_ids` у своих сущностей.

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant GW as gateway
    participant GOAL as goal-service
    participant GDB as goal_db
    participant OB as outbox
    participant KFK as Kafka
    participant TAG as tag-service
    participant TDB as tag_db

    C->>GW: POST /api/v1/goals {title, metric_key, start, target, tag_ids[]}
    GW->>GW: validate JWT → user_id
    GW->>GOAL: gRPC CreateGoal(user_id, request)
    GOAL->>GOAL: validate (target < start for down, deadline future)
    GOAL->>GDB: BEGIN TX
    GOAL->>GDB: INSERT Goal (с tag_ids)
    GOAL->>GDB: INSERT GoalLink(metric_key=weight)
    GOAL->>OB: INSERT outbox(goal.created) [same TX]
    GOAL->>GDB: COMMIT
    GOAL-->>GW: Goal {id, ...}
    GW-->>C: 201 Goal

    Note over OB,KFK: async outbox relay
    OB->>KFK: publish goal.created {event_id, user_id, goal_id, tag_ids[], metric_key}
    KFK->>TAG: consume goal.created (check consumer_inbox)
    TAG->>TDB: UPSERT entity_tags(goal_id, tag_id)
```

**Ключевые моменты:** `goal.created` пишется в `outbox` в одной транзакции с целью — если Kafka недоступна, событие
надёжно уйдёт позже через relay. Консьюмер в `tag-service` использует `consumer_inbox` (`consumer_name`, `event_id`),
поэтому повторная доставка события не создаст дублей.
