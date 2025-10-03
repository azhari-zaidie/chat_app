package main

import (
	"log"
	"net/http"

	"chatapp.com/pkg/response"
	"chatapp.com/pkg/validator"
	"github.com/gin-gonic/gin"

	// "honnef.co/go/tools/config"
	"chatapp.com/config"
	"chatapp.com/internal/database"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Configuration loaded: %+v", cfg)

	// Initialize database
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Database connection established")

	// Initialize validator
	validator.Init()

	// Set Gin Moide
	// gin.SetMode(gin.ReleaseMode)
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize Gin router
	router := gin.Default()

	// Apply CORS middleware
	router.Use(corsMiddleware())

	// Heatlth check endpoint
	router.GET("/health", func(c *gin.Context) {
		// c.JSON(200, gin.H{"status": "ok"})
		response.Success(c, http.StatusOK, "ok", nil)
	})

	router.Run("localhost:8080")

}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
