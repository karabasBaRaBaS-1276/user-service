package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOpenAPISpec_ServersIsRootRelative проверяет, что вшитая OpenAPI-спецификация
// отдаёт root-relative URL сервера (без захардкоженного хоста и порта окружения).
// Это позволяет спецификации корректно работать на любом хосте и порте.
func TestOpenAPISpec_ServersIsRootRelative(t *testing.T) {
	router := newTestRouter(&mockPublicKeyService{})

	req := httptest.NewRequest(http.MethodGet, "/"+testServiceName+"/swagger/openapi.json", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, "эндпоинт openapi.json должен отвечать 200")

	var spec struct {
		Servers []struct {
			URL string `json:"url"`
		} `json:"servers"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &spec), "ответ должен быть валидным JSON")

	require.Len(t, spec.Servers, 1, "в спецификации должен быть ровно один сервер")
	assert.Equal(t, "/"+testServiceName+"/api/v1", spec.Servers[0].URL,
		"URL сервера должен быть root-relative (без хоста и порта)")
}
