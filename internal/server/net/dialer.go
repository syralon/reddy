package net

import (
	"context"

	"github.com/syralon/reddy/pkg/network"
	skeletonpb "github.com/syralon/reddy/proto/reddy/skeleton"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type dialer struct {
	skeletonpb.ClientMapping
}

func (d *dialer) Dial(ctx context.Context, endpoint string) (network.Writer, error) {
	client, err := d.GetClient(ctx, endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return network.WriteFunc(func(ctx context.Context, to []string, data []byte) error {
		_, err = client.WriteTo(ctx, &skeletonpb.WriteToRequest{To: to, Data: data})
		return err
	}), nil
}
