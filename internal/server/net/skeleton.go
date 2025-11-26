package net

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/syralon/reddy/internal/config"
	"github.com/syralon/reddy/internal/service/skeleton"
	"github.com/syralon/reddy/pkg/network"
	"github.com/syralon/reddy/proto/reddy/authorize"
	"github.com/xtaci/kcp-go/v5"
	"golang.org/x/crypto/pbkdf2"
)

const (
	RegistryTimeout = 30 * time.Second
)

var ErrUnsupportedProtocol = errors.New("unsupported protocol")

type SkeletonServer struct {
	*network.Server
	protocol string
	addr     string
}

func (s *SkeletonServer) Serve(ctx context.Context) error {
	slog.Info(fmt.Sprintf("%s server is listen on %s", s.protocol, s.addr))
	return s.Server.Serve(ctx)
}

func (s *SkeletonServer) Shutdown(ctx context.Context) error {
	slog.Info(fmt.Sprintf("%s server stopped", s.protocol))
	return s.Server.Shutdown(ctx)
}

func NewSkeletonServer(
	c *config.Config,
	redisClient redis.UniversalClient,
	ch *skeleton.ClientHandler,
	authClient authorize.AuthorizeServiceClient,
	holders []skeleton.WriterHolder,
) (*SkeletonServer, error) {
	rs := network.NewRedisResolveRegistry(redisClient, network.WithRedisTimeout(RegistryTimeout))
	var listener net.Listener
	var err error
	var enableWebsocket bool
	protocol := strings.ToLower(c.GetSkeleton().GetProtocol().Name())
	switch protocol {
	case "tcp", "udp":
		listener, err = (&net.ListenConfig{}).Listen(context.Background(), protocol, c.GetSkeleton().GetListen())
	case "kcp":
		var block kcp.BlockCrypt
		if c.GetSkeleton().GetEncrypt() != nil && c.GetSkeleton().GetEncrypt().GetSalt() != "" && c.GetSkeleton().GetEncrypt().GetPassword() != "" {
			key := pbkdf2.Key([]byte(c.GetSkeleton().GetEncrypt().GetPassword()), []byte(c.GetSkeleton().GetEncrypt().GetSalt()), 1024, 32, sha256.New) //nolint: mnd //
			block, err = kcp.NewAESBlockCrypt(key)
			if err != nil {
				return nil, err
			}
		}
		listener, err = kcp.ListenWithOptions(c.GetSkeleton().GetListen(), block, int(c.GetSkeleton().GetDataShards()), int(c.GetSkeleton().GetParityShards()))
	case "websocket":
		enableWebsocket = true
		listener, err = (&net.ListenConfig{}).Listen(context.Background(), "tcp", c.GetSkeleton().GetListen())
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedProtocol, c.GetSkeleton().GetProtocol())
	}
	if err != nil {
		return nil, err
	}

	srv := network.NewServer(
		listener,
		network.WithEndpoint(network.FigureOutListenOn(c.GetGrpc().GetListen())),
		network.WithIdentity(identityAuthorize(authClient, c.GetSkeleton().GetSkipAuthorize())),
		network.WithEnableWebsocket(enableWebsocket),
		network.WithTimeout(time.Minute),
		network.WithMaxConn(int(c.GetSkeleton().GetMaxConn())),
		network.WithRemoteServer(rs, rs, &dialer{}),
		network.WithClientHandler(ch),
		network.WithClientCallback(ch),
	)
	for _, h := range holders {
		h.SetWriter(srv)
	}
	return &SkeletonServer{Server: srv, protocol: protocol, addr: listener.Addr().String()}, nil
}
