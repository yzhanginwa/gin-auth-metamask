package main

import (
	"gin-auth-metamask/config"
	"gin-auth-metamask/database"
	"gin-auth-metamask/handlers"
	"gin-auth-metamask/middleware"
	"gin-auth-metamask/store"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize stores based on configuration
	var userStore store.UserStore
	var nonceStore store.NonceStore

	switch cfg.Storage.Type {
	case "database":
		log.Println("Using database storage")
		// Connect to database
		if err := database.Connect(cfg); err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}

		// Create database-backed stores
		userStore = store.NewDBUserStore(database.GetDB())
		nonceStore = store.NewDBNonceStore(database.GetDB())

	case "memory":
		log.Println("Using in-memory storage")
		// Create in-memory stores
		userStore = store.NewMemoryUserStore()
		nonceStore = store.NewMemoryNonceStore()

	default:
		log.Fatalf("Invalid storage type: %s (must be 'database' or 'memory')", cfg.Storage.Type)
	}

	// Initialize Gin router
	router := gin.Default()

	// Create auth handler with stores
	authHandler := handlers.NewAuthHandler(cfg, userStore, nonceStore)

	// Public routes (no authentication required)
	auth := router.Group("/auth")
	{
		auth.POST("/challenge", authHandler.Challenge)
		auth.POST("/verify", authHandler.Verify)
	}

	// Protected routes (authentication required)
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware(cfg, userStore))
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

	// Serve the demo frontend
	router.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, indexHTML)
	})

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
