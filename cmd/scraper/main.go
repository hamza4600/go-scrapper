package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/user/go-colly-scraper/internal/models"
	"github.com/user/go-colly-scraper/internal/scraper"
	"github.com/user/go-colly-scraper/internal/storage"
)

func main() {
	// Define command-line flags
	targetURL := flag.String("url", "", "Target URL to scrape (required)")
	maxRequestsPerSecond := flag.Int("rate", 5, "Maximum requests per second (default: 5)")
	timeout := flag.Duration("timeout", 10*time.Second, "Request timeout (default: 10s)")
	outputFile := flag.String("output", "crawl_results.json", "Output file for crawl results (default: crawl_results.json)")
	analysisFile := flag.String("analysis", "crawl_analysis.json", "Output file for analysis (default: crawl_analysis.json)")
	respectRobots := flag.Bool("respect-robots", true, "Respect robots.txt (default: true)")
	followRedirects := flag.Bool("follow-redirects", true, "Follow HTTP redirects (default: true)")
	verbose := flag.Bool("verbose", false, "Enable verbose logging")
	maxBodySize := flag.Int("max-body", 10485760, "Max body size in bytes (default: 10MB)")

	flag.Parse()

	// Validate required arguments
	if *targetURL == "" {
		fmt.Println("Usage of go-colly-scraper:")
		fmt.Println()
		flag.PrintDefaults()
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println("  go-colly-scraper -url https://example.com -rate 5 -output results.json -analysis analysis.json")
		os.Exit(1)
	}

	// Setup logging
	if !*verbose {
		log.SetOutput(os.Stderr)
		log.SetFlags(log.Ltime)
	}

	log.Println("=== Go Colly Web Scraper ===")
	log.Printf("Target URL: %s\n", *targetURL)
	log.Printf("Max Requests/Second: %d\n", *maxRequestsPerSecond)
	log.Printf("Timeout: %v\n", *timeout)
	log.Printf("Output File: %s\n", *outputFile)
	log.Printf("Analysis File: %s\n", *analysisFile)
	log.Println()

	// Create scraper configuration
	config := &models.CrawlConfig{
		TargetURL:            *targetURL,
		MaxRequestsPerSecond: *maxRequestsPerSecond,
		Timeout:              *timeout,
		UserAgent:            "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		RespectRobotsTxt:     *respectRobots,
		FollowRedirects:      *followRedirects,
		MaxBodySize:          *maxBodySize,
		OutputFile:           *outputFile,
		AnalysisFile:         *analysisFile,
	}

	// Create scraper instance
	scr, err := scraper.NewScraper(config)
	if err != nil {
		log.Fatalf("Failed to create scraper: %v\n", err)
	}

	// Setup callbacks
	scraper.SetupCallbacks(scr)

	// Start crawling
	startTime := time.Now()
	err = scr.Start()
	if err != nil {
		log.Fatalf("Crawling failed: %v\n", err)
	}

	crawlDuration := time.Since(startTime)

	// Get results
	result := scr.GetCrawlResult()

	// Print summary
	fmt.Println()
	fmt.Println("=== Crawl Summary ===")
	fmt.Printf("Total Requests Made: %d\n", result.TotalURLs)
	fmt.Printf("Unique URLs Found: %d\n", result.UniqueURLs)
	fmt.Printf("Errors Encountered: %d\n", result.ErrorCount)
	fmt.Printf("Skipped: %d\n", result.SkippedCount)
	fmt.Printf("Duration: %v\n", crawlDuration)
	fmt.Printf("Requests/Second: %.2f\n", float64(result.UniqueURLs)/crawlDuration.Seconds())
	fmt.Println()

	// Save crawl results
	st := storage.NewStorage(*outputFile, *analysisFile)

	err = st.SaveCrawlResult(result)
	if err != nil {
		log.Fatalf("Failed to save crawl results: %v\n", err)
	}

	// Generate and save analysis
	analysis := storage.GenerateAnalysis(result)
	err = st.SaveAnalysis(analysis)
	if err != nil {
		log.Fatalf("Failed to save analysis: %v\n", err)
	}

	// Save simple URL list
	err = st.SaveSimpleURLList(result)
	if err != nil {
		log.Fatalf("Failed to save URL list: %v\n", err)
	}

	// Print analysis summary
	fmt.Println("=== Analysis Summary ===")
	fmt.Printf("Internal Links: %d\n", analysis.InternalLinks)
	fmt.Printf("External Links: %d\n", analysis.ExternalLinks)
	fmt.Println()
	fmt.Println("URLs by Type:")
	for urlType, count := range analysis.URLsByType {
		fmt.Printf("  %s: %d\n", urlType, count)
	}
	fmt.Println()
	fmt.Println("Status Codes:")
	for status, count := range analysis.StatusCodeStats {
		fmt.Printf("  %s: %d\n", status, count)
	}
	fmt.Println()
	fmt.Println("Top-Level Paths:")
	for path, count := range analysis.TopLevelPaths {
		fmt.Printf("  %s: %d\n", path, count)
	}
	fmt.Println()

	fmt.Println("✓ Scraping completed successfully!")
	fmt.Printf("Results saved to: %s\n", *outputFile)
	fmt.Printf("Analysis saved to: %s\n", *analysisFile)
}
