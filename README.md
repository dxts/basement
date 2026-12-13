<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="desktop/ui/src/assets/logo_light.svg">
    <img alt="Cloudreve" src="desktop/ui/src/assets/logo.svg" width="380">
  </picture>
</p>
<h3 align="center">basement</h3>
<h4 align="center">Self-hosted personal data management platform.</h4>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-blue" alt="GPL-3.0"></a>
</p>

**basement** is a self-hosted, personal data management platform. It is derived from Cloudreve: the code came through the community fork [Dvorinka/cloudreve](https://github.com/Dvorinka/cloudreve), which is itself a fork of [cloudreve/cloudreve](https://github.com/cloudreve/cloudreve). basement has deviated from upstream and no longer syncs from it. Its focus is personal and homelab use. The project lives at [dxts/basement](https://github.com/dxts/basement).

> All original work is by the Cloudreve authors (cloudreve.org) and the contributors of the community fork.
> See [NOTICE](NOTICE) for attribution.

## Downloads

basement has no prebuilt releases or container images yet. Build it from source: see [Build from source](#build-from-source).

## Direction

basement is free software. It has no paid or "Pro" tier, and none is planned.

Its focus is changing from a file drive to a personal data management platform: one self-hosted place for your data, or your family's, extended over time to more kinds of data than files. Two things are planned. Neither exists yet.

- **Planned next:** sync and backup of your email.
- **Also planned:** more automatic organisation and management of your data, by plugging in an AI model to help with categorising, labelling and clean-up.

## Inherited from the community fork

- **Security hardening on top of upstream's fixes.** OAuth public clients no longer ship hardcoded
  secrets (PKCE only, per RFC 8252); SSRF validation on remote-download URLs; delegated-admin access
  is audit-logged; auth endpoints are rate-limited; the downloader layer was reviewed for process
  execution and path-safety.
- **One monorepo.** Backend + frontend + desktop + Android live here; no submodules.
- **Tests and CI.** GitHub Actions run backend tests, frontend typecheck/build, and the
  desktop matrix (Windows/macOS/Linux) on every PR.

## Repository layout

```
.                    Go backend — Gin + ent ORM (SQLite/MySQL/PostgreSQL)
frontend/            Web SPA — React + TypeScript + Vite + MUI (vendored, no submodule)
desktop/             Desktop client — Tauri/Rust sync engine (Windows cfapi, Linux FUSE;
                     macOS hydration on the roadmap)
android/             Native Android client — Kotlin + Jetpack Compose (v1.1.0 shipped)
cli/                 Terminal client — TypeScript CLI on @cloudreve/sdk (vendored from
                     cloudreve/cli; build with `bun install && bun run build`, binary: `cr`)
docs/                Documentation site — VitePress, EN + ZH (vendored from cloudreve/docs;
                     `npm ci && npm run dev`, build with `npm run build`)
.github/workflows/   CI (backend, frontend, desktop matrix) + release pipeline
```

## Features

- Storage providers: local, remote node, S3-compatible, OneDrive, OSS, COS, Qiniu, Upyun, KS3, OBS.
- Direct upload/download between client and storage; chunked, resumable, parallel uploads.
- Remote download: aria2, qBittorrent, **and yt-dlp** providers, multi-node with per-node settings,
  group-level concurrent/size quotas.
- Share links with expiration — plus fork additions: upload-only drop boxes, edit-in-place,
  preview-only mode, anonymous upload, IP-restricted views.
- Archive compress/extract, media metadata extraction, metadata/tag search.
- WebDAV across all storage providers (read-only group enforcement fixed in this fork).
- Agents (MCP): authenticated streamable HTTP at `POST /api/v4/mcp`. Tokens are created
  under Settings → Agents or Connect → MCP and act as that user.
- SSO: generic OIDC inbound consumer (auth-code + nonce, JWKS-verified, auto-provisioning),
  OAuth public clients with PKCE, passkeys, TOTP 2FA.
- Multi-user, multi-group; admin task list with CIDR-capable creator-IP filtering; per-user trash
  retention; per-group remote-download quotas.
- Preview: image (progressive thumbnail→full-res), video, audio, ePub, Markdown, diagrams,
  Office documents (WOPI), 3D models.
- PWA, dark mode, i18n (en-US, zh-CN, and more), theme customization, custom HTML injection.
- Desktop client: on-demand placeholder sync (Windows cfapi, Linux FUSE), FileCloud-style share
  dialog from the Explorer right-click menu, in-app self-updates.
- Server self-update: admins can upgrade in place from the dashboard.

## Agents (MCP)

Cloudreve exposes the signed-in user's files to MCP clients (Cursor and others) at
`POST /api/v4/mcp`. Create a token in **Settings → Agents** or **Connect → MCP**. The
secret is shown once. It lasts 30 days, can be revoked from the same page, and stops
working if the password changes. The page also copies a client config:

```json
{
  "mcpServers": {
    "cloudreve": {
      "type": "http",
      "url": "https://your-site.example/api/v4/mcp",
      "headers": { "Authorization": "Bearer TOKEN" }
    }
  }
}
```

The token can read, change, and share that user's files. Paths look like `cloudreve://my`
and `cloudreve://trash`. OAuth tokens need `Files.Read` / `Files.Write` and
`Shares.Read` / `Shares.Write`. Details: [docs/en/usage/mcp.md](docs/en/usage/mcp.md).

## Build from source

Prereqs: Go ≥ 1.24, Node ≥ 20 + Yarn, (desktop) Rust + platform Tauri deps.

```bash
# Frontend
cd frontend && yarn install
NODE_OPTIONS=--max-old-space-size=6144 yarn build   # emits build/ consumed by the Go embed

# Backend (repo root) — the binary serves frontend + API on :5212
go build -o cloudreve .
./cloudreve
```

Desktop client: see `desktop/CLAUDE.md` (`cargo tauri build`, Windows-first; other platforms WIP).

## Development

```bash
go build ./... && go vet ./... && go test ./...          # backend gate
cd frontend && yarn tsc --noEmit && yarn build           # frontend gate
```

`docker-compose.dev.yml` brings up postgres + redis + a source-built backend; `yarn dev` gives
frontend hot reload. PRs land via feature branches — never push to `main` — and must pass all CI
jobs before merge.

## Status scorecard

| Area | State |
|---|---|
| Backend / frontend | Stable — 4.20.x line, all CI green |
| Code health | desloppify strict score 77.1 (was 18.9); 73 review items dispositioned |
| Desktop client | Shipped for Windows (cfapi sync + Explorer share menu) and Linux (FUSE hydration); in-app updater live |
| Android client | v1.1.0 |
| Pro-free features | Share collaboration ✓, OIDC SSO ✓, delegated admins ✓; storage-policy migration, audit surface in progress |

Known limitations and the full plan: [ROADMAP.md](ROADMAP.md).

## Contributing

This project is community-maintained and contributions are genuinely welcome — code, translations,
bug reports, ideas, documentation, testing, anything. If something is broken or missing,
[open an issue](https://github.com/dxts/basement/issues) — every report gets looked at.
If you want to fix it yourself, open a PR against `main`; CI must pass before merge.

This project only moves forward because people care enough to use it and report what they find.
Thank you for being part of that.

## Security

Report vulnerabilities privately via GitHub's "Report a vulnerability" on this repo — do not open a
public issue. All 16 published upstream GHSAs are patched at our baseline; our own additions are
reviewed for SSRF, path traversal, process execution, and session entropy before merge.

## Credits

Cloudreve was created by **Aaron Liu and the Cloudreve contributors** (cloudreve.org). This fork is
an independent continuation under the same GPL-3.0 license — attribution, not endorsement. See
[NOTICE](NOTICE) for the full attribution statement.

## License

[GPL-3.0](LICENSE) — same as upstream. Contributions are licensed identically.
