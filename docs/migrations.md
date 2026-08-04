# Goose — шпаргалка по миграциям

> Здесь — механика goose: команды, формат файла, типичные грабли.

## Команды (task)

| Команда | Что делает |
|---|---|
| `task migrate-create NAME=create_users` | Создать новый файл миграции |
| `task migrate-up` | Применить все новые миграции |
| `task migrate-down` | Откатить последнюю миграцию |
| `task migrate-status` | Показать статус всех миграций |
| `task migrate-reset` | Откатить ВСЕ миграции |
| `task migrate-up-prod` / `-down-prod` / `-status-prod` | То же против prod (через образ migrator) |

---

## Структура файла миграции

```sql
-- +goose Up
-- SQL для применения миграции

-- +goose Down
-- SQL для отката миграции
```

Правила:
- `-- +goose Up` — обязательная аннотация
- `-- +goose Down` — опциональная, но должна идти ПОСЛЕ Up
- Аннотации регистронезависимы: `Up`, `up`, `UP` — одно и то же
- Без ведущих пробелов перед `--`

---

## Аннотации

### Сложные выражения (PL/pgSQL, триггеры)

Если внутри выражения есть точки с запятой — оберни в `StatementBegin/StatementEnd`:

```sql
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
```

### Без транзакции

Некоторые операции нельзя выполнять внутри транзакции
(например `CREATE INDEX CONCURRENTLY` на живой таблице):

```sql
-- +goose no transaction

-- +goose Up
CREATE INDEX CONCURRENTLY idx_users_email ON users(email);

-- +goose Down
DROP INDEX idx_users_email;
```

### Подстановка переменных окружения

```sql
-- +goose envsub on

-- +goose Up
INSERT INTO config (region) VALUES ('${APP_REGION}');
```

---

## UUID в PostgreSQL 18

| Функция | Версия | Описание |
|---|---|---|
| `uuidv7()` | v7 | **Нативная с PG 18.** Временно-упорядоченный → дружит с btree-индексом. Стандарт проекта для PK |
| `gen_random_uuid()` / `uuidv4()` | v4 | Случайный, встроенный (алиас `uuidv4()` добавлен в PG 18) |
| `uuid_generate_v*()` | v1/v4 | Расширение `uuid-ossp` — на PG 18 не нужно |

```sql
-- Стандарт проекта (никаких расширений не требуется):
id UUID PRIMARY KEY DEFAULT uuidv7()
```

---

## Пример: таблица в стиле проекта

```sql
-- +goose Up
CREATE TABLE films
(
    id         UUID        PRIMARY KEY DEFAULT uuidv7(),
    title      TEXT        NOT NULL,
    year       SMALLINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER set_timestamp_films
    BEFORE UPDATE ON films
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_timestamp();  -- функция из 0001_initialize

-- +goose Down
DROP TABLE IF EXISTS films;
```

Замечания:
- UNIQUE/PK уже создают индекс — отдельный `CREATE INDEX` на ту же колонку
  не нужен; а вот FK-колонки индексируются только вручную.
- Комментарии в SQL — на английском (правило языка проекта).

---

## Именование файлов

```
migrations/
  20260527085418_create_users_table.sql
  20260527124410_create_verification_codes_table.sql
```

`task migrate-create NAME=add_sessions_table` сам проставит timestamp.

---

## Как работает goose внутри

- Хранит состояние в таблице `goose_db_version` в твоей БД
- Каждая миграция выполняется в транзакции (если не указано `no transaction`)
- При `up` применяет все миграции, которых ещё нет в `goose_db_version`
- При `down` откатывает только последнюю
