package main

import (
	"qrcode-api/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// Health check endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "API is running!"})
	})

	// Main POST endpoint
	router.POST("/events", handlers.CreateCollectionEvent)

	// GET endpoint to query all blockchain events
	router.GET("/events", handlers.GetAllBlockchainEvents)

	// Start server on port 8080
	router.Run(":8080")
}
