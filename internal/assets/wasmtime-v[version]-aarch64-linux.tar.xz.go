package assets

//go:generate go tool wget-vars -output-document "wasmtime-v[version]-aarch64-linux.tar.xz" "https://github.com/bytecodealliance/wasmtime/releases/download/v%{version_build_trimmed}/wasmtime-v%{version_build_trimmed}-aarch64-linux.tar.xz"
