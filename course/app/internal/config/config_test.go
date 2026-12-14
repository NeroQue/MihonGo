package config

import "testing"

func TestRepositoryURLValidation(t *testing.T) {
	cfg := Default()
	for _, raw := range []string{"https://repo.test/index.json", "http://localhost:8080/index.json"} {
		cfg.RepositoryURL = raw
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate(%q) = %v", raw, err)
		}
	}
	for _, raw := range []string{"file:///tmp/index.json", "repo.test/index.json", "https:///index.json"} {
		cfg.RepositoryURL = raw
		if err := cfg.Validate(); err == nil {
			t.Fatalf("Validate(%q) = nil, want an error", raw)
		}
	}
}
