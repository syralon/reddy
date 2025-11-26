package network

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

type LocalClients struct {
	m sync.Map

	counter int32
}

func (c *LocalClients) New(ctx context.Context, id, endpoint string, conn Conn, options ...ClientOption) (*Client, error) {
	client := NewClient(id, conn, options...)
	old, ok := c.m.Swap(id, client)
	if ok {
		_ = old.(*Client).Close()
	}
	atomic.AddInt32(&c.counter, 1)
	return client, nil
}

func (c *LocalClients) Remove(ctx context.Context, id, uuid string) error {
	v, ok := c.m.Load(id)
	if !ok {
		return nil
	}
	client := v.(*Client)
	if client.uuid != uuid {
		return nil
	}
	atomic.AddInt32(&c.counter, -1)
	c.m.Delete(id)
	return client.Close()
}

func (c *LocalClients) WriteTo(ctx context.Context, ids []string, data []byte) []string {
	var notfound []string
	for _, id := range ids {
		v, ok := c.m.Load(id)
		if !ok {
			notfound = append(notfound, id)
			continue
		}
		client := v.(*Client)
		_ = client.Write(ctx, data) // TODO handle error
	}
	return notfound
}

func (c *LocalClients) Wait(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
			if atomic.LoadInt32(&c.counter) <= 0 {
				return nil
			}
		}
	}
}

func (c *LocalClients) WaitWithTimeout(ctx context.Context, timeout time.Duration) error {
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, timeout)
	defer cancel()
	return c.Wait(ctx)
}

func (c *LocalClients) Close() error {
	c.m.Range(func(_, value any) bool {
		_ = value.(*Client).Close()
		return true
	})
	return nil
}

type RemoteClients struct {
	Resolver RemoteClientResolver
	Registry RemoteClientRegistry
	Dialer   RemoteClientDialer
}

func (c *RemoteClients) WriteTo(ctx context.Context, ids []string, data []byte) error {
	endpoints, err := c.Resolver.Resolve(ctx, ids)
	if err != nil {
		return err
	}
	eg, ctx := errgroup.WithContext(ctx)
	eg.SetLimit(16)
	for endpoint, clientIDs := range endpoints {
		eg.Go(c.write(ctx, endpoint, clientIDs, data))
	}
	return eg.Wait()
}

func (c *RemoteClients) write(ctx context.Context, endpoint string, ids []string, data []byte) func() error {
	return func() error {
		w, err := c.Dialer.Dial(ctx, endpoint)
		if err != nil {
			return err
		}
		return w.WriteTo(ctx, ids, data)
	}
}

func (c *RemoteClients) refresh(ctx context.Context, done <-chan struct{}, id, endpoint string) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-done:
			return
		case <-time.After(30 * time.Second):
			_ = c.Registry.Register(ctx, id, endpoint)
		}
	}
}

type Clients struct {
	LocalClients
	*RemoteClients
}

func (c *Clients) WriteTo(ctx context.Context, ids []string, data []byte) error {
	notfound := c.LocalClients.WriteTo(ctx, ids, data)
	if len(notfound) == 0 || c.RemoteClients == nil {
		return nil
	}
	return c.RemoteClients.WriteTo(ctx, notfound, data)
}

func (c *Clients) New(ctx context.Context, id, endpoint string, conn Conn, options ...ClientOption) (*Client, error) {
	client, err := c.LocalClients.New(ctx, id, endpoint, conn, options...)
	if err != nil {
		return nil, err
	}
	if c.RemoteClients == nil {
		return client, nil
	}
	if err = c.Registry.Register(ctx, id, endpoint); err != nil {
		return nil, err
	}
	go c.refresh(ctx, client.Done(), id, endpoint)
	return client, nil
}

func (c *Clients) Remove(ctx context.Context, id, uuid string) error {
	if err := c.LocalClients.Remove(ctx, id, uuid); err != nil {
		return err
	}
	if c.RemoteClients == nil {
		return nil
	}
	return c.Registry.Remove(ctx, id)
}
