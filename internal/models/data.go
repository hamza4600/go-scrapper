package models

import "time"

// URLData represents a single URL with metadata
type URLData struct {
	URL                string    `json:"url"`
	Title              string    `json:"title,omitempty"`
	StatusCode         int       `json:"status_code,omitempty"`
	DiscoveredAt       time.Time `json:"discovered_at"`
	Source             string    `json:"source,omitempty"` // Parent URL where this link was found
	Depth              int       `json:"depth,omitempty"`  // Depth from start URL (0 = start URL)
	ContentType        string    `json:"content_type,omitempty"`
	InternalLinksCount int       `json:"internal_links_count,omitempty"`
}

// CrawlResult contains all collected URLs from a crawl session
type CrawlResult struct {
	TargetDomain string    `json:"target_domain"`
	StartURL     string    `json:"start_url"`
	TotalURLs    int       `json:"total_urls"`
	UniqueURLs   int       `json:"unique_urls"`
	URLs         []URLData `json:"urls"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
	Duration     string    `json:"duration"`
	ErrorCount   int       `json:"error_count,omitempty"`
	SkippedCount int       `json:"skipped_count,omitempty"`
}

// URLAnalysis provides statistical insights about collected URLs
type URLAnalysis struct {
	TargetDomain    string         `json:"target_domain"`
	TotalURLs       int            `json:"total_urls"`
	UniqueURLs      int            `json:"unique_urls"`
	URLsByType      map[string]int `json:"urls_by_type"`
	StatusCodeStats map[string]int `json:"status_code_stats"`
	TopLevelPaths   map[string]int `json:"top_level_paths"`
	ExternalLinks   int            `json:"external_links"`
	InternalLinks   int            `json:"internal_links"`
	AnalysisTime    time.Time      `json:"analysis_time"`
}

// CrawlConfig holds configuration for the scraper
type CrawlConfig struct {
	TargetURL            string
	AllowedDomains       []string
	MaxDepth             int
	MaxRequestsPerSecond int
	Timeout              time.Duration
	UserAgent            string
	RespectRobotsTxt     bool
	FollowRedirects      bool
	MaxBodySize          int
	OutputFile           string
	AnalysisFile         string
}

// PageInfo represents a single internal page in the crawl result
type PageInfo struct {
	URL                string `json:"url"`
	Path               string `json:"path"`
	Depth              int    `json:"depth"`
	StatusCode         int    `json:"status_code"`
	ContentType        string `json:"content_type"`
	InternalLinksCount int    `json:"internal_links_count"`
}

// InternalCrawlOutput represents the structured output for internal pages
type InternalCrawlOutput struct {
	Domain     string     `json:"domain"`
	StartedAt  string     `json:"started_at"`
	FinishedAt string     `json:"finished_at"`
	TotalPages int        `json:"total_pages"`
	Pages      []PageInfo `json:"pages"`
}

// ExternalLinkEntry represents an external link found during crawling
type ExternalLinkEntry struct {
	ExternalURL  string `json:"external_url"`
	TargetDomain string `json:"target_domain"`
	SourcePage   string `json:"source_page"`
}

// ExternalLinksOutput represents all external links found
type ExternalLinksOutput struct {
	ExternalLinks []ExternalLinkEntry `json:"external_links"`
}
