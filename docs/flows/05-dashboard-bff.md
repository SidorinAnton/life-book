## Сборка дашборда (BFF, частичный отказ)

## Текстовое описание

**Пользователь открывает дашборд:** клиент шлёт `GET /api/v1/dashboard?tag=health&date=2025-01-15` с JWT. Gateway (
BFF) — это оркестратор.

**Шаги BFF:**

1. Валидирует JWT → `user_id`.
2. Проверяет Redis: ключ `dashboard:{user_id}:{tag}:{date}`. Если есть — возвращает сразу (hit). TTL 60 секунд.
3. Если промах — запускает `errgroup` с общим контекстом и таймаутом 500 мс. Параллельно вызывает 4 сервиса по gRPC:
    - `goal-service.GetActiveGoals(user_id, tag)` → виджет `goal_progress`.
    - `habit-service.GetWeekGrid(user_id, date)` → виджет `habit_grid` + streak.
    - `metric-service.GetSeries(user_id, metric_key="weight", window=7d)` → виджет `weight_chart`.
    - `food-service.GetDailyNutrition(user_id, date)` + `GetRecentFoods(user_id)` → виджеты `daily_kcal`
      и `recent_foods`.
4. Каждый вызов обёрнут в `errgroup`: если один упал — `errgroup` не отменяет остальные (
   используем `errgroup.WithContext` + `g.Go` с recover, собираем ошибки в `warnings[]`). Важно: не делаем `g.Wait()` с
   фатальной ошибкой — собираем частичный результат.
5. Мержит виджеты в один JSON: `{widgets: [{type, data, error?}], warnings: [{widget, error}]}`. Если все упали — 503.
   Если хотя бы один — 200 + warnings.
6. Кэширует результат в Redis на 60 секунд (только успешные виджеты; если были warnings — TTL 10 секунд, чтобы быстрее
   перезапросить).
7. Отвечает клиенту.

**Инвалидация кэша:** gateway подписан на `metric.logged`, `habit.completed`, `goal.updated`, `food.entry.created`. При
любом событии — `DEL dashboard:{user_id}:*` (все теги и даты для пользователя). Это грубая инвалидация, но простая; в
будущем можно инвалидировать точечно по `tag`.

**Частичный отказ:** ключевая идея BFF. Если `goal-service` лежит — пользователь всё равно видит привычки, график веса и
калории. В `warnings` пишем `{widget: "goal_progress", error: "goal-service unavailable"}`. Фронт показывает заглушку
для этого виджета.

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant GW as gateway (BFF)
    participant RDS as Redis
    participant GOAL as goal-service
    participant HAB as habit-service
    participant MET as metric-service
    participant FOOD as food-service

    C->>GW: GET /api/v1/dashboard?tag=health&date=2025-01-15 [JWT]
    GW->>GW: validate JWT → user_id
    GW->>RDS: GET dashboard:{user_id}:health:2025-01-15

    alt cache hit
        RDS-->>GW: cached JSON
        GW-->>C: 200 {widgets[]}
    else cache miss
        RDS-->>GW: nil
        GW->>GW: errgroup.WithContext(timeout=500ms)

        par goal-service
            GW->>GOAL: gRPC GetActiveGoals(user_id, tag=health)
            GOAL-->>GW: goals[] → widget goal_progress
        and habit-service
            GW->>HAB: gRPC GetWeekGrid(user_id, date)
            HAB-->>GW: grid + streak → widget habit_grid
        and metric-service
            GW->>MET: gRPC GetSeries(user_id, "weight", 7d)
            MET-->>GW: series → widget weight_chart
        and food-service
            GW->>FOOD: gRPC GetDailyNutrition(user_id, date)
            FOOD-->>GW: kcal → widget daily_kcal
            GW->>FOOD: gRPC GetRecentFoods(user_id)
            FOOD-->>GW: recent[] → widget recent_foods
        end

        Note over GW: collect results + warnings<br/>partial failure → 200 + warnings[]
        GW->>RDS: SET dashboard:{user_id}:health:2025-01-15 TTL 60s
        GW-->>C: 200 {widgets[], warnings[]}
    end

    Note over GW,RDS: инвалидация по событиям
    Note over GW: consume metric.logged / habit.completed /<br/>goal.updated / food.entry.created
    GW->>RDS: DEL dashboard:{user_id}:*
```

**Пример ответа с частичным отказом:**

```json
{
  "widgets": [
    {
      "type": "weight_chart",
      "data": {
        ...
      }
    },
    {
      "type": "habit_grid",
      "data": {
        ...
      }
    },
    {
      "type": "daily_kcal",
      "data": {
        ...
      }
    },
    {
      "type": "recent_foods",
      "data": {
        ...
      }
    }
  ],
  "warnings": [
    {
      "widget": "goal_progress",
      "error": "goal-service: deadline exceeded"
    }
  ]
}
```

**Почему так:** BFF не должен быть единой точкой отказа. Если один сервис лёг — остальные виджеты должны
работать. `errgroup` с таймаутом 500 мс гарантирует, что дашборд не будет висеть дольше. Кэш 60 секунд снижает нагрузку
на сервисы при частых перезагрузках страницы.
