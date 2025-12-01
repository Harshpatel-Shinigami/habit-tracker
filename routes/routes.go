package routes

import (
	"habit-tracker/controllers"
	"habit-tracker/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	// Public Routes
	router.GET("/login", controllers.ShowLogin)
	router.POST("/login", controllers.Login)
	router.POST("/register", controllers.Register)
	router.GET("/logout", controllers.Logout)

	// Protected Routes
	authorized := router.Group("/")
	authorized.Use(middleware.AuthRequired())
	{
		authorized.GET("/", controllers.Dashboard)
		authorized.POST("/habit", controllers.CreateHabit)
		authorized.POST("/habit/toggle", controllers.ToggleHabit)
		authorized.GET("/habit/delete/:id", controllers.DeleteHabit)
	}
}
