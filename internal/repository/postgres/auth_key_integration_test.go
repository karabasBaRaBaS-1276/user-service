//go:build integration
// +build integration

package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/karabasBaRaBaS-1276/user-service/internal/domain/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func cleanPublicKeys(t *testing.T) {
	t.Helper()

	_, err := testDB.Exec(`TRUNCATE TABLE public_key`)
	require.NoError(t, err)
}

func insertPublicKey(t *testing.T, kid, jwk string, expirationTimeMS, createTimeMS int64) {
	t.Helper()

	_, err := testDB.Exec(
		`INSERT INTO public_key (
			kid, json_public_jwk, expiration_time_ms, create_time_ms, last_modify_time_ms
		) VALUES ($1, $2, $3, $4, $4)`,
		kid, jwk, expirationTimeMS, createTimeMS,
	)
	require.NoError(t, err)
}

func TestPublicKeyRepository_GetActivePublicKeys_ReturnsActiveKey(t *testing.T) {
	cleanPublicKeys(t)
	t.Cleanup(func() { cleanPublicKeys(t) })

	now := time.Now().UnixMilli()
	expiresAt := now + time.Hour.Milliseconds()
	insertPublicKey(t, "active-kid", `{"kty":"RSA","kid":"active-kid"}`, expiresAt, now)

	repo := NewPublicKeyRepository(testDB)

	keys, err := repo.GetActivePublicKeys(context.Background())
	require.NoError(t, err)
	require.Len(t, keys, 1)
	assert.Equal(t, auth.PublicKey{
		KID:              "active-kid",
		JSONPublicJWK:    `{"kty":"RSA","kid":"active-kid"}`,
		ExpirationTimeMS: expiresAt,
	}, keys[0])
}

func TestPublicKeyRepository_GetActivePublicKeys_FiltersExpiredKeys(t *testing.T) {
	cleanPublicKeys(t)
	t.Cleanup(func() { cleanPublicKeys(t) })

	now := time.Now().UnixMilli()
	insertPublicKey(t, "active-kid", `{"kty":"RSA","kid":"active-kid"}`, now+time.Hour.Milliseconds(), now)
	insertPublicKey(t, "expired-kid", `{"kty":"RSA","kid":"expired-kid"}`, now-time.Hour.Milliseconds(), now)

	repo := NewPublicKeyRepository(testDB)

	keys, err := repo.GetActivePublicKeys(context.Background())
	require.NoError(t, err)
	require.Len(t, keys, 1)
	assert.Equal(t, "active-kid", keys[0].KID)
}

func TestPublicKeyRepository_GetActivePublicKeys_ReturnsEmptySliceWhenNoKeys(t *testing.T) {
	cleanPublicKeys(t)
	t.Cleanup(func() { cleanPublicKeys(t) })

	repo := NewPublicKeyRepository(testDB)

	keys, err := repo.GetActivePublicKeys(context.Background())
	require.NoError(t, err)
	assert.Empty(t, keys)
}

func TestPublicKeyRepository_GetActivePublicKeys_OrdersByCreateTimeDesc(t *testing.T) {
	cleanPublicKeys(t)
	t.Cleanup(func() { cleanPublicKeys(t) })

	now := time.Now().UnixMilli()
	expiresAt := now + time.Hour.Milliseconds()

	insertPublicKey(t, "oldest-kid", `{"kty":"RSA","kid":"oldest-kid"}`, expiresAt, now-2000)
	insertPublicKey(t, "newest-kid", `{"kty":"RSA","kid":"newest-kid"}`, expiresAt, now)
	insertPublicKey(t, "middle-kid", `{"kty":"RSA","kid":"middle-kid"}`, expiresAt, now-1000)

	repo := NewPublicKeyRepository(testDB)

	keys, err := repo.GetActivePublicKeys(context.Background())
	require.NoError(t, err)
	require.Len(t, keys, 3)

	kids := make([]string, 0, len(keys))
	for _, key := range keys {
		kids = append(kids, key.KID)
	}
	assert.Equal(t, []string{"newest-kid", "middle-kid", "oldest-kid"}, kids)
}
