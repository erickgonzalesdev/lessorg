package wiki

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"go.laravel.com/crypt"

	"app/org"
)

var (
	mu      sync.Mutex
	current *org.Store
	opened  string
)

const (
	markerName = ".lessorg"
	keyName    = ".app_key"
)

// Directory is the org folder for this process. ORG_DIR wins. On Railway the
// mounted volume is next, then storage/org.
func Directory() string {
	if dir := os.Getenv("ORG_DIR"); dir != "" {
		return dir
	}
	if dir := os.Getenv("RAILWAY_VOLUME_MOUNT_PATH"); dir != "" {
		return dir
	}
	return "storage/org"
}

// Prepare creates dir, copies sample org files into an empty wiki once, and
// makes sure APP_KEY is set. A key generated here is stored in dir so the next
// boot on the same volume keeps the same cookies.
func Prepare(dir string, sample fs.FS) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := seed(dir, sample); err != nil {
		return err
	}
	return ensureKey(dir)
}

func seed(dir string, sample fs.FS) error {
	marker := filepath.Join(dir, markerName)
	if _, err := os.Stat(marker); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	found, err := hasOrg(dir)
	if err != nil {
		return err
	}
	if !found && sample != nil {
		if err := copySample(dir, sample); err != nil {
			return err
		}
	}
	return os.WriteFile(marker, []byte("ok\n"), 0o644)
}

func hasOrg(dir string) (bool, error) {
	found := false
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || found {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if path != dir && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".org") {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found, err
}

func copySample(dir string, sample fs.FS) error {
	return fs.WalkDir(sample, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".org") {
			return err
		}
		in, err := sample.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(filepath.Join(dir, filepath.Base(path)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

func ensureKey(dir string) error {
	if os.Getenv("APP_KEY") != "" {
		return nil
	}
	path := filepath.Join(dir, keyName)
	if raw, err := os.ReadFile(path); err == nil {
		if key := strings.TrimSpace(string(raw)); key != "" {
			return os.Setenv("APP_KEY", key)
		}
	}
	key := crypt.GenerateKey(crypt.AES256CBC)
	if err := os.WriteFile(path, []byte(key+"\n"), 0o600); err != nil {
		return err
	}
	return os.Setenv("APP_KEY", key)
}

// Store returns the org directory for this process.
func Store() (*org.Store, error) {
	abs, err := filepath.Abs(Directory())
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
