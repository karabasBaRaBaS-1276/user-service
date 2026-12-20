package auth

import "context"

// PublicKey — публичный ключ для проверки подписи JWT токена
type PublicKey struct {
	KID              string
	JSONPublicJWK    string
	ExpirationTimeMS int64
}

// AuthRepository описывает контракт хранилища публичных ключей
type AuthRepository interface {
	// GetActivePublicKeys возвращает список активных публичных ключей
	GetActivePublicKeys(ctx context.Context) ([]PublicKey, error)
}