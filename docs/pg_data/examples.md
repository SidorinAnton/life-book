# Пример таблиц сервисов для одного пользователя

> В примерах убраны колонки created_at и updated_at.

## user-service

**users**:

| id    | email            | password_hash | email_verified | status   | role   | blocked_at | blocked_reason | blocked_by | ... |
| ----- | ---------------- | ------------- | -------------- | -------- | ------ | ---------- | -------------- | ---------- | --- |
| `u_1` | `james@bond.mi6` | `$2a$...`     | `true`         | `active` | `user` | `NULL`     | `NULL`         | `NULL`     | ... |

| ... | last_login_at            | last_seen_at             |
| --- | ------------------------ | ------------------------ |
| ... | `2026-12-20 08:15:00+03` | `2026-12-20 08:15:00+03` |

**refresh_tokens**:

| id     | user_id | token_hash      | expires_at               | revoked_at               |
| ------ | ------- | --------------- | ------------------------ | ------------------------ |
| `rt_1` | `u_1`   | `sha256:def...` | `2026-12-10 08:00:00+03` | `2026-12-09 22:00:00+03` |
| `rt_2` | `u_1`   | `sha256:abc...` | `2027-01-20 08:15:00+03` | `NULL`                   |

> `rt_1` — revoked (logout / ротация). `expires_at` = `created_at` + TTL.

**profiles**:

| id    | user_id | display_name | avatar_url | birth_date   | sex    | height_cm | timezone        | locale | ... |
| ----- | ------- | ------------ | ---------- | ------------ | ------ | --------- | --------------- | ------ | --- |
| `p_1` | `u_1`   | `James Bond` | `NULL`     | `1985-04-13` | `male` | `183.00`  | `Europe/Moscow` | `ru`   | ... |

| ... | daily_kcal_target | ideal_weight_kg | activity_level |
| --- | ----------------- | --------------- | -------------- |
| ... | `2200`            | `82.00`         | `moderate`     |

**settings**:

| id    | user_id | notifications_enabled | notification_channels                              | telegram_chat_id | dnd_enabled | ... |
| ----- | ------- | --------------------- | -------------------------------------------------- | ---------------- | ----------- | --- |
| `s_1` | `u_1`   | `true`                | `{"telegram": true, "push": true, "email": false}` | `123456789`      | `true`      | ... |

| ... | dnd_start_minutes | dnd_end_minutes | ritual_morning_minutes | ritual_evening_minutes | ritual_weekly_day | units    | privacy   |
| --- | ----------------- | --------------- | ---------------------- | ---------------------- | ----------------- | -------- | --------- |
| ... | `1380` (23:00)    | `420` (07:00)   | `480` (08:00)          | `1260` (21:00)         | `0` (воскресенье) | `metric` | `private` |

> `dnd_start_minutes`/`dnd_end_minutes` — минуты от полуночи (1380 = 23:00, 420 = 07:00).

> `ritual_*_minutes` — время ритуалов. `ritual_weekly_day` — 0=вс, 1=пн…6=сб.

## tag-service

**tags**:

| id            | user_id | name         | slug          | color   | icon         | parent_id    | is_system | sort_order |
| ------------- | ------- | ------------ | ------------- | ------- | ------------ | ------------ | --------- | ---------- |
| `t_health`    | `u_1`   | `Здоровье`   | `health`      | #e53935 | `heart`      | `NULL`       | `true`    | `1`        |
| `t_dev`       | `u_1`   | `Развитие`   | `development` | #1e88e5 | `book`       | `NULL`       | `true`    | `2`        |
| `t_fin`       | `u_1`   | `Финансы`    | `finance`     | #43a047 | `wallet`     | `NULL`       | `true`    | `3`        |
| `t_relations` | `u_1`   | `Отношения`  | `relations`   | #fdd835 | `users`      | `NULL`       | `true`    | `4`        |
| `t_home`      | `u_1`   | `Быт`        | `home`        | #8e24aa | `home`       | `NULL`       | `true`    | `5`        |
| `t_creative`  | `u_1`   | `Творчество` | `creative`    | #fb8c00 | `palette`    | `NULL`       | `true`    | `6`        |
| `t_career`    | `u_1`   | `Карьера`    | `career`      | #546e7a | `briefcase`  | `NULL`       | `true`    | `7`        |
| `t_weight`    | `u_1`   | `Похудение`  | `weight-loss` | #ef5350 | `scale`      | `t_health`   | `false`   | `10`       |
| `t_pushups`   | `u_1`   | `Отжимания`  | `pushups`     | #ff7043 | `dumbbell`   | `t_health`   | `false`   | `11`       |
| `t_k8s`       | `u_1`   | `Kubernetes` | `k8s`         | #326ce5 | `server`     | `t_dev`      | `false`   | `20`       |
| `t_guitar`    | `u_1`   | `Гитара`     | `guitar`      | #8d6e63 | `music`      | `t_creative` | `false`   | `30`       |
| `t_savings`   | `u_1`   | `Накопления` | `savings`     | #2e7d32 | `piggy-bank` | `t_fin`      | `false`   | `40`       |

> `is_system=true` — стартовые сферы жизни (seed при `user.registered`). `is_system=false` — пользовательские подтеги. `parent_id` — иерархия (подтег внутри сферы).

**entity_tags**:

| id      | user_id | tag_id       | entity_type          | entity_id     |
| ------- | ------- | ------------ | -------------------- | ------------- |
| `et_1`  | `u_1`   | `t_weight`   | `goal`               | `G_id_1`      |
| `et_2`  | `u_1`   | `t_health`   | `goal`               | `G_id_1`      |
| `et_3`  | `u_1`   | `t_pushups`  | `goal`               | `G_id_2`      |
| `et_4`  | `u_1`   | `t_health`   | `goal`               | `G_id_2`      |
| `et_5`  | `u_1`   | `t_k8s`      | `goal`               | `G_id_3`      |
| `et_6`  | `u_1`   | `t_dev`      | `goal`               | `G_id_3`      |
| `et_7`  | `u_1`   | `t_health`   | `habit`              | `H_id_steps`  |
| `et_8`  | `u_1`   | `t_weight`   | `habit`              | `H_id_weigh`  |
| `et_9`  | `u_1`   | `t_health`   | `habit`              | `H_id_food`   |
| `et_10` | `u_1`   | `t_guitar`   | `habit`              | `H_id_guitar` |
| `et_11` | `u_1`   | `t_creative` | `habit`              | `H_id_guitar` |
| `et_12` | `u_1`   | `t_home`     | `note`               | `N_id_1`      |
| `et_13` | `u_1`   | `t_home`     | `task`               | `T_id_1`      |
| `et_14` | `u_1`   | `t_health`   | `health_observation` | `HO_id_1`     |
| `et_15` | `u_1`   | `t_savings`  | `goal`               | `G_id_4`      |
| `et_16` | `u_1`   | `t_fin`      | `goal`               | `G_id_4`      |

> **Важно:** `entity_tags` — источник правды. `goal.tag_ids`, `habit.tag_ids` и т.д. — денормализованная копия (jsonb), синхронизируется через `goal.created` / `habit.created` / `*.tagged` / `tag.deleted`.

## goal-service

**goals**:

| id       | user_id | title                | description                      | tag_ids                    | metric_type_id | metric_key    | ... |
| -------- | ------- | -------------------- | -------------------------------- | -------------------------- | -------------- | ------------- | --- |
| `G_id_1` | `u_1`   | `Похудеть на 30 кг`  | `С 130 до 100 кг к концу 2027`   | `["t_weight","t_health"]`  | `mt_weight`    | `weight`      | ... |
| `G_id_2` | `u_1`   | `Отжиматься 50 раз`  | `Программа увеличения максимума` | `["t_pushups","t_health"]` | `mt_pushups`   | `pushups_max` | ... |
| `G_id_3` | `u_1`   | `Освоить Kubernetes` | `С нуля до продакшена`           | `["t_k8s","t_dev"]`        | `mt_topics`    | `topics_done` | ... |
| `G_id_4` | `u_1`   | `Финансовая подушка` | `Накопить 1 млн`                 | `["t_savings","t_fin"]`    | `mt_savings`   | `savings`     | ... |

| ... | direction | start_value | target_value | unit    | deadline     | status   | progress_pct |
| --- | --------- | ----------- | ------------ | ------- | ------------ | -------- | ------------ |
| ... | `down`    | `130.0`     | `100.0`      | `kg`    | `2027-06-01` | `active` | `6.7`        |
| ... | `up`      | `5`         | `50`         | `reps`  | `2027-05-01` | `active` | `8.9`        |
| ... | `up`      | `0`         | `20`         | `count` | `2027-09-01` | `active` | `25.0`       |
| ... | `up`      | `0`         | `1000000`    | `rub`   | `2027-12-31` | `active` | `12.0`       |

> `progress_pct` — кэш (computed из `metric_entries` / `habit_logs` через `GoalLink`). Пересчитывается по `metric.logged` / `habit.completed`.

> `direction=down` — прогресс = `(start - current) / (start - target)`. `direction=up` — `(current - start) / (target - start)`.

> `metric_type_id` nullable — если цель по привычке, а не по метрике, например «читать каждый день» с `metric_key=NULL`; `metric_key` оставлен денормализованно.

**milestones**:

| id       | goal_id  | order | title             | target_value | deadline     | status        | auto_close | original_deadline | extended_count | achieved_at              |
| -------- | -------- | ----- | ----------------- | ------------ | ------------ | ------------- | ---------- | ----------------- | -------------- | ------------------------ |
| `M_id_1` | `G_id_1` | `1`   | `Похудеть до 125` | `125.0`      | `2026-12-02` | `achieved`    | `true`     | `2026-12-02`      | `0`            | `2026-12-01 08:00:00+03` |
| `M_id_2` | `G_id_1` | `2`   | `Похудеть до 120` | `120.0`      | `2027-01-02` | `in_progress` | `true`     | `2027-01-02`      | `0`            | `NULL`                   |
| `M_id_3` | `G_id_1` | `3`   | `Похудеть до 115` | `115.0`      | `2027-02-02` | `pending`     | `true`     | `2027-02-02`      | `0`            | `NULL`                   |
| `M_id_4` | `G_id_2` | `1`   | `Отжиматься 10`   | `10`         | `2026-12-15` | `achieved`    | `true`     | `2026-12-15`      | `0`            | `2026-12-10 19:00:00+03` |
| `M_id_5` | `G_id_2` | `2`   | `Отжиматься 20`   | `20`         | `2027-01-15` | `in_progress` | `true`     | `2027-01-15`      | `0`            | `NULL`                   |
| `M_id_6` | `G_id_3` | `1`   | `Освоить 5 тем`   | `5`          | `2026-12-10` | `in_progress` | `true`     | `2026-12-10`      | `0`            | `NULL`                   |
| `M_id_7` | `G_id_3` | `2`   | `Освоить 8 тем`   | `8`          | `2026-12-25` | `pending`     | `true`     | `2026-12-25`      | `0`            | `NULL`                   |
| `M_id_8` | `G_id_4` | `1`   | `Накопить 30000`  | `300000`     | `2027-03-31` | `in_progress` | `true`     | `2027-03-31`      | `0`            | `NULL`                   |

> `target_value` — **абсолютное значение метрики** (не дельта), чтобы можно было сравнивать с `MetricEntry.value` напрямую.

> `original_deadline` — для аудита продлений; `extended_count` — сколько раз продлевали.

> `auto_close_milestone=true` — при достижении `target_value` этап закрывается автоматически.

**goal_links**:

| id        | goal_id  | source_type | source_id      | weight |
| --------- | -------- | ----------- | -------------- | ------ |
| `GL_id_1` | `G_id_1` | `metric`    | `weight`       | `1.0`  |
| `GL_id_2` | `G_id_1` | `habit`     | `H_id_steps`   | `0.3`  |
| `GL_id_3` | `G_id_1` | `habit`     | `H_id_food`    | `0.3`  |
| `GL_id_4` | `G_id_1` | `habit`     | `H_id_weigh`   | `0.4`  |
| `GL_id_5` | `G_id_2` | `metric`    | `pushups_max`  | `1.0`  |
| `GL_id_6` | `G_id_2` | `habit`     | `H_id_pushups` | `1.0`  |
| `GL_id_7` | `G_id_3` | `metric`    | `topics_done`  | `1.0`  |
| `GL_id_8` | `G_id_4` | `metric`    | `savings`      | `1.0`  |

> `source_id` для `source_type=metric` — это `metric_key` (строка), для `source_type=habit` — `habit_id` (UUID).

> `weight` — вклад источника в прогресс (если источников несколько, сумма весов = 1.0; если один — 1.0).

## habit-service

**habits**:

| id             | user_id | title               | description      | tag_ids                     | type           | target_value | unit    | ... |
| -------------- | ------- | ------------------- | ---------------- | --------------------------- | -------------- | ------------ | ------- | --- |
| `H_id_steps`   | `u_1`   | `8 000 шагов`       | `Ежедневно`      | `["t_health"]`              | `quantitative` | `8000`       | `steps` | ... |
| `H_id_food`    | `u_1`   | `Записать еду`      | `Min один приём` | `["t_health"]`              | `computed`     | `NULL`       | `NULL`  | ... |
| `H_id_weigh`   | `u_1`   | `Взвеситься`        | `Раз в неделю`   | `["t_weight"]`              | `computed`     | `NULL`       | `NULL`  | ... |
| `H_id_pushups` | `u_1`   | `Отжимания 3 дня`   | `Программа`      | `["t_pushups"]`             | `binary`       | `NULL`       | `NULL`  | ... |
| `H_id_guitar`  | `u_1`   | `Играть на гитаре`  | `Раз в неделю`   | `["t_guitar","t_creative"]` | `binary`       | `NULL`       | `NULL`  | ... |
| `H_id_read`    | `u_1`   | `Читать 20 страниц` | `Ежедневно`      | `["t_dev"]`                 | `quantitative` | `20`         | `pages` | ... |

| ... | frequency | frequency_config       | computed_source                                                                                | ... |
| --- | --------- | ---------------------- | ---------------------------------------------------------------------------------------------- | --- |
| ... | `daily`   | `NULL`                 | `NULL`                                                                                         | ... |
| ... | `daily`   | `NULL`                 | `{"service":"food","event":"food.entry.created","condition":"count(food_entry) >= 1 per day"}` | ... |
| ... | `weekly`  | `{"times_per_week":1}` | `{"service":"metric","event":"metric.logged","condition":"metric_key=weight per day"}`         | ... |
| ... | `weekly`  | `{"times_per_week":3}` | `NULL`                                                                                         | ... |
| ... | `weekly`  | `{"times_per_week":1}` | `NULL`                                                                                         | ... |
| ... | `daily`   | `NULL`                 | `NULL`                                                                                         | ... |

| ... | goal_id  | start_date   | end_date | status   |
| --- | -------- | ------------ | -------- | -------- |
| ... | `G_id_1` | `2026-11-02` | `NULL`   | `active` |
| ... | `G_id_1` | `2026-11-02` | `NULL`   | `active` |
| ... | `G_id_1` | `2026-11-02` | `NULL`   | `active` |
| ... | `G_id_2` | `2026-11-03` | `NULL`   | `active` |
| ... | `NULL`   | `2026-11-05` | `NULL`   | `active` |
| ... | `NULL`   | `2026-11-06` | `NULL`   | `active` |

> `type`: `binary` (да/нет), `quantitative` (число >= target), `computed` (авто по событию). `frequency`: `daily` / `weekly` (`times_per_week`) / `custom` (`days: [1,3,5]`). `computed_source` — только для `computed`.

> `goal_id` — nullable (привычка может быть без цели, как `H_id_guitar`).

**habit_logs**:

| id        | habit_id       | user_id | date         | value  | done    | source     | note             |
| --------- | -------------- | ------- | ------------ | ------ | ------- | ---------- | ---------------- |
| `HL_id_1` | `H_id_steps`   | `u_1`   | `2026-12-19` | `8500` | `true`  | `manual`   | `NULL`           |
| `HL_id_2` | `H_id_food`    | `u_1`   | `2026-12-19` | `NULL` | `true`  | `computed` | `NULL`           |
| `HL_id_3` | `H_id_weigh`   | `u_1`   | `2026-12-15` | `NULL` | `true`  | `computed` | `NULL`           |
| `HL_id_4` | `H_id_pushups` | `u_1`   | `2026-12-18` | `NULL` | `true`  | `manual`   | `3x10`           |
| `HL_id_5` | `H_id_guitar`  | `u_1`   | `2026-12-14` | `NULL` | `true`  | `manual`   | `Выучил аккорды` |
| `HL_id_6` | `H_id_read`    | `u_1`   | `2026-12-19` | `25`   | `true`  | `manual`   | `NULL`           |
| `HL_id_7` | `H_id_steps`   | `u_1`   | `2026-12-18` | `4000` | `false` | `manual`   | `Болел`          |

> Unique: `(habit_id, date)`. `done` — для binary/computed; для quantitative — `value >= target_value`.

> `source`: `manual` / `computed` / `imported`. Для weekly-привычек `date` — день, когда отметили; streak считается по неделям (неделя засчитана, если >= N отметок).

**habit_streaks** (кэш):

| habit_id       | current_streak | longest_streak | last_done_date |
| -------------- | -------------- | -------------- | -------------- |
| `H_id_steps`   | `12`           | `21`           | `2026-12-19`   |
| `H_id_food`    | `45`           | `45`           | `2026-12-19`   |
| `H_id_weigh`   | `3` (недели)   | `5`            | `2026-12-15`   |
| `H_id_pushups` | `2` (недели)   | `4`            | `2026-12-18`   |
| `H_id_guitar`  | `1` (неделя)   | `3`            | `2026-12-14`   |
| `H_id_read`    | `0`            | `14`           | `2026-12-15`   |

> Для `daily` streak — дни подряд; для `weekly` — недели подряд, где `count(logs за неделю) >= times_per_week`.

## metric-service

**metric_types**:

| id            | key               | name                  | unit     | value_type | aggregation | direction | normal_min | normal_max | is_system | source    | derived_from        | derivation                                   |
| ------------- | ----------------- | --------------------- | -------- | ---------- | ----------- | --------- | ---------- | ---------- | --------- | --------- | ------------------- | -------------------------------------------- |
| `mt_weight`   | `weight`          | `Вес`                 | `kg`     | `number`   | `last`      | `down`    | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_waist`    | `waist`           | `Обхват талии`        | `cm`     | `number`   | `last`      | `down`    | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_chest`    | `chest`           | `Обхват груди`        | `cm`     | `number`   | `last`      | `neutral` | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_steps`    | `steps`           | `Шаги`                | `steps`  | `integer`  | `sum`       | `up`      | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_sleep`    | `sleep_hours`     | `Сон`                 | `hours`  | `number`   | `avg`       | `up`      | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_bp_sys`   | `bp_systolic`     | `Давление (систола)`  | `mmHg`   | `integer`  | `last`      | `neutral` | `90`       | `140`      | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_bp_dia`   | `bp_diastolic`    | `Давление (диастола)` | `mmHg`   | `integer`  | `last`      | `neutral` | `60`       | `90`       | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_pulse`    | `pulse`           | `Пульс`               | `bpm`    | `integer`  | `avg`       | `neutral` | `60`       | `100`      | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_glucose`  | `glucose`         | `Глюкоза (дома)`      | `mmol/L` | `number`   | `last`      | `neutral` | `3.9`      | `5.6`      | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_mood`     | `mood`            | `Настроение`          | `1-10`   | `integer`  | `avg`       | `up`      | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_energy`   | `energy`          | `Энергия`             | `1-10`   | `integer`  | `avg`       | `up`      | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_pushups`  | `pushups_max`     | `Отжимания (макс)`    | `reps`   | `integer`  | `max`       | `up`      | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_pullups`  | `pullups_max`     | `Подтягивания (макс)` | `reps`   | `integer`  | `max`       | `up`      | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_run_dist` | `run_distance_km` | `Бег (дистанция)`     | `km`     | `number`   | `sum`       | `up`      | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_run_time` | `run_time_min`    | `Бег (время)`         | `min`    | `number`   | `sum`       | `down`    | `NULL`     | `NULL`     | `true`    | `manual`  | `NULL`              | `NULL`                                       |
| `mt_topics`   | `topics_done`     | `Темы пройдены`       | `count`  | `integer`  | `last`      | `up`      | `NULL`     | `NULL`     | `true`    | `derived` | `education-service` | `count(topics where status='done')`          |
| `mt_savings`  | `savings`         | `Накопления`          | `rub`    | `number`   | `last`      | `up`      | `NULL`     | `NULL`     | `true`    | `derived` | `finance-service`   | `sum(accounts.balance where type='savings')` |
| `mt_custom_1` | `guitar_minutes`  | `Гитара (минуты)`     | `min`    | `integer`  | `sum`       | `up`      | `NULL`     | `NULL`     | `false`   | `manual`  | `NULL`              | `NULL`                                       |

> `aggregation` — как сворачивать за окно: `last` (последнее значение), `sum` (сумма за день), `avg`, `max`.

**metric_entries**:

| id         | user_id | metric_type_id | metric_key       | value    | unit    | date         | meta                                 | source     | note                           |
| ---------- | ------- | -------------- | ---------------- | -------- | ------- | ------------ | ------------------------------------ | ---------- | ------------------------------ | ------------------------ |
| `ME_id_1`  | `u_1`   | `mt_weight`    | `weight`         | `130.0`  | `kg`    | `2026-11-02` | `{"time":"08:00"}`                   | `manual`   | `Старт`                        |
| `ME_id_2`  | `u_1`   | `mt_weight`    | `weight`         | `127.8`  | `kg`    | `2026-11-09` | `{"time":"08:00"}`                   | `manual`   | `NULL`                         |
| `ME_id_3`  | `u_1`   | `mt_weight`    | `weight`         | `125.0`  | `kg`    | `2026-12-01` | `{"time":"08:00"}`                   | `manual`   | `Этап 1`                       |
| `ME_id_4`  | `u_1`   | `mt_weight`    | `weight`         | `124.2`  | `kg`    | `2026-12-15` | `{"time":"08:00"}`                   | `manual`   | `NULL`                         |
| `ME_id_5`  | `u_1`   | `mt_steps`     | `steps`          | `8500`   | `steps` | `2026-12-19` | `NULL`                               | `manual`   | `NULL`                         | `2026-12-19 21:00:00+03` |
| `ME_id_6`  | `u_1`   | `mt_steps`     | `steps`          | `4000`   | `steps` | `2026-12-18` | `NULL`                               | `manual`   | `Болел`                        | `2026-12-18 21:00:00+03` |
| `ME_id_7`  | `u_1`   | `mt_sleep`     | `sleep_hours`    | `7.5`    | `hours` | `2026-12-19` | `{"bedtime":"23:30","wake":"07:00"}` | `manual`   | `NULL`                         |
| `ME_id_8`  | `u_1`   | `mt_pushups`   | `pushups_max`    | `15`     | `reps`  | `2026-12-10` | `NULL`                               | `manual`   | `Этап 1`                       | `2026-12-10 19:00:00+03` |
| `ME_id_9`  | `u_1`   | `mt_pushups`   | `pushups_max`    | `18`     | `reps`  | `2026-12-17` | `NULL`                               | `manual`   | `NULL`                         | `2026-12-17 19:00:00+03` |
| `ME_id_10` | `u_1`   | `mt_topics`    | `topics_done`    | `3`      | `count` | `2026-12-10` | `NULL`                               | `computed` | `Архитектура, Pod, Deployment` |
| `ME_id_11` | `u_1`   | `mt_topics`    | `topics_done`    | `5`      | `count` | `2026-12-15` | `NULL`                               | `computed` | `+ Service, Ingress`           |
| `ME_id_12` | `u_1`   | `mt_savings`   | `savings`        | `120000` | `rub`   | `2026-12-01` | `NULL`                               | `computed` | `Ноябрь`                       |
| `ME_id_13` | `u_1`   | `mt_custom_1`  | `guitar_minutes` | `45`     | `min`   | `2026-12-14` | `NULL`                               | `manual`   | `Выучил аккорды`               |

> **Важно:** `metric_key` в `metric_entries` — денормализация. Если пользователь переименует `key` в `metric_types` (маловероятно, но возможно) — нужно обновить и `metric_entries.metric_key`. Альтернатива — не хранить `metric_key` в `metric_entries` вовсе, а джойнить с `metric_types` по `metric_type_id`. Сейчас денормализация, потому что `metric_key` используется в `Goal`, `GoalLink`, событиях `metric.logged` и графиках — везде удобнее строка.

> `date` — дата в TZ пользователя (для `steps`/`sleep_hours` — только дата; для `weight` — дата + время в `meta`).

> `source`: `manual` / `device` / `imported`.

> `meta` — опционально (bedtime/wake, systolic/diastolic, время измерения).

## food-service

**products**:

| id             | user_id | name                | brand    | kcal_per_100g | protein_per_100g | fat_per_100g | carbs_per_100g | ... |
| -------------- | ------- | ------------------- | -------- | ------------- | ---------------- | ------------ | -------------- | --- |
| `P_id_oat`     | `NULL`  | `Овсянка`           | `NULL`   | `68`          | `2.4`            | `1.4`        | `12.0`         | ... |
| `P_id_chicken` | `NULL`  | `Куриная грудка`    | `NULL`   | `165`         | `31.0`           | `3.6`        | `0`            | ... |
| `P_id_rice`    | `NULL`  | `Рис отварной`      | `NULL`   | `130`         | `2.7`            | `0.3`        | `28.0`         | ... |
| `P_id_kfc`     | `u_1`   | `Фастфуд (среднее)` | `Разное` | `280`         | `8.0`            | `14.0`       | `30.0`         | ... |

| ... | fiber_per_100g | default_unit | unit_weight_g | barcode | is_system |
| --- | -------------- | ------------ | ------------- | ------- | --------- |
| ... | `1.7`          | `g`          | `NULL`        | `NULL`  | `true`    |
| ... | `0`            | `g`          | `NULL`        | `NULL`  | `true`    |
| ... | `0.4`          | `g`          | `NULL`        | `NULL`  | `true`    |
| ... | `2.0`          | `g`          | `NULL`        | `NULL`  | `false`   |

> `is_system=true` — общие продукты (`user_id=NULL`). Пользовательские (`user_id=u_1`, `is_system=false`).

> `default_unit`: `g` / `ml` / `piece`; для `piece` — `unit_weight_g` (вес одной штуки).

**recipes**:

| id       | user_id | title               | description | steps                                          | servings | ... |
| -------- | ------- | ------------------- | ----------- | ---------------------------------------------- | -------- | --- |
| `R_id_1` | `u_1`   | `Овсянка с бананом` | `Завтрак`   | `["Залить овсянку кипятком","Добавить банан"]` | `1`      | ... |
| `R_id_2` | `u_1`   | `Курица с рисом`    | `Обед`      | `["Отварить рис","Обжарить курицу"]`           | `1`      | ... |

| ... | kcal_per_serving | protein_per_serving | fat_per_serving | carbs_per_serving | cook_time_min | tags           | image_url |
| --- | ---------------- | ------------------- | --------------- | ----------------- | ------------- | -------------- | --------- |
| ... | `320`            | `10`                | `6`             | `55`              | `10`          | `["t_health"]` | `NULL`    |
| ... | `520`            | `45`                | `12`            | `60`              | `30`          | `["t_health"]` | `NULL`    |

**recipe_ingredients**:

| recipe_id | product_id     | amount_g | note   |
| --------- | -------------- | -------- | ------ |
| `R_id_1`  | `P_id_oat`     | `80`     | `NULL` |
| `R_id_2`  | `P_id_chicken` | `150`    | `NULL` |
| `R_id_2`  | `P_id_rice`    | `200`    | `NULL` |

**rations**:

| id         | user_id | date         | meal_type   | items                                                     | ... |
| ---------- | ------- | ------------ | ----------- | --------------------------------------------------------- | --- |
| `Rat_id_1` | `u_1`   | `2026-12-20` | `breakfast` | `[{"type":"recipe","id":"R_id_1","servings":1}]`          | ... |
| `Rat_id_2` | `u_1`   | `2026-12-20` | `lunch`     | `[{"type":"recipe","id":"R_id_2","servings":1}]`          | ... |
| `Rat_id_3` | `u_1`   | `2026-12-20` | `dinner`    | `[{"type":"product","id":"P_id_chicken","amount_g":150}]` | ... |

| ... | planned_kcal | planned_protein | planned_fat | planned_carbs | status    | created_at               |
| --- | ------------ | --------------- | ----------- | ------------- | --------- | ------------------------ |
| ... | `320`        | `10`            | `6`         | `55`          | `planned` | `2026-12-20 07:00:00+03` |
| ... | `520`        | `45`            | `12`        | `60`          | `planned` | `2026-12-20 07:00:00+03` |
| ... | `248`        | `46`            | `5`         | `0`           | `planned` | `2026-12-20 07:00:00+03` |

> `items` — jsonb-массив `{type: product|recipe, id, amount_g|servings}`. `status`: `planned` / `done` / `skipped`.

**food_entries**:

| id    | user_id | datetime                 | meal_type   | name      | product_id | recipe_id | amount_g | kcal  | protein | fat  | carbs | note     |
| ----- | ------- | ------------------------ | ----------- | --------- | ---------- | --------- | -------- | ----- | ------- | ---- | ----- | -------- |
| `id1` | `u_1`   | `2026-12-19 08:30:00+03` | `breakfast` | `NULL`    | `NULL`     | `R_id_1`  | `NULL`   | `320` | `10`    | `6`  | `55`  | `NULL`   |
| `id2` | `u_1`   | `2026-12-19 13:00:00+03` | `lunch`     | `NULL`    | `NULL`     | `R_id_2`  | `NULL`   | `520` | `45`    | `12` | `60`  | `NULL`   |
| `id3` | `u_1`   | `2026-12-19 19:30:00+03` | `dinner`    | `Фастфуд` | `P_id_kfc` | `NULL`    | `300`    | `840` | `24`    | `42` | `90`  | `Срыв`   |
| `id`  | `u_1`   | `2026-12-18 12:00:00+03` | `lunch`     | `Рыба`    | `NULL`     | `NULL`    | `NULL`   | `550` | `40`    | `15` | `65`  | `Нет id` |

> `product_id` / `recipe_id` / `name` — взаимоисключающие (или `name` вручную без справочника).

> `kcal`, `protein`, `fat`, `carbs` — денормализованы на момент записи (чтобы не пересчитывать при изменении продукта).

**daily_nutrition**:

| user_id | date         | total_kcal | total_protein | total_fat | total_carbs | target_kcal | remaining_kcal |
| ------- | ------------ | ---------- | ------------- | --------- | ----------- | ----------- | -------------- |
| `u_1`   | `2026-12-19` | `1680`     | `79`          | `60`      | `205`       | `2200`      | `520`          |
| `u_1`   | `2026-12-18` | `550`      | `40`          | `15`      | `65`        | `2200`      | `1650`         |

> `target_kcal` — из `profiles.daily_kcal_target`. `remaining_kcal = target_kcal - total_kcal`.

## workout-service

**exercises** (справочник):

| id            | user_id | name           | muscle_group | type         | is_system |
| ------------- | ------- | -------------- | ------------ | ------------ | --------- |
| `E_id_pushup` | `NULL`  | `Отжимания`    | `chest`      | `bodyweight` | `true`    |
| `E_id_pullup` | `NULL`  | `Подтягивания` | `back`       | `bodyweight` | `true`    |
| `E_id_bench`  | `NULL`  | `Жим лёжа`     | `chest`      | `strength`   | `true`    |
| `E_id_squat`  | `NULL`  | `Приседания`   | `legs`       | `bodyweight` | `true`    |

**workouts**:

| id       | user_id | date         | type       | title             | duration_min | note   |
| -------- | ------- | ------------ | ---------- | ----------------- | ------------ | ------ |
| `W_id_1` | `u_1`   | `2026-12-18` | `strength` | `Грудь + трицепс` | `50`         | `NULL` |
| `W_id_2` | `u_1`   | `2026-12-20` | `cardio`   | `Эллипс`          | `30`         | `NULL` |

**workout_exercises**:

| id        | workout_id | exercise_id   | order | note       |
| --------- | ---------- | ------------- | ----- | ---------- |
| `WE_id_1` | `W_id_1`   | `E_id_pushup` | `1`   | `Разминка` |
| `WE_id_2` | `W_id_1`   | `E_id_bench`  | `2`   | `NULL`     |
| `WE_id_3` | `W_id_1`   | `E_id_pushup` | `3`   | `Добивка`  |

**sets**:

| id         | workout_exercise_id | set_number | reps | weight_kg | duration_sec | rpe | note   |
| ---------- | ------------------- | ---------- | ---- | --------- | ------------ | --- | ------ |
| `Set_id_1` | `WE_id_1`           | `1`        | `15` | `NULL`    | `NULL`       | `6` | `NULL` |
| `Set_id_2` | `WE_id_1`           | `2`        | `15` | `NULL`    | `NULL`       | `7` | `NULL` |
| `Set_id_3` | `WE_id_2`           | `1`        | `8`  | `40.0`    | `NULL`       | `8` | `NULL` |
| `Set_id_4` | `WE_id_2`           | `2`        | `8`  | `45.0`    | `NULL`       | `9` | `NULL` |
| `Set_id_5` | `WE_id_3`           | `1`        | `12` | `NULL`    | `NULL`       | `8` | `NULL` |

**activities**:

| id       | user_id | date         | type                | value  | distance_km | duration_min | note   |
| -------- | ------- | ------------ | ------------------- | ------ | ----------- | ------------ | ------ |
| `A_id_1` | `u_1`   | `2026-12-20` | `cardio_elliptical` | `30`   | `NULL`      | `30`         | `NULL` |
| `A_id_2` | `u_1`   | `2026-12-19` | `steps`             | `8500` | `NULL`      | `NULL`       | `NULL` |

> `Activity.value` — для `steps` это шаги, для кардио — минуты. `distance_km` — для бега/ходьбы/велосипеда. `steps` дублируется в `metric_entries(metric_key=steps)` — это нормально: `metric-service` — для графиков/целей, `workout-service` — для тренировочного дневника.

## note-service

**notes**:

| id       | user_id | title                   | content                               | tag_ids                 | pinned  | deleted_at |
| -------- | ------- | ----------------------- | ------------------------------------- | ----------------------- | ------- | ---------- |
| `N_id_1` | `u_1`   | `Номера телефонов`      | `Стоматолог: +7...\nСантехник: +7...` | `["t_home"]`            | `false` | `NULL`     |
| `N_id_2` | `u_1`   | `Идея: трекер привычек` | `...`                                 | `["t_creative"]`        | `true`  | `NULL`     |
| `N_id_3` | `u_1`   | `Сходить к стоматологу` | `Записаться на чистку`                | `["t_home","t_health"]` | `false` | `NULL`     |

> `content` — markdown. `tag_ids` — jsonb-массив. `pinned` — закреплённые заметки. `deleted_at` — soft delete.

**tasks**:

| id       | user_id | title                   | description     | due_date     | due_time | priority | status        | completed_at             | ... |
| -------- | ------- | ----------------------- | --------------- | ------------ | -------- | -------- | ------------- | ------------------------ | --- |
| `T_id_1` | `u_1`   | `Сходить в магазин`     | `Купить курицу` | `2026-12-20` | `18:00`  | `medium` | `todo`        | `NULL`                   | ... |
| `T_id_2` | `u_1`   | `Сделать домашку`       | `По K8s`        | `2026-12-20` | `20:00`  | `high`   | `in_progress` | `NULL`                   | ... |
| `T_id_3` | `u_1`   | `Сходить к стоматологу` | `NULL`          | `2026-12-25` | `NULL`   | `low`    | `todo`        | `NULL`                   | ... |
| `T_id_4` | `u_1`   | `Анализы`               | `Общий`         | `2026-12-15` | `09:00`  | `medium` | `done`        | `2026-12-15 09:30:00+03` | ... |

| ... | tag_ids             | goal_id  | recurrence                       |
| --- | ------------------- | -------- | -------------------------------- |
| ... | `["t_home"]`        | `NULL`   | `NULL`                           |
| ... | `["t_dev","t_k8s"]` | `G_id_3` | `{"freq":"weekly","interval":1}` |
| ... | `["t_health"]`      | `NULL`   | `NULL`                           |
| ... | `["t_health"]`      | `NULL`   | `NULL`                           |

> `recurrence` — jsonb `{freq: "weekly", interval: 1}`.

> `goal_id` — задача может быть частью цели.

> `status`: `todo` / `in_progress` / `done` / `cancelled`.

## education-service

**learning_plans**:

| id        | user_id | title                | description            | tag_id  | goal_id  | status   | created_at               |
| --------- | ------- | -------------------- | ---------------------- | ------- | -------- | -------- | ------------------------ |
| `LP_id_1` | `u_1`   | `Освоить Kubernetes` | `С нуля до продакшена` | `t_k8s` | `G_id_3` | `active` | `2026-11-04 11:05:00+03` |

**topics**:

| id         | plan_id   | title                | description                            | order | status        | ... |
| ---------- | --------- | -------------------- | -------------------------------------- | ----- | ------------- | --- |
| `Top_id_1` | `LP_id_1` | `Архитектура K8s`    | `Control plane, etcd, API server`      | `1`   | `done`        | ... |
| `Top_id_2` | `LP_id_1` | `Pod`                | `Жизненный цикл, probes, resources`    | `2`   | `done`        | ... |
| `Top_id_3` | `LP_id_1` | `Deployment`         | `ReplicaSet, rolling update, rollback` | `3`   | `done`        | ... |
| `Top_id_4` | `LP_id_1` | `Service`            | `ClusterIP, NodePort, LoadBalancer`    | `4`   | `in_progress` | ... |
| `Top_id_5` | `LP_id_1` | `Ingress`            | `Ingress controller, TLS`              | `5`   | `todo`        | ... |
| `Top_id_6` | `LP_id_1` | `ConfigMap / Secret` | `...`                                  | `6`   | `todo`        | ... |

| ... | estimated_hours | actual_hours | started_at               | completed_at             |
| --- | --------------- | ------------ | ------------------------ | ------------------------ |
| ... | `3`             | `4`          | `2026-11-05 09:00:00+03` | `2026-11-06 18:00:00+03` |
| ... | `4`             | `5`          | `2026-11-07 09:00:00+03` | `2026-11-09 18:00:00+03` |
| ... | `4`             | `4`          | `2026-11-10 09:00:00+03` | `2026-11-12 18:00:00+03` |
| ... | `3`             | `1.5`        | `2026-12-15 09:00:00+03` | `NULL`                   |
| ... | `3`             | `0`          | `NULL`                   | `NULL`                   |
| ... | `2`             | `0`          | `NULL`                   | `NULL`                   |

> `status`: `todo` / `in_progress` / `done`. `actual_hours` — сколько реально потрачено.

**lessons**:

| id         | topic_id   | title            | content                        | order | status        | completed_at             |
| ---------- | ---------- | ---------------- | ------------------------------ | ----- | ------------- | ------------------------ |
| `Les_id_1` | `Top_id_2` | `Что такое Pod`  | `Markdown...`                  | `1`   | `done`        | `2026-11-07 18:00:00+03` |
| `Les_id_2` | `Top_id_2` | `Probes`         | `Liveness, readiness, startup` | `2`   | `done`        | `2026-11-08 18:00:00+03` |
| `Les_id_3` | `Top_id_3` | `Rolling Update` | `maxSurge, maxUnavailable`     | `1`   | `done`        | `2026-11-11 18:00:00+03` |
| `Les_id_4` | `Top_id_4` | `ClusterIP`      | `...`                          | `1`   | `in_progress` | `NULL`                   |

**practices**:

| id         | topic_id   | title                       | description       | status | completed_at             | note        |
| ---------- | ---------- | --------------------------- | ----------------- | ------ | ------------------------ | ----------- |
| `Pra_id_1` | `Top_id_2` | `Создать Pod с nginx`       | `kubectl run ...` | `done` | `2026-11-09 17:00:00+03` | `Выполнено` |
| `Pra_id_2` | `Top_id_3` | `Rolling update Deployment` | `...`             | `done` | `2026-11-12 17:00:00+03` | `NULL`      |
| `Pra_id_3` | `Top_id_4` | `Service ClusterIP`         | `...`             | `todo` | `NULL`                   | `NULL`      |

**learning_notes**:

| id        | topic_id   | lesson_id  | user_id | title                    | content            | attachments     |
| --------- | ---------- | ---------- | ------- | ------------------------ | ------------------ | --------------- |
| `LN_id_1` | `Top_id_2` | `Les_id_2` | `u_1`   | `Probes — шпаргалка`     | `## Liveness\n...` | `["file_id_1"]` |
| `LN_id_2` | `Top_id_3` | `NULL`     | `u_1`   | `Rolling update — схема` | `...`              | `["file_id_2"]` |

> `topic_id` / `lesson_id` — nullable (конспект может быть привязан к теме или уроку). `attachments` — jsonb-массив `file_id` (через `file-service`).

## health-service

**health_observations**

| id        | user_id | date         | time    | type             | title           | description                     | severity | tag_ids        |
| --------- | ------- | ------------ | ------- | ---------------- | --------------- | ------------------------------- | -------- | -------------- |
| `HO_id_1` | `u_1`   | `2026-11-12` | `08:00` | `symptom`        | `Насморк`       | `Начался насморк, заложенность` | `3`      | `["t_health"]` |
| `HO_id_2` | `u_1`   | `2026-11-15` | `07:30` | `bowel_movement` | `Стул`          | `Нормальный`                    | `NULL`   | `["t_health"]` |
| `HO_id_3` | `u_1`   | `2026-12-10` | `19:00` | `pain`           | `Головная боль` | `После работы`                  | `6`      | `["t_health"]` |

> `type`: `symptom` / `bowel_movement` / `pain` / `other`. `severity` — 1–10 (nullable). `tag_ids` — jsonb.

**lab_results**:

| id        | user_id | date         | lab_name  | test_name    | value | unit     | ref_min | ref_max | status   | note      | attachment_id |
| --------- | ------- | ------------ | --------- | ------------ | ----- | -------- | ------- | ------- | -------- | --------- | ------------- |
| `LR_id_1` | `u_1`   | `2026-12-15` | `Инвитро` | `Глюкоза`    | `5.1` | `mmol/L` | `3.9`   | `5.6`   | `normal` | `NULL`    | `file_id_3`   |
| `LR_id_2` | `u_1`   | `2026-12-15` | `Инвитро` | `Холестерин` | `6.2` | `mmol/L` | `3.0`   | `5.2`   | `high`   | `Повышен` | `file_id_3`   |
| `LR_id_3` | `u_1`   | `2026-12-15` | `Инвитро` | `Витамин D`  | `18`  | `ng/mL`  | `30`    | `100`   | `low`    | `Дефицит` | `file_id_3`   |

> `status`: `normal` / `low` / `high` / `critical`. `attachment_id` — скан анализа (через `file-service`).

**health_documents**:

| id        | user_id | date         | title                  | description                                            | attachment_id | doctor_name    |
| --------- | ------- | ------------ | ---------------------- | ------------------------------------------------------ | ------------- | -------------- |
| `HD_id_1` | `u_1`   | `2026-12-16` | `Назначение терапевта` | `Витамин D 2000 ME/день, повторный анализ через 3 мес` | `file_id_4`   | `Иванова А.А.` |

**medications**

| id         | user_id | name         | dosage    | frequency      | start_date   | end_date     | note        | status   |
| ---------- | ------- | ------------ | --------- | -------------- | ------------ | ------------ | ----------- | -------- |
| `Med_id_1` | `u_1`   | `Витамин D3` | `2000 ME` | `1 раз в день` | `2026-12-16` | `2027-03-16` | `После еды` | `active` |

**medication_logs**:

| id        | medication_id | datetime                 | taken  | note   |
| --------- | ------------- | ------------------------ | ------ | ------ |
| `ML_id_1` | `Med_id_1`    | `2026-12-20 09:00:00+03` | `true` | `NULL` |

## finance-service

**accounts**:

| id         | user_id | name                 | type        | currency | balance   | is_active |
| ---------- | ------- | -------------------- | ----------- | -------- | --------- | --------- |
| `Acc_id_1` | `u_1`   | `Тинькофф карта`     | `card`      | `RUB`    | `5000.00` | `true`    |
| `Acc_id_2` | `u_1`   | `Наличные`           | `cash`      | `RUB`    | `1000.00` | `true`    |
| `Acc_id_3` | `u_1`   | `Накопительный счёт` | `savings`   | `RUB`    | `0.00`    | `true`    |
| `Acc_id_4` | `u_1`   | `Брокерский счёт`    | `brokerage` | `RUB`    | `0.00`    | `true`    |

> `balance` — computed из транзакций (или вручную для `brokerage`/`crypto`). `type`: `cash` / `card` / `bank` / `brokerage` / `crypto` / `savings`.

**categories**:

| id                 | user_id | name         | type      | parent_id     | icon         | color   | is_system | created_at               |
| ------------------ | ------- | ------------ | --------- | ------------- | ------------ | ------- | --------- | ------------------------ |
| `Cat_id_food`      | `NULL`  | `Еда`        | `expense` | `NULL`        | `utensils`   | #ff9800 | `true`    | `2026-10-01 00:00:00+03` |
| `Cat_id_fastfood`  | `NULL`  | `Фастфуд`    | `expense` | `Cat_id_food` | `burger`     | #ff5722 | `true`    | `2026-10-01 00:00:00+03` |
| `Cat_id_salary`    | `NULL`  | `Зарплата`   | `income`  | `NULL`        | `briefcase`  | #4caf50 | `true`    | `2026-10-01 00:00:00+03` |
| `Cat_id_transport` | `NULL`  | `Транспорт`  | `expense` | `NULL`        | `bus`        | #2196f3 | `true`    | `2026-10-01 00:00:00+03` |
| `Cat_id_savings`   | `u_1`   | `Накопления` | `expense` | `NULL`        | `piggy-bank` | #2e7d32 | `false`   | `2026-11-10 14:05:00+03` |

> `parent_id` — иерархия (Фастфуд → Еда). `is_system=true` — общие категории (`user_id=NULL`). Пользовательские — `user_id=u_1`.

**transactions**:

| id        | user_id | account_id | category_id        | type       | amount      | currency | date         | description             | ... |
| --------- | ------- | ---------- | ------------------ | ---------- | ----------- | -------- | ------------ | ----------------------- | --- |
| `Tr_id_1` | `u_1`   | `Acc_id_1` | `Cat_id_salary`    | `income`   | `150000.00` | `RUB`    | `2026-12-05` | `Зарплата`              | ... |
| `Tr_id_2` | `u_1`   | `Acc_id_1` | `Cat_id_fastfood`  | `expense`  | `850.00`    | `RUB`    | `2026-12-19` | `Бургер + картошка`     | ... |
| `Tr_id_3` | `u_1`   | `Acc_id_1` | `NULL`             | `transfer` | `30000.00`  | `RUB`    | `2026-12-06` | `Перевод на накопления` | ... |
| `Tr_id_4` | `u_1`   | `Acc_id_1` | `Cat_id_transport` | `expense`  | `1200.00`   | `RUB`    | `2026-12-18` | `Такси`                 | ... |

| ... | counterparty     | transfer_to_account_id | tag_ids                 |
| --- | ---------------- | ---------------------- | ----------------------- |
| ... | `ООО Ромашка`    | `NULL`                 | `["t_fin"]`             |
| ... | `Вкусно и точка` | `NULL`                 | `["t_fin","t_health"]`  |
| ... | `NULL`           | `Acc_id_3`             | `["t_fin","t_savings"]` |
| ... | `Яндекс.Такси`   | `NULL`                 | `["t_fin"]`             |

> `type`: `income` / `expense` / `transfer`. Для `transfer` — `category_id=NULL`, `transfer_to_account_id` заполнен. `tag_ids` — jsonb (позволяет кросс-доменные инсайты: «траты на фастфуд в недели без сна»).

**budgets**:

| id         | user_id | category_id       | period    | amount     | start_date   | end_date     |
| ---------- | ------- | ----------------- | --------- | ---------- | ------------ | ------------ |
| `Bud_id_1` | `u_1`   | `Cat_id_food`     | `monthly` | `30000.00` | `2026-12-01` | `2026-12-31` |
| `Bud_id_2` | `u_1`   | `Cat_id_fastfood` | `monthly` | `5000.00`  | `2026-12-01` | `2026-12-31` |

## file-service

**files**:

| id          | user_id | file_key                         | file_name            | mime_type         | size_bytes |
| ----------- | ------- | -------------------------------- | -------------------- | ----------------- | ---------- |
| `file_id_1` | `u_1`   | `u_1/2026/11/ln_1_probes.png`    | `probes.png`         | `image/png`       | `245760`   |
| `file_id_2` | `u_1`   | `u_1/2026/11/ln_2_rolling.png`   | `rolling.png`        | `image/png`       | `180224`   |
| `file_id_3` | `u_1`   | `u_1/2026/12/lab_2026-12-15.pdf` | `lab_2026-12-15.pdf` | `application/pdf` | `1048576`  |
| `file_id_4` | `u_1`   | `u_1/2026/12/doc_terapevt.pdf`   | `doc_terapevt.pdf`   | `application/pdf` | `524288`   |

**attachments**:

| id         | file_id     | entity_type       | entity_id |
| ---------- | ----------- | ----------------- | --------- |
| `Att_id_1` | `file_id_1` | `learning_note`   | `LN_id_1` |
| `Att_id_2` | `file_id_2` | `learning_note`   | `LN_id_2` |
| `Att_id_3` | `file_id_3` | `lab_result`      | `LR_id_1` |
| `Att_id_4` | `file_id_3` | `lab_result`      | `LR_id_2` |
| `Att_id_5` | `file_id_3` | `lab_result`      | `LR_id_3` |
| `Att_id_6` | `file_id_4` | `health_document` | `HD_id_1` |

> Один файл может быть привязан к нескольким сущностям (скан анализа → 3 `LabResult`). `entity_type` / `entity_id` — полиморфная привязка.

---

## Сквозные таблицы (shared)

### outbox (в каждом сервисе)

| id     | event_id    | topic                | payload                                                                                                      | status      | created_at               | published_at             |
| ------ | ----------- | -------------------- | ------------------------------------------------------------------------------------------------------------ | ----------- | ------------------------ | ------------------------ |
| `ob_1` | `ev_01J...` | `metric.logged`      | `{"entry_id":"ME_id_4","metric_key":"weight","value":124.2,"unit":"kg","date":"2026-12-15","user_id":"u_1"}` | `published` | `2026-12-15 08:05:00+03` | `2026-12-15 08:05:01+03` |
| `ob_2` | `ev_01J...` | `food.entry.created` | `{"entry_id":"FE_id_3","user_id":"u_1","date":"2026-12-19","kcal":840,"meal_type":"dinner"}`                 | `published` | `2026-12-19 19:35:00+03` | `2026-12-19 19:35:01+03` |

> `event_id` — uuid v7 (сортируемый по времени). `status`: `pending` / `published` / `failed`. Релей: `SELECT ... FOR UPDATE SKIP LOCKED`.

### consumer_inbox (в каждом консьюмере)

| consumer_name                  | event_id    | processed_at             |
| ------------------------------ | ----------- | ------------------------ |
| `goal-service/progress-recalc` | `ev_01J...` | `2026-12-15 08:05:02+03` |
| `habit-service/computed-food`  | `ev_01J...` | `2026-12-19 19:35:02+03` |

> Unique: `(consumer_name, event_id)`. TTL 7 дней (фоновый job чистит).

### processed_event_ids (альтернатива inbox, TTL 7 дней)

| event_id    | consumer       | processed_at             |
| ----------- | -------------- | ------------------------ |
| `ev_01J...` | `goal-service` | `2026-12-15 08:05:02+03` |

## Сценарии: как всё связано

### Сценарий 1: «Похудеть на 30 кг»

```
Теги: t_health (Здоровье) ← t_weight (Похудение)
│
├── Goal G_id_1 (metric_key=weight, start=130, target=100, direction=down)
│   ├── tag_ids: [t_weight, t_health]
│   ├── Milestones: M_id_1 (125, achieved), M_id_2 (120, in_progress), M_id_3 (115, pending)
│   ├── GoalLinks:
│   │   ├── metric weight (weight=1.0, auto_close=true)
│   │   ├── habit H_id_steps (weight=0.3)
│   │   ├── habit H_id_food (weight=0.3)
│   │   └── habit H_id_weigh (weight=0.4)
│   ├── Habit H_id_steps (quantitative, 8000 steps, daily, goal_id=G_id_1)
│   ├── Habit H_id_food (computed, food.entry.created, daily, goal_id=G_id_1)
│   ├── Habit H_id_weigh (computed, metric.logged weight, weekly, goal_id=G_id_1)
│   ├── MetricEntry ME_id_1..4 (weight 130 → 127.8 → 125 → 124.2)
│   ├── FoodEntry FE_id_1..4 (дневник питания)
│   └── Ration Rat_id_1..3 (план на день)
│
└── Goal G_id_2 (metric_key=pushups_max, start=5, target=50, direction=up)
    ├── tag_ids: [t_pushups, t_health]
    ├── Milestones: M_id_4 (10, achieved), M_id_5 (20, in_progress)
    ├── GoalLinks: metric pushups_max (1.0), habit H_id_pushups (1.0)
    ├── Habit H_id_pushups (binary, 3/week, goal_id=G_id_2)
    ├── MetricEntry ME_id_8..9 (pushups_max 15 → 18)
    └── Workout W_id_1 → WE_id_1..3 → Set_id_1..5 (факт тренировки)
```

**Как считается прогресс `G_id_1`:**

- `current_value` = последний `weight` = `124.2`
- `progress_pct` = `(130 - 124.2) / (130 - 100) = 5.8 / 30 = 19.3%`
- `trend_7d` = slope по последним 7 точкам `weight`
- `status` = `on_track` / `behind` / `ahead` — сравнение с линейным трендом к дедлайну

**Как работает computed-привычка `H_id_food`:**

1. Пользователь добавил `FoodEntry FE_id_3` → `food-service` пишет в outbox `food.entry.created`.
2. `habit-service` читает событие, проверяет `condition: count(food_entry) >= 1 per day` → да.
3. Upsert `HabitLog(habit_id=H_id_food, date=2026-12-19, done=true, source=computed)`.
4. `habit-service` публикует `habit.completed` → `goal-service` пересчитывает прогресс `G_id_1` (если `H_id_food` в `goal_links`).

### Сценарий 2: «Освоить K8s» (обучение + цель + теги)

```
Теги: t_dev (Развитие) ← t_k8s (Kubernetes)
│
├── Goal G_id_3 (metric_key=topics_done, start=0, target=20, direction=up)
│   ├── tag_ids: [t_k8s, t_dev]
│   ├── Milestones: M_id_6 (5 topics, in_progress), M_id_7 (8 topics, pending)
│   ├── GoalLinks: metric topics_done (1.0, auto_close=true)
│   └── MetricEntry ME_id_10..11 (topics_done 3 → 5)
│
├── LearningPlan LP_id_1 (goal_id=G_id_3, tag_id=t_k8s)
│   ├── Topic Top_id_1 (Архитектура, done)
│   ├── Topic Top_id_2 (Pod, done)
│   │   ├── Lesson Les_id_1 (Что такое Pod, done)
│   │   ├── Lesson Les_id_2 (Probes, done)
│   │   ├── Practice Pra_id_1 (Создать Pod, done)
│   │   └── LearningNote LN_id_1 (Probes — шпаргалка) → Attachment Att_id_1 → File file_id_1
│   ├── Topic Top_id_3 (Deployment, done)
│   │   ├── Lesson Les_id_3 (Rolling Update, done)
│   │   ├── Practice Pra_id_2 (Rolling update, done)
│   │   └── LearningNote LN_id_2 (Rolling update — схема) → Attachment Att_id_2 → File file_id_2
│   ├── Topic Top_id_4 (Service, in_progress)
│   │   ├── Lesson Les_id_4 (ClusterIP, in_progress)
│   │   └── Practice Pra_id_3 (Service ClusterIP, todo)
│   └── Topic Top_id_5..6 (Ingress, ConfigMap/Secret, todo)
│
└── Task T_id_2 (Домашнее задание, goal_id=G_id_3, recurrence weekly)
```

**Как считается прогресс `G_id_3`:**

- `topics_done` = `5` (из `MetricEntry ME_id_11`) — или computed из `count(topics where status=done)` = 3 (Top_id_1..3) + 2 (Top_id_4 in_progress? нет) = 3. Тут важный момент: **`topics_done` — ручная метрика**, которую пользователь обновляет сам (или computed из `education.topic.completed` — в этапе 3). В примере `ME_id_10=3` (3 темы done), `ME_id_11=5` (добавили Service и Ingress — но Ingress ещё todo, так что это скорее «запланировано»; для консистентности лучше `topics_done=3`).
- `progress_pct` = `(5 - 0) / (20 - 0) = 25%` (или 15% при 3).

### Сценарий 3: «Просто привычка» (без цели)

```
Habit H_id_guitar (binary, 1/week, goal_id=NULL)
├── tag_ids: [t_guitar, t_creative]
├── HabitLog HL_id_5 (2026-12-14, done=true, manual, "Выучил аккорды")
└── HabitStreak: current=1 (неделя), longest=3
```

> Привычка **не привязана к цели** (`goal_id=NULL`), но имеет теги.
> Она не участвует в `goal_links`, но видна на дашборде в виджете привычек и в фильтре по тегу `t_creative` / `t_guitar`.

### Сценарий 4: «Просто заметка» / «Заметка + тег»

```
Note N_id_1 (Номера телефонов)
├── tag_ids: [t_home]
└── (без привычки, без цели)

Note N_id_3 (Сходить к стоматологу)
├── tag_ids: [t_home, t_health]
└── Task T_id_3 (Записаться к стоматологу, due_date=2026-12-25, tag_ids=[t_health])
    └── (без привычки, без цели)
```

### Сценарий 5: «Тренировки» (workout + метрики + цель)

```
Goal G_id_2 (pushups_max, target=50)
├── GoalLink: metric pushups_max (1.0)
├── GoalLink: habit H_id_pushups (1.0)
├── Habit H_id_pushups (binary, 3/week)
│   └── HabitLog HL_id_4 (2026-12-18, done=true, "3x15")
├── MetricEntry ME_id_8..9 (pushups_max 15 → 18)
└── Workout W_id_1 (2026-12-18, strength, "Грудь + трицепс")
    ├── WorkoutExercise WE_id_1 (E_id_pushup, order=1)
    │   ├── Set Set_id_1 (15 reps, rpe=6)
    │   └── Set Set_id_2 (15 reps, rpe=7)
    ├── WorkoutExercise WE_id_2 (E_id_bench, order=2)
    │   ├── Set Set_id_3 (8 reps, 60kg, rpe=8)
    │   └── Set Set_id_4 (8 reps, 65kg, rpe=9)
    └── WorkoutExercise WE_id_3 (E_id_pushup, order=3)
        └── Set Set_id_5 (12 reps, rpe=8)
```

> `Workout` → `WorkoutExercise` → `Set` — факт тренировки.

> `MetricEntry(pushups_max)` — максимальное значение за подход (обновляется вручную или computed из `Set` в этапе 3).

> `HabitLog` — отметка «сделал привычку». `Goal` — прогресс по `pushups_max`.

### Сценарий 6: «Финансы» (цель + счета + транзакции + теги)

```
Goal G_id_4 (savings, start=0, target=1_000_000, direction=up)
├── tag_ids: [t_savings, t_fin]
├── Milestone M_id_8 (300 000, in_progress)
├── GoalLink: metric savings (1.0, auto_close=true)
├── MetricEntry ME_id_12..13 (savings 120 000)
├── Account Acc_id_3 (savings, balance=120 000)
├── Transaction Tr_id_3 (transfer 30 000, Acc_id_1 → Acc_id_3, tag_ids=[t_fin,t_savings])
└── Budget Bud_id_1 (Еда, 30 000/мес), Bud_id_2 (Фастфуд, 5 000/мес)
```

> `savings` — метрика, которую пользователь обновляет вручную (или computed из `Account.balance` для `type=savings` в этапе 3).

> `Transaction(type=transfer)` — перевод на накопительный счёт. `Budget` — лимит на категорию.
