package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Provider defines the interface for file storage backends
type Provider interface {
	Save(ctx context.Context, filename string, reader io.Reader) (string, error)
	Get(ctx context.Context, path string) (io.ReadCloser, error)
	Delete(ctx context.Context, path string) error
}

// LocalStorage implements Provider using the local filesystem
type LocalStorage struct {
	BaseDir string
}

func NewLocalStorage(baseDir string) *LocalStorage {
	os.MkdirAll(baseDir, 0755)
	return &LocalStorage{BaseDir: baseDir}
}

func (s *LocalStorage) Save(ctx context.Context, filename string, reader io.Reader) (string, error) {
	fullPath := filepath.Join(s.BaseDir, filename)

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return "", err
	}

	dst, err := os.Create(fullPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, reader); err != nil {
		return "", err
	}

	return fullPath, nil
}

func (s *LocalStorage) Get(ctx context.Context, path string) (io.ReadCloser, error) {
	return os.Open(path)
}

func (s *LocalStorage) Delete(ctx context.Context, path string) error {
	return os.Remove(path)
}

// S3Storage is a placeholder for AWS S3 integration
type S3Storage struct {
	Bucket string
	Region string
	// s3Client *s3.Client
}

func NewS3Storage(bucket, region string) *S3Storage {
	return &S3Storage{Bucket: bucket, Region: region}
}

func (s *S3Storage) Save(ctx context.Context, filename string, reader io.Reader) (string, error) {
	return "", fmt.Errorf("S3 storage not fully implemented in this clone")
}

func (s *S3Storage) Get(ctx context.Context, path string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("S3 storage not fully implemented in this clone")
}

func (s *S3Storage) Delete(ctx context.Context, path string) error {
	return fmt.Errorf("S3 storage not fully implemented in this clone")
}
