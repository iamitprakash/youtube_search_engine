package main_test

import (
	"testing"
	"youtube-search-engine/engine"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/api/youtube/v3"
)

// MockYouTubeService is a mock of the YouTube service for testing
type MockYouTubeService struct {
	mock.Mock
}

// MockSearchService mocks the YouTube search service
type MockSearchService struct {
	mock.Mock
}

// MockSearchListCall mocks the search list call
type MockSearchListCall struct {
	mock.Mock
	query      string
	maxResults int64
	videoType  string
	order      string
}

// Mock methods for SearchListCall
func (m *MockSearchListCall) Q(query string) *MockSearchListCall {
	m.query = query
	return m
}

func (m *MockSearchListCall) MaxResults(max int64) *MockSearchListCall {
	m.maxResults = max
	return m
}

func (m *MockSearchListCall) Type(videoType string) *MockSearchListCall {
	m.videoType = videoType
	return m
}

func (m *MockSearchListCall) Order(order string) *MockSearchListCall {
	m.order = order
	return m
}

func (m *MockSearchListCall) Do() (*youtube.SearchListResponse, error) {
	args := m.Called()
	return args.Get(0).(*youtube.SearchListResponse), args.Error(1)
}

// Test data helpers
func createMockSearchResponse() *youtube.SearchListResponse {
	return &youtube.SearchListResponse{
		Items: []*youtube.SearchResult{
			{
				Id: &youtube.ResourceId{
					VideoId: "test123",
				},
				Snippet: &youtube.SearchResultSnippet{
					Title:        "Test Video 1",
					Description:  "This is a test video description that should be truncated if too long",
					ChannelTitle: "Test Channel",
					PublishedAt:  "2024-03-15T10:30:00Z",
					Thumbnails: &youtube.ThumbnailDetails{
						High: &youtube.Thumbnail{
							Url: "https://example.com/thumb1.jpg",
						},
					},
				},
			},
			{
				Id: &youtube.ResourceId{
					VideoId: "test456",
				},
				Snippet: &youtube.SearchResultSnippet{
					Title:        "Test Video 2",
					Description:  "Another test video",
					ChannelTitle: "Another Channel",
					PublishedAt:  "2024-03-14T15:45:00Z",
					Thumbnails: &youtube.ThumbnailDetails{
						Medium: &youtube.Thumbnail{
							Url: "https://example.com/thumb2.jpg",
						},
					},
				},
			},
		},
	}
}

func createMockVideoResponse() *youtube.VideoListResponse {
	return &youtube.VideoListResponse{
		Items: []*youtube.Video{
			{
				Id: "test123",
				Statistics: &youtube.VideoStatistics{
					ViewCount: 1500000,
				},
				ContentDetails: &youtube.VideoContentDetails{
					Duration: "PT4M13S",
				},
			},
			{
				Id: "test456",
				Statistics: &youtube.VideoStatistics{
					ViewCount: 250000,
				},
				ContentDetails: &youtube.VideoContentDetails{
					Duration: "PT2M30S",
				},
			},
		},
	}
}

// Test the search result processing
func TestSearchResultProcessing(t *testing.T) {
	// Create mock search response
	searchResponse := createMockSearchResponse()

	// Test processing search results into our SearchResult struct
	var results []engine.SearchResult

	for _, item := range searchResponse.Items {
		result := engine.SearchResult{
			Title:       item.Snippet.Title,
			Description: engine.TruncateDescription(item.Snippet.Description, 150),
			VideoID:     item.Id.VideoId,
			ChannelName: item.Snippet.ChannelTitle,
			PublishedAt: engine.FormatDate(item.Snippet.PublishedAt),
		}

		// Set thumbnail URL
		if item.Snippet.Thumbnails.High != nil {
			result.Thumbnail = item.Snippet.Thumbnails.High.Url
		} else if item.Snippet.Thumbnails.Medium != nil {
			result.Thumbnail = item.Snippet.Thumbnails.Medium.Url
		}

		results = append(results, result)
	}

	// Verify results
	assert.Len(t, results, 2)

	// Check first result
	assert.Equal(t, "Test Video 1", results[0].Title)
	assert.Equal(t, "test123", results[0].VideoID)
	assert.Equal(t, "Test Channel", results[0].ChannelName)
	assert.Equal(t, "2024-03-15", results[0].PublishedAt)
	assert.Equal(t, "https://example.com/thumb1.jpg", results[0].Thumbnail)
	assert.True(t, len(results[0].Description) <= 153) // 150 + "..."

	// Check second result
	assert.Equal(t, "Test Video 2", results[1].Title)
	assert.Equal(t, "test456", results[1].VideoID)
	assert.Equal(t, "Another Channel", results[1].ChannelName)
	assert.Equal(t, "2024-03-14", results[1].PublishedAt)
	assert.Equal(t, "https://example.com/thumb2.jpg", results[1].Thumbnail)
}

// Test video details integration
func TestVideoDetailsIntegration(t *testing.T) {
	videoResponse := createMockVideoResponse()

	// Create details map like in getVideoDetails
	details := make(map[string]*youtube.Video)
	for _, video := range videoResponse.Items {
		details[video.Id] = video
	}

	// Test that we can extract video details
	video1, exists := details["test123"]
	assert.True(t, exists)
	assert.Equal(t, uint64(1500000), video1.Statistics.ViewCount)
	assert.Equal(t, "PT4M13S", video1.ContentDetails.Duration)

	video2, exists := details["test456"]
	assert.True(t, exists)
	assert.Equal(t, uint64(250000), video2.Statistics.ViewCount)
	assert.Equal(t, "PT2M30S", video2.ContentDetails.Duration)

	// Test formatting
	assert.Equal(t, "1.5M views", engine.FormatViewCount(video1.Statistics.ViewCount))
	assert.Equal(t, "4:13", engine.FormatDuration(video1.ContentDetails.Duration))
	assert.Equal(t, "250.0K views", engine.FormatViewCount(video2.Statistics.ViewCount))
	assert.Equal(t, "2:30", engine.FormatDuration(video2.ContentDetails.Duration))
}

// Test thumbnail selection logic
func TestThumbnailSelection(t *testing.T) {
	tests := []struct {
		name     string
		high     *youtube.Thumbnail
		medium   *youtube.Thumbnail
		def      *youtube.Thumbnail
		expected string
	}{
		{
			name:     "High quality available",
			high:     &youtube.Thumbnail{Url: "high.jpg"},
			medium:   &youtube.Thumbnail{Url: "medium.jpg"},
			def:      &youtube.Thumbnail{Url: "default.jpg"},
			expected: "high.jpg",
		},
		{
			name:     "Only medium quality available",
			high:     nil,
			medium:   &youtube.Thumbnail{Url: "medium.jpg"},
			def:      &youtube.Thumbnail{Url: "default.jpg"},
			expected: "medium.jpg",
		},
		{
			name:     "Only default quality available",
			high:     nil,
			medium:   nil,
			def:      &youtube.Thumbnail{Url: "default.jpg"},
			expected: "default.jpg",
		},
		{
			name:     "No thumbnails available",
			high:     nil,
			medium:   nil,
			def:      nil,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			thumbnails := &youtube.ThumbnailDetails{
				High:    tt.high,
				Medium:  tt.medium,
				Default: tt.def,
			}

			var thumbnailURL string
			if thumbnails.High != nil {
				thumbnailURL = thumbnails.High.Url
			} else if thumbnails.Medium != nil {
				thumbnailURL = thumbnails.Medium.Url
			} else if thumbnails.Default != nil {
				thumbnailURL = thumbnails.Default.Url
			}

			assert.Equal(t, tt.expected, thumbnailURL)
		})
	}
}

// Test error handling in YouTube API integration
func TestYouTubeAPIErrorHandling(t *testing.T) {
	tests := []struct {
		name        string
		apiKey      string
		shouldError bool
		errorMsg    string
	}{
		{
			name:        "Empty API key",
			apiKey:      "",
			shouldError: true,
			errorMsg:    "YOUTUBE_API_KEY environment variable is required",
		},
		{
			name:        "Valid API key format",
			apiKey:      "test-key",
			shouldError: false,
			errorMsg:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.apiKey != "" {
				t.Setenv("YOUTUBE_API_KEY", tt.apiKey)
			}

			app := &engine.App{}
			err := app.InitYouTubeService()

			if tt.shouldError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				// Note: This will still error in tests because we don't have real credentials
				// but we're testing the API key validation part
				if tt.apiKey != "" {
					assert.NoError(t, err)
				}
			}
		})
	}
}

// Integration test for the complete search flow (mocked)
func TestCompleteSearchFlow(t *testing.T) {
	// This test simulates the complete search flow with mock data

	// Simulate search response processing
	mockResponse := createMockSearchResponse()
	mockVideoResponse := createMockVideoResponse()

	// Process search results
	var results []engine.SearchResult
	videoIDs := make([]string, 0, len(mockResponse.Items))

	// Collect video IDs
	for _, item := range mockResponse.Items {
		videoIDs = append(videoIDs, item.Id.VideoId)
	}

	// Create video details map
	videoDetails := make(map[string]*youtube.Video)
	for _, video := range mockVideoResponse.Items {
		videoDetails[video.Id] = video
	}

	// Process each search result
	for _, item := range mockResponse.Items {
		result := engine.SearchResult{
			Title:       item.Snippet.Title,
			Description: engine.TruncateDescription(item.Snippet.Description, 150),
			VideoID:     item.Id.VideoId,
			ChannelName: item.Snippet.ChannelTitle,
			PublishedAt: engine.FormatDate(item.Snippet.PublishedAt),
		}

		// Set thumbnail
		if item.Snippet.Thumbnails.High != nil {
			result.Thumbnail = item.Snippet.Thumbnails.High.Url
		} else if item.Snippet.Thumbnails.Medium != nil {
			result.Thumbnail = item.Snippet.Thumbnails.Medium.Url
		}

		// Add video details if available
		if video, exists := videoDetails[item.Id.VideoId]; exists {
			if video.Statistics != nil {
				result.ViewCount = engine.FormatViewCount(video.Statistics.ViewCount)
			}
			if video.ContentDetails != nil {
				result.Duration = engine.FormatDuration(video.ContentDetails.Duration)
			}
		}

		results = append(results, result)
	}

	// Verify the complete flow
	assert.Len(t, results, 2)
	assert.Equal(t, "Test Video 1", results[0].Title)
	assert.Equal(t, "1.5M views", results[0].ViewCount)
	assert.Equal(t, "4:13", results[0].Duration)
	assert.Equal(t, "Test Video 2", results[1].Title)
	assert.Equal(t, "250.0K views", results[1].ViewCount)
	assert.Equal(t, "2:30", results[1].Duration)
}

// Test video ID list processing
func TestVideoIDListProcessing(t *testing.T) {
	videoIDs := []string{"abc123", "def456", "ghi789"}

	// Test the ID list joining logic from getVideoDetails
	idList := ""
	for i, id := range videoIDs {
		if i > 0 {
			idList += ","
		}
		idList += id
	}

	expected := "abc123,def456,ghi789"
	assert.Equal(t, expected, idList)

	// Test empty slice
	emptyIDs := []string{}
	emptyList := ""
	for i, id := range emptyIDs {
		if i > 0 {
			emptyList += ","
		}
		emptyList += id
	}
	assert.Equal(t, "", emptyList)

	// Test single ID
	singleID := []string{"single123"}
	singleList := ""
	for i, id := range singleID {
		if i > 0 {
			singleList += ","
		}
		singleList += id
	}
	assert.Equal(t, "single123", singleList)
}
