package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"todo-api-go/internal/config"
	"todo-api-go/internal/handlers"
	"todo-api-go/internal/middleware"
	"todo-api-go/internal/repositories"
	"todo-api-go/internal/services"
)

func SetupRouter(db *sql.DB, cfg *config.Config) *gin.Engine {
	router := gin.Default()

	userRepository := repositories.NewUserRepository(db)
	todoRepository := repositories.NewTodoRepository(db)

	authService := services.NewAuthService(userRepository, cfg.JWTSecret, cfg.JWTExpiration)
	todoService := services.NewTodoService(todoRepository)

	authHandler := handlers.NewAuthHandler(authService)
	todoHandler := handlers.NewTodoHandler(todoService)

	api := router.Group("/api")
	{
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			protected.GET("/todos", todoHandler.ListTodos)
			protected.POST("/todos", todoHandler.CreateTodo)
			protected.GET("/todos/:id", todoHandler.GetTodo)
			protected.PUT("/todos/:id", todoHandler.UpdateTodo)
			protected.DELETE("/todos/:id", todoHandler.DeleteTodo)
		}
	}

	return router
}
