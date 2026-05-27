package driver

import (
	"context"
	"log/slog"

	proto "github.com/container-storage-interface/spec/lib/go/csi"

	"github.com/hetznercloud/csi-driver/internal/volumes"
)

const (
	parameterKeyPVCName      = "csi.storage.k8s.io/pvc/name"
	parameterKeyPVCNamespace = "csi.storage.k8s.io/pvc/namespace"
	parameterKeyPVName       = "csi.storage.k8s.io/pv/name"
	parameterKeyLabels       = "labels"

	labelKeyPVCName      = "pvc-name"
	labelKeyPVCNamespace = "pvc-namespace"
	labelKeyPVName       = "pv-name"
	labelKeyManagedBy    = "managed-by"

	MaxLabelValueLength = 63
)

type ControllerService struct {
	proto.UnimplementedControllerServer

	logger                   *slog.Logger
	volumeService            volumes.Service
	location                 string
	enableProvidedByTopology bool
	extraVolumeLabels        map[string]string
}

func NewControllerService(
	logger *slog.Logger,
	volumeService volumes.Service,
	location string,
	enableProvidedByTopology bool,
	extraVolumeLabels map[string]string,
) *ControllerService {
	_ = "STUB: not implemented"
	return nil
}

func (s *ControllerService) CreateVolume(ctx context.Context, req *proto.CreateVolumeRequest) (*proto.CreateVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Check if ALL volume capabilities are supported.

// Take the location where to create the volume from the request's
// accessibility requirements, falling back to the location where the
// controller pod has been scheduled if no requirements have been provided.

// Validate all labels before sending to the API.

// Truncate label values to fit API requirements

// After truncation the first character might not be alphanumeric
// (e.g. a dash), which violates the label spec. Strip any
// leading non-alphanumeric characters.

// Create the volume. The service handles idempotency as required by the CSI spec.

//nolint:gocritic

func (s *ControllerService) DeleteVolume(ctx context.Context, req *proto.DeleteVolumeRequest) (*proto.DeleteVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *ControllerService) ControllerPublishVolume(ctx context.Context, req *proto.ControllerPublishVolumeRequest) (*proto.ControllerPublishVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *ControllerService) ControllerUnpublishVolume(ctx context.Context, req *proto.ControllerUnpublishVolumeRequest) (*proto.ControllerUnpublishVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Based on the spec it is save to assume that the call was successful if the volume is not found

func (s *ControllerService) ValidateVolumeCapabilities(ctx context.Context, req *proto.ValidateVolumeCapabilitiesRequest) (*proto.ValidateVolumeCapabilitiesResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *ControllerService) ListVolumes(ctx context.Context, req *proto.ListVolumesRequest) (*proto.ListVolumesResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *ControllerService) ControllerGetCapabilities(context.Context, *proto.ControllerGetCapabilitiesRequest) (*proto.ControllerGetCapabilitiesResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *ControllerService) ControllerExpandVolume(ctx context.Context, req *proto.ControllerExpandVolumeRequest) (*proto.ControllerExpandVolumeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:gocritic

//nolint:gocritic
