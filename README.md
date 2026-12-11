# Life book

Слоганы (надо подумать, как получше):

> Вся жизнь в одном приложении
> 1 жизнь -- 1 приложение
> Развитие = ежедневная рутина, трекер = ...
> Переходим от "хочу" к "делаю" с приложением ...

Идея -- трекер жизни + инсайты

## Хотелки:

**Здоровье**: вес, питание, тренировки, сон, анализы
**Развитие**: обучение, чтение, навыки  
**Финансы**: доходы, расходы, накопления, инвестиции
**Отношения**: семья, друзья, социальные контакты  
**Быт**: задачи, покупки, дом  
**Творчество**: хобби, проекты, идеи  
**Карьера**: работа, проекты, цели

- Цели и задачи
    - Формирование целей и задач на жизнь или период.
    - Пример -- похудеть на 30 кг (задача -- похудеть на 5 кг за месяц), отучиться в автошколе итд
- Привычки
    - заведение привычек, отмечаем какие-нибудь мелки цели -- что-нибудь в духе "поиграть на гитаре", "почитать Х
      страниц книги" итд
- Еда
    - если есть рацион -- скидывает меню, что съесть сегодня (с разбивкой на завтрак/обед/ужин/перекус)
    - после приема пищи или вконце дня ввожу, что съел (нужно для ведения дневника питания + подсчета и графика
      калорий + формирования рациона)
- Тренировки
    - количество шагов в день -- записываю, сколько прошел в день
    - тренировки в зале -- кардио (элипс), силовая (на грудь, на плечи, на ноги, на спину)
    - отдельно трекер для подтягиваний и отжиманий -- здесь же программа по увеличению кол-ва + отмечание, сколько
      отжался
- Заметки
    - что хорошо было бы сделать (записал, чтоб не забыть). Пример -- "сходить к стоматологу"
    - обычная заметка вида "номера телефонов"
    - просто какие-то произвольные мысли/идеи
- Задачи
    - например "сходить в магазин", "проверить задания"
- Сон
    - в приложении отмечать, когда лег и когда встал
- Обучение
    - можно самому расписать план обучения. Например, "Освоить кубернетис" -> темы "1. Архитектура, 2. Первый
      Под, ...."
    - здесь же конспект для себя с картинками, рисунками, кодом итд итп
    - мб отдельный блок с задачами--ответами (не знаю)
- Здоровье
    - мб всякие результаты анализов
    - всякие штуки, которые прописывает врач
    - какие-нибудь наблюдения за собой (банально даже в какое время и сколько раз в неделю ходил в туалет по-большому,
      когда начался насморк)
- Финансы
    - приход/расход/сколько отложил/сколько в инвестициях итд итп
    - на что потратил -- например, фастфуд ожидания/реальность итд
- Уведомления
    - чтобы не забыть отметить (шаги, еда)
    - если какая-то задача с дедлайном (сдать Х до ...)
    - если вот в еде задан рацион -- каждое утро скидывать меню на сегодня
    - в конце недели резюме и статистика, что сколько сделано итд (мб как-то что-то надо подкорректировать)
- История (аудит)
- Инсайты
    - «Ты срываешься на фастфуд по вечерам пятницы — 4 из 5 недель».
    - «Твой вес стабилен 3 недели, хотя шаги растут — возможно, стоит добавить силовые».
    - «Ты пропускаешь привычку “читать” по выходным — 80% пропусков приходится на сб/вс».
    - «Прогресс по K8s замедлился: 2 темы за 3 недели, а план был 1 тема/неделю».
- Ритуалы
    - Утренний ритуал: «что сегодня по плану» — задачи на день, рацион на день (если задан), напоминания, что вчера не
      отмечено.
    - Вечерний ритуал: «что сегодня сделал» — быстрый ввод шагов, еды, привычек, сна; отметка «день закрыт».
    - Недельный ритуал: «итоги недели» — прогресс по целям, streak'и, что сработало/нет, предложение скорректировать.
- Семья
    - ...
- Фото-альбом
- Фотки отпуска
- ...

**Онбординг**:

- При регистрации — выбор «сфер жизни» (здоровье, финансы, обучение, хобби, семья) → генерация стартовых тегов и
  шаблонов целей/привычек (например, «Похудеть», «Читать 20 страниц», «Откладывать 10%»).
- Пустой дашборд — с подсказками «создай первую цель», «добавь привычку».

**Настройк приватности**:

- Шаринг целей с семьёй
- Публичные прогресс-бары
  Для MVP — нет, но в модели данных заложим visibility (private/public/shared)

**Gateway**:

- Точка входа, JWT, роутинг, rate-limit
- BFF для дашбордов

## Функциональные требования

### Слой 1: Домены (что храним)

| Домен          | Сущности                                              | Сервис            |
|----------------|-------------------------------------------------------|-------------------|
| Идентичность   | User, Profile, Settings                               | user-service      |
| Теги           | Tag, EntityTag                                        | tag-service       |
| Цели           | Goal, Milestone                                       | goal-service      |
| Привычки       | Habit, HabitLog, Streak (computed)                    | habit-service     |
| Метрики        | MetricType, MetricEntry (вес, обхват, шаги, сон, ...) | metric-service    |
| Еда            | FoodEntry, Product, Meal, Recipe, Ration              | food-service      |
| Тренировки     | Workout, WorkoutExercise, Exercise, Set, Activity     | workout-service   |
| Заметки/задачи | Note, Task, TagLink, Attachment                       | note-service      |
| Обучение       | LearningPlan, Topic, Lesson, Practice, LearningNote   | education-service |
| Здоровье       | HealthObservation, LabResult                          | health-service    |
| Финансы        | Account, Transaction, Category, Budget                | finance-service   |
| Файлы          | File, Attachment                                      | file-service      |

**Идентичность** (`user-service`):

- **User** — учётная запись для аутентификации.
    - `id` (uuid), `email` (unique), `password_hash` (bycrypt), `email_verified` (
      bool), `created_at`, `updated_at`, `last_login_at`, `status` (
      active/blocked/deleted), `users.role` (`user` | `admin` | `support`, `CHECK`, default `user`),`users.blocked_at` (
      timestamptz, nullable), `blocked_reason` (text, nullable), `blocked_by` (uuid → `users.id`,
      nullable), `last_seen_at` (timestamptz, nullable).
    - partial index `WHERE role != 'user'`.
    - Связи: 1:1 с Profile, 1:N с Settings.
- **Profile** — публичные и физические данные пользователя.
    - `user_id` (PK/FK), `display_name`, `avatar_url`, `birth_date`, `sex` (
      male/female/other), `height_cm`, `timezone` (IANA, напр. `Europe/Moscow`), -- здесь критичен — от него зависят
      «день» для привычек, еды, сна `locale`, `daily_kcal_target` (nullable — может быть в goal), `ideal_weight_kg` (
      nullable — ввод или расчёт), `activity_level` (sedentary/light/moderate/active).
    - Связи: 1:1 с User.
- **Settings** — настройки приложения.
    - `user_id` (PK/FK), `notifications_enabled`, `notification_channels` (
      jsonb: `{telegram: bool, push: bool, email: bool}`), `telegram_chat_id`, `ritual_morning_time`, `ritual_evening_time`, `ritual_weekly_day`, `units` (
      metric/imperial), `theme`, `privacy_default` (private/public/shared).
    - Связи: 1:1 с User.

**Теги** (`tag-service`):

- **Tag** — сфера жизни / метка для группировки.
    - `id`, `user_id`, `name`, `slug`, `color`, `icon`, `parent_id` (nullable — иерархия), `is_system` (bool — стартовые
      теги), `sort_order`, `created_at`, `updated_at`.
    - Связи: 1:N с EntityTag; N:1 с Tag (self, через parent_id).
- **EntityTag** — связь тега с сущностью любого сервиса.
    - `id`, `tag_id`, `user_id`, `entity_type` (`goal`/`habit`/`note`/`task`/`food_entry`/`workout`/`transaction`/`lab_result`/...), `entity_id`, `created_at`.
    - Unique: `(tag_id, entity_type, entity_id)`.
    - Индексы: `(user_id, entity_type)` — для «все сущности типа X пользователя»; `(entity_type, entity_id)` — для «теги
      сущности Y».
    - Связи: N:1 с Tag.

**Цели** (`goal-service`):

- **Goal** — измеримая долгосрочная цель.
    - `id`, `user_id`, `title`, `description`, `tag_id` (или `tag_ids`), `metric_key` (
      напр. `weight`, `pushups_max`, `topics_done`, `savings`), `direction` (`down`/`up`/`maintain`), `start_value` (
      numeric), `target_value` (numeric), `unit` (kg, reps, count, rub), `deadline` (
      date), `status` (`active`/`achieved`/`overdue`/`archived`/`paused`), `progress_pct` (computed,
      кэш), `created_at`, `updated_at`.
    - Связи: 1:N с Milestone; N:M с Habit (через `goal_links`); N:M с MetricEntry (через `metric_key`, не FK).
- **Milestone** — этап цели.
    - `id`, `goal_id`, `title`, `target_value` (numeric), `deadline` (
      date), `status` (`pending`/`in_progress`/`achieved`/`overdue`/`extended`), `original_deadline` (для аудита
      продлений), `extended_count`, `achieved_at` (nullable).
    - Связи: N:1 с Goal.
- **GoalLink** — связь цели с источниками прогресса (привычка/метрика).
    - `id`, `goal_id`, `source_type` (`habit`/`metric`), `source_id` (habit_id или metric_key), `weight` (numeric,
      вклад — если источников несколько), `auto_close_milestone` (bool).
    - Связи: N:1 с Goal.

**Привычки** (`habit-service`):

- **Habit** — регулярное действие.
    - `id`, `user_id`, `title`, `description`, `tag_id`, `type` (`binary`/`quantitative`/`computed`), `target_value` (
      numeric, для quantitative — напр. 8000), `unit` (steps, pages,
      min), `frequency` (`daily`/`weekly`/`custom`), `frequency_config` (jsonb: `{days: [1,3,5]}` для
      custom, `{times_per_week: 3}` для weekly), `computed_source` (
      jsonb: `{service: "food", event: "food.entry.created"}` для computed), `goal_id` (nullable — если привязана к
      цели), `start_date`, `end_date` (nullable), `status` (`active`/`archived`), `created_at`.
    - Связи: 1:N с HabitLog; N:1 с Goal (опционально).
- **HabitLog** — отметка выполнения привычки за день.
    - `id`, `habit_id`, `user_id`, `date` (date в TZ пользователя), `value` (numeric — для quantitative, напр.
      8500), `done` (bool), `source` (`manual`/`computed`/`imported`), `note` (nullable), `created_at`, `updated_at`.
      Unique: `(habit_id, date)`.
    - Связи: N:1 с Habit.
- **HabitStreak** — кэш streak'а (можно computed, но для быстрого дашборда — materialized).
    - `habit_id`, `current_streak` (int), `longest_streak` (int), `last_done_date`, `updated_at`.
    - Связи: 1:1 с Habit.

Типы:

- binary: «облиться водой» (да/нет).
- quantitative: «8000 шагов», «прочитать 20 страниц».
- computed: «записать еду» (авто), «взвеситься» (авто, если есть MetricEntry за день).
- scheduled: «взвешиваться раз в неделю», «уборка по субботам».

Computed-привычка имеет `computed_source: {service, event, condition}`.
`habit-service` подписан на событие, проверяет `condition` (напр. `count(food_entry) >= 1 за день`), и делает
upsert `HabitLog(done=true, source=computed)`.
Идемпотентность — по `event_id`. Если условие не выполнено — ничего не делает (не сбрасывает `done`, если уже true)

**Метрики** (`metric-service`):

- **MetricType** — справочник типов метрик.
- **MetricEntry** — запись значения.

| Что                   | Сервис           | Сущность          | `metric_key` / тип |
|-----------------------|------------------|-------------------|--------------------|
| Вес                   | `metric-service` | MetricEntry       | `weight`           |
| Обхват талии          | `metric-service` | MetricEntry       | `waist`            |
| Обхват груди          | `metric-service` | MetricEntry       | `chest`            |
| Шаги                  | `metric-service` | MetricEntry       | `steps`            |
| Сон (часы)            | `metric-service` | MetricEntry       | `sleep_hours`      |
| Давление (систола)    | `metric-service` | MetricEntry       | `bp_systolic`      |
| Давление (диастола)   | `metric-service` | MetricEntry       | `bp_diastolic`     |
| Пульс                 | `metric-service` | MetricEntry       | `pulse`            |
| Глюкоза (дома)        | `metric-service` | MetricEntry       | `glucose`          |
| Настроение            | `metric-service` | MetricEntry       | `mood`             |
| Энергия               | `metric-service` | MetricEntry       | `energy`           |
| Отжимания (макс)      | `metric-service` | MetricEntry       | `pushups_max`      |
| Подтягивания (макс)   | `metric-service` | MetricEntry       | `pullups_max`      |
| Бег (дистанция)       | `metric-service` | MetricEntry       | `run_distance_km`  |
| Бег (время)           | `metric-service` | MetricEntry       | `run_time_min`     |
| Глюкоза (лаборатория) | `health-service` | LabResult         | —                  |
| Биохимия, гормоны     | `health-service` | LabResult         | —                  |
| Насморк, туалет, боль | `health-service` | HealthObservation | —                  |

```go
type MetricEntry struct {
    ID        uuid.UUID
    UserID    uuid.UUID
    MetricKey string    // "weight", "steps", "sleep_hours", ...
    Value     float64
    Unit      string    // "kg", "steps", "hours", "mmHg"
    Date      time.Time // дата в TZ пользователя (только дата или datetime)
    Meta      jsonb     // опционально: {bedtime, wake, systolic, diastolic, ...}
    Source    string    // "manual" | "device" | "imported"
    Note      string
    CreatedAt time.Time
    UpdatedAt time.Time
}

type MetricType struct {
    Key            string    // "weight"
    Name           string    // "Вес"
    Unit           string    // "kg"
    ValueType      string    // "number" | "integer" | "json"
    Aggregation    string    // "last" | "sum" | "avg" | "min" | "max"
    Direction      string    // "down" | "up" | "neutral" -- вес — вниз, отжимания — вверх, настроение — нейтрально
    NormalMin      *float64  // опционально
    NormalMax      *float64
    IsSystem       bool
}
```

Пользователь может добавить свой `MetricType` (`is_system=false`), но не может переопределить системный:

| key             | name                | unit   | value_type | aggregation | direction |
|-----------------|---------------------|--------|------------|-------------|-----------|
| weight          | Вес                 | kg     | number     | last        | down      |
| waist           | Обхват талии        | cm     | number     | last        | down      |
| chest           | Обхват груди        | cm     | number     | last        | neutral   |
| steps           | Шаги                | steps  | integer    | sum         | up        |
| sleep_hours     | Сон                 | hours  | number     | avg         | up        |
| bp_systolic     | Давление (систола)  | mmHg   | integer    | last        | neutral   |
| bp_diastolic    | Давление (диастола) | mmHg   | integer    | last        | neutral   |
| pulse           | Пульс               | bpm    | integer    | avg         | neutral   |
| glucose         | Глюкоза (дома)      | mmol/L | number     | last        | neutral   |
| mood            | Настроение          | 1-10   | integer    | avg         | up        |
| energy          | Энергия             | 1-10   | integer    | avg         | up        |
| pushups_max     | Отжимания (макс)    | reps   | integer    | max         | up        |
| pullups_max     | Подтягивания (макс) | reps   | integer    | max         | up        |
| run_distance_km | Бег (дистанция)     | km     | number     | sum         | up        |
| run_time_min    | Бег (время)         | min    | number     | sum         | down      |

**Еда** (`food-service`):

- **Product** — справочник продуктов.
    - `id`, `user_id` (nullable — для системных/общих), `name`, `brand` (
      nullable), `kcal_per_100g`, `protein_per_100g`, `fat_per_100g`, `carbs_per_100g`, `fiber_per_100g` (
      nullable), `default_unit` (g/ml/piece), `unit_weight_g` (для piece — вес одной штуки), `barcode` (
      nullable), `is_system` (bool), `created_at`.
    - Связи: N:M с Recipe (через `recipe_ingredients`); 1:N с FoodEntry (через `product_id` nullable).
- **Recipe** — рецепт.
    - `id`, `user_id` (nullable для системных), `title`, `description`, `steps` (jsonb или
      markdown), `servings`, `kcal_per_serving`, `protein_per_serving`, `fat_per_serving`, `carbs_per_serving`,
      `cook_time_min`, `tags` (jsonb или tag_ids), `image_url`, `created_at`.
    - Связи: N:M с Product (через `recipe_ingredients`); 1:N с FoodEntry (через `recipe_id` nullable).
- **RecipeIngredient** — ингредиент рецепта.
    - `recipe_id`, `product_id`, `amount_g`, `note`.
    - Связи: N:1 с Recipe, N:1 с Product.
- **Ration** — рацион/план питания на день (то, что «скидывает меню»).
    - `id`, `user_id`, `date`, `meal_type` (`breakfast`/`lunch`/`dinner`/`snack`), `items` (jsonb:
      список `{product_id|recipe_id, amount_g}`), `planned_kcal`, `planned_protein`, `planned_fat`,
      `planned_carbs`, `status` (`planned`/`done`/`skipped`), `created_at`.
    - Связи: N:1 с User (логически); N:M с Product/Recipe (через `items` jsonb).
- **FoodEntry** — факт приёма пищи (дневник, что съедено).
    - `id`, `user_id`, `datetime`, `meal_type` (`breakfast`/`lunch`/`dinner`/`snack`), `name` (текст, если без
      product/recipe), `product_id` (nullable), `recipe_id` (nullable), `amount_g` (
      nullable), `kcal`, `protein`, `fat`, `carbs`, `note` (nullable), `created_at`, `updated_at`.
    - Связи: N:1 с Product/Recipe (nullable); N:1 с Ration (nullable — если запись «по плану»).
- **DailyNutrition** — дневная агрегация (computed или materialized).
    - `user_id`, `date`, `total_kcal`, `total_protein`, `total_fat`, `total_carbs`, `target_kcal`, `remaining_kcal`.
    - Связи: computed из FoodEntry + Profile.daily_kcal_target.

Ration.items:

```json
[
  {
    "type": "product",
    "id": "uuid",
    "amount_g": 150
  },
  {
    "type": "recipe",
    "id": "uuid",
    "servings": 1
  }
]
```

**Тренировки** (`workout-service`):

- **Activity** — активность (шаги, кардио).
    - `id`, `user_id`, `date`, `type` (`steps`/`cardio_elliptical`/`run`/`walk`/`cycle`), `value` (numeric — шаги или
      минуты), `distance_km` (nullable), `duration_min` (nullable), `note`, `created_at`.
    - Связи: N:1 с User.
- **Workout** — силовая/структурированная тренировка.
    - `id`, `user_id`, `date`, `type` (`strength`/`cardio`/`hiit`/`flexibility`), `title` (напр. «Грудь +
      трицепс»), `duration_min`, `note`, `created_at`.
    - Связи: 1:N с WorkoutExercise.
- **WorkoutExercise** — упражнение в тренировке.
    - `id`, `workout_id`, `exercise_id`, `order`, `note`.
    - Связи: N:1 с Workout; N:1 с Exercise.
- **Exercise** — справочник упражнений.
    - `id`, `user_id` (nullable для системных), `name` (напр. «Жим
      лёжа»), `muscle_group` (`chest`/`back`/`legs`/`shoulders`/`arms`/`core`),
      `type` (`strength`/`bodyweight`/`cardio`), `is_system`.
    - Связи: 1:N с WorkoutExercise; 1:N с Set.
- **Set** — подход в упражнении.
    - `id`, `workout_exercise_id`, `set_number`, `reps` (int), `weight_kg` (numeric, nullable для
      bodyweight), `duration_sec` (nullable для планки), `rpe` (nullable — субъективная тяжесть 1–10), `note`.
    - Связи: N:1 с WorkoutExercise.

**Заметки и задачи** (`note-service`):

- **Note** — свободная заметка/идея/конспект (но см. про education ниже).
    - `id`, `user_id`, `title`, `content` (markdown), `tag_ids` (jsonb или через entity_tags), `pinned` (
      bool), `created_at`, `updated_at`, `deleted_at` (soft delete).
    - Связи: N:M с Tag; 1:N с Attachment.
- **Task** — задача с чекбоксом.
    - `id`, `user_id`, `title`, `description`, `due_date` (nullable), `due_time` (
      nullable), `priority` (`low`/`medium`/`high`), `status` (`todo`/`in_progress`/`done`/`cancelled`),
      `completed_at`, `tag_ids`, `goal_id` (nullable — если задача часть цели),
      `recurrence` (jsonb: `{freq: "weekly", interval: 1}` — опционально), `created_at`, `updated_at`.
    - Связи: N:M с Tag; N:1 с Goal (nullable).

**Обучение** (`education-service`):

- **LearningPlan** — план обучения (напр. «Освоить K8s»).
    - `id`, `user_id`, `title`, `description`, `tag_id`, `goal_id` (nullable — связь с
      Goal), `status` (`active`/`completed`/`paused`), `created_at`.
    - Связи: 1:N с Topic; N:1 с Goal (nullable).
- **Topic** — тема в плане.
    - `id`, `plan_id`, `title`, `description`, `order`, `status` (`todo`/`in_progress`/`done`), `estimated_hours`,
      `actual_hours`, `started_at`, `completed_at`.
    - Связи: N:1 с LearningPlan; 1:N с Lesson; 1:N с Practice; 1:N с LearningNote.
- **Lesson** — урок/материал по теме.
    - `id`, `topic_id`, `title`, `content` (markdown), `order`, `status` (`todo`/`done`), `completed_at`.
    - Связи: N:1 с Topic.
- **Practice** — практическое задание.
    - `id`, `topic_id`, `title`, `description`, `status` (`todo`/`done`), `completed_at`, `note`.
    - Связи: N:1 с Topic.
- **LearningNote** — конспект (markdown + картинки + код).
    - `id`, `topic_id` (nullable), `lesson_id` (nullable), `user_id`, `title`, `content` (markdown), `attachments` (
      jsonb или через `file-service`), `created_at`, `updated_at`.
    - Связи: N:1 с Topic/Lesson (nullable); N:M с Attachment.

**Здоровье** (`health-service`):

- **HealthObservation** — наблюдение за собой (текстовое событие).
    - `id`, `user_id`, `date`, `time` (
      nullable), `type` (`symptom`/`bowel_movement`/`pain`/`other`), `title`, `description`, `severity` (1–10,
      nullable), `tag_ids`, `created_at`.
    - Связи: N:M с Tag; N:M с Attachment (файлы).
    - Пример: «насморк начался», «сходил в туалет по-большому», «болит голова 6/10».
- **LabResult** — результат анализа.
    - `id`, `user_id`, `date`, `lab_name` (nullable), `test_name` (напр. «Глюкоза»), `value` (numeric), `unit` (
      mmol/L), `reference_min` (nullable), `reference_max` (
      nullable), `status` (`normal`/`low`/`high`/`critical`), `note`, `attachment_id` (nullable — скан), `created_at`.
    - Связи: N:1 с Attachment (nullable).
- **HealthDocument** — назначения врача, выписки.
    - `id`, `user_id`, `date`, `title`, `description`, `attachment_id`, `doctor_name` (nullable), `created_at`.
    - Связи: N:1 с Attachment.
- **Medication** — лекарства/принимаемое.
    - `id`, `user_id`, `name`, `dosage`, `frequency`, `start_date`, `end_date` (
      nullable), `note`, `status` (`active`/`stopped`).
    - Связи: 1:N с MedicationLog.
- **MedicationLog** — факт приёма.
    - `id`, `medication_id`, `datetime`, `taken` (bool), `note`.
    - Связи: N:1 с Medication.

**Финансы** (`finance-service`):

- **Account** — счёт.
    - `id`, `user_id`, `name` (напр. «Тинькофф
      карта»), `type` (`cash`/`card`/`bank`/`brokerage`/`crypto`/`savings`), `currency` (ISO 4217), `balance` (numeric,
      computed из транзакций или вручную), `is_active`, `created_at`.
    - Связи: 1:N с Transaction.
- **Category** — категория дохода/расхода.
    - `id`, `user_id`, `name`, `type` (`income`/`expense`), `parent_id` (nullable —
      иерархия), `icon`, `color`, `is_system`, `created_at`.
    - Связи: N:1 с Category (self); 1:N с Transaction; 1:N с Budget.
- **Transaction** — транзакция.
    - `id`, `user_id`, `account_id`, `category_id` (nullable), `type` (`income`/`expense`/`transfer`), `amount` (
      numeric), `currency`, `date`, `description`, `counterparty` (nullable), `transfer_to_account_id` (nullable — для
      transfer), `tag_ids`, `created_at`, `updated_at`.
    - Связи: N:1 с Account; N:1 с Category; N:M с Tag.
- **Budget** — бюджет на категорию на период.
    - `id`, `user_id`, `category_id`, `period` (`monthly`/`weekly`/`custom`), `amount` (
      numeric), `start_date`, `end_date`, `created_at`.
    - Связи: N:1 с Category.

**Файлы** (`file-service`):

- **File**
    - `id`, `user_id`, `file_key` (в MinIO / S3), `file_name`, `mime_type`, `size_bytes`, `created_at`
- **Attachment** — файл/картинка
    - `id`, `file_id`, `entity_type`, `entity_id`, `created_at`.

### Слой 2: Механизмы (сквозные)

| Механизм                    | Где живёт                                  | Что делает                                               |
|-----------------------------|--------------------------------------------|----------------------------------------------------------|
| Теги                        | tag_id во всех сервисах                    | Группировка сущностей по сферам                          |
| Цели и прогресс             | goal-service                               | Единая механика: start → target → progress, тренд, этапы |
| Связи goal ↔ habit ↔ metric | goal-service (владеет связями)             | «Какая привычка питает какую цель»                       |
| Computed-привычки           | habit-service (consumer событий)           | «Записать еду» = есть ли FoodEntry за день               |
| Ритуалы                     | notification-service + BFF                 | Утренний/вечерний/недельный сценарии                     |
| Инсайты                     | insight-service                            | «Ты срываешься по пятницам», «прогресс замедлился»       |
| Уведомления                 | notification-service                       | Push/Telegram/email, расписания, дайджесты               |
| Дашборд (BFF)               | gateway                                    | Агрегация виджетов, кэш, частичный отказ                 |
| Экспорт/импорт              | gateway (BFF fan-out)                      | JSON по доменам                                          |
| Аудит                       | shared/audit (или отдельный audit-service) | Кто что изменил (для истории привычек, целей)            |

**Прогресс**:

- Запись (log) — атомарный факт: «сегодня 8000 шагов», «вес 104.5», «сходил к стоматологу»
- Метрика (metric) — числовое значение с типом и датой: weight, steps, pushups_max, sleep_hours, kcal.
- Прогресс (progress) — производная от метрик относительно цели: (current - start) / (target - start),
  клампится в 0-1, плюс тренд (растёт/падает/стоит) за окно (7/30 дней).

Тогда «похудеть на 30 кг», «отжиматься 45 раз», «освоить K8s» — это одна и та же механика с разными metric_key.

### Слой 3: Сценарии (user flow)

Шаблон 1: «Похудеть на N кг»:

- Цель: `metric_key=weight`, `start=X`, `target=X-N`, `deadline`, `direction=down`.
- Этапы: автоматически, по `N/6` кг на месяц (или пользователь настраивает).
- Автопривычки: «8К шагов», «записать еду», «взвешиваться раз в неделю».
- Автометрики: `weight`, `waist`.
- Автосвязи: `metric.weight → goal.progress`, `habit.steps → goal.progress` (опционально).

Шаблон 2: «Силовые показатели»:

- Цель: `metric_key=pushups_max`, `start=5`, `target=45`, `direction=up`.
- Этапы: по +5 каждые 2 недели.
- Автопривычки: «отжимания 3 раза в неделю».
- Автометрики: `pushups_max`, `pullups_max`, `run_distance`, `run_time`.

Шаблон 3: «Освоить X»:

- Цель: `metric_key=topics_done`, `start=0`, `target=20`.
- Этапы: по темам (K8s: архитектура → под → deployment → ...).
- Автопривычки: «учиться 30 мин/день».
- Автометрики: `topics_done`, `practice_hours`.

Шаблон 4: «Финансовая подушка»:

- Цель: `metric_key=savings`, `start=0`, `target=1000000`.
- Этапы: по 30К/мес.
- Автопривычки: «отложить 10%».
- Автометрики: `savings`, `income`, `expense`.

## Модели

### Модель «сфер жизни» (life domains)

| Сфера      | Что входит                              |
|------------|-----------------------------------------|
| Здоровье   | вес, питание, тренировки, сон, анализы  |
| Развитие   | обучение, чтение, навыки                |
| Финансы    | доходы, расходы, накопления, инвестиции |
| Отношения  | семья, друзья, социальные контакты      |
| Быт        | задачи, покупки, дом                    |
| Творчество | хобби, проекты, идеи                    |
| Карьера    | работа, проекты, цели                   |

Это справочник, пользователь может добавлять свои. Все сущности (цель, привычка, заметка, тренировка) имеют tag_id (или
несколько — many-to-many). Это даёт фильтрацию дашборда и кросс-доменные инсайты («ты тратишь больше на еду в недели,
когда не высыпаешься»).

### Модель «прогресса»

```text
Progress = {
  goal_id,
  current_value,        // из последней метрики
  start_value,
  target_value,
  progress_pct,         // (current-start)/(target-start), clamp [0,1]
  trend_7d,             // slope последних 7 точек
  trend_30d,
  status,               // on_track | behind | ahead | achieved | overdue
  next_milestone,       // ближайший этап
  eta,                  // прогноз даты достижения (linear regression)
}
```

### Модель «ритуала»

```text
Ritual = {
  type: morning | evening | weekly,
  user_id,
  schedule,             // cron / time
  sections: [           // что показать
    { type: "pending_habits", ... },
    { type: "today_tasks", ... },
    { type: "ration_today", ... },
    { type: "unlogged_metrics", ... },
  ]
}
```

Это данные, а не хардкод. Тогда пользователь может настроить, что видит утром/вечером.
И `notification-service` просто шлёт пуш «открой ритуал», а BFF собирает секции.

### Модель «инсайта»

```text
Insight = {
  id, user_id, type,    // correlation | anomaly | streak | recommendation
  title, description,
  severity,             // info | warning | critical
  evidence,             // данные, на которых основан
  created_at, expires_at,
  action_url,           // что сделать (создать привычку, скорректировать цель)
}
```

Примеры инсайтов:

- correlation: «В недели, когда ты спишь < 7ч, калории > 2500 — 4 из 5 недель».
- anomaly: «Вес вырос на 1.5 кг за 3 дня — возможно, вода/соль».
- streak: «Ты 21 день подряд закрываешь привычку “читать” — молодец».
- recommendation: «Прогресс по K8s замедлился: 2 темы за 3 недели. Добавить 2 сессии в неделю?»

### Модель «связей» (goal ↔ habit ↔ metric)

```text
GoalLink = {
  goal_id,
  habit_id?,            // привычка питает прогресс
  metric_key?,          // метрика питает прогресс
  weight,               // вклад (если несколько источников)
  auto_close_milestone, // закрывать этап автоматически
}
```

## User flow "Похудеть"

- День 0 — онбординг:
    - Регистрация (email + пароль).
    - Выбор сфер: «Здоровье», «Развитие», «Финансы».
    - Выбор шаблона: «Похудеть на 30 кг».
    - Ввод: рост, текущий вес, целевой вес, дедлайн, норма ккал (тут лучше авто рассчет).
    - Приложение создаёт: цель + 6 этапов + 3 привычки (8К шагов, записать еду, взвешиваться) + 2 метрики (вес, обхват).
    - Показывает дашборд с пустыми виджетами и подсказками.
- День 1 — утро:
    - Push «Доброе утро! Что сегодня по плану?».
    - Открывает ритуал: задачи на день (пусто), рацион (пусто, если не задан), что вчера не отмечено (ничего), ближайшие
      дедлайны (этап 1 через 30 дней).
    - Добавляет задачу «сходить к стоматологу» (в `note-service`).
    - Добавляет рацион на сегодня (в `food-service`): завтрак — овсянка, обед — курица с рисом.
- День 1 — день:
    - Обед: открывает «Еда» → «Добавить приём» → выбирает из «недавних» или вводит «курица с рисом, 450
      ккал» → `food.entry.created`.
    - `habit-service` получает событие → отмечает computed-привычку «записать еду» как done.
    - `goal-service` получает `food.entry.created` (если привязано) → пересчитывает «съедено ккал».
    - Вечером: открывает «Вечерний ритуал» → вводит шаги 8500 → `metric.logged(steps)` → `habit-service` закрывает
      привычку «8К шагов» → `goal-service` пересчитывает прогресс.
- День 7 — взвешивание:
    - Push «Пора взвеситься».
    - Вводит вес 108.2 → `metric.logged(weight)` → `goal-service` пересчитывает прогресс (108.2 → прогресс 6%),
      проверяет этап 1 (цель 105 кг к дню 30 — ещё не достигнут, статус `in_progress`).
    - BFF обновляет дашборд: график веса (7-дневное среднее), прогресс-бар (6%), текущий этап, streak'и.
- День 30 — конец этапа:
    - `goal-service` (cron или event) проверяет: этап 1 (105 кг к дню 30) — вес 106.5 → `overdue`.
    - Push «Этап 1 не достигнут. Продлить или скорректировать?».
    - Пользователь продлевает на 2 недели → `milestone.extended` → пересчёт будущих этапов.
- День 90 — недельный ритуал (каждое воскресенье):
    - Digest: «За неделю: 5/7 дней с шагами, 6/7 дней с едой, вес -0.8 кг. Прогресс цели 12%. Streak “читать” — 14 дней.
      Инсайт: ты пропускаешь “записать еду” по выходным».
    - Пользователь открывает → видит графики → корректирует привычку.

---

## Этапы разработки (Roadmap)

### Этап 1 (Скелет системы)

**Цель:** работающая основа — аутентификация, профиль, теги, observability, локальный запуск. Без бизнес-доменов, но с
полным инфраструктурным каркасом, на который потом вешается всё остальное.

**Сервисы:**

- `gateway` — единая точка входа, JWT-валидация, роутинг, rate-limit, request-id, базовый BFF-каркас (пока без
  виджетов).
- `user-service` — регистрация, логин, refresh-токены, профиль, настройки.
- `tag-service` — CRUD тегов, seed стартовых сфер жизни, `entity_tags` (пока пустая — сущностей ещё нет).

**Инфраструктура:**

- `docker-compose` (профиль `stage1`): Postgres (отдельные БД `user_db`, `tag_db`), Redis (для rate-limit), Prometheus,
  Grafana, Loki (или OTel Collector + Tempo), Jaeger.
- `shared/`: `logger` (slog + request_id/user_id/trace_id), `httpx` (middleware: request-id, recovery, метрики, CORS,
  единый формат ошибок), `grpcx` (интерсепторы: логирование, метрики, recovery, auth), `errors` (доменные ошибки +
  маппинг в HTTP/gRPC), `config` (env-парсинг), `testkit` (testcontainers-хелперы).
- `proto/`: `user.proto`, `tag.proto`, `common.proto` (общие типы: `Empty`, `Page`, `Error`).

**Фичи:**

1. **Аутентификация:** регистрация, логин, refresh-токены, logout.
2. **Профиль:** CRUD профиля (display_name, birth_date, sex, height_cm, timezone, locale, daily_kcal_target,
   ideal_weight_kg, activity_level).
3. **Настройки:** CRUD настроек (notifications, channels, ritual times, units, theme, privacy_default).
4. **Теги:** CRUD тегов (иерархия через `parent_id`), seed стартовых сфер (Здоровье, Развитие, Финансы, Отношения, Быт,
   Творчество, Карьера), `entity_tags` (таблица + API для будущих сервисов).
5. **Наблюдаемость:** `/metrics` (Prometheus) во всех сервисах, логи (JSON), трейсы (OTel) через gateway → user-service.
6. **Health-check:** `/healthz` (liveness) и `/readyz` (readiness) во всех сервисах.

### Этап 2 (Ядро MVP — Здоровье, Цели и Привычки)

**Цель:** end-to-end сценарий «Похудеть на 30 кг»: цель → этапы → привычки → метрики → еда → дашборд с виджетами. С
Kafka, Redis, MinIO, file-service, BFF.

**Сервисы:**

- `goal-service` — цели, этапы, `goal_links`, пересчёт прогресса, проверка/продление этапов (cron + события).
- `habit-service` — привычки (binary/quantitative/computed), `habit_logs`, streak, computed-привычки через Kafka.
- `metric-service` — `metric_types` (seed), `metric_entries`, агрегации для графиков.
- `food-service` — продукты, рецепты, рационы, дневник питания, «недавние блюда», дневная агрегация.
- `file-service` — MinIO/S3, presigned URL, `File` + `Attachment` (полиморфная привязка к сущностям).
- `gateway` (BFF-режим) — дашборд с виджетами, кэш в Redis, частичный отказ.

**Инфраструктура (дополнительно к stage1):**

- Kafka (KRaft, без Zookeeper) + Schema Registry (Protobuf/JSON ??).
- Redis — кэш дашборда, rate-limit, идемпотентность.
- MinIO — файлы (фото блюд, вложения).
- Outbox-релей — библиотека `shared/outbox` (Postgres → Kafka через `SELECT ... FOR UPDATE SKIP LOCKED`).
- `shared/kafka` — продюсер/консьюмер с идемпотентностью (`event_id`) и DLQ.

**Фичи:**

**goal-service:**

1. CRUD
   целей: `title`, `description`, `tag_ids`, `metric_key`, `direction` (`down`/`up`/`maintain`), `start_value`, `target_value`, `unit`, `deadline`, `tolerance` (
   для `maintain`).
2. CRUD этапов: `target_value`, `deadline`, валидация монотонности, последний = target цели.
3. `goal_links`: связь цели с привычками и метриками (источники прогресса).
4. Пересчёт прогресса по
   событию `metric.logged` / `habit.completed`: `progress_pct`, `trend_7d`, `trend_30d`, `status` (`on_track`/`behind`/`ahead`/`achieved`/`overdue`), `eta` (
   linear regression).
5. Проверка этапов (cron ежедневно): если `now > milestone.deadline` и `target_value` не достигнут → `overdue`.
6. Продление этапа: `POST /goals/{id}/milestones/{mid}/extend` → `milestone.extended` + пересчёт будущих этапов.

**habit-service:**

1. CRUD
   привычек: `type` (`binary`/`quantitative`/`computed`), `frequency` (`daily`/`weekly`/`custom`), `frequency_config`, `target_value`, `unit`, `goal_id` (
   nullable), `tag_ids`.
2. `HabitLog`: upsert по `(habit_id, date)`, `value`, `done`, `source` (`manual`/`computed`/`imported`).
3. Streak: computed на лету (запрос по `habit_logs`), для weekly — «неделя засчитана, если ≥ N раз».
4. Computed-привычки: подписка на события (`food.entry.created`, `metric.logged`), проверка условия,
   upsert `HabitLog(source=computed)`.
5. История: редактирование логов за прошлые дни (с `updated_at`).

**metric-service:**

1. Seed `metric_types` (см. таблицу из ревью: weight, waist, chest, steps, sleep_hours, bp_systolic, bp_diastolic,
   pulse, glucose, mood, energy, pushups_max, pullups_max, run_distance_km, run_time_min).
2. CRUD `metric_entries`: `metric_key`, `value`, `unit`, `date` (в TZ пользователя), `meta` (jsonb), `source`, `note`.
3. Пользовательские `metric_types` (`is_system=false`).
4. Агрегации для графиков: 7-дневное скользящее среднее, min/max/avg за окно.
5. Публикация `metric.logged` (через outbox).

**food-service:**

1. `Product`: CRUD, `is_system`, «недавние» (последние 30 записей пользователя), поиск по имени/штрихкоду.
2. `Recipe`: CRUD, ингредиенты, КБЖУ на порцию, привязка к `file-service` (фото).
3. `Ration`: план на день по приёмам пищи (завтрак/обед/ужин/перекус), `items` (jsonb со схемой), `planned_kcal`.
4. `FoodEntry`: факт приёма, `product_id`/`recipe_id`/`name`, `amount_g`, КБЖУ, `meal_type`, `date` + `time`.
5. `DailyNutrition`: computed из `FoodEntry` + `Profile.daily_kcal_target` → `total_kcal`, `remaining_kcal`.
6. Публикация `food.entry.created` / `food.entry.deleted`.

**file-service:**

1. `File`: upload (multipart или presigned URL), `file_key` в MinIO, `mime_type`, `size_bytes`.
2. `Attachment`: полиморфная привязка (`entity_type`, `entity_id`)
   к `recipe`, `health_observation`, `note`, `learning_note`.
3. Presigned URL для скачивания (TTL 15 мин).
4. Публикация `file.uploaded`.

**gateway (BFF):**

1. `GET /api/v1/dashboard?tag=health&date=...` — агрегация виджетов через gRPC-вызовы параллельно (`errgroup`).
2. Виджеты как данные: `widgets: [{type, data, error?}]` (а не фиксированные поля).
3. Частичный отказ: если `goal-service` упал — вернуть виджеты
   привычек/метрик/еды + `warnings: [{widget, error}]`, не 500.
4. Кэш дашборда в Redis: ключ `dashboard:{user_id}:{tag}:{date}`, TTL 60с, инвалидация по
   событиям `metric.logged`, `habit.completed`, `goal.updated`, `food.entry.created`.
5. Виджеты MVP:
    - график динамики веса (7-дневное скользящее среднее) + линия цели + отметки этапов + идеальный вес;
    - сетка выполнения привычек (неделя/месяц) + streak;
    - прогресс-бар цели + текущий этап + статус;
    - дневной баланс калорий: получено / норма / остаток;
    - «недавние блюда» (для быстрого ввода).

**Потоки данных (MVP):**

- Логин → gateway → user-service.
- Создание цели с тегами → gateway → goal-service → gRPC `tag-service.ValidateTags` → outbox → Kafka `goal.created` →
  tag-service (upsert `entity_tags`).
- Запись веса → gateway → metric-service → outbox `metric.logged` → goal-service (пересчёт прогресса) + habit-service (
  computed «взвеситься») + gateway (инвалидация кэша).
- Запись еды → gateway → food-service → outbox `food.entry.created` → habit-service (computed «записать еду») +
  gateway (инвалидация кэша).
- Отметка привычки → gateway → habit-service → outbox `habit.completed` → goal-service (пересчёт) + gateway (
  инвалидация).
- Дашборд → gateway → параллельно gRPC: goal-service, habit-service, metric-service, food-service → сборка + кэш.

### Этап 3 (Расширение доменов)

**Цель:** добавить остальные домены, ритуалы, инсайты, уведомления, экспорт/импорт. Декомпозиция не требуется — сервисы
уже выделены.

**Сервисы (новые):**

- `workout-service` — тренировки (Workout → WorkoutExercise → Set), справочник упражнений, Activity (кардио с
  дистанцией/временем).
- `note-service` — заметки, задачи (TODO с дедлайном), вложения через file-service.
- `education-service` — LearningPlan → Topic → Lesson → Practice → LearningNote (конспект с markdown + вложения).
- `health-service` — HealthObservation, LabResult, HealthDocument; Medication/MedicationLog — `[Later]`.
- `finance-service` — Account, Transaction, Category, Budget; Goal(metric_key=savings) + Account(type=savings) для
  копилок.
- `notification-service` — Reminder, DeadlineAlert, Digest; каналы: push/Telegram/email.
- `insight-service` — correlation/anomaly/streak/recommendation, batch-аналитика (Kafka Streams или периодический job).
- `audit-service` (или `shared/audit`) — история изменений сущностей.
- `admin-service` — админка.

**Инфраструктура (дополнительно):**

- Helm-чарты для всех сервисов, HPA, NetworkPolicy, PodDisruptionBudget.
- Kafka Streams (или ksqlDB) — для windowed aggregations в insight-service.
- Schema Registry для хранения версий схем кафки.
- Telegram-бот (notification-service) — канал доставки.

**Фичи:**

**workout-service:**

1. `Exercise` — справочник (системный + пользовательский), `muscle_group`, `type`.
2. `Workout` + `WorkoutExercise` + `Set` — структурированная тренировка (подходы, повторения, вес, RPE, ассист).
3. `Activity` — кардио (эллипс, бег, ходьба), дистанция, время.
4. Прогрессия: `Goal(metric_key=pushups_max)` + `Habit` (регулярность) + `Set` (факт). Отдельной сущности `Progression`
   нет.
5. Публикация `workout.completed`, `activity.logged`.

**note-service:**

1. `Note` — markdown, `tag_ids`, `pinned`, soft delete, вложения через file-service.
2. `Task` — чекбокс, `due_date`/`due_time`, `priority`, `status`, `goal_id` (nullable), `recurrence` (jsonb), `tag_ids`.
3. «Активные задачи» для дашборда (endpoint для BFF).
4. Публикация `note.created`, `task.completed`, `task.overdue`.

**education-service:**

1. `LearningPlan` → `Topic` → `Lesson` / `Practice`.
2. `LearningNote` — конспект (markdown + вложения), привязка к `topic_id`/`lesson_id`. Оставляем отдельной сущностью (
   отличается от `Note` структурой и привязкой).
3. Прогресс: `Goal(metric_key=topics_done)` + `Habit` («учиться 30 мин/день»).
4. Публикация `education.topic.completed`, `education.lesson.completed`.

**health-service:**

1. `HealthObservation` — наблюдения (symptom, bowel_movement, pain, other), severity, вложения.
2. `LabResult` — анализы (значение + норма + статус + скан через file-service).
3. `HealthDocument` — назначения врача, выписки (вложения).
4. `Medication` / `MedicationLog` — `[Later]`.
5. Публикация `health.observation.created`, `health.lab_result.created`.

**finance-service:**

1. `Account` — счета (cash/card/bank/brokerage/crypto/savings), `balance` computed из транзакций.
2. `Category` — иерархия доходов/расходов, системные + пользовательские.
3. `Transaction` — income/expense/transfer, привязка к счёту/категории, `tag_ids`.
4. `Budget` — бюджет на категорию на период.
5. Копилки: `Goal(metric_key=savings)` + `Account(type=savings)` (отдельной `SavingsGoal` нет).
6. Виджет «сколько можно потратить» = `budget - sum(expense за период)`.
7. Публикация `finance.transaction.created`, `finance.budget.exceeded`.

**notification-service:**

1. `Reminder` — по расписанию (cron): «в 21:00 отметь шаги».
2. `DeadlineAlert` — по событию: `task.overdue`, `milestone.overdue`.
3. `Digest` — утренний/вечерний/недельный (агрегация из BFF).
4. Каналы: push, Telegram (бот), email.
5. Публикация `notification.sent`, `notification.failed`.

**insight-service:**

1. `Insight` — correlation, anomaly, streak, recommendation.
2. Batch-аналитика: windowed aggregations по событиям (Kafka Streams / периодический job).
3. Примеры: «срываешься на фастфуд по пятницам», «вес стабилен 3 недели, шаги растут», «прогресс K8s замедлился».
4. `action_url` — что сделать (создать привычку, скорректировать цель).

**Ритуалы (BFF + notification-service):**

1. `Ritual` — данные (не хардкод): `type` (morning/evening/weekly), `schedule`, `sections`.
2. `GET /api/v1/rituals/morning` — BFF собирает секции (pending_habits, today_tasks, ration_today, unlogged_metrics).
3. `notification-service` шлёт пуш «открой ритуал», BFF собирает.

**Экспорт/импорт (gateway):**

1. `GET /api/v1/export` — JSON по доменам (fan-out gRPC по всем сервисам).
2. `POST /api/v1/import` — импорт JSON (идемпотентно, по `id`).

**Админка**
Данные для `user-service` (для админки):

1. Claim `role` в JWT (access + refresh), источник правды — `users.role`, JWT — кэш на 15 мин.
2. `RequireAdmin` / `RequireSupport` middleware в `gateway` (проверка `role` из JWT, `403` при несоответствии).
3. Seed первого админа: `make seed-admin` (CLI) + `ADMIN_EMAIL`/`ADMIN_PASSWORD` в env для локальной разработки.
4. Заблокированный пользователь (`blocked_at IS NOT NULL`) не может логиниться (проверка в `user-service` при логине) и
   получает `403` на защищённых эндпоинтах (проверка в gateway middleware).

5. **Роль и доступ:** `admin-service` — отдельный bounded context для админских операций. Ходит в другие сервисы по
   gRPC (не лезет в чужие БД). Своя БД `admin_db` для аудита админских действий.
6. **Управление пользователями** (мутации через gRPC в `user-service`):
    - `GET /api/v1/admin/users?query=&role=&status=&limit=&offset=` — список с фильтрами.
    - `GET /api/v1/admin/users/{id}` — карточка пользователя (профиль, статус, последняя активность).
    - `PATCH /api/v1/admin/users/{id}/role` — смена роли (`user`/`admin`/`support`).
    - `POST /api/v1/admin/users/{id}/block` — блокировка с причиной.
    - `POST /api/v1/admin/users/{id}/unblock` — разблокировка.
7. **Агрегированная статистика** (BFF-режим, параллельные gRPC-вызовы):
    - `GET /api/v1/admin/stats/overview` — пользователи (кол-во, распределение по ролям/статусам, DAU/WAU/MAU), цели (
      активные/достигнутые/просроченные), привычки (средний streak, % выполнения), метрики (кол-во записей за период),
      события (throughput по топикам).
    - `GET /api/v1/admin/stats/timeseries?metric=...&from=...&to=...` — временные ряды для графиков.
8. **Управление системными справочниками** (через gRPC в сервисы-владельцы):
    - `MetricType` (metric-service) — добавить/отключить тип метрики без деплоя.
    - `Exercise` (workout-service) — системные упражнения.
    - `Category` (finance-service) — системные категории доходов/расходов.
    - `Tag` (tag-service) — системные теги сфер жизни.
9. **Просмотр DLQ** (через Kafka Admin API / отдельный consumer):
    - `GET /api/v1/admin/dlq?topic=` — список сообщений в `*.dlq`.
    - `POST /api/v1/admin/dlq/{topic}/{offset}/retry` — повторная публикация в исходный топик.
    - `DELETE /api/v1/admin/dlq/{topic}/{offset}` — удаление (с аудитом).
10. **Ручной пересчёт** (на случай потери события):
    - `POST /api/v1/admin/users/{id}/recompute-progress` — пересчёт прогресса всех целей пользователя.
    - `POST /api/v1/admin/users/{id}/recompute-streaks` — пересчёт streak'ов привычек.
11. **Аудит админских действий** (`admin_db.audit_log`):
    - `id`, `admin_id`, `action` (`block_user`, `change_role`, `retry_dlq`, ...), `target_type`, `target_id`, `payload` (
      jsonb), `ip`, `user_agent`, `created_at`.
    - `GET /api/v1/admin/audit?admin_id=&action=&from=&to=` — просмотр аудита.
    - **Правило:** любая мутация через админку пишет запись в аудит **в той же транзакции** (outbox не нужен — аудит
      локальный).
12. **Импersonation** (`[Later]`, с аудитом и ограничением по времени):
    - `POST /api/v1/admin/users/{id}/impersonate` — выдать короткоживущий (5 мин) токен
      с `role=user`, `sub={id}`, `act={admin_id}` (claim `act` — «acting as»).
    - Все действия под импersonation логируются с `act` в аудите.
13. **UI админки** (`frontend/admin/`): список пользователей, карточка, статистика (графики), DLQ, аудит. Отдельный
    роут `/admin`, доступ только с `role=admin`.

**Что НЕ входит в админку (осознанно):**

- Просмотр **содержимого** чужих целей/привычек/еды (это приватность; если нужно — отдельная фича с аудитом, `[Later]`).
- Массовые операции (bulk) — `[Later]`.
- Полноценный BI/аналитика — `[Later]` (если понадобится, отдельный `analytics-service`).

## Архитектура и взаимодействие

```text
docs/
├── README.md                          # индекс: что где лежит
├── architecture/
│   ├── 00-overview.md                 # карта всех этапов + легенда
│   ├── 01-stage1.md                   # скелет: gateway + user + tag
│   ├── 02-stage2.md                   # MVP: health-домен + BFF
│   └── 03-stage3.md                   # все домены + ритуалы/инсайты
└── flows/
    ├── 01-registration-login.md       # sequence: регистрация и логин
    ├── 02-create-goal-with-tags.md    # sequence: создание цели с тегами
    ├── 03-log-metric-recalc.md        # sequence: запись веса → пересчёт прогресса
    ├── 04-log-food-computed-habit.md  # sequence: запись еды → computed-привычка
    └── 05-dashboard-bff.md            # sequence: сборка дашборда (BFF, частичный отказ)
```

Документация в docs ([тут](docs))

## Ключевые архитектурные решения

- **API Gateway + BFF:**
    - Единая точка входа: проверяет подпись и срок действия JWT, извлекает `user_id` и передаёт его во внутренние
      сервисы в заголовке `X-User-Id` (внутренние сервисы закрыты от внешнего мира внутри сети Kubernetes).
    - Собирает агрегированный ответ для главной страницы (`GET /api/v1/dashboard`), параллельно
      опрашивая `goal-service`, `habit-service`, `metric-service`, `food-service` по **gRPC** (`errgroup` + общий
      таймаут 500 мс).
    - Частичный отказ: если один из сервисов недоступен — возвращает остальные виджеты + `warnings: [{widget, error}]`,
      не 500.
    - Кэширует ответ дашборда в Redis (TTL 60 с) с инвалидацией по
      событиям `metric.logged`, `habit.completed`, `goal.updated`, `food.entry.created`.

- **Синхронное общение (gRPC):**
    - Используется для внутренних запросов с жёсткими таймаутами (`deadlines`): вызовы от `gateway` (BFF) к сервисам при
      сборке дашборда, валидация `tag_ids` через `tag-service`, проверка существования `goal_id` через `goal-service`.
    - Избегаем синхронных проверок при каждой записи: сущности хранят `tag_ids` (jsonb) и `goal_id` как ссылки, не
      блокируя создание сетевым походом в другой сервис. Консистентность — через события.

- **Асинхронное общение (Kafka):**
    - Каждый сервис при записи факта сохраняет сущность в БД и публикует событие через **Transactional Outbox** (одна
      транзакция: запись в доменную таблицу + запись в `outbox`; релей публикует в Kafka
      через `SELECT ... FOR UPDATE SKIP LOCKED`).
    - `goal-service` подписан на `metric.logged`, `habit.completed` — идемпотентно (по `event_id`,
      таблица `processed_event_ids` с TTL 7 дней) обновляет прогресс целей и статусы этапов.
    - `habit-service` подписан на `food.entry.created`, `metric.logged` — закрывает computed-привычки («записать еду»,
      «взвеситься»).
    - `tag-service` подписан на `*.created` / `*.deleted` — синхронизирует `entity_tags`.
    - Для ошибочных сообщений — DLQ (`*.dlq`), ретраи с экспоненциальной задержкой (3 попытки), затем DLQ.

- **Формат событий Kafka**: Protobuf (`.proto` в `proto/events/`), Schema Registry на этапе 3. Единый формат с gRPC,
  кодогенерация, компактность.

- **Transactional Outbox**: каждый сервис пишет событие в таблицу `outbox` в той же транзакции, что и доменную сущность.
  Фоновый relay (`cmd/worker`) публикует в Kafka. Реализация — `shared/outbox` (для обучения напишем свою реализцию, а
  потом когда-нибудь заменим на обёртка над `oagudo/outbox`). Гарантия at-least-once, консьюмеры идемпотентны
  по `event_id`.

- **Хранение данных и файлов:**
    - У каждого сервиса своя база PostgreSQL (**Database-per-Service**, один инстанс Postgres, разные БД и пользователи
      с правами только на свою БД).
    - Все файлы (фото блюд, вложения заметок, сканы анализов, картинки конспектов) — в S3-совместимом хранилище (**MinIO
      **), владелец — `file-service`. В других сервисах — только `file_id` / `attachment_id`.
    - _Later:_ шардирование таблиц `habit_logs` / `metric_entries` по `user_id`.

- **Единая механика прогресса:**
    - `Goal` + `GoalLink` (связь с привычками и метриками) — единственный способ описать «что питает прогресс». Одна
      структура `Progress` для всех целей: похудение, отжимания, K8s, финансы.
    - `direction: down | up | maintain` + `tolerance` для `maintain`-целей.

- **Computed-привычки:**
    - Привычка с `computed_source: {service, event, condition}`. `habit-service` подписан на событие, проверяет условие,
      делает upsert `HabitLog(done=true, source=computed)`. Идемпотентность — по `event_id`. Не сбрасывает `done`, если
      уже `true`.

- **Теги:**
    - `tag-service` — источник правды по связям `entity_tags`. В сущностях других сервисов —
      денормализованный `tag_ids jsonb` для быстрого чтения. Синхронизация через
      события `*.tagged` / `*.untagged` / `tag.deleted`.

- **Идемпотентность консьюмеров (Inbox pattern):** каждый консьюмер хранит `consumer_inbox (consumer_name, event_id)` в
  своей БД. Запись в inbox и бизнес-изменения — в одной транзакции. Повторная доставка события (at-least-once) не
  приводит к повторному применению эффекта. TTL 7 дней, фоновый job чистит старые записи.

---

## Топики Kafka

Все события — **past tense + существительное-событие**, партиционирование по `user_id` (гарантирует порядок для одного
пользователя). Схемы — Protobuf + Schema Registry (или JSON).

| Топик                | Producer       | Consumers                            | Payload (схема)                                                        |
|----------------------|----------------|--------------------------------------|------------------------------------------------------------------------|
| `user.registered`    | `user-srv`     | `tag-srv` (seed тегов)               | `{event_id, user_id, email, created_at}`                               |
| `user.updated`       | `user-srv`     | `gateway` (инв-ция кэша профиля)     | `{event_id, user_id, fields_changed[]}`                                |
| `tag.created`        | `tag-srv`      | —                                    | `{event_id, tag_id, user_id, name, parent_id}`                         |
| `tag.deleted`        | `tag-srv`      | все сервисы (чистка `tag_ids`)       | `{event_id, tag_id, user_id}`                                          |
| `goal.created`       | `goal-srv`     | `tag-srv` (upsert `entity_tags`)     | `{event_id, goal_id, user_id, tag_ids[], metric_key}`                  |
| `goal.updated`       | `goal-srv`     | `gateway`, `notification-srv`        | `{event_id, goal_id, user_id, progress_pct, status}`                   |
| `goal.achieved`      | `goal-srv`     | `notification-srv`                   | `{event_id, goal_id, user_id, achieved_at}`                            |
| `milestone.overdue`  | `goal-srv`     | `notification-srv`                   | `{event_id, goal_id, milestone_id, user_id, deadline}`                 |
| `habit.created`      | `habit-srv`    | `goal-srv` (`goal_links`), `tag-srv` | `{event_id, habit_id, user_id, goal_id?, tag_ids[], type}`             |
| `habit.completed`    | `habit-srv`    | `goal-srv` , `gateway`               | `{event_id, habit_id, user_id, goal_id?, date, value?, source}`        |
| `metric.logged`      | `metric-srv`   | `goal-srv`, `habit-srv`, `gateway`   | `{event_id, entry_id, user_id, metric_key, value, unit, date, source}` |
| `food.entry.created` | `food-srv`     | `habit-srv` (computed), `gateway`    | `{event_id, entry_id, user_id, date, kcal, meal_type}`                 |
| `food.entry.deleted` | `food-srv`     | `habit-srv` (computed), `gateway`    | `{event_id, entry_id, user_id, date}`                                  |
| `file.uploaded`      | `file-srv`     | сервис сущности (привязка)           | `{event_id, file_id, user_id, mime_type, size_bytes}`                  |
| `*.dlq`              | любой consumer | — (мониторинг)                       | `{original_topic, event_id, error, attempts, payload}`                 |

**Правила:**

- `event_id` — uuid v7 (сортируемый по времени), генерируется продюсером в момент записи в outbox.
- Партиционирование: `hash(user_id) % N` — порядок для одного пользователя гарантирован.
- Retention: 7 дней для бизнес-событий, 30 дней для DLQ.
- Схемы: Protobuf в `proto/events/`, потом добавить регистрацию в Schema Registry.
- Для отладки будем держать отдельный «debug»-топик с JSON (чтоб можно было видеть глазами и дебажить)

---

## Кэширование (Redis)

```text
Клиент ──► Gateway ──► Redis (rate limit, кэш профиля, кэш дашборда)
              │
              ├──► goal-service    ──► Redis (прогресс целей, список активных целей)
              ├──► habit-service   ──► Redis (streak, сетка за неделю)
              ├──► metric-service  ──► Redis (агрегации для графиков)
              └──► food-service    ──► Redis (недавние блюда)
```

| Сервис           | Ключ Redis                                      | TTL | Инвалидация / обновление                              |
|------------------|-------------------------------------------------|-----|-------------------------------------------------------|
| `gateway`        | `rate:{ip}:{route}`                             | 60s | По истечении TTL                                      |
| `gateway`        | `user:profile:{user_id}`                        | 30m | Событие `user.updated` / при обновлении профиля       |
| `gateway`        | `dashboard:{user_id}:{tag}:{date}`              | 60s | События `metric`, `habit`, `goal`, `food.entry`       |
| `goal-service`   | `goal:progress:{goal_id}`                       | 5m  | События `metric.logged`, `habit.completed` (пересчёт) |
| `goal-service`   | `goal:active:{user_id}`                         | 5m  | Событие `goal.updated`                                |
| `habit-service`  | `habit:streak:{habit_id}`                       | 1h  | При записи/редактировании `habit_log`                 |
| `habit-service`  | `habit:week:{user_id}:{week}`                   | 1h  | При записи/редактировании привычки или лога           |
| `metric-service` | `metric:series:{user_id}:{metric_key}:{window}` | 5m  | При добавлении `metric_entry`                         |
| `food-service`   | `food:recent:{user_id}`                         | 1h  | При добавлении `food_entry`                           |

**Правила:**

- TTL — «мягкий» (страховка), инвалидация — «жёсткая» (по событию). Если событие потерялось — TTL спасёт.
- Ключи с `{user_id}` — для мультитенантности; при шардировании Redis (Later) — hash-tag `{user_id}` для локальности.
- Кэш дашборда — **самый важный**: 60 с, инвалидация по 4 событиям. Hit/miss — в Grafana.
- `user:profile` — TTL 30 **минут**.

---

## Инфраструктура и Observability (Kubernetes)

```text
┌─────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────┐
│  Ingress / LoadBalancer                                                                                                                     │
│         │                                                                                                                                   │
│         ▼                                                                                                                                   │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌────────────────┐ ┌──────────────┐ ┌──────────────┐  │
│  │   gateway    │ │ user-service │ │ tag-service  │ │ goal-service │ │habit-service │ │ metric-service │ │ food-service │ │ file-service │  │
│  │ Deployment   │ │ Deployment   │ │ Deployment   │ │ Deployment   │ │ Deployment   │ │ Deployment     │ │ Deployment   │ │ Deployment   │  │
│  │ + Service    │ │ + Service    │ │ + Service    │ │ + Service    │ │ + Service    │ │ + Service      │ │ + Service    │ │ + Service    │  │
│  └──────────────┘ └──────────────┘ └──────────────┘ │ + HPA        │ │ + HPA        │ │ + HPA          │ │ + HPA        │ │ + HPA        │  │
│                                                     └──────────────┘ └──────────────┘ └────────────────┘ └──────────────┘ └──────────────┘  │
│                                                                                                                                             │
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐ ┌──────────────────┐                                                      │
│  │   PostgreSQL     │  │      Redis       │  │      Kafka       │ │  MinIO (S3)      │                                                      │
│  │  (StatefulSet)   │  │  (StatefulSet)   │  │  (StatefulSet,   │ │  (StatefulSet)   │                                                      │
│  │  user_db, tag_db,│  │                  │  │   KRaft)         │ │  фото, вложения  │                                                      │
│  │  goal_db,        │  └──────────────────┘  └──────────────────┘ └──────────────────┘                                                      │
│  │  habit_db,       │                                                                                                                       │
│  │  metric_db,      │                                                                                                                       │
│  │  food_db,        │                                                                                                                       │
│  │  file_db         │                                                                                                                       │
│  └──────────────────┘                                                                                                                       │
│                                                                                                                                             │
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐                               │
│  │   Prometheus     │  │      Grafana     │  │  Loki            │  │ Tempo            │  │ OTel Collector   │                               │
│  │   (StatefulSet)  │  │   (Deployment)   │  │  (логи)          │  │  (трейсы)        │  │  (сбор)          │                               │
│  │                  │  │                  │  │                  |  |                  |  |                  |                               |
│  └──────────────────┘  └──────────────────┘  └──────────────────┘  └──────────────────┘  └──────────────────┘                               │
│                                                                                                                                             │
└─────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

- Каждый сервис имеет `/healthz` (liveness), `/readyz` (readiness), graceful shutdown (SIGTERM → drain → close),
  resource limits (`requests` / `limits`), HPA по CPU (и по RPS — Later).
- Секреты — Kubernetes Secrets (позже — External Secrets Operator / Vault). Конфиги — ConfigMap + env.
- Сетевая изоляция — NetworkPolicy: внутренние сервисы доступны только из `gateway` и друг от друга по gRPC-портам;
  Kafka/Postgres/Redis/MinIO — только из сервисов.

### Observability

Единый `X-Request-Id` от Gateway до БД и Kafka (пробрасывается через gRPC-metadata и Kafka-headers), structured
JSON-логи (`slog`), метрики в Prometheus + дашборды Grafana (RPS, latency p50/p95/p99, error rate, cache hit/miss, Kafka
lag), распределённый трейсинг (OpenTelemetry → Tempo)

- **OpenTelemetry + OTel Collector** — единый приём телеметрии (OTLP) от сервисов, чтобы не привязывать код к
  конкретному бэкенду трейсов.
- **Tempo** — хранение и просмотр распределённых трейсов между `gateway`, gRPC-сервисами, БД и Kafka.
- **Loki** — сбор и поиск структурированных JSON-логов (`slog`) с корреляцией по `request_id`, `user_id` и `trace_id`.
- **Prometheus + Grafana** — скрейпинг `/metrics` у каждого сервиса и визуализация метрик (RPS, latency, ошибки, кэш,
  лаг Kafka).

---

## Структура репозитория

```text
life-book/
├── services/                     # независимые Go-сервисы (у каждого свой go.mod и Dockerfile)
│   ├── gateway/                  # единая точка входа, JWT, rate limit, BFF, кэш дашборда
│   ├── user-service/             # аутентификация, профиль, настройки
│   ├── tag-service/              # теги, entity_tags, seed сфер жизни, синхронизация
|   |
│   ├── goal-service/             # [Этап 2] цели, этапы, goal_links, пересчёт прогресса
│   ├── habit-service/            # [Этап 2] привычки, habit_logs, streak, computed-привычки
│   ├── metric-service/           # [Этап 2] metric_types (seed), metric_entries, агрегации
│   ├── food-service/             # [Этап 2] продукты, рецепты, рационы, дневник питания
│   ├── file-service/             # [Этап 2] MinIO/S3, файлы, вложения (полиморфная привязка)
│   │
│   ├── workout-service/          # [Этап 3] тренировки, упражнения, подходы, кардио
│   ├── note-service/             # [Этап 3] заметки, задачи, вложения через file-service
│   ├── education-service/        # [Этап 3] план обучения, темы, уроки, конспекты
│   ├── health-service/           # [Этап 3] наблюдения, анализы, назначения врача
│   ├── finance-service/          # [Этап 3] счета, транзакции, категории, бюджеты
│   ├── notification-service/     # [Этап 3] напоминания, дедлайны, дайджесты
│   ├── insight-service/          # [Этап 3] инсайты (correlation, anomaly, streak, recommendation)
│   ├── audit-service/            # [Этап 3] история изменений
│   └── admin-service/            # [Этап 3] админка: пользователи, статистика, DLQ, аудит
│
├── proto/                        # .proto контракты для gRPC и сгенерированный Go-код
│   ├── common/                   # общие типы (Empty, Page, Error, Timestamp)
│   ├── user/v1/
│   ├── tag/v1/
│   ├── goal/v1/
│   ├── habit/v1/
│   ├── metric/v1/
│   ├── food/v1/
│   ├── file/v1/
│   ├── ...
│   └── events/                   # схемы Kafka-событий (Protobuf)
│
├── shared/                       # общие библиотеки (только инфраструктура, не домен)
│   ├── logger/                   # slog + корреляция (request_id, user_id, trace_id)
│   ├── httpx/                    # middleware: request-id, recovery, метрики, CORS, ошибки
│   ├── grpcx/                    # интерсепторы: логирование, метрики, recovery, auth
│   ├── kafka/                    # producer/consumer, идемпотентность, DLQ
│   ├── outbox/                   # Writer + Relay (SELECT FOR UPDATE SKIP LOCKED)
│   ├── inbox/                    # Deduplicator (INSERT ON CONFLICT DO NOTHING в транзакции)
│   ├── errors/                   # доменные ошибки + маппинг в gRPC/HTTP-коды
│   ├── config/                   # env-парсинг
│   └── testkit/                  # testcontainers-хелперы (Postgres, Kafka, Redis, MinIO)
│
├── infra/
│   ├── docker-compose.yml        # локальный запуск
│   ├── helm/                     # Helm-чарты для Kubernetes
│   │   ├── gateway/
│   │   ├── user-service/
│   │   ├── tag-service/
│   │   ├── goal-service/
│   │   ├── habit-service/
│   │   ├── metric-service/
│   │   ├── food-service/
│   │   ├── file-service/
│   │   ├── ...
│   │   └── _common/              # общие шаблоны (Deployment, Service, HPA, PDB)
│   ├── kafka/                    # топики, конфиги, Schema Registry
│   ├── observability/            # конфиги Prometheus, Grafana, Loki, Tempo, OTel
│   ├── postgres/                 # init-скрипты (создание БД и пользователей)
│   └── minio/                    # init-скрипты (бакеты)
│
├── docs/
│   ├── README.md                          # индекс: что где лежит
│   ├── architecture/
│   │   ├── 00-overview.md                 # карта всех этапов + легенда
│   │   ├── 01-stage1.md                   # скелет: gateway + user + tag
│   │   ├── 02-stage2.md                   # MVP: health-домен + BFF
│   │   └── 03-stage3.md                   # все домены + ритуалы/инсайты
│   └── flows/
│      ├── 01-registration-login.md       # sequence: регистрация и логин
│      ├── 02-create-goal-with-tags.md    # sequence: создание цели с тегами
│      ├── 03-log-metric-recalc.md        # sequence: запись веса → пересчёт прогресса
│      ├── 04-log-food-computed-habit.md  # sequence: запись еды → computed-привычка
│      └── 05-dashboard-bff.md            # sequence: сборка дашборда (BFF, частичный отказ)
│
├── apps/mobile/                  # [Later] мобильное приложение
├── frontend/                     # Web / PWA клиент
├── Makefile
└── README.md
```

### Внутренняя структура сервиса (`services/<name>/`)

```text
services/<service-name>/
├── cmd/
│   ├── api/main.go               # HTTP / gRPC сервер, wiring зависимостей
│   └── worker/main.go            # Kafka consumer / outbox relay (если используется)
├── internal/
│   ├── handler/                  # HTTP / gRPC хендлеры
│   ├── service/                  # бизнес-логика
│   ├── repository/               # работа с PostgreSQL и Redis
│   ├── broker/                   # Kafka producer / consumer
│   ├── storage/                  # S3 / MinIO клиент (только для file-service)
│   └── model/                    # доменные сущности и DTO
├── migrations/                   # SQL-миграции (golang-migrate / goose)
├── Dockerfile
└── go.mod
```

```shell
# gateway и user-service
for svc in gateway user-service; do
  mkdir -p "services/$svc/cmd/api" \
           "services/$svc/internal/handler" \
           "services/$svc/internal/service" \
           "services/$svc/internal/repository" \
           "services/$svc/internal/model" \
           "services/$svc/migrations"

  (cd "services/$svc" && go mod init "github.com/SidorinAnton/life-book/services/$svc")
done

go work use services/gateway services/user-service

go -C services/user-service get github.com/SidorinAnton/life-book/shared@main
go -C services/user-service mod tidy
```
