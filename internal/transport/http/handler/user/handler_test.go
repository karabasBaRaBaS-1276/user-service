package userapi

import (
	"context"
	"errors"
	"testing"

	"github.com/karabasBaRaBaS-1276/user-service/internal/domain/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockPublicKeyService struct {
	keys []auth.PublicKey
	err  error
}

func (m *mockPublicKeyService) GetPublicKeys(ctx context.Context) ([]auth.PublicKey, error) {
	return m.keys, m.err
}

type stubPersonService struct{}

func (stubPersonService) CreatePerson(ctx context.Context) error {
	return nil
}

func newTestHandler(keys []auth.PublicKey, err error) *ApiHandler {
	return NewApiHandler(stubPersonService{}, &mockPublicKeyService{keys: keys, err: err})
}

const validJWK = `{"kid":"key-1","kty":"RSA","alg":"RS256","use":"sig","n":"modulus","e":"AQAB"}`

func TestGetOauthJwks_EmptyKeys(t *testing.T) {
	h := newTestHandler([]auth.PublicKey{}, nil)

	result, err := h.GetOauthJwks(context.Background(), GetOauthJwksRequestObject{})

	require.NoError(t, err)
	resp, ok := result.(GetOauthJwks200JSONResponse)
	require.True(t, ok, "ожидался GetOauthJwks200JSONResponse")
	require.NotNil(t, resp.Keys)
	assert.Empty(t, *resp.Keys)
}

func TestGetOauthJwks_ValidKeys(t *testing.T) {
	h := newTestHandler([]auth.PublicKey{
		{KID: "key-1", JSONPublicJWK: validJWK, ExpirationTimeMS: 4102444800000},
	}, nil)

	result, err := h.GetOauthJwks(context.Background(), GetOauthJwksRequestObject{})

	require.NoError(t, err)
	resp, ok := result.(GetOauthJwks200JSONResponse)
	require.True(t, ok)
	require.NotNil(t, resp.Keys)
	require.Len(t, *resp.Keys, 1)

	jwk := (*resp.Keys)[0]
	require.NotNil(t, jwk.Kid)
	assert.Equal(t, "key-1", *jwk.Kid)
	require.NotNil(t, jwk.Kty)
	assert.Equal(t, "RSA", *jwk.Kty)
	require.NotNil(t, jwk.Alg)
	assert.Equal(t, "RS256", *jwk.Alg)
	require.NotNil(t, jwk.Use)
	assert.Equal(t, "sig", *jwk.Use)
	require.NotNil(t, jwk.N)
	assert.Equal(t, "modulus", *jwk.N)
	require.NotNil(t, jwk.E)
	assert.Equal(t, "AQAB", *jwk.E)
}

func TestGetOauthJwks_SkipsInvalidJSON(t *testing.T) {
	h := newTestHandler([]auth.PublicKey{
		{KID: "bad-1", JSONPublicJWK: `{not json`},
		{KID: "good-1", JSONPublicJWK: validJWK},
		{KID: "bad-2", JSONPublicJWK: ``},
	}, nil)

	result, err := h.GetOauthJwks(context.Background(), GetOauthJwksRequestObject{})

	require.NoError(t, err)
	resp, ok := result.(GetOauthJwks200JSONResponse)
	require.True(t, ok)
	require.NotNil(t, resp.Keys)
	require.Len(t, *resp.Keys, 1)
	require.NotNil(t, (*resp.Keys)[0].Kid)
	assert.Equal(t, "key-1", *(*resp.Keys)[0].Kid)
}

func TestGetOauthJwks_AllKeysCorrupted(t *testing.T) {
	h := newTestHandler([]auth.PublicKey{
		{KID: "bad-1", JSONPublicJWK: `{not json`},
		{KID: "bad-2", JSONPublicJWK: `[1,2,3]`},
	}, nil)

	result, err := h.GetOauthJwks(context.Background(), GetOauthJwksRequestObject{})

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestGetOauthJwks_ServiceError(t *testing.T) {
	serviceErr := errors.New("бд недоступна")
	h := newTestHandler(nil, serviceErr)

	result, err := h.GetOauthJwks(context.Background(), GetOauthJwksRequestObject{})

	assert.ErrorIs(t, err, serviceErr)
	assert.Nil(t, result)
}