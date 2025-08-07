# YouTube Download Bot 🤖📹

A Telegram bot that downloads YouTube videos and sends them directly to your chat. Simply send a YouTube link and get the video file!

![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![Telegram](https://img.shields.io/badge/Telegram-2CA5E0?style=for-the-badge&logo=telegram&logoColor=white)
![YouTube](https://img.shields.io/badge/YouTube-%23FF0000.svg?style=for-the-badge&logo=YouTube&logoColor=white)
![Docker](https://img.shields.io/badge/docker-%230db7ed.svg?style=for-the-badge&logo=docker&logoColor=white)

## ✨ Features

- 📥 Download YouTube videos by URL using yt-dlp
- 🍪 Cookie support for private/age-restricted content
- 🎬 Automatic best quality selection (MP4 preferred)
- 📤 Direct file delivery to Telegram
- 🗑️ Automatic cleanup of temporary files
- 📏 File size validation (50MB Telegram limit)
- 🔒 Safe filename handling
- 🚀 Docker support with yt-dlp pre-installed
- ⚡ Asynchronous request processing
- 🛡️ Input validation and error handling

## ⭐ Screenshot

<img width="662" height="683" alt="image" src="https://github.com/user-attachments/assets/d1f5d356-16c0-405f-ac70-4e13fddbfb1e" />


## 🚀 Quick Start

### Prerequisites

- Go 1.21+ (for local build)
- **yt-dlp** installed and available in PATH
- Telegram Bot Token from [@BotFather](https://t.me/BotFather)
- Docker (optional, for containerized deployment)
- Cookies.txt file (optional, for private/restricted content)

### Getting Bot Token

1. Message [@BotFather](https://t.me/BotFather) on Telegram
2. Send `/newbot` and follow instructions
3. Save your bot token (format: `1234567890:ABCdefGHIjklMNOpqrSTUvwxyz`)

## 🔧 Installation & Running

### Method 1: Docker Compose (Recommended)

```bash
# Clone repository
git clone https://github.com/hedgeg0d/yt_dowloadbot.git
cd yt_dowloadbot

# Create environment file
cp .env.example .env
# Edit .env and add your TELEGRAM_BOT_TOKEN

# Start bot
docker-compose up -d

# View logs
docker-compose logs -f
```

### Method 2: Local Build

```bash
# Install yt-dlp first
pip install yt-dlp
# or on macOS: brew install yt-dlp
# or download from: https://github.com/yt-dlp/yt-dlp

# Clone and setup
git clone https://github.com/hedgeg0d/yt_dowloadbot.git
cd yt_dowloadbot
go mod download

# Set environment variables
export TELEGRAM_BOT_TOKEN="your_bot_token_here"
# Optional: Set cookie file path
export COOKIE_FILE="./cookies/cookies.txt"

# Run bot
go run main.go

# Or build and run
go build -o downloadbot .
./downloadbot
```

### Method 3: Make Commands

```bash
make dev-setup  # Setup development environment
make build      # Build binary
make run        # Run bot
make test       # Run tests
make docker-run # Run with Docker Compose
```

## 📱 Usage

1. Start your bot in Telegram
2. Send `/start` to begin
3. Send a YouTube video URL
4. Wait for download and receive your video file!

### Supported URL Formats

- `https://www.youtube.com/watch?v=VIDEO_ID`
- `https://youtu.be/VIDEO_ID`
- `https://m.youtube.com/watch?v=VIDEO_ID`

### Bot Commands

- `/start` - Welcome message and instructions
- `/help` - Show usage help

### Example Usage

```
User: /start
Bot: Hi! Send me a YouTube video link and I'll download it for you!

User: https://www.youtube.com/watch?v=dQw4w9WgXcQ
Bot: 🔄 Starting video download...
Bot: ⬇️ Downloading video...
Bot: 📤 Sending video...
Bot: [VIDEO FILE] 🎬 Rick Astley - Never Gonna Give You Up
     💾 Size: 15.2 MB
Bot: ✅ Video sent successfully!
```

## ⚙️ Configuration

### Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `TELEGRAM_BOT_TOKEN` | Your Telegram bot token | ✅ Yes |
| `COOKIE_FILE` | Path to cookies.txt file | ❌ Optional |

### Docker Environment

Create a `.env` file:
```env
TELEGRAM_BOT_TOKEN=your_bot_token_here
COOKIE_FILE=/app/cookies/cookies.txt
```

### Cookie Setup (Optional)

For accessing private, age-restricted, or region-blocked content:

1. **Export cookies from your browser:**
   - Install "Get cookies.txt LOCALLY" extension
   - Go to youtube.com and log in
   - Export cookies and save as `cookies/cookies.txt`

2. **Set environment variable:**
   ```bash
   export COOKIE_FILE="./cookies/cookies.txt"
   # or in .env file:
   COOKIE_FILE=/app/cookies/cookies.txt
   ```

3. **Security note:** Never share cookie files - they contain your auth data

## 📊 Technical Details

### Architecture

- **Language**: Go 1.21+
- **Telegram API**: go-telegram-bot-api/v5
- **YouTube Downloader**: yt-dlp (external binary)
- **Containerization**: Docker with multi-stage builds
- **Base Image**: Python Alpine (for yt-dlp support)
- **Security**: Non-root Docker user, input validation

### File Processing

1. URL validation with regex patterns
2. yt-dlp binary execution for video info retrieval
3. Best quality format selection (MP4 preferred)
4. yt-dlp download to temporary directory with size limits
5. File size validation (50MB limit)
6. Telegram upload with metadata
7. Automatic cleanup of temporary files
8. Optional cookie authentication for restricted content

### Performance

- **Concurrent processing**: Each message handled in separate goroutine
- **Memory efficient**: Streaming download without full buffering
- **Auto cleanup**: No disk space accumulation
- **Error recovery**: Graceful handling of failed downloads

## ⚠️ Limitations

- **File size limit**: 50 MB (Telegram restriction)
- **Platform support**: YouTube only
- **Download speed**: Depends on video size and server connection
- **No playlist support**: Single videos only
- **No audio extraction**: Video files only

## 🐳 Docker Details

### Multi-stage Build
- Optimized for size and security
- Non-root user execution
- Minimal Alpine Linux base image
- Automated dependency management

### Resource Limits
```yaml
services:
  youtube-bot:
    mem_limit: 512m
    cpu_limit: "0.5"
```

## 🧪 Development

### Running Tests
```bash
go test -v ./...           # Run all tests
go test -race -cover ./... # With race detection and coverage
make test                  # Using Makefile
```

### Code Quality
```bash
make format  # Format code with gofmt
make lint    # Run golangci-lint
make check   # Full quality check
```

### Building for Different Platforms
```bash
make build-linux   # Linux AMD64
make build-windows # Windows AMD64
make build-mac     # macOS AMD64
make build-all     # All platforms
```

## 🔒 Security Features

- Input validation for YouTube URLs
- Filename sanitization to prevent directory traversal
- Non-root Docker container execution
- Automatic cleanup prevents disk space attacks
- No persistent user data storage
- Environment-based secret management

## 🐛 Troubleshooting

### Common Issues

**Bot doesn't respond:**
- Check bot token is correct
- Verify internet connection
- Check bot isn't blocked

**"File too large" error:**
- Video exceeds 50MB Telegram limit
- Try shorter videos

**Download fails:**
- Video may be private/unavailable
- Check video is accessible in your region
- Verify YouTube URL format
- Try using cookies for private/restricted content

**yt-dlp errors:**
- Ensure yt-dlp is installed and up to date
- Check yt-dlp version: `yt-dlp --version`
- Update yt-dlp: `pip install -U yt-dlp`
- Check cookies.txt format if using authentication

**Docker issues:**
```bash
docker-compose logs        # Check container logs
docker-compose down && docker-compose up -d  # Restart
make docker-logs          # View logs with Make

# Check yt-dlp in container
docker-compose exec youtube-bot yt-dlp --version
```

**Cookie issues:**
- Ensure cookies.txt is in Netscape format
- Check file permissions (readable by container user)
- Verify cookies haven't expired
- Re-export cookies if downloads fail

## 📈 Monitoring

### Docker Logs
```bash
docker-compose logs -f --tail=50  # Real-time logs
docker stats                      # Resource usage
```

### Health Checks
- Bot responds to `/start` command
- Successful video download test
- Container resource monitoring

## 🤝 Contributing

Contributions are welcome! Please feel free to:

1. **Fork** the repository
2. **Create** a feature branch (`git checkout -b feature/amazing-feature`)
3. **Commit** your changes (`git commit -m 'Add amazing feature'`)
4. **Push** to the branch (`git push origin feature/amazing-feature`)
5. **Open** a Pull Request

### Development Setup
```bash
git clone https://github.com/YOUR_USERNAME/yt_dowloadbot.git
cd yt_dowloadbot
make dev-setup
```

### Code Standards
- Follow Go conventions and `gofmt` formatting
- Add tests for new functionality
- Update documentation as needed
- Run `make check` before submitting PR

## 📋 Project Structure

```
yt_dowloadbot/
├── main.go              # Main application
├── main_test.go         # Unit tests
├── go.mod              # Go module definition
├── go.sum              # Go module checksums
├── Dockerfile          # Docker image definition
├── docker-compose.yml  # Docker Compose configuration
├── Makefile            # Development automation
├── .env.example        # Environment variables template
├── .gitignore          # Git ignore rules
├── .golangci.yml       # Linter configuration
└── README.md           # This file
```

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👨‍💻 Author

**hedgeg0d**
- GitHub: [@hedgeg0d](https://github.com/hedgeg0d)
- Repository: [yt_dowloadbot](https://github.com/hedgeg0d/yt_dowloadbot)

## 🆘 Support

If you encounter any issues:

1. Check this README and troubleshooting section
2. Search [existing issues](https://github.com/hedgeg0d/yt_dowloadbot/issues)
3. Create a [new issue](https://github.com/hedgeg0d/yt_dowloadbot/issues/new) with:
   - Detailed description
   - Steps to reproduce
   - Environment information
   - Bot logs (if applicable)

## ⭐ Show Your Support

If this project helped you, please consider:
- ⭐ **Starring** the repository
- 🍴 **Forking** for your own modifications
- 🐛 **Reporting** bugs or issues
- 💡 **Suggesting** new features
- 📖 **Improving** documentation

---

**Made with ❤️ by hedgeg0d**

*Simple, efficient YouTube video downloading for Telegram users*
