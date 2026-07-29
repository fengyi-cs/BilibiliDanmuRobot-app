package aiendpoint

import (
	"errors"
	"net/url"
	"strings"
)

// NormalizeOpenAIBaseURL accepts either an origin (https://example.com) or an
// OpenAI-compatible base URL. Origins are completed with /v1; explicit paths
// such as /api/v1 are preserved.
func NormalizeOpenAIBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("API URL is required")
	}

	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("API URL must be a valid http(s) URL")
	}
	u.RawQuery = ""
	u.Fragment = ""

	path := strings.TrimRight(u.Path, "/")
	for _, suffix := range []string{"/chat/completions", "/models", "/responses"} {
		if strings.HasSuffix(path, suffix) {
			path = strings.TrimSuffix(path, suffix)
			break
		}
	}
	if path == "" {
		path = "/v1"
	}
	u.Path = path
	return strings.TrimRight(u.String(), "/"), nil
}
