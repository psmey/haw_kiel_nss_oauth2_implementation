package loggermiddleware

import (
	"net/http"

	"github.com/psmey/todoapp/internal/http/api"
	"github.com/psmey/todoapp/internal/logger"
)

func New() api.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			logger.LogHttpInfo("Handling Request", request)

			next.ServeHTTP(writer, request)
		})
	}
}
