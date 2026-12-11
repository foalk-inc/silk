<p align="center">
  <a href="https://udone.dev"><img src="site/logo.svg" alt="udone" width="300"></a>
</p>

<p align="center"><strong>Instant web apps. Just add code.</strong></p>

<p align="center">
  <a href="https://github.com/foalk-inc/udone/actions/workflows/ci.yml"><img src="https://github.com/foalk-inc/udone/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/foalk-inc/udone/releases/latest"><img src="https://img.shields.io/github/v/release/foalk-inc/udone" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/foalk-inc/udone" alt="MIT license"></a>
</p>

udone is a frontend toolchain without Node.js or `node_modules`, built on what browsers already provide: native ES modules and import maps. It is one binary with the Solid compiler built in. [Solid](https://www.solidjs.com/) 2.0 is the first target; [React](https://react.dev/) and [Preact](https://preactjs.com/) work too.

> **Status: preview.** Commands, flags and file formats may still change between 0.x releases; a change that breaks them raises the minor version.

## Install

```sh
curl -fsSL https://udone.dev/install.sh | sh        # macOS, Linux
irm https://udone.dev/install.ps1 | iex             # Windows (PowerShell)
```

The installer puts the binary from the [latest release](https://github.com/foalk-inc/udone/releases/latest) in `~/.udone/bin`, after checking it against the release's `SHA256SUMS`. `udone upgrade` updates it later.

## Quick start

```sh
udone new my-app        # -template react (default), preact or solid
cd my-app
udone dev               # http://127.0.0.1:5199/, edits apply as you save
udone build             # static files in dist/
```

`udone tidy` makes `package.json` and `js.lock` match what `src` imports.

- Docs: [docs.udone.dev](https://docs.udone.dev)
- Try it in the browser: [play.udone.dev](https://play.udone.dev)

## Developing udone

Requires Go 1.26.1 or later, and Rust 1.95 or later with the `wasm32-wasip1` target. Build the Solid compiler to WASM, then run an example app with it:

```sh
rustup toolchain install 1.95 --target wasm32-wasip1
cargo +1.95 build --release --target wasm32-wasip1
export UDONE_WASM=$PWD/target/wasm32-wasip1/release/udone-solid.wasm

go run ./cmd/udone dev examples/solid
```

Test, with the WASM built first (or downloaded from CI with `gh run download --name udone-solid.wasm --dir target/wasm32-wasip1/release`):

```sh
go test ./...
golangci-lint run   # CI uses v2.13.1
CARGO_TARGET_WASM32_WASIP1_RUNNER="go run github.com/tetratelabs/wazero/cmd/wazero run" \
  cargo +1.95 test --target wasm32-wasip1
```

On Windows without the MSVC Build Tools, build with MinGW `gcc` and the GNU toolchain (`1.95-x86_64-pc-windows-gnu`).

## License

[MIT](LICENSE)
