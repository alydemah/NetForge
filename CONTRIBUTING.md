# Contributing to NetForge

Thanks for your interest in contributing to NetForge!

## Development Setup

1. Fork and clone the repository
2. Install dependencies:
   ```bash
   corepack enable
   pnpm install
   cd apps/api && go mod download
   ```
3. Start infrastructure:
   ```bash
   docker compose up -d postgres redis
   ```
4. Run the dev servers:
   ```bash
   pnpm dev
   ```

## Project Structure

This is a Turborepo monorepo with the following workspaces:

- `apps/web` — Vue 3 frontend
- `apps/api` — Go backend API
- `packages/shared-types` — TypeScript types shared between packages
- `packages/api-client` — TypeScript API client
- `packages/ui` — Shared Vue components

## Making Changes

1. Create a branch from `main`
2. Make your changes
3. Ensure the build passes: `pnpm build`
4. Ensure the backend compiles: `cd apps/api && go build ./...`
5. Submit a pull request

## Code Style

- **Go**: Follow standard Go conventions, `go fmt` and `go vet`
- **TypeScript/Vue**: Prettier formatting, ESLint rules
- **Commits**: Use conventional-style commit messages

## Reporting Bugs

Use the [bug report template](.github/ISSUE_TEMPLATE/bug_report.md) to file issues.
Include your OPNsense version and Docker version when applicable.
