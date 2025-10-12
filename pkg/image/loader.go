package image

import (
	"fmt"
	"image"
	"net/http"
	"sync"
	"time"

	"fyne.io/fyne/v2"
)

// ImageCache provides caching for downloaded images
type ImageCache struct {
	cache map[string]fyne.Resource
	mutex sync.RWMutex
}

// NewImageCache creates a new image cache
func NewImageCache() *ImageCache {
	return &ImageCache{
		cache: make(map[string]fyne.Resource),
	}
}

// LoadImageAsync loads an image asynchronously from URL with caching
func (ic *ImageCache) LoadImageAsync(url string, callback func(fyne.Resource, error)) {
	// Check cache first
	ic.mutex.RLock()
	if cached, exists := ic.cache[url]; exists {
		ic.mutex.RUnlock()
		callback(cached, nil)
		return
	}
	ic.mutex.RUnlock()

	// Load in background
	go func() {
		resource, err := ic.downloadImage(url)
		if err == nil && resource != nil {
			// Cache the result
			ic.mutex.Lock()
			ic.cache[url] = resource
			ic.mutex.Unlock()
		}
		callback(resource, err)
	}()
}

// downloadImage downloads an image from URL and converts to fyne.Resource
func (ic *ImageCache) downloadImage(url string) (fyne.Resource, error) {
	if url == "" {
		return nil, fmt.Errorf("empty URL")
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	// Decode image to validate it's a valid image
	_, _, err = image.Decode(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("invalid image format: %w", err)
	}

	// TODO: Convert to fyne.Resource
	// For now, return nil to use placeholder
	return nil, nil
}

// Global image cache instance
var GlobalImageCache = NewImageCache()
