package driver

import (
	"context"
	"log/slog"
	"sync"

	proto "github.com/container-storage-interface/spec/lib/go/csi"
)

type IdentityService struct {
	proto.UnimplementedIdentityServer

	logger *slog.Logger

	readyMu sync.RWMutex
	ready   bool
}

func NewIdentityService(logger *slog.Logger) *IdentityService {
	_ = "STUB: not implemented"
	return nil
}

func (s *IdentityService) SetReady(ready bool) { _ = "STUB: not implemented"; return }

func (s *IdentityService) isReady() bool { _ = "STUB: not implemented"; return false }

func (s *IdentityService) GetPluginInfo(context.Context, *proto.GetPluginInfoRequest) (*proto.GetPluginInfoResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *IdentityService) GetPluginCapabilities(context.Context, *proto.GetPluginCapabilitiesRequest) (*proto.GetPluginCapabilitiesResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *IdentityService) Probe(context.Context, *proto.ProbeRequest) (*proto.ProbeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
