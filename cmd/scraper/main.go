package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/user/go-colly-scraper/internal/logger"
	"github.com/user/go-colly-scraper/internal/models"
	"github.com/user/go-colly-scraper/internal/scraper"
	"github.com/user/go-colly-scraper/internal/storage"
)

func main() {
	// Define command-line flags
	targetURL := flag.String("url", "", "Target URL to scrape (required)")
	maxRequestsPerSecond := flag.Int("rate", 500, "Maximum requests per second (default: 500)")
	timeout := flag.Duration("timeout", 10*time.Second, "Request timeout (default: 10s)")
	outputFile := flag.String("output", "output/crawl_result.json", "Output file for crawl results (default: output/crawl_result.json)")
	analysisFile := flag.String("analysis", "output/crawl_analysis.json", "Output file for analysis (default: output/crawl_analysis.json)")
	logFile := flag.String("log", "output/crawl.log", "Log file for detailed crawling logs (default: output/crawl.log)")
	respectRobots := flag.Bool("respect-robots", true, "Respect robots.txt (default: true)")
	maxBodySize := flag.Int("max-body", 10485760, "Max body size in bytes (default: 10MB)")

	flag.Parse()

	// Validate required arguments
	if *targetURL == "" {
		fmt.Println("Usage of go-colly-scraper:")
		fmt.Println()
		flag.PrintDefaults()
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println("  go-colly-scraper -url https://example.com -rate 5 -output output/crawl_result.json -analysis output/crawl_analysis.json -log output/crawl.log")
		os.Exit(1)
	}

	// Create output directory if it doesn't exist
	outputDir := filepath.Dir(*outputFile)
	if outputDir == "" || outputDir == "." {
		outputDir = "output"
		// Preserve the filename if user specified one, otherwise use default
		filename := filepath.Base(*outputFile)
		if filename == *outputFile || filename == "." {
			// User didn't specify a filename, use default
			*outputFile = filepath.Join(outputDir, "crawl_result.json")
		} else {
			// User specified a filename, preserve it but put in output dir
			*outputFile = filepath.Join(outputDir, filename)
		}
		if *analysisFile == "output/crawl_analysis.json" {
			*analysisFile = filepath.Join(outputDir, "crawl_analysis.json")
		}
		if *logFile == "output/crawl.log" {
			*logFile = filepath.Join(outputDir, "crawl.log")
		}
	}
	os.MkdirAll(outputDir, 0755)

	// Initialize logger for file output
	appLogger, err := logger.NewLogger(*logFile)
	if err != nil {
		log.Fatalf("Failed to create logger: %v\n", err)
	}
	defer appLogger.Close()

	// Print header
	headerMsg := "=== Go Colly Web Scraper ==="
	fmt.Println(headerMsg)
	appLogger.Info(headerMsg)

	// Print configuration
	fmt.Printf("\nConfiguration:\n")
	fmt.Printf("  Target URL: %s\n", *targetURL)
	fmt.Printf("  Max Requests/Second: %d\n", *maxRequestsPerSecond)
	fmt.Printf("  Timeout: %v\n", *timeout)
	fmt.Printf("  Output File: %s\n", *outputFile)
	fmt.Printf("  Analysis File: %s\n", *analysisFile)
	fmt.Printf("  Log File: %s\n", *logFile)
	fmt.Printf("  Respect robots.txt: %v\n", *respectRobots)
	fmt.Println()

	appLogger.Info(fmt.Sprintf("Target URL: %s", *targetURL))
	appLogger.Info(fmt.Sprintf("Max Requests/Second: %d", *maxRequestsPerSecond))
	appLogger.Info(fmt.Sprintf("Timeout: %v", *timeout))

	// Create scraper configuration
	config := &models.CrawlConfig{
		TargetURL:            *targetURL,
		MaxRequestsPerSecond: *maxRequestsPerSecond,
		Timeout:              *timeout,
		UserAgent:            "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		RespectRobotsTxt:     *respectRobots,
		FollowRedirects:      true,
		MaxBodySize:          *maxBodySize,
		OutputFile:           *outputFile,
		AnalysisFile:         *analysisFile,
	}

	// Create scraper instance with logger
	scr, err := scraper.NewScraperWithLogger(config, appLogger)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to create scraper: %v", err)
		log.Println(errMsg)
		appLogger.Error(errMsg)
		os.Exit(1)
	}

	// Load visited URLs state (optional) - store in output directory
	visitedFile := filepath.Join(outputDir, "crawl_result_visited.json")
	if um := scr.GetURLManager(); um != nil {
		if err := um.LoadFromFile(visitedFile); err != nil {
			if !os.IsNotExist(err) {
				appLogger.Error(fmt.Sprintf("Failed to load visited URLs: %v", err))
			}
		} else {
			appLogger.Info("Loaded visited URLs from " + visitedFile)
		}

		// Ensure we save visited state at exit
		defer func() {
			if err := um.SaveToFile(visitedFile); err != nil {
				appLogger.Error(fmt.Sprintf("Failed to save visited URLs: %v", err))
			} else {
				appLogger.Info("Saved visited URLs to " + visitedFile)
			}
		}()
	}

	// Setup callbacks
	scraper.SetupCallbacks(scr)

	// Start crawling
	fmt.Println("Starting crawl... (detailed logs are being written to " + *logFile + ")")
	fmt.Println()

	startTime := time.Now()
	err = scr.Start()
	if err != nil {
		errMsg := fmt.Sprintf("Crawling failed: %v", err)
		log.Println(errMsg)
		appLogger.Error(errMsg)
		os.Exit(1)
	}

	crawlDuration := time.Since(startTime)

	// Get results
	result := scr.GetCrawlResult()

	// Print summary to console
	fmt.Println()
	fmt.Println("=== Crawl Summary ===")
	fmt.Printf("Total Requests Made: %d\n", result.TotalURLs)
	fmt.Printf("Unique URLs Found: %d\n", result.UniqueURLs)
	fmt.Printf("Errors Encountered: %d\n", result.ErrorCount)
	fmt.Printf("Skipped: %d\n", result.SkippedCount)
	fmt.Printf("Duration: %v\n", crawlDuration)
	if crawlDuration.Seconds() > 0 {
		fmt.Printf("Requests/Second: %.2f\n", float64(result.UniqueURLs)/crawlDuration.Seconds())
	}
	fmt.Println()

	// Save crawl results to JSON
	fmt.Println("Saving results...")
	st := storage.NewStorage(*outputFile, *analysisFile)

	// Save internal crawl result in new format
	err = st.SaveCrawlResult(result)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to save crawl results: %v", err)
		log.Println(errMsg)
		appLogger.Error(errMsg)
		os.Exit(1)
	}

	// Save external links
	err = st.SaveExternalLinks(result)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to save external links: %v", err)
		log.Println(errMsg)
		appLogger.Error(errMsg)
		os.Exit(1)
	}

	// Generate and save analysis
	analysis := storage.GenerateAnalysis(result)
	err = st.SaveAnalysis(analysis)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to save analysis: %v", err)
		log.Println(errMsg)
		appLogger.Error(errMsg)
		os.Exit(1)
	}

	// Save simple URL list
	err = st.SaveSimpleURLList(result)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to save URL list: %v", err)
		log.Println(errMsg)
		appLogger.Error(errMsg)
		os.Exit(1)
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
	fmt.Println("HTTP Status Codes:")
	for status, count := range analysis.StatusCodeStats {
		fmt.Printf("  %s: %d\n", status, count)
	}
	fmt.Println()
	fmt.Println("Top-Level Paths:")
	for path, count := range analysis.TopLevelPaths {
		fmt.Printf("  %s: %d\n", path, count)
	}
	fmt.Println()

	fmt.Println("Scraping completed successfully!")
	fmt.Printf("Internal crawl results saved to: %s\n", *outputFile)
	fmt.Printf("External links saved to: %s\n", filepath.Join(outputDir, "external_links.json"))
	fmt.Printf("Analysis saved to: %s\n", *analysisFile)
	fmt.Printf("Detailed logs saved to: %s\n", *logFile)
	fmt.Println()
	fmt.Println("You can now analyze the collected URLs in the JSON files!")
}
