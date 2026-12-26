package config

import "time"

// SecretStatus описывает состояние секретного поля конфигурации
// без раскрытия его значения.
type SecretStatus struct {
	// Configured — задано ли значение секрета (итоговая строка непустая).
	Configured bool `json:"configured"`

	// Source — источник значения секрета:
	//   - "default"     — значение из встроенного default.yaml;
	//   - "file:<путь>" — значение из внешнего файла конфигурации;
	//   - "env:<ИМЯ>"   — значение задано переменной окружения;
	//   - ""            — источник неизвестен (Config собран не через Load).
	Source string `json:"source"`
}

// DatabaseSummary безопасная сводка параметров подключения к базе данных.
// Пароль представлен только состоянием (SecretStatus), без значения.
type DatabaseSummary struct {
	// Host — хост для подключения к серверу БД.
	Host string `json:"host"`

	// Port — порт для подключения к серверу БД.
	Port string `json:"port"`

	// User — имя технической учетной записи (ТУЗ) для подключения к БД.
	User string `json:"user"`

	// Name — имя базы данных.
	Name string `json:"name"`

	// Schema — схема внутри указанной базы данных.
	Schema string `json:"schema"`

	// SSLMode — режим использования SSL при подключении.
	SSLMode string `json:"ssl_mode"`

	// Password — состояние пароля без раскрытия значения.
	Password SecretStatus `json:"password"`
}

// AuthSummary безопасная сводка параметров аутентификации.
// JWT-секрет представлен только состоянием (SecretStatus), без значения.
type AuthSummary struct {
	// JWTSecret — состояние JWT-секрета без раскрытия значения.
	JWTSecret SecretStatus `json:"jwt_secret"`

	// TokenDuration — срок действия JWT-токена.
	TokenDuration time.Duration `json:"token_duration"`
}

// Summary безопасная диагностическая сводка конфигурации приложения.
//
// Значения секретов (пароль БД и JWT-секрет) в сводку не входят:
// для них возвращается только SecretStatus с признаком заданности
// (configured) и источником значения (source). Сводка предназначена
// для отладочного логирования запуска.
type Summary struct {
	// Environment — имя окружения выполнения приложения.
	Environment string `json:"environment"`

	// ServiceName — логическое имя сервиса.
	ServiceName string `json:"service_name"`

	// Server — параметры HTTP-сервера приложения.
	Server ServerConfig `json:"server"`

	// Database — параметры БД без пароля.
	Database DatabaseSummary `json:"database"`

	// Logging — параметры системы логирования.
	Logging LoggingConfig `json:"logging"`

	// Auth — безопасная часть конфигурации аутентификации.
	Auth AuthSummary `json:"auth"`

	// Metric — параметры подсистемы сбора метрик.
	Metric MetricConfig `json:"metric"`
}

// SafeSummary возвращает безопасную сводку конфигурации приложения.
//
// Значения секретов (пароль БД и JWT-секрет) в сводку не попадают:
// для них возвращается только SecretStatus с признаком заданности
// и источником значения. Источник берётся из метаданных provenance,
// заполненных при загрузке через Load; для конфигурации, собранной
// вручную (нулевые provenance-поля), источник остаётся пустой строкой
// и не угадывается по значению.
func (c *Config) SafeSummary() Summary {
	return Summary{
		Environment: c.Environment,
		ServiceName: c.ServiceName,
		Server:      c.Server,
		Database: DatabaseSummary{
			Host:     c.Database.Host,
			Port:     c.Database.Port,
			User:     c.Database.User,
			Name:     c.Database.Name,
			Schema:   c.Database.Schema,
			SSLMode:  c.Database.SSLMode,
			Password: SecretStatus{
				Configured: c.Database.Password != "",
				Source:     string(c.secretSources.databasePassword),
			},
		},
		Logging: c.Logging,
		Auth: AuthSummary{
			JWTSecret: SecretStatus{
				Configured: c.Auth.JWTSecret != "",
				Source:     string(c.secretSources.jwtSecret),
			},
			TokenDuration: c.Auth.TokenDuration,
		},
		Metric: c.Metric,
	}
}