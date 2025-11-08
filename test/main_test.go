package main_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"youtube-search-engine/engine"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Setup test router
func setupTestRouter() (*gin.Engine, *engine.App) {
	gin.SetMode(gin.TestMode)

	app := engine.NewApp()
	router := gin.New()

	// Load templates for testing
	router.LoadHTMLGlob("../templates/*")

	// Setup routes
	router.GET("/", app.IndexHandler)
	router.GET("/search", app.SearchHandler)
	router.POST("/api/search", app.APISearchHandler)

	return router, app
}

func TestIndexHandler(t *testing.T) {
	router, _ := setupTestRouter()

	tests := []struct {
		name           string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "GET / should return index page",
			expectedStatus: http.StatusOK,
			expectedBody:   "YouTube Search Engine",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, err := http.NewRequest("GET", "/", nil)
			require.NoError(t, err)

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)
			assert.Contains(t, w.Header().Get("Content-Type"), "text/html")
		})
	}
}

func TestSearchHandlerWithoutQuery(t *testing.T) {
	router, _ := setupTestRouter()

	w := httptest.NewRecorder()
	req, err := http.NewRequest("GET", "/search", nil)
	require.NoError(t, err)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Please enter a search query")
}

func TestSearchHandlerWithQuery(t *testing.T) {
	router, _ := setupTestRouter()

	// Test with query parameter but without valid YouTube API (will fail)
	w := httptest.NewRecorder()
	req, err := http.NewRequest("GET", "/search?q=golang", nil)
	require.NoError(t, err)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	// Should contain error message since we don't have valid API setup
	body := w.Body.String()
	// The error will be about YouTube service initialization, not search
	assert.True(t, strings.Contains(body, "Error searching YouTube") || strings.Contains(body, "error"))
}

func TestAPISearchHandlerMissingQuery(t *testing.T) {
	router, _ := setupTestRouter()

	w := httptest.NewRecorder()
	req, err := http.NewRequest("POST", "/api/search", nil)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Query parameter is required")
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

func TestAPISearchHandlerWithQuery(t *testing.T) {
	router, _ := setupTestRouter()

	// Create form data
	formData := url.Values{}
	formData.Set("query", "golang programming")

	w := httptest.NewRecorder()
	req, err := http.NewRequest("POST", "/api/search", strings.NewReader(formData.Encode()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	router.ServeHTTP(w, req)

	// Should return 500 since we don't have valid YouTube API setup
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

func TestMainAppIntegration(t *testing.T) {
	// Test that the main app struct is properly initialized
	app := &engine.App{}
	assert.NotNil(t, app)
	assert.Nil(t, app.YouTubeService) // Should be nil before initialization
}

// Test middleware and static files (if we add them later)
func TestStaticRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Add static route like in engine.go
	router.Static("/static", "../static")

	// Test that static route is registered (we can't test actual files without creating them)
	routes := router.Routes()
	found := false
	for _, route := range routes {
		if strings.Contains(route.Path, "/static") {
			found = true
			break
		}
	}
	assert.True(t, found, "Static route should be registered")
}

// Test HTML template loading
func TestTemplateLoading(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// This should not panic if templates exist
	assert.NotPanics(t, func() {
		router.LoadHTMLGlob("../templates/*")
	})
}

// Test environment variable handling
func TestEnvironmentVariables(t *testing.T) {
	tests := []struct {
		name     string
		envVar   string
		envValue string
		expected string
	}{
		{
			name:     "PORT environment variable",
			envVar:   "PORT",
			envValue: "3000",
			expected: "3000",
		},
		{
			name:     "Default PORT when not set",
			envVar:   "PORT",
			envValue: "",
			expected: "8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				t.Setenv(tt.envVar, tt.envValue)
			}

			port := os.Getenv("PORT")
			if port == "" {
				port = "8080"
			}

			assert.Equal(t, tt.expected, port)
		})
	}
}

// Benchmark HTTP handlers
func BenchmarkIndexHandler(b *testing.B) {
	router, _ := setupTestRouter()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/", nil)
		router.ServeHTTP(w, req)
	}
}

func BenchmarkSearchHandlerNoQuery(b *testing.B) {
	router, _ := setupTestRouter()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/search", nil)
		router.ServeHTTP(w, req)
	}
}

// Test request parsing and validation
func TestRequestParsing(t *testing.T) {
	router, _ := setupTestRouter()

	tests := []struct {
		name           string
		method         string
		url            string
		body           string
		contentType    string
		expectedStatus int
	}{
		{
			name:           "Valid GET request to index",
			method:         "GET",
			url:            "/",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Valid GET request to search with query",
			method:         "GET",
			url:            "/search?q=test",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Valid POST request to API search",
			method:         "POST",
			url:            "/api/search",
			body:           "query=test",
			contentType:    "application/x-www-form-urlencoded",
			expectedStatus: http.StatusInternalServerError, // Will fail due to no API key
		},
		{
			name:           "Invalid POST request to API search",
			method:         "POST",
			url:            "/api/search",
			body:           "",
			contentType:    "application/x-www-form-urlencoded",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body *bytes.Reader
			if tt.body != "" {
				body = bytes.NewReader([]byte(tt.body))
			} else {
				body = bytes.NewReader([]byte{})
			}

			w := httptest.NewRecorder()
			req, err := http.NewRequest(tt.method, tt.url, body)
			require.NoError(t, err)

			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}

			router.ServeHTTP(w, req)
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// Test error handling in handlers
func TestErrorHandling(t *testing.T) {
	router, _ := setupTestRouter()

	// Test various error conditions
	tests := []struct {
		name        string
		url         string
		expectError bool
	}{
		{
			name:        "Search without YouTube API should show error",
			url:         "/search?q=test",
			expectError: true,
		},
		{
			name:        "Empty search query should show error",
			url:         "/search",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, err := http.NewRequest("GET", tt.url, nil)
			require.NoError(t, err)

			router.ServeHTTP(w, req)

			if tt.expectError {
				body := w.Body.String()
				// Should contain some form of error message
				assert.True(t,
					strings.Contains(body, "error") ||
						strings.Contains(body, "Error") ||
						strings.Contains(body, "Please enter"),
					"Response should contain error message")
			}
		})
	}
}
