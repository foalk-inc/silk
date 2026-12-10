# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `react-refresh` plugin: edits to React components keep their state in `dev`. The `react` template turns it on.
- Types in your editor: `tidy` and `new` link the app's `node_modules` to the packages in the cache and write its `tsconfig.json`. Put TypeScript options in `package.json`, under `udone.compilerOptions`. The `react` template declares `@types/react` and `@types/react-dom`.
- `tailwind` plugin: `dev` and `build` compile Tailwind CSS 4 with Tailwind's standalone executable, without Node.js. A style sheet that imports Tailwind without the plugin is now an error.

### Changed

- The cache keeps unpacked packages in a new place. Run `udone tidy` once in each app; until then `dev` loads its packages from the CDN.

## [v0.3.0] - 2026-12-10

### Added

- `udone upgrade` replaces udone with the latest release, or the one `UDONE_VERSION` names.

### Changed

- **Breaking:** `udone update` is now `udone tidy -u`.

### Fixed

- The installers no longer stop when `gh` is installed but not logged in. They check the checksum, and print the command that verifies where the binary was built.

## [v0.2.0] - 2026-12-10

### Added

- Packages whose entry only re-exports, such as icon libraries, load just what the app imports.
- `tidy`, `dev` and `build` warn when the way a package is imported makes the page load all of it. `dev` says it in the browser console too.

### Fixed

- Packages whose relative imports leave out the extension, such as Radix, now load.

## [v0.1.1] - 2026-12-10

### Fixed

- `new` and `tidy` work on Windows when the app and the cache are on different drives.

## [v0.1.0] - 2026-12-10

### Added

- First release: one binary that makes, serves and builds React, Preact and Solid apps without Node.js.
