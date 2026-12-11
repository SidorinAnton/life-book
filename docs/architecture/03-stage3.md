# Следующие развитие -- Добавление сервисов

## Текстовое описание

**Что здесь:** добавляем остальные домены и сквозные механизмы. Новые
сервисы: `workout-service`, `note-service`, `education-service`, `health-service`, `finance-service`, `notification-service`, `insight-service`, `audit-service`.
Появляются **ритуалы** (утренний/вечерний/недельный), **инсайты** (корреляции, аномалии, рекомендации), **уведомления
** (push/Telegram/email), **экспорт/импорт**.

**Ритуалы:** это не хардкод, а данные. `Ritual = {type, schedule, sections[]}`. Утром BFF собирает
секции `pending_habits`, `today_tasks`, `ration_today`, `unlogged_metrics`. `notification-service` шлёт пуш «открой
ритуал», BFF собирает. Пользователь может настроить, что видит.

**Инсайты:** `insight-service` — batch-аналитика. Читает события из Kafka (windowed aggregations через Kafka Streams или
периодический job), ищет корреляции («срываешься на фастфуд по пятницам»), аномалии («вес +1.5 кг за 3 дня»),
streak-достижения, рекомендации. Результат — `Insight` с `action_url`.

**Уведомления:** `notification-service` — три типа: `Reminder` (cron «в 21:00 отметь шаги»), `DeadlineAlert` (по
событию `task.overdue`, `milestone.overdue`), `Digest` (утренний/вечерний/недельный, агрегация из BFF). Каналы: push (
FCM/APNs), Telegram-бот, email.

**Экспорт/импорт:** gateway делает fan-out gRPC по всем сервисам, собирает JSON по доменам. Импорт — идемпотентный,
по `id`.

```mermaid
flowchart TB
    Client([Client])

    subgraph Edge["Публичная сеть"]
        GW["gateway (BFF)<br/>JWT, rate-limit,<br/>dashboard, rituals,<br/>export/import"]
    end

    subgraph CoreSvc["Этап 1-2 сервисы"]
        USR["user-service"]
        TAG["tag-service"]
        GOAL["goal-service"]
        HAB["habit-service"]
        MET["metric-service"]
        FOOD["food-service"]
        FILE["file-service"]
    end

    subgraph NewSvc["Этап 3: новые домены"]
        WORK["workout-service"]
        NOTE["note-service"]
        EDU["education-service"]
        HEALTH["health-service"]
        FIN["finance-service"]
        NOTIF["notification-service"]
        INS["insight-service"]
        AUDIT["audit-service"]
    end

    subgraph Channels["Каналы доставки"]
        PUSH["Push (FCM/APNs)"]
        TG["Telegram Bot"]
        EMAIL["Email (SMTP)"]
    end

    subgraph Data["Хранилища"]
        PG[("PostgreSQL<br/>database-per-service")]
        REDIS[("Redis")]
        KAFKA[("Kafka + Schema Registry")]
        MINIO[("MinIO")]
    end

    Client -->|"HTTP"| GW

    GW -->|"gRPC"| USR
    GW -->|"gRPC"| TAG
    GW -->|"gRPC"| GOAL
    GW -->|"gRPC"| HAB
    GW -->|"gRPC"| MET
    GW -->|"gRPC"| FOOD
    GW -->|"gRPC"| FILE
    GW -->|"gRPC"| WORK
    GW -->|"gRPC"| NOTE
    GW -->|"gRPC"| EDU
    GW -->|"gRPC"| HEALTH
    GW -->|"gRPC"| FIN
    GW -->|"gRPC (rituals)"| NOTIF
    GW -->|"gRPC (insights)"| INS

    NOTIF -->|"push"| PUSH
    NOTIF -->|"bot API"| TG
    NOTIF -->|"SMTP"| EMAIL

    USR --- PG
    TAG --- PG
    GOAL --- PG
    HAB --- PG
    MET --- PG
    FOOD --- PG
    WORK --- PG
    NOTE --- PG
    EDU --- PG
    HEALTH --- PG
    FIN --- PG
    FILE --- MINIO
    GW --- REDIS
    INS --- KAFKA
    INS -.->|"consume all events"| KAFKA
    AUDIT -.->|"consume all events"| KAFKA
    NOTIF -.->|"consume deadlines"| KAFKA

    classDef edge fill:#ffebee,stroke:#c62828,stroke-width:2px
    classDef core fill:#e3f2fd,stroke:#1976d2,stroke-width:2px
    classDef newsvc fill:#fff3e0,stroke:#f57c00,stroke-width:2px
    classDef chan fill:#e8f5e9,stroke:#388e3c
    classDef store fill:#f3e5f5,stroke:#7b1fa2
    class GW edge
    class USR,TAG,GOAL,HAB,MET,FOOD,FILE core
    class WORK,NOTE,EDU,HEALTH,FIN,NOTIF,INS,AUDIT newsvc
    class PUSH,TG,EMAIL chan
    class PG,REDIS,KAFKA,MINIO store
```

## Ритуалы

```mermaid
flowchart LR
    subgraph Ritual["Ritual (данные в БД notification-service)"]
        R1["type: morning<br/>schedule: 0 8 * * *"]
        R2["type: evening<br/>schedule: 0 21 * * *"]
        R3["type: weekly<br/>schedule: 0 20 * * 0"]
    end

    subgraph Sections["Sections (что показать)"]
        S1["pending_habits"]
        S2["today_tasks"]
        S3["ration_today"]
        S4["unlogged_metrics"]
        S5["yesterday_summary"]
        S6["week_stats"]
    end

    subgraph Flow["Поток"]
        CRON["cron в notification-service"]
        PUSH["push «открой ритуал»"]
        BFF["gateway BFF<br/>GET /api/v1/rituals/{type}"]
        CLIENT["Client"]
    end

    R1 --> CRON
    R2 --> CRON
    R3 --> CRON
    CRON --> PUSH
    PUSH --> CLIENT
    CLIENT -->|"tap"| BFF
    BFF --> S1
    BFF --> S2
    BFF --> S3
    BFF --> S4
    BFF --> S5
    BFF --> S6
```

**Что здесь:** ритуал — это запись в БД: тип + расписание (cron) + список секций. `notification-service` по cron шлёт
пуш. Пользователь тапает → gateway BFF собирает секции (каждая — отдельный gRPC-вызов к нужному сервису) и отдаёт
клиенту. Пользователь может настроить, какие секции видеть — это просто редактирование `sections[]`.

### Инсайты (batch-аналитика)

```mermaid
flowchart LR
    subgraph Events["Kafka events"]
        E1["metric.logged"]
        E2["food.entry.created"]
        E3["habit.completed"]
        E4["goal.updated"]
        E5["finance.transaction.created"]
    end

    subgraph InsightSvc["insight-service"]
        STREAMS["Kafka Streams /<br/>periodic job"]
        CORR["correlation<br/>«пятница → фастфуд»"]
        ANOM["anomaly<br/>«вес +1.5 кг за 3 дня»"]
        STREAK["streak<br/>«21 день читаю»"]
        REC["recommendation<br/>«добавь силовые»"]
        STORE[("insights DB")]
    end

    subgraph Output["Вывод"]
        DASH["BFF dashboard"]
        NOTIF["notification-service<br/>(push)"]
    end

    E1 --> STREAMS
    E2 --> STREAMS
    E3 --> STREAMS
    E4 --> STREAMS
    E5 --> STREAMS
    STREAMS --> CORR
    STREAMS --> ANOM
    STREAMS --> STREAK
    STREAMS --> REC
    CORR --> STORE
    ANOM --> STORE
    STREAK --> STORE
    REC --> STORE
    STORE --> DASH
    STORE --> NOTIF
```

**Что здесь:** `insight-service` читает все доменные события из Kafka, агрегирует по окнам (день/неделя), ищет паттерны.
Результат — `Insight {type, title, description, severity, evidence, action_url}`. BFF показывает их в дашборде,
notification-service может отправить пуш. `action_url` — что сделать (создать привычку, скорректировать цель).
