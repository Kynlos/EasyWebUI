package storage

import (
	"context"
	"fmt"
	"io"
)

// GoogleDriveStorage is a placeholder for Google Drive integration
type GoogleDriveStorage struct {
	// client *drive.Service
}

func NewGoogleDriveStorage() *GoogleDriveStorage {
	return &GoogleDriveStorage{}
}

func (s *GoogleDriveStorage) Save(ctx context.Context, filename string, reader io.Reader) (string, error) {
	return "", fmt.Errorf("Google Drive storage not fully implemented in this clone")
}

func (s *GoogleDriveStorage) Get(ctx context.Context, path string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("Google Drive storage not fully implemented in this clone")
}

func (s *GoogleDriveStorage) Delete(ctx context.Context, path string) error {
	return fmt.Errorf("Google Drive storage not fully implemented in this clone")
}

// OneDriveStorage is a placeholder for Microsoft OneDrive integration
type OneDriveStorage struct {
	// client *msgraph.Client
}

func NewOneDriveStorage() *OneDriveStorage {
	return &OneDriveStorage{}
}

func (s *OneDriveStorage) Save(ctx context.Context, filename string, reader io.Reader) (string, error) {
	return "", fmt.Errorf("OneDrive storage not fully implemented in this clone")
}

func (s *OneDriveStorage) Get(ctx context.Context, path string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("OneDrive storage not fully implemented in this clone")
}

func (s *OneDriveStorage) Delete(ctx context.Context, path string) error {
	return fmt.Errorf("OneDrive storage not fully implemented in this clone")
}
