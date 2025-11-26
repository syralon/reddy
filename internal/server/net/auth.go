package net

import (
	"context"

	"github.com/syralon/reddy/pkg/network"
	authorizepb "github.com/syralon/reddy/proto/reddy/authorize"
	skeletonpb "github.com/syralon/reddy/proto/reddy/skeleton"
	"google.golang.org/protobuf/proto"
)

func identityAuthorize(authClient authorizepb.AuthorizeServiceClient, skip bool) func(ctx context.Context, conn network.Conn) (string, error) {
	return func(ctx context.Context, conn network.Conn) (string, error) {
		data, err := conn.Read(ctx)
		if err != nil {
			return "", err
		}
		p := &skeletonpb.IdentityPacket{}
		if err = proto.Unmarshal(data, p); err != nil {
			return "", err
		}
		if skip {
			return p.GetId(), nil
		}
		rsp, err := authClient.Authorize(ctx, &authorizepb.AuthorizeRequest{
			Token: p.GetToken(),
		})
		if err != nil {
			return "", err
		}
		return rsp.GetId(), nil
	}
}
