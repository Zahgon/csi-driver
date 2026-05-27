package mock

import (
	"context"

	"github.com/hetznercloud/csi-driver/internal/csi"
	"github.com/hetznercloud/csi-driver/internal/volumes"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

type VolumeService struct {
	CreateFunc        func(ctx context.Context, opts volumes.CreateOpts) (*csi.Volume, error)
	GetServerByIDFunc func(ctx context.Context, id int) (*hcloud.Server, error)
	AllFunc           func(ctx context.Context) ([]*csi.Volume, error)
	GetByIDFunc       func(ctx context.Context, id int64) (*csi.Volume, error)
	GetByNameFunc     func(ctx context.Context, name string) (*csi.Volume, error)
	DeleteFunc        func(ctx context.Context, volume *csi.Volume) error
	AttachFunc        func(ctx context.Context, volume *csi.Volume, server *csi.Server) error
	DetachFunc        func(ctx context.Context, volume *csi.Volume, server *csi.Server) error
	ResizeFunc        func(ctx context.Context, volume *csi.Volume, size int) error
}

func (s *VolumeService) All(ctx context.Context) ([]*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *VolumeService) Create(ctx context.Context, opts volumes.CreateOpts) (*csi.Volume, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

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

func (s *VolumeService) Detach(ctx context.Context, volume *csi.Volume, server *csi.Server) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *VolumeService) Resize(ctx context.Context, volume *csi.Volume, size int) error {
	_ = "STUB: not implemented"
	return nil
}

type VolumeMountService struct {
	PublishFunc    func(targetPath string, devicePath string, opts volumes.MountOpts) error
	UnpublishFunc  func(targetPath string) error
	PathExistsFunc func(path string) (bool, error)
}

func (s *VolumeMountService) Publish(targetPath string, devicePath string, opts volumes.MountOpts) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *VolumeMountService) Unpublish(targetPath string) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *VolumeMountService) PathExists(path string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

type VolumeResizeService struct {
	ResizeFunc func(volumePath string) error
}

func (s *VolumeResizeService) Resize(volumePath string) error {
	_ = "STUB: not implemented"
	return nil
}

type VolumeStatsService struct {
	ByteFilesystemStatsFunc  func(volumePath string) (totalBytes int64, availableBytes int64, usedBytes int64, err error)
	INodeFilesystemStatsFunc func(volumePath string) (total int64, used int64, free int64, err error)
}

func (s *VolumeStatsService) ByteFilesystemStats(volumePath string) (totalBytes int64, availableBytes int64, usedBytes int64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

func (s *VolumeStatsService) INodeFilesystemStats(volumePath string) (total int64, used int64, free int64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}
