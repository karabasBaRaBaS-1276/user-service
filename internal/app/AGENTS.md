# internal/app — composition root

## ОБЗОР
Единственное место, где собираются все слои и управляется жизненный цикл приложения.
Только здесь разрешено знать о всех слоях и связывать их. Остальные пакеты — нет.

## ПОРЯДОК ИНИЦИАЛИЗАЦИИ (`App.init`, `app.go`)
Строго последовательный, каждый шаг опирается на предыдущий:
1. `initDB` (`db.go`) — сборка pgx DSN → `sql.Open("pgx")` → Ping (таймаут 5s) →
   `CREATE SCHEMA IF NOT EXISTS` + `SET search_path` (схема из `cfg.Database.Schema`; пустая → ошибка).
2. `runMigrations` (`migrate.go`) — golang-migrate `Up()` по пути `file://migrations`;
   `migrate.ErrNoChange` ошибкой не считается.
3. `initRepositories` (`repositories.go`) — `postgres.NewPersonRepository`, `NewUserCredentialRepository`.
4. `initServices` (`services.go`) — `service.NewPersonService(repos.Person, repos.UserCredential)`.
5. `initHTTPServer` (`http_server.go`) — формирует `httptransport.Deps{Person, Config, DB}` → `NewServer`.

## ЖИЗНЕННЫЙ ЦИКЛ
- `New(ctx, cfg, log)` → `init` → `*App`.
- `Run(ctx)`: goroutine с `ListenAndServe`; по `ctx.Done()` — graceful shutdown,
  по ошибке сервера — возврат ошибки.
- `shutdown`: таймаут из `cfg.Server.ShutdownTimeout` (≤0 → 10s) → `httpServer.Shutdown` → `db.Close`.

## СОГЛАШЕНИЯ
- Миграции применяются автоматически при старте — отдельно в проде их не запускать.
- `Repositories` / `Services` — агрегаты только внутри `app`; наружу отдаётся лишь `Deps`.
- Закомментированные репозитории (AuthClient, TempAuth, PublicKey) — задел под миграции 000004–000008.

## АНТИПАТТЕРНЫ
- Не связывать слои вне `internal/app` (ломает направление зависимостей).
- Не нарушать порядок `init` (репозитории зависят от БД, сервер — от сервисов).
- Не создавать `*sql.DB` вне `initDB` (схема/search_path настраиваются только там).