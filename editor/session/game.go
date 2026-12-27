package session

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/fredrikkvalvik/gomeng/protocol"
)

// launcher builds and starts a game. Tests have one without a process.
type launcher interface {
	build(ctx context.Context) error
	// start runs the game until it ends or ctx is done, and tells it where the
	// editor listens. The channel gives the game's result once.
	start(ctx context.Context, address string) (<-chan error, error)
	// clean removes what build made.
	clean()
}

// project is a game's source directory.
type project struct {
	dir    string
	output string // a temporary directory for the binary
}

func (p *project) binary() string { return filepath.Join(p.output, "game") }

func (p *project) build(ctx context.Context) error {
	var err error
	if p.output, err = os.MkdirTemp("", "gomeng-editor-"); err != nil {
		return fmt.Errorf("build the game: %w", err)
	}
	cmd := exec.CommandContext(ctx, "go", "build", "-tags", "dev", "-o", p.binary(), ".")
	cmd.Dir = p.dir
	if out, err := cmd.CombinedOutput(); err != nil {
		if out = bytes.TrimSpace(out); len(out) > 0 {
			err = errors.New(string(out)) // the compiler says more than the exit status
		}
		return fmt.Errorf("build the game: %w", err)
	}
	return nil
}

func (p *project) start(ctx context.Context, address string) (<-chan error, error) {
	cmd := exec.CommandContext(ctx, p.binary())
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), protocol.AddressEnv+"="+address)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start the game: %w", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	return exited, nil
}

func (p *project) clean() {
	if p.output != "" {
		os.RemoveAll(p.output)
	}
}
