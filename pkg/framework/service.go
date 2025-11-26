package framework

import "context"

type Service interface {
	Serve(ctx context.Context) error
	Shutdown(ctx context.Context) error
}
