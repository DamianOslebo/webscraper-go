package main

import (
	"fmt"
	"os"
	"strconv"

	crawlersrc "github.com/damianoslebo/webscraper-go/crawler_src"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(os.Args) > 4 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	website := os.Args[1]
	maxPages, _ := strconv.Atoi(os.Args[3])
	concurrency, _ := strconv.Atoi(os.Args[2])
	fmt.Printf("starting crawl of: %s\n", website)
	crawler := crawlersrc.NewConfig(website)
	crawler.MaxPages = maxPages
	crawler.ConcurrencyControl = make(chan struct{}, concurrency)
	crawler.Wg.Add(1)
	go crawler.CrawlPage(website)
	crawler.Wg.Wait()
	for url, pg := range crawler.Pages {
		fmt.Printf("page: %s, heading: %s\n", url, pg.Heading)
	}
	crawlersrc.WriteJSONReport(crawler.Pages, "report.json")
}
