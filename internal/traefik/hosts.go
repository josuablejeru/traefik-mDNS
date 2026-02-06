package traefik

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"time"
)

type TraefikClient struct {
	BaseURL string
	Client  *http.Client
}

func NewTraefikClient(baseURL string) *TraefikClient {
	return &TraefikClient{
		BaseURL: baseURL,
		Client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// Router represents the simplified structure of Traefik's router API response
type Router struct {
	Rule   string `json:"rule"`
	Status string `json:"status"`
}

// ExtractHostnames pulls the domain names out of the Traefik Rule string
// Example Rule: Host(`sonarr.mediaserver.local`) || PathPrefix(`/api`)
func ExtractHostnames(rule string) []string {
	// This regex looks for the content inside Host(`...`)
	re := regexp.MustCompile(`Host\(\s*` + "`" + `([^` + "`" + `]+)` + "`" + `\s*\)`)
	matches := re.FindAllStringSubmatch(rule, -1)

	var hosts []string
	for _, match := range matches {
		if len(match) > 1 {
			hosts = append(hosts, match[1])
		}
	}
	return hosts
}

func (tc *TraefikClient) FetchTraefikHosts() ([]string, error) {
	apiEndpoint := fmt.Sprintf("%s/api/http/routers", tc.BaseURL)

	resp, err := tc.Client.Get(apiEndpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to reach Traefik with url %s: %w", apiEndpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("traefik API (%s) returned status: %s", apiEndpoint, resp.Status)
	}

	var routers []Router
	if err := json.NewDecoder(resp.Body).Decode(&routers); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	var allHosts []string
	for _, r := range routers {
		// Only broadcast "enabled" routes
		if r.Status == "enabled" {
			hosts := ExtractHostnames(r.Rule)
			allHosts = append(allHosts, hosts...)
		}
	}

	return allHosts, nil
}
