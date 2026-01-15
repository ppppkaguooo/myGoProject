package main

import (
	"log"

	"example/hello/database"
	"example/hello/handlers"
	"example/hello/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database connection
	if err := database.Connect(); err != nil {
		log.Fatal("Could not connect to database")
	}

	// Create Gin router
	router := gin.Default()

	// Public routes
	router.POST("/register", handlers.Register)
	router.POST("/login", handlers.Login)

	// Protected routes
	protected := router.Group("/api")
	protected.Use(middleware.AuthRequired())
	{
		protected.GET("/profile", handlers.GetProfile)
	}

	// Start server
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Could not start server")
	}
}
