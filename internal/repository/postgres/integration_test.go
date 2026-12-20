//go:build integration
// +build integration

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const (
	testDBName     = "testdb"
	testDBUser     = "go_user_service"
	testDBPassword = "go_user_service"
	testDBSchema   = "user_service"
	migrationsPath = "file://../../../migrations"

	dbPingTimeout    = 5 * time.Second
	dbReadyAttempts  = 30
	dbReadyRetryWait = 1 * time.Second
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	container, err := postgres.Run(
		ctx,
		"postgres:15.4",
		postgres.WithDatabase(testDBName),
		postgres.WithUsername(testDBUser),
		postgres.WithPassword(testDBPassword),
	)
	if err != nil {
		panic(fmt.Errorf("запуск контейнера PostgreSQL: %w", err))
	}

	host, err := container.Host(ctx)
	if err != nil {
		_ = container.Terminate(ctx)
		panic(fmt.Errorf("получить хост контейнера PostgreSQL: %w", err))
	}

	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		_ = container.Terminate(ctx)
		panic(fmt.Errorf("получить порт контейнера PostgreSQL: %w", err))
	}

	adminDB, err := waitForDB(ctx, host, port.Port())
	if err != nil {
		_ = container.Terminate(ctx)
		panic(err)
	}

	if err := createSchema(ctx, adminDB, testDBSchema); err != nil {
		_ = adminDB.Close()
		_ = container.Terminate(ctx)
		panic(err)
	}

	if err := adminDB.Close(); err != nil {
		_ = container.Terminate(ctx)
		panic(fmt.Errorf("закрыть служебное подключение к PostgreSQL: %w", err))
	}

	testDB, err = openTestDB(ctx, host, port.Port())
	if err != nil {
		_ = container.Terminate(ctx)
		panic(err)
	}

	if err := applyMigrations(testDB); err != nil {
		_ = testDB.Close()
		_ = container.Terminate(ctx)
		panic(err)
	}

	code := m.Run()

	_ = testDB.Close()
	_ = container.Terminate(ctx)

	os.Exit(code)
}

// waitForDB открывает подключение и ждёт готовности PostgreSQL,
// повторяя ping до истечения dbReadyAttempts попыток.
func waitForDB(ctx context.Context, host, port string) (*sql.DB, error) {
	dsn := buildTestDSN(host, port, "")

	var lastErr error

	for i := 0; i < dbReadyAttempts; i++ {
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			return nil, fmt.Errorf("открыть подключение к PostgreSQL: %w", err)
		}

		pingCtx, cancel := context.WithTimeout(ctx, dbPingTimeout)
		err = db.PingContext(pingCtx)
		cancel()

		if err == nil {
			return db, nil
		}

		lastErr = err
		_ = db.Close()

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("PostgreSQL не готов: %w", ctx.Err())
		case <-time.After(dbReadyRetryWait):
		}
	}

	return nil, fmt.Errorf("PostgreSQL не готов: %w", lastErr)
}

func openTestDB(ctx context.Context, host, port string) (*sql.DB, error) {
	db, err := sql.Open("pgx", buildTestDSN(host, port, testDBSchema))
	if err != nil {
		return nil, fmt.Errorf("открыть подключение к PostgreSQL: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, dbPingTimeout)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	return db, nil
}

func buildTestDSN(host, port, schema string) string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(testDBUser, testDBPassword),
		Host:   fmt.Sprintf("%s:%s", host, port),
		Path:   testDBName,
	}

	q := u.Query()
	q.Set("sslmode", "disable")
	q.Set("client_encoding", "UTF8")
	if schema != "" {
		q.Set("search_path", schema)
	}
	u.RawQuery = q.Encode()

	return u.String()
}

func createSchema(ctx context.Context, db *sql.DB, schema string) error {
	query := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schema)
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("создать схему %s: %w", schema, err)
	}

	return nil
}

func applyMigrations(db *sql.DB) error {
	driver, err := migratepostgres.WithInstance(db, &migratepostgres.Config{})
	if err != nil {
		return fmt.Errorf("создать postgres-драйвер миграций: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(migrationsPath, "postgres", driver)
	if err != nil {
		return fmt.Errorf("создать мигратор: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("применить миграции: %w", err)
	}

	return nil
}
