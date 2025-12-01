package main

import (
	"habit-tracker/config"
	"habit-tracker/routes"
	"log"
	"os"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load env
	_ = godotenv.Load()

	// Connect DB
	config.ConnectDB()

	router := gin.Default()

	// Setup Sessions
	secret := os.Getenv("SESSION_SECRET")
	store := cookie.NewStore([]byte(secret))
	router.Use(sessions.Sessions("mysession", store))

	// Load Templates
	router.LoadHTMLGlob("views/*")

	// Setup Routes
	routes.SetupRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	router.Run(":" + port)
}
