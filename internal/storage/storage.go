package storage

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/user/go-colly-scraper/internal/models"
)

// Storage handles persistence of crawl results to JSON files
type Storage struct {
	outputPath   string
	analysisPath string
}

// NewStorage creates a new storage instance
func NewStorage(outputPath, analysisPath string) *Storage {
	return &Storage{
		outputPath:   outputPath,
		analysisPath: analysisPath,
	}
}

// SaveCrawlResult saves the internal crawl results in the new format to a JSON file
func (s *Storage) SaveCrawlResult(result *models.CrawlResult) error {
	if s.outputPath == "" {
		s.outputPath = "crawl_result.json"
	}

	// Build internal crawl output
	internalOutput := s.buildInternalCrawlOutput(result)

	data, err := json.MarshalIndent(internalOutput, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal crawl result: %v", err)
	}

	err = ioutil.WriteFile(s.outputPath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write crawl result file: %v", err)
	}

	log.Printf("Crawl results saved to %s\n", s.outputPath)
	return nil
}

// buildInternalCrawlOutput builds the internal crawl output structure
func (s *Storage) buildInternalCrawlOutput(result *models.CrawlResult) *models.InternalCrawlOutput {
	targetDomainLower := strings.ToLower(result.TargetDomain)
	pages := make([]models.PageInfo, 0)

	for _, urlData := range result.URLs {
		// Only include URLs that belong to the target domain
		if !isInternalURL(urlData.URL, targetDomainLower) {
			continue
		}

		// Extract path from URL
		u, err := url.Parse(urlData.URL)
		if err != nil {
			continue
		}
		path := u.Path
		if path == "" {
			path = "/"
		}

		pages = append(pages, models.PageInfo{
			URL:                urlData.URL,
			Path:               path,
			Depth:              urlData.Depth,
			StatusCode:         urlData.StatusCode,
			ContentType:        urlData.ContentType,
			InternalLinksCount: urlData.InternalLinksCount,
		})
	}

	// Format timestamps as RFC3339
	startedAt := result.StartTime.Format(time.RFC3339)
	finishedAt := result.EndTime.Format(time.RFC3339)
	if result.EndTime.IsZero() {
		finishedAt = time.Now().Format(time.RFC3339)
	}

	return &models.InternalCrawlOutput{
		Domain:     result.TargetDomain,
		StartedAt:  startedAt,
		FinishedAt: finishedAt,
		TotalPages: len(pages),
		Pages:      pages,
	}
}

// SaveExternalLinks saves external links to a JSON file
func (s *Storage) SaveExternalLinks(result *models.CrawlResult) error {
	// Determine external links file path
	outputDir := filepath.Dir(s.outputPath)
	if outputDir == "" || outputDir == "." {
		outputDir = "output"
	}
	externalLinksPath := filepath.Join(outputDir, "external_links.json")

	targetDomainLower := strings.ToLower(result.TargetDomain)
	externalLinks := make([]models.ExternalLinkEntry, 0)

	for _, urlData := range result.URLs {
		// Only include URLs that do NOT belong to the target domain
		if isInternalURL(urlData.URL, targetDomainLower) {
			continue
		}

		// Extract target domain from URL
		u, err := url.Parse(urlData.URL)
		if err != nil {
			continue
		}
		targetDomain := u.Host

		externalLinks = append(externalLinks, models.ExternalLinkEntry{
			ExternalURL:  urlData.URL,
			TargetDomain: targetDomain,
			SourcePage:   urlData.Source,
		})
	}

	output := models.ExternalLinksOutput{
		ExternalLinks: externalLinks,
	}

	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal external links: %v", err)
	}

	err = ioutil.WriteFile(externalLinksPath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write external links file: %v", err)
	}

	log.Printf("External links saved to %s\n", externalLinksPath)
	return nil
}

// SaveAnalysis saves the URL analysis to a JSON file
func (s *Storage) SaveAnalysis(analysis *models.URLAnalysis) error {
	if s.analysisPath == "" {
		s.analysisPath = "crawl_analysis.json"
	}

	data, err := json.MarshalIndent(analysis, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal analysis: %v", err)
	}

	err = ioutil.WriteFile(s.analysisPath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write analysis file: %v", err)
	}

	log.Printf("Analysis saved to %s\n", s.analysisPath)
	return nil
}

// GenerateAnalysis creates analysis data from crawl results
func GenerateAnalysis(result *models.CrawlResult) *models.URLAnalysis {
	analysis := &models.URLAnalysis{
		TargetDomain:    result.TargetDomain,
		TotalURLs:       result.TotalURLs,
		UniqueURLs:      result.UniqueURLs,
		URLsByType:      make(map[string]int),
		StatusCodeStats: make(map[string]int),
		TopLevelPaths:   make(map[string]int),
		ExternalLinks:   0,
		InternalLinks:   0,
		AnalysisTime:    result.EndTime,
	}

	// Parse target domain for comparison
	targetDomainLower := strings.ToLower(result.TargetDomain)

	for _, urlData := range result.URLs {
		// Count by type (document, image, etc.)
		urlType := extractURLType(urlData.URL)
		analysis.URLsByType[urlType]++

		// Count by status code
		statusStr := fmt.Sprintf("%d", urlData.StatusCode)
		if urlData.StatusCode == 0 {
			statusStr = "not_visited"
		}
		analysis.StatusCodeStats[statusStr]++

		// Count internal vs external
		if isInternalURL(urlData.URL, targetDomainLower) {
			analysis.InternalLinks++
		} else {
			analysis.ExternalLinks++
		}

		// Extract top-level paths
		path := extractTopLevelPath(urlData.URL)
		if path != "" {
			analysis.TopLevelPaths[path]++
		}
	}

	return analysis
}

// extractURLType determines the type of URL based on extension
func extractURLType(urlStr string) string {
	u, err := url.Parse(urlStr)
	if err != nil {
		return "unknown"
	}

	path := strings.ToLower(u.Path)

	// Check file extensions
	if strings.HasSuffix(path, ".pdf") {
		return "pdf"
	}
	if strings.HasSuffix(path, ".png") || strings.HasSuffix(path, ".jpg") ||
		strings.HasSuffix(path, ".jpeg") || strings.HasSuffix(path, ".gif") ||
		strings.HasSuffix(path, ".svg") || strings.HasSuffix(path, ".webp") {
		return "image"
	}
	if strings.HasSuffix(path, ".json") {
		return "json"
	}
	if strings.HasSuffix(path, ".xml") {
		return "xml"
	}
	if strings.HasSuffix(path, ".zip") || strings.HasSuffix(path, ".tar") ||
		strings.HasSuffix(path, ".gz") || strings.HasSuffix(path, ".rar") {
		return "archive"
	}
	if strings.HasSuffix(path, ".js") {
		return "javascript"
	}
	if strings.HasSuffix(path, ".css") {
		return "stylesheet"
	}
	if path == "" || path == "/" {
		return "html"
	}

	return "html"
}

// isInternalURL checks if URL belongs to the target domain
func isInternalURL(urlStr string, targetDomain string) bool {
	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	currentHost := strings.ToLower(u.Host)

	// Check exact match
	if currentHost == targetDomain {
		return true
	}

	// Check subdomain match
	if strings.HasSuffix(currentHost, "."+targetDomain) {
		return true
	}

	return false
}

// extractTopLevelPath extracts the top-level path from URL
func extractTopLevelPath(urlStr string) string {
	u, err := url.Parse(urlStr)
	if err != nil {
		return ""
	}

	path := strings.TrimPrefix(u.Path, "/")
	if path == "" {
		return "/"
	}

	// Get only the first segment
	parts := strings.Split(path, "/")
	if parts[0] == "" {
		return "/"
	}

	return "/" + parts[0]
}

// LoadCrawlResult loads a crawl result from a JSON file
func LoadCrawlResult(filePath string) (*models.CrawlResult, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %v", err)
	}

	var result models.CrawlResult
	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %v", err)
	}

	return &result, nil
}

// LoadAnalysis loads an analysis from a JSON file
func LoadAnalysis(filePath string) (*models.URLAnalysis, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %v", err)
	}

	var analysis models.URLAnalysis
	err = json.Unmarshal(data, &analysis)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %v", err)
	}

	return &analysis, nil
}

// SaveSimpleURLList saves a simple list of URLs (one per line) for easy analysis
func (s *Storage) SaveSimpleURLList(result *models.CrawlResult) error {
	outputDir := filepath.Dir(s.outputPath)
	if outputDir == "" || outputDir == "." {
		outputDir = "output"
	}
	outputPath := filepath.Join(outputDir, "crawl_result_urls.txt")

	var content strings.Builder
	for _, urlData := range result.URLs {
		content.WriteString(urlData.URL + "\n")
	}

	err := ioutil.WriteFile(outputPath, []byte(content.String()), 0644)
	if err != nil {
		return fmt.Errorf("failed to write URL list file: %v", err)
	}

	log.Printf("Simple URL list saved to %s\n", outputPath)
	return nil
}
