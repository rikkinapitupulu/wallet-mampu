package main

import (
	"log"
	"wallet-mampu/internal/database"
	"wallet-mampu/internal/handlers"
	"wallet-mampu/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	database.ConnectDB()

	r := gin.Default()

	// Public Routes
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// Protected Routes
	protected := r.Group("/wallet")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/balance", handlers.GetBalance)
		protected.POST("/withdraw", handlers.Withdraw)
		protected.POST("/deposit", handlers.Deposit)
	}

	log.Println("Server starting on port 8080...")
	r.Run(":8080")
}
