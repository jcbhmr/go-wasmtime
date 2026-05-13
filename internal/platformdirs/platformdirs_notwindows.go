//go:build !windows

package platformdirs

import (
	"os"
	"path/filepath"
)

func userCacheDir(name string, author string, version string) (string, error) {
	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	_ = author
	return filepath.Join(userCacheDir, name, version), nil
}
