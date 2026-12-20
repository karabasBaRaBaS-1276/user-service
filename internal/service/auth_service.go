package service

import (
	"context"

	"github.com/karabasBaRaBaS-1276/user-service/internal/domain/auth"
)

type authService struct {
	authRepo auth.AuthRepository
}

var _ PublicKeyService = (*authService)(nil)

// NewPublicKeyService создаёт сервис работы с публичными ключами.
//
// Решение по кешу: in-memory кеш намеренно НЕ реализован — список активных
// ключей мал и меняется редко (перевыпуск ключей), а актуальность данных
// критична для проверки подписи JWT. При необходимости кеширование можно
// добавить позже отдельным изменением.
func NewPublicKeyService(repo auth.AuthRepository) PublicKeyService {
	return &authService{
		authRepo: repo,
	}
}

// GetPublicKeys возвращает активные публичные ключи, делегируя запрос хранилищу.
func (s *authService) GetPublicKeys(ctx context.Context) ([]auth.PublicKey, error) {
	return s.authRepo.GetActivePublicKeys(ctx)
}