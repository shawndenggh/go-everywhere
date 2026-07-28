package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func serverAddress() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return ":" + port
}

func setupRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	return router
}

func main() {
	router := setupRouter()

	if err := router.Run(serverAddress()); err != nil {
		log.Fatal(err)
	}
}
