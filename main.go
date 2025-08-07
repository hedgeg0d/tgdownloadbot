package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	api        *tgbotapi.BotAPI
	cookieFile string
}

func main() {
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if botToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = false
	log.Printf("Authorized on account %s", bot.Self.UserName)

	cookieFile := os.Getenv("COOKIE_FILE")
	if cookieFile != "" {
		log.Printf("Using cookie file: %s", cookieFile)
	}

	ytBot := &Bot{
		api:        bot,
		cookieFile: cookieFile,
	}

	if !ytBot.checkYtDlp() {
		log.Fatal("yt-dlp is not installed or not found in PATH")
	}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil {
			go ytBot.handleMessage(update.Message)
		}
	}
}

func (b *Bot) checkYtDlp() bool {
	cmd := exec.Command("yt-dlp", "--version")
	err := cmd.Run()
	if err == nil {
		log.Println("yt-dlp found and working")
		return true
	}
	log.Printf("yt-dlp check failed: %v", err)
	return false
}

func (b *Bot) handleMessage(message *tgbotapi.Message) {
	if message.IsCommand() {
		switch message.Command() {
		case "start":
			b.sendMessage(message.Chat.ID, "Hi! Send me a YouTube video link and I'll download it for you!")
		case "help":
			b.sendMessage(message.Chat.ID, "Just send me a YouTube video link and I'll download it for you!\n\nSupported formats:\n- https://www.youtube.com/watch?v=...\n- https://youtu.be/...\n- https://m.youtube.com/watch?v=...")
		}
		return
	}

	if !b.isYouTubeURL(message.Text) {
		b.sendMessage(message.Chat.ID, "Please send a valid YouTube video link.")
		return
	}

	b.sendMessage(message.Chat.ID, "🔄 Starting video download...")

	if err := b.downloadAndSendVideo(message.Chat.ID, message.Text); err != nil {
		log.Printf("Error downloading video: %v", err)
		b.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Error downloading video: %v", err))
	}
}

func (b *Bot) isYouTubeURL(url string) bool {
	ytRegex := regexp.MustCompile(`^https?://(www\.)?(youtube\.com/watch\?v=|youtu\.be/|m\.youtube\.com/watch\?v=)[\w-]+`)
	return ytRegex.MatchString(url)
}

func (b *Bot) downloadAndSendVideo(chatID int64, url string) error {
	tempDir := "temp"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}

	b.sendMessage(chatID, "⬇️ Downloading video...")

	videoInfo, err := b.getVideoInfo(url)
	if err != nil {
		return fmt.Errorf("failed to get video info: %w", err)
	}

	outputPath := filepath.Join(tempDir, "%(title)s.%(ext)s")

	args := []string{
		"--format", "best[ext=mp4]/best",
		"--output", outputPath,
		"--no-playlist",
		"--max-filesize", "50M",
		url,
	}

	if b.cookieFile != "" {
		args = append([]string{"--cookies", b.cookieFile}, args...)
	}

	cmd := exec.Command("yt-dlp", args...)
	output, err := cmd.CombinedOutput()

	if err != nil {
		log.Printf("yt-dlp error: %s", string(output))
		return fmt.Errorf("download failed: %s", string(output))
	}

	downloadedFiles, err := filepath.Glob(filepath.Join(tempDir, "*"))
	if err != nil || len(downloadedFiles) == 0 {
		return fmt.Errorf("no files downloaded")
	}

	filePath := downloadedFiles[0]
	defer os.Remove(filePath)

	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	if fileInfo.Size() > 50*1024*1024 {
		return fmt.Errorf("file too large (%.1f MB). Maximum size: 50 MB", float64(fileInfo.Size())/(1024*1024))
	}

	b.sendMessage(chatID, "📤 Sending video...")

	videoFile := tgbotapi.NewVideo(chatID, tgbotapi.FilePath(filePath))
	videoFile.Caption = fmt.Sprintf("🎬 %s\n\n💾 Size: %.1f MB", videoInfo.Title, float64(fileInfo.Size())/(1024*1024))
	videoFile.ParseMode = "HTML"

	_, err = b.api.Send(videoFile)
	if err != nil {
		return fmt.Errorf("failed to send video: %w", err)
	}

	b.sendMessage(chatID, "✅ Video sent successfully!")
	return nil
}

type VideoInfo struct {
	Title string
	ID    string
}

func (b *Bot) getVideoInfo(url string) (*VideoInfo, error) {
	args := []string{
		"--print", "title",
		"--print", "id",
		"--no-playlist",
		url,
	}

	if b.cookieFile != "" {
		args = append([]string{"--cookies", b.cookieFile}, args...)
	}

	cmd := exec.Command("yt-dlp", args...)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get video info: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) < 2 {
		return nil, fmt.Errorf("unexpected output format")
	}

	return &VideoInfo{
		Title: lines[0],
		ID:    lines[1],
	}, nil
}

func (b *Bot) sanitizeFileName(fileName string) string {
	reg := regexp.MustCompile(`[<>:"/\\|?*]`)
	fileName = reg.ReplaceAllString(fileName, "_")

	if len(fileName) > 100 {
		fileName = fileName[:100]
	}

	return fileName
}

func (b *Bot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"

	if _, err := b.api.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}
