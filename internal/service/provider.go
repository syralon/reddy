package service

import (
	"github.com/google/wire"
	"github.com/syralon/reddy/internal/service/skeleton"
)

var ProviderSet = wire.NewSet(
	skeleton.NewClientHandler,
	skeleton.NewService,
	skeleton.NewWriterHolders,
)
