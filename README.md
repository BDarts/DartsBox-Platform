# DartsBox Platform

The repository contains the Laravel Go platform and its Fumadocs documentation app. Accounts, Developers, and the API run from the root Dockerfile on port `8080`. Fumadocs lives under [`docs/`](docs/), builds from that directory's Docker context, and runs as a separate Next.js container on port `3000`.

## Local checks

```sh
go test ./...
go vet ./...
go build ./...
npm ci
npm run types:check
npm run build
npm run openapi:lint
```

Check Fumadocs from its subdirectory:

```sh
cd docs
npm ci
npm run types:check
npm run build
```

## Deployment

Deploy the root Dockerfile for the Laravel Go service. Deploy `docs/Dockerfile` with `docs/` as the build context for Fumadocs. Keep the containers separate; the Docs app needs no platform database, `APP_KEY`, or Rauthy client secrets.

Set `NEXT_PUBLIC_MEILISEARCH_HOST` and `NEXT_PUBLIC_MEILISEARCH_SEARCH_KEY` as build arguments only when browser search is enabled. `MEILISEARCH_ADMIN_KEY` is only for optional index synchronization and must not be passed as a Docker build argument.

See [`deploy/README.md`](deploy/README.md) for platform operations and [`docs/README.md`](docs/README.md) for Fumadocs-specific setup.
