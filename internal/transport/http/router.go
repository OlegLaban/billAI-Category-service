package httptransport

import (
	"github.com/OlegLaban/billAI-Category-service/internal/service"
	"github.com/OlegLaban/billAI-Category-service/internal/transport/http/handler"
	"github.com/OlegLaban/billAI-Category-service/internal/transport/http/middleware"
	logger "github.com/clhupep/simple-logger"
	"github.com/go-chi/chi/v5"
)

func NewRouter(cs *service.CategoryService, l *logger.Logger) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.Logger(l))
	categoryHandler := handler.NewHandler(cs, l)

	r.Route("/api/v1/categories", func(r chi.Router) {
		categoryHandler.RegisterRoute(r)
	})
	return r
}
