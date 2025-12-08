package cors

import (
	"net/http"

	"github.com/go-chi/cors"
	"github.com/psmey/todoapp/internal/http/api"
)

type Config struct {
	AllowedOrigins []string `yaml:"allowedOrigins"`
}

func New(config Config) api.MiddlewareFunc {
	corsHandler := cors.Handler(cors.Options{
		AllowedOrigins:   config.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
	})

	return func(next http.Handler) http.Handler {
		return corsHandler(next)
	}
}
