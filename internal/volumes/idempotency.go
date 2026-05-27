package volumes

import (
	"context"
	"log/slog"

	"github.com/hetznercloud/csi-driver/internal/csi"
)

// IdempotentService wraps a volume service and provides idempotency as required by the CSI spec.
type IdempotentService struct {
	logger        *slog.Logger
	volumeService Service
}

func NewIdempotentService(logger *slog.Logger, volumeService Service) *IdempotentService {
	_ = "STUB: not implemented"
	return nil
}

func (s *IdempotentService) Create(ctx context.Context, opts CreateOpts) (*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *IdempotentService) All(ctx context.Context) ([]*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *IdempotentService) GetByID(ctx context.Context, id int64) (*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *IdempotentService) GetByName(ctx context.Context, name string) (*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *IdempotentService) Delete(ctx context.Context, volume *csi.Volume) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *IdempotentService) Attach(ctx context.Context, volume *csi.Volume, server *csi.Server) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *IdempotentService) Detach(ctx context.Context, volume *csi.Volume, server *csi.Server) error {
	_ = "STUB: not implemented"
	return nil
}

// Volume is attached to another server

func (s *IdempotentService) Resize(ctx context.Context, volume *csi.Volume, size int) error {
	_ = "STUB: not implemented"
	return nil
}

// If a previous rescale attempt failed (rate limit, network connectivity, ...), the volume might already have the target size.
// In the Hetzner Cloud API, a resize must always be larger than the current size, so this
// would manifest as a "volume size is too small (invalid_input)" error.
