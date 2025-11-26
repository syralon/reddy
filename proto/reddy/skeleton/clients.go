package skeleton

import (
	"context"
	"sync"

	"google.golang.org/grpc"
)

type ClientMapping struct {
	m sync.Map
}

func (c *ClientMapping) GetClient(_ context.Context, target string, options ...grpc.DialOption) (SkeletonServiceClient, error) {
	if val, ok := c.m.Load(target); ok {
		cc := val.(*grpc.ClientConn)
		cc.GetState()
		return NewSkeletonServiceClient(cc), nil
	}
	cc, err := grpc.NewClient(target, options...)
	if err != nil {
		return nil, err
	}

	if old, ok := c.m.Swap(target, cc); ok {
		_ = (old.(*grpc.ClientConn)).Close()
	}
	return NewSkeletonServiceClient(cc), nil
}
