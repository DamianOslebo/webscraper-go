package crawlersrc

import (
	"net/url"
	"strings"
)

func normalizeURL(inputURL string) (string, error) {
	url, err := url.Parse(inputURL)
	if err != nil {
		return "", err
	}
	return url.Host + strings.TrimSuffix(url.Path, "/"), nil
}
