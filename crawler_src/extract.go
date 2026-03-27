package crawlersrc

import (
	"net/url"
	"strings"

	goquery "github.com/PuerkitoBio/goquery"
)

func GetHeadingFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	var headings []string
	doc.Find("h1, h2, h3, h4, h5, h6").Each(func(i int, s *goquery.Selection) {
		headings = append(headings, s.Text())
	})

	if len(headings) == 0 {
		return ""
	}
	return headings[0]
}

func GetParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	var paragraphs []string
	doc.Find("main p").Each(func(i int, s *goquery.Selection) {
		paragraphs = append(paragraphs, s.Text())
	})

	if len(paragraphs) > 0 {
		return paragraphs[0]
	}

	// fallback to any p tag if no main p tags are found
	doc.Find("p").Each(func(i int, s *goquery.Selection) {
		paragraphs = append(paragraphs, s.Text())
	})

	if len(paragraphs) == 0 {
		return ""
	}
	return paragraphs[0]
}

func GetURLsFromHTMLAbsolute(html string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	var urls []string
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists {
			absoluteURL := toAbsoluteURL(href, baseURL)
			if absoluteURL != "" {
				urls = append(urls, absoluteURL)
			}
		}
	})

	return urls, nil
}

func toAbsoluteURL(href string, baseURL *url.URL) string {
	parsedURL, err := url.Parse(href)
	if err != nil {
		return ""
	}
	return baseURL.ResolveReference(parsedURL).String()
}

func GetImagesFromHTML(html string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	var imageURLs []string
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if exists {
			absoluteURL := toAbsoluteURL(src, baseURL)
			if absoluteURL != "" {
				imageURLs = append(imageURLs, absoluteURL)
			}
		}
	})

	return imageURLs, nil
}

type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

func extractPageData(html, pageURL string) PageData {
	baseURL, err := url.Parse(pageURL)
	if err != nil {
		return PageData{}
	}

	return PageData{
		URL:            pageURL,
		Heading:        GetHeadingFromHTML(html),
		FirstParagraph: GetParagraphFromHTML(html),
		OutgoingLinks:  func() []string { links, _ := GetURLsFromHTMLAbsolute(html, baseURL); return links }(),
		ImageURLs:      func() []string { images, _ := GetImagesFromHTML(html, baseURL); return images }(),
	}
}
