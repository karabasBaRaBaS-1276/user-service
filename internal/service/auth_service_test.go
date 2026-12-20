package service

import (
	"context"
	"errors"
	"testing"

	"github.com/karabasBaRaBaS-1276/user-service/internal/domain/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// authRepoStub — заглушка хранилища публичных ключей для unit-тестов.
type authRepoStub struct {
	keys []auth.PublicKey
	err  error
}

var _ auth.AuthRepository = (*authRepoStub)(nil)

func (r *authRepoStub) GetActivePublicKeys(ctx context.Context) ([]auth.PublicKey, error) {
	return r.keys, r.err
}

func TestGetPublicKeys_EmptyList(t *testing.T) {
	svc := NewPublicKeyService(&authRepoStub{})

	keys, err := svc.GetPublicKeys(context.Background())

	require.NoError(t, err)
	assert.Empty(t, keys)
}

func TestGetPublicKeys_KeysReturned(t *testing.T) {
	expected := []auth.PublicKey{
		{KID: "kid-1", JSONPublicJWK: `{"kty":"RSA","kid":"kid-1"}`, ExpirationTimeMS: 1000},
		{KID: "kid-2", JSONPublicJWK: `{"kty":"EC","kid":"kid-2"}`, ExpirationTimeMS: 2000},
	}
	svc := NewPublicKeyService(&authRepoStub{keys: expected})

	keys, err := svc.GetPublicKeys(context.Background())

	require.NoError(t, err)
	assert.Equal(t, expected, keys)
}

func TestGetPublicKeys_RepoErrorPropagated(t *testing.T) {
	repoErr := errors.New("хранилище недоступно")
	svc := NewPublicKeyService(&authRepoStub{err: repoErr})

	keys, err := svc.GetPublicKeys(context.Background())

	require.Error(t, err)
	assert.ErrorIs(t, err, repoErr)
	assert.Nil(t, keys)
}