package storage

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type packageReadCloser struct {
	io.ReadCloser
	file *os.File
}

func (r *packageReadCloser) Close() error {
	err := r.ReadCloser.Close()
	if closeErr := r.file.Close(); err == nil {
		err = closeErr
	}
	return err
}

type Local struct {
	root string
}

func NewLocal(root string) *Local {
	return &Local{root: root}
}

func (s *Local) Save(ctx context.Context, key string, src io.Reader) error {
	path, err := s.path(key)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create storage directory: %w", err)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create storage file: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(file, src); err != nil {
		return fmt.Errorf("write storage file: %w", err)
	}

	return nil
}

func (s *Local) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	path, err := s.path(key)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open storage file: %w", err)
	}

	return file, nil
}

func (s *Local) OpenPackageFile(ctx context.Context, key, name string) (io.ReadCloser, error) {
	if name == "" ||
		strings.Contains(name, "\\") ||
		path.IsAbs(name) ||
		path.Clean(name) != name ||
		name == ".." ||
		strings.HasPrefix(name, "../") {
		return nil, fmt.Errorf("invalid package path")
	}

	filePath, err := s.path(key)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open package: %w", err)
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}

	zr, err := zip.NewReader(file, info.Size())
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("read package: %w", err)
	}

	for _, entry := range zr.File {
		if entry.Name != name {
			continue
		}

		if entry.FileInfo().IsDir() {
			break
		}

		src, err := entry.Open()
		if err != nil {
			file.Close()
			return nil, fmt.Errorf("open package entry: %w", err)
		}

		return &packageReadCloser{
			ReadCloser: src,
			file:       file,
		}, nil
	}

	file.Close()
	return nil, os.ErrNotExist
}

func (s *Local) Delete(ctx context.Context, key string) error {
	path, err := s.path(key)
	if err != nil {
		return err
	}

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete storage file: %w", err)
	}

	return nil
}

// Transform key into a safe disk path
func (s *Local) path(key string) (string, error) {
	if key == "" || filepath.IsAbs(key) || strings.Contains(key, "\\") {
		return "", fmt.Errorf("invalid storage key")
	}

	path := filepath.Join(s.root, filepath.Clean(key))
	rel, err := filepath.Rel(s.root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid storage key")
	}

	return path, nil
}
