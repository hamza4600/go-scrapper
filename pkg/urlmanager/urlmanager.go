package urlmanager

import (
	"encoding/json"
	"io/ioutil"
	"net/url"
	"strings"
	"sync"
)

// URLManager handles URL deduplication and normalization
type URLManager struct {
	visited      map[string]bool
	mu           sync.RWMutex
	sourceDomain string
}

// NewURLManager creates a new URL manager for a given domain
func NewURLManager(domain string) *URLManager {
	return &URLManager{
		visited:      make(map[string]bool),
		sourceDomain: domain,
	}
}

// AddURL adds a URL if it hasn't been visited before and is valid
// Returns true if the URL was added, false if it was already visited or invalid
func (um *URLManager) AddURL(urlStr string) bool {
	if urlStr == "" {
		return false
	}

	// Normalize the URL
	normalized := um.normalizeURL(urlStr)
	if normalized == "" {
		return false
	}

	um.mu.Lock()
	defer um.mu.Unlock()

	if um.visited[normalized] {
		return false
	}

	um.visited[normalized] = true
	return true
}

// IsVisited checks if a URL has been visited
func (um *URLManager) IsVisited(urlStr string) bool {
	normalized := um.normalizeURL(urlStr)
	if normalized == "" {
		return true // Treat invalid URLs as visited to skip them
	}

	um.mu.RLock()
	defer um.mu.RUnlock()

	return um.visited[normalized]
}

// GetVisitedCount returns the total number of visited URLs
func (um *URLManager) GetVisitedCount() int {
	um.mu.RLock()
	defer um.mu.RUnlock()

	return len(um.visited)
}

// GetAllVisitedURLs returns a slice of all visited URLs
func (um *URLManager) GetAllVisitedURLs() []string {
	um.mu.RLock()
	defer um.mu.RUnlock()

	urls := make([]string, 0, len(um.visited))
	for u := range um.visited {
		urls = append(urls, u)
	}
	return urls
}

// SaveToFile persists the normalized visited URLs to a JSON file.
func (um *URLManager) SaveToFile(path string) error {
	um.mu.RLock()
	defer um.mu.RUnlock()

	urls := make([]string, 0, len(um.visited))
	for u := range um.visited {
		urls = append(urls, u)
	}

	data, err := json.MarshalIndent(urls, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(path, data, 0644)
}

// LoadFromFile loads visited URLs from a JSON file into the manager.
func (um *URLManager) LoadFromFile(path string) error {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return err
	}
	var urls []string
	if err := json.Unmarshal(data, &urls); err != nil {
		return err
	}

	um.mu.Lock()
	defer um.mu.Unlock()
	for _, u := range urls {
		normalized := um.normalizeURL(u)
		if normalized == "" {
			continue
		}
		um.visited[normalized] = true
	}
	return nil
}

// normalizeURL normalizes a URL for deduplication
func (um *URLManager) normalizeURL(urlStr string) string {
	// Remove whitespace
	urlStr = strings.TrimSpace(urlStr)

	// Parse URL
	u, err := url.Parse(urlStr)
	if err != nil {
		return ""
	}

	// Remove fragment/anchor
	u.Fragment = ""

	// Remove empty query parameters
	q := u.Query()
	if len(q) == 0 {
		u.RawQuery = ""
	}

	// Normalize scheme and host
	if u.Scheme == "" {
		u.Scheme = "https"
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)

	// Remove trailing slash for root paths
	if u.Path == "/" && u.RawQuery == "" {
		return u.Scheme + "://" + u.Host
	}

	return u.String()
}

// IsInternalURL checks if a URL belongs to the source domain
func (um *URLManager) IsInternalURL(urlStr string) bool {
	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	sourceDomainParsed, err := url.Parse(um.sourceDomain)
	if err != nil {
		return false
	}

	sourceHost := strings.ToLower(sourceDomainParsed.Host)
	currentHost := strings.ToLower(u.Host)

	// Check exact match or subdomain match
	if currentHost == sourceHost {
		return true
	}

	// Allow subdomains
	if strings.HasSuffix(currentHost, "."+sourceHost) {
		return true
	}

	return false
}
