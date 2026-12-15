package main

import (
	"embed"
	"fmt"
	"os"

	laravel "go.laravel.com"

	"app/assets"
	"app/bootstrap"
	"app/wiki"
)

//go:embed design/*.css
var styles embed.FS

//go:embed static/fonts static/js
var site embed.FS

//go:embed storage/org/*.org
var sample embed.FS

func main() {
	if err := boot(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	laravel.Run(bootstrap.Options())
}

func boot() error {
	if err := assets.Install("public", styles, site); err != nil {
		return err
	}
	dir := wiki.Directory()
	if err := wiki.Prepare(dir, sample); err != nil {
		return err
	}
	if os.Getenv("RAILWAY_PROJECT_ID") != "" && os.Getenv("ORG_DIR") == "" && os.Getenv("RAILWAY_VOLUME_MOUNT_PATH") == "" {
		fmt.Fprintln(os.Stderr, "lessorg: no volume is mounted, so edits disappear on the next deploy. Mount a volume at /data.")
	}
	return nil
}
