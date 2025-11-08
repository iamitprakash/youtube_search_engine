package main

import (
	"log"

	"youtube-search-engine/engine"
)

func main() {
	// Create new application instance
	app := engine.NewApp()

	// Initialize YouTube service
	if err := app.InitYouTubeService(); err != nil {
		log.Fatal("Failed to initialize YouTube service:", err)
	}

	// Setup router
	router := app.SetupRouter()

	// Get port from environment or use default
	port := engine.GetPort()

	log.Printf("Starting YouTube search engine on port %s", port)
	log.Printf("Visit: http://localhost:%s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
