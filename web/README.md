# Web

JavaScript packages for Esplanade, managed with Yarn Classic (1.22.19) workspaces.
The workspace root is the repository root (`package.json` there declares the globs).

## Requirements

- Node 22 — the exact version is pinned in `/.nvmrc` at the repo root.
- Yarn Classic 1.22.19 (`packageManager` in the root `package.json`).

## Layout

- `web/apps/*` — Next.js applications (e.g. the landing page).
- `web/packages/*` — shared React/TypeScript libraries consumed by the apps.

## Commands

Run these from the repository root:

```sh
yarn install                     # install everything, hoisted to the root
yarn workspace <name> <script>   # e.g. yarn workspace @esplanade/landing dev
```

## Adding a package

- New app: create `web/apps/<name>/` with its own `package.json`; it is picked up
  by the workspace globs automatically.
- New shared module: create `web/packages/<name>/` the same way, and depend on it
  from an app with `"@esplanade/<name>": "*"` (Yarn Classic has no `workspace:`
  protocol).

`yarn.lock` at the repository root is the single source of truth for dependency
versions; commit it whenever `yarn install` changes it.
