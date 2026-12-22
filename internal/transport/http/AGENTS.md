# internal/transport/http — HTTP-транспорт

## ОБЗОР
Приём и обработка HTTP-запросов, валидация, вызов сервисов, форматирование ответов.
Бизнес-логики нет. Знает только `Deps`, не агрегат `Services` из `internal/app`.

## СТРУКТУРА
- `router.go` — `NewRouter`: регистрация маршрутов + сборка middleware.
- `server.go` — `NewServer`: `http.Server` из `cfg` (Addr, Read/Write/Idle timeouts).
- `deps.go` — `Deps{Person service.PersonService; DB *sql.DB; Config *config.Config}`.
- `handler/actuator/` — liveness / readiness / info (Code-First, swag-аннотации).
- `handler/user/` — бизнес-API: `*_gen.go` (сгенерировано) + `handler.go` (рукописный `PersonHandler`).
- `middleware/` — `Recover`, `RequestID`, `Logging` + `FromContext`.
- `response/error.go` — `ErrorResponse` + `NewError`.

## РОУТИНГ (стандартный `http.NewServeMux`, method-patterns)
- Actuator: `GET /{serviceName}/actuator/health/liveness`, `/{serviceName}/actuator/health/readiness`, `/{serviceName}/actuator/info`.
- Swagger: `GET /{serviceName}/swagger/actuator/`, `/{serviceName}/swagger/api/`, `/{serviceName}/swagger/openapi.json`.
- Бизнес-API: через `userapi.HandlerWithOptions(strictHandler, options)`, BaseURL `/{serviceName}/api/v1`;
  ошибки валидации OpenAPI → `customErrorHandler` (400 + `ErrorResponse`, логируется как Warn).

## MIDDLEWARE (порядок применения, снаружи внутрь)
`Recover` → `RequestID` → `Logging` → mux.
- `Recover`: ловит panic → 500 + `ErrorResponse`, пишет stacktrace.
- `RequestID`: берёт или генерит `X-Request-ID`, проставляет в заголовки запроса и ответа.
- `Logging`: кладёт request-scoped логгер (`logger.WithRequest`) в ctx, перехватывает status code.
- **Хендеры берут логгер через `middleware.FromContext(r.Context())`.**

## КОДОГЕНЕРАЦИЯ — ГЛАВНАЯ ГРАНИЦА
**Сгенерировано, НЕ РЕДАКТИРОВАТЬ:**
- `handler/user/server_gen.go` — strict-server + embedded spec, помечен `//go:build go1.22`, «DO NOT EDIT».
- `handler/user/models_gen.go` — DTO-модели, «DO NOT EDIT».
- `docs/actuator/actuator_docs.go`, `docs/actuator/actuator_swagger.yaml` — генерит swaggo.

**Перегенерация:**
```bash
go generate ./...   # бизнес-API из api/openapi.yaml (директивы в api/gen.go)
# либо точечно:
go tool oapi-codegen -config internal/transport/http/handler/user/config_server.yaml api/openapi.yaml
swag init -g cmd/server/main.go -o docs/actuator --instanceName actuator --outputTypes go,yaml
```

**Правила:**
- Изменить контракт → править `api/openapi.yaml`, затем перегенерировать; руками править только `handler.go` (мапперы).
- Реализовать **только `StrictServerInterface`** (`PersonHandler` в `handler.go`); `ServerInterface` игнорируется.
- DTO из `models_gen.go` — только для HTTP; в хендлере маппить в доменные сущности (`internal/domain/user`).
  Не проталкивать OpenAPI-типы в domain/service.

## АНТИПАТТЕРНЫ
- Править `*_gen.go` или `actuator_*` вручную — затрётся при перегенерации.
- Пускать бизнес-логику в хендлеры: они только мапят DTO ↔ domain и зовут сервис.
- Использовать глобальный логгер вместо `FromContext`.
- Формировать HTTP-ошибки мимо `response.NewError`.