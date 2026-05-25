package main

import (
	"log"
	"todo-list-go/internal/auth"
	"todo-list-go/internal/config"
	"todo-list-go/internal/database"
	"todo-list-go/internal/middleware"
	"todo-list-go/internal/tasks"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load Configuration
	config.LoadConfig()

	// Initialize Database
	database.InitDB(config.AppConfig)

	r := gin.Default()

	// Handlers
	authHandler := &auth.AuthHandler{JWTSecret: config.AppConfig.JWTSecret}
	taskHandler := &tasks.TaskHandler{}

	// Public routes
	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	// Protected routes
	api := r.Group("/")
	api.Use(middleware.AuthMiddleware(config.AppConfig.JWTSecret))
	{
		api.GET("/tasks", taskHandler.GetTasks)
		api.POST("/tasks", taskHandler.CreateTask)
		api.PATCH("/tasks/:id/complete", taskHandler.CompleteTask)
		api.DELETE("/tasks/:id", taskHandler.DeleteTask)
	}

	log.Printf("Server running on port %s", config.AppConfig.Port)
	if err := r.Run(":" + config.AppConfig.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
