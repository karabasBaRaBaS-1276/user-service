package service

import (
	"context"

	"github.com/karabasBaRaBaS-1276/user-service/internal/domain/auth"
)

// PublicKeyService описывает бизнес-процессы, связанные с публичными ключами
type PublicKeyService interface {
	// GetPublicKeys возвращает активные публичные ключи
	GetPublicKeys(ctx context.Context) ([]auth.PublicKey, error)
}