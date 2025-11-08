package main

import (
	"urlshorten/config"
	"urlshorten/models"
	"urlshorten/router"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	config.ConnectDb()
	config.DB.AutoMigrate(&models.Url{})

	r := gin.Default()
	router.RegisterRouter(r)

	r.Run(":8080")
}
