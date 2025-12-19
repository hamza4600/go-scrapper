package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

// Logger provides dual output (console + file) logging with progress tracking
type Logger struct {
	console        *log.Logger
	file           *log.Logger
	fileHandle     *os.File
	mu             sync.Mutex
	startTime      time.Time
	urlsFound      int
	urlsVisited    int
	errors         int
	lastUpdateTime time.Time
}

// NewLogger creates a new logger that writes to both console and file
func NewLogger(logFilePath string) (*Logger, error) {
	// Create or open log file
	f, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %v", err)
	}

	// Create multi-writer for both console and file
	multiWriter := io.MultiWriter(os.Stdout, f)

	logger := &Logger{
		console:        log.New(os.Stdout, "", log.Ltime),
		file:           log.New(multiWriter, "", log.Ltime),
		fileHandle:     f,
		startTime:      time.Now(),
		lastUpdateTime: time.Now(),
	}

	logger.Info("=== Crawling Session Started ===")
	logger.Info(fmt.Sprintf("Log file: %s", logFilePath))

	return logger, nil
}

// Info logs an info message
func (l *Logger) Info(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file.Println("[INFO]", msg)
}

// Debug logs a debug message
func (l *Logger) Debug(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file.Println("[DEBUG]", msg)
}

// Error logs an error message
func (l *Logger) Error(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errors++
	l.file.Println("[ERROR]", msg)
}

// URLFound logs when a URL is discovered
func (l *Logger) URLFound(url, source string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.urlsFound++
	l.file.Println("[URL FOUND]", url, "from:", source)
	l.printProgressIfNeeded()
}

// URLVisited logs when a URL is visited
func (l *Logger) URLVisited(url string, statusCode int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.urlsVisited++
	l.file.Printf("[URL VISITED] %s (HTTP %d)\n", url, statusCode)
	l.printProgressIfNeeded()
}

// Request logs a request
func (l *Logger) Request(url string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file.Println("[REQUEST]", url)
}

// Response logs a response
func (l *Logger) Response(url string, statusCode int, size int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file.Printf("[RESPONSE] %s (HTTP %d, %d bytes)\n", url, statusCode, size)
}

// Skipped logs when a URL or resource is skipped
func (l *Logger) Skipped(url, reason string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file.Printf("[SKIPPED] %s - Reason: %s\n", url, reason)
}

// printProgressIfNeeded prints progress update every 10 seconds
func (l *Logger) printProgressIfNeeded() {
	now := time.Now()
	if now.Sub(l.lastUpdateTime) >= 10*time.Second {
		elapsed := now.Sub(l.startTime)
		urlsPerSec := float64(l.urlsVisited) / elapsed.Seconds()
		progress := fmt.Sprintf("[PROGRESS] Elapsed: %v | URLs Found: %d | URLs Visited: %d | Errors: %d | Rate: %.2f URLs/sec",
			elapsed.Round(time.Second), l.urlsFound, l.urlsVisited, l.errors, urlsPerSec)
		fmt.Println(progress)
		l.file.Println(progress)
		l.lastUpdateTime = now
	}
}

// PrintSummary prints final crawling statistics
func (l *Logger) PrintSummary(totalRequests, uniqueURLs, errorCount, skippedCount int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	elapsed := time.Since(l.startTime)
	urlsPerSec := 0.0
	if elapsed.Seconds() > 0 {
		urlsPerSec = float64(uniqueURLs) / elapsed.Seconds()
	}

	summary := fmt.Sprintf(`
=== Crawling Session Summary ===
Total Requests Made: %d
Unique URLs Found: %d
Errors Encountered: %d
Skipped: %d
Total Duration: %v
Average Rate: %.2f URLs/second
Session ended: %s
`,
		totalRequests,
		uniqueURLs,
		errorCount,
		skippedCount,
		elapsed.Round(time.Second),
		urlsPerSec,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	l.file.Println(summary)
	fmt.Print(summary)
}

// Close closes the log file
func (l *Logger) Close() error {
	if l.fileHandle != nil {
		return l.fileHandle.Close()
	}
	return nil
}

// GetStats returns current statistics
func (l *Logger) GetStats() map[string]int {
	l.mu.Lock()
	defer l.mu.Unlock()

	return map[string]int{
		"urls_found":   l.urlsFound,
		"urls_visited": l.urlsVisited,
		"errors":       l.errors,
	}
}
