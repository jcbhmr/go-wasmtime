![🚧 Under construction 👷‍♂️](https://i.imgur.com/LEP2R3N.png)

# Wasmtime for Go

<table align=center><td>

```sh
go tool wasmtime --wasi cli ./awesome.wasm
```

</table>

_This is just the binaries. You might be looking for the [official Go bindings to the Wasmtime C API](https://pkg.go.dev/github.com/bytecodealliance/wasmtime-go/v44) instead._

## Installation

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=Go&logoColor=FFFFFF)

Wasmtime can be installed globally using `go install`.

```sh
go install go.jcbhmr.com/wasmtime/cmd/...
```

You can also use `go get -tool` to install Wasmtime locally.

```sh
go get -tool go.jcbhmr.com/wasmtime/cmd/...
```

### Supported platforms

- `android/amd64`
- `android/arm64`
- `linux/386`
- `linux/amd64`
- `linux/arm`
- `linux/arm64`
- `linux/riscv64`
- `linux/s390x`
- `darwin/amd64`
- `darwin/arm64`
- `windows/386`
- `windows/amd64`
- `windows/arm64`

## Usage

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=Go&logoColor=FFFFFF)
![Linux](https://img.shields.io/badge/Linux-222222?style=for-the-badge&logo=Linux&logoColor=FCC624)
![macOS](https://img.shields.io/badge/macOS-000000?style=for-the-badge&logo=macOS&logoColor=FFFFFF)

This module provides two binaries in the `cmd/` directory: `wasmtime` and `wasmtime-min`. You're probably most interested in `wasmtime`.

<div>Installed with <code>go install</code></div>

```sh
wasmtime --help
```

<div>Installed with <code>go get -tool</code></div>

```sh
go tool wasmtime --help
```

## Development

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=Go&logoColor=FFFFFF)

This project wraps the [Wasmtime release binaries](https://github.com/bytecodealliance/wasmtime/releases).

- `cmd/wasmtime` and `cmd/wasmtime-min` are Go binaries.
- Wasmtime provides precompiled binaries for various platforms.
- We download those binaries and package each separate one into its own Go module. This way when a user is on Windows x86-64, they only `go get` the `wasmtime-windows-amd64` and `wasmtime-min-windows-amd64` modules and not all the other platform binaries as well.
- Since `wasmtime` and `wasmtime-min` are nice neat standalone binaries, we don't need to worry about anything else.
- These binaries are too large to be stored on GitHub in a Git repository, so we generate them with `go generate` and ignore them with `.gitignore`.
- These too-large Go modules are then zipped up and stored on GitHub as release artifacts.
- We use ghmodproxy to point a custom Go module to a HTTPS Go module proxy that serves the release artifacts as Go modules.

