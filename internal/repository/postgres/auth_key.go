package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/karabasBaRaBaS-1276/user-service/internal/domain/auth"
)

type PublicKeyRepository struct {
	db *sql.DB
}

var _ auth.AuthRepository = (*PublicKeyRepository)(nil)

func NewPublicKeyRepository(db *sql.DB) *PublicKeyRepository {
	return &PublicKeyRepository{db: db}
}

// GetActivePublicKeys возвращает активные публичные ключи, отсортированные
// по времени создания записи (сначала новые).
func (p *PublicKeyRepository) GetActivePublicKeys(ctx context.Context) ([]auth.PublicKey, error) {
	const query = `
		SELECT kid, json_public_jwk, expiration_time_ms
		FROM public_key
		WHERE expiration_time_ms > $1
		ORDER BY create_time_ms DESC
	`

	rows, err := p.db.QueryContext(ctx, query, time.Now().UnixMilli())
	if err != nil {
		return nil, fmt.Errorf("выбрать активные публичные ключи: %w", err)
	}
	defer func() { _ = rows.Close() }()

	keys := make([]auth.PublicKey, 0)

	for rows.Next() {
		var key auth.PublicKey
		if err := rows.Scan(&key.KID, &key.JSONPublicJWK, &key.ExpirationTimeMS); err != nil {
			return nil, fmt.Errorf("прочитать строку публичного ключа: %w", err)
		}
		keys = append(keys, key)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("обойти строки публичных ключей: %w", err)
	}

	return keys, nil
}
