package engine

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"google.golang.org/api/youtube/v3"
)

// App represents the main application structure
type App struct {
	YouTubeService *youtube.Service
}

// SearchResult represents a YouTube search result
type SearchResult struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Thumbnail   string `json:"thumbnail"`
	VideoID     string `json:"video_id"`
	ChannelName string `json:"channel_name"`
	ViewCount   string `json:"view_count"`
	Duration    string `json:"duration"`
	PublishedAt string `json:"published_at"`
}

// NewApp creates a new application instance
func NewApp() *App {
	return &App{}
}

// SetupRouter configures and returns the Gin router
func (app *App) SetupRouter() *gin.Engine {
	// Set Gin to production mode for better performance
	gin.SetMode(gin.ReleaseMode)

	// Setup router
	router := gin.Default()

	// Load HTML templates
	router.LoadHTMLGlob("templates/*")

	// Serve static files
	router.Static("/static", "./static")

	// Routes
	router.GET("/", app.IndexHandler)
	router.GET("/search", app.SearchHandler)
	router.POST("/api/search", app.APISearchHandler)

	return router
}

// IndexHandler handles the homepage
func (app *App) IndexHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "YouTube Search Engine",
	})
}

// SearchHandler handles search requests
func (app *App) SearchHandler(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "YouTube Search Engine",
			"error": "Please enter a search query",
		})
		return
	}

	results, err := app.SearchYouTube(query)
	if err != nil {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "YouTube Search Engine",
			"error": "Error searching YouTube: " + err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "results.html", gin.H{
		"title":   "Search Results",
		"query":   query,
		"results": results,
	})
}

// APISearchHandler handles API search requests
func (app *App) APISearchHandler(c *gin.Context) {
	query := c.PostForm("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter is required"})
		return
	}

	results, err := app.SearchYouTube(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"results": results})
}

// GetPort returns the port from environment or default
func GetPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return port
}
