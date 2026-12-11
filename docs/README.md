# Life Book — документация

Этот каталог — «карта» проекта. Здесь mermaid-схемы с подробными описаниями,
чтобы понимать, кто с кем и зачем взаимодействует.

## Как читать

1. Начни с `architecture/00-overview.md` — общая картина и легенда.
2. Затем этапы: `01-stage1.md` → `02-stage2.md` → `03-stage3.md`.
3. Флоу (`flows/`) — sequence-диаграммы конкретных сценариев.

## Легенда (используется во всех схемах)

- 🟦 синий — клиент / внешний мир
- 🟩 зелёный — сервис приложения (Go)
- 🟨 жёлтый — инфраструктура (БД, брокеры, кеш)
- 🟥 красный — то, чего ещё нет на этом этапе
- ─── сплошная стрелка — синхронный вызов (HTTP/gRPC)
- `--` пунктир — асинхронное событие (Kafka)
- ⟶ толстая — поток данных, который важен для сценария

## Архитектура по этапам

- [00-overview.md](architecture/00-overview.md) — карта всех этапов, легенда, глоссарий
- [01-stage1.md](architecture/01-stage1.md) — скелет: gateway + user-service + tag-service
- [02-stage2.md](architecture/02-stage2.md) — MVP: health-домен (goal/habit/metric/food/file) + BFF
- [03-stage3.md](architecture/03-stage3.md) — финал: все домены + ритуалы + инсайты + уведомления

## Потоки данных (sequence-диаграммы)

- [01-registration-login.md](flows/01-registration-login.md) — регистрация и логин
- [02-create-goal-with-tags.md](flows/02-create-goal-with-tags.md) — создание цели с тегами
- [03-log-metric-recalc.md](flows/03-log-metric-recalc.md) — запись веса → пересчёт прогресса
- [04-log-food-computed-habit.md](flows/04-log-food-computed-habit.md) — запись еды → computed-привычка
- [05-dashboard-bff.md](flows/05-dashboard-bff.md) — сборка дашборда (BFF, частичный отказ)
