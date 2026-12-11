//go:build !darwin

package update

import (
	"context"
	"errors"
)

// Installing in place is only done on a Mac; elsewhere the app links to the
// release page.

func CanInstall() bool { return false }

func Download(ctx context.Context, rel Release, progress func(done, total int64)) error {
	return errors.ErrUnsupported
}

func Staged() (string, bool) { return "", false }

func RestartWhenQuit() error { return errors.ErrUnsupported }

func ApplyStaged() bool { return false }

func CleanInstallers(ctx context.Context) (int, error) { return 0, nil }
