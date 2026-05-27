package volumes

import (
	"context"
	"log/slog"
)

const cryptsetupExecuable = "cryptsetup"

type CryptSetup struct {
	logger *slog.Logger
}

func NewCryptSetup(logger *slog.Logger) *CryptSetup { _ = "STUB: not implemented"; return nil }

func (cs *CryptSetup) IsActive(luksDeviceName string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (cs *CryptSetup) Format(devicePath string, passphrase string) error {
	_ = "STUB: not implemented"
	return nil
}

func (cs *CryptSetup) Open(devicePath string, luksDeviceName string, passphrase string) error {
	_ = "STUB: not implemented"
	return nil
}

func (cs *CryptSetup) Close(luksDeviceName string) error { _ = "STUB: not implemented"; return nil }

func (cs *CryptSetup) Resize(luksDeviceName string) error { _ = "STUB: not implemented"; return nil }

func GenerateLUKSDeviceName(devicePath string) string { _ = "STUB: not implemented"; return "" }

func GenerateLUKSDevicePath(luksDeviceName string) string { _ = "STUB: not implemented"; return "" }

func command(ctx context.Context, name string, args ...string) (string, int, error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

func commandWithStdin(ctx context.Context, stdin string, name string, args ...string) (string, int, error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}
