package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/m_shum/classifieds-backend/internal/database"
	"github.com/m_shum/classifieds-backend/internal/handlers"
	"github.com/m_shum/classifieds-backend/internal/middleware"
	"github.com/m_shum/classifieds-backend/internal/repository"
	"github.com/m_shum/classifieds-backend/internal/service"
)

func main() {
	// Set up environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Connect to database
	db, err := database.Connect()
	if err != nil {
		// Stop the service
		log.Fatalf("FATAL ERR: failed to connect to database: %v", err)
	}
	defer db.Close()

	// Set up router
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())

	// Configure CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	repo := repository.NewListingRepository(db)
	svc := service.NewListingService(repo)

	// Add routes
	api := r.Group("/api")
	{
		api.POST("/listings", handlers.CreateListing(svc))
		api.PUT("/listings/:id", middleware.ValidateID(), handlers.UpdateListing(svc))
		api.DELETE("/listings/:id", middleware.ValidateID(), handlers.DeleteListing(svc))
		api.GET("/listings", handlers.GetListings(svc))
		api.GET("/listings/:id", middleware.ValidateID(), handlers.GetListingByID(svc))
	}

	// Start service
	log.Printf("Server starting on port %s...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("FATAL ERR: failed to start server: %v", err)
	}
}
