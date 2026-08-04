# go-kino

Backend онлайн-кинотеатра на Go: REST API, JWT-аутентификация с ротацией
refresh-сессий, регистрация по email или телефону с подтверждением кодом,
асинхронная доставка кодов через outbox, rate limiting и журнал изменений.

Вся разработка идёт внутри Docker — Go на хосте не нужен.

## Стек

| Компонент | Что используется |
|---|---|
| Язык | Go 1.26 |
| HTTP | chi v5, rs/cors |
| БД | PostgreSQL 18 (pgx/pgxpool), миграции — goose |
| Кэш / лимиты | Redis 8 |
| Логи | zerolog |
| Конфиг | cleanenv |
| Валидация | go-playground/validator |
| Токены | golang-jwt v5 (access), opaque + SHA-256 (refresh) |
| API-документация | swag v2 + Swagger UI (offline, ассеты вшиты в бинарь) |
| Почта | SMTP (в dev — mailpit) |
| Оркестрация | Docker Compose, Taskfile |
| Линтер | golangci-lint v2 (~60 линтеров) |

## Запуск

```bash
cp .env.example .env      # заполнить секреты (JWT_ACCESS_SECRET, пароли)
task up                   # поднять dev-окружение
task migrate-up           # применить миграции (обязательно на первом запуске)
task health               # проверка: 200 OK, postgres + redis доступны
```

Дальше: `task logs`, `task sh`, `task psql`, `task down`.
Полный список команд — `task` без аргументов.

| Сервис | Адрес (dev) |
|---|---|
| API | `http://localhost:${APP_PORT_EXTERNAL}` |
| Swagger UI | `http://localhost:${APP_PORT_EXTERNAL}/docs` |
| Mailpit (перехват писем) | `http://localhost:8025` |
| PostgreSQL | `127.0.0.1:${POSTGRES_PORT_EXTERNAL}` |
| Redis | `127.0.0.1:${REDIS_PORT_EXTERNAL}` |

## Проверка и сборка

```bash
task check        # линтер + тесты с -race (перед коммитом)
task test-cover   # покрытие
task docs         # регенерация OpenAPI-спеки из аннотаций хендлеров
task build-prod   # сборка production-образа
```

## Архитектура

Package-by-domain: пакет — это ограниченный контекст, а слои
(transport → service → repository) живут файлами внутри пакета.

```
cmd/kinodom/            точка входа, graceful shutdown
config/                 единственное место парсинга env (cleanenv)
internal/
  app/                  ручная DI-сборка графа зависимостей и жизненный цикл
  router/               chi-роутер, публичные и защищённые группы маршрутов
  middleware/           auth, rate limit, security headers, лимит тела запроса
  domain/               чистое ядро: модели и типизированные ошибки
  identity/             аутентификация, регистрация, пользователи
  health/               readiness-пробы зависимостей
  audit/                журнал изменений (кто, что, из чего во что)
  apidocs/              Swagger UI и спека
  transport/http/web/   Bind (decode + validate) и Fail (error → HTTP)
  template/             HTML-шаблоны писем
pkg/                    переиспользуемое: server, logger, mailer, token,
                        database/postgres, cache/redis, ratelimit, pagination,
                        respond, validator, randutil, search/elasticsearch
migrations/             SQL-миграции goose
```

Ключевые решения:

- **Ошибки** — одна типизированная `domain.Error{Kind, Code, Message, Field}`.
  Транспорт переводит `Kind` в HTTP-статус единственной таблицей, поэтому новая
  доменная ошибка не требует правок в транспортном слое.
- **Формат ответа** — `{success: true, data}` либо
  `{success: false, error, code?, details?}`; `code` машинный, `details` —
  список ошибок по полям для 422.
- **Интерфейсы объявляет потребитель** — узкие порты на границах слоёв,
  конструкторы возвращают конкретные типы.
- **DI вручную** — граф собирается обычным кодом и проверяется компилятором,
  без фреймворков и рефлексии.
- **Атомарность в БД, а не в Go** — «прочитал → проверил → записал» заменяется
  условным `UPDATE ... WHERE` или `INSERT ... ON CONFLICT ... WHERE` с
  `RETURNING` в качестве сигнала.

## API

Все прикладные маршруты — под `/api/v1`. Access-токен передаётся заголовком
`Authorization: Bearer <token>`.

| Метод | Путь | Доступ | Назначение |
|---|---|---|---|
| `GET` | `/health` | публично | Статус сервиса и зависимостей |
| `POST` | `/api/v1/registration` | публично | Регистрация по email **или** телефону |
| `POST` | `/api/v1/registration/code/verify` | публично | Подтверждение кода |
| `POST` | `/api/v1/registration/code/resend` | публично | Повторная отправка кода |
| `POST` | `/api/v1/auth/login` | публично | Вход по email или телефону |
| `POST` | `/api/v1/auth/refresh` | публично | Ротация пары токенов |
| `POST` | `/api/v1/auth/logout` | публично | Отзыв refresh-сессии |
| `GET` | `/api/v1/users/me` | Bearer | Текущий пользователь |

Заголовок `X-Client-Type: web | native` управляет транспортом refresh-токена:
`web` (по умолчанию) получает его в HttpOnly-cookie, `native` — в теле ответа.

## Безопасность

- Refresh-токены — opaque-секреты из `crypto/rand`; в БД хранится только
  SHA-256. Одноразовые, с ротацией внутри «семьи»; повторное использование
  уже отработанного токена отзывает всю семью целиком.
- Access-JWT принимается только с HS256 и с проверкой `typ` — refresh не
  пройдёт как access и наоборот.
- Единый ответ на неверный вход независимо от того, существует аккаунт или нет;
  тайминг выровнен холостым bcrypt.
- Коды подтверждения: `crypto/rand` без bias, сравнение constant-time, лимит
  попыток и TTL на уровне схемы БД, атомарный cooldown на повторную отправку.
- Rate limiting публичной auth-группы: fixed-window в Redis на связку IP + путь,
  ответ 429 с `Retry-After`, fail-open при недоступности Redis.
- Лимит тела запроса, `X-Content-Type-Options: nosniff`, CORS по whitelist.
- Защита от header injection в письмах, дедлайн на весь SMTP-диалог, STARTTLS.
- Swagger в production не монтируется вовсе — это гарантия в коде, а не флаг.
- Контейнеры: `no-new-privileges`, `cap_drop: ALL`, non-root, в prod —
  read-only ФС; порты в dev слушают только loopback.

## База данных

- `text` вместо `varchar(n)`, `timestamptz` вместо `timestamp`, `numeric` для
  денег, `jsonb` вместо `json`.
- Первичные ключи — `UUID DEFAULT uuidv7()`: время-упорядоченные, дружелюбные
  к btree.
- Флаги-события хранятся как nullable `timestamptz` (`verified_at`,
  `revoked_at`): `NULL` — не произошло, дата — когда произошло.
- Дефолтная коллация — ICU `ru-RU`, корректная сортировка кириллицы.
- Индексы на FK создаются явно — PostgreSQL не делает этого автоматически.

Шпаргалка по миграциям — [docs/migrations.md](docs/migrations.md).

## Тесты

Table-driven на stdlib `testing`, гоняются с `-race`. Юнит-тесты работают против
fake-реализаций портов; интеграционные — против живых postgres и mailpit из
dev-окружения и самоскипаются, если окружение не поднято.
