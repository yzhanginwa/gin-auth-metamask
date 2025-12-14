package main

import (
	"gin-auth-metamask/config"
	"gin-auth-metamask/database"
	"gin-auth-metamask/handlers"
	"gin-auth-metamask/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to database
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize Gin router
	router := gin.Default()

	// Create auth handler
	authHandler := handlers.NewAuthHandler(cfg)

	// Public routes (no authentication required)
	auth := router.Group("/auth")
	{
		auth.POST("/challenge", authHandler.Challenge)
		auth.POST("/verify", authHandler.Verify)
	}

	// Protected routes (authentication required)
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		// Example protected endpoint
		protected.GET("/profile", func(c *gin.Context) {
			user, exists := middleware.GetUser(c)
			if !exists {
				c.JSON(500, gin.H{"error": "Failed to get user from context"})
				return
			}

			c.JSON(200, gin.H{
				"message": "This is a protected endpoint",
				"user":    user,
			})
		})

		// Another example endpoint
		protected.GET("/dashboard", func(c *gin.Context) {
			ethereumAddress, _ := c.Get("ethereum_address")

			c.JSON(200, gin.H{
				"message": "Welcome to your dashboard",
				"address": ethereumAddress,
			})
		})
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Start the server
	log.Printf("Starting server on port %s", cfg.Server.Port)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
