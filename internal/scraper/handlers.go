package scraper

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/user/go-colly-scraper/internal/models"
)

// SetupCallbacks configures all Colly callbacks for the scraper
func SetupCallbacks(scraper *Scraper) {
	collector := scraper.GetCollector()
	urlManager := scraper.GetURLManager()
	logger := scraper.GetLogger()

	// OnRequest callback - before request is sent
	collector.OnRequest(func(r *colly.Request) {
		msg := fmt.Sprintf("[REQUEST] %s", r.URL)
		log.Println(msg)
		if logger != nil {
			logger.Request(r.URL.String())
		}

		r.Headers.Set("Accept-Language", "en-US,en;q=0.9")
		r.Headers.Set("Accept-Encoding", "gzip, deflate")
		r.Headers.Set("Cache-Control", "no-cache")
		r.Headers.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	})

	// OnError callback - handle errors gracefully
	collector.OnError(func(_ *colly.Response, err error) {
		errMsg := fmt.Sprintf("[ERROR] %v", err)
		log.Println(errMsg)
		if logger != nil {
			logger.Error(err.Error())
		}
		scraper.IncrementErrorCount()
	})

	// OnHTML callback - extract URLs from HTML
	collector.OnHTML("a[href]", func(e *colly.HTMLElement) {
		link := e.Attr("href")

		// Skip empty links
		if link == "" {
			return
		}

		// Skip anchor links
		if strings.HasPrefix(link, "#") {
			if logger != nil {
				logger.Skipped(link, "anchor link")
			}
			scraper.IncrementSkippedCount()
			return
		}

		// Convert relative URLs to absolute
		absoluteURL := GetAbsoluteURL(e, link)

		// Validate URL
		if !IsValidURL(absoluteURL) {
			if logger != nil {
				logger.Skipped(absoluteURL, "invalid URL format")
			}
			scraper.IncrementSkippedCount()
			return
		}

		// Check if it's internal URL
		isInternal := urlManager.IsInternalURL(absoluteURL)

		// Increment internal links count for the current page if this is an internal link
		if isInternal {
			scraper.IncrementInternalLinksCount(e.Request.URL.String())
		}

		// Attempt to add URL to collection
		if scraper.AddURL(models.URLData{
			URL:          absoluteURL,
			Title:        e.Text,
			StatusCode:   0, // Will be set on actual visit
			DiscoveredAt: time.Now(),
			Source:       e.Request.URL.String(),
		}) {
			msg := fmt.Sprintf("[FOUND URL] %s (internal: %v)", absoluteURL, isInternal)
			log.Println(msg)

			// Queue for visiting in async mode only if internal
			if isInternal {
				err := e.Request.Visit(absoluteURL)
				if err != nil {
					if err.Error() != "URL already visited" {
						msg := fmt.Sprintf("[VISIT ERROR] %s - %v", absoluteURL, err)
						log.Println(msg)
						if logger != nil {
							logger.Error(msg)
						}
						scraper.IncrementErrorCount()
					}
				}
			} else {
				msg := fmt.Sprintf("[EXTERNAL URL] %s (not following)", absoluteURL)
				log.Println(msg)
			}
		} else {
			// URL was already visited
			if logger != nil {
				logger.Skipped(absoluteURL, "already visited")
			}
		}
	})

	// OnResponse callback - after full response is received
	collector.OnResponse(func(r *colly.Response) {
		msg := fmt.Sprintf("[RESPONSE] %s (HTTP %d, %d bytes)", r.Request.URL, r.StatusCode, len(r.Body))
		log.Println(msg)
		if logger != nil {
			logger.Response(r.Request.URL.String(), r.StatusCode, len(r.Body))
			logger.URLVisited(r.Request.URL.String(), r.StatusCode)
		}

		// Update status code and content type for the visited URL
		contentType := r.Headers.Get("Content-Type")
		// Normalize content type (remove charset if present)
		if idx := strings.Index(contentType, ";"); idx != -1 {
			contentType = strings.TrimSpace(contentType[:idx])
		}

		for i, urlData := range scraper.GetCrawlResult().URLs {
			if urlData.URL == r.Request.URL.String() {
				scraper.GetCrawlResult().URLs[i].StatusCode = r.StatusCode
				scraper.GetCrawlResult().URLs[i].ContentType = contentType
				break
			}
		}
	})

	// OnScraped callback - final cleanup after response processing
	collector.OnScraped(func(r *colly.Response) {
		msg := fmt.Sprintf("[SCRAPED] %s", r.Request.URL)
		if logger != nil {
			logger.Debug(msg)
		}

		// Set internal links count for this page
		pageURL := r.Request.URL.String()
		internalLinksCount := scraper.GetInternalLinksCount(pageURL)

		// Update internal links count for the visited URL
		for i, urlData := range scraper.GetCrawlResult().URLs {
			if urlData.URL == pageURL {
				scraper.GetCrawlResult().URLs[i].InternalLinksCount = internalLinksCount
				break
			}
		}
	})
}

// ExtractTitle extracts the page title from HTML element
func ExtractTitle(e *colly.HTMLElement) string {
	title := e.ChildText("title")
	if title == "" {
		title = e.ChildAttr("og:title", "content")
	}
	return strings.TrimSpace(title)
}

// GetPageMetadata extracts metadata from the response
func GetPageMetadata(r *colly.Response) map[string]string {
	metadata := make(map[string]string)

	// Extract title
	metadata["title"] = strings.TrimSpace(r.Headers.Get("Title"))

	// Extract content-type
	metadata["content_type"] = r.Headers.Get("Content-Type")

	// Extract server
	metadata["server"] = r.Headers.Get("Server")

	// Extract language
	metadata["language"] = r.Headers.Get("Content-Language")

	return metadata
}
