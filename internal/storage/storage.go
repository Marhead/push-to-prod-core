package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var (
	ErrTooLarge = errors.New("file exceeds max size")
	ErrEmpty    = errors.New("file is empty")
)

type SaveResult struct {
	SizeBytes int64
	SHA256    string
}

type Storage interface {
	Save(ctx context.Context, key string, src io.Reader, maxBytes int64) (SaveResult, error)
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

type LocalStorage struct {
	root string
}

func NewLocalStorage(root string) (*LocalStorage, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create storage root: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".tmp"), 0o755); err != nil {
		return nil, fmt.Errorf("create storage tmp: %w", err)
	}
	return &LocalStorage{root: root}, nil
}

func (l *LocalStorage) Root() string { return l.root }

func (l *LocalStorage) Save(ctx context.Context, key string, src io.Reader, maxBytes int64) (SaveResult, error) {
	tmpFile, err := os.CreateTemp(filepath.Join(l.root, ".tmp"), "upload-*")
	if err != nil {
		return SaveResult{}, fmt.Errorf("create temp: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = os.Remove(tmpPath)
	}()

	h := sha256.New()
	mw := io.MultiWriter(tmpFile, h)

	// LimitReader to maxBytes+1 so we can detect overflow
	limited := io.LimitReader(src, maxBytes+1)
	n, copyErr := io.Copy(mw, limited)
	closeErr := tmpFile.Close()
	if copyErr != nil {
		return SaveResult{}, copyErr
	}
	if closeErr != nil {
		return SaveResult{}, fmt.Errorf("close temp: %w", closeErr)
	}
	if n == 0 {
		return SaveResult{}, ErrEmpty
	}
	if n > maxBytes {
		return SaveResult{}, ErrTooLarge
	}

	finalPath := filepath.Join(l.root, key)
	if err := os.MkdirAll(filepath.Dir(finalPath), 0o755); err != nil {
		return SaveResult{}, fmt.Errorf("create dir: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return SaveResult{}, fmt.Errorf("rename: %w", err)
	}

	return SaveResult{
		SizeBytes: n,
		SHA256:    hex.EncodeToString(h.Sum(nil)),
	}, nil
}

func (l *LocalStorage) Open(_ context.Context, key string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(l.root, key))
}

func (l *LocalStorage) Delete(_ context.Context, key string) error {
	err := os.Remove(filepath.Join(l.root, key))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
