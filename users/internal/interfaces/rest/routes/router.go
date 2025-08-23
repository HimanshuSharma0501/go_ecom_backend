package routes

import (
	"ecom_users/internal/adapters/persistance/db"
	"ecom_users/internal/adapters/persistance/repository"
	health_handler "ecom_users/internal/interfaces/rest/handler/health"
	user_handler "ecom_users/internal/interfaces/rest/handler/user"
	"ecom_users/internal/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Router struct {
	healthHandler *health_handler.HealthHandler
	userHandler   *user_handler.UserHandler
}

func NewRouter(database *db.SqlDB) *Router {
	// Initialize repository
	userRepo := repository.NewUserRepository(database)

	// Initialize usecase with repository
	userUsecase := usecase.NewUserUsecase(userRepo)

	return &Router{
		healthHandler: health_handler.NewHealthHandler(),
		userHandler:   user_handler.NewUserHandler(userUsecase),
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
	router.Get("/healthz", r.healthHandler.HealthCheck)
	router.Get("/health", r.healthHandler.HealthCheck)
	// API versioning - ready for future routes
	router.Route("/api/v1", func(apiRouter chi.Router) {
		// Future API routes will go here
		apiRouter.Mount("/users", UserRoutes(r.userHandler))
	})

	return router
}

// UserRoutes defines all user-related routes
func UserRoutes(userHandler *user_handler.UserHandler) chi.Router {
	router := chi.NewRouter()

	// User authentication routes
	router.Post("/register", userHandler.Register)
	router.Post("/login", userHandler.Login)

	// Protected user routes (you can add middleware for authentication later)
	router.Group(func(r chi.Router) {
		// Add authentication middleware here when ready
		// r.Use(authMiddleware)

		router.Post("/logout", userHandler.Logout)
		r.Get("/profile", userHandler.GetProfile)
		r.Put("/profile", userHandler.UpdateProfile)
		r.Delete("/profile", userHandler.DeleteProfile)
	})

	return router
}
