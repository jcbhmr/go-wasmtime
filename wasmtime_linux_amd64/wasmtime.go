package wasmtime_linux_amd64

import (
	_ "embed"
)

//go:embed wasmtime
var Wasmtime []byte
