package sealed

import (
	"context"
	"syscall"
)

// mkfifo makes a FIFO at path, at 0600.
func mkfifo(path string) error { return syscall.Mkfifo(path, 0o600) }

// createUnnoted is Create for an app that notes its key nowhere.
func createUnnoted(f *KeyFile, ctx context.Context) error { return f.Create(ctx, nil) }
