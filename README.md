# YouTube Search Engine

A modern, fast, and beautiful YouTube search engine built with Go, Gin web framework, and the YouTube Data API v3.

## Features

- 🔍 **Advanced Search**: Search millions of YouTube videos with powerful filtering
- ⚡ **Lightning Fast**: Built with Go for optimal performance
- 📱 **Mobile Friendly**: Responsive design that works on all devices
- 🎨 **Modern UI**: Beautiful gradient design with smooth animations
- 📊 **Rich Results**: View count, duration, channel info, and more
- 🚀 **Easy Sharing**: Share videos across social platforms
- ⌨️ **Keyboard Shortcuts**: Press `/` to focus search, `Escape` to clear

## Screenshots

The application features a beautiful gradient interface with:
- Clean search interface on the homepage
- Rich video results with thumbnails, metadata, and sharing options
- Responsive design that adapts to mobile and desktop

## Prerequisites

- Go 1.19 or higher
- YouTube Data API v3 key from Google Cloud Console

## Getting Started

### 1. Clone the Repository

```bash
git clone <repository-url>
cd youtube-search-engine
```

### 2. Get YouTube API Key

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select an existing one
3. Enable the YouTube Data API v3
4. Create credentials (API key)
5. Copy your API key

### 3. Configure Environment Variables

```bash
# Copy the example config file
cp config.env.example config.env

# Edit the config file and add your API key
# YOUTUBE_API_KEY=your_actual_api_key_here
```

Or export the environment variable directly:

```bash
export YOUTUBE_API_KEY=your_actual_api_key_here
```

### 4. Install Dependencies

```bash
go mod tidy
```

### 5. Run the Application

```bash
go run .
```

Or build and run:

```bash
go build -o youtube-search-engine
./youtube-search-engine
```

The application will be available at `http://localhost:8080`

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `YOUTUBE_API_KEY` | YouTube Data API v3 key (required) | - |
| `PORT` | Server port | `8080` |
| `GIN_MODE` | Gin mode (`debug` or `release`) | `release` |

### API Limits

The YouTube Data API has quotas and limits:
- Free tier: 10,000 units per day
- Each search request costs approximately 100 units
- Monitor your usage in Google Cloud Console

## Project Structure

```
youtube-search-engine/
├── main.go              # Application entry point
├── youtube.go           # YouTube API integration
├── templates/           # HTML templates
│   ├── index.html       # Homepage
│   └── results.html     # Search results page
├── static/              # Static assets
│   ├── css/
│   │   └── style.css    # Main stylesheet
│   └── js/
│       └── app.js       # JavaScript functionality
├── config.env.example   # Environment configuration example
├── go.mod              # Go module file
├── go.sum              # Go dependencies
└── README.md           # This file
```

## API Endpoints

- `GET /` - Homepage
- `GET /search?q={query}` - Search results page
- `POST /api/search` - JSON API endpoint for search

## Features in Detail

### Search Functionality
- Search by keywords, phrases, or specific terms
- Results include video title, description, thumbnail, duration
- Channel information and view counts
- Publication dates

### User Interface
- Modern gradient design
- Responsive layout for mobile and desktop
- Smooth animations and hover effects
- Toast notifications for user feedback
- Modal dialogs for sharing functionality

### Keyboard Shortcuts
- `/` - Focus search input
- `Escape` - Clear search input (when focused)

### Sharing Options
- Native sharing API support (mobile devices)
- Fallback to clipboard copy
- Social media sharing (Twitter, Facebook)
- Email sharing

## Development

### Running in Development Mode

```bash
export GIN_MODE=debug
export YOUTUBE_API_KEY=your_api_key
go run .
```

### Building for Production

```bash
go build -ldflags="-s -w" -o youtube-search-engine
```

## Deployment

### Docker (Optional)

Create a `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -ldflags="-s -w" -o youtube-search-engine

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/youtube-search-engine .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
EXPOSE 8080
CMD ["./youtube-search-engine"]
```

### Environment Setup for Production

Make sure to set the environment variables:
- `YOUTUBE_API_KEY`
- `PORT` (if different from 8080)
- `GIN_MODE=release`

## Troubleshooting

### Common Issues

1. **"YOUTUBE_API_KEY environment variable is required"**
   - Make sure you've set the `YOUTUBE_API_KEY` environment variable
   - Check that your API key is valid and hasn't exceeded quotas

2. **"Failed to execute search"**
   - Verify your API key has YouTube Data API v3 enabled
   - Check your quota usage in Google Cloud Console
   - Ensure your API key isn't restricted to specific IPs/domains

3. **Port already in use**
   - Change the port using `PORT=3000 go run .`
   - Or kill the process using the port: `lsof -ti:8080 | xargs kill`

### API Quota Management

Monitor your API usage:
- Each search costs ~100 quota units
- Free tier provides 10,000 units/day
- Consider implementing caching for frequently searched terms
- Monitor usage in Google Cloud Console

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is open source and available under the MIT License.

## Acknowledgments

- YouTube Data API v3 by Google
- Gin web framework
- Font Awesome for icons
- Inter font family

---

