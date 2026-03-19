package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type ObjectStorage struct {
	provider string
	bucket   string
	config   map[string]string
}

func NewObjectStorage(provider, bucket string, config map[string]string) *ObjectStorage {
	return &ObjectStorage{provider: provider, bucket: bucket, config: config}
}

func (o *ObjectStorage) Upload(ctx context.Context, key string, data []byte) error {
	if o.provider == "local" {
		path := filepath.Join(o.config["path"], key)
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
		return os.WriteFile(path, data, 0644)
	}
	return fmt.Errorf("provider %s not implemented", o.provider)
}

func (o *ObjectStorage) Download(ctx context.Context, key string) ([]byte, error) {
	if o.provider == "local" {
		path := filepath.Join(o.config["path"], key)
		return os.ReadFile(path)
	}
	return nil, fmt.Errorf("provider %s not implemented", o.provider)
}

func (o *ObjectStorage) Delete(ctx context.Context, key string) error {
	if o.provider == "local" {
		path := filepath.Join(o.config["path"], key)
		return os.Remove(path)
	}
	return fmt.Errorf("provider %s not implemented", o.provider)
}
