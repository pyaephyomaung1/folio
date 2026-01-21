package main

import (
	"folio/internal/database"
	"folio/internal/models"
	"folio/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	//database connection
	database.Connect()

	//migration here
	err := database.DB.AutoMigrate(&models.Author{}, &models.Category{}, &models.Book{})
	if err != nil {
		panic(err)
	}

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	routes.InitRoutes(r, database.DB)

	r.Run()
}
