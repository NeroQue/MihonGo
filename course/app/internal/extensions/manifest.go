package extensions

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	idPattern      = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
)

type Endpoints struct {
	Search   string `json:"search"`
	Series   string `json:"series"`
	Chapters string `json:"chapters"`
	Pages    string `json:"pages"`
}

type Manifest struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Version   string    `json:"version"`
	BaseURL   string    `json:"baseURL"`
	Language  string    `json:"language,omitempty"`
	NSFW      bool      `json:"nsfw,omitempty"`
	Endpoints Endpoints `json:"endpoints"`
}

func (m Manifest) Validate() error {
	if !idPattern.MatchString(m.ID) {
		return fmt.Errorf("extension: invalid id %q", m.ID)
	}
	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("extension %s: empty name", m.ID)
	}
	if len(m.Name) > 80 {
		return fmt.Errorf("extension %s: name is too long", m.ID)
	}
	if !versionPattern.MatchString(m.Version) {
		return fmt.Errorf("extension %s: invalid version %q", m.ID, m.Version)
	}
	if err := checkBaseURL(m.BaseURL); err != nil {
		return fmt.Errorf("extension %s: %w", m.ID, err)
	}
	for name, endpoint := range map[string]string{
		"search":   m.Endpoints.Search,
		"series":   m.Endpoints.Series,
		"chapters": m.Endpoints.Chapters,
		"pages":    m.Endpoints.Pages,
	} {
		if err := checkEndpoint(name, endpoint); err != nil {
			return fmt.Errorf("extension %s: %w", m.ID, err)
		}
	}
	return nil
}

func checkBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid base URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("base URL must use http or https")
	}
	if u.Host == "" {
		return fmt.Errorf("base URL has no host")
	}
	if u.User != nil {
		return fmt.Errorf("base URL must not contain a user")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("base URL must not contain a query or fragment")
	}
	return nil
}

func checkEndpoint(name, endpoint string) error {
	if endpoint == "" {
		return fmt.Errorf("empty %s endpoint", name)
	}
	if !strings.HasPrefix(endpoint, "/") {
		return fmt.Errorf("%s endpoint must start with /", name)
	}
	if strings.ContainsAny(endpoint, " \t\r\n#") {
		return fmt.Errorf("%s endpoint contains a space or fragment", name)
	}
	return nil
}

func checkFetchURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("URL must use http or https and have a host")
	}
	return nil
}
