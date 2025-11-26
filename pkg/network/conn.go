package network

import (
	"context"
	"net"
)

type Conn interface {
	Read(ctx context.Context) ([]byte, error)
	Write(ctx context.Context, data []byte) error
	Close() error
	LocalAddr() net.Addr
	RemoteAddr() net.Addr
	Ping(ctx context.Context) error
}

type (
	Writer interface {
		WriteTo(ctx context.Context, to []string, data []byte) error
	}
	WriteFunc            func(ctx context.Context, to []string, data []byte) error
	RemoteClientResolver interface {
		Resolve(ctx context.Context, ids []string) (map[string][]string, error)
	}
	RemoteClientRegistry interface {
		Register(ctx context.Context, id string, endpoint string) error
		Remove(ctx context.Context, id string) error
	}
	RemoteClientDialer interface {
		Dial(ctx context.Context, endpoint string) (Writer, error)
	}
	RemoteClientDialFunc func(ctx context.Context, endpoint string) (Writer, error)
)

func (fn RemoteClientDialFunc) Dial(ctx context.Context, endpoint string) (Writer, error) {
	return fn(ctx, endpoint)
}

func (fn WriteFunc) WriteTo(ctx context.Context, to []string, data []byte) error {
	return fn(ctx, to, data)
}
