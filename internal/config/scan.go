package config

import (
	"os"
	"path/filepath"
	"runtime"
)

type Config struct {
	Name     string
	SrcPath  string // absolute path in cloned repo
	Platform string // "shared", "mac", "linux"
}

func Scan(repo *Repo) ([]Config, error) {
	platform := detectPlatform()
	var configs []Config

	for _, bucket := range []string{"shared", platform} {
		dir := filepath.Join(repo.Dir, "configs", bucket)
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, e := range entries {
			configs = append(configs, Config{
				Name:     e.Name(),
				SrcPath:  filepath.Join(dir, e.Name()),
				Platform: bucket,
			})
		}
	}

	return configs, nil
}

func detectPlatform() string {
	switch runtime.GOOS {
	case "darwin":
		return "mac"
	default:
		return "linux"
	}
}
