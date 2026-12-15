package wiki

import (
	"os"
	"path/filepath"
	"sync"

	"app/org"
)

var (
	mu      sync.Mutex
	current *org.Store
	opened  string
)

// Store returns the org directory for this process. ORG_DIR overrides storage/org.
func Store() (*org.Store, error) {
	dir := os.Getenv("ORG_DIR")
	if dir == "" {
		dir = "storage/org"
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	if current != nil && opened == abs {
		return current, nil
	}
	store, err := org.Open(abs)
	if err != nil {
		return nil, err
	}
	current = store
	opened = abs
	return current, nil
}
