package volumes

import (
	"log/slog"

	"k8s.io/mount-utils"
)

const (
	DefaultFSType = "ext4"
	// XFSDefaultConfigPath is the oldest Linux Version available from `xfsprogs`. If this becomes unavailable, we need to increase it to the next lowest version and announce the change in the Release Notes.
	XFSDefaultConfigPath = "/usr/share/xfsprogs/mkfs/lts_4.19.conf"
)

// MountOpts specifies options for mounting a volume.
type MountOpts struct {
	BlockVolume          bool
	FSType               string
	Readonly             bool
	Additional           []string // Additional mount options/flags passed to /bin/mount
	EncryptionPassphrase string
	FsFormatOptions      string
}

// MountService mounts volumes.
type MountService interface {
	Publish(targetPath string, devicePath string, opts MountOpts) error
	Unpublish(targetPath string) error
	PathExists(path string) (bool, error)
}

// LinuxMountService mounts volumes on a Linux system.
type LinuxMountService struct {
	logger     *slog.Logger
	mounter    *mount.SafeFormatAndMount
	cryptSetup *CryptSetup
}

func NewLinuxMountService(logger *slog.Logger) *LinuxMountService {
	_ = "STUB: not implemented"
	return nil
}

func (s *LinuxMountService) Publish(targetPath string, devicePath string, opts MountOpts) error {
	_ = "STUB: not implemented"
	return nil
}

// BlockVolume is created without file system, setting a default does not make sense

func (s *LinuxMountService) Unpublish(targetPath string) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *LinuxMountService) PathExists(path string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}
