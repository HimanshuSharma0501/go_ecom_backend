package routes

import (
	auth_handler "ecom_users/internal/interfaces/rest/handler/auth"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Router struct {
	healthHandler *auth_handler.Handler
}

func NewRouter() *Router {
	return &Router{
		healthHandler: auth_handler.NewHandler(),
	}
}

func (r *Router) SetupRoutes() chi.Router {
	router := chi.NewRouter()

	// Middleware
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Heartbeat("/ping"))

	// Health check routes
	router.Get("/users/healthz", r.healthHandler.HealthCheck)
	router.Get("/users/health", r.healthHandler.HealthCheck)

	// API versioning - ready for future routes
	router.Route("/api/v1", func(r chi.Router) {
		// Future API routes will go here
	})

	return router
}
