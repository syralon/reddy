package skeleton

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
	"github.com/syralon/reddy/pkg/channel"
	"github.com/syralon/reddy/pkg/network"
	skeletonpb "github.com/syralon/reddy/proto/reddy/skeleton"
	"google.golang.org/protobuf/proto"
)

var ErrInvalidPacket = errors.New("invalid packet")

type ClientHandler struct {
	channels channel.ChannelRegistry

	w network.Writer
}

func NewClientHandler(client redis.UniversalClient) *ClientHandler {
	return &ClientHandler{channels: channel.NewRedisChannelRegistry(client)}
}

func (ch *ClientHandler) SetWriter(w network.Writer) {
	ch.w = w
}

func (ch *ClientHandler) Handle(ctx context.Context, w network.Writer, cc *network.Client, data []byte) error {
	common := new(skeletonpb.CommonPacket)
	if err := proto.Unmarshal(data, common); err != nil {
		return err
	}
	if common.GetFrom() != cc.ID() {
		common.From = cc.ID()
		var err error
		data, err = proto.Marshal(common)
		if err != nil {
			return err
		}
	}
	switch packet := common.GetPacket().(type) {
	case *skeletonpb.CommonPacket_Echo:
		return cc.Write(ctx, data)
	case *skeletonpb.CommonPacket_Channel:
		return ch.onChannel(ctx, w, cc.ID(), packet.Channel.GetChannel(), data)
	case *skeletonpb.CommonPacket_Frame:
		return ch.onFrame(ctx, w, cc.ID(), packet.Frame.GetFrame())
	case *skeletonpb.CommonPacket_Chat:
		return ch.onChat(ctx, w, cc.ID(), packet.Chat.GetType(), packet.Chat.GetTo(), data)
	default:
		return ErrInvalidPacket
	}
}

func (ch *ClientHandler) OnConnected(_ context.Context, _ *network.Client) {}

func (ch *ClientHandler) OnDisconnected(_ context.Context, _ *network.Client) {}

func (ch *ClientHandler) onFrame(ctx context.Context, w network.Writer, id string, data []byte) error {
	c, err := ch.channels.Find(ctx, id)
	if err != nil {
		return err
	}
	return ch.broadcast(ctx, w, c, data)
}

func (ch *ClientHandler) onChannel(ctx context.Context, w network.Writer, id, c string, data []byte) error {
	if err := ch.channels.Join(ctx, id, c); err != nil {
		return err
	}
	return ch.broadcast(ctx, w, c, data)
}

func (ch *ClientHandler) onChat(ctx context.Context, w network.Writer, id string, chatType skeletonpb.ChatType, to string, data []byte) error {
	switch chatType {
	case skeletonpb.ChatType_CHAT_TYPE_PRIVATE:
		return w.WriteTo(ctx, []string{to}, data)
	case skeletonpb.ChatType_CHAT_TYPE_GROUP:
		c, err := ch.channels.Find(ctx, id)
		if err != nil {
			return err
		}
		return ch.broadcast(ctx, w, c, data)
	default:
		return ErrInvalidPacket
	}
}

func (ch *ClientHandler) broadcast(ctx context.Context, w network.Writer, channel string, data []byte) error {
	to, err := ch.channels.Members(ctx, channel)
	if err != nil {
		return err
	}
	return w.WriteTo(ctx, to, data)
}
