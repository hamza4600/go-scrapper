# Go Colly Web Scraper - Project Structure & Documentation

## Overview

A scalable, robust, and maintainable web scraper built in Go using the [Go Colly](https://go-colly.org/) framework. This project crawls websites asynchronously, collects all available page URLs, and stores results in JSON format for analysis.

**Key Features:**
- ✅ Asynchronous crawling with async mode (prevents stack overflow on deep recursion)
- ✅ Domain-scoped crawling (respects domain boundaries)
- ✅ Automatic URL deduplication and normalization
- ✅ Comprehensive logging to both console and file
- ✅ Progress tracking and real-time statistics
- ✅ JSON-based result storage (crawl data, analysis, and URL list)
- ✅ Persistent URL tracking (resume capability)
- ✅ Rate limiting and respectful crawling
- ✅ Robots.txt support
- ✅ Error handling and retry logic

---

## Project Structure

```
go-colly/
│
├── cmd/
│   └── scraper/
│       └── main.go                 # CLI entry point & command-line interface
│
├── internal/
│   ├── logger/
│   │   └── logger.go               # Dual output logging (console + file)
│   │
│   ├── models/
│   │   └── data.go                 # Data structures & configuration models
│   │
│   ├── scraper/
│   │   ├── collector.go            # Colly collector setup & scraper engine
│   │   └── handlers.go             # Callback implementations for URL extraction
│   │
│   └── storage/
│       └── storage.go              # JSON persistence & analysis generation
│
├── pkg/
│   └── urlmanager/
│       └── urlmanager.go           # URL deduplication & validation
│
├── bin/
│   └── scraper.exe                 # Compiled executable
│
├── go.mod                          # Go module definition
├── go.sum                          # Dependency checksums
│
└── README.md                       # This file
```

---

## File Descriptions

### 1. **cmd/scraper/main.go** - CLI Entry Point
**Purpose:** Command-line interface and orchestration logic

**Key Functions:**
- Parses command-line flags for configuration
- Initializes logger for file output
- Creates and configures scraper instance
- Loads/saves visited URL state for resumable crawls
- Orchestrates the entire crawling workflow
- Generates and displays results summary

**Command-Line Flags:**
```bash
-url                 # Target URL (required)
-rate               # Max requests/second (default: 5)
-timeout            # Request timeout (default: 10s)
-output             # Output JSON file (default: crawl_results.json)
-analysis           # Analysis JSON file (default: crawl_analysis.json)
-log                # Log file path (default: crawl.log)
-respect-robots     # Honor robots.txt (default: true)
-verbose            # Verbose console output (default: false)
-max-body           # Max response body size in bytes (default: 10MB)
```

**Usage Example:**
```bash
./bin/scraper.exe -url https://example.com -rate 10 -timeout 30s -output results.json -analysis analysis.json -log crawl.log
```

**Output Files Generated:**
- `crawl_results.json` - Complete crawl data with all URLs
- `crawl_analysis.json` - Statistical analysis of collected URLs
- `crawl_results_urls.txt` - Simple text list (one URL per line)
- `crawl.log` - Detailed execution logs

---

### 2. **internal/logger/logger.go** - Logging System
**Purpose:** Dual-stream logging to console and file with progress tracking

**Key Features:**
- Thread-safe logging using mutexes
- Real-time progress updates every 10 seconds
- Statistics tracking (URLs found, visited, errors)
- Log levels: Info, Debug, Error, Request, Response, Skipped
- Automatic session tracking

**Public Methods:**
```go
NewLogger(logFilePath string) (*Logger, error)
Info(msg string)
Debug(msg string)
Error(msg string)
URLFound(url, source string)
URLVisited(url string, statusCode int)
Request(url string)
Response(url string, statusCode int, size int)
Skipped(url, reason string)
PrintSummary(totalRequests, uniqueURLs, errorCount, skippedCount int)
GetStats() map[string]int
Close() error
```

**Log Format:**
```
[2024-12-19 14:23:45] [INFO] Starting crawl of https://example.com in async mode...
[2024-12-19 14:23:46] [REQUEST] https://example.com/page1
[2024-12-19 14:23:47] [RESPONSE] https://example.com/page1 (HTTP 200, 45321 bytes)
[2024-12-19 14:23:47] [URL FOUND] https://example.com/page2 from: https://example.com/page1
```

---

### 3. **internal/models/data.go** - Data Structures
**Purpose:** Defines all data models used throughout the application

**Key Structs:**

#### URLData
```go
type URLData struct {
    URL         string    // The actual URL
    Title       string    // Link text or page title
    StatusCode  int       // HTTP response code (0 if not visited)
    DiscoveredAt time.Time // When this URL was found
    Source      string    // Parent URL where this link was discovered
}
```

#### CrawlResult
```go
type CrawlResult struct {
    TargetDomain string      // Domain being crawled
    StartURL     string      // Initial URL
    TotalURLs    int         // Total requests made
    UniqueURLs   int         // Unique URLs found
    URLs         []URLData   // All discovered URLs
    StartTime    time.Time   // Crawl start time
    EndTime      time.Time   // Crawl end time
    Duration     string      // Total duration string
    ErrorCount   int         // Number of errors
    SkippedCount int         // Number skipped
}
```

#### URLAnalysis
```go
type URLAnalysis struct {
    TargetDomain    string         // Domain analyzed
    TotalURLs       int            // Total count
    UniqueURLs      int            // Unique count
    URLsByType      map[string]int // Breakdown by file type
    StatusCodeStats map[string]int // HTTP status distribution
    TopLevelPaths   map[string]int // Path frequency
    ExternalLinks   int            // Links outside domain
    InternalLinks   int            // Links within domain
    AnalysisTime    time.Time      // When analysis was run
}
```

#### CrawlConfig
```go
type CrawlConfig struct {
    TargetURL            string        // URL to start crawling from
    AllowedDomains       []string      // Domains to allow
    MaxDepth             int           // Maximum recursion depth
    MaxRequestsPerSecond int           // Rate limiting
    Timeout              time.Duration // Request timeout
    UserAgent            string        // HTTP user agent
    RespectRobotsTxt     bool          // Honor robots.txt
    FollowRedirects      bool          // Follow HTTP redirects
    MaxBodySize          int           // Max response size
    OutputFile           string        // Results output path
    AnalysisFile         string        // Analysis output path
}
```

---

### 4. **internal/scraper/collector.go** - Scraper Engine
**Purpose:** Sets up and manages the Colly collector with async mode

**Key Features:**
- Async mode enabled by default (prevents stack overflow)
- Rate limiting and request pacing
- Request timeout configuration
- Body size limits
- Robots.txt handling
- Auto charset detection

**Key Methods:**
```go
NewScraperWithLogger(config *CrawlConfig, log *Logger) (*Scraper, error)
NewScraper(config *CrawlConfig) (*Scraper, error)
Start() error
AddURL(urlData URLData) bool
GetCollector() *colly.Collector
GetURLManager() *urlmanager.URLManager
GetLogger() *Logger
GetCrawlResult() *CrawlResult
```

**Why Async Mode?**
- Prevents stack overflow on recursive visits (synchronous mode uses recursion)
- Improves performance with parallel request processing
- Handles large/deep websites efficiently
- Provides better resource utilization

---

### 5. **internal/scraper/handlers.go** - Callback Handlers
**Purpose:** Implements Colly callbacks for URL extraction and processing

**Callbacks Implemented:**

1. **OnRequest** - Before request is sent
   - Sets HTTP headers (Accept-Language, Accept-Encoding, etc.)
   - Logs request initiation

2. **OnError** - When request fails
   - Logs error details
   - Increments error counter
   - Continues with next URL

3. **OnHTML** - Parses HTML and extracts links
   - Finds all `<a href>` elements
   - Validates and normalizes URLs
   - Skips anchors, javascript, invalid URLs
   - Distinguishes internal vs external links
   - Queues internal links for visiting

4. **OnResponse** - After full response received
   - Updates HTTP status codes
   - Logs response details
   - Tracks response size

5. **OnScraped** - Final cleanup per page
   - Debug logging

**URL Validation:**
- Rejects empty URLs
- Removes anchors (#) and fragments
- Filters javascript:, mailto:, tel: schemes
- Allows only http/https

---

### 6. **internal/storage/storage.go** - Persistence Layer
**Purpose:** Saves and loads crawl results in JSON format

**Key Functions:**
```go
SaveCrawlResult(result *CrawlResult) error
SaveAnalysis(analysis *URLAnalysis) error
SaveSimpleURLList(result *CrawlResult) error
GenerateAnalysis(result *CrawlResult) *URLAnalysis
LoadCrawlResult(filePath string) (*CrawlResult, error)
LoadAnalysis(filePath string) (*URLAnalysis, error)
```

**Analysis Computation:**
- URL categorization by file type (.pdf, .jpg, .json, etc.)
- HTTP status code distribution
- Internal vs external link counts
- Top-level path frequency analysis
- Response time statistics

---

### 7. **pkg/urlmanager/urlmanager.go** - URL Management
**Purpose:** Handles URL deduplication, normalization, and tracking

**Key Features:**
- Thread-safe visited URL tracking (using sync.RWMutex)
- URL normalization (removes fragments, sorts query params)
- Domain validation
- Internal/external URL classification
- Persistent storage (save/load visited URLs)

**Key Methods:**
```go
NewURLManager(domain string) *URLManager
AddURL(urlStr string) bool              // Returns true if new URL
IsVisited(urlStr string) bool
GetVisitedCount() int
GetAllVisitedURLs() []string
IsInternalURL(urlStr string) bool
SaveToFile(path string) error           // Persist visited URLs
LoadFromFile(path string) error         // Resume from checkpoint
```

**URL Normalization Rules:**
```
https://example.com/path/  → https://example.com/path
https://example.com/?b=2&a=1 → https://example.com/?a=1&b=2
https://example.com#section → https://example.com
http://example.com → https://example.com (standardized)
```

**Resume Capability:**
```
# First run - crawls fresh
./scraper -url https://example.com

# Second run - loads visited URLs and continues
./scraper -url https://example.com
```

---

## Workflow Diagram

```
main.go
  ├─→ Parse CLI flags
  ├─→ Initialize Logger
  ├─→ Load visited URLs (if resuming)
  ├─→ Create Scraper with Logger
  ├─→ Setup Callbacks
  │    ├─ OnRequest
  │    ├─ OnError
  │    ├─ OnHTML (URL extraction)
  │    ├─ OnResponse
  │    └─ OnScraped
  ├─→ Start Crawling
  │    ├─ Visit initial URL
  │    ├─ Extract links from HTML
  │    ├─ Validate URLs
  │    ├─ Add to collection
  │    ├─ Queue internal URLs
  │    └─ Wait for completion
  ├─→ Save Visited URLs
  ├─→ Save Crawl Results (JSON)
  ├─→ Generate Analysis
  ├─→ Save Analysis (JSON)
  ├─→ Save URL List (TXT)
  └─→ Display Summary
```

---

## Data Flow

```
Website HTML
    ↓
OnHTML Callback
    ↓
Extract <a href> elements
    ↓
Validate & Normalize URLs
    ↓
Check if Internal
    ↓
Add to URLManager (dedup)
    ↓
Queue for visiting (if internal)
    ↓
Get Response
    ↓
Update Status Code
    ↓
Repeat for all URLs
    ↓
Save to JSON Files
    ↓
Generate Analysis
    ↓
Display Results
```

---

## Key Concepts

### 1. **Async Mode**
- Colly processes multiple requests concurrently
- Callbacks are called in parallel
- URLManager uses mutexes for thread safety
- `collector.Wait()` synchronizes completion

### 2. **URL Deduplication**
- Normalization prevents duplicate crawling
- In-memory tracking during session
- Optional persistent state for resumable crawls

### 3. **Domain Scoping**
- AllowedDomains config restricts crawl scope
- External URLs logged but not followed
- Subdomains supported (*.example.com)

### 4. **Rate Limiting**
- MaxRequestsPerSecond controls request pacing
- Delay and RandomDelay for respectful crawling
- Parallelism: 10 concurrent requests

### 5. **Error Handling**
- Non-fatal errors don't stop crawl
- Errors logged and counted
- OnError callback captures issues
- Timeout prevents hanging

---

## Output Files

### crawl_results.json
```json
{
  "target_domain": "example.com",
  "start_url": "https://example.com",
  "total_urls": 150,
  "unique_urls": 120,
  "urls": [
    {
      "url": "https://example.com/page1",
      "title": "Page Title",
      "status_code": 200,
      "discovered_at": "2024-12-19T14:23:47Z",
      "source": "https://example.com"
    }
  ],
  "start_time": "2024-12-19T14:23:45Z",
  "end_time": "2024-12-19T14:25:30Z",
  "duration": "1m45s",
  "error_count": 3,
  "skipped_count": 27
}
```

### crawl_analysis.json
```json
{
  "target_domain": "example.com",
  "total_urls": 120,
  "unique_urls": 120,
  "urls_by_type": {
    "html": 95,
    "pdf": 15,
    "image": 8,
    "json": 2
  },
  "status_code_stats": {
    "200": 115,
    "404": 3,
    "500": 2
  },
  "top_level_paths": {
    "/": 45,
    "/blog": 35,
    "/products": 25,
    "/about": 15
  },
  "external_links": 12,
  "internal_links": 108,
  "analysis_time": "2024-12-19T14:25:30Z"
}
```

### crawl.log
```
[2024-12-19 14:23:45] [INFO] Scraper initialized for domain: example.com
[2024-12-19 14:23:45] [INFO] Starting crawl of https://example.com in async mode...
[2024-12-19 14:23:46] [REQUEST] https://example.com
[2024-12-19 14:23:47] [RESPONSE] https://example.com (HTTP 200, 45321 bytes)
[2024-12-19 14:23:47] [URL FOUND] https://example.com/page1 from: https://example.com
[PROGRESS] Elapsed: 10s | URLs Found: 35 | URLs Visited: 28 | Errors: 0 | Rate: 2.80 URLs/sec
```

---

## Configuration Examples

### Fast Crawling
```bash
./scraper -url https://example.com -rate 50 -timeout 5s
```
- 50 requests per second
- Quick timeout for slow pages

### Respectful Crawling
```bash
./scraper -url https://example.com -rate 2 -timeout 30s -respect-robots true
```
- 2 requests per second
- Long timeout for server processing
- Honor robots.txt

### Large Site Crawling
```bash
./scraper -url https://example.com -rate 20 -max-body 52428800
```
- 20 requests per second
- 50MB max body size
- Good for content-heavy sites

---

## Dependencies

- **github.com/gocolly/colly/v2** - Web scraping framework
- **github.com/PuerkitoBio/goquery** - HTML parsing (via Colly)
- **golang.org/x/net** - Network utilities (via Colly)
- **github.com/antchfx/xpath** - XPath support (via Colly)

Install with:
```bash
go get -u github.com/gocolly/colly/v2
```

---

## Building & Running

### Build
```bash
cd d:\Free\go-colly
go build -o bin/scraper.exe ./cmd/scraper
```

### Run
```bash
# Basic crawl
./bin/scraper.exe -url https://example.com

# With all options
./bin/scraper.exe \
  -url https://example.com \
  -rate 10 \
  -timeout 15s \
  -output results.json \
  -analysis analysis.json \
  -log crawl.log \
  -respect-robots true \
  -max-body 10485760
```

### Resume Crawl
```bash
# Loads previous visited_urls.json and continues
./bin/scraper.exe -url https://example.com
```

---

## Performance Characteristics

| Metric | Value |
|--------|-------|
| Async Mode | Enabled (prevents recursion overflow) |
| Default Rate | 5 requests/second |
| Request Timeout | 10 seconds |
| Max Body Size | 10 MB |
| Thread Safety | Mutex-protected |
| Memory Usage | ~1KB per URL + HTML buffer |
| Parallelism | 10 concurrent requests |

---

## Troubleshooting

### No URLs Found
- Check robots.txt restrictions
- Verify target domain is correct
- Ensure HTML contains `<a href>` tags

### Memory Issues
- Reduce `-max-body` parameter
- Increase `-rate` to crawl faster
- Limit to specific paths manually

### Slow Crawling
- Increase `-rate` parameter (default: 5)
- Reduce `-timeout` for faster failure detection
- Check network connectivity

### Resume Not Working
- Ensure `_visited.json` file exists
- Check file permissions
- Verify output directory

---

## Future Enhancements

- [ ] Proxy rotation support
- [ ] JavaScript rendering (headless browser)
- [ ] Database backend for large-scale crawls
- [ ] Distributed crawling
- [ ] Sitemap.xml parsing
- [ ] Custom extraction rules
- [ ] Webhook notifications
- [ ] Web UI dashboard

---

## License

MIT License - Feel free to use and modify

---

## Author

Built with Go Colly Framework
Project Created: December 2025

