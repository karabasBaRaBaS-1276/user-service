package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karabasBaRaBaS-1276/user-service/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Sentinel-значения не совпадают ни с одним безопасным полем сводки:
// их отсутствие в выводе доказывает, что секреты и os.Args не логируются.
const (
	sentinelDBPassword = "SENTINEL_DB_9f3"
	sentinelJWTSecret  = "SENTINEL_JWT_7a1"
	sentinelArgs       = "SENTINEL_ARGS_x7k"
)

func loadSentinelConfig(t *testing.T) *config.Config {
	t.Helper()

	t.Setenv("DB_PASSWORD", sentinelDBPassword)
	t.Setenv("JWT_SECRET", sentinelJWTSecret)

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	content := []byte(`
logging:
  level: "debug"
database:
  password: "${DB_PASSWORD}"
auth:
  jwt_secret: "${JWT_SECRET}"
`)
	require.NoError(t, os.WriteFile(configPath, content, 0644))

	cfg, err := config.Load(configPath, "")
	require.NoError(t, err)
	return cfg
}

func newBufferLogger(buf *bytes.Buffer, level zapcore.Level) *zap.Logger {
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
		zapcore.AddSync(buf),
		level,
	)
	return zap.New(core)
}

func withSentinelArgs(t *testing.T) {
	t.Helper()

	originalArgs := os.Args
	os.Args = []string{sentinelArgs}
	t.Cleanup(func() {
		os.Args = originalArgs
	})
}

func requireSecretStatus(t *testing.T, value any, wantConfigured bool, wantSource string) {
	t.Helper()

	obj, ok := value.(map[string]any)
	require.True(t, ok, "статус секрета должен быть сериализован как JSON-объект")
	assert.Len(t, obj, 2, "у статуса секрета должны быть только ключи configured и source")
	assert.Equal(t, wantConfigured, obj["configured"], "configured секрета")
	assert.Equal(t, wantSource, obj["source"], "source секрета")
}

func TestLogStartupConfig_InfoLevelDoesNotLeakSecrets(t *testing.T) {
	cfg := loadSentinelConfig(t)
	withSentinelArgs(t)

	var buf bytes.Buffer
	logger := newBufferLogger(&buf, zapcore.InfoLevel)

	logStartupConfig(logger, cfg)

	raw := buf.String()
	require.NotEmpty(t, raw, "debug-сообщение должно быть записано на debug-уровне")

	lines := strings.Split(strings.TrimSpace(raw), "\n")
	require.Len(t, lines, 1, "должна быть записана ровно одна строка лога")

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[0]), &payload), "вывод должен быть валидным JSON")
	assert.Equal(t, "Конфигурация запуска", payload["msg"], "сообщение debug-лога")

	summary, ok := payload["config_summary"].(map[string]any)
	require.True(t, ok, "config_summary должен быть JSON-объектом")

	assert.Contains(t, summary, "environment", "поле environment")
	assert.Contains(t, summary, "service_name", "поле service_name")

	server, ok := summary["server"].(map[string]any)
	require.True(t, ok, "server должен быть JSON-объектом")
	assert.Contains(t, server, "port", "поле server.port")

	database, ok := summary["database"].(map[string]any)
	require.True(t, ok, "database должен быть JSON-объектом")
	assert.Contains(t, database, "host", "поле database.host")
	assert.Contains(t, database, "user", "поле database.user")
	assert.Contains(t, database, "name", "поле database.name")

	logging, ok := summary["logging"].(map[string]any)
	require.True(t, ok, "logging должен быть JSON-объектом")
	assert.Contains(t, logging, "level", "поле logging.level")

	metric, ok := summary["metric"].(map[string]any)
	require.True(t, ok, "metric должен быть JSON-объектом")
	assert.Contains(t, metric, "enable", "поле metric.enable")

	auth, ok := summary["auth"].(map[string]any)
	require.True(t, ok, "auth должен быть JSON-объектом")
	assert.Contains(t, auth, "token_duration", "поле auth.token_duration")

	requireSecretStatus(t, database["password"], true, "env:DB_PASSWORD")
	requireSecretStatus(t, auth["jwt_secret"], true, "env:JWT_SECRET")

	assert.NotContains(t, raw, sentinelDBPassword, "пароль БД не должен попадать в лог")
	assert.NotContains(t, raw, sentinelJWTSecret, "JWT-секрет не должен попадать в лог")
	assert.NotContains(t, raw, "SENTINEL_DB", "префикс пароля БД не должен попадать в лог")
	assert.NotContains(t, raw, "SENTINEL_JWT", "префикс JWT-секрета не должен попадать в лог")
	assert.NotContains(t, raw, sentinelArgs, "os.Args не должен попадать в лог")
}

func TestLogStartupConfig_WarnLevelSuppressesInfoSummary(t *testing.T) {
	cfg := loadSentinelConfig(t)
	withSentinelArgs(t)

	var buf bytes.Buffer
	logger := newBufferLogger(&buf, zapcore.WarnLevel)

	logStartupConfig(logger, cfg)

	assert.Empty(t, buf.String(), "info-сводка не должна попадать в вывод на warn-уровне")
}