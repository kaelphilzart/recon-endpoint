package cleaner

import (
	"net/url"
	"sort"
	"strings"
)

var ignoredExtensions = []string{
	".js", ".mjs", ".cjs",
	".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".webp",
	".css", ".scss", ".less",
	".woff", ".woff2", ".ttf", ".eot",
	".mp4", ".mp3", ".webm", ".pdf", ".zip", ".map",
}

var ignoredPathPrefixes = []string{
	"/build/assets/",
	"/assets",
	"/_next",
	"/scripttemplates",
}

var ignoredExactPaths = []string{
	"/",
	"/.",
	"/..",
	"/sri-hashes.json",
}

func CleanAndDeduplicate(rawEndpoints []string, targetURL string) []string {
	parsedTarget, err := url.Parse(targetURL)
	if err != nil {
		return nil
	}
	targetHost := parsedTarget.Hostname()

	seen := make(map[string]struct{})
	var cleanList []string

	for _, raw := range rawEndpoints {
		item := strings.TrimSpace(raw)
		if item == "" || isIgnoredExactPath(item) || strings.HasPrefix(item, "#") {
			continue
		}

		lower := strings.ToLower(item)
		if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:") {
			continue
		}

		if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
			u, err := url.Parse(item)
			if err != nil || !isSameOrSubdomain(u.Hostname(), targetHost) {
				continue
			}
			item = u.Path
			if u.RawQuery != "" {
				item += "?" + u.RawQuery
			}
		}

		if idx := strings.Index(item, "#"); idx != -1 {
			item = item[:idx]
		}

		if item == "" || isIgnoredExactPath(item) {
			continue
		}

		if !strings.HasPrefix(item, "/") {
			item = "/" + item
		}

		pathPart, queryPart, hasQuery := strings.Cut(item, "?")
		if len(pathPart) > 1 {
			pathPart = strings.TrimRight(pathPart, "/")
			if pathPart == "" {
				pathPart = "/"
			}
		}
		if hasQuery {
			item = pathPart + "?" + queryPart
		} else {
			item = pathPart
		}

		if isIgnoredExactPath(item) || hasIgnoredPrefix(item) || hasIgnoredExt(item) || isNoisePath(item) {
			continue
		}

		if _, exists := seen[item]; !exists {
			seen[item] = struct{}{}
			cleanList = append(cleanList, item)
		}
	}

	sort.Strings(cleanList)
	return cleanList
}

func isSameOrSubdomain(host, targetHost string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	targetHost = strings.ToLower(strings.TrimSuffix(targetHost, "."))
	if host == "" || targetHost == "" {
		return false
	}
	return host == targetHost || strings.HasSuffix(host, "."+targetHost)
}

func isIgnoredExactPath(path string) bool {
	lower := strings.ToLower(path)
	for _, exact := range ignoredExactPaths {
		if lower == exact {
			return true
		}
	}
	return false
}

func hasIgnoredPrefix(path string) bool {
	lower := strings.ToLower(path)
	for _, prefix := range ignoredPathPrefixes {
		if lower == prefix || strings.HasPrefix(lower, prefix+"/") || strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func hasIgnoredExt(path string) bool {
	cleanPath, _, _ := strings.Cut(path, "?")
	lower := strings.ToLower(cleanPath)
	for _, ext := range ignoredExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func isNoisePath(path string) bool {
	cleanPath, _, _ := strings.Cut(path, "?")
	lower := strings.ToLower(cleanPath)

	if strings.ContainsAny(lower, "<>") || strings.Contains(lower, "%3c") || strings.Contains(lower, "%3e") {
		return true
	}

	parts := strings.Split(strings.Trim(cleanPath, "/"), "/")
	if len(parts) == 0 || (len(parts) == 1 && (parts[0] == "" || parts[0] == "." || parts[0] == "..")) {
		return true
	}

	allShortSegments := true
	for _, seg := range parts {
		if len(seg) > 1 {
			allShortSegments = false
			break
		}
	}
	return allShortSegments && len(parts) <= 2
}