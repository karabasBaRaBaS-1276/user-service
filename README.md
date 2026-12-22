# user-service

[![CI Status](https://github.com/karabasBaRaBaS-1276/user-service/actions/workflows/ci.yml/badge.svg)](https://github.com/karabasBaRaBaS-1276/user-service/actions/workflows/ci.yml)

## Описание

`user-service` — бэкенд‑сервис управления пользователями и их аутентификацией, реализованный на Go.

Сервис отвечает за:

* учет пользователей системы;
* хранение и управление персональными данными пользователя;
* хранение учетных данных (логин / пароль в зашифрованном виде);
* аутентификацию пользователей и выдачу JWT‑токенов доступа;
* предоставление HTTP API для работы с пользователями.

Сервис предназначен для использования как самостоятельный backend‑компонент и может быть частью монолитного приложения или модульного монолита.

---

## Функциональные возможности

* CRUD‑операции над пользователями
* Аутентификация по логину и паролю
* Выдача JWT access‑token
* Валидация входных данных
* Явное разделение:

  * доменной логики
  * транспортного слоя (HTTP)
  * работы с хранилищем

---

## Архитектура

Проект построен с опорой на идиоматичные практики Go:

* код — основной источник истины;
* HTTP рассматривается как транспорт;
* бизнес‑логика изолирована от деталей хранения и доставки;
* зависимости направлены извне внутрь.

Высокоуровневая структура:

```text
user-service/
  ├── api/                    // OpenAPI контракт (временный)
  ├── cmd/
  │   ├── server/             // основной HTTP сервер
  ├── config/                 // файлы конфигураций для разных окружений
  ├── docs/
  │   ├── actuator/           // Сгенерированный Swagger для системных ручек
  │   └── ...                 // Прочая документация (mkdocs)
  ├── internal/
  │   ├── app/                // сборка и запуск приложения
  │   ├── config/             // конфигурации
  │   ├── auth/               // аутентификация и токены
  │   ├── user/               // домен пользователей
  │   ├── transport/http/     // HTTP handlers, router, middleware
  │   ├── service/            // бизнес-логика (use cases).
  │   ├── repository/         // работа с хранилищем
  │   └── domain/             // чистые структуры и бизнес-типы
  ├── pkg/
  │   └── logger/             // публичный логгер
  ├── migrations/             // миграции для БД
  ├── go.mod
  └── README.md
```

---

## API и Документация

В проекте используется гибридный подход к документированию и разработке API.
Сервис предоставляет интерактивную документацию Swagger UI, разделенную по зонам ответственности:

### 1. Бизнес-логика (Person API) — API-First

Для основных бизнес-интерфейсов используется подход "сначала контракт".

* **Источник истины:** `api/openapi.yaml` (встроено в бинарник через `embedded-spec: true`).
* **Реализация:** Автоматическая кодогенерация интерфейсов, моделей и "строгого" сервера с помощью `oapi-codegen`.
* **Артефакты:** `internal/transport/http/handler/user/*_gen.go`.
* **Swagger UI:**
  * development (порт 8080): http://localhost:8080/user-service/swagger/api/
  * production (порт 8090): http://&lt;host&gt;:8090/user-service/swagger/api/
* **Спецификация (JSON):**
  * development: http://localhost:8080/user-service/swagger/openapi.json
  * production: http://&lt;host&gt;:8090/user-service/swagger/openapi.json

В спецификации `servers` задан относительно: `/user-service/api/v1`, поэтому Swagger UI подставляет текущий origin (хост и порт, с которого открыта страница).

### 2. Инфраструктурный слой (Actuator) — Code-First

Документация для мониторинга и управления состоянием приложения. Сгенерирована на основе декларативных комментариев в коде и `swaggo`.

* **Источник истины:** Комментарии к хендлерам в `internal/transport/http/handler/actuator/`.
* **Артефакт:** `docs/actuator/actuator_swagger.yaml`.
* **Swagger UI:**
  * development (порт 8080): http://localhost:8080/user-service/swagger/actuator/
  * production (порт 8090): http://&lt;host&gt;:8090/user-service/swagger/actuator/
* **Спецификация (JSON):**
  * development: http://localhost:8080/user-service/swagger/actuator/doc.json
  * production: http://&lt;host&gt;:8090/user-service/swagger/actuator/doc.json

`basePath` для actuator-доков выставляется в рантайме как `/{serviceName}/actuator`, а `host` пустой — Swagger UI использует текущий origin.

### 3. Эндпоинты мониторинга (Healthchecks)

Используются оркестраторами (Kubernetes/Docker) для контроля состояния сервиса.
Actuator, как и бизнес-API, доступен под префиксом сервиса `/{serviceName}` (для `user-service` это `/user-service/actuator`):

* `GET /user-service/actuator/health/liveness` — проверка того, что сервис запущен.
* `GET /user-service/actuator/health/readiness` — проверка готовности (наличие связи с БД).
* `GET /user-service/actuator/info` — информация о версии и среде окружения.

---

## Аутентификация

Сервис реализует базовую аутентификацию пользователей:

* проверка учетных данных (логин / пароль);
* генерация JWT access‑token;
* использование токена для доступа к защищённым эндпоинтам.

JWT и механизмы аутентификации не проникают в доменную модель пользователя и рассматриваются как деталь реализации транспортного слоя.

### JWKS: открытые ключи для проверки JWT

Потребителям API необходимо проверять подпись JWT-токенов, которые выдаёт сервис.
Для этого сервис предоставляет эндпоинт выдачи открытых ключей в формате JWKS (JSON Web Key Set):

* `GET /user-service/api/v1/oauth/jwks`

При успехе (HTTP 200) возвращается JSON-объект с полем `keys`, содержащим массив объектов Jwk:

```json
{
  "keys": [
    {
      "kid": "bacb9098-51ff-4163-9574-829aa0af3f0f",
      "kty": "RSA",
      "use": "sig",
      "alg": "RS256",
      "n": "3yYTW-HE9ouAePYxDGezssYfs3xvMtT-YsJ2TLxIae2rHhkU62sBE_cGctX4NuMm0",
      "e": "AQAB"
    }
  ]
}
```

Поля каждого ключа в массиве `keys`:

* `kid`: уникальный идентификатор ключа;
* `kty`: тип ключа (например, RSA);
* `use`: назначение ключа (например, `sig` для подписи);
* `alg`: алгоритм подписи;
* `n`: модуль ключа;
* `e`: показатель открытой экспоненты.

Если активных ключей в хранилище нет, сервис вернёт `{"keys":[]}`.
Выдаются только активные ключи, срок действия которых (`expiration_time_ms`) ещё не истёк.

---

## Технологии

* Go
* net/http
* JWT
* OpenAPI (Swagger)

todo Конкретные реализации хранилищ и инфраструктурных компонентов могут отличаться в зависимости от окружения.

---

## Статус проекта

Проект находится в активной разработке.

API, структура пакетов и внутренняя реализация могут изменяться по мере развития.

---

## Назначение репозитория

Репозиторий предназначен для:

* разработки и развития сервиса управления пользователями;
* использования в качестве backend‑компонента другими приложениями;
* возможного подключения фронтенд‑клиентов (web, admin UI и др.).

## Требования к базе данных

* Сервис использует PostgreSQL.
* Есть интеграционные автотесты.
* Для корректного отображения сообщений об ошибках рекомендуется,
чтобы параметр `lc_messages` был установлен в `Russian_Russia.utf8`.

Подробности см. в [docs/database.md](docs/database.md).

## Флаги запуска

Поддерживаются следующие флаги запуска:

* `--config` - Путь до файла конфигурации, переопределяющий умолчания
* `--version` - Показать информацию о сбоке и выйти
* `--env` - Окружение (development, production, staging)
* `--init-app` - Инициировать приложение и выйти

Примеры:

```bash
go run cmd/server/main.go --env production
go run cmd/server/main.go --config config/production.yaml
go run cmd/server/main.go --version true
go run cmd/server/main.go --init-app true
// Переопределение переменных из команды запуска
DB_PASSWORD=go_user_service JWT_SECRET=test go run cmd/server/main.go --config config/production.yaml
```

## CI

Проект использует GitHub Actions для:

* сборки приложения,
* статического анализа кода,
* запуска unit и integration тестов.

Pipeline автоматически запускается:

* при каждом push в ветку `trunk`,
* при открытии pull request в `trunk`.

Для integration-тестов используется PostgreSQL,
запускаемый как service container в GitHub Actions.

Для реализации Api-First подхода используем `go tool` для генератора

Локальная проверка линтером:
Установка версии

```bash
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.8.0

# Запуск проверки
golangci-lint run
golangci-lint run --build-tags=integration

# Запуск тестов с определением % покрытия
go test -v -count=1 ./... -cover
go test -v -count=1 -tags=integration ./... -cover
```

## Генерация документации и кода

В проекте используется два вида генерации:

### 1. Swaggo (Code-First) для actuator ручек

Генерирует Swagger UI для системных эндпоинтов на основе аннотаций в коде.

```bash
# Установка (если не установлен)
go install github.com/swaggo/swag/cmd/swag@v1.16.4

# Генерация OpenAPI 2.0 спецификации для Actuator
swag init -g cmd/server/main.go -o docs/actuator --instanceName actuator --outputTypes go,yaml
```

## 2. Генерация кода (API-First) используя oapi-codegen

Для генерации серверного скелета и моделей из OpenAPI контракта используется `oapi-codegen`, зафиксированный через механизм **Go Tooling** (доступно в Go 1.24+).

Для использования **Go Tooling** механизма была выполнена команда

```bash
go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
```

которая внесла изменения в `go.mod` и `go.sum` файлы и скачала сам бинарник во внутренние папки Go.

Для проверки версии можно выполнить команду:

```bash
go tool oapi-codegen --version
```

Для генерации выполните:

```bash
# Запуск генерации для всех пакетов, содержащих //go:generate
go generate ./...

# Или прямой вызов через go tool:
go tool oapi-codegen -config api/config.yaml api/openapi.yaml
```

> При кодогенерации выбран подход -> **Изолированный транспортный слой**

Весь код генерируется в пакет `internal/transport/http/handler/user/`.

**Архитектурное решение:**

Сгенерированные структуры (DTO) используются исключительно для HTTP-коммуникации. Это гарантирует:

* **Чистоту Domain-слоя**: бизнес-логика не зависит от формата JSON или сторонних библиотек генерации.
* **Стабильность**: изменения в OpenAPI контракте требуют правок только в мапперах транспортного слоя, не затрагивая ядро системы.
* **Типобезопасность**: Strict-интерфейс сервера гарантирует корректность обработки запросов на уровне компиляции.
