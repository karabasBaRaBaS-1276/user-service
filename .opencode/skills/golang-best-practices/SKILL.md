---
name: golang-best-practices
description: Go code review for best practices and anti-patterns — concurrency safety, clean architecture, design patterns, idiomatic Go, error handling, PostgreSQL syntax, query performance, migration safety. Use when reviewing or auditing Go services, HTTP handlers, repositories, SQL queries, or migrations. Ревью и аудит Go-кода и PostgreSQL-запросов, поиск антипаттернов. Review reports are produced in Russian.
license: MIT
metadata:
  source-repository: "https://github.com/saifoelloh/golang-best-practices-skill"
  source-version: "v3.0.0 (commit c774288, 2026-03-13)"
  copyright: "Copyright (c) 2026 saifoelloh — MIT License (LICENSE file in this folder)"
  adaptation: "user-service: domain gorm-query-patterns removed (project uses database/sql + pgx/v5 + golang-migrate, not GORM); 8 domains retained"
---

# Ревью Go-кода по best practices — адаптация для user-service

## Язык отчёта (обязательно)

Все отчёты ревью, выводы и рекомендации пиши **на русском языке**.
В исходном виде оставляй: идентификаторы правил (`critical-n-plus-one`), код, SQL,
пути к файлам, идентификаторы Go/PostgreSQL, тексты ошибок.

## Происхождение правил

Правила взяты из оригинального репозитория
[saifoelloh/golang-best-practices-skill](https://github.com/saifoelloh/golang-best-practices-skill)
(MIT-лицензия, автор saifoelloh, версия v3.0.0, коммит `c774288` от 2026-03-13).
Текст лицензии — в файле `LICENSE` в этой папке.

Адаптация под этот проект:

- Домен `gorm-query-patterns` (11 правил) удалён: проект не использует GORM.
- Остальные 8 доменов сохранены как в оригинале (77 правил).
- Примеры внутри правил могут использовать GORM — применяй заложенный в них
  принцип к фактическому стеку проекта (см. ниже), а не требуй внедрения GORM.

## Стек проекта (контекст применения правил)

- Go, слоистая архитектура: `domain → repository → service → transport (HTTP)`
  (подробнее — `docs/architecture.md` и `AGENTS.md`).
- PostgreSQL через `database/sql` + `pgx/v5/stdlib`; **не GORM**.
- Миграции: `golang-migrate`, файлы `migrations/NNNNNN_*.sql`, применяются при старте.
- Соответствие слоёв для правил clean-architecture:
  Delivery → `internal/transport/http`, Usecase → `internal/service`,
  Repository → `internal/repository/postgres`, Domain → `internal/domain/user`.
- Сгенерированный код (`*_gen.go`, `docs/actuator/`) не ревьюить как рукописный:
  правки в нём делаются через `api/openapi.yaml` и перегенерацию.

## Домены (8) и маршрутизация

| Домен | Правил | Когда применять |
|---|---|---|
| [concurrency-safety](concurrency-safety/SKILL.md) | 12 | горутины, каналы, race conditions, WaitGroup |
| [clean-architecture](clean-architecture/SKILL.md) | 9 | слои, направление зависимостей, DI, ответственность |
| [design-patterns](design-patterns/SKILL.md) | 13 | code smells, рефакторинг, паттерны GoF |
| [error-handling](error-handling/SKILL.md) | 14 | цепочки ошибок, коды ошибок PG, retry, контекст |
| [idiomatic-go](idiomatic-go/SKILL.md) | 7 | идиомы Go, интерфейсы, указатели |
| [postgresql-syntax](postgresql-syntax/SKILL.md) | 9 | сырой SQL, специфика PG, кавычки, placeholder'ы |
| [query-performance](query-performance/SKILL.md) | 7 | N+1, индексы, EXPLAIN, пул соединений |
| [migration-safety](migration-safety/SKILL.md) | 6 | zero-downtime изменения схемы, откаты |

Степень важности по префиксу идентификатора правила:
`critical-*` (17), `high-*` (26), `medium-*` (29), `arch-*` (5).

```
Конкурентность/каналы/горутины        → concurrency-safety
Слои/зависимости/DI/ответственность   → clean-architecture
Сложная логика/рефакторинг/smells     → design-patterns
Указатели/интерфейсы/идиомы           → idiomatic-go
Ошибки БД/коды PG/errors.Is/As        → error-handling
Сырой SQL/PG-функции/синтаксис        → postgresql-syntax
Медленные запросы/индексы/N+1/пул     → query-performance
ALTER TABLE/миграции/откаты           → migration-safety
Полный аудит                          → все 8 доменов
```

## Как работать с правилами

1. Определи подходящий домен(ы) по маршрутизации выше.
2. Прочитай `SKILL.md` домена — в нём список правил и примеры нарушений.
3. Для каждого кандидата на нарушение открой подробный файл правила в
   `<домен>/rules/` и ссылайся на его идентификатор в отчёте.
4. Для углубления смотри `references/`: `deep-dive.md` (коды ошибок PostgreSQL
   с примерами на pgx), `error-handling-guide.md`, `design-patterns-research.md`,
   `refactoring-guru-analysis.md`.
5. Не репорть нарушения правил, применимых только к GORM: если принцип переносится
   на `database/sql` + `pgx` — репортить с пометкой о соответствии; если нет — пропустить.

## Формат отчёта (на русском)

```
## Ревью: <область>. Нарушений: N

### <rule-id> — файл: path/to/file.go
**Важность**: CRITICAL / HIGH / MEDIUM / ARCH
**Проблема**: что не так
**Влияние**: почему это важно
**Исправление**: как починить
**Пример**:
​```go
// исправленный код
​```
```

Если нарушений в домене нет — коротко укажи это одной строкой.

## Смежные знания проекта

- Соглашения и антипаттерны проекта: `AGENTS.md` в корне и `internal/*/AGENTS.md`.
- Архитектура: `docs/architecture.md`; работа с БД: `docs/database.md`.