package cover

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"example.com/yomu/internal/domain"
)

var ErrNoCover = errors.New("no cover found")

type Provider struct {
	CacheDir string
}

func (p Provider) Cover(s domain.Series, chapters []domain.Chapter) (string, error) {
	path := Find(s, chapters)
	if path == "" {
		return "", ErrNoCover
	}
	return path, nil
}

func Find(s domain.Series, chapters []domain.Chapter) string {
	for _, name := range []string{"cover.jpg", "cover.jpeg", "cover.png", "cover.webp"} {
		if s.LocalPath == "" {
			break
		}
		path := filepath.Join(s.LocalPath, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	for _, ch := range chapters {
		if ch.LocalPath == "" {
			continue
		}
		info, err := os.Stat(ch.LocalPath)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			if isImage(ch.LocalPath) {
				return ch.LocalPath
			}
			continue
		}
		entries, err := os.ReadDir(ch.LocalPath)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && isImage(e.Name()) {
				return filepath.Join(ch.LocalPath, e.Name())
			}
		}
	}
	return ""
}

func CacheKey(path string) string {
	sum := sha1.Sum([]byte(filepath.Clean(path)))
	return hex.EncodeToString(sum[:8])
}

func isImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
		return true
	}
	return false
}
