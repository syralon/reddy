package conf

import (
	"context"
	"io"
	"os"
	"time"
)

type Builder interface {
	Build(ctx context.Context, script string) (Driver, error)
}

type Driver interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Watch(ctx context.Context, key string, fn func(ctx context.Context, key string, data []byte) error) error
}

type localDriver struct{}

func (d *localDriver) Get(_ context.Context, key string) ([]byte, error) {
	return os.ReadFile(key)
}

func (d *localDriver) Watch(ctx context.Context, key string, fn func(ctx context.Context, key string, data []byte) error) error {
	file, err := os.OpenFile(key, os.O_RDONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
			data, err := io.ReadAll(file)
			if err != nil {
				return err
			}
			if err = fn(ctx, key, data); err != nil {
				return err
			}
		}
	}
}

type localDriverBuilder struct{}

func (b *localDriverBuilder) Build(ctx context.Context, script string) (Driver, error) {
	return LocalDriver, nil
}

var (
	LocalDriver        = &localDriver{}
	LocalDriverBuilder = &localDriverBuilder{}
)
