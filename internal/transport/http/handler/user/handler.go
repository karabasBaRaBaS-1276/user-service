package userapi

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/karabasBaRaBaS-1276/user-service/internal/service"
	"github.com/karabasBaRaBaS-1276/user-service/internal/transport/http/middleware"
	"go.uber.org/zap"
)

// ApiHandler реализует интерфейс StrictServerInterface
type ApiHandler struct {
	service          service.PersonService     // указатель на сервис, реализующий бизнес логику
	publicKeyService service.PublicKeyService  // сервис работы с публичными ключами (JWKS)
}

var _ StrictServerInterface = (*ApiHandler)(nil)

// CreateUserFull implements [StrictServerInterface].
func (h *ApiHandler) CreateUserFull(ctx context.Context, request CreateUserFullRequestObject) (CreateUserFullResponseObject, error) {
	panic("unimplemented")
}

// DeleteUserByUsername implements [StrictServerInterface].
func (h *ApiHandler) DeleteUserByUsername(ctx context.Context, request DeleteUserByUsernameRequestObject) (DeleteUserByUsernameResponseObject, error) {
	panic("unimplemented")
}

// ExchangeAuthorizationCode implements [StrictServerInterface].
func (h *ApiHandler) ExchangeAuthorizationCode(ctx context.Context, request ExchangeAuthorizationCodeRequestObject) (ExchangeAuthorizationCodeResponseObject, error) {
	panic("unimplemented")
}

// GetOauthJwks implements [StrictServerInterface].
// Возвращает набор открытых ключей JWKS. Ключи маппятся из JSON-строки
// хранилища в DTO Jwk; ключи с невалидным JSON пропускаются с warning-логом.
func (h *ApiHandler) GetOauthJwks(ctx context.Context, request GetOauthJwksRequestObject) (GetOauthJwksResponseObject, error) {
	keys, err := h.publicKeyService.GetPublicKeys(ctx)
	if err != nil {
		return nil, err
	}

	if len(keys) == 0 {
		empty := []Jwk{}
		return GetOauthJwks200JSONResponse{Keys: &empty}, nil
	}

	jwks := make([]Jwk, 0, len(keys))
	for _, key := range keys {
		var jwk Jwk
		if err := json.Unmarshal([]byte(key.JSONPublicJWK), &jwk); err != nil {
			middleware.FromContext(ctx).Warn(
				"Пропущен публичный ключ с невалидным JWK",
				zap.String("kid", key.KID),
				zap.Error(err),
			)
			continue
		}
		jwks = append(jwks, jwk)
	}

	if len(jwks) == 0 {
		return nil, fmt.Errorf("все публичные ключи повреждены: не удалось распарсить JWK (ключей в хранилище: %d)", len(keys))
	}

	return GetOauthJwks200JSONResponse{Keys: &jwks}, nil
}

// GetUserByUsername implements [StrictServerInterface].
func (h *ApiHandler) GetUserByUsername(ctx context.Context, request GetUserByUsernameRequestObject) (GetUserByUsernameResponseObject, error) {
	panic("unimplemented")
}

// InitiateOAuthAuthorization implements [StrictServerInterface].
func (h *ApiHandler) InitiateOAuthAuthorization(ctx context.Context, request InitiateOAuthAuthorizationRequestObject) (InitiateOAuthAuthorizationResponseObject, error) {
	panic("unimplemented")
}

// LoginUser implements [StrictServerInterface].
func (h *ApiHandler) LoginUser(ctx context.Context, request LoginUserRequestObject) (LoginUserResponseObject, error) {
	panic("unimplemented")
}

// RestoreUserByUsername implements [StrictServerInterface].
func (h *ApiHandler) RestoreUserByUsername(ctx context.Context, request RestoreUserByUsernameRequestObject) (RestoreUserByUsernameResponseObject, error) {
	panic("unimplemented")
}

// UpdateUserByUsername implements [StrictServerInterface].
func (h *ApiHandler) UpdateUserByUsername(ctx context.Context, request UpdateUserByUsernameRequestObject) (UpdateUserByUsernameResponseObject, error) {
	panic("unimplemented")
}

// NewApiHandler создаёт обработчик бизнес-API.
func NewApiHandler(personService service.PersonService, publicKeyService service.PublicKeyService) *ApiHandler {
	return &ApiHandler{
		service:          personService,
		publicKeyService: publicKeyService,
	}
}