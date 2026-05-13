package platformdirs

func UserCacheDir(name string, author string, version string) (string, error) {
	return userCacheDir(name, author, version)
}