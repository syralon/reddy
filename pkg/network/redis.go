package network

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisResolveRegistry struct {
	prefix  string
	timeout time.Duration
	client  redis.UniversalClient
}

type RedisResolveOption func(*RedisResolveRegistry)

func WithRedisTimeout(timeout time.Duration) RedisResolveOption {
	return func(r *RedisResolveRegistry) {
		r.timeout = timeout
	}
}

func WithRedisPrefix(prefix string) RedisResolveOption {
	return func(r *RedisResolveRegistry) {
		r.prefix = prefix
	}
}

func NewRedisResolveRegistry(client redis.UniversalClient, options ...RedisResolveOption) *RedisResolveRegistry {
	r := &RedisResolveRegistry{
		client: client,
	}
	for _, option := range options {
		option(r)
	}
	return r
}

func (r *RedisResolveRegistry) Resolve(ctx context.Context, ids []string) (map[string][]string, error) {
	keys := make([]string, 0, len(ids))
	for _, id := range ids {
		keys = append(keys, fmt.Sprintf("%sconnection:%s", r.prefix, id))
	}
	val, err := r.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	if len(val) != len(keys) {
		return nil, fmt.Errorf("expected %d keys, got %d", len(keys), len(val))
	}
	m := make(map[string][]string)
	for i := range val {
		endpoint := val[i].(string)
		m[endpoint] = append(m[endpoint], ids[i])
	}
	return m, nil
}

func (r *RedisResolveRegistry) Register(ctx context.Context, id string, endpoint string) error {
	key := fmt.Sprintf("%sconnection:%s", r.prefix, id)
	return r.client.Set(ctx, key, endpoint, r.timeout).Err()
}

func (r *RedisResolveRegistry) Remove(ctx context.Context, id string) error {
	key := fmt.Sprintf("%sconnection:%s", r.prefix, id)
	return r.client.Del(ctx, key).Err()
}
