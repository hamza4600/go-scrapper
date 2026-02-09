package scraper

import (
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/user/go-colly-scraper/internal/logger"
	"github.com/user/go-colly-scraper/internal/models"
	"github.com/user/go-colly-scraper/pkg/urlmanager"
)

// Scraper manages the web scraping process
type Scraper struct {
	collector          *colly.Collector
	urlManager         *urlmanager.URLManager
	config             *models.CrawlConfig
	crawlResult        *models.CrawlResult
	logger             *logger.Logger
	errorCount         int
	skippedCount       int
	startTime          time.Time
	depthByURL         map[string]int
	depthMu            sync.RWMutex
	internalLinksCount map[string]int
	linksCountMu       sync.RWMutex
}

// NewScraperWithLogger creates a new scraper instance with logger
func NewScraperWithLogger(config *models.CrawlConfig, log *logger.Logger) (*Scraper, error) {
	if config.TargetURL == "" {
		return nil, fmt.Errorf("target URL is required")
	}

	// Parse target URL to get domain
	targetParsed, err := url.Parse(config.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid target URL: %v", err)
	}

	domain := targetParsed.Host

	// Create collector with async mode enabled for robustness and scalability
	collector := colly.NewCollector(
		colly.AllowedDomains(domain),
		colly.UserAgent(config.UserAgent),
	)

	// Enable async mode to prevent stack overflow on recursive crawls
	collector.Async = true

	// Configure request rates
	if config.MaxRequestsPerSecond > 0 {
		collector.Limit(&colly.LimitRule{
			DomainGlob:  "*",
			Parallelism: 10,
			Delay:       time.Second / time.Duration(config.MaxRequestsPerSecond),
			RandomDelay: 100 * time.Millisecond,
		})
	}

	// Set timeout
	if config.Timeout > 0 {
		collector.SetRequestTimeout(config.Timeout)
	} else {
		collector.SetRequestTimeout(10 * time.Second)
	}

	// Configure body size limit
	if config.MaxBodySize > 0 {
		collector.MaxBodySize = config.MaxBodySize
	} else {
		collector.MaxBodySize = 10 * 1024 * 1024 // 10MB default
	}

	// Robot.txt handling
	if !config.RespectRobotsTxt {
		collector.IgnoreRobotsTxt = true
	}

	// Parse HTML responses as UTF-8
	collector.DetectCharset = true

	scraper := &Scraper{
		collector:          collector,
		urlManager:         urlmanager.NewURLManager(config.TargetURL),
		config:             config,
		logger:             log,
		errorCount:         0,
		skippedCount:       0,
		startTime:          time.Now(),
		depthByURL:         make(map[string]int),
		internalLinksCount: make(map[string]int),
		crawlResult: &models.CrawlResult{
			TargetDomain: domain,
			StartURL:     config.TargetURL,
			URLs:         make([]models.URLData, 0),
			StartTime:    time.Now(),
		},
	}

	log.Info(fmt.Sprintf("Scraper initialized for domain: %s", domain))
	log.Info(fmt.Sprintf("Target URL: %s", config.TargetURL))
	log.Info(fmt.Sprintf("Max Requests/Second: %d", config.MaxRequestsPerSecond))
	log.Info(fmt.Sprintf("Request Timeout: %v", config.Timeout))

	return scraper, nil
}

// NewScraper creates a new scraper instance without logger (for backward compatibility)
func NewScraper(config *models.CrawlConfig) (*Scraper, error) {
	if config.TargetURL == "" {
		return nil, fmt.Errorf("target URL is required")
	}

	// Parse target URL to get domain
	targetParsed, err := url.Parse(config.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid target URL: %v", err)
	}

	domain := targetParsed.Host

	// Create collector with async mode enabled for robustness and scalability
	collector := colly.NewCollector(
		colly.AllowedDomains(domain),
		colly.UserAgent(config.UserAgent),
	)

	// Enable async mode to prevent stack overflow on recursive crawls
	collector.Async = true

	// Configure request rates
	if config.MaxRequestsPerSecond > 0 {
		collector.Limit(&colly.LimitRule{
			DomainGlob:  "*",
			Parallelism: 10,
			Delay:       time.Second / time.Duration(config.MaxRequestsPerSecond),
			RandomDelay: 100 * time.Millisecond,
		})
	}

	// Set timeout
	if config.Timeout > 0 {
		collector.SetRequestTimeout(config.Timeout)
	} else {
		collector.SetRequestTimeout(10 * time.Second)
	}

	// Configure body size limit
	if config.MaxBodySize > 0 {
		collector.MaxBodySize = config.MaxBodySize
	} else {
		collector.MaxBodySize = 10 * 1024 * 1024 // 10MB default
	}

	// Robot.txt handling
	if !config.RespectRobotsTxt {
		collector.IgnoreRobotsTxt = true
	}

	// Parse HTML responses as UTF-8
	collector.DetectCharset = true

	scraper := &Scraper{
		collector:          collector,
		urlManager:         urlmanager.NewURLManager(config.TargetURL),
		config:             config,
		logger:             nil,
		errorCount:         0,
		skippedCount:       0,
		startTime:          time.Now(),
		depthByURL:         make(map[string]int),
		internalLinksCount: make(map[string]int),
		crawlResult: &models.CrawlResult{
			TargetDomain: domain,
			StartURL:     config.TargetURL,
			URLs:         make([]models.URLData, 0),
			StartTime:    time.Now(),
		},
	}

	return scraper, nil
}

// GetCollector returns the underlying Colly collector for callback setup
func (s *Scraper) GetCollector() *colly.Collector {
	return s.collector
}

// GetURLManager returns the URL manager for access to visited URLs
func (s *Scraper) GetURLManager() *urlmanager.URLManager {
	return s.urlManager
}

// GetLogger returns the logger
func (s *Scraper) GetLogger() *logger.Logger {
	return s.logger
}

// GetCrawlResult returns the current crawl result
func (s *Scraper) GetCrawlResult() *models.CrawlResult {
	return s.crawlResult
}

// IncrementErrorCount increments the error counter
func (s *Scraper) IncrementErrorCount() {
	s.errorCount++
}

// IncrementSkippedCount increments the skipped counter
func (s *Scraper) IncrementSkippedCount() {
	s.skippedCount++
}

// AddURL adds a URL to the crawl result if not already visited
func (s *Scraper) AddURL(urlData models.URLData) bool {
	if s.urlManager.AddURL(urlData.URL) {
		// Compute depth: if source is empty or same as URL, depth is 0
		// Otherwise, depth is source depth + 1
		depth := 0
		if urlData.Source != "" && urlData.Source != urlData.URL {
			s.depthMu.RLock()
			sourceDepth, exists := s.depthByURL[urlData.Source]
			s.depthMu.RUnlock()
			if exists {
				depth = sourceDepth + 1
			}
		}

		urlData.Depth = depth

		// Store depth for this URL
		s.depthMu.Lock()
		s.depthByURL[urlData.URL] = depth
		s.depthMu.Unlock()

		s.crawlResult.URLs = append(s.crawlResult.URLs, urlData)
		s.crawlResult.TotalURLs++
		if s.logger != nil {
			s.logger.URLFound(urlData.URL, urlData.Source)
		}
		return true
	}
	return false
}

// GetErrorCount returns the total error count
func (s *Scraper) GetErrorCount() int {
	return s.errorCount
}

// GetSkippedCount returns the total skipped count
func (s *Scraper) GetSkippedCount() int {
	return s.skippedCount
}

// IncrementInternalLinksCount increments the internal links count for a page
func (s *Scraper) IncrementInternalLinksCount(pageURL string) {
	s.linksCountMu.Lock()
	defer s.linksCountMu.Unlock()
	s.internalLinksCount[pageURL]++
}

// GetInternalLinksCount returns the internal links count for a page
func (s *Scraper) GetInternalLinksCount(pageURL string) int {
	s.linksCountMu.RLock()
	defer s.linksCountMu.RUnlock()
	return s.internalLinksCount[pageURL]
}

// Start begins the crawling process
func (s *Scraper) Start() error {
	msg := fmt.Sprintf("Starting crawl of %s in async mode...", s.config.TargetURL)
	log.Println(msg)
	if s.logger != nil {
		s.logger.Info(msg)
	}

	// Add the start URL to the result with depth 0
	s.AddURL(models.URLData{
		URL:          s.config.TargetURL,
		Source:       s.config.TargetURL,
		DiscoveredAt: time.Now(),
		Depth:        0,
	})

	// Store depth 0 for start URL
	s.depthMu.Lock()
	s.depthByURL[s.config.TargetURL] = 0
	s.depthMu.Unlock()

	// Visit the target URL
	if err := s.collector.Visit(s.config.TargetURL); err != nil {
		errMsg := fmt.Sprintf("Failed to visit URL: %v", err)
		if s.logger != nil {
			s.logger.Error(errMsg)
		}
		return fmt.Errorf("failed to visit URL: %v", err)
	}

	// Wait for all async requests to complete
	s.collector.Wait()

	s.crawlResult.EndTime = time.Now()
	s.crawlResult.Duration = s.crawlResult.EndTime.Sub(s.crawlResult.StartTime).String()
	s.crawlResult.UniqueURLs = len(s.crawlResult.URLs)
	s.crawlResult.ErrorCount = s.errorCount
	s.crawlResult.SkippedCount = s.skippedCount

	msg = fmt.Sprintf("Crawl completed. Total requests: %d, Unique URLs: %d, Errors: %d, Skipped: %d",
		s.crawlResult.TotalURLs, s.crawlResult.UniqueURLs, s.errorCount, s.skippedCount)
	log.Println(msg)
	if s.logger != nil {
		s.logger.Info(msg)
		s.logger.PrintSummary(s.crawlResult.TotalURLs, s.crawlResult.UniqueURLs, s.errorCount, s.skippedCount)
	}

	return nil
}

// GetAbsoluteURL converts a relative URL to an absolute URL
func GetAbsoluteURL(e *colly.HTMLElement, href string) string {
	absoluteURL := e.Request.AbsoluteURL(href)
	return absoluteURL
}

// IsValidURL checks if a URL is valid for crawling
func IsValidURL(urlStr string) bool {
	if urlStr == "" {
		return false
	}

	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	// Skip anchors and javascript
	if u.Scheme == "javascript" || u.Scheme == "mailto" || u.Scheme == "tel" {
		return false
	}

	// Only allow http and https
	if u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	return true
}
