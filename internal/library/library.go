package library

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/NeroQue/MihonGo/pkg/file"
)

const (
	libraryStateFile = ".mihonlib"
)

// Library represents a collection of manga with persistence support
type Library struct {
	Path         string         `json:"-"` // Don't marshal the path
	Mangas       []*Manga       `json:"mangas"`
	OnlineMangas []*OnlineManga `json:"online_mangas"`
	mu           sync.RWMutex   `json:"-"` // Mutex for concurrent access
}

func New(path string) (*Library, error) {
	// Only create directory if a path is provided
	if path != "" {
		if err := file.EnsureDir(path); err != nil {
			return nil, err
		}
	}

	lib := &Library{
		Path:         path,
		Mangas:       []*Manga{},
		OnlineMangas: []*OnlineManga{},
	}

	// Only load mangas if we have a path
	if path != "" {
		if err := lib.LoadMangas(); err != nil {
			return nil, err
		}
	}

	return lib, nil
}

// LoadMangas loads all mangas from the library directory
func (l *Library) LoadMangas() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.Path == "" {
		return fmt.Errorf("library path not set")
	}

	// First try to load from saved state
	if err := l.Load(); err == nil && len(l.Mangas) > 0 {
		return nil
	}

	// Fall back to directory scanning if no saved state
	files, err := ioutil.ReadDir(l.Path)
	if err != nil {
		return fmt.Errorf("error reading library directory: %v", err)
	}

	var wg sync.WaitGroup
	mangaChan := make(chan *Manga, len(files))
	errChan := make(chan error, len(files))

	for _, f := range files {
		if f.IsDir() {
			wg.Add(1)
			go func(f os.FileInfo) {
				defer wg.Done()
				mangaPath := filepath.Join(l.Path, f.Name())
				manga, err := CreateManga(mangaPath)
				if err != nil {
					errChan <- fmt.Errorf("error loading manga from %s: %v", mangaPath, err)
					return
				}
				mangaChan <- manga
			}(f)
		}
	}

	go func() {
		wg.Wait()
		close(mangaChan)
		close(errChan)
	}()

	var newMangas []*Manga
	for manga := range mangaChan {
		newMangas = append(newMangas, manga)
	}

	// Update the library with new mangas
	l.Mangas = newMangas

	// Log any errors that occurred
	hadErrors := false
	for err := range errChan {
		log.Printf("Error loading manga: %v", err)
		hadErrors = true
	}

	// Save the current state
	if err := l.Save(); err != nil {
		log.Printf("Warning: failed to save library state: %v", err)
	}

	if hadErrors {
		return fmt.Errorf("some mangas failed to load (check logs for details)")
	}

	return nil
}

// AddManga adds a new manga to the library
func (l *Library) AddManga(name string, filePath string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.MangaExists(name) {
		return fmt.Errorf("manga '%s' already exists in the library", name)
	}

	mangaPath := filepath.Join(l.Path, name)
	if err := file.EnsureDir(mangaPath); err != nil {
		return fmt.Errorf("failed to create manga directory: %v", err)
	}

	// If filePath is a directory, copy its contents
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("error accessing source: %v", err)
	}

	if fileInfo.IsDir() {
		// Copy directory contents
		if err := file.CopyDirContents(filePath, mangaPath); err != nil {
			return fmt.Errorf("failed to copy directory contents: %v", err)
		}
	} else {
		// Copy single file
		destPath := filepath.Join(mangaPath, filepath.Base(filePath))
		if err := file.Copy(filePath, destPath); err != nil {
			return fmt.Errorf("failed to copy file: %v", err)
		}
	}

	manga, err := CreateManga(mangaPath)
	if err != nil {
		// Clean up if we failed to create the manga
		os.RemoveAll(mangaPath)
		return fmt.Errorf("failed to create manga: %v", err)
	}

	l.Mangas = append(l.Mangas, manga)

	// Save the updated library state
	if err := l.Save(); err != nil {
		log.Printf("Warning: failed to save library after adding manga: %v", err)
	}

	return nil
}

// MangaExists checks if a manga with the given name exists in the library
func (l *Library) MangaExists(name string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	for _, manga := range l.Mangas {
		if manga.Name == name {
			return true
		}
	}
	return false
}

// GetManga returns a manga by its name, or nil if not found
func (l *Library) GetManga(name string) *Manga {
	l.mu.RLock()
	defer l.mu.RUnlock()

	for _, manga := range l.Mangas {
		if manga.Name == name {
			return manga
		}
	}
	return nil
}

// RemoveManga removes a manga from the library
func (l *Library) RemoveManga(name string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	var newMangas []*Manga
	found := false

	for _, manga := range l.Mangas {
		if manga.Name == name {
			found = true
			// Remove the manga directory
			if err := os.RemoveAll(manga.Path); err != nil {
				return fmt.Errorf("failed to remove manga directory: %v", err)
			}
		} else {
			newMangas = append(newMangas, manga)
		}
	}

	if !found {
		return fmt.Errorf("manga '%s' not found in library", name)
	}

	l.Mangas = newMangas

	// Save the updated library state
	if err := l.Save(); err != nil {
		log.Printf("Warning: failed to save library after removing manga: %v", err)
	}

	return nil
}

// AddOnlineManga adds a new online manga to the library
func (l *Library) AddOnlineManga(manga *OnlineManga) error {
	log.Printf("[AddOnlineManga] Called with: %+v", manga)
	log.Printf("[AddOnlineManga] Authors type: %T, value: %+v", manga.Authors, manga.Authors)
	log.Printf("[AddOnlineManga] Artists type: %T, value: %+v", manga.Artists, manga.Artists)

	// Check if manga already exists (outside of write lock to avoid deadlock)
	l.mu.RLock()
	exists := false
	for _, existingManga := range l.OnlineMangas {
		if existingManga.ID == manga.ID {
			exists = true
			break
		}
	}
	l.mu.RUnlock()

	if exists {
		log.Printf("[AddOnlineManga] Manga already exists: %s", manga.ID)
		return fmt.Errorf("online manga with ID '%s' already exists in the library", manga.ID)
	}

	// Now acquire write lock to add the manga
	l.mu.Lock()
	defer l.mu.Unlock()

	l.OnlineMangas = append(l.OnlineMangas, manga)
	log.Printf("[AddOnlineManga] Appended manga. OnlineMangas now: %d", len(l.OnlineMangas))

	// Note: Save() is called asynchronously from the UI layer to avoid deadlocks
	log.Printf("[AddOnlineManga] Function completed successfully.")

	return nil
}

// OnlineMangaExists checks if an online manga with the given ID exists in the library
func (l *Library) OnlineMangaExists(id string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	for _, manga := range l.OnlineMangas {
		if manga.ID == id {
			return true
		}
	}
	return false
}

// GetOnlineManga returns an online manga by its ID, or nil if not found
func (l *Library) GetOnlineManga(id string) *OnlineManga {
	l.mu.RLock()
	defer l.mu.RUnlock()

	for _, manga := range l.OnlineMangas {
		if manga.ID == id {
			return manga
		}
	}
	return nil
}

// RemoveOnlineManga removes an online manga from the library
func (l *Library) RemoveOnlineManga(id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	for i, manga := range l.OnlineMangas {
		if manga.ID == id {
			l.OnlineMangas = append(l.OnlineMangas[:i], l.OnlineMangas[i+1:]...)

			// Save the updated library state
			if err := l.Save(); err != nil {
				log.Printf("Warning: failed to save library after removing online manga: %v", err)
			}

			return nil
		}
	}

	return fmt.Errorf("online manga with ID '%s' not found in library", id)
}

// Save saves the current library state to a file
func (l *Library) Save() error {
	log.Printf("[Library.Save] Called. Path: %s", l.Path)
	if l.Path == "" {
		log.Printf("[Library.Save] Library path not set!")
		return fmt.Errorf("library path not set")
	}

	statePath := filepath.Join(l.Path, libraryStateFile)
	log.Printf("[Library.Save] State path: %s", statePath)
	file, err := os.Create(statePath)
	if err != nil {
		log.Printf("[Library.Save] Failed to create file: %v", err)
		return fmt.Errorf("failed to create library state file: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	log.Printf("[Library.Save] Encoding library struct to JSON...")
	if err := encoder.Encode(l); err != nil {
		log.Printf("[Library.Save] Failed to encode: %v", err)
		return fmt.Errorf("failed to encode library state: %v", err)
	}
	log.Printf("[Library.Save] Encode successful.")

	return nil
}

// Load loads the library state from a file
func (l *Library) Load() error {
	if l.Path == "" {
		return fmt.Errorf("library path not set")
	}

	statePath := filepath.Join(l.Path, libraryStateFile)
	file, err := os.Open(statePath)
	if err != nil {
		if os.IsNotExist(err) {
			// No saved state, this is not an error
			return nil
		}
		return fmt.Errorf("failed to open library state file: %v", err)
	}
	defer file.Close()

	// Create a temporary library to load into
	tempLib := &Library{Path: l.Path}
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(tempLib); err != nil {
		return fmt.Errorf("failed to decode library state: %v", err)
	}

	// Update the current library with the loaded state
	l.Mangas = tempLib.Mangas
	l.OnlineMangas = tempLib.OnlineMangas

	// Verify that all manga directories still exist
	var validMangas []*Manga
	for _, manga := range l.Mangas {
		if _, err := os.Stat(manga.Path); err == nil {
			validMangas = append(validMangas, manga)
		} else {
			log.Printf("Warning: manga directory not found: %s", manga.Path)
		}
	}

	l.Mangas = validMangas

	// Save the cleaned-up library state
	if len(validMangas) != len(tempLib.Mangas) {
		if err := l.Save(); err != nil {
			log.Printf("Warning: failed to save cleaned library state: %v", err)
		}
	}

	return nil
}

func MangaTypeFromPath(path string) MangaType {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".zip", ".cbz":
		return MangaTypeArchive
	case ".pdf":
		return MangaTypePDF
	default:
		return MangaTypeFolder
	}
}
