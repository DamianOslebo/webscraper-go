package crawlersrc

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

type Config struct {
	Pages              map[string]PageData
	BaseURL            *url.URL
	Mu                 *sync.Mutex
	ConcurrencyControl chan struct{}
	Wg                 *sync.WaitGroup
	MaxPages           int
}

func NewConfig(rawURL string) *Config {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		panic(fmt.Sprintf("invalid URL: %s, error: %v", rawURL, err))
	}

	return &Config{
		Pages:              make(map[string]PageData),
		BaseURL:            parsedURL,
		Mu:                 &sync.Mutex{},
		ConcurrencyControl: make(chan struct{}, 10), // limit to 10 concurrent requests
		MaxPages:           100,                     // set a maximum number of pages to crawl
		Wg:                 &sync.WaitGroup{},
	}
}

func GetHTML(rawURL string) (string, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "BootCrawler/1.0")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch URL: %s, status code: %d", rawURL, resp.StatusCode)
	}

	if !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		return "", fmt.Errorf("URL does not point to an HTML document: %s", rawURL)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(bodyBytes), nil
}

func (c *Config) checkDomainMatches(rawCurrentURL string) bool {
	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		return false
	}
	return currentURL.Host == c.BaseURL.Host
}

func (cfg *Config) addPageVisit(normalizedURL string) (isFirst bool) {
	cfg.Mu.Lock()
	defer cfg.Mu.Unlock()

	if _, exists := cfg.Pages[normalizedURL]; exists {
		return false
	}
	cfg.Pages[normalizedURL] = PageData{}
	return true
}

func (c *Config) CrawlPage(rawCurrentURL string) {
	defer c.Wg.Done()
	c.Mu.Lock()
	if len(c.Pages) >= c.MaxPages {
		c.Mu.Unlock()
		return
	}
	c.Mu.Unlock()

	c.ConcurrencyControl <- struct{}{}
	defer func() { <-c.ConcurrencyControl }()
	if c.checkDomainMatches(rawCurrentURL) == false {
		return
	}
	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return
	}
	if !c.addPageVisit(normalizedURL) {
		return
	}

	fmt.Printf("crawling: %s\n", rawCurrentURL)
	html, err := GetHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("error fetching HTML for %s: %v\n", rawCurrentURL, err)
		return
	}

	pageData := extractPageData(html, rawCurrentURL)
	c.Mu.Lock()
	c.Pages[normalizedURL] = pageData
	c.Mu.Unlock()

	for _, link := range pageData.OutgoingLinks {
		c.Wg.Add(1)
		go c.CrawlPage(link)
	}
}
