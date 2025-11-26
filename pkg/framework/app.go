package framework

import (
	"context"
	"time"

	"golang.org/x/sync/errgroup"
)

type App struct {
	services []Service
}

func New(ss ...Service) *App {
	return &App{services: ss}
}

func (a *App) Add(s ...Service) *App {
	a.services = append(a.services, s...)
	return a
}

func (a *App) Run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var eg *errgroup.Group
	eg, ctx = errgroup.WithContext(ctx)
	for i := range a.services {
		eg.Go(a.run(ctx, a.services[i]))
	}
	defer a.stop()

	ech := make(chan error)
	select {
	case err := <-ech:
		return err
	case <-WaitSignal():
		return nil
	}
}

func (a *App) stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for i := len(a.services) - 1; i >= 0; i-- {
		a.services[i].Shutdown(ctx)
	}
}

func (a *App) run(ctx context.Context, s Service) func() error {
	return func() error { return s.Serve(ctx) }
}
