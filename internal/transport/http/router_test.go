package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	docsactuator "github.com/karabasBaRaBaS-1276/user-service/docs/actuator"
	"github.com/karabasBaRaBaS-1276/user-service/internal/config"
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

func newActuatorTestRouter(t *testing.T) (http.Handler, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	cfg := &config.Config{
		Environment: "test",
		Logging: config.LoggingConfig{
			ServiceName:    testServiceName,
			ServiceVersion: "1.0.0",
		},
	}

	router := NewRouter(
		context.Background(),
		zap.NewNop(),
		Deps{
			Person:    stubPersonService{},
			PublicKey: &mockPublicKeyService{},
			DB:        db,
			Config:    cfg,
		},
		testServiceName,
		"1.0.0",
	)

	return router, mock
}

func TestRouter_ActuatorEndpoints_UnderServicePrefix(t *testing.T) {
	router, mock := newActuatorTestRouter(t)

	mock.ExpectPing()
	mock.ExpectQuery("SELECT version, dirty FROM schema_migrations").
		WillReturnRows(sqlmock.NewRows([]string{"version", "dirty"}).AddRow(1, false))

	newPaths := []string{
		"/" + testServiceName + "/actuator/health/liveness",
		"/" + testServiceName + "/actuator/health/readiness",
		"/" + testServiceName + "/actuator/info",
	}
	for _, path := range newPaths {
		t.Run("prefixed "+path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
	require.NoError(t, mock.ExpectationsWereMet())

	oldPaths := []string{
		"/actuator/health/liveness",
		"/actuator/health/readiness",
		"/actuator/info",
	}
	for _, path := range oldPaths {
		t.Run("root removed "+path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			assert.Equal(t, http.StatusNotFound, rec.Code)
		})
	}
}

func TestRouter_ActuatorSwaggerDoc_DynamicBasePathEmptyHost(t *testing.T) {
	router := newTestRouter(&mockPublicKeyService{})

	assert.Empty(t, docsactuator.SwaggerInfoactuator.Host)
	assert.Equal(t, "/"+testServiceName+"/actuator", docsactuator.SwaggerInfoactuator.BasePath)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+testServiceName+"/swagger/actuator/doc.json", nil))
	require.Equal(t, http.StatusOK, rec.Code)

	var doc struct {
		Host     string `json:"host"`
		BasePath string `json:"basePath"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &doc))
	assert.Empty(t, doc.Host)
	assert.Equal(t, "/"+testServiceName+"/actuator", doc.BasePath)
}

func TestRouter_SwaggerUIs_IndependentInAnyOrder(t *testing.T) {
	uis := map[string]struct {
		base string
		spec string
	}{
		"api": {
			base: "/" + testServiceName + "/swagger/api/",
			spec: "/" + testServiceName + "/swagger/openapi.json",
		},
		"actuator": {
			base: "/" + testServiceName + "/swagger/actuator/",
			spec: "/" + testServiceName + "/swagger/actuator/doc.json",
		},
	}

	tests := []struct {
		name  string
		order []string
	}{
		{name: "api_then_actuator", order: []string{"api", "actuator"}},
		{name: "actuator_then_api", order: []string{"actuator", "api"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newTestRouter(&mockPublicKeyService{})

			for _, uiName := range tt.order {
				ui := uis[uiName]

				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ui.base, nil))
				assert.Equal(t, http.StatusMovedPermanently, rec.Code, "redirect for %s", uiName)
				assert.Equal(t, ui.base+"index.html", rec.Header().Get("Location"), "redirect location for %s", uiName)

				for _, asset := range []string{"index.html", "swagger-ui.css", "swagger-ui-bundle.js", "swagger-ui-standalone-preset.js"} {
					rec = httptest.NewRecorder()
					router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ui.base+asset, nil))
					assert.Equal(t, http.StatusOK, rec.Code, "asset %s for %s", asset, uiName)
				}

				rec = httptest.NewRecorder()
				router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ui.spec, nil))
				assert.Equal(t, http.StatusOK, rec.Code, "spec for %s", uiName)
			}
		})
	}
}