package server

import (
	"github.com/google/wire"
	"github.com/syralon/reddy/internal/server/grpc"
	"github.com/syralon/reddy/internal/server/net"
)

var ProviderSet = wire.NewSet(
	net.NewSkeletonServer,
	grpc.NewSkeletonServer,
)
