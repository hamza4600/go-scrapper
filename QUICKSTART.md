# Quick Start Guide

## Installation & Setup

```bash
# Clone or navigate to project
cd d:\Free\go-colly

# Download dependencies
go mod tidy

# Build the scraper
go build -o bin/scraper.exe ./cmd/scraper
```

## Basic Usage

```bash
# Simplest usage
./bin/scraper.exe -url https://example.com

# With custom output files
./bin/scraper.exe -url https://example.com -output results.json -analysis analysis.json -log crawl.log

# Fast crawling
./bin/scraper.exe -url https://example.com -rate 50

# Slow, respectful crawling
./bin/scraper.exe -url https://example.com -rate 2 -timeout 30s
```

## Output Files Generated

After running the scraper, you'll get:

1. **crawl_results.json** - All URLs found with metadata
2. **crawl_analysis.json** - Statistics and categorization
3. **crawl_results_urls.txt** - Simple text list (one URL per line)
4. **crawl.log** - Detailed execution logs

## Understanding the Results

### Sample Output
```
=== Crawl Summary ===
Total Requests Made: 150
Unique URLs Found: 120
Errors Encountered: 3
Skipped: 27
Duration: 1m45s
Requests/Second: 1.14

=== Analysis Summary ===
Internal Links: 108
External Links: 12

URLs by Type:
  html: 95
  pdf: 15
  image: 8
  json: 2

HTTP Status Codes:
  200: 115
  404: 3
  500: 2
```

## Key Concepts

### Async Mode
✅ Handles large sites without stack overflow  
✅ Processes multiple requests in parallel  
✅ More memory efficient

### URL Deduplication
✅ Prevents crawling same URL twice  
✅ Normalizes URLs (removes fragments, etc.)  
✅ Stores visited URLs for resume capability

### Domain Scoping
✅ Only crawls within the target domain  
✅ Logs external links without following  
✅ Prevents accidental crawling of unrelated sites

### Rate Limiting
✅ Respectful to target servers  
✅ Configurable requests per second  
✅ Random delays included

## Common Scenarios

### Scenario 1: Crawl Small Website
```bash
./bin/scraper.exe -url https://example.com -rate 10
```
- Moderate speed (10 req/sec)
- Good for small sites
- Respects server resources

### Scenario 2: Analyze E-commerce Site
```bash
./bin/scraper.exe \
  -url https://shop.example.com \
  -rate 5 \
  -output shop_urls.json \
  -analysis shop_analysis.json
```
- Slower rate (safer)
- Saves to custom files
- Creates detailed analysis

### Scenario 3: Resume Interrupted Crawl
```bash
# First run - interrupted after 10 minutes
./bin/scraper.exe -url https://bigsite.com -rate 5

# Resume from checkpoint
./bin/scraper.exe -url https://bigsite.com -rate 5
```
- Loads visited URLs automatically
- Continues from where it left off
- No duplicate crawling

## File Locations

```
Project Root/
├── bin/
│   └── scraper.exe              # Executable
├── crawl_results.json           # Output (results)
├── crawl_analysis.json          # Output (analysis)
├── crawl_results_urls.txt       # Output (URL list)
├── crawl.log                    # Output (logs)
└── crawl_results_visited.json   # Internal (visited URLs)
```

## Interpreting the JSON Output

### crawl_results.json Fields
- **target_domain**: The domain being crawled
- **total_urls**: Total requests made (may include retries)
- **unique_urls**: Actual unique URLs found
- **urls**: Array of URL objects with metadata
  - url: The URL itself
  - status_code: HTTP response code
  - source: Where this URL was found
  - discovered_at: Timestamp
  - title: Link text or page title

### crawl_analysis.json Fields
- **urls_by_type**: Breakdown by file type (html, pdf, image, etc.)
- **status_code_stats**: Distribution of HTTP status codes
- **top_level_paths**: Most common path segments
- **internal_links**: Links within the domain
- **external_links**: Links to other domains

## Troubleshooting

### Issue: No URLs found
**Solution:** Check if domain is correct and HTML has links
```bash
./bin/scraper.exe -url https://example.com -verbose
```

### Issue: Too slow
**Solution:** Increase rate parameter
```bash
./bin/scraper.exe -url https://example.com -rate 50
```

### Issue: Connection timeouts
**Solution:** Increase timeout
```bash
./bin/scraper.exe -url https://example.com -timeout 30s
```

### Issue: Out of memory
**Solution:** Reduce max body size
```bash
./bin/scraper.exe -url https://example.com -max-body 5242880
```

## Advanced Options

| Flag | Default | Use Case |
|------|---------|----------|
| -rate | 5 | Higher = faster crawling (be respectful) |
| -timeout | 10s | Longer = wait for slow servers |
| -max-body | 10MB | Lower = save memory on large sites |
| -respect-robots | true | Set false to ignore robots.txt |
| -verbose | false | Set true for detailed console output |

## Next Steps

1. **Analyze Results**
   - Open `crawl_results.json` to see all URLs
   - Check `crawl_analysis.json` for statistics
   - Review `crawl.log` for any issues

2. **Export Data**
   - Use `crawl_results_urls.txt` for simple lists
   - Import JSON into databases or BI tools
   - Create visualizations from analysis data

3. **Schedule Regular Crawls**
   - Set up cron jobs or Task Scheduler
   - Track website changes over time
   - Monitor URL structure evolution

## Support & Documentation

- Full documentation: See `PROJECT_STRUCTURE.md`
- Go Colly docs: https://go-colly.org/
- Report issues in project repository
