package dns

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const DefaultResolvConfPath = "/etc/resolv.conf"

type FileStorage struct {
	path string
}

func NewFileStorage(path string) *FileStorage {
	return &FileStorage{path: path}
}

func (s *FileStorage) Read(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read resolv.conf: %w", err)
	}

	return data, nil
}

func (s *FileStorage) Write(ctx context.Context, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	perm := os.FileMode(0o644)
	if info, err := os.Stat(s.path); err == nil {
		perm = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat resolv.conf: %w", err)
	}

	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".resolv.conf.*")
	if err != nil {
		return fmt.Errorf("create temporary resolv.conf: %w", err)
	}

	tmpPath := tmp.Name()
	closed := false
	defer func() {
		if !closed {
			_ = tmp.Close()
		}
		_ = os.Remove(tmpPath)
	}()

	if err := tmp.Chmod(perm); err != nil {
		return fmt.Errorf("chmod temporary resolv.conf: %w", err)
	}

	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("write temporary resolv.conf: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary resolv.conf: %w", err)
	}
	closed = true

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, s.path); err != nil {
		return fmt.Errorf("replace resolv.conf: %w", err)
	}

	return nil
}
