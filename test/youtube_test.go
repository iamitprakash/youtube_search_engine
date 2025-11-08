package main_test

import (
	"testing"
	"youtube-search-engine/engine"

	"github.com/stretchr/testify/assert"
)

// Test helper functions
func TestTruncateDescription(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{
			name:     "Short description",
			input:    "Short text",
			maxLen:   20,
			expected: "Short text",
		},
		{
			name:     "Long description gets truncated",
			input:    "This is a very long description that should be truncated",
			maxLen:   20,
			expected: "This is a very long ...",
		},
		{
			name:     "Empty description",
			input:    "",
			maxLen:   10,
			expected: "",
		},
		{
			name:     "Exact length",
			input:    "Exact",
			maxLen:   5,
			expected: "Exact",
		},
		{
			name:     "Zero max length",
			input:    "Any text",
			maxLen:   0,
			expected: "...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.TruncateDescription(tt.input, tt.maxLen)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatViewCount(t *testing.T) {
	tests := []struct {
		name     string
		count    uint64
		expected string
	}{
		{
			name:     "Less than 1000",
			count:    999,
			expected: "999 views",
		},
		{
			name:     "Thousands",
			count:    1500,
			expected: "1.5K views",
		},
		{
			name:     "Millions",
			count:    2500000,
			expected: "2.5M views",
		},
		{
			name:     "Billions",
			count:    1500000000,
			expected: "1.5B views",
		},
		{
			name:     "Zero views",
			count:    0,
			expected: "0 views",
		},
		{
			name:     "Exact thousand",
			count:    1000,
			expected: "1.0K views",
		},
		{
			name:     "Exact million",
			count:    1000000,
			expected: "1.0M views",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.FormatViewCount(tt.count)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration string
		expected string
	}{
		{
			name:     "Minutes and seconds",
			duration: "PT4M13S",
			expected: "4:13",
		},
		{
			name:     "Only seconds",
			duration: "PT30S",
			expected: "0:30",
		},
		{
			name:     "Only minutes",
			duration: "PT5M",
			expected: "5:00",
		},
		{
			name:     "Empty duration",
			duration: "",
			expected: "",
		},
		{
			name:     "Single digit seconds",
			duration: "PT2M5S",
			expected: "2:05",
		},
		{
			name:     "Long duration",
			duration: "PT15M42S",
			expected: "15:42",
		},
		{
			name:     "No PT prefix",
			duration: "4M13S",
			expected: "4:13",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.FormatDuration(tt.duration)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatDate(t *testing.T) {
	tests := []struct {
		name     string
		dateStr  string
		expected string
	}{
		{
			name:     "Full datetime",
			dateStr:  "2024-03-15T10:30:00Z",
			expected: "2024-03-15",
		},
		{
			name:     "Date only",
			dateStr:  "2024-03-15",
			expected: "2024-03-15",
		},
		{
			name:     "Short date",
			dateStr:  "2024-03",
			expected: "2024-03",
		},
		{
			name:     "Empty date",
			dateStr:  "",
			expected: "",
		},
		{
			name:     "Very short string",
			dateStr:  "2024",
			expected: "2024",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.FormatDate(tt.dateStr)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Test initYouTubeService function
func TestInitYouTubeService(t *testing.T) {
	tests := []struct {
		name        string
		apiKey      string
		shouldError bool
	}{
		{
			name:        "Missing API key",
			apiKey:      "",
			shouldError: true,
		},
		{
			name:        "Valid API key format",
			apiKey:      "fake-api-key-for-testing",
			shouldError: false,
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
				assert.Nil(t, app.YouTubeService)
			} else {
				if tt.apiKey != "" {
					// We expect this to succeed with initialization
					assert.NoError(t, err)
					assert.NotNil(t, app.YouTubeService)
				}
			}
		})
	}
}

// Benchmark tests
func BenchmarkTruncateDescription(b *testing.B) {
	longText := "This is a very long description that will be truncated to test the performance of the truncation function with various lengths of text input"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.TruncateDescription(longText, 50)
	}
}

func BenchmarkFormatViewCount(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.FormatViewCount(1234567890)
	}
}

func BenchmarkFormatDuration(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.FormatDuration("PT15M42S")
	}
}

// Test SearchResult struct creation
func TestSearchResultStruct(t *testing.T) {
	result := engine.SearchResult{
		Title:       "Test Video",
		Description: "Test Description",
		Thumbnail:   "https://example.com/thumb.jpg",
		VideoID:     "test123",
		ChannelName: "Test Channel",
		ViewCount:   "1.5M views",
		Duration:    "4:32",
		PublishedAt: "2024-03-15",
	}

	assert.Equal(t, "Test Video", result.Title)
	assert.Equal(t, "Test Description", result.Description)
	assert.Equal(t, "https://example.com/thumb.jpg", result.Thumbnail)
	assert.Equal(t, "test123", result.VideoID)
	assert.Equal(t, "Test Channel", result.ChannelName)
	assert.Equal(t, "1.5M views", result.ViewCount)
	assert.Equal(t, "4:32", result.Duration)
	assert.Equal(t, "2024-03-15", result.PublishedAt)
}

// Edge cases and error handling tests
func TestFormatViewCountEdgeCases(t *testing.T) {
	// Test very large numbers
	result := engine.FormatViewCount(18446744073709551615) // max uint64
	assert.Contains(t, result, "B views")

	// Test boundary values
	assert.Equal(t, "1.0K views", engine.FormatViewCount(1000))
	assert.Equal(t, "1.0M views", engine.FormatViewCount(1000000))
	assert.Equal(t, "1.0B views", engine.FormatViewCount(1000000000))
}

func TestFormatDurationEdgeCases(t *testing.T) {
	// Test malformed durations
	assert.Equal(t, "", engine.FormatDuration("INVALID"))
	assert.Equal(t, "0:00", engine.FormatDuration("PT0S"))
	assert.Equal(t, "0:00", engine.FormatDuration("PT0M0S"))

	// Test missing components
	assert.Equal(t, "0:00", engine.FormatDuration("PT"))
	assert.Equal(t, "", engine.FormatDuration("PTNM"))
}

func TestTruncateDescriptionEdgeCases(t *testing.T) {
	// Test with unicode characters
	unicode := "Hello 世界! This is unicode text 🚀"
	result := engine.TruncateDescription(unicode, 10)
	assert.True(t, len(result) <= 13) // 10 + "..."

	// Test negative max length (should be handled gracefully)
	result = engine.TruncateDescription("test", -1)
	assert.Equal(t, "...", result)
}
