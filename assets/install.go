package assets

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Install writes the CSS, fonts, and scripts into publicDir when they are not
// already on disk. A local checkout already has them. A Railpack image does not.
func Install(publicDir string, styles, extra fs.FS) error {
	marker := filepath.Join(publicDir, "static", "css", "base.css")
	if _, err := os.Stat(marker); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := copySuffix(styles, ".css", filepath.Join(publicDir, "static", "css")); err != nil {
		return err
	}
	if err := copyTree(extra, "static/fonts", filepath.Join(publicDir, "static", "fonts")); err != nil {
		return err
	}
	return copyTree(extra, "static/js", filepath.Join(publicDir, "static", "js"))
}

func copySuffix(files fs.FS, suffix, dest string) error {
	return fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, suffix) {
			return err
		}
		return copyFile(files, path, filepath.Join(dest, filepath.Base(path)))
	})
}

func copyTree(files fs.FS, root, dest string) error {
	return fs.WalkDir(files, root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		return copyFile(files, path, filepath.Join(dest, rel))
	})
}

func copyFile(files fs.FS, from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := files.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
