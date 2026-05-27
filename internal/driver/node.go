package driver

import (
	"context"
	"log/slog"

	proto "github.com/container-storage-interface/spec/lib/go/csi"

	"github.com/hetznercloud/csi-driver/internal/volumes"
)

type NodeService struct {
	proto.UnimplementedNodeServer

	logger                   *slog.Logger
	serverID                 string
	serverLocation           string
	enableProvidedByTopology bool
	volumeMountService       volumes.MountService
	volumeResizeService      volumes.ResizeService
	volumeStatsService       volumes.StatsService
}

func NewNodeService(
	logger *slog.Logger,
	serverID string,
	serverLocation string,
	enableProvidedByTopology bool,
	volumeMountService volumes.MountService,
	volumeResizeService volumes.ResizeService,
	volumeStatsService volumes.StatsService,
) *NodeService {
	_ = "STUB: not implemented"
	return nil
}

const encryptionPassphraseKey = "encryption-passphrase"

func (s *NodeService) NodeStageVolume(_ context.Context, _ *proto.NodeStageVolumeRequest) (*proto.NodeStageVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *NodeService) NodeUnstageVolume(_ context.Context, _ *proto.NodeUnstageVolumeRequest) (*proto.NodeUnstageVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *NodeService) NodePublishVolume(_ context.Context, req *proto.NodePublishVolumeRequest) (*proto.NodePublishVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *NodeService) NodeUnpublishVolume(_ context.Context, req *proto.NodeUnpublishVolumeRequest) (*proto.NodeUnpublishVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *NodeService) NodeGetVolumeStats(_ context.Context, req *proto.NodeGetVolumeStatsRequest) (*proto.NodeGetVolumeStatsResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *NodeService) NodeGetCapabilities(_ context.Context, _ *proto.NodeGetCapabilitiesRequest) (*proto.NodeGetCapabilitiesResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *NodeService) NodeGetInfo(_ context.Context, _ *proto.NodeGetInfoRequest) (*proto.NodeGetInfoResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *NodeService) NodeExpandVolume(_ context.Context, req *proto.NodeExpandVolumeRequest) (*proto.NodeExpandVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
