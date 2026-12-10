# Web

JavaScript workspace root for Esplanade's web presence. Package management uses
Yarn Classic (1.22.19) workspaces with the default node_modules linker.

## Layout

- `web/apps/*` — Next.js applications (e.g. `web/apps/landing`, `@esplanade/landing`)
- `web/packages/*` — shared React/TypeScript libraries (e.g. `web/packages/ui`, `@esplanade/ui`)

## Why Yarn Classic

- Yarn Classic's zero-config workspaces and the node_modules linker keep every
  toolchain (Next.js, TypeScript, editors) working without Plug'n'Play
  resolution shims.
- Yarn Classic does not support the `workspace:` protocol. Workspace
  dependencies therefore use version ranges — `"*"` resolves to the local
  workspace package.
- Workspace packages are `"private": true` (never published) and declare a
  placeholder `"version": "0.0.0"` so Classic's range resolution can match them.

## Node policy

- `engines.node` is `>=20.9.0` (the minimum for current Next.js releases).
- `.nvmrc` at the repo root pins the development version (`22.24.0`); run
  `nvm use` before installing.

## Lockfile

`yarn.lock` lives at the repo root and is committed. All workspaces share one
resolution graph; run installs from the repo root, never inside a workspace.

## Adding an app or package

1. Create `web/apps/<name>` (app) or `web/packages/<name>` (library) with a
   `package.json` named `@esplanade/<name>`, `"private": true`, and
   `"version": "0.0.0"`.
2. Run `yarn install` at the repo root — the new workspace is picked up
   automatically.
3. Depend on it from another workspace with
   `yarn workspace @esplanade/<consumer> add @esplanade/<name>`.

## Common commands

- `yarn install` — install everything, from the repo root
- `yarn dev` — run the landing app dev server (root script)
- `yarn build` — build the landing app (root script)
- `yarn workspace @esplanade/landing dev` — same, targeting a workspace directly
- `yarn workspace @esplanade/ui add clsx` — add a dependency to a workspace
