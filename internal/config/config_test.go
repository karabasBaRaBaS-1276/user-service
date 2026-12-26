package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Defaults(t *testing.T) {
	cfg, err := Load("", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg == nil {
		t.Fatal("config must not be nil")
	}
	//
	assert.NotEmpty(t, cfg.Environment, "Окружение по умолчанию")
	assert.NotEmpty(t, cfg.ServiceName, "Наименование сервиса")
	// сервер
	assert.NotEmpty(t, cfg.Server.Port)
	assert.NotZero(t, cfg.Server.ReadTimeout)
	assert.NotZero(t, cfg.Server.WriteTimeout)
	assert.NotZero(t, cfg.Server.IdleTimeout)
	assert.NotZero(t, cfg.Server.ShutdownTimeout)
	// база данных
	assert.NotEmpty(t, cfg.Database.Host)
	assert.NotEmpty(t, cfg.Database.Port)
	assert.NotEmpty(t, cfg.Database.Name)
	assert.NotEmpty(t, cfg.Database.User)
	assert.NotEmpty(t, cfg.Database.Password)
	assert.NotEmpty(t, cfg.Database.SSLMode)
	// логирование
	assert.NotEmpty(t, cfg.Logging.Level)
	assert.NotEmpty(t, cfg.Logging.Environment)
	assert.NotEmpty(t, cfg.Logging.FilePath)
	assert.NotZero(t, cfg.Logging.MaxSizeMB)
	assert.NotZero(t, cfg.Logging.MaxBackups)
	assert.NotZero(t, cfg.Logging.MaxAgeDays)
	assert.NotEmpty(t, cfg.Logging.ServiceName)
	assert.NotEmpty(t, cfg.Logging.ServiceVersion)
	assert.True(t, cfg.Logging.EnableJSON)
	assert.False(t, cfg.Logging.DisableConsole)
	// авторизация
	assert.NotEmpty(t, cfg.Auth.JWTSecret)
	assert.NotZero(t, cfg.Auth.TokenDuration)
	// метрики
	assert.False(t, cfg.Metric.Enable)
	assert.NotZero(t, cfg.Metric.Port)
}

func TestLoad_BuldInfo(t *testing.T) {
	defer func() {
		SetBuildInfo("", "", "")
	}()
	strVersion := "1.0.0-RC1"
	strCommit := "7eee85bbb0af9f8117c5c05cad03c11c986df37c"
	strBuildTime := "2025-12-16"

	SetBuildInfo(strVersion, strCommit, strBuildTime)

	cfg, err := Load("", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	//
	assert.Equal(t, strVersion, cfg.Logging.ServiceVersion, "Версия сервиса")
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := Load("/no/such/path/config", "")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoad_FromFile(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	content := []byte(`
environment: "staging"
server:
  port: "37500"
database:
  ssl_mode: "enable"
`)

	err := os.WriteFile(configPath+"test01.yaml", content, 0644)
	if err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := Load(configPath+"test01.yaml", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	//
	assert.Equal(t, "staging", cfg.Environment, "Новое окружение")
	assert.NotEmpty(t, cfg.ServiceName, "Наименование должно остаться из настроек по умолчанию")
	// сервер
	assert.Equal(t, "37500", cfg.Server.Port, "Новый порт у сервера")
	// база данных
	assert.NotEmpty(t, cfg.Database.Host)
	assert.Equal(t, "enable", cfg.Database.SSLMode, "Поддрежка SSL у сервера БД")
}

func TestLoad_FromFileAndEnv(t *testing.T) {
	pass := "test_password"
	jwtSecret := "jwt_secret"
	t.Setenv("DB_PASSWORD", pass)
	t.Setenv("JWT_SECRET", jwtSecret)
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	content := []byte(`
database:
  host: "${DB_HOST:-localhost}"
  password: "${DB_PASSWORD}"
auth:
  jwt_secret: "${JWT_SECRET:-test}"
`)

	err := os.WriteFile(configPath+"test02.yaml", content, 0644)
	if err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := Load(configPath+"test02.yaml", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	//
	assert.Equal(t, "localhost", cfg.Database.Host, "url до сервера БД")
	assert.Equal(t, pass, cfg.Database.Password, "пароль к БД")
	assert.Equal(t, jwtSecret, cfg.Auth.JWTSecret, "Секрет из переменной окружения")
}

func TestLoad_PanicNotDefaultEnv(t *testing.T) {
	t.Setenv("DB_PASSWORD", "")
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	content := []byte(`
database:
  password: "${DB_PASSWORD:-}"
`)

	err := os.WriteFile(configPath+"test03.yaml", content, 0644)
	require.NoError(t, err)

	assert.Panics(t, func() {
		_, err := Load(configPath+"test03.yaml", "")
		_ = err // unreachable, но явно фиксируем намерение
	})
}

func TestLoad_PanicNotEnv(t *testing.T) {
	// Явно затираем переменную для этого теста
	t.Setenv("DB_PASSWORD", "")
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	content := []byte(`
database:
  password: "${DB_PASSWORD}"
`)

	err := os.WriteFile(configPath+"test04.yaml", content, 0644)
	require.NoError(t, err)

	assert.Panics(t, func() {
		_, err := Load(configPath+"test04.yaml", "")
		_ = err // unreachable, но явно фиксируем намерение
	})
}

func TestLoad_ReplaceEnv(t *testing.T) {
	pass := "test_password"
	t.Setenv("DB_PASSWORD", pass)

	cfg, err := Load("", "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	//
	assert.Equal(t, "test", cfg.Environment, "Имя окружения")
}

func TestLoad_SecretSources(t *testing.T) {
	const (
		defaultPassword  = "go_user_service"
		defaultJWTSecret = "our-secret-key-change-in-production"
	)

	tests := []struct {
		name          string
		useFile       bool
		yamlContent   string
		env           map[string]string
		wantDBSource  string
		wantJWTSource string
		wantPassword  string
		wantJWTSecret string
	}{
		{
			name:          "1 only default",
			useFile:       false,
			wantDBSource:  "default",
			wantJWTSource: "default",
			wantPassword:  defaultPassword,
			wantJWTSecret: defaultJWTSecret,
		},
		{
			name:    "2 external file literals",
			useFile: true,
			yamlContent: `
database:
  password: "file-db-password"
auth:
  jwt_secret: "file-jwt-secret"
`,
			wantDBSource:  "{file}",
			wantJWTSource: "{file}",
			wantPassword:  "file-db-password",
			wantJWTSecret: "file-jwt-secret",
		},
		{
			name:    "3 env placeholders with env set",
			useFile: true,
			env: map[string]string{
				"DB_PASSWORD": "env-db-password",
				"JWT_SECRET":  "env-jwt-secret",
			},
			yamlContent: `
database:
  password: "${DB_PASSWORD}"
auth:
  jwt_secret: "${JWT_SECRET}"
`,
			wantDBSource:  "env:DB_PASSWORD",
			wantJWTSource: "env:JWT_SECRET",
			wantPassword:  "env-db-password",
			wantJWTSecret: "env-jwt-secret",
		},
		{
			name:    "4 fallback placeholders with empty env",
			useFile: true,
			env: map[string]string{
				"DB_PASSWORD": "",
				"JWT_SECRET":  "",
			},
			yamlContent: `
database:
  password: "${DB_PASSWORD:-fallback-db-password}"
auth:
  jwt_secret: "${JWT_SECRET:-fallback-jwt-secret}"
`,
			wantDBSource:  "{file}",
			wantJWTSource: "{file}",
			wantPassword:  "fallback-db-password",
			wantJWTSecret: "fallback-jwt-secret",
		},
		{
			name:    "5 fallback placeholders with env set",
			useFile: true,
			env: map[string]string{
				"DB_PASSWORD": "env-over-fallback-db",
				"JWT_SECRET":  "env-over-fallback-jwt",
			},
			yamlContent: `
database:
  password: "${DB_PASSWORD:-fallback-db-password}"
auth:
  jwt_secret: "${JWT_SECRET:-fallback-jwt-secret}"
`,
			wantDBSource:  "env:DB_PASSWORD",
			wantJWTSource: "env:JWT_SECRET",
			wantPassword:  "env-over-fallback-db",
			wantJWTSecret: "env-over-fallback-jwt",
		},
		{
			name:    "6 external file without secret fields keeps default",
			useFile: true,
			yamlContent: `
environment: "staging"
server:
  port: "37500"
`,
			wantDBSource:  "default",
			wantJWTSource: "default",
			wantPassword:  defaultPassword,
			wantJWTSecret: defaultJWTSecret,
		},
		{
			name:    "7 empty literal sets file source",
			useFile: true,
			yamlContent: `
database:
  password: ""
auth:
  jwt_secret: ""
`,
			wantDBSource:  "{file}",
			wantJWTSource: "{file}",
			wantPassword:  "",
			wantJWTSecret: "",
		},
		{
			name:    "8a collision env equals file literal keeps file source",
			useFile: true,
			env: map[string]string{
				"DB_PASSWORD": "file-literal-secret",
				"JWT_SECRET":  "file-jwt-secret",
			},
			yamlContent: `
database:
  password: "file-literal-secret"
auth:
  jwt_secret: "file-jwt-secret"
`,
			wantDBSource:  "{file}",
			wantJWTSource: "{file}",
			wantPassword:  "file-literal-secret",
			wantJWTSecret: "file-jwt-secret",
		},
		{
			name:    "8b collision env substitution equals default keeps env source",
			useFile: true,
			env: map[string]string{
				"DB_PASSWORD": defaultPassword,
				"JWT_SECRET":  defaultJWTSecret,
			},
			yamlContent: `
database:
  password: "${DB_PASSWORD}"
auth:
  jwt_secret: "${JWT_SECRET}"
`,
			wantDBSource:  "env:DB_PASSWORD",
			wantJWTSource: "env:JWT_SECRET",
			wantPassword:  defaultPassword,
			wantJWTSecret: defaultJWTSecret,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for name, value := range tc.env {
				t.Setenv(name, value)
			}

			configPath := ""
			if tc.useFile {
				dir := t.TempDir()
				configPath = filepath.Join(dir, "config.yaml")
				require.NoError(t, os.WriteFile(configPath, []byte(tc.yamlContent), 0644))
			}

			cfg, err := Load(configPath, "")
			require.NoError(t, err)

			wantDBSource := strings.ReplaceAll(tc.wantDBSource, "{file}", "file:"+configPath)
			wantJWTSource := strings.ReplaceAll(tc.wantJWTSource, "{file}", "file:"+configPath)

			assert.Equal(t, secretSource(wantDBSource), cfg.secretSources.databasePassword, "источник пароля БД")
			assert.Equal(t, secretSource(wantJWTSource), cfg.secretSources.jwtSecret, "источник JWT-секрета")
			assert.Equal(t, tc.wantPassword, cfg.Database.Password, "итоговый пароль БД")
			assert.Equal(t, tc.wantJWTSecret, cfg.Auth.JWTSecret, "итоговый JWT-секрет")
		})
	}
}

func TestSafeSummary_SafeFieldsAndSecretStatus(t *testing.T) {
	const (
		sentinelDBPassword = "SENTINEL_SUMMARY_DB_4c7"
		sentinelJWTSecret  = "SENTINEL_SUMMARY_JWT_9e2"
	)

	// requireSecretObject проверяет, что статус секрета сериализован
	// как JSON-объект, содержащий только ключи "configured" и "source".
	requireSecretObject := func(t *testing.T, value any) {
		t.Helper()
		obj, ok := value.(map[string]any)
		require.True(t, ok, "статус секрета должен быть сериализован как JSON-объект")
		assert.Len(t, obj, 2, "у статуса секрета должны быть только ключи configured и source")
		assert.Contains(t, obj, "configured")
		assert.Contains(t, obj, "source")
	}

	t.Run("sentinel secrets from env are absent from JSON", func(t *testing.T) {
		t.Setenv("DB_PASSWORD", sentinelDBPassword)
		t.Setenv("JWT_SECRET", sentinelJWTSecret)

		dir := t.TempDir()
		configPath := filepath.Join(dir, "config.yaml")
		content := []byte(`
database:
  password: "${DB_PASSWORD}"
auth:
  jwt_secret: "${JWT_SECRET}"
logging:
  level: "debug"
`)
		require.NoError(t, os.WriteFile(configPath, content, 0644))

		cfg, err := Load(configPath, "")
		require.NoError(t, err)

		summary := cfg.SafeSummary()

		// Безопасные поля присутствуют
		assert.NotEmpty(t, summary.Environment, "environment")
		assert.NotEmpty(t, summary.ServiceName, "service_name")
		assert.NotEmpty(t, summary.Server.Port, "server.port")
		assert.NotEmpty(t, summary.Database.Host, "database.host")
		assert.NotEmpty(t, summary.Database.User, "database.user")
		assert.NotEmpty(t, summary.Database.Name, "database.name")
		assert.NotEmpty(t, summary.Database.Schema, "database.schema")
		assert.NotEmpty(t, summary.Database.SSLMode, "database.ssl_mode")
		assert.Equal(t, "debug", summary.Logging.Level, "logging.level")
		assert.NotZero(t, summary.Auth.TokenDuration, "auth.token_duration")

		// Статусы секретов отражают provenance из env
		assert.Equal(t, SecretStatus{Configured: true, Source: "env:DB_PASSWORD"}, summary.Database.Password, "статус пароля БД")
		assert.Equal(t, SecretStatus{Configured: true, Source: "env:JWT_SECRET"}, summary.Auth.JWTSecret, "статус JWT-секрета")

		// JSON не должен содержать sentinel-значения секретов
		data, err := json.Marshal(summary)
		require.NoError(t, err)
		assert.NotContains(t, string(data), sentinelDBPassword, "пароль БД не должен попадать в JSON")
		assert.NotContains(t, string(data), sentinelJWTSecret, "JWT-секрет не должен попадать в JSON")

		var decoded map[string]any
		require.NoError(t, json.Unmarshal(data, &decoded))
		for _, key := range []string{"environment", "service_name", "server", "database", "logging", "auth", "metric"} {
			assert.Contains(t, decoded, key, "в JSON должно быть поле %s", key)
		}
		metricObj, ok := decoded["metric"].(map[string]any)
		require.True(t, ok, "metric должен быть JSON-объектом")
		assert.Contains(t, metricObj, "enable", "в JSON должно быть поле metric.enable")

		dbObj, ok := decoded["database"].(map[string]any)
		require.True(t, ok, "database должен быть JSON-объектом")
		requireSecretObject(t, dbObj["password"])

		authObj, ok := decoded["auth"].(map[string]any)
		require.True(t, ok, "auth должен быть JSON-объектом")
		requireSecretObject(t, authObj["jwt_secret"])
	})

	t.Run("default config keeps secret shape and safe fields", func(t *testing.T) {
		cfg, err := Load("", "")
		require.NoError(t, err)

		summary := cfg.SafeSummary()

		assert.NotEmpty(t, summary.Environment, "environment")
		assert.NotEmpty(t, summary.ServiceName, "service_name")
		assert.NotEmpty(t, summary.Server.Port, "server.port")
		assert.NotEmpty(t, summary.Database.Host, "database.host")
		assert.NotEmpty(t, summary.Database.User, "database.user")
		assert.NotEmpty(t, summary.Database.Name, "database.name")
		assert.NotEmpty(t, summary.Database.Schema, "database.schema")
		assert.NotEmpty(t, summary.Database.SSLMode, "database.ssl_mode")
		assert.NotEmpty(t, summary.Logging.Level, "logging.level")
		assert.NotZero(t, summary.Auth.TokenDuration, "auth.token_duration")

		assert.Equal(t, SecretStatus{Configured: true, Source: "default"}, summary.Database.Password, "статус пароля из default.yaml")
		assert.Equal(t, SecretStatus{Configured: true, Source: "default"}, summary.Auth.JWTSecret, "статус JWT-секрета из default.yaml")

		data, err := json.Marshal(summary)
		require.NoError(t, err)
		var decoded map[string]any
		require.NoError(t, json.Unmarshal(data, &decoded))
		dbObj, ok := decoded["database"].(map[string]any)
		require.True(t, ok, "database должен быть JSON-объектом")
		requireSecretObject(t, dbObj["password"])
		authObj, ok := decoded["auth"].(map[string]any)
		require.True(t, ok, "auth должен быть JSON-объектом")
		requireSecretObject(t, authObj["jwt_secret"])
	})

	t.Run("empty secret reports configured false", func(t *testing.T) {
		dir := t.TempDir()
		configPath := filepath.Join(dir, "config.yaml")
		content := []byte(`
database:
  password: ""
auth:
  jwt_secret: ""
`)
		require.NoError(t, os.WriteFile(configPath, content, 0644))

		cfg, err := Load(configPath, "")
		require.NoError(t, err)

		summary := cfg.SafeSummary()
		assert.False(t, summary.Database.Password.Configured, "пустой пароль помечается как не заданный")
		assert.False(t, summary.Auth.JWTSecret.Configured, "пустой JWT-секрет помечается как не заданный")
	})

	t.Run("manual config without provenance reports empty source", func(t *testing.T) {
		cfg := &Config{}

		summary := cfg.SafeSummary()
		assert.Equal(t, SecretStatus{Configured: false, Source: ""}, summary.Database.Password, "ручной Config: источник не угадывается")
		assert.Equal(t, SecretStatus{Configured: false, Source: ""}, summary.Auth.JWTSecret, "ручной Config: источник не угадывается")
	})
}
