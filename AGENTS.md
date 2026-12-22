# БАЗА ЗНАНИЙ ПРОЕКТА: user-service

**Сгенерировано:** 2026-12-20
**Коммит:** 1881407
**Ветка:** feature/1

## ОБЗОР
`user-service` — Go-микросервис управления пользователями и аутентификации (JWT).
Слоистая (clean) архитектура: `domain → repository → service → transport (HTTP)`;
сборка всего в composition root `internal/app`. API — гибрид: бизнес-часть **API-First**
(oapi-codegen из `api/openapi.yaml`), actuator — **Code-First** (swaggo).

> Полное описание слоёв и направления зависимостей — в `docs/architecture.md`.
> Здесь — только операционное знание для агента, без дублирования README.

## ПРОЦЕСС РАБОТЫ (обязательно)
- **Все правки — только по issue**: любые изменения в репозитории (код, конфиги, документация,
  миграции, зависимости и т.п.) выполняются по issue, оформленному в
  https://github.com/karabasBaRaBaS-1276/user-service/issues.
- **Согласование формулировки**: перед созданием issue агент обязан показать пользователю
  предлагаемые заголовок и описание и получить явное одобрение. Без одобрения issue не создавать.
- **Ветки, коммиты и PR**: ветка от актуального `origin/trunk` в формате `feature/issue-<N>` или
  `bugfix/issue-<N>`; сообщения коммитов и заголовки PR — Conventional Commits
  `<type>[(scope)][!]: описание`; перед git-операциями (ветка, коммит, push, PR) применять
  скилл `git-helper` (формат, примеры и словарь `scope` — в скилле).
- **Проверка перед коммитом**: перед каждым коммитом прогнать `go test -count=1 ./... -cover`,
  `go vet ./...`, `golangci-lint run`; показать пользователю изменения (`git diff`) и предложить
  самостоятельно проверить результат. Коммит выполнять только после явного подтверждения
  пользователя.
- **PR**: в теле PR указывать `Closes #<N>` (или `Fixes #<N>`); merge — только при зелёном CI
  (`gh pr checks <pr> --watch`).

## СКИЛЛЫ (`.opencode/skills/`)
- `git-helper` — применять перед git-операциями (ветка, коммит, push, PR): TBD-процесс, формат веток/коммитов/PR
  (Conventional Commits), проверки размера и возраста ветки, согласование `diff` и текста коммита, `gh` для PR, зелёный CI.
- `golang-best-practices` — ревью и аудит Go-кода и PostgreSQL-запросов/миграций
  (clean architecture, concurrency, error handling, idiomatic Go, query performance, migration safety).

## СТРУКТУРА
```text
user-service/
├── cmd/server/main.go        # точка входа: флаги, конфиг, логгер, app.New + Run
├── api/openapi.yaml          # контракт бизнес-API (source of truth) + gen.go
├── config/                   # конфиги окружений (production.yaml)
├── internal/
│   ├── app/                  # composition root: сборка + жизненный цикл  → internal/app/AGENTS.md
│   ├── config/               # структура Config, embedded default.yaml, env-подстановка
│   ├── domain/user/          # ЧИСТЫЙ домен + интерфейсы репозиториев
│   ├── service/              # бизнес-логика (use cases)
│   ├── repository/postgres/  # реализации репозиториев (pgx / database/sql)
│   └── transport/http/       # HTTP: router, middleware, handler, response → internal/transport/http/AGENTS.md
├── pkg/logger/               # публичный логгер (zap + lumberjack)
├── migrations/               # SQL-миграции (golang-migrate, NNNNNN_*.up/down.sql)
└── docs/                     # architecture.md, database.md, actuator/ (swagger)
```

## КУДА СМОТРЕТЬ
| Задача | Где |
|---|---|
| Точка входа, флаги запуска | `cmd/server/main.go` |
| Порядок сборки DI, lifecycle | `internal/app/app.go` (+ `internal/app/AGENTS.md`) |
| Структура Config, загрузка, env | `internal/config/config.go` |
| Доменные типы + интерфейсы хранилищ | `internal/domain/user/` |
| Бизнес-логика | `internal/service/` |
| Доступ к PostgreSQL | `internal/repository/postgres/` |
| Маршруты HTTP | `internal/transport/http/router.go` |
| Сгенерированный API-код (НЕ править) | `internal/transport/http/handler/user/*_gen.go` |
| Рукописная логика API-хендлера | `internal/transport/http/handler/user/handler.go` |
| Health / info (actuator) | `internal/transport/http/handler/actuator/` |
| Middleware (recover / request_id / logging) | `internal/transport/http/middleware/` |
| Формат ошибки HTTP | `internal/transport/http/response/error.go` |
| Логгер | `pkg/logger/logger.go` |
| Контракт OpenAPI | `api/openapi.yaml` |
| Миграции БД | `migrations/` |
| CI | `.github/workflows/ci.yml` |

## КАРТА КОДА
_(LSP/ast-grep недоступны — центральность ссылок не измерялась.)_

| Символ | Тип | Расположение | Роль |
|---|---|---|---|
| `App` / `New` / `Run` | struct/func | `internal/app/app.go` | жизненный цикл приложения |
| `initDB` | func | `internal/app/db.go` | pgx DSN, Ping, CREATE SCHEMA + search_path |
| `runMigrations` | func | `internal/app/migrate.go` | golang-migrate `Up()` при старте |
| `initRepositories` / `initServices` | func | `internal/app/repositories.go`, `services.go` | сборка слоёв |
| `Config` / `Load` | struct/func | `internal/config/config.go` | конфиг + env-подстановка |
| `PersonRepository`, `UserCredentialRepository` | interface | `internal/domain/user/` | контракты хранилищ (домен) |
| `PersonService` / `personService` | interface/struct | `internal/service/` | бизнес-логика |
| `Deps` | struct | `internal/transport/http/deps.go` | зависимости HTTP-слоя |
| `NewRouter` | func | `internal/transport/http/router.go` | регистрация маршрутов + middleware |
| `StrictServerInterface` | interface (gen) | `handler/user/server_gen.go` | контракт бизнес-API (реализует `PersonHandler`) |
| `Middleware` | type | `transport/http/middleware/middleware.go` | `func(http.Handler) http.Handler` |
| `FromContext` | func | `middleware/logging.go` | request-scoped логгер из ctx |

## СОГЛАШЕНИЯ (отличия от стандартного)
- **Роутинг** — стандартный `http.NewServeMux` с method-patterns (`"GET /path"`, Go 1.22+).
- **Request-scoped логгер**: хендеры берут логгер через `middleware.FromContext(r.Context())`,
  а не глобальный `zap.L()`.
- **Ошибки HTTP** — только через `response.NewError(status, err, details, causes)` → `ErrorResponse`.
- **Конфиг**: базой служит embedded `internal/config/default.yaml`; внешний файл переопределяет;
  подстановка env `${VAR:-default}`. Секреты — только из env (`DB_PASSWORD`, `JWT_SECRET`, `DB_HOST`).
- **БД**: драйвер `pgx/v5/stdlib` + `database/sql`. Схема из `cfg.Database.Schema`; при старте
  выполняются `CREATE SCHEMA IF NOT EXISTS` + `SET search_path`.
- **Миграции**: `golang-migrate`, файлы `migrations/NNNNNN_name.{up,down}.sql`,
  применяются автоматически при старте (`file://migrations`).
- **Когенерация бизнес-API**: oapi-codegen через Go tooling (`go tool oapi-codegen`),
  конфиги `handler/user/config_{models,server}.yaml`, директивы `//go:generate` в `api/gen.go`.
- **Тесты**: unit — testify (`require`/`assert`), мок БД через `go-sqlmock`, без build-tag.
  Интеграционные — `//go:build integration` + `// +build integration` (обе строки),
  реальный Postgres через testcontainers (`postgres:15.4`), `TestMain` + package-level `testDB`.

## АНТИПАТТЕРНЫ (этот проект)
- **НЕ редактировать сгенерированное**: `handler/user/server_gen.go`, `handler/user/models_gen.go`,
  `docs/actuator/actuator_docs.go`, `docs/actuator/actuator_swagger.yaml`.
  Менять контракт → править `api/openapi.yaml` и перегенерировать (подробнее в `internal/transport/http/AGENTS.md`).
- **Чистота домена**: в `internal/domain/` нельзя упоминать БД, HTTP, логгер, конфиг, JWT.
- **Направление зависимостей — внутрь**: нижний слой не знает о верхнем (подробнее в `docs/architecture.md`).
- **Реализовать только `StrictServerInterface`**; базовый `ServerInterface` игнорируется.
- **Сгенерированные DTO (`models_gen.go`) — только для транспорта.** В хендлере маппить их
  в доменные сущности; не проталкивать OpenAPI-типы в domain/service.
- **HTTP-слой знает только `Deps`**, а не агрегат `Services` из `internal/app`.
- **`config.loadYAMLWithEnv` паникует**, если обязательная env-переменная (`${VAR}` без `:-default`) не задана.
- **Многие методы — намеренные заглушки** (`panic("unimplemented")`, `"метод ... не реализован"`).
  Проект в активной разработке: не «чинить» угадыванием — сверяться с `api/openapi.yaml`.

## КОМАНДЫ
```bash
# Запуск
go run cmd/server/main.go --env production
go run cmd/server/main.go --config config/production.yaml
DB_PASSWORD=... JWT_SECRET=... go run cmd/server/main.go --config config/production.yaml

# Тесты
go test -v -count=1 ./... -cover                      # unit
go test -v -count=1 -tags=integration ./... -cover    # integration (нужен Docker)

# Линт / статанализ
go vet ./...
golangci-lint run
golangci-lint run --build-tags=integration ./...

# Когенерация бизнес-API (из api/openapi.yaml)
go generate ./...
# или напрямую:
go tool oapi-codegen -config internal/transport/http/handler/user/config_server.yaml api/openapi.yaml

# Swagger для actuator (Code-First)
swag init -g cmd/server/main.go -o docs/actuator --instanceName actuator --outputTypes go,yaml
```

## ЗАМЕТКИ (gotchas)
- Флаги запуска: `--config`, `--version`, `--env`, `--init-app`.
- Порты: default `8080`, production `8090`. Swagger UI: `/{serviceName}/swagger/api/`
  и `/{serviceName}/swagger/actuator/`; spec: `/{serviceName}/swagger/openapi.json`.
- Health: `GET /{serviceName}/actuator/health/liveness`, `/{serviceName}/actuator/health/readiness`, `/{serviceName}/actuator/info`.
  Readiness проверяет ping БД + `schema_migrations.version/dirty`; `dirty` → 503.
- Actuator Swagger: `basePath` выставляется в рантайме в `NewRouter` как `/{serviceName}/actuator`,
  `host` пустой (UI берёт текущий origin); статические `docs/actuator/*` генерируются с `@BasePath
  /user-service/actuator` (для дефолтного `service_name`), а для другого имени сервиса работает
  рантайм-оверрайд.
- `go.mod` содержит oapi-codegen как `tool` (Go 1.24+); вызывать через `go tool oapi-codegen`.
- `server_gen.go` помечен `//go:build go1.22`.
- Значения БД по умолчанию: name `my_bank`, schema `user_service`, user `go_user_service`.
- Для русских сообщений об ошибках БД рекомендуется `lc_messages=Russian_Russia.utf8`
  (подробнее в `docs/database.md`).
- CI (GitHub Actions) запускается на push/PR в ветку `trunk`; Go `1.25.5`;
  гоняет `go vet` + golangci-lint + тесты с `-tags=integration`.