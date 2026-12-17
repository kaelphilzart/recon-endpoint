package scraper

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type ScrapeResult struct {
	DirectLinks []string
	ScriptURLs  []string
}

func ScrapeHTML(targetURL string, customHeader string) (*ScrapeResult, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	if customHeader != "" {
		parts := strings.SplitN(customHeader, ":", 2)
		if len(parts) == 2 {
			req.Header.Set(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("server merespons status HTTP %d", resp.StatusCode)
	}

	baseURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, err
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, err
	}

	result := &ScrapeResult{}
	seenScripts := make(map[string]struct{})

	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}

		switch n.Data {
		case "a", "link":
			if href := getAttr(n, "href"); isValidRef(href) {
				result.DirectLinks = append(result.DirectLinks, resolveURL(baseURL, href))
			}
		case "form":
			if action := getAttr(n, "action"); isValidRef(action) {
				result.DirectLinks = append(result.DirectLinks, resolveURL(baseURL, action))
			}
		case "script":
			if src := getAttr(n, "src"); isValidRef(src) {
				resolved := resolveURL(baseURL, src)
				if strings.Contains(strings.ToLower(resolved), ".js") {
					if _, exists := seenScripts[resolved]; !exists {
						seenScripts[resolved] = struct{}{}
						result.ScriptURLs = append(result.ScriptURLs, resolved)
					}
				}
			}
		}
	}

	return result, nil
}

func isValidRef(ref string) bool {
	if ref == "" || strings.HasPrefix(ref, "#") {
		return false
	}
	lower := strings.ToLower(ref)
	return !strings.HasPrefix(lower, "javascript:") &&
		!strings.HasPrefix(lower, "mailto:") &&
		!strings.HasPrefix(lower, "tel:")
}

func getAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func resolveURL(base *url.URL, ref string) string {
	refURL, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	return base.ResolveReference(refURL).String()
}