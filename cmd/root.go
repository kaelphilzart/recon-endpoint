package cmd

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kaelphilzart/recon-endpoint/internal/cleaner"
	"github.com/kaelphilzart/recon-endpoint/internal/extractor"
	"github.com/kaelphilzart/recon-endpoint/internal/scraper"
)

const (
	colorReset  = "\033[0m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
)

var apiKeywords = []string{
	"/api", "/v1", "/v2", "/v3", "/v4",
	"/graphql", "/gql", "/rest", "/rpc", "/webhook",
	"/auth", "/oauth", "/token", "/session",
}

type OutputReport struct {
	Target    string   `json:"target"`
	Total     int      `json:"total"`
	Endpoints []string `json:"endpoints"`
}

func Execute() {
	target := flag.String("u", "", "Target URL (contoh: https://target.com)")
	workers := flag.Int("w", 5, "Jumlah worker JS")
	header := flag.String("H", "", "Custom header/cookie")
	output := flag.String("o", "", "Simpan ke file (.txt / .json)")
	verbose := flag.Bool("v", false, "Tampilkan detail proses scraping dan ekstraksi")
	flag.Parse()

	if *target == "" {
		fmt.Printf("%s[!] Gunakan: recon-endpoint -u https://target.com%s\n", colorRed, colorReset)
		os.Exit(1)
	}

	targetURL := strings.TrimSpace(*target)
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = "https://" + targetURL
	}

	fmt.Printf("%s[*] Scanning:%s %s\n", colorCyan, colorReset, targetURL)

	scrapeRes, err := scraper.ScrapeHTML(targetURL, *header)
	if err != nil {
		fmt.Printf("%s[!] Error:%s %v\n", colorRed, colorReset, err)
		os.Exit(1)
	}

	if *verbose {
		fmt.Printf("%s[v] Direct links from HTML:%s %d\n", colorCyan, colorReset, len(scrapeRes.DirectLinks))
		fmt.Printf("%s[v] Script URLs found:%s %d\n", colorCyan, colorReset, len(scrapeRes.ScriptURLs))
		for _, s := range scrapeRes.ScriptURLs {
			fmt.Printf("    - %s\n", s)
		}
	}

	jsEndpoints := extractor.ExtractFromJS(scrapeRes.ScriptURLs, *workers, *header)

	if *verbose {
		fmt.Printf("%s[v] Raw matches from JS:%s %d\n", colorCyan, colorReset, len(jsEndpoints))
	}

	var rawAll []string
	rawAll = append(rawAll, scrapeRes.DirectLinks...)
	rawAll = append(rawAll, jsEndpoints...)

	finalEndpoints := cleaner.CleanAndDeduplicate(rawAll, targetURL)

	if *verbose {
		fmt.Printf("%s[v] Total raw candidates:%s %d -> %s[v] After clean:%s %d\n",
			colorCyan, colorReset, len(rawAll), colorCyan, colorReset, len(finalEndpoints))
	}

	fmt.Printf("%s[+] Found %d unique endpoints%s (from %d JS files)\n\n", colorGreen, len(finalEndpoints), colorReset, len(scrapeRes.ScriptURLs))

	for _, ep := range finalEndpoints {
		if isAPIEndpoint(ep) {
			fmt.Printf("  %s[API]%s  %s\n", colorGreen, colorReset, ep)
		} else {
			fmt.Printf("  %s[PATH]%s %s\n", colorYellow, colorReset, ep)
		}
	}

	if *output != "" {
		saveOutput(*output, targetURL, finalEndpoints)
	}
}

func isAPIEndpoint(ep string) bool {
	lower := strings.ToLower(ep)
	for _, kw := range apiKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func saveOutput(filename, targetURL string, endpoints []string) {
	dir := filepath.Dir(filename)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Printf("%s[!] Gagal membuat folder: %v%s\n", colorRed, err, colorReset)
			return
		}
	}

	if strings.HasSuffix(strings.ToLower(filename), ".json") {
		report := OutputReport{
			Target:    targetURL,
			Total:     len(endpoints),
			Endpoints: endpoints,
		}
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			fmt.Printf("%s[!] Gagal encode JSON: %v%s\n", colorRed, err, colorReset)
			return
		}
		if err := os.WriteFile(filename, data, 0644); err != nil {
			fmt.Printf("%s[!] Gagal simpan file: %v%s\n", colorRed, err, colorReset)
			return
		}
	} else {
		content := strings.Join(endpoints, "\n") + "\n"
		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			fmt.Printf("%s[!] Gagal simpan file: %v%s\n", colorRed, err, colorReset)
			return
		}
	}
	fmt.Printf("\n%s[*] Saved:%s %s\n", colorCyan, colorReset, filename)
}