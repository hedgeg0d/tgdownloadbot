package main

import (
	"testing"
)

func TestIsYouTubeURL(t *testing.T) {
	bot := &Bot{}

	tests := []struct {
		name     string
		url      string
		expected bool
	}{
		{
			name:     "Valid YouTube URL with www",
			url:      "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			expected: true,
		},
		{
			name:     "Valid YouTube URL without www",
			url:      "https://youtube.com/watch?v=dQw4w9WgXcQ",
			expected: true,
		},
		{
			name:     "Valid YouTube short URL",
			url:      "https://youtu.be/dQw4w9WgXcQ",
			expected: true,
		},
		{
			name:     "Valid mobile YouTube URL",
			url:      "https://m.youtube.com/watch?v=dQw4w9WgXcQ",
			expected: true,
		},
		{
			name:     "Valid HTTP YouTube URL",
			url:      "http://www.youtube.com/watch?v=dQw4w9WgXcQ",
			expected: true,
		},
		{
			name:     "Invalid URL - not YouTube",
			url:      "https://www.google.com",
			expected: false,
		},
		{
			name:     "Invalid URL - empty string",
			url:      "",
			expected: false,
		},
		{
			name:     "Invalid URL - random text",
			url:      "just some random text",
			expected: false,
		},
		{
			name:     "Invalid URL - YouTube domain but wrong format",
			url:      "https://www.youtube.com/",
			expected: false,
		},
		{
			name:     "Invalid URL - malformed",
			url:      "youtube.com/watch?v=dQw4w9WgXcQ",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := bot.isYouTubeURL(tt.url)
			if result != tt.expected {
				t.Errorf("isYouTubeURL(%q) = %v, expected %v", tt.url, result, tt.expected)
			}
		})
	}
}

func TestSanitizeFileName(t *testing.T) {
	bot := &Bot{}

	tests := []struct {
		name     string
		fileName string
		expected string
	}{
		{
			name:     "Normal filename",
			fileName: "Normal Video Title",
			expected: "Normal Video Title",
		},
		{
			name:     "Filename with invalid characters",
			fileName: "Video<>:\"/\\|?*Title",
			expected: "Video_________Title",
		},
		{
			name:     "Very long filename",
			fileName: "This is a very long video title that exceeds the maximum allowed length for a filename and should be truncated to fit within limits",
			expected: "This is a very long video title that exceeds the maximum allowed length for a filename and should be",
		},
		{
			name:     "Filename with multiple invalid chars",
			fileName: "My<Video>Title:With/Many\\Invalid|Chars?And*More",
			expected: "My_Video_Title_With_Many_Invalid_Chars_And_More",
		},
		{
			name:     "Empty filename",
			fileName: "",
			expected: "",
		},
		{
			name:     "Only invalid characters",
			fileName: "<>:\"/\\|?*",
			expected: "_________",
		},
		{
			name:     "Russian characters",
			fileName: "Русское название видео",
			expected: "Русское название видео",
		},
		{
			name:     "Mixed languages with invalid chars",
			fileName: "Русское|English<Mix>",
			expected: "Русское_English_Mix_",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := bot.sanitizeFileName(tt.fileName)
			if result != tt.expected {
				t.Errorf("sanitizeFileName(%q) = %q, expected %q", tt.fileName, result, tt.expected)
			}
		})
	}
}

func TestSanitizeFileNameLength(t *testing.T) {
	bot := &Bot{}

	longName := "a"
	for i := 0; i < 150; i++ {
		longName += "a"
	}

	result := bot.sanitizeFileName(longName)
	if len(result) > 100 {
		t.Errorf("sanitizeFileName should limit filename length to 100 characters, got %d", len(result))
	}
}

func TestCheckYtDlp(t *testing.T) {
	bot := &Bot{}

	result := bot.checkYtDlp()
	if !result {
		t.Skip("yt-dlp not available in test environment, skipping")
	}

	if !result {
		t.Error("checkYtDlp() should return true when yt-dlp is available")
	}
}

func BenchmarkIsYouTubeURL(b *testing.B) {
	bot := &Bot{}
	url := "https://www.youtube.com/watch?v=dQw4w9WgXcQ"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bot.isYouTubeURL(url)
	}
}

func BenchmarkSanitizeFileName(b *testing.B) {
	bot := &Bot{}
	fileName := "Video<>:\"/\\|?*Title With Many Invalid Characters"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bot.sanitizeFileName(fileName)
	}
}
