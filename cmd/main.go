package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"pet-adoption-api/internal/config"
	"pet-adoption-api/internal/database"
	"pet-adoption-api/internal/handlers"
	"pet-adoption-api/internal/logger"
	"pet-adoption-api/internal/metrics"
	"pet-adoption-api/internal/middleware"
	"pet-adoption-api/internal/worker"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Load env vars (.env or system)
	config.LoadEnv()

	// Init structured logger (zap)
	logger.Init()
	defer logger.Sync()

	// Init metrics registry
	metrics.Init()

	// Connect DB
	database.Connect()

	// Init JWT managers for handlers + middleware
	handlers.InitAuth()
	middleware.InitAuthMiddleware()

	// Create adoption worker with buffered channel
	aw := worker.NewAdoptionWorker(100)

	// Context for graceful shutdown (worker listens on this)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Start worker in background
	go aw.Start(ctx)

	// Gin router (custom middlewares)
	r := gin.New()
	r.Use(gin.Recovery())

	// Global middleware order: logging -> CORS -> rate limit -> metrics
	r.Use(middleware.RequestLogger())
	r.Use(middleware.CORS())
	r.Use(middleware.RateLimit())
	r.Use(middleware.Metrics())

	// Prometheus metrics endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Give worker channel to handlers (for pushing events)
	handlers.AdoptionEvents = aw.Events

	// Auth routes
	auth := r.Group("/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
	}

	// Pets routes
	petRoutes := r.Group("/pets")
	{
		petRoutes.GET("/", handlers.GetPets)
		petRoutes.GET("/:id", handlers.GetPetByID)
		petRoutes.POST("/", middleware.AuthMiddleware(), middleware.AdminOnly(), handlers.CreatePet)
		petRoutes.PUT("/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), handlers.UpdatePet)
		petRoutes.DELETE("/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), handlers.DeletePet)
	}

	// Shelters routes
	shelterRoutes := r.Group("/shelters")
	{
		shelterRoutes.GET("/", handlers.GetShelters)
		shelterRoutes.GET("/:id", handlers.GetShelterByID)
		shelterRoutes.POST("/", middleware.AuthMiddleware(), middleware.AdminOnly(), handlers.CreateShelter)
		shelterRoutes.PUT("/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), handlers.UpdateShelter)
		shelterRoutes.DELETE("/:id", middleware.AuthMiddleware(), middleware.AdminOnly(), handlers.DeleteShelter)
	}

	// Adoption routes (protected)
	adoptionRoutes := r.Group("/adoptions", middleware.AuthMiddleware())
	{
		adoptionRoutes.POST("/:petID/apply", handlers.ApplyForAdoption)
		adoptionRoutes.GET("/my", handlers.GetMyAdoptions)
		adoptionRoutes.GET("/shelter", middleware.ShelterOnly(), handlers.GetShelterAdoptions)
		adoptionRoutes.PATCH("/:id/approve", middleware.ShelterOnly(), handlers.ApproveAdoption)
		adoptionRoutes.PATCH("/:id/reject", middleware.ShelterOnly(), handlers.RejectAdoption)
	}

	// Read port from env, default 8081
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("server listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
