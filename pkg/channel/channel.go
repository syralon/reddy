package channel

import (
	"context"
	"errors"
	"sync"

	"github.com/redis/go-redis/v9"
)

type ChannelRegistry interface {
	Join(ctx context.Context, id, channel string) error
	Leave(ctx context.Context, id string) error
	Find(ctx context.Context, id string) (string, error)
	Members(ctx context.Context, channel string) ([]string, error)
}

type memoryChannelRegistry struct {
	lock     sync.RWMutex
	channels map[string]map[string]struct{}
	members  map[string]string
}

func NewMemoryChannelRegistry() ChannelRegistry {
	return &memoryChannelRegistry{
		channels: make(map[string]map[string]struct{}),
		members:  make(map[string]string),
	}
}

func (m *memoryChannelRegistry) Join(_ context.Context, id, channel string) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	old, ok := m.members[id]
	if ok && old != channel && m.channels[old] != nil {
		delete(m.channels[old], id)
	}
	if m.channels[channel] == nil {
		m.channels[channel] = make(map[string]struct{})
	}
	m.channels[channel][id] = struct{}{}
	m.members[id] = channel
	return nil
}

func (m *memoryChannelRegistry) Leave(_ context.Context, id string) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	channel, ok := m.members[id]
	if !ok {
		return nil
	}
	delete(m.members, id)
	if m.channels[channel] != nil {
		delete(m.channels[channel], id)
	}
	return nil
}

func (m *memoryChannelRegistry) Find(_ context.Context, id string) (string, error) {
	m.lock.RLock()
	defer m.lock.RUnlock()
	return m.members[id], nil
}

func (m *memoryChannelRegistry) Members(_ context.Context, channel string) ([]string, error) {
	m.lock.RLock()
	defer m.lock.RUnlock()
	members := make([]string, 0, len(m.channels[channel]))
	for id := range m.channels[channel] {
		members = append(members, id)
	}
	return members, nil
}

type redisChannelRegistry struct {
	client      redis.UniversalClient
	membersKey  string
	joinScript  *redis.Script
	leaveScript *redis.Script
}

func NewRedisChannelRegistry(client redis.UniversalClient) ChannelRegistry {
	return &redisChannelRegistry{
		client:     client,
		membersKey: "members",
		joinScript: redis.NewScript(`
			local membersKey = KEYS[1]
			local id = ARGV[1]
			local channel = ARGV[2]
			local oldChannel = redis.call("HGET", membersKey, id)
			if oldChannel and oldChannel ~= channel then
				redis.call("SREM", "channel:" .. oldChannel, id)
			end
			redis.call("SADD", "channel:" .. channel, id)
			redis.call("HSET", membersKey, id, channel)
			return 1
		`),
		leaveScript: redis.NewScript(`
			local membersKey = KEYS[1]
			local id = ARGV[1]
			local channel = redis.call("HGET", membersKey, id)
			if channel then
				redis.call("HDEL", membersKey, id)
				redis.call("SREM", "channel:" .. channel, id)
			end
			return 1
		`),
	}
}

func (r *redisChannelRegistry) Join(ctx context.Context, id, channel string) error {
	_, err := r.joinScript.Run(ctx, r.client, []string{r.membersKey}, id, channel).Result()
	return err
}

func (r *redisChannelRegistry) Leave(ctx context.Context, id string) error {
	_, err := r.leaveScript.Run(ctx, r.client, []string{r.membersKey}, id).Result()
	return err
}

func (r *redisChannelRegistry) Find(ctx context.Context, id string) (string, error) {
	val, err := r.client.HGet(ctx, r.membersKey, id).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return val, err
}

func (r *redisChannelRegistry) Members(ctx context.Context, channel string) ([]string, error) {
	key := "channel:" + channel
	members, err := r.client.SMembers(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return []string{}, nil
	}
	return members, err
}
