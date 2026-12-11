# Регистрация и логин

## Текстовое описание

**Регистрация:** клиент шлёт `POST /api/v1/auth/register {email, password}`. Gateway (rate-limit по IP: 5 попыток/мин)
проксирует по gRPC в user-service. User-service проверяет, что email не занят, хэширует пароль (bcrypt),
создаёт `User` + `Profile` + `Settings` + `RefreshToken` в одной транзакции, пишет событие `user.registered` в `outbox`
в той же транзакции. Отвечает 201 с токенами. Outbox-relay публикует `user.registered` в Kafka. `tag-service` потребляет
событие и «сеет» стартовые теги (7 сфер жизни) в `tag_db` + `entity_tags` не нужны (сущностей ещё нет).

**Логин:** клиент шлёт `POST /api/v1/auth/login {email, password}`. Gateway → user-service. User-service находит по
email, сверяет bcrypt-хэш, генерирует access JWT (15 мин) + refresh token (7 дней, сохраняет в `refresh_tokens`),
отвечает. Gateway ставит refresh в HttpOnly cookie (для веба) и отдаёт access в теле.

**Refresh:** клиент шлёт `POST /api/v1/auth/refresh` с refresh-токеном (cookie или тело). Gateway → user-service.
User-service проверяет refresh в БД, что не отозван и не истёк, выдаёт новый access + ротирует refresh (старый помечает
revoked).

**Авторизованный запрос:** клиент шлёт `GET /api/v1/profile` с `Authorization: Bearer <access>`. Gateway валидирует
JWT (подпись, exp), извлекает `user_id`, `email`, кладёт `X-User-Id` в заголовок и проксирует в user-service. Внутренние
сервисы доверяют этому заголовку (они в приватной сети).

### Регистрация

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant GW as gateway
    participant USR as user-service
    participant UDB as user_db
    participant OB as outbox
    participant KFK as Kafka
    participant TAG as tag-service
    participant TDB as tag_db

    C->>GW: POST /api/v1/auth/register {email, password}
    GW->>GW: rate-limit (IP): 5/мин
    GW->>USR: gRPC Register(email, password)
    USR->>UDB: SELECT user WHERE email=?
    UDB-->>USR: not found
    USR->>USR: bcrypt(password)
    USR->>UDB: BEGIN TX
    USR->>UDB: INSERT User, Profile, Settings
    USR->>OB: INSERT outbox(user.registered) [same TX]
    USR->>UDB: COMMIT
    USR-->>GW: {user_id, access_jwt, refresh_token}
    GW-->>C: 201 {access, refresh}
    Note over OB,KFK: outbox-relay (async)
    OB->>KFK: publish user.registered
    KFK->>TAG: consume user.registered
    TAG->>TDB: seed 7 system tags for user_id
```

**Ключевые моменты:** outbox пишется в той же транзакции, что и доменная запись — это гарантирует, что событие не
потеряется. Refresh-токен ротируется при каждом обновлении (защита от кражи). Gateway не ходит в БД — он только
валидирует JWT по публичному ключу.

### Логин

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant GW as gateway
    participant USR as user-service
    participant UDB as user_db

    C->>GW: POST /api/v1/auth/login {email, password}
    GW->>USR: gRPC Login(email, password)
    USR->>UDB: SELECT user WHERE email=?
    UDB-->>USR: user
    USR->>USR: bcrypt.Compare(password, hash)
    USR->>UDB: INSERT refresh_tokens(token, expires)
    USR-->>GW: {access_jwt, refresh_token}
    GW-->>C: 200 {access, refresh} + HttpOnly cookie
```

### Авторизованный запрос

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant GW as gateway
    participant USR as user-service
    participant UDB as user_db

    C->>GW: GET /api/v1/profile [Authorization: Bearer access]
    GW->>GW: parse JWT (signature, exp)
    GW->>GW: extract user_id
    GW->>USR: gRPC GetProfile(X-User-Id: uuid)
    USR->>UDB: SELECT profile WHERE user_id=?
    UDB-->>USR: profile
    USR-->>GW: Profile
    GW-->>C: 200 Profile
```

### Refresh

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant GW as gateway
    participant USR as user-service
    participant UDB as user_db

    C->>GW: POST /api/v1/auth/refresh (cookie)
    GW->>USR: gRPC Refresh(refresh_token)
    USR->>UDB: SELECT refresh_tokens WHERE token=? AND revoked=false
    UDB-->>USR: valid
    USR->>UDB: UPDATE refresh_tokens SET revoked=true (rotation)
    USR->>UDB: INSERT new refresh_token
    USR-->>GW: {new_access, new_refresh}
    GW-->>C: 200 {access} + new HttpOnly cookie
```
