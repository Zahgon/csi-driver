package volumes

import (
	"log/slog"

	"k8s.io/mount-utils"
)

// ResizeService resizes volumes.
type ResizeService interface {
	Resize(volumePath string) error
}

// LinuxResizeService resizes volumes on a Linux system.
type LinuxResizeService struct {
	logger     *slog.Logger
	resizer    *mount.ResizeFs
	cryptSetup *CryptSetup
}

func NewLinuxResizeService(logger *slog.Logger) *LinuxResizeService {
	_ = "STUB: not implemented"
	return nil
}

func (l *LinuxResizeService) Resize(volumePath string) error { _ = "STUB: not implemented"; return nil }
