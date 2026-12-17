package extractor

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

var endpointRegex = regexp.MustCompile(`["'` + "`" + `]((?:\/[a-zA-Z0-9_\-\.\/:?=&%{}[\]:@+~]+)|https?:\/\/[a-zA-Z0-9._~:/?#\[\]@!$&'()*+,;=%-]+)["'` + "`" + `]`)

func ExtractFromJS(scriptURLs []string, maxWorkers int, customHeader string) []string {
	if len(scriptURLs) == 0 {
		return nil
	}
	if maxWorkers < 1 {
		maxWorkers = 1
	}

	jobs := make(chan string, len(scriptURLs))
	results := make(chan []string, len(scriptURLs))

	var wg sync.WaitGroup
	client := &http.Client{Timeout: 12 * time.Second}

	for w := 0; w < maxWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for jsURL := range jobs {
				time.Sleep(150 * time.Millisecond)

				reqCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, jsURL, nil)
				if err != nil {
					cancel()
					continue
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
					cancel()
					continue
				}

				if resp.StatusCode >= 400 {
					resp.Body.Close()
					cancel()
					continue
				}

				bodyBytes, err := io.ReadAll(resp.Body)
				resp.Body.Close()
				cancel()
				if err != nil {
					continue
				}

				matches := endpointRegex.FindAllStringSubmatch(string(bodyBytes), -1)
				var found []string
				for _, m := range matches {
					if len(m) > 1 {
						found = append(found, m[1])
					}
				}
				results <- found
			}
		}()
	}

	for _, u := range scriptURLs {
		jobs <- u
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	var rawEndpoints []string
	for batch := range results {
		rawEndpoints = append(rawEndpoints, batch...)
	}

	return rawEndpoints
}