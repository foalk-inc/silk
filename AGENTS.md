# Notes for working on udone

## Docs about unreleased features

The docs can be published before the feature they describe is released. Give
such a passage the version it will come in:

```tsx
<p data-since="0.3.0">…</p>
```

A whole new page takes `since: "0.3.0"` in `docs/src/pages.tsx` instead. Both
show once that version is the latest release (see `docs/src/release.ts`). If
the release gets another number, change them.

## Publishing the sites

Merging to `main` does not publish udone.dev or docs.udone.dev. Pushing a
`site-` tag, named by the date, on a commit of `main` does:

```sh
git tag -m "Publish the sites" site-2026-12-10
git push origin site-2026-12-10
```

A second one on the same day is `site-2026-12-10.2`. Releases of udone itself
have `v*` tags and publish no site.

The installers (`install/`) are served from udone.dev, so a fix to them needs
publishing too.
