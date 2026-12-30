package main

import (
	"blog-api/config"
	"blog-api/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak terbaca; menggunakan environement yang tersedia")
	}

	if len(os.Getenv("JWT_SECRET")) < 32 {
		log.Fatal("JWT_SECRET minimal 32 byte")
	}

	db := config.ConnectDatabase()
	r := gin.Default()
	routes.SetupRoutes(r, db)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := r.Run("127.0.0.1:" + port); err != nil {
		log.Fatal(err)
	}
}
