# Описание карты

## Текстовое описание

**Что здесь происходит:** это «карта мира» всего проекта. На ней видно, как приложение растёт от этапа к этапу: сначала
появляется фундамент (gateway + user + tag), потом добавляется «ядро MVP» (здоровье: цели, привычки, метрики, еда,
файлы) с BFF-дашбордом, а на финальном этапе — остальные домены (тренировки, заметки, обучение, здоровье, финансы), а
также сквозные механизмы (уведомления, инсайты, ритуалы, аудит).

**Как читать схему:** прямоугольники — это сервисы (каждый со своей БД). Стрелки между ними — это взаимодействия:
сплошные жирные — синхронные gRPC-вызовы, пунктирные — асинхронные события через Kafka. Пунктирная рамка вокруг сервиса
означает «появится на более позднем этапе». Ромб «Client» слева — это клиент (веб/PWA/мобилка), он ходит только в
gateway по HTTP/REST.

**Ключевая идея:** каждый сервис — автономный. У него своя PostgreSQL-база (database-per-service), свой Redis-кэш (если
нужен), и он общается с другими либо синхронно (gRPC, когда нужен ответ «прямо сейчас»), либо асинхронно (Kafka, когда
можно подождать и обработать событие). Gateway — единственная точка входа снаружи; внутренние сервисы закрыты в
приватной сети.

```mermaid
flowchart TB
    Client([Client<br/>Web / PWA / Mobile])

    subgraph Edge["🌐 Edge layer (публичная сеть)"]
        GW["gateway<br/>(JWT, rate-limit,<br/>routing, BFF)"]
    end

    subgraph Core["Этап 1: Скелет системы"]
        USR["user-service<br/>(auth, profile, settings)"]
        TAG["tag-service<br/>(tags, entity_tags,<br/>seed сфер жизни)"]
    end

    subgraph MVP["Этап 2: MVP (health-домен + BFF)"]
        GOAL["goal-service<br/>(цели, этапы,<br/>goal_links, прогресс)"]
        HAB["habit-service<br/>(привычки, логи,<br/>streak, computed)"]
        MET["metric-service<br/>(метрики, агрегации)"]
        FOOD["food-service<br/>(продукты, рационы,<br/>дневник питания)"]
        FILE["file-service<br/>(MinIO/S3, вложения)"]
    end

    subgraph EXT["Этап 3"]
        WORK["workout-service"]
        NOTE["note-service"]
        EDU["education-service"]
        HEALTH["health-service"]
        FIN["finance-service"]
        NOTIF["notification-service"]
        INS["insight-service"]
        AUDIT["audit-service"]
    end

    subgraph Infra["Инфраструктура"]
        PG[("PostgreSQL<br/>(database-per-service)")]
        REDIS[("Redis<br/>(кэш, rate-limit)")]
        KAFKA[("Kafka<br/>(events, outbox)")]
        MINIO[("MinIO / S3<br/>(файлы)")]
    end

    Client -->|"HTTP/REST"| GW

    %% Этап 1
    GW -->|"gRPC"| USR
    GW -->|"gRPC"| TAG
    USR -.->|"user.registered"| KAFKA
    KAFKA -.->|"seed tags"| TAG

    %% Этап 2
    GW -->|"gRPC (BFF fan-out)"| GOAL
    GW -->|"gRPC (BFF fan-out)"| HAB
    GW -->|"gRPC (BFF fan-out)"| MET
    GW -->|"gRPC (BFF fan-out)"| FOOD
    GW -->|"gRPC"| FILE

    GOAL <-.->|"metric.logged,<br/>habit.completed"| KAFKA
    HAB <-.->|"food.entry.created,<br/>metric.logged"| KAFKA
    MET -.->|"metric.logged"| KAFKA
    FOOD -.->|"food.entry.created"| KAFKA
    TAG <-.->|"*.created / *.deleted"| KAFKA

    %% Этап 3
    GW -.->|"gRPC"| WORK
    GW -.->|"gRPC"| NOTE
    GW -.->|"gRPC"| EDU
    GW -.->|"gRPC"| HEALTH
    GW -.->|"gRPC"| FIN
    GW -.->|"gRPC"| NOTIF
    GW -.->|"gRPC"| INS

    NOTIF -.->|"push/telegram/email"| Client

    %% Инфра
    USR --- PG
    TAG --- PG
    GOAL --- PG
    HAB --- PG
    MET --- PG
    FOOD --- PG
    FILE --- MINIO
    GW --- REDIS
    GOAL --- REDIS
    HAB --- REDIS
    MET --- REDIS
    FOOD --- REDIS

    classDef stage1 fill:#e3f2fd,stroke:#1976d2,stroke-width:2px
    classDef stage2 fill:#e8f5e9,stroke:#388e3c,stroke-width:2px
    classDef stage3 fill:#fff3e0,stroke:#f57c00,stroke-width:2px,stroke-dasharray: 5 5
    classDef infra fill:#f3e5f5,stroke:#7b1fa2,stroke-width:1px
    classDef edge fill:#ffebee,stroke:#c62828,stroke-width:2px

    class USR,TAG stage1
    class GOAL,HAB,MET,FOOD,FILE stage2
    class WORK,NOTE,EDU,HEALTH,FIN,NOTIF,INS,AUDIT stage3
    class PG,REDIS,KAFKA,MINIO infra
    class GW edge
```

```mermaid
flowchart LR
    subgraph S1["Этап 1: Скелет"]
        direction LR
        A1[gateway]
        A2[user-service]
        A3[tag-service]
        A1 --> A2 & A3
    end

    subgraph S2["Этап 2: MVP Здоровье"]
        direction LR
        B1[gateway + BFF]
        B2[user-service]
        B3[tag-service]
        B4[goal-service]
        B5[habit-service]
        B6[metric-service]
        B7[food-service]
        B8[file-service]
        B1 --> B2 & B3 & B4 & B5 & B6 & B7 & B8
    end

    subgraph S3["Этап 3: Все домены"]
        direction LR
        C1[gateway + BFF]
        C2[ядро этапа 2]
        C3[workout-service]
        C4[note-service]
        C5[education-service]
        C6[health-service]
        C7[finance-service]
        C8[notification-service]
        C9[insight-service]
        C10[audit-service]
        C1 --> C2 & C3 & C4 & C5 & C6 & C7 & C8 & C9 & C10
    end

    S1 --> S2 --> S3
```

```mermaid
flowchart LR
    subgraph Sync["⚡ Синхронный путь (HTTP → gRPC, ждём ответ сейчас)"]
        C["Client"] -->|"HTTP/REST + Bearer JWT<br/>X-Request-Id"| GW["gateway / BFF"]
        GW -->|"gRPC + metadata<br/>X-User-Id, X-Request-Id"| S1["Сервис-владелец<br/>(например, metric-service)"]
    end

    subgraph Tx["🗄️ Локальная транзакция БД (атомарно)"]
        S1 -->|"BEGIN TX"| DB[("PostgreSQL<br/>(своя БД сервиса)")]
        DB -->|"1. INSERT доменной записи<br/>2. INSERT outbox (событие)"| DB
        DB -->|"COMMIT"| S1
    end

    subgraph Async["📨 Асинхронный путь (Kafka, at-least-once → inbox)"]
        WRK["outbox relay<br/>(FOR UPDATE SKIP LOCKED)"] -.->|"читает непубликованные"| DB
        WRK -.->|"publish (key = user_id)"| KFK[("Kafka")]
        KFK -.->|"consume"| CONS["Другой сервис<br/>(например, goal-service)"]
        CONS -.->|"TX: INSERT consumer_inbox<br/>+ обновить своё состояние"| CDB[("Своя БД<br/>консьюмера")]
    end
```

## Глоссарий

- **Gateway** — единая точка входа. Проверяет JWT, извлекает `user_id`, роутит запросы во внутренние сервисы. В режиме
  BFF собирает агрегированные ответы для дашборда.
- **BFF (Backend-for-Frontend)** — слой на gateway, который собирает данные из нескольких сервисов в один ответ для
  конкретного экрана (дашборд, ритуал).
- **Database-per-service** — каждый сервис владеет своей БД и не лезет в чужую. Общение — только через API/события.
- **Transactional Outbox** — паттерн: в одной транзакции с доменной записью пишем событие в таблицу `outbox`; фоновый
  relay публикует его в Kafka. Гарантирует, что событие не потеряется.
- **Computed-привычка** — привычка, которая закрывается автоматически по событию (например, «записать еду» =
  появился `food.entry.created` за день).
- **GoalLink** — связь цели с источником прогресса (привычкой или метрикой). Одна механика прогресса для всех целей.
