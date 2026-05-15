//go:build generate

//go:generate wget https://github.com/bytecodealliance/wasmtime/releases/download/v36.0.9/wasmtime-v36.0.9-x86_64-musl.tar.xz
//go:generate tar -xJf wasmtime-v36.0.9-x86_64-musl.tar.xz
//go:generate rm wasmtime-v36.0.9-x86_64-musl.tar.xz
//go:generate mv wasmtime-v36.0.9-x86_64-musl/wasmtime wasmtime
//go:generate rm -rf wasmtime-v36.0.9-x86_64-musl

package wasmtime_linux_amd64
