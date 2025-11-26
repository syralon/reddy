package channel

import (
	"context"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestChannelRegistry(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("environment variable `REDIS_ADDR` is not set")
		return
	}
	client := redis.NewUniversalClient(&redis.UniversalOptions{Addrs: []string{addr}})
	reg := NewRedisChannelRegistry(client)

	ctx := context.Background()

	t.Log(reg.Join(ctx, "1", "foo"))
	t.Log(reg.Join(ctx, "1", "bar"))
	t.Log(reg.Members(ctx, "foo"))
	t.Log(reg.Members(ctx, "bar"))
	t.Log(reg.Find(ctx, "1"))
	t.Log(reg.Leave(ctx, "1"))
}
