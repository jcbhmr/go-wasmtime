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
	return filepath.Join(userCacheDir, author, name, "Cache", version), nil
}
