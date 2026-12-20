package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/karabasBaRaBaS-1276/user-service/internal/domain/auth"
	"github.com/karabasBaRaBaS-1276/user-service/internal/service"
	"github.com/karabasBaRaBaS-1276/user-service/internal/transport/http/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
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

const testServiceName = "user-service"

func newTestRouter(publicKey service.PublicKeyService) http.Handler {
	return NewRouter(
		context.Background(),
		zap.NewNop(),
		Deps{
			Person:    stubPersonService{},
			PublicKey: publicKey,
		},
		testServiceName,
		"1.0.0",
	)
}

func TestGetOauthJwks_ServiceError_Returns500ErrorResponse(t *testing.T) {
	serviceErr := errors.New("connection reset by peer: internal database details")

	router := newTestRouter(&mockPublicKeyService{err: serviceErr})

	req := httptest.NewRequest(http.MethodGet, "/"+testServiceName+"/api/v1/oauth/jwks", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var errResp response.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errResp), "тело ответа должно быть JSON ErrorResponse")
	assert.Equal(t, http.StatusInternalServerError, errResp.Status)
	assert.NotEmpty(t, errResp.Error)
	assert.Empty(t, errResp.Details)

	assert.NotContains(t, rec.Body.String(), serviceErr.Error())
}

func TestGetOauthJwks_AllKeysCorrupted_Returns500ErrorResponse(t *testing.T) {
	router := newTestRouter(&mockPublicKeyService{keys: []auth.PublicKey{
		{KID: "bad-1", JSONPublicJWK: `{not json`},
		{KID: "bad-2", JSONPublicJWK: `[1,2,3]`},
	}})

	req := httptest.NewRequest(http.MethodGet, "/"+testServiceName+"/api/v1/oauth/jwks", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var errResp response.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errResp))
	assert.Equal(t, http.StatusInternalServerError, errResp.Status)
	assert.NotEmpty(t, errResp.Error)
	assert.Empty(t, errResp.Details)

	assert.NotContains(t, rec.Body.String(), "повреждены")
}