package storage

import (
	"context"
	"io"
)

type Storage interface {
	Save(ctx context.Context, key string, src io.Reader) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

type PackageStorage interface {
	OpenPackageFile(ctx context.Context, key, name string) (io.ReadCloser, error)
}
