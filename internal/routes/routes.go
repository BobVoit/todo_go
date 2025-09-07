package routes

import (
	"todoapi/internal/controllers"
	"todoapi/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	authGroup := r.Group("/")
	authGroup.Use(middleware.AuthMiddleware())

	taskRoutes := authGroup.Group("/tasks")
	{
		taskRoutes.POST("/", controllers.CreateTask)
		taskRoutes.GET("/", controllers.GetTasks)
		taskRoutes.GET("/:id", controllers.GetTaskByID)
		taskRoutes.PUT("/:id", controllers.UpdateTask)
		taskRoutes.DELETE("/:id", controllers.DeleteTask)
	}

	// маршрут без авторизации
	r.POST("/signup", controllers.Signup)
	r.POST("/login", controllers.Login)

	return r
}
