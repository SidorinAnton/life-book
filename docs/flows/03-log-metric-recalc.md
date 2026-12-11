# Запись веса → пересчёт прогресса

## Текстовое описание

**Пользователь взвесился:** клиент
шлёт `POST /api/v1/metrics {metric_key: "weight", value: 108.2, date: "2025-01-15", unit: "kg"}`. Gateway →
metric-service.

**metric-service:**

1. Валидирует `metric_key` (есть в `metric_types`), `value` (положительное, в разумных пределах).
2. В одной транзакции: `INSERT MetricEntry`, `INSERT outbox(metric.logged)`.
3. Инвалидирует свой кэш `metric:series:{user_id}:weight:*`.
4. Отвечает 201.

**Асинхронно (Kafka):**

- `goal-service` потребляет `metric.logged`. Проверяет: есть ли активная цель с `metric_key=weight`? Если да —
  пересчитывает `Progress`: `current_value=108.2`, `progress_pct = (110-108.2)/(110-80) = 6%`, `trend_7d` (slope по
  последним 7 точкам), `status` (`on_track`/`behind`/`ahead`), `eta` (linear regression). Обновляет `goal_db` +
  кэш `goal:progress:{goal_id}`. Публикует `goal.updated`.
- `habit-service` потребляет `metric.logged`. Проверяет: есть ли computed-привычка
  с `computed_source={service:"metric", event:"metric.logged", condition:"metric_key=weight"}`? Если да —
  upsert `HabitLog(done=true, source=computed)` за сегодня. Публикует `habit.completed`.
- `gateway` потребляет `metric.logged` (и `goal.updated`, `habit.completed`) → инвалидирует `dashboard:{user_id}:*` в
  Redis.

**Идемпотентность:** каждый консьюмер проверяет `event_id` в таблице `consumer_inbox` (TTL 7 дней). Если уже обработан —
пропускает.

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant GW as gateway
    participant MET as metric-service
    participant MDB as metric_db
    participant OB as outbox
    participant KFK as Kafka
    participant GOAL as goal-service
    participant GDB as goal_db
    participant HAB as habit-service
    participant HDB as habit_db
    participant RDS as Redis

    C->>GW: POST /api/v1/metrics {metric_key:"weight", value:108.2, date}
    GW->>MET: gRPC LogMetric(user_id, entry)
    MET->>MET: validate metric_key, value
    MET->>MDB: BEGIN TX
    MET->>MDB: INSERT MetricEntry
    MET->>OB: INSERT outbox(metric.logged) [same TX]
    MET->>MDB: COMMIT
    MET->>RDS: DEL metric:series:{user}:weight:*
    MET-->>GW: MetricEntry {id}
    GW-->>C: 201

    Note over OB,KFK: outbox relay (async)
    OB->>KFK: publish metric.logged {event_id, metric_key, value, date}

    par goal-service
        KFK->>GOAL: consume metric.logged
        GOAL->>GOAL: check consumer_inbox(event_id)
        GOAL->>GDB: SELECT active goals WHERE metric_key='weight'
        GDB-->>GOAL: goal (start=110, target=80)
        GOAL->>GOAL: calc progress_pct, trend_7d, eta
        GOAL->>GDB: UPDATE Goal SET progress_pct=6%, status='on_track'
        GOAL->>RDS: SET goal:progress:{goal_id} TTL 5m
        GOAL->>OB: INSERT outbox(goal.updated)
    and habit-service
        KFK->>HAB: consume metric.logged
        HAB->>HAB: check computed habits with source=metric
        HAB->>HDB: UPSERT HabitLog(habit_id, date, done=true, source=computed)
        HAB->>OB: INSERT outbox(habit.completed)
    and gateway cache invalidation
        KFK->>GW: consume metric.logged
        GW->>RDS: DEL dashboard:{user_id}:*
    end

    Note over OB,KFK: goal.updated → notification (этап 3)
    OB->>KFK: publish goal.updated
    KFK->>GW: consume goal.updated → DEL dashboard cache
```

**Ключевые моменты:** запись веса — это одна транзакция в metric-service. Дальше всё асинхронно: goal-service и
habit-service обрабатывают независимо. Если goal-service упал — событие останется в Kafka (retention 7 дней), консьюмер
перечитает при рестарте. Идемпотентность по `event_id` защищает от дублей.
