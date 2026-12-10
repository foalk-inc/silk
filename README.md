<h1 align="center"><img src="site/logo.svg" alt="udone" width="300"></h1>

**Instant web apps. Just add code.** — A frontend toolchain with no Node.js.

udone is a tool for frontend development without Node.js or `node_modules`, built around what browsers already provide: native ES modules and import maps. [Solid](https://www.solidjs.com/) 2.0 is the first target; [React](https://react.dev/) and [Preact](https://preactjs.com/) work too (see [Frameworks](#frameworks)).

> **Status: preview.** Commands, flags and file formats may still change between 0.x releases; a change that breaks them raises the minor version.

## Install

```sh
curl -fsSL https://udone.dev/install.sh | sh        # macOS, Linux
irm https://udone.dev/install.ps1 | iex             # Windows (PowerShell)
```

The installer downloads the binary for your system from the [latest release](https://github.com/foalk-inc/udone/releases/latest), checks it against `SHA256SUMS`, and puts it in `~/.udone/bin`. It ends by printing the command that checks where the binary was built (`gh attestation verify`). `UDONE_VERSION=0.1.0` picks a version.

```sh
udone new my-app        # -template react (default), preact or solid
cd my-app
udone dev               # http://127.0.0.1:5199/
udone build             # static files in dist/
```

Docs: [docs.udone.dev](https://docs.udone.dev)

## Goals

- A single binary, with nothing else to install
- No Node.js, and no other JavaScript runtime
- No `node_modules`
- Serve what the browser understands as it is, wherever possible
- Versions change only when you update them explicitly

Specifications are recorded as ADRs in GitHub Discussions.

- [ADR 0001: Solid 2.0 and the official compiler (WASM)](https://github.com/foalk-inc/udone/discussions/1)
- [ADR 0002: `package.json` and `js.lock`](https://github.com/foalk-inc/udone/discussions/2)
- [ADR 0003: Unbundled delivery and import maps](https://github.com/foalk-inc/udone/discussions/3)
- [ADR 0004: HMR](https://github.com/foalk-inc/udone/discussions/4)
- [ADR 0005: Scope and acceptance criteria of the first release](https://github.com/foalk-inc/udone/discussions/5)

## Running it

| Path | Contents |
|---|---|
| `src/` | Solid transform and dependency resolution (Rust, built to WASM) |
| `cmd/udone/` | The command: flags, and which step runs for each subcommand (Go). The release builds the WASM into it |
| `cmd/udone-wasm/` | Browser WASM entrypoint (`GOOS=js GOARCH=wasm`) for the playground |
| `install/` | The installers udone.dev serves |
| `internal/` | The steps: `npm` (resolve, fetch), `importmap`, `tidy`, `build`, `dev` (server, HMR), `wasm` (runs the Rust helper), `jsx` (React and Preact TSX), `play` (playground HTML and import map builder), `scaffold` (templates for `new`) |
| `bench/` | Transform timing (Go) |
| `examples/` | Small apps to try it with: `solid` (the default), `react`, `preact` |
| `site/` | udone.dev, built with udone |
| `demos/` | The same task app in React, Solid and Preact, shown live on udone.dev under `/demo/` |
| `docs/` | docs.udone.dev, built with udone |
| `play/` | play.udone.dev, browser playground built with udone |

Requirements, for developing udone itself:

- Go 1.26.1 or later
- Rust 1.95 or later with the `wasm32-wasip1` target

```sh
rustup toolchain install 1.95 --target wasm32-wasip1
cargo +1.95 build --release --target wasm32-wasip1
export UDONE_WASM=$PWD/target/wasm32-wasip1/release/udone-solid.wasm

go run ./cmd/udone dev examples/solid
```

Open `http://127.0.0.1:5199/` to see the sample app. Edits under `examples/solid/src` are applied as you save; `examples/react` and `examples/preact` are the others. A build from source finds the Solid compiler through `-wasm` or `UDONE_WASM`; the release has it built in (copy it to `cmd/udone/embed/` to do the same).

Commands take the app directory last, the current directory by default, with flags before it: `udone dev -addr :3000 my-app`. The cache, in your user cache directory unless `-cache` or `UDONE_CACHE` says otherwise, is only for speed: locked packages that are already there are served locally, and the browser loads the rest from a CDN (jsDelivr by default, `-cdn` to change it), checking each file against the hashes in `js.importmap.json`.

`new DIR` writes an app from a template (`-template` picks `react`, the default, `preact` or `solid`) and adds its packages at their newest versions, as `tidy` does. Besides `dev` and `build` there is `tidy` (make `dependencies` in `package.json` match what `src` imports, then lock and record them: a package `js.lock` already holds keeps its version, a new one gets the newest). `tidy -u` resolves everything again, taking newer versions. `udone upgrade` replaces udone itself with the latest release, checked as the installer checks it. Versions published less than `-min-age` ago (default `24h`, `0` turns it off) are skipped. `dev` updates `js.importmap.json` by itself when you import something new from a declared package, but never touches `js.lock`; after changing `package.json`, run `tidy` and restart `dev`. `-v` also logs every request and fetched package.

On Windows without the MSVC Build Tools, you can build with MinGW `gcc` and the GNU toolchain (`1.95-x86_64-pc-windows-gnu`).

## Frameworks

The framework is the one `package.json` declares; declaring more than one is an error.

| Declared | TSX and JSX compiled by | HMR |
|---|---|---|
| `solid-js` | the official Solid compiler (WASM) | yes, keeping component state |
| `react` | esbuild, automatic JSX runtime | no: an edit reloads the page |
| `preact` | esbuild, automatic JSX runtime | no: an edit reloads the page |
| none | esbuild, types stripped only | no |

React is published as CommonJS only, which a browser cannot load as a module. With the `commonjs` plugin (`"udone": {"plugins": ["commonjs"]}` in `package.json`), a small loader runs these files in the browser as they are published: `tidy` records each CommonJS file with its hash and where each `require` in it leads, and the loader fetches the files from the CDN or the cache with that integrity and runs them. Nothing is converted. Without the plugin, a CommonJS package is an error that names it. With the `preact-compat` plugin instead, `react` and `react-dom` resolve to `preact/compat`, so code written for React runs on Preact with no CommonJS at all; `preact` must be declared. ES module packages, Preact and Solid included, are served as published, from the CDN or the cache.

`build` makes production output: TSX is compiled without dev checks and hot module code, your modules are bundled into one minified file per page, and the CSS under `src` is minified; other files are copied as they are. Packages use their production files, which `tidy` records in `js.importmap.json` next to the development ones (under `production`), and they are served as published, so they are not minified. With the `commonjs` plugin the loader gives the packages `NODE_ENV` `"production"` in `build` and `"development"` in `dev`. `build` also writes a `<link rel="modulepreload">` into `index.html` for every package file the page loads whatever it does (the ones static imports reach, never what only an `import()` reaches), with the hash the record holds. `tidy` records those package files under `preload`. Run `tidy` again after updating udone if `build` says the record does not cover an import.

With the `tailwind` plugin, `dev` and `build` compile the style sheets under `src` that `@import "tailwindcss"`, by running Tailwind's standalone executable of the version in `js.lock`. The first run downloads it into udone's cache (about 100 MB), and `js.importmap.json` pins its hash.

## Editors

`udone editor` lets your editor's TypeScript find the app's packages and their types, with no `node_modules`. It writes `tsconfig.json`, which maps each import to its type declarations in udone's cache. An editor that ships TypeScript, such as VS Code, needs nothing else.

`udone new` writes it too, and `udone tidy` keeps it up to date.

udone reads only `package.json`; `tsconfig.json` is its output for the editor. It holds paths of your machine, so keep it out of git, as the templates do, and run `udone editor` after a clone. TypeScript options, aliases among them, go in `package.json`. Each replaces udone's option of that name, except `paths`, whose entries are added:

```json
{
  "udone": {
    "compilerOptions": { "noUnusedLocals": true, "paths": { "@/*": ["./src/*"] } }
  }
}
```

udone does not overwrite a `tsconfig.json` it did not write: move its options to `package.json` and remove it.

A subpath you have not imported before, such as `hono/jwt`, gets its types the next time `udone editor` or `udone tidy` runs. A package without types of its own needs its `@types` package in `devDependencies`, as the React template does.

This works with TypeScript's own language servers: the one VS Code ships, TypeScript 7 (`tsgo`), and the one Zed runs. Deno's does not read `paths`, so if the Deno extension is on in VS Code, turn it off for the app with `"deno.enable": false` in `.vscode/settings.json`.

## Testing

The Go tests load the WASM, so build it first. To skip the Rust build, download one that CI built:

```sh
gh run download --name udone-solid.wasm --dir target/wasm32-wasip1/release
go test ./...
golangci-lint run   # CI uses v2.13.1
```

The Rust tests run as WASM, with wazero as the runner:

```sh
CARGO_TARGET_WASM32_WASIP1_RUNNER="go run github.com/tetratelabs/wazero/cmd/wazero run" \
  cargo +1.95 test --target wasm32-wasip1
```

## License

[MIT](LICENSE)
