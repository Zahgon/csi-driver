package volsrv

import (
	"context"
	"log/slog"

	"github.com/hetznercloud/csi-driver/internal/csi"
	"github.com/hetznercloud/csi-driver/internal/volumes"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

type VolumeService struct {
	logger *slog.Logger
	client *hcloud.Client
}

func NewVolumeService(logger *slog.Logger, client *hcloud.Client) *VolumeService {
	_ = "STUB: not implemented"
	return nil
}

func (s *VolumeService) All(ctx context.Context) ([]*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *VolumeService) Create(ctx context.Context, opts volumes.CreateOpts) (*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// fire and forget

func (s *VolumeService) GetByID(ctx context.Context, id int64) (*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *VolumeService) GetByName(ctx context.Context, name string) (*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *VolumeService) Delete(ctx context.Context, volume *csi.Volume) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *VolumeService) Attach(ctx context.Context, volume *csi.Volume, server *csi.Server) error {
	_ = "STUB: not implemented"
	return nil
}

// We know that the Attach action will take some time, so we wait 3 seconds before starting polling the action status. Within these 3 seconds the volume attach action may be already finished.

func (s *VolumeService) Detach(ctx context.Context, volume *csi.Volume, server *csi.Server) error {
	_ = "STUB: not implemented"
	return nil
}

// If a server is provided, only detach if the volume is actually attached
// to that server.

func (s *VolumeService) Resize(ctx context.Context, volume *csi.Volume, size int) error {
	_ = "STUB: not implemented"
	return nil
}
