package config

import (
	"fmt"
	"os"
	"os/exec"
)

type Repo struct {
	Slug string // e.g. "arturcarvalho/debian-sandbox"
	Dir  string // temp dir where it's cloned
}

func CloneRepo(slug string) (*Repo, error) {
	url := fmt.Sprintf("https://github.com/%s.git", slug)

	dir, err := os.MkdirTemp("", "roost-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}

	cmd := exec.Command("git", "clone", "--depth=1", url, dir)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("clone %s: %w", url, err)
	}

	return &Repo{Slug: slug, Dir: dir}, nil
}

func (r *Repo) Cleanup() {
	os.RemoveAll(r.Dir)
}
