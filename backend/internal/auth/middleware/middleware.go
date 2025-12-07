package authmiddleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/psmey/todoapp/internal/http/api"
	"github.com/psmey/todoapp/internal/logger"
)

type contextKey string

const ClaimsContextKey contextKey = "jwtClaims"

type AuthProvider interface {
	ValidateToken(context context.Context, token string) (*jwt.MapClaims, error)
}

func New(authProvider AuthProvider) api.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			logger.LogHttpDebug("Handling authentication for request", request)

			authHeader := request.Header.Get("Authorization")

			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				logger.LogHttpWarn("Invalid authorization header", request)
				http.Error(writer, "Unauthorized", http.StatusUnauthorized)
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := authProvider.ValidateToken(request.Context(), token)
			if err != nil {
				logger.LogHttpWarn("Invalid token used", request)
				http.Error(writer, "Unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(request.Context(), ClaimsContextKey, claims)
			next.ServeHTTP(writer, request.WithContext(ctx))
		})
	}
}

func GetUserId(request *http.Request) (*uuid.UUID, error) {
	claimsValue := request.Context().Value(ClaimsContextKey)
	if claimsValue == nil {
		return nil, errors.New("no claims given")
	}

	claims, ok := claimsValue.(*jwt.MapClaims)
	if !ok {
		return nil, errors.New("claims are invalid")
	}

	sub, ok := (*claims)["sub"].(string)
	if !ok {
		return nil, errors.New("claims are invalid")
	}

	userId, err := uuid.Parse(sub)
	if err != nil {
		return nil, errors.New("could not extract user id")
	}

	return &userId, nil
}
