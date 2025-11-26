package grpc

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/syralon/reddy/internal/config"
	"github.com/syralon/reddy/internal/service/skeleton"
	skeletonpb "github.com/syralon/reddy/proto/reddy/skeleton"
	"google.golang.org/grpc"
)

type SkeletonServer struct {
	server   *grpc.Server
	listener net.Listener
}

func (s *SkeletonServer) Serve(_ context.Context) error {
	slog.Info(fmt.Sprintf("grpc server is listen on %s", s.listener.Addr()))
	return s.server.Serve(s.listener)
}

func (s *SkeletonServer) Shutdown(_ context.Context) error {
	slog.Info("grpc server stopped")
	s.server.GracefulStop()
	return nil
}

func NewSkeletonServer(c *config.Config, ss *skeleton.Service) (*SkeletonServer, error) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", c.GetGrpc().GetListen())
	if err != nil {
		return nil, err
	}
	srv := grpc.NewServer()
	skeletonpb.RegisterSkeletonServiceServer(srv, ss)
	return &SkeletonServer{server: srv, listener: listener}, nil
}
