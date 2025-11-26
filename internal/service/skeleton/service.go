package skeleton

import (
	"context"

	"github.com/syralon/reddy/pkg/network"
	skeletonpb "github.com/syralon/reddy/proto/reddy/skeleton"
)

type Service struct {
	w network.Writer

	skeletonpb.UnimplementedSkeletonServiceServer
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) SetWriter(w network.Writer) {
	s.w = w
}

func (s *Service) WriteTo(ctx context.Context, in *skeletonpb.WriteToRequest) (*skeletonpb.WriteToResponse, error) {
	err := s.w.WriteTo(ctx, in.GetTo(), in.GetData())
	if err != nil {
		return nil, err
	}
	return &skeletonpb.WriteToResponse{}, nil
}
