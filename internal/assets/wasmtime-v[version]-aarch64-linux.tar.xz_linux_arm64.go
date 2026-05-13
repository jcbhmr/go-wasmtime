package assets

import (
	_ "embed"
)

//go:embed "wasmtime-v[version]-aarch64-linux.tar.xz"
var Wasmtime_v_version__aarch64_linux_tar_xz []byte
