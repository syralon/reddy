package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/redis/go-redis/v9"
	"github.com/syralon/reddy/internal/config"
	"github.com/syralon/reddy/internal/server/grpc"
	"github.com/syralon/reddy/internal/server/net"
	"github.com/syralon/reddy/pkg/conf"
	"github.com/syralon/reddy/pkg/framework"
	authorizepb "github.com/syralon/reddy/proto/reddy/authorize"
)

func newRedisClient() redis.UniversalClient {
	return redis.NewUniversalClient(&redis.UniversalOptions{Addrs: []string{"127.0.0.1:6379"}})
}

func newAuthorizeServiceClient() authorizepb.AuthorizeServiceClient {
	//TODO
	return nil
}

func newApp(
	ss *net.SkeletonServer,
	gs *grpc.SkeletonServer,
) *framework.App {
	return framework.New(ss, gs)
}

func main() {
	cfg, err := conf.Read[config.Config](context.Background())
	if err != nil {
		slog.Error(err.Error())
		os.Exit(1)
		return
	}
	app, release, err := initApp(cfg)
	if err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
	defer release()
	if err = app.Run(); err != nil {
		slog.Error(err.Error())
	}
}
