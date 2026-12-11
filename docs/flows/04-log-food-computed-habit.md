# Запись еды → computed-привычка

## Текстовое описание

**Пользователь записал обед:** клиент
шлёт `POST /api/v1/food/entries {meal_type: "lunch", name: "курица с рисом", kcal: 450, protein: 35, fat: 12, carbs: 50, datetime}`.
Gateway → `food-service`.

**`food-service`:**

1. Валидирует входные данные.
2. В одной транзакции БД делает: `INSERT FoodEntry`, `INSERT outbox(food.entry.created)`.
3. Инвалидирует свой кэш `food:recent:{user_id}`.
4. Отвечает `201 Created`.

**Асинхронно (Kafka):**

- Outbox-relay публикует `food.entry.created` (ключ партиционирования — `user_id`).
- `habit-service` потребляет `food.entry.created`. В одной транзакции проверяет идемпотентность
  через `consumer_inbox(consumer_name, event_id)`, находит активные computed-привычки пользователя с
  источником `food` / `food.entry.created`, проверяет условие (например, `count >= 1` за день в таймзоне пользователя) и
  делает upsert `HabitLog(habit_id, date, done=true, source=computed)`. В той же транзакции пишет в свой `outbox`
  событие `habit.completed`.
- `gateway` потребляет `food.entry.created` (а затем и `habit.completed`) → инвалидирует кэш `dashboard:{user_id}:*` в
  Redis.
- На Этапе 3 к этому же событию подключится `insight-service`.

**Computed-привычка:** привычка с `type=computed` закрывается автоматически по событию, а не вручную. В `habit-service`
при получении события не делается синхронный gRPC-вызов в `food-service` — сервис опирается на данные события и своё
состояние в `habit_db`, что снижает связность и повышает отказоустойчивость.

**Идемпотентность:** `consumer_inbox` с PK `(consumer_name, event_id)` + `UNIQUE(habit_id, date)` на `HabitLog`
гарантируют, что повторная доставка события не приведёт к дублям. Если условие не выполнено — состояние `done=true` не
сбрасывается.

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant GW as gateway
    participant FOOD as food-service
    participant FDB as food_db
    participant OB as outbox
    participant KFK as Kafka
    participant HAB as habit-service
    participant HDB as habit_db
    participant RDS as Redis

    C->>GW: POST /api/v1/food/entries {meal_type:"lunch", name, kcal}
    GW->>FOOD: gRPC CreateFoodEntry(user_id, entry)
    FOOD->>FOOD: validate
    FOOD->>FDB: BEGIN TX
    FOOD->>FDB: INSERT FoodEntry
    FOOD->>OB: INSERT outbox(food.entry.created) [same TX]
    FOOD->>FDB: COMMIT
    FOOD->>RDS: DEL food:recent:{user_id}
    FOOD-->>GW: FoodEntry {id}
    GW-->>C: 201

    Note over OB,KFK: async outbox relay
    OB->>KFK: publish food.entry.created {event_id, user_id, date, kcal, meal_type}

    par habit-service (computed)
        KFK->>HAB: consume food.entry.created
        HAB->>HDB: BEGIN TX
        HAB->>HDB: INSERT consumer_inbox(habit-service, event_id) ON CONFLICT DO NOTHING
        HAB->>HDB: find computed habits & check condition
        HAB->>HDB: UPSERT HabitLog(habit_id, date, done=true, source=computed)
        HAB->>OB: INSERT outbox(habit.completed) [same TX]
        HAB->>HDB: COMMIT
        Note over OB,KFK: async outbox relay
        OB->>KFK: publish habit.completed
    and gateway cache invalidation
        KFK->>GW: consume food.entry.created
        GW->>RDS: DEL dashboard:{user_id}:*
    end
```

**Ключевые моменты:** `habit-service` не ходит синхронно в `food-service` из консьюмера — оба сервиса остаются
автономными. Если `habit-service` временно недоступен, событие останется в Kafka и обработается после восстановления без
потери данных.
