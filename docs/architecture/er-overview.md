# Описание таблиц и связей (явных и неявных)

## Общая картина (без подробностей)

```mermaid
flowchart LR
    classDef svc fill:#f6f8ff,stroke:#8899cc,stroke-width:1px;
    classDef userTbl fill:#fff7e6,stroke:#cc9900,stroke-width:1px;
    classDef goalTbl fill:#e8f8e8,stroke:#339933,stroke-width:1px;
    classDef habitTbl fill:#e8f0ff,stroke:#3366cc,stroke-width:1px;
    classDef metricTbl fill:#f3e8ff,stroke:#7733cc,stroke-width:1px;
    classDef foodTbl fill:#ffe8e8,stroke:#cc3333,stroke-width:1px;
    classDef tagTbl fill:#fff0f5,stroke:#cc6699,stroke-width:1px;

    subgraph user_svc["user-service"]
        users["`**users**
| id | email |
|---|---|
| u1 | a@b.c |`"]:::userTbl
        profiles["`**profiles**
| user_id | height_cm | timezone |
|---|---|---|
| u1 | 180 | Europe/Moscow |`"]:::userTbl
        settings["`**settings**
| user_id | privacy |
|---|---|
| u1 | private |`"]:::userTbl
    end

    subgraph tag_svc["tag-service"]
        tags["`**tags**
| id | user_id | slug | name | is_system |
|---|---|---|---|---|
| t_health | u1 | health | Здоровье | true |
| t_fin | u1 | finance | Финансы | true |
| t_sport | u1 | sport | Спорт | false |`"]:::tagTbl
        entity_tags["`**entity_tags** (мост тег ↔ сущность)
| tag_id | entity_type | entity_id |
|---|---|---|
| t_health | goal | g1 |
| t_sport | goal | g1 |
| t_sport | goal | g2 |
| t_health | habit | h1 |
| t_sport | habit | h2 |
| t_health | habit | h3 |
| t_fin | goal | g3 |`"]:::tagTbl
    end

    subgraph goal_svc["goal-service"]
        goals["`**goals**
| id | user_id | title | metric_key | direction | start | target | unit | status | progress_pct | tag_ids |
|---|---|---|---|---|---|---|---|---|---|---|
| g1 | u1 | Похудеть на 30кг | weight | down | 110 | 80 | kg | active | 6% | [t_health,t_sport] |
| g2 | u1 | Отжиматься 45 раз | pushups_max | up | 5 | 45 | reps | active | 20% | [t_sport] |
| g3 | u1 | Освоить K8s | topics_done | up | 0 | 20 | topics | active | 15% | [t_fin] |`"]:::goalTbl
        milestones["`**milestones**
| goal_id | target | deadline | status |
|---|---|---|---|
| g1 | 105 | 2025-01-30 | in_progress |
| g1 | 100 | 2025-02-28 | pending |
| g2 | 15 | 2025-02-01 | pending |
| g3 | 5 | 2025-02-15 | in_progress |`"]:::goalTbl
        goal_links["`**goal_links** (что питает прогресс)
| goal_id | source_type | source_id | weight |
|---|---|---|---|
| g1 | metric | weight | 1.0 |
| g1 | habit | h1 | 0.3 |
| g2 | metric | pushups_max | 1.0 |
| g2 | habit | h2 | 0.5 |
| g3 | metric | topics_done | 1.0 |
| g3 | habit | h3 | 0.2 |`"]:::goalTbl
    end

    subgraph habit_svc["habit-service"]
        habits["`**habits**
| id | user_id | title | type | target | unit | goal_id | tag_ids |
|---|---|---|---|---|---|---|---|
| h1 | u1 | 8К шагов | quantitative | 8000 | steps | g1 | [t_health] |
| h2 | u1 | Отжимания 3р/нед | quantitative | 3 | times | g2 | [t_sport] |
| h3 | u1 | Записать еду | computed | 1 | bool | g1 | [t_health] |
| h4 | u1 | Учиться 30мин | quantitative | 30 | min | g3 | [t_fin] |`"]:::habitTbl
        habit_logs["`**habit_logs**
| habit_id | date | value | done | source |
|---|---|---|---|---|
| h1 | 2025-01-05 | 8500 | true | manual |
| h3 | 2025-01-05 | 1 | true | computed |`"]:::habitTbl
    end

    subgraph metric_svc["metric-service"]
        metric_types["`**metric_types**
| key | unit | aggregation | direction |
|---|---|---|---|
| weight | kg | last | down |
| pushups_max | reps | max | up |
| steps | steps | sum | up |
| topics_done | topics | sum | up |`"]:::metricTbl
        metric_entries["`**metric_entries**
| user_id | metric_key | value | unit | date |
|---|---|---|---|---|
| u1 | weight | 108.2 | kg | 2025-01-07 |
| u1 | weight | 107.5 | kg | 2025-01-14 |
| u1 | pushups_max | 12 | reps | 2025-01-10 |
| u1 | steps | 8500 | steps | 2025-01-05 |
| u1 | topics_done | 3 | topics | 2025-01-12 |`"]:::metricTbl
    end

    subgraph food_svc["food-service"]
        food_entries["`**food_entries**
| user_id | datetime | meal_type | name | kcal |
|---|---|---|---|---|
| u1 | 2025-01-05 13:00 | lunch | курица с рисом | 450 |`"]:::foodTbl
        daily_nutrition["`**daily_nutrition**
| user_id | date | total_kcal | target_kcal | remaining |
|---|---|---|---|---|
| u1 | 2025-01-05 | 1980 | 2200 | 220 |`"]:::foodTbl
    end

    %% ===== FK внутри сервисов =====
    users --> profiles
    users --> settings
    users --> tags
    tags --> entity_tags
    goals --> milestones
    goals --> goal_links
    habits --> habit_logs
    metric_types --> metric_entries
    food_entries --> daily_nutrition

    %% ===== "Мягкие" связи через user_id =====
    users -. "user_id" .-> goals
    users -. "user_id" .-> habits
    users -. "user_id" .-> metric_entries
    users -. "user_id" .-> food_entries

    %% ===== Теги: мост между сущностями =====
    entity_tags -. "entity_id=g1,g2,g3" .-> goals
    entity_tags -. "entity_id=h1..h4" .-> habits

    %% ===== Прогресс: события и ссылки =====
    metric_types -. "metric_key" .-> goals
    metric_entries -. "metric.logged → progress" .-> goals
    food_entries -. "food.entry.created → computed" .-> habits
    goal_links -. "habit_id" .-> habits
    goal_links -. "metric_key" .-> metric_types

    class user_svc,tag_svc,goal_svc,habit_svc,metric_svc,food_svc svc
```

## ER-диаграмма user-service

## ER-диаграмма tag-service

## ER-диаграмма goal-service

## ER-диаграмма habit-service

## ER-диаграмма metric-service

## ER-диаграмма food-service

## ER-диаграмма workout-service

## ER-диаграмма note-service

## ER-диаграмма education-service

## ER-диаграмма health-service

## ER-диаграмма finance-service

## ER-диаграмма file-service
