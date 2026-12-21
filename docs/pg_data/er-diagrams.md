# Описание таблиц и связей (явных и неявных)

> **Легенда:**
>
> - `||--||` — 1:1 (обязательная с обеих сторон)
> - `||--o{` — 1:N (обязательная с левой, опциональная с правой)
> - `}o..||` — N:1 (опциональная с левой, обязательная с правой) — используется для **внешних** связей между сервисами (логических, без FK)
> - `}o..o{` — N:M (через join-таблицу)
> - Внешние связи (между сервисами) — **пунктирные** (`..`), т.к. это не FK, а логические ссылки + события Kafka.

## ER-диаграмма user-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph UserService["user-service"]
        users ||--|| profiles : "user_id (FK, unique)"
        users ||--o{ refresh_tokens : "user_id (FK)"
        users ||--|| settings : "user_id (FK, unique)"
        users ||--o{ users : "blocked_by (self FK, nullable)"

        users {
            uuid id PK "u_1"
            string email UK "james@bond.mi6"
            string password_hash "$2a$10$..."
            bool email_verified "true"
            string status "active"
            string role "user"
            timestamptz blocked_at "NULL"
            string blocked_reason "NULL"
            uuid blocked_by FK "NULL"
            timestamptz last_login_at "2026-12-20 08:15"
            timestamptz last_seen_at "2026-12-20 08:15"
            timestamptz created_at "2026-11-01 10:00"
            timestamptz updated_at "2026-12-20 08:15"
        }
        refresh_tokens {
            uuid id PK "rt_1"
            uuid user_id FK "u_1"
            string token_hash UK "sha256:abc..."
            timestamptz expires_at "2027-01-20 08:15"
            timestamptz revoked_at "NULL"
            timestamptz created_at "2026-12-20 08:15"
        }
        profiles {
            uuid id PK "p_1"
            uuid user_id FK,UK "u_1"
            string display_name "James Bond"
            string avatar_url "NULL"
            date birth_date "1985-04-13"
            string sex "male"
            numeric height_cm "183.00"
            string timezone "Europe/Moscow"
            string locale "ru"
            int daily_kcal_target "2200"
            numeric ideal_weight_kg "82.00"
            string activity_level "moderate"
            timestamptz created_at "2026-11-01 10:00"
            timestamptz updated_at "2026-11-01 10:00"
        }
        settings {
            uuid id PK "s_1"
            uuid user_id FK,UK "u_1"
            bool notifications_enabled "true"
            jsonb notification_channels "{telegram:true,push:true,email:false}"
            string telegram_chat_id "123456789"
            bool dnd_enabled "true"
            smallint dnd_start_minutes "1380"
            smallint dnd_end_minutes "420"
            smallint ritual_morning_minutes "480"
            smallint ritual_evening_minutes "1260"
            smallint ritual_weekly_day "0"
            string units "metric"
            string privacy "private"
            timestamptz created_at "2026-11-01 10:00"
            timestamptz updated_at "2026-12-01 12:00"
        }
    end

    %% Внешние связи (логические, без FK)
    Goal }o..|| UserService : "user_id (логическая)"
    Habit }o..|| UserService : "user_id (логическая)"
    MetricEntry }o..|| UserService : "user_id (логическая)"
    FoodEntry }o..|| UserService : "user_id (логическая)"
    Tag }o..|| UserService : "user_id (логическая)"
    Note }o..|| UserService : "user_id (логическая)"
    Task }o..|| UserService : "user_id (логическая)"
    Transaction }o..|| UserService : "user_id (логическая)"
```

**Таблицы**:

1. **users** — учётная запись для аутентификации.
   - `id` — UUID, PK, `gen_random_uuid()`. Уникальный идентификатор пользователя.
   - `email` — TEXT, NOT NULL, UNIQUE. Логин для входа.
   - `password_hash` — TEXT, NOT NULL. Хеш пароля (bcrypt/argon2).
   - `email_verified` — BOOLEAN, NOT NULL, DEFAULT FALSE. Подтверждён ли email.
   - `status` — TEXT, NOT NULL, DEFAULT `'active'`. `active` / `blocked` / `deleted`.
   - `role` — TEXT, NOT NULL, DEFAULT `'user'`. `user` / `admin` / `support`.
   - `blocked_at` — TIMESTAMPTZ, NULL. Когда заблокирован (NULL — не заблокирован).
   - `blocked_reason` — TEXT, NULL. Причина блокировки.
   - `blocked_by` — UUID, NULL, FK → `users.id` (self FK). Кто заблокировал (админ).
   - `last_login_at` — TIMESTAMPTZ, NULL. Последний успешный логин.
   - `last_seen_at` — TIMESTAMPTZ, NULL. Последняя активность.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:1 с `profiles` (через `profiles.user_id`, unique); 1:1 с `settings` (через `settings.user_id`, unique); 1:N с `refresh_tokens` (у пользователя много токенов); self-FK `blocked_by` → `users.id` (кто заблокировал).

2. **refresh_tokens** — refresh-токены для обновления access-токена.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL, FK → `users.id` ON DELETE CASCADE.
   - `token_hash` — TEXT, NOT NULL, UNIQUE. Хеш refresh-токена (сам токен не храним).
   - `expires_at` — TIMESTAMPTZ, NOT NULL. Срок действия (обычно `created_at` + 30 дней).
   - `revoked_at` — TIMESTAMPTZ, NULL. Когда отозван (logout / ротация). NULL — активен.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `users` — у пользователя много refresh-токенов (устройства, сессии). При логине создаётся новый токен; при refresh — старый помечается `revoked_at` (ротация).

3. **profiles** — публичные и физические данные пользователя.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL, UNIQUE, FK → `users.id` ON DELETE CASCADE.
   - `display_name` — TEXT, NOT NULL, DEFAULT `''`. Отображаемое имя.
   - `avatar_url` — TEXT, NULL. Ссылка на аватар (или `file_id` в `file-service`, но в README — URL).
   - `birth_date` — DATE, NULL. Дата рождения.
   - `sex` — TEXT, NULL. `male` / `female` / `other`.
   - `height_cm` — NUMERIC(5,2), NULL. Рост в см.
   - `timezone` — TEXT, NOT NULL, DEFAULT `'Europe/Moscow'`. TZ для дат (важно для `habit_logs.date`, `metric_entries.date`).
   - `locale` — TEXT, NOT NULL, DEFAULT `'ru'`. Язык интерфейса.
   - `daily_kcal_target` — INT, NULL. Норма калорий (используется в `food-service` → `daily_nutrition.target_kcal`).
   - `ideal_weight_kg` — NUMERIC(5,2), NULL. Идеальный вес (для графика веса).
   - `activity_level` — TEXT, NULL. `sedentary` / `light` / `moderate` / `active` / `very_active`.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:1 с `users` (через `user_id`, unique). `daily_kcal_target` читается `food-service` (через BFF или gRPC) для `daily_nutrition`.

4. **settings** — настройки приложения.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL, UNIQUE, FK → `users.id` ON DELETE CASCADE.
   - `notifications_enabled` — BOOLEAN, NOT NULL, DEFAULT FALSE. Глобальный выключатель уведомлений.
   - `notification_channels` — JSONB, NOT NULL, DEFAULT `'{"telegram": false, "push": false, "email": false}'`. Какие каналы включены.
   - `telegram_chat_id` — TEXT, NULL. ID чата в Telegram для бота.
   - `dnd_enabled` — BOOLEAN, NOT NULL, DEFAULT FALSE. Do Not Disturb.
   - `dnd_start_minutes` — SMALLINT, NULL. Минуты от полуночи (1380 = 23:00).
   - `dnd_end_minutes` — SMALLINT, NULL. Минуты от полуночи (420 = 07:00).
   - `ritual_morning_minutes` — SMALLINT, NULL. Время утреннего ритуала (480 = 08:00).
   - `ritual_evening_minutes` — SMALLINT, NULL. Время вечернего ритуала (1260 = 21:00).
   - `ritual_weekly_day` — SMALLINT, NULL. День недели недельного ритуала (0=вс … 6=сб).
   - `units` — TEXT, NOT NULL, DEFAULT `'metric'`. `metric` / `imperial`.
   - `privacy` — TEXT, NOT NULL, DEFAULT `'private'`. `private` / `public` / `shared` (для MVP — `private`).
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:1 с `users` (через `user_id`, unique). Читается `notification-service` (через BFF/gRPC) для расписаний и каналов.

**Внешние связи**:

1. `users` → Kafka `user.registered` → `tag-service` (seed стартовых тегов сфер жизни для `user_id`).
2. `users` → Kafka `user.updated` → `gateway` (инвалидация кэша `user:profile:{user_id}`).
3. `users.role` → JWT claim `role` (кэш на 15 мин) → `gateway` middleware `RequireAdmin` / `RequireSupport`.
4. `users.status=blocked` → проверка в `user-service` при логине (403) и в `gateway` на защищённых эндпоинтах (403).
5. `profiles.daily_kcal_target` → `food-service` (через BFF/gRPC) → `daily_nutrition.target_kcal`.
6. `profiles.timezone` → `habit-service`, `metric-service`, `food-service` (через BFF/gRPC) — для определения «даты в TZ пользователя».
7. `settings.notification_channels` / `telegram_chat_id` / `dnd_*` / `ritual_*` → `notification-service` (через BFF/gRPC) — расписания и каналы доставки.
8. `users.id` → логические ссылки `user_id` во **всех** сервисах (`goals`, `habits`, `metric_entries`, `food_entries`, `tags`, `notes`, `tasks`, `transactions`, `workouts`, `health_observations`, `lab_results`, `learning_plans`, `files` и т.д.) — без FK, через события и `X-User-Id` в gRPC-метаданных.

---

## ER-диаграмма tag-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph TagService["tag-service"]
        tags ||--o{ tags : "parent_id (self FK, nullable)"
        tags ||--o{ entity_tags : "tag_id (FK)"

        tags {
            uuid id PK "t_weight"
            uuid user_id "u_1"
            string name "Похудение"
            string slug "weight-loss"
            string color "#ef5350"
            string icon "scale"
            uuid parent_id FK "t_health"
            bool is_system "false"
            int sort_order "10"
            timestamptz created_at "2026-11-02 09:00"
            timestamptz updated_at "2026-11-02 09:00"
        }
        entity_tags {
            uuid id PK "et_1"
            uuid user_id "u_1"
            uuid tag_id FK "t_weight"
            string entity_type "goal"
            uuid entity_id "G_id_1"
            timestamptz created_at "2026-11-02 09:20"
        }
    end

    %% Внешние связи (логические)
    User }o..|| TagService : "user_id (логическая)"
    Goal }o..o{ TagService : "entity_tags (entity_type=goal)"
    Habit }o..o{ TagService : "entity_tags (entity_type=habit)"
    Note }o..o{ TagService : "entity_tags (entity_type=note)"
    Task }o..o{ TagService : "entity_tags (entity_type=task)"
    HealthObservation }o..o{ TagService : "entity_tags (entity_type=health_observation)"
    Transaction }o..o{ TagService : "entity_tags (entity_type=transaction)"
    Workout }o..o{ TagService : "entity_tags (entity_type=workout)"
```

**Таблицы**:

1. **tags** — тег (сфера жизни или пользовательский подтег).
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец тега (логическая ссылка на `user-service.users.id`).
   - `name` — TEXT, NOT NULL. Человекочитаемое имя («Здоровье», «Похудение»).
   - `slug` — TEXT, NOT NULL. URL-safe идентификатор (`health`, `weight-loss`). UNIQUE вместе с `user_id`.
   - `color` — TEXT, NULL. HEX-цвет (`#ef5350`).
   - `icon` — TEXT, NULL. Имя иконки (`heart`, `scale`).
   - `parent_id` — UUID, NULL, FK → `tags.id` ON DELETE SET NULL. Иерархия (подтег внутри сферы).
   - `is_system` — BOOLEAN, NOT NULL, DEFAULT FALSE. `true` — стартовый тег сферы жизни (seed при `user.registered`), `false` — пользовательский.
   - `sort_order` — INT, NOT NULL, DEFAULT 0. Порядок отображения.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** self-FK `parent_id` → `tags.id` (иерархия); 1:N с `entity_tags` (у тега много привязок к сущностям). UNIQUE `(user_id, slug)`.

2. **entity_tags** — привязка тега к сущности (полиморфная).
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Денормализация для быстрых запросов и мультитенантности.
   - `tag_id` — UUID, NOT NULL, FK → `tags.id` ON DELETE CASCADE.
   - `entity_type` — TEXT, NOT NULL. Тип сущности: `goal`, `habit`, `note`, `task`, `health_observation`, `transaction`, `workout`, `learning_plan`, `metric_entry` (если нужно) и т.д.
   - `entity_id` — UUID, NOT NULL. ID сущности в сервисе-владельце.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `tags` (через `tag_id`); полиморфная N:1 к сущности (`entity_type` + `entity_id`) — без FK, т.к. сущности в других сервисах. UNIQUE `(tag_id, entity_type, entity_id)` — один тег на сущность один раз.

**Внешние связи**:

1. `user-service` → Kafka `user.registered` → `tag-service` (seed `is_system=true` тегов: Здоровье, Развитие, Финансы, Отношения, Быт, Творчество, Карьера).
2. `goal-service` → Kafka `goal.created` → `tag-service` (upsert `entity_tags` для `entity_type=goal`, `entity_id=goal_id`, `tag_id` из `goal.tag_ids`).
3. `habit-service` → Kafka `habit.created` → `tag-service` (upsert `entity_tags` для `entity_type=habit`).
4. `note-service` → Kafka `note.created` / `task.created` → `tag-service` (upsert `entity_tags` для `note` / `task`).
5. `health-service` → Kafka `health.observation.created` → `tag-service` (upsert `entity_tags` для `health_observation`).
6. `finance-service` → Kafka `finance.transaction.created` → `tag-service` (upsert `entity_tags` для `transaction`).
7. `workout-service` → Kafka `workout.completed` → `tag-service` (upsert `entity_tags` для `workout`).
8. `tag-service` → Kafka `tag.created` / `tag.deleted` → все сервисы (чистка денормализованных `tag_ids jsonb` в `goals`, `habits`, `notes`, `tasks`, `health_observations`, `transactions`).
9. `tag-service` → gRPC `ValidateTags(user_id, tag_ids)` → `goal-service`, `habit-service`, `note-service` (валидация при создании/обновлении сущности — синхронно, с таймаутом).
10. `tag-service` → gRPC `GetTags(user_id, entity_type, entity_id)` → `gateway` (BFF) — для отображения тегов на дашборде.

---

## ER-диаграмма goal-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph GoalService["goal-service"]
        goals ||--o{ milestones : "goal_id (FK)"
        goals ||--o{ goal_links : "goal_id (FK)"

        goals {
            uuid id PK "G_id_1"
            uuid user_id "u_1"
            string title "Похудеть на 30 кг"
            string description "С 130 до 100 кг"
            jsonb tag_ids "[t_weight,t_health]"
            uuid metric_type_id FK "mt_weight"
            string metric_key "weight"
            string direction "down"
            numeric start_value "130.0"
            numeric target_value "100.0"
            string unit "kg"
            date deadline "2027-06-01"
            string status "active"
            numeric progress_pct "19.3"
            timestamptz created_at "2026-11-02 09:20"
            timestamptz updated_at "2026-12-15 08:00"
        }
        milestones {
            uuid id PK "M_id_1"
            uuid goal_id FK "G_id_1"
            int order "1"
            string title "Похудеть до 125 кг"
            numeric target_value "125.0"
            date deadline "2026-12-02"
            string status "achieved"
            bool auto_close "true"
            date original_deadline "2026-12-02"
            int extended_count "0"
            timestamptz achieved_at "2026-12-01 08:00"
        }
        goal_links {
            uuid id PK "GL_id_1"
            uuid goal_id FK "G_id_1"
            string source_type "metric"
            string source_id "weight"
            numeric weight "1.0"
        }
    end

    %% Внешние связи (логические)
    User }o..|| GoalService : "user_id (логическая)"
    MetricType }o..|| GoalService : "metric_type_id (логическая)"
    MetricEntry }o..|| GoalService : "metric_key (логическая)"
    Habit }o..|| GoalService : "source_id (логическая, source_type=habit)"
    Tag }o..o{ GoalService : "tag_ids (через entity_tags)"
```

**Таблицы**:

1. **goals** — измеримая долгосрочная цель.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец (логическая ссылка на `user-service`).
   - `title` — TEXT, NOT NULL. Название («Похудеть на 30 кг»).
   - `description` — TEXT, NULL. Описание.
   - `tag_ids` — JSONB, NOT NULL, DEFAULT `'[]'`. Денормализованный массив UUID тегов (источник правды — `entity_tags` в `tag-service`).
   - `metric_type_id` — UUID, NULL. Логическая ссылка на `metric-service.metric_types.id`. NULL — если цель по привычке, а не по метрике.
   - `metric_key` — TEXT, NULL. Денормализованный ключ метрики (`weight`, `pushups_max`, `topics_done`, `savings`). NULL — если цель по привычке.
   - `direction` — TEXT, NOT NULL. `down` / `up` / `maintain`.
   - `start_value` — NUMERIC, NULL. Стартовое значение метрики.
   - `target_value` — NUMERIC, NULL. Целевое значение.
   - `unit` — TEXT, NULL. Единица (`kg`, `reps`, `count`, `rub`).
   - `deadline` — DATE, NULL. Дедлайн цели.
   - `status` — TEXT, NOT NULL, DEFAULT `'active'`. `active` / `achieved` / `overdue` / `archived` / `paused`.
   - `progress_pct` — NUMERIC(5,2), NOT NULL, DEFAULT 0. Кэш прогресса (0–100). Пересчитывается по `metric.logged` / `habit.completed`.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `milestones` (этапы цели); 1:N с `goal_links` (источники прогресса). Логические: `user_id` → `users.id`, `metric_type_id` → `metric_types.id`, `metric_key` → `metric_entries.metric_key` (для чтения последнего значения).

2. **milestones** — этап цели (контрольная точка).
   - `id` — UUID, PK.
   - `goal_id` — UUID, NOT NULL, FK → `goals.id` ON DELETE CASCADE.
   - `order` — INT, NOT NULL. Порядок этапа внутри цели (1-based). По нему определяется, какой этап `in_progress`, а какие `pending`.
   - `title` — TEXT, NOT NULL. Название («Похудеть до 125 кг»).
   - `target_value` — NUMERIC, NOT NULL. **Абсолютное** значение метрики (не дельта), сравнивается с `current_value` напрямую.
   - `deadline` — DATE, NOT NULL. Дедлайн этапа.
   - `status` — TEXT, NOT NULL, DEFAULT `'pending'`. `pending` / `in_progress` / `achieved` / `overdue` / `extended`.
   - `auto_close` — BOOLEAN, NOT NULL, DEFAULT TRUE. Закрывать этап автоматически при достижении `target_value`.
   - `original_deadline` — DATE, NOT NULL. Исходный дедлайн (для аудита продлений).
   - `extended_count` — INT, NOT NULL, DEFAULT 0. Сколько раз продлевали.
   - `achieved_at` — TIMESTAMPTZ, NULL. Когда достигнут.
   - **Связи:** N:1 с `goals` (через `goal_id`). Правило достижения: для `direction=down` — `current <= target`; для `up` — `current >= target`; для `maintain` — `abs(current - target) <= tolerance`. Этапы проверяются в порядке `order`; первый не-достигнутый — `in_progress`, остальные — `pending`; если `now > deadline` и не достигнут — `overdue`.

3. **goal_links** — связь цели с источниками прогресса (привычка/метрика).
   - `id` — UUID, PK.
   - `goal_id` — UUID, NOT NULL, FK → `goals.id` ON DELETE CASCADE.
   - `source_type` — TEXT, NOT NULL. `metric` / `habit`.
   - `source_id` — TEXT, NOT NULL. Для `source_type=metric` — `metric_key` (строка, `weight`); для `source_type=habit` — `habit_id` (UUID как строка).
   - `weight` — NUMERIC, NOT NULL, DEFAULT 1.0. Вклад источника в прогресс (сумма весов по цели = 1.0, если источников несколько; если один — 1.0).
   - **Связи:** N:1 с `goals` (через `goal_id`). Логические: `source_id` → `metric_entries.metric_key` (для `metric`) или `habit-service.habits.id` (для `habit`). `auto_close_milestone` убран — переехал в `milestones.auto_close`.

**Внешние связи**:

1. `goal-service` → gRPC `tag-service.ValidateTags` → валидация `tag_ids` при создании/обновлении цели.
2. `goal-service` → Kafka `goal.created` → `tag-service` (upsert `entity_tags`), `notification-service` (опционально).
3. `goal-service` → Kafka `goal.updated` → `gateway` (инвалидация кэша дашборда), `notification-service`.
4. `goal-service` → Kafka `goal.achieved` → `notification-service` (поздравление).
5. `goal-service` → Kafka `milestone.overdue` → `notification-service` (пуш «Этап не достигнут»).
6. `goal-service` → Kafka `milestone.achieved` → `notification-service`, `insight-service`, `gateway`.
7. `goal-service` → Kafka `milestone.extended` → `notification-service`, `gateway`.
8. `metric-service` → Kafka `metric.logged` → `goal-service` (пересчёт `progress_pct`, проверка этапов).
9. `habit-service` → Kafka `habit.completed` → `goal-service` (пересчёт `progress_pct` по `goal_links` с `source_type=habit`).
10. `goal-service` → gRPC `metric-service.GetLatest(metric_key)` → чтение последнего значения метрики (если нужно синхронно, например при создании цели).
11. `goal-service` → gRPC `habit-service.GetHabit(habit_id)` → проверка существования привычки при создании `goal_link` (или асинхронно через `habit.created`).
12. `goal-service` → cron (ежедневно) → проверка `milestones` на `overdue` → публикация `milestone.overdue`.
13. `goal-service` → outbox → Kafka (все события выше) — через `shared/outbox`.
14. `goal-service` → inbox (`processed_event_ids`) → идемпотентность консьюмеров `metric.logged`, `habit.completed` (TTL 7 дней).

---

## ER-диаграмма habit-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph HabitService["habit-service"]
        habits ||--o{ habit_logs : "habit_id (FK)"
        habits ||--|| habit_streaks : "habit_id (FK, unique)"

        habits {
            uuid id PK "H_id_steps"
            uuid user_id "u_1"
            string title "8 000 шагов"
            string description "Ежедневно"
            jsonb tag_ids "[t_health]"
            string type "quantitative"
            numeric target_value "8000"
            string unit "steps"
            string frequency "daily"
            jsonb frequency_config "NULL"
            jsonb computed_source "NULL"
            uuid goal_id "G_id_1"
            date start_date "2026-11-02"
            date end_date "NULL"
            string status "active"
            timestamptz created_at "2026-11-02 09:25"
        }
        habit_logs {
            uuid id PK "HL_id_1"
            uuid habit_id FK "H_id_steps"
            uuid user_id "u_1"
            date date "2026-12-19"
            numeric value "8500"
            bool done "true"
            string source "manual"
            string note "NULL"
            timestamptz created_at "2026-12-19 21:00"
            timestamptz updated_at "2026-12-19 21:00"
        }
        habit_streaks {
            uuid habit_id PK,FK "H_id_steps"
            int current_streak "12"
            int longest_streak "21"
            date last_done_date "2026-12-19"
            timestamptz updated_at "2026-12-19 21:00"
        }
    end

    %% Внешние связи (логические)
    User }o..|| HabitService : "user_id (логическая)"
    Goal }o..|| HabitService : "goal_id (логическая, nullable)"
    Tag }o..o{ HabitService : "tag_ids (через entity_tags)"
    MetricEntry }o..|| HabitService : "computed_source (metric.logged)"
    FoodEntry }o..|| HabitService : "computed_source (food.entry.created)"
```

**Таблицы**:

1. **habits** — регулярное действие.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец (логическая ссылка на `user-service`).
   - `title` — TEXT, NOT NULL. Название («8 000 шагов», «Играть на гитаре»).
   - `description` — TEXT, NULL. Описание.
   - `tag_ids` — JSONB, NOT NULL, DEFAULT `'[]'`. Денормализованный массив UUID тегов.
   - `type` — TEXT, NOT NULL. `binary` (да/нет) / `quantitative` (число ≥ target) / `computed` (авто по событию).
   - `target_value` — NUMERIC, NULL. Цель для `quantitative` (8000 шагов, 20 страниц).
   - `unit` — TEXT, NULL. Единица (`steps`, `pages`, `min`).
   - `frequency` — TEXT, NOT NULL. `daily` / `weekly` / `custom`.
   - `frequency_config` — JSONB, NULL. Для `weekly` — `{"times_per_week": 3}`; для `custom` — `{"days": [1,3,5]}`.
   - `computed_source` — JSONB, NULL. Только для `type=computed`: `{"service":"food","event":"food.entry.created","condition":"count(food_entry) >= 1 per day"}`.
   - `goal_id` — UUID, NULL. Логическая ссылка на `goal-service.goals.id` (если привычка привязана к цели).
   - `start_date` — DATE, NOT NULL. С какой даты действует.
   - `end_date` — DATE, NULL. По какую дату (NULL — бессрочно).
   - `status` — TEXT, NOT NULL, DEFAULT `'active'`. `active` / `archived`.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `habit_logs` (отметки); 1:1 с `habit_streaks` (кэш streak). Логические: `user_id` → `users.id`, `goal_id` → `goals.id`, `tag_ids` → `entity_tags`.

2. **habit_logs** — отметка выполнения привычки за день.
   - `id` — UUID, PK.
   - `habit_id` — UUID, NOT NULL, FK → `habits.id` ON DELETE CASCADE.
   - `user_id` — UUID, NOT NULL. Денормализация для быстрых запросов.
   - `date` — DATE, NOT NULL. Дата в TZ пользователя.
   - `value` — NUMERIC, NULL. Значение для `quantitative` (8500 шагов).
   - `done` — BOOLEAN, NOT NULL, DEFAULT FALSE. Выполнено ли (для `binary`/`computed`; для `quantitative` — `value >= target_value`).
   - `source` — TEXT, NOT NULL, DEFAULT `'manual'`. `manual` / `computed` / `imported`.
   - `note` — TEXT, NULL. Комментарий.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `habits` (через `habit_id`). UNIQUE `(habit_id, date)` — одна отметка на привычку в день. Для `weekly`-привычек `date` — день отметки; streak считается по неделям.

3. **habit_streaks** — кэш streak'а (materialized).
   - `habit_id` — UUID, PK, FK → `habits.id` ON DELETE CASCADE.
   - `current_streak` — INT, NOT NULL, DEFAULT 0. Текущая серия (дни для `daily`, недели для `weekly`).
   - `longest_streak` — INT, NOT NULL, DEFAULT 0. Максимальная серия за всё время.
   - `last_done_date` — DATE, NULL. Дата последнего выполнения.
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:1 с `habits` (через `habit_id`). Пересчитывается при записи/редактировании `habit_log`.

**Внешние связи**:

1. `habit-service` → gRPC `tag-service.ValidateTags` → валидация `tag_ids` при создании/обновлении привычки.
2. `habit-service` → Kafka `habit.created` → `goal-service` (связь `goal_links`), `tag-service` (upsert `entity_tags`).
3. `habit-service` → Kafka `habit.completed` → `goal-service` (пересчёт прогресса), `gateway` (инвалидация кэша).
4. `food-service` → Kafka `food.entry.created` / `food.entry.deleted` → `habit-service` (computed-привычка «записать еду»).
5. `metric-service` → Kafka `metric.logged` → `habit-service` (computed-привычка «взвеситься», «8 000 шагов»).
6. `habit-service` → outbox → Kafka (все события выше).
7. `habit-service` → inbox (`processed_event_ids`) → идемпотентность консьюмеров `food.entry.created`, `metric.logged` (TTL 7 дней).
8. `habit-service` → Redis `habit:streak:{habit_id}` (TTL 1h) → быстрый доступ к streak на дашборде; инвалидация при записи `habit_log`.
9. `habit-service` → Redis `habit:week:{user_id}:{week}` (TTL 1h) → сетка выполнения за неделю; инвалидация при записи привычки/лога.
10. `habit-service` → gRPC `GetHabits(user_id)` / `GetHabitLogs(habit_id, from, to)` → `gateway` (BFF) — для дашборда.
11. `habit-service` → gRPC `GetHabit(habit_id)` → `goal-service` — проверка существования привычки при создании `goal_link` (или асинхронно через `habit.created`).

---

## ER-диаграмма metric-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph MetricService["metric-service"]
        metric_types ||--o{ metric_entries : "metric_type_id (FK)"

        metric_types {
            uuid id PK "mt_weight"
            string key UK "weight"
            string name "Вес"
            string unit "kg"
            string value_type "number"
            string aggregation "last"
            string direction "down"
            numeric normal_min "NULL"
            numeric normal_max "NULL"
            bool is_system "true"
            string source "manual"
            string derived_from "NULL"
            string derivation "NULL"
        }
        metric_entries {
            uuid id PK "ME_id_4"
            uuid user_id "u_1"
            uuid metric_type_id FK "mt_weight"
            string metric_key "weight"
            numeric value "124.2"
            string unit "kg"
            date date "2026-12-15"
            jsonb meta "{time:08:00}"
            string source "manual"
            string note "NULL"
            timestamptz created_at "2026-12-15 08:05"
            timestamptz updated_at "2026-12-15 08:05"
        }
    end

    %% Внешние связи (логические)
    User }o..|| MetricService : "user_id (логическая)"
    Goal }o..|| MetricService : "metric_key (логическая)"
    Habit }o..|| MetricService : "computed_source (metric.logged)"
    EducationService }o..|| MetricService : "derived topics_done (education.topic.completed)"
    FinanceService }o..|| MetricService : "derived savings (finance.transaction.created)"
```

**Таблицы**:

1. **metric_types** — справочник типов метрик (системные + пользовательские + derived).
   - `id` — UUID, PK.
   - `key` — TEXT, NOT NULL, UNIQUE. Бизнес-ключ (`weight`, `steps`, `topics_done`, `savings`).
   - `name` — TEXT, NOT NULL. Человекочитаемое имя («Вес», «Шаги»).
   - `unit` — TEXT, NOT NULL. Единица (`kg`, `steps`, `count`, `rub`).
   - `value_type` — TEXT, NOT NULL. `number` / `integer` / `json`.
   - `aggregation` — TEXT, NOT NULL. `last` / `sum` / `avg` / `min` / `max` — как сворачивать за окно.
   - `direction` — TEXT, NOT NULL. `down` / `up` / `neutral` — «куда хорошо» (вес — вниз, отжимания — вверх, настроение — нейтрально).
   - `normal_min` — NUMERIC, NULL. Нижняя граница нормы (для давления, глюкозы).
   - `normal_max` — NUMERIC, NULL. Верхняя граница нормы.
   - `is_system` — BOOLEAN, NOT NULL, DEFAULT FALSE. `true` — системный тип (seed), `false` — пользовательский.
   - `source` — TEXT, NOT NULL, DEFAULT `'manual'`. `manual` (вводит пользователь) / `computed` (считается из событий) / `derived` (проекция из другого сервиса).
   - `derived_from` — TEXT, NULL. Имя сервиса-владельца для `source=derived` (`education-service`, `finance-service`).
   - `derivation` — TEXT, NULL. Описание формулы для `source=derived` (`count(topics where status='done')`).
   - **Связи:** 1:N с `metric_entries` (через `metric_type_id`). UNIQUE `key`. Пользователь может добавить свой тип (`is_system=false`), но не может переопределить системный.

2. **metric_entries** — запись значения метрики.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец (логическая ссылка на `user-service`).
   - `metric_type_id` — UUID, NOT NULL, FK → `metric_types.id`.
   - `metric_key` — TEXT, NOT NULL. Денормализованный ключ (для быстрых запросов и читаемости; синхронизируется приложением).
   - `value` — NUMERIC, NOT NULL. Значение.
   - `unit` — TEXT, NOT NULL. Единица (денормализация из `metric_types.unit`).
   - `date` — DATE, NOT NULL. Дата в TZ пользователя (для `steps`/`sleep_hours` — только дата; для `weight` — дата + время в `meta`).
   - `meta` — JSONB, NULL. Доп. данные: `{"time":"08:00"}`, `{"bedtime":"23:30","wake":"07:00"}`, `{"systolic":120,"diastolic":80}`.
   - `source` — TEXT, NOT NULL, DEFAULT `'manual'`. `manual` / `device` / `imported` / `computed`.
   - `note` — TEXT, NULL. Комментарий.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `metric_types` (через `metric_type_id`). Логические: `user_id` → `users.id`, `metric_key` → `goals.metric_key` / `goal_links.source_id`. Партиционирование по `user_id` (Later).

**Внешние связи**:

1. `metric-service` → Kafka `metric.logged` → `goal-service` (пересчёт прогресса), `habit-service` (computed-привычки), `gateway` (инвалидация кэша дашборда).
2. `education-service` → Kafka `education.topic.completed` → `metric-service` (derived `topics_done`: пересчёт `count(topics where status='done')` → upsert `MetricEntry` с `source=computed`).
3. `finance-service` → Kafka `finance.transaction.created` → `metric-service` (derived `savings`: пересчёт `sum(accounts.balance where type='savings')` → upsert `MetricEntry` с `source=computed`).
4. `metric-service` → outbox → Kafka (все события выше).
5. `metric-service` → inbox (`processed_event_ids`) → идемпотентность консьюмеров `education.topic.completed`, `finance.transaction.created` (TTL 7 дней).
6. `metric-service` → Redis `metric:series:{user_id}:{metric_key}:{window}` (TTL 5m) → агрегации для графиков (7-дневное скользящее среднее, min/max/avg); инвалидация при добавлении `metric_entry`.
7. `metric-service` → gRPC `GetLatest(metric_key)` → `goal-service` (синхронное чтение последнего значения, если нужно).
8. `metric-service` → gRPC `GetSeries(user_id, metric_key, from, to)` → `gateway` (BFF) — для графиков на дашборде.
9. `metric-service` → gRPC `GetMetricTypes()` → `gateway` (BFF) — справочник для UI.

---

## ER-диаграмма food-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph FoodService["food-service"]
        products ||--o{ recipe_ingredients : "product_id (FK)"
        recipes ||--o{ recipe_ingredients : "recipe_id (FK)"
        products ||--o{ food_entries : "product_id (FK, nullable)"
        recipes ||--o{ food_entries : "recipe_id (FK, nullable)"
        rations ||--o{ food_entries : "ration_id (FK, nullable)"

        products {
            uuid id PK "P_id_chicken"
            uuid user_id "NULL"
            string name "Куриная грудка"
            string brand "NULL"
            numeric kcal_per_100g "165"
            numeric protein_per_100g "31.0"
            numeric fat_per_100g "3.6"
            numeric carbs_per_100g "0"
            numeric fiber_per_100g "0"
            string default_unit "g"
            numeric unit_weight_g "NULL"
            string barcode "NULL"
            bool is_system "true"
            timestamptz created_at "2026-10-01 00:00"
        }
        recipes {
            uuid id PK "R_id_2"
            uuid user_id "u_1"
            string title "Курица с рисом"
            string description "Обед"
            jsonb steps "['Отварить рис','Обжарить курицу']"
            int servings "1"
            numeric kcal_per_serving "520"
            numeric protein_per_serving "45"
            numeric fat_per_serving "12"
            numeric carbs_per_serving "60"
            int cook_time_min "30"
            jsonb tags "[t_health]"
            string image_url "NULL"
            timestamptz created_at "2026-11-05 08:10"
        }
        recipe_ingredients {
            uuid recipe_id PK,FK "R_id_2"
            uuid product_id PK,FK "P_id_chicken"
            numeric amount_g "150"
            string note "NULL"
        }
        rations {
            uuid id PK "Rat_id_1"
            uuid user_id "u_1"
            date date "2026-12-20"
            string meal_type "breakfast"
            jsonb items "[{type:recipe,id:R_id_1,servings:1}]"
            numeric planned_kcal "320"
            numeric planned_protein "10"
            numeric planned_fat "6"
            numeric planned_carbs "55"
            string status "planned"
            timestamptz created_at "2026-12-20 07:00"
        }
        food_entries {
            uuid id PK "FE_id_3"
            uuid user_id "u_1"
            timestamptz datetime "2026-12-19 19:30"
            string meal_type "dinner"
            string name "Фастфуд"
            uuid product_id FK "P_id_fastfood"
            uuid recipe_id FK "NULL"
            numeric amount_g "300"
            numeric kcal "840"
            numeric protein "24"
            numeric fat "42"
            numeric carbs "90"
            string note "Срыв"
            uuid ration_id FK "NULL"
            timestamptz created_at "2026-12-19 19:35"
            timestamptz updated_at "2026-12-19 19:35"
        }
    end

    %% Внешние связи (логические)
    User }o..|| FoodService : "user_id (логическая)"
    Tag }o..o{ FoodService : "tags (recipes.tags, через entity_tags)"
    Profile }o..|| FoodService : "daily_kcal_target (через BFF/gRPC)"
```

**Таблицы**:

1. **products** — справочник продуктов (системные + пользовательские).
   - `id` — UUID, PK.
   - `user_id` — UUID, NULL. `NULL` — системный продукт (общий); иначе — владелец.
   - `name` — TEXT, NOT NULL. Название («Куриная грудка»).
   - `brand` — TEXT, NULL. Бренд.
   - `kcal_per_100g` — NUMERIC, NOT NULL. Калорийность на 100 г.
   - `protein_per_100g` — NUMERIC, NOT NULL. Белки на 100 г.
   - `fat_per_100g` — NUMERIC, NOT NULL. Жиры на 100 г.
   - `carbs_per_100g` — NUMERIC, NOT NULL. Углеводы на 100 г.
   - `fiber_per_100g` — NUMERIC, NULL. Клетчатка на 100 г.
   - `default_unit` — TEXT, NOT NULL. `g` / `ml` / `piece`.
   - `unit_weight_g` — NUMERIC, NULL. Вес одной штуки (для `piece`).
   - `barcode` — TEXT, NULL. Штрихкод.
   - `is_system` — BOOLEAN, NOT NULL, DEFAULT FALSE. `true` — общий продукт (`user_id=NULL`).
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `recipe_ingredients` (продукт в рецептах); 1:N с `food_entries` (факт приёма). Логические: `user_id` → `users.id`.

2. **recipes** — рецепт.
   - `id` — UUID, PK.
   - `user_id` — UUID, NULL. `NULL` — системный рецепт; иначе — владелец.
   - `title` — TEXT, NOT NULL. Название.
   - `description` — TEXT, NULL. Описание.
   - `steps` — JSONB, NOT NULL. Шаги приготовления (массив строк или markdown).
   - `servings` — INT, NOT NULL. Количество порций.
   - `kcal_per_serving` — NUMERIC, NOT NULL. КБЖУ на порцию.
   - `protein_per_serving` — NUMERIC, NOT NULL.
   - `fat_per_serving` — NUMERIC, NOT NULL.
   - `carbs_per_serving` — NUMERIC, NOT NULL.
   - `cook_time_min` — INT, NULL. Время готовки.
   - `tags` — JSONB, NOT NULL, DEFAULT `'[]'`. Денормализованный массив тегов (через `entity_tags`).
   - `image_url` — TEXT, NULL. Ссылка на фото (или `file_id`).
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `recipe_ingredients` (ингредиенты); 1:N с `food_entries` (факт приёма по рецепту). Логические: `user_id` → `users.id`, `tags` → `entity_tags`.

3. **recipe_ingredients** — ингредиент рецепта (join-таблица).
   - `recipe_id` — UUID, PK, FK → `recipes.id` ON DELETE CASCADE.
   - `product_id` — UUID, PK, FK → `products.id` ON DELETE RESTRICT.
   - `amount_g` — NUMERIC, NOT NULL. Количество в граммах.
   - `note` — TEXT, NULL. Комментарий.
   - **Связи:** N:1 с `recipes`; N:1 с `products`. Составной PK `(recipe_id, product_id)` — один продукт в рецепте один раз (вариант 1, зафиксирован). Если позже понадобится повтор продукта — вернёмся к `id` + `UNIQUE (recipe_id, product_id, note)`.

4. **rations** — рацион/план питания на день.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `date` — DATE, NOT NULL. Дата рациона.
   - `meal_type` — TEXT, NOT NULL. `breakfast` / `lunch` / `dinner` / `snack`.
   - `items` — JSONB, NOT NULL. Массив `{type: "product"|"recipe", id, amount_g|servings}`.
   - `planned_kcal` — NUMERIC, NOT NULL. Плановые калории.
   - `planned_protein` — NUMERIC, NOT NULL.
   - `planned_fat` — NUMERIC, NOT NULL.
   - `planned_carbs` — NUMERIC, NOT NULL.
   - `status` — TEXT, NOT NULL, DEFAULT `'planned'`. `planned` / `done` / `skipped`.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `food_entries` (факт по плану, nullable). Логические: `user_id` → `users.id`; `items` → `products.id` / `recipes.id` (внутри jsonb).

5. **food_entries** — факт приёма пищи (дневник).
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `datetime` — TIMESTAMPTZ, NOT NULL. Когда съедено.
   - `meal_type` — TEXT, NOT NULL. `breakfast` / `lunch` / `dinner` / `snack`.
   - `name` — TEXT, NULL. Текст, если без `product_id`/`recipe_id`.
   - `product_id` — UUID, NULL, FK → `products.id` ON DELETE SET NULL.
   - `recipe_id` — UUID, NULL, FK → `recipes.id` ON DELETE SET NULL.
   - `amount_g` — NUMERIC, NULL. Количество в граммах.
   - `kcal` — NUMERIC, NOT NULL. Денормализация на момент записи.
   - `protein` — NUMERIC, NOT NULL.
   - `fat` — NUMERIC, NOT NULL.
   - `carbs` — NUMERIC, NOT NULL.
   - `note` — TEXT, NULL. Комментарий.
   - `ration_id` — UUID, NULL, FK → `rations.id` ON DELETE SET NULL. Если запись «по плану».
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `products` (nullable); N:1 с `recipes` (nullable); N:1 с `rations` (nullable). Логические: `user_id` → `users.id`. `product_id` и `recipe_id` — взаимоисключающие (или `name` вручную).

**Внешние связи**:

1. `food-service` → Kafka `food.entry.created` → `habit-service` (computed-привычка «записать еду»), `goal-service` (если привязано), `gateway` (инвалидация кэша).
2. `food-service` → Kafka `food.entry.deleted` → `habit-service`, `gateway`.
3. `food-service` → outbox → Kafka (все события выше).
4. `food-service` → inbox (`processed_event_ids`) → идемпотентность (если есть консьюмеры).
5. `food-service` → Redis `food:recent:{user_id}` (TTL 1h) → «недавние блюда» для быстрого ввода; инвалидация при добавлении `food_entry`.
6. `food-service` → gRPC `GetDailyNutrition(user_id, date)` → `gateway` (BFF) — виджет «дневной баланс калорий».
7. `food-service` → gRPC `GetRecentFoods(user_id)` → `gateway` (BFF) — «недавние блюда».
8. `food-service` → gRPC `user-service.GetProfile(user_id)` (или через BFF) → `daily_kcal_target` для `daily_nutrition.target_kcal`.
9. `food-service` → gRPC `tag-service.ValidateTags` → валидация `tags` при создании/обновлении рецепта (если теги через `entity_tags`).
10. `food-service` → Kafka `recipe.created` → `tag-service` (upsert `entity_tags` для `entity_type=recipe`, если теги есть).

---

## ER-диаграмма workout-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph WorkoutService["workout-service"]
        exercises ||--o{ workout_exercises : "exercise_id (FK)"
        workouts ||--o{ workout_exercises : "workout_id (FK)"
        workout_exercises ||--o{ sets : "workout_exercise_id (FK)"

        exercises {
            uuid id PK "E_id_pushup"
            uuid user_id "NULL"
            string name "Отжимания"
            string muscle_group "chest"
            string type "bodyweight"
            bool is_system "true"
        }
        workouts {
            uuid id PK "W_id_1"
            uuid user_id "u_1"
            date date "2026-12-18"
            string type "strength"
            string title "Грудь + трицепс"
            int duration_min "50"
            string note "NULL"
            timestamptz created_at "2026-12-18 19:00"
        }
        workout_exercises {
            uuid id PK "WE_id_2"
            uuid workout_id FK "W_id_1"
            uuid exercise_id FK "E_id_bench"
            int order "2"
            string note "NULL"
        }
        sets {
            uuid id PK "Set_id_4"
            uuid workout_exercise_id FK "WE_id_2"
            int set_number "2"
            int reps "8"
            numeric weight_kg "65.0"
            int duration_sec "NULL"
            int rpe "9"
            string note "NULL"
        }
        activities {
            uuid id PK "A_id_1"
            uuid user_id "u_1"
            date date "2026-12-20"
            string type "cardio_elliptical"
            numeric value "30"
            numeric distance_km "NULL"
            int duration_min "30"
            string note "NULL"
            timestamptz created_at "2026-12-20 08:30"
        }
    end

    %% Внешние связи (логические)
    User }o..|| WorkoutService : "user_id (логическая)"
    MetricEntry }o..|| WorkoutService : "pushups_max / steps (логическая)"
    Tag }o..o{ WorkoutService : "tag_ids (через entity_tags)"
```

**Таблицы**:

1. **exercises** — справочник упражнений (системные + пользовательские).
   - `id` — UUID, PK.
   - `user_id` — UUID, NULL. `NULL` — системное упражнение; иначе — владелец.
   - `name` — TEXT, NOT NULL. Название («Отжимания», «Жим лёжа»).
   - `muscle_group` — TEXT, NOT NULL. `chest` / `back` / `legs` / `shoulders` / `arms` / `core`.
   - `type` — TEXT, NOT NULL. `strength` / `bodyweight` / `cardio`.
   - `is_system` — BOOLEAN, NOT NULL, DEFAULT FALSE. `true` — системное.
   - **Связи:** 1:N с `workout_exercises` (упражнение в тренировках). Логические: `user_id` → `users.id`.

2. **workouts** — силовая/структурированная тренировка.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `date` — DATE, NOT NULL. Дата тренировки.
   - `type` — TEXT, NOT NULL. `strength` / `cardio` / `hiit` / `flexibility`.
   - `title` — TEXT, NOT NULL. Название («Грудь + трицепс»).
   - `duration_min` — INT, NULL. Длительность в минутах.
   - `note` — TEXT, NULL. Комментарий.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `workout_exercises` (упражнения тренировки). Логические: `user_id` → `users.id`.

3. **workout_exercises** — упражнение в тренировке.
   - `id` — UUID, PK.
   - `workout_id` — UUID, NOT NULL, FK → `workouts.id` ON DELETE CASCADE.
   - `exercise_id` — UUID, NOT NULL, FK → `exercises.id` ON DELETE RESTRICT.
   - `order` — INT, NOT NULL. Порядок упражнения в тренировке.
   - `note` — TEXT, NULL. Комментарий.
   - **Связи:** N:1 с `workouts`; N:1 с `exercises`; 1:N с `sets` (подходы).

4. **sets** — подход в упражнении.
   - `id` — UUID, PK.
   - `workout_exercise_id` — UUID, NOT NULL, FK → `workout_exercises.id` ON DELETE CASCADE.
   - `set_number` — INT, NOT NULL. Номер подхода.
   - `reps` — INT, NULL. Повторения.
   - `weight_kg` — NUMERIC, NULL. Вес (nullable для bodyweight).
   - `duration_sec` — INT, NULL. Длительность (для планки).
   - `rpe` — INT, NULL. Субъективная тяжесть 1–10.
   - `note` — TEXT, NULL. Комментарий.
   - **Связи:** N:1 с `workout_exercises`.

5. **activities** — активность (шаги, кардио).
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `date` — DATE, NOT NULL. Дата.
   - `type` — TEXT, NOT NULL. `steps` / `cardio_elliptical` / `run` / `walk` / `cycle`.
   - `value` — NUMERIC, NOT NULL. Для `steps` — шаги; для кардио — минуты.
   - `distance_km` — NUMERIC, NULL. Дистанция (для бега/ходьбы/велосипеда).
   - `duration_min` — INT, NULL. Длительность.
   - `note` — TEXT, NULL. Комментарий.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** отдельная таблица (не связана с `workouts` FK). Логические: `user_id` → `users.id`.

**Внешние связи**:

1. `workout-service` → Kafka `workout.completed` → `tag-service` (upsert `entity_tags` для `entity_type=workout`, если теги есть), `gateway` (инвалидация кэша), `metric-service` (если `pushups_max` computed из `Set`).
2. `workout-service` → Kafka `activity.logged` → `metric-service` (если `steps` дублируется в `metric_entries`), `habit-service` (computed-привычка «8 000 шагов»), `gateway`.
3. `workout-service` → outbox → Kafka (все события выше).
4. `workout-service` → inbox (`processed_event_ids`) → идемпотентность (если есть консьюмеры).
5. `workout-service` → gRPC `GetWorkouts(user_id, from, to)` → `gateway` (BFF) — для дашборда/истории.
6. `workout-service` → gRPC `GetExercises()` → `gateway` (BFF) — справочник для UI.
7. `workout-service` → gRPC `tag-service.ValidateTags` → валидация тегов (если есть).

---

## ER-диаграмма note-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph NoteService["note-service"]
        notes {
            uuid id PK "N_id_1"
            uuid user_id "u_1"
            string title "Номера телефонов"
            string content "Стоматолог: +7..."
            jsonb tag_ids "[t_home]"
            bool pinned "false"
            timestamptz created_at "2026-11-06 10:00"
            timestamptz updated_at "2026-11-06 10:00"
            timestamptz deleted_at "NULL"
        }
        tasks {
            uuid id PK "T_id_2"
            uuid user_id "u_1"
            string title "Проверить задания"
            string description "По K8s"
            date due_date "2026-12-20"
            time due_time "20:00"
            string priority "high"
            string status "in_progress"
            timestamptz completed_at "NULL"
            jsonb tag_ids "[t_dev,t_k8s]"
            uuid goal_id "G_id_3"
            jsonb recurrence "{freq:weekly,interval:1}"
            timestamptz created_at "2026-12-18 09:00"
            timestamptz updated_at "2026-12-20 09:00"
        }
    end

    %% Внешние связи (логические)
    User }o..|| NoteService : "user_id (логическая)"
    Goal }o..|| NoteService : "goal_id (логическая, nullable)"
    Tag }o..o{ NoteService : "tag_ids (через entity_tags)"
    Attachment }o..o{ NoteService : "attachments (через file-service)"
```

**Таблицы**:

1. **notes** — свободная заметка/идея/конспект.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `title` — TEXT, NOT NULL. Заголовок.
   - `content` — TEXT, NOT NULL. Markdown-содержимое.
   - `tag_ids` — JSONB, NOT NULL, DEFAULT `'[]'`. Денормализованный массив UUID тегов.
   - `pinned` — BOOLEAN, NOT NULL, DEFAULT FALSE. Закреплена ли.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `deleted_at` — TIMESTAMPTZ, NULL. Soft delete.
   - **Связи:** 1:N с `attachments` (через `file-service`, полиморфно `entity_type=note`). Логические: `user_id` → `users.id`, `tag_ids` → `entity_tags`.

2. **tasks** — задача с чекбоксом.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `title` — TEXT, NOT NULL. Название.
   - `description` — TEXT, NULL. Описание.
   - `due_date` — DATE, NULL. Дедлайн (дата).
   - `due_time` — TIME, NULL. Дедлайн (время).
   - `priority` — TEXT, NOT NULL, DEFAULT `'medium'`. `low` / `medium` / `high`.
   - `status` — TEXT, NOT NULL, DEFAULT `'todo'`. `todo` / `in_progress` / `done` / `cancelled`.
   - `completed_at` — TIMESTAMPTZ, NULL. Когда выполнена.
   - `tag_ids` — JSONB, NOT NULL, DEFAULT `'[]'`. Денормализованный массив тегов.
   - `goal_id` — UUID, NULL. Логическая ссылка на `goal-service.goals.id` (если задача часть цели).
   - `recurrence` — JSONB, NULL. `{"freq":"weekly","interval":1}` — повторяющаяся задача.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `attachments` (через `file-service`, `entity_type=task`). Логические: `user_id` → `users.id`, `goal_id` → `goals.id`, `tag_ids` → `entity_tags`.

**Внешние связи**:

1. `note-service` → Kafka `note.created` → `tag-service` (upsert `entity_tags` для `entity_type=note`).
2. `note-service` → Kafka `task.created` → `tag-service` (upsert `entity_tags` для `entity_type=task`).
3. `note-service` → Kafka `task.completed` → `gateway` (инвалидация кэша), `goal-service` (если задача часть цели — опционально).
4. `note-service` → Kafka `task.overdue` → `notification-service` (пуш «Задача просрочена»).
5. `note-service` → outbox → Kafka (все события выше).
6. `note-service` → inbox (`processed_event_ids`) → идемпотентность.
7. `note-service` → gRPC `GetActiveTasks(user_id)` → `gateway` (BFF) — для дашборда.
8. `note-service` → gRPC `GetNotes(user_id, tag, pinned)` → `gateway` (BFF).
9. `note-service` → gRPC `tag-service.ValidateTags` → валидация `tag_ids`.
10. `note-service` → gRPC `file-service.GetAttachments(entity_type, entity_id)` → `gateway` (BFF) — для отображения вложений.
11. `note-service` → cron (ежедневно) → проверка `tasks` с `due_date < now` и `status in (todo, in_progress)` → `task.overdue`.

---

## ER-диаграмма education-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph EducationService["education-service"]
        learning_plans ||--o{ topics : "plan_id (FK)"
        topics ||--o{ lessons : "topic_id (FK)"
        topics ||--o{ practices : "topic_id (FK)"
        topics ||--o{ learning_notes : "topic_id (FK, nullable)"
        lessons ||--o{ learning_notes : "lesson_id (FK, nullable)"

        learning_plans {
            uuid id PK "LP_id_1"
            uuid user_id "u_1"
            string title "Освоить Kubernetes"
            string description "От архитектуры до продакшена"
            uuid tag_id "t_k8s"
            uuid goal_id "G_id_3"
            string status "active"
            timestamptz created_at "2026-11-04 11:05"
        }
        topics {
            uuid id PK "Top_id_2"
            uuid plan_id FK "LP_id_1"
            string title "Pod"
            string description "Жизненный цикл, probes, resources"
            int order "2"
            string status "done"
            numeric estimated_hours "4"
            numeric actual_hours "5"
            timestamptz started_at "2026-11-07 09:00"
            timestamptz completed_at "2026-11-09 18:00"
        }
        lessons {
            uuid id PK "Les_id_2"
            uuid topic_id FK "Top_id_2"
            string title "Probes"
            string content "Liveness, readiness, startup"
            int order "2"
            string status "done"
            timestamptz completed_at "2026-11-08 18:00"
        }
        practices {
            uuid id PK "Pra_id_1"
            uuid topic_id FK "Top_id_2"
            string title "Создать Pod с nginx"
            string description "kubectl run ..."
            string status "done"
            timestamptz completed_at "2026-11-09 17:00"
            string note "Выполнено"
        }
        learning_notes {
            uuid id PK "LN_id_1"
            uuid topic_id FK "Top_id_2"
            uuid lesson_id FK "Les_id_2"
            uuid user_id "u_1"
            string title "Probes — шпаргалка"
            string content "## Liveness..."
            jsonb attachments "[file_id_1]"
            timestamptz created_at "2026-11-08 19:00"
            timestamptz updated_at "2026-11-08 19:00"
        }
    end

    %% Внешние связи (логические)
    User }o..|| EducationService : "user_id (логическая)"
    Goal }o..|| EducationService : "goal_id (логическая, nullable)"
    Tag }o..o{ EducationService : "tag_id (логическая)"
    MetricEntry }o..|| EducationService : "topics_done (derived, education.topic.completed)"
    Attachment }o..o{ EducationService : "attachments (через file-service)"
```

**Таблицы**:

1. **learning_plans** — план обучения.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `title` — TEXT, NOT NULL. Название («Освоить Kubernetes»).
   - `description` — TEXT, NULL. Описание.
   - `tag_id` — UUID, NULL. Логическая ссылка на `tag-service.tags.id` (один тег, не массив — по README).
   - `goal_id` — UUID, NULL. Логическая ссылка на `goal-service.goals.id`.
   - `status` — TEXT, NOT NULL, DEFAULT `'active'`. `active` / `completed` / `paused`.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `topics` (темы плана). Логические: `user_id` → `users.id`, `tag_id` → `tags.id`, `goal_id` → `goals.id`.

2. **topics** — тема в плане.
   - `id` — UUID, PK.
   - `plan_id` — UUID, NOT NULL, FK → `learning_plans.id` ON DELETE CASCADE.
   - `title` — TEXT, NOT NULL. Название («Pod», «Service»).
   - `description` — TEXT, NULL. Описание.
   - `order` — INT, NOT NULL. Порядок темы в плане.
   - `status` — TEXT, NOT NULL, DEFAULT `'todo'`. `todo` / `in_progress` / `done`.
   - `estimated_hours` — NUMERIC, NULL. Оценка часов.
   - `actual_hours` — NUMERIC, NULL. Факт часов.
   - `started_at` — TIMESTAMPTZ, NULL. Когда начата.
   - `completed_at` — TIMESTAMPTZ, NULL. Когда завершена.
   - **Связи:** N:1 с `learning_plans`; 1:N с `lessons`; 1:N с `practices`; 1:N с `learning_notes`.

3. **lessons** — урок/материал по теме.
   - `id` — UUID, PK.
   - `topic_id` — UUID, NOT NULL, FK → `topics.id` ON DELETE CASCADE.
   - `title` — TEXT, NOT NULL. Название.
   - `content` — TEXT, NOT NULL. Markdown-содержимое.
   - `order` — INT, NOT NULL. Порядок урока в теме.
   - `status` — TEXT, NOT NULL, DEFAULT `'todo'`. `todo` / `done`.
   - `completed_at` — TIMESTAMPTZ, NULL. Когда завершён.
   - **Связи:** N:1 с `topics`; 1:N с `learning_notes` (конспекты по уроку, nullable).

4. **practices** — практическое задание.
   - `id` — UUID, PK.
   - `topic_id` — UUID, NOT NULL, FK → `topics.id` ON DELETE CASCADE.
   - `title` — TEXT, NOT NULL. Название.
   - `description` — TEXT, NULL. Описание.
   - `status` — TEXT, NOT NULL, DEFAULT `'todo'`. `todo` / `done`.
   - `completed_at` — TIMESTAMPTZ, NULL. Когда выполнено.
   - `note` — TEXT, NULL. Комментарий.
   - **Связи:** N:1 с `topics`.

5. **learning_notes** — конспект (markdown + картинки + код).
   - `id` — UUID, PK.
   - `topic_id` — UUID, NULL, FK → `topics.id` ON DELETE SET NULL.
   - `lesson_id` — UUID, NULL, FK → `lessons.id` ON DELETE SET NULL.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `title` — TEXT, NOT NULL. Заголовок.
   - `content` — TEXT, NOT NULL. Markdown-содержимое.
   - `attachments` — JSONB, NOT NULL, DEFAULT `'[]'`. Массив `file_id` (через `file-service`).
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `topics` (nullable); N:1 с `lessons` (nullable); 1:N с `attachments` (через `file-service`, `entity_type=learning_note`). Логические: `user_id` → `users.id`.

**Внешние связи**:

1. `education-service` → Kafka `education.topic.completed` → `metric-service` (derived `topics_done`), `goal-service` (пересчёт прогресса `G_id_3`), `gateway`.
2. `education-service` → Kafka `education.lesson.completed` → `gateway` (инвалидация кэша).
3. `education-service` → Kafka `education.plan.created` → `tag-service` (upsert `entity_tags` для `entity_type=learning_plan`, если `tag_id` есть).
4. `education-service` → outbox → Kafka (все события выше).
5. `education-service` → inbox (`processed_event_ids`) → идемпотентность.
6. `education-service` → gRPC `GetLearningPlan(user_id)` → `gateway` (BFF) — для дашборда/прогресса.
7. `education-service` → gRPC `tag-service.ValidateTags` → валидация `tag_id`.
8. `education-service` → gRPC `file-service.GetAttachments(entity_type, entity_id)` → `gateway` (BFF) — для отображения вложений в конспектах.
9. `education-service` → gRPC `goal-service.GetGoal(goal_id)` → проверка существования цели (или асинхронно через `goal.created`).

---

## ER-диаграмма health-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph HealthService["health-service"]
        medications ||--o{ medication_logs : "medication_id (FK)"

        health_observations {
            uuid id PK "HO_id_1"
            uuid user_id "u_1"
            date date "2026-11-12"
            time time "08:00"
            string type "symptom"
            string title "Насморк"
            string description "Начался насморк, заложенность"
            int severity "3"
            jsonb tag_ids "[t_health]"
            timestamptz created_at "2026-11-12 08:05"
        }
        lab_results {
            uuid id PK "LR_id_1"
            uuid user_id "u_1"
            date date "2026-12-15"
            string lab_name "Инвитро"
            string test_name "Глюкоза"
            numeric value "5.1"
            string unit "mmol/L"
            numeric reference_min "3.9"
            numeric reference_max "5.6"
            string status "normal"
            string note "NULL"
            uuid attachment_id "file_id_3"
            timestamptz created_at "2026-12-15 10:00"
        }
        health_documents {
            uuid id PK "HD_id_1"
            uuid user_id "u_1"
            date date "2026-12-16"
            string title "Назначение терапевта"
            string description "Витамин D 2000 ME/день..."
            uuid attachment_id "file_id_4"
            string doctor_name "Иванова А.А."
            timestamptz created_at "2026-12-16 12:00"
        }
        medications {
            uuid id PK "Med_id_1"
            uuid user_id "u_1"
            string name "Витамин D3"
            string dosage "2000 ME"
            string frequency "1 раз в день"
            date start_date "2026-12-16"
            date end_date "2027-03-16"
            string note "После еды"
            string status "active"
        }
        medication_logs {
            uuid id PK "ML_id_1"
            uuid medication_id FK "Med_id_1"
            timestamptz datetime "2026-12-20 09:00"
            bool taken "true"
            string note "NULL"
        }
    end

    %% Внешние связи (логические)
    User }o..|| HealthService : "user_id (логическая)"
    Tag }o..o{ HealthService : "tag_ids (через entity_tags)"
    Attachment }o..o{ HealthService : "attachment_id (через file-service)"
```

**Таблицы**:

1. **health_observations** — наблюдение за собой (текстовое событие).
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `date` — DATE, NOT NULL. Дата.
   - `time` — TIME, NULL. Время (опционально).
   - `type` — TEXT, NOT NULL. `symptom` / `bowel_movement` / `pain` / `other`.
   - `title` — TEXT, NOT NULL. Заголовок («Насморк», «Головная боль»).
   - `description` — TEXT, NULL. Описание.
   - `severity` — INT, NULL. 1–10 (тяжесть).
   - `tag_ids` — JSONB, NOT NULL, DEFAULT `'[]'`. Денормализованный массив тегов.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:M с `attachments` (через `file-service`, `entity_type=health_observation`). Логические: `user_id` → `users.id`, `tag_ids` → `entity_tags`.

2. **lab_results** — результат анализа.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `date` — DATE, NOT NULL. Дата анализа.
   - `lab_name` — TEXT, NULL. Лаборатория («Инвитро»).
   - `test_name` — TEXT, NOT NULL. Название теста («Глюкоза», «Холестерин общий»).
   - `value` — NUMERIC, NOT NULL. Значение.
   - `unit` — TEXT, NOT NULL. Единица (`mmol/L`, `ng/mL`).
   - `reference_min` — NUMERIC, NULL. Нижняя граница нормы.
   - `reference_max` — NUMERIC, NULL. Верхняя граница нормы.
   - `status` — TEXT, NOT NULL. `normal` / `low` / `high` / `critical`.
   - `note` — TEXT, NULL. Комментарий.
   - `attachment_id` — UUID, NULL. Логическая ссылка на `file-service.files.id` (скан анализа).
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `attachments` (через `file-service`, `entity_type=lab_result`). Логические: `user_id` → `users.id`, `attachment_id` → `files.id`.

3. **health_documents** — назначения врача, выписки.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `date` — DATE, NOT NULL. Дата документа.
   - `title` — TEXT, NOT NULL. Заголовок.
   - `description` — TEXT, NULL. Описание.
   - `attachment_id` — UUID, NOT NULL. Логическая ссылка на `file-service.files.id`.
   - `doctor_name` — TEXT, NULL. ФИО врача.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `attachments` (через `file-service`, `entity_type=health_document`). Логические: `user_id` → `users.id`, `attachment_id` → `files.id`.

4. **medications** — лекарства/принимаемое (Later).
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `name` — TEXT, NOT NULL. Название («Витамин D3»).
   - `dosage` — TEXT, NULL. Дозировка («2000 ME»).
   - `frequency` — TEXT, NULL. Частота («1 раз в день»).
   - `start_date` — DATE, NOT NULL. Начало приёма.
   - `end_date` — DATE, NULL. Конец приёма.
   - `note` — TEXT, NULL. Комментарий.
   - `status` — TEXT, NOT NULL, DEFAULT `'active'`. `active` / `stopped`.
   - **Связи:** 1:N с `medication_logs` (факт приёма). Логические: `user_id` → `users.id`.

5. **medication_logs** — факт приёма (Later).
   - `id` — UUID, PK.
   - `medication_id` — UUID, NOT NULL, FK → `medications.id` ON DELETE CASCADE.
   - `datetime` — TIMESTAMPTZ, NOT NULL. Когда принято.
   - `taken` — BOOLEAN, NOT NULL, DEFAULT TRUE. Принято ли.
   - `note` — TEXT, NULL. Комментарий.
   - **Связи:** N:1 с `medications`.

**Внешние связи**:

1. `health-service` → Kafka `health.observation.created` → `tag-service` (upsert `entity_tags` для `entity_type=health_observation`).
2. `health-service` → Kafka `health.lab_result.created` → `gateway` (инвалидация кэша), `insight-service` (аномалии).
3. `health-service` → Kafka `health.document.created` → `gateway`.
4. `health-service` → outbox → Kafka (все события выше).
5. `health-service` → inbox (`processed_event_ids`) → идемпотентность.
6. `health-service` → gRPC `GetObservations(user_id, from, to)` → `gateway` (BFF) — для дашборда/истории.
7. `health-service` → gRPC `GetLabResults(user_id)` → `gateway` (BFF).
8. `health-service` → gRPC `tag-service.ValidateTags` → валидация `tag_ids`.
9. `health-service` → gRPC `file-service.GetFile(file_id)` → `gateway` (BFF) — для отображения сканов.
10. `health-service` → gRPC `file-service.CreateAttachment(entity_type, entity_id, file_id)` → привязка скана к `lab_result` / `health_document` / `health_observation`.

---

## ER-диаграмма finance-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph FinanceService["finance-service"]
        accounts ||--o{ transactions : "account_id (FK)"
        categories ||--o{ transactions : "category_id (FK, nullable)"
        categories ||--o{ categories : "parent_id (self FK, nullable)"
        categories ||--o{ budgets : "category_id (FK)"
        accounts ||--o{ transactions : "transfer_to_account_id (FK, nullable)"

        accounts {
            uuid id PK "Acc_id_1"
            uuid user_id "u_1"
            string name "Тинькофф карта"
            string type "card"
            string currency "RUB"
            numeric balance "45000.00"
            bool is_active "true"
            timestamptz created_at "2026-11-01 10:00"
        }
        categories {
            uuid id PK "Cat_id_food"
            uuid user_id "NULL"
            string name "Еда"
            string type "expense"
            uuid parent_id FK "NULL"
            string icon "utensils"
            string color "#ff9800"
            bool is_system "true"
            timestamptz created_at "2026-10-01 00:00"
        }
        transactions {
            uuid id PK "Tr_id_2"
            uuid user_id "u_1"
            uuid account_id FK "Acc_id_1"
            uuid category_id FK "Cat_id_fastfood"
            string type "expense"
            numeric amount "850.00"
            string currency "RUB"
            date date "2026-12-19"
            string description "Бургер + картошка"
            string counterparty "Вкусно и точка"
            uuid transfer_to_account_id FK "NULL"
            jsonb tag_ids "[t_fin,t_health]"
            timestamptz created_at "2026-12-19 20:00"
            timestamptz updated_at "2026-12-19 20:00"
        }
        budgets {
            uuid id PK "Bud_id_1"
            uuid user_id "u_1"
            uuid category_id FK "Cat_id_food"
            string period "monthly"
            numeric amount "30000.00"
            date start_date "2026-12-01"
            date end_date "2026-12-31"
            timestamptz created_at "2026-11-30 10:00"
        }
    end

    %% Внешние связи (логические)
    User }o..|| FinanceService : "user_id (логическая)"
    Tag }o..o{ FinanceService : "tag_ids (через entity_tags)"
    MetricEntry }o..|| FinanceService : "savings (derived, finance.transaction.created)"
```

**Таблицы**:

1. **accounts** — счёт.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `name` — TEXT, NOT NULL. Название («Тинькофф карта»).
   - `type` — TEXT, NOT NULL. `cash` / `card` / `bank` / `brokerage` / `crypto` / `savings`.
   - `currency` — TEXT, NOT NULL. ISO 4217 (`RUB`, `USD`).
   - `balance` — NUMERIC, NOT NULL, DEFAULT 0. Баланс (computed из транзакций или вручную для `brokerage`/`crypto`).
   - `is_active` — BOOLEAN, NOT NULL, DEFAULT TRUE. Активен ли счёт.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `transactions` (через `account_id`); 1:N с `transactions` (через `transfer_to_account_id` — входящие переводы). Логические: `user_id` → `users.id`.

2. **categories** — категория дохода/расхода.
   - `id` — UUID, PK.
   - `user_id` — UUID, NULL. `NULL` — системная категория; иначе — владелец.
   - `name` — TEXT, NOT NULL. Название («Еда», «Фастфуд»).
   - `type` — TEXT, NOT NULL. `income` / `expense`.
   - `parent_id` — UUID, NULL, FK → `categories.id` ON DELETE SET NULL. Иерархия (Фастфуд → Еда).
   - `icon` — TEXT, NULL. Имя иконки.
   - `color` — TEXT, NULL. HEX-цвет.
   - `is_system` — BOOLEAN, NOT NULL, DEFAULT FALSE. `true` — системная.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** self-FK `parent_id` → `categories.id` (иерархия); 1:N с `transactions` (через `category_id`); 1:N с `budgets` (через `category_id`). Логические: `user_id` → `users.id`.

3. **transactions** — транзакция.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `account_id` — UUID, NOT NULL, FK → `accounts.id` ON DELETE RESTRICT.
   - `category_id` — UUID, NULL, FK → `categories.id` ON DELETE SET NULL.
   - `type` — TEXT, NOT NULL. `income` / `expense` / `transfer`.
   - `amount` — NUMERIC, NOT NULL. Сумма.
   - `currency` — TEXT, NOT NULL. ISO 4217.
   - `date` — DATE, NOT NULL. Дата транзакции.
   - `description` — TEXT, NULL. Описание.
   - `counterparty` — TEXT, NULL. Контрагент.
   - `transfer_to_account_id` — UUID, NULL, FK → `accounts.id` ON DELETE SET NULL. Для `type=transfer`.
   - `tag_ids` — JSONB, NOT NULL, DEFAULT `'[]'`. Денормализованный массив тегов.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - `updated_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `accounts` (через `account_id`); N:1 с `accounts` (через `transfer_to_account_id`, nullable); N:1 с `categories` (nullable). Логические: `user_id` → `users.id`, `tag_ids` → `entity_tags`. Для `transfer` — `category_id=NULL`, `transfer_to_account_id` заполнен.

4. **budgets** — бюджет на категорию на период.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `category_id` — UUID, NOT NULL, FK → `categories.id` ON DELETE CASCADE.
   - `period` — TEXT, NOT NULL. `monthly` / `weekly` / `custom`.
   - `amount` — NUMERIC, NOT NULL. Сумма бюджета.
   - `start_date` — DATE, NOT NULL. Начало периода.
   - `end_date` — DATE, NOT NULL. Конец периода.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `categories`. Логические: `user_id` → `users.id`. Виджет «сколько можно потратить» = `budget.amount - sum(expense за период)`.

**Внешние связи**:

1. `finance-service` → Kafka `finance.transaction.created` → `metric-service` (derived `savings`: пересчёт `sum(accounts.balance where type='savings')`), `tag-service` (upsert `entity_tags` для `entity_type=transaction`), `gateway`.
2. `finance-service` → Kafka `finance.budget.exceeded` → `notification-service` (пуш «Бюджет превышен»).
3. `finance-service` → outbox → Kafka (все события выше).
4. `finance-service` → inbox (`processed_event_ids`) → идемпотентность.
5. `finance-service` → gRPC `GetAccounts(user_id)` → `gateway` (BFF) — для дашборда.
6. `finance-service` → gRPC `GetTransactions(user_id, from, to, category)` → `gateway` (BFF).
7. `finance-service` → gRPC `GetBudgetStatus(user_id, category_id)` → `gateway` (BFF) — виджет «сколько можно потратить».
8. `finance-service` → gRPC `tag-service.ValidateTags` → валидация `tag_ids`.
9. `finance-service` → cron (ежедневно/еженедельно) → проверка `budgets` на превышение → `finance.budget.exceeded`.

---

## ER-диаграмма file-service

**Диаграмма**:

```mermaid
erDiagram
    direction LR
    subgraph FileService["file-service"]
        files ||--o{ attachments : "file_id (FK)"

        files {
            uuid id PK "file_id_1"
            uuid user_id "u_1"
            string file_key "u_1/2026/11/ln_1_probes.png"
            string file_name "probes.png"
            string mime_type "image/png"
            int size_bytes "245760"
            timestamptz created_at "2026-11-08 19:00"
        }
        attachments {
            uuid id PK "Att_id_1"
            uuid file_id FK "file_id_1"
            string entity_type "learning_note"
            uuid entity_id "LN_id_1"
            timestamptz created_at "2026-11-08 19:00"
        }
    end

    %% Внешние связи (логические)
    User }o..|| FileService : "user_id (логическая)"
    LearningNote }o..o{ FileService : "entity_type=learning_note"
    Note }o..o{ FileService : "entity_type=note"
    LabResult }o..o{ FileService : "entity_type=lab_result"
    HealthDocument }o..o{ FileService : "entity_type=health_document"
    HealthObservation }o..o{ FileService : "entity_type=health_observation"
    Recipe }o..o{ FileService : "entity_type=recipe"
```

**Таблицы**:

1. **files** — файл в S3/MinIO.
   - `id` — UUID, PK.
   - `user_id` — UUID, NOT NULL. Владелец.
   - `file_key` — TEXT, NOT NULL, UNIQUE. Ключ в MinIO/S3 (`u_1/2026/11/ln_1_probes.png`).
   - `file_name` — TEXT, NOT NULL. Оригинальное имя файла.
   - `mime_type` — TEXT, NOT NULL. MIME-тип (`image/png`, `application/pdf`).
   - `size_bytes` — INT, NOT NULL. Размер в байтах.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** 1:N с `attachments` (файл может быть привязан к нескольким сущностям). Логические: `user_id` → `users.id`.

2. **attachments** — привязка файла к сущности (полиморфная).
   - `id` — UUID, PK.
   - `file_id` — UUID, NOT NULL, FK → `files.id` ON DELETE CASCADE.
   - `entity_type` — TEXT, NOT NULL. Тип сущности: `learning_note`, `note`, `lab_result`, `health_document`, `health_observation`, `recipe` и т.д.
   - `entity_id` — UUID, NOT NULL. ID сущности в сервисе-владельце.
   - `created_at` — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
   - **Связи:** N:1 с `files` (через `file_id`); полиморфная N:1 к сущности (`entity_type` + `entity_id`) — без FK. Unique `(file_id, entity_type, entity_id)` — один файл на сущность один раз.

**Внешние связи**:

1. `file-service` → Kafka `file.uploaded` → сервис-владелец сущности (привязка через `CreateAttachment`).
2. `file-service` → outbox → Kafka.
3. `file-service` → inbox (`processed_event_ids`) → идемпотентность.
4. `file-service` → gRPC `GetFile(file_id)` → `gateway` (BFF) — presigned URL (TTL 15 мин).
5. `file-service` → gRPC `GetAttachments(entity_type, entity_id)` → `gateway` (BFF) — список вложений для сущности.
6. `file-service` → gRPC `CreateAttachment(entity_type, entity_id, file_id)` → вызывается из `note-service`, `health-service`, `education-service`, `food-service` (при привязке файла).
7. `file-service` → gRPC `DeleteAttachment(attachment_id)` → при удалении сущности (или soft delete).
8. `file-service` → MinIO/S3 → presigned URL для upload/download (TTL 15 мин).

---

## Сводная диаграмма связей между сервисами (через теги и события)

```mermaid
erDiagram
    direction LR

    UserService ||..o{ TagService : "user.registered → seed тегов"
    UserService ||..o{ GoalService : "user_id (логическая)"
    UserService ||..o{ HabitService : "user_id (логическая)"
    UserService ||..o{ MetricService : "user_id (логическая)"
    UserService ||..o{ FoodService : "user_id (логическая)"
    UserService ||..o{ WorkoutService : "user_id (логическая)"
    UserService ||..o{ NoteService : "user_id (логическая)"
    UserService ||..o{ EducationService : "user_id (логическая)"
    UserService ||..o{ HealthService : "user_id (логическая)"
    UserService ||..o{ FinanceService : "user_id (логическая)"
    UserService ||..o{ FileService : "user_id (логическая)"

    GoalService ||..o{ TagService : "goal.created → entity_tags"
    HabitService ||..o{ TagService : "habit.created → entity_tags"
    NoteService ||..o{ TagService : "note.created / task.created → entity_tags"
    HealthService ||..o{ TagService : "health.observation.created → entity_tags"
    FinanceService ||..o{ TagService : "finance.transaction.created → entity_tags"
    WorkoutService ||..o{ TagService : "workout.completed → entity_tags"
    EducationService ||..o{ TagService : "education.plan.created → entity_tags"

    MetricService ||..o{ GoalService : "metric.logged → пересчёт прогресса"
    HabitService ||..o{ GoalService : "habit.completed → пересчёт прогресса"
    FoodService ||..o{ HabitService : "food.entry.created → computed-привычка"
    MetricService ||..o{ HabitService : "metric.logged → computed-привычка"

    EducationService ||..o{ MetricService : "education.topic.completed → derived topics_done"
    FinanceService ||..o{ MetricService : "finance.transaction.created → derived savings"

    GoalService ||..o{ UserService : "goal.updated → gateway кэш"
    HabitService ||..o{ UserService : "habit.completed → gateway кэш"
    MetricService ||..o{ UserService : "metric.logged → gateway кэш"
    FoodService ||..o{ UserService : "food.entry.created → gateway кэш"

    NoteService ||..o{ FileService : "attachments (entity_type=note)"
    HealthService ||..o{ FileService : "attachments (entity_type=lab_result / health_document / health_observation)"
    EducationService ||..o{ FileService : "attachments (entity_type=learning_note)"
    FoodService ||..o{ FileService : "attachments (entity_type=recipe)"
```
