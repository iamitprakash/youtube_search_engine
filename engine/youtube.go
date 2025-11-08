package engine

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// InitYouTubeService initializes the YouTube API service
func (app *App) InitYouTubeService() error {
	apiKey := os.Getenv("YOUTUBE_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("YOUTUBE_API_KEY environment variable is required")
	}

	ctx := context.Background()
	service, err := youtube.NewService(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return fmt.Errorf("failed to create YouTube service: %v", err)
	}

	app.YouTubeService = service
	return nil
}

// SearchYouTube performs a YouTube search and returns formatted results
func (app *App) SearchYouTube(query string) ([]SearchResult, error) {
	if app.YouTubeService == nil {
		return nil, fmt.Errorf("YouTube service not initialized")
	}

	call := app.YouTubeService.Search.List([]string{"id", "snippet"}).
		Q(query).
		MaxResults(20).
		Type("video").
		Order("relevance")

	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %v", err)
	}

	var results []SearchResult
	videoIDs := make([]string, 0, len(response.Items))

	// Collect video IDs for additional details
	for _, item := range response.Items {
		videoIDs = append(videoIDs, item.Id.VideoId)
	}

	// Get additional video details (duration, view count, etc.)
	videoDetails, err := app.getVideoDetails(videoIDs)
	if err != nil {
		// If we can't get details, proceed with basic info
		videoDetails = make(map[string]*youtube.Video)
	}

	for _, item := range response.Items {
		result := SearchResult{
			Title:       item.Snippet.Title,
			Description: TruncateDescription(item.Snippet.Description, 150),
			VideoID:     item.Id.VideoId,
			ChannelName: item.Snippet.ChannelTitle,
			PublishedAt: FormatDate(item.Snippet.PublishedAt),
		}

		// Set thumbnail URL (prefer high quality, fallback to default)
		if item.Snippet.Thumbnails.High != nil {
			result.Thumbnail = item.Snippet.Thumbnails.High.Url
		} else if item.Snippet.Thumbnails.Medium != nil {
			result.Thumbnail = item.Snippet.Thumbnails.Medium.Url
		} else if item.Snippet.Thumbnails.Default != nil {
			result.Thumbnail = item.Snippet.Thumbnails.Default.Url
		}

		// Add video details if available
		if video, exists := videoDetails[item.Id.VideoId]; exists {
			if video.Statistics != nil {
				result.ViewCount = FormatViewCount(video.Statistics.ViewCount)
			}
			if video.ContentDetails != nil {
				result.Duration = FormatDuration(video.ContentDetails.Duration)
			}
		}

		results = append(results, result)
	}

	return results, nil
}

func (app *App) getVideoDetails(videoIDs []string) (map[string]*youtube.Video, error) {
	if len(videoIDs) == 0 {
		return make(map[string]*youtube.Video), nil
	}

	// Join video IDs with commas for batch request
	idList := ""
	for i, id := range videoIDs {
		if i > 0 {
			idList += ","
		}
		idList += id
	}

	call := app.YouTubeService.Videos.List([]string{"statistics", "contentDetails"}).Id(idList)
	response, err := call.Do()
	if err != nil {
		return nil, err
	}

	details := make(map[string]*youtube.Video)
	for _, video := range response.Items {
		details[video.Id] = video
	}

	return details, nil
}

// TruncateDescription truncates a description to the specified maximum length
func TruncateDescription(desc string, maxLen int) string {
	if maxLen < 0 {
		return "..."
	}
	if len(desc) <= maxLen {
		return desc
	}
	return desc[:maxLen] + "..."
}

// FormatViewCount formats view count for display
func FormatViewCount(count uint64) string {
	if count >= 1000000000 {
		return fmt.Sprintf("%.1fB views", float64(count)/1000000000)
	} else if count >= 1000000 {
		return fmt.Sprintf("%.1fM views", float64(count)/1000000)
	} else if count >= 1000 {
		return fmt.Sprintf("%.1fK views", float64(count)/1000)
	}
	return fmt.Sprintf("%d views", count)
}

// FormatDuration formats YouTube duration (ISO 8601) for display
func FormatDuration(duration string) string {
	// YouTube returns duration in ISO 8601 format (PT4M13S)
	// This is a simple parser for common cases
	if duration == "" {
		return ""
	}

	// Check for invalid format
	if duration == "INVALID" || duration == "PTNM" {
		return ""
	}

	// Remove PT prefix
	if len(duration) > 2 && duration[:2] == "PT" {
		duration = duration[2:]
	} else if duration == "PT" {
		return "0:00"
	}

	// Simple parsing for minutes and seconds
	var minutes, seconds int
	var result string

	// Parse minutes
	for i, char := range duration {
		if char == 'M' {
			if i > 0 {
				minutes, _ = strconv.Atoi(duration[:i])
				duration = duration[i+1:]
			}
			break
		}
	}

	// Parse seconds
	for i, char := range duration {
		if char == 'S' {
			if i > 0 {
				seconds, _ = strconv.Atoi(duration[:i])
			}
			break
		}
	}

	if minutes > 0 {
		result = fmt.Sprintf("%d:%02d", minutes, seconds)
	} else {
		result = fmt.Sprintf("0:%02d", seconds)
	}

	return result
}

// FormatDate formats a date string for display
func FormatDate(dateStr string) string {
	// This is a simplified date formatter
	// In a production app, you'd want to properly parse and format dates
	if len(dateStr) >= 10 {
		return dateStr[:10] // Return YYYY-MM-DD part
	}
	return dateStr
}
