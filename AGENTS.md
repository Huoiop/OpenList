# Agent Instructions

## Project Overview

OpenList is a self-hosted file-list / cloud-storage gateway written in Go (module `github.com/OpenListTeam/OpenList/v4`), a community fork of AList. It mounts 90+ storage backends (`drivers/`) into one virtual filesystem and exposes them through a Web API, WebDAV, S3, FTP, SFTP, MCP, sharing links, offline download, archive browsing/extraction, search, a media library (Emby / OpenSubsonic compatible APIs), HLS transcoding (local or remote workers), and transfer seeds / rapid upload (CAS).

- Backend: Go. `go.mod` declares `go 1.26.10` with `toolchain go1.27.4`; CI uses Go `1.27.4`.
- Frontend: SolidJS, maintained in the separate `OpenListTeam/OpenList-Frontend` repository and embedded into the Go binary from `public/dist` (see `public/public.go`).
- A C compiler (gcc) / CGO is required for full builds. `node`/`pnpm` are only needed when working on the frontend repo.
- Most code comments and docs are English; newer fork-specific features (media library, transcode, transfer seeds) use Chinese comments. Match the language of the file you are editing.

## Repository Layout

| Path | Purpose |
| --- | --- |
| `main.go` | Entry point; calls `cmd.Execute()`. |
| `cmd/` | Cobra CLI: `server`, `start`/`stop`/`restart`/`kill`, `admin` (`random`/`set`/`token`), `cancel2fa`, `storage` (`list`/`disable`/`delete`), `crypt`, `lang`, `version`. `cmd/root.go` blank-imports `drivers`, `internal/archive`, `internal/offline_download` so their `init()` registrations run. `cmd/worker/main.go` is a separate remote transcode worker binary. |
| `internal/bootstrap/` | Startup orchestration: `Init()` (config → log → DB → seed data → stream limits → search index → upgrade patches) and `Start()` (offline-download tools, storages, task manager, transcode manager, Gin + HTTP/HTTPS/H2C/QUIC, S3/FTP/SFTP). `data/` seeds initial user/settings/tasks; `patch/` holds versioned migrations. |
| `internal/conf/` | `conf.Config` (`config.json` schema), global `conf.Conf`, site setting key constants (`const.go`), context keys. |
| `internal/driver/` | `Driver` interface (`Meta` + `Reader`: `Config`, `Init`/`Drop`, `List`, `Link`), optional capability interfaces, `driver.Config` flags, addition field helpers (`RootPath`, `RootID`). |
| `internal/op/` | Driver registry (`op.RegisterDriver`) and storage / setting / user / meta / cache operations. |
| `internal/fs/` | Virtual filesystem: resolves mount paths to actual paths, hooks, copy/move task queueing, archive, transfer-seed logic, then delegates to `internal/op` and the driver. |
| `internal/db/` | GORM models setup, `AutoMigrate`, custom migrations. SQLite driver is selected by build tags (see `sqlite_driver_*.go`). |
| `internal/model/` | Shared domain types (`Obj`, `FileStreamer`, `Link`, `Storage`, `SettingItem`, tasks, media, sharing, …). |
| `internal/errs/` | Sentinel errors and wrapping helpers. |
| `internal/stream/`, `net/`, `cache/`, `hybrid_cache/`, `mem/`, `multipart/`, `sign/`, `message/`, `authn/`, `sharing/`, `search/`, `archive/`, `media/`, `transcode/`, `offline_download/`, `task/`, `task_group/`, `setting/` | Supporting subsystems. |
| `server/` | `router.go` (all route registrations), `handles/` (Gin API handlers), `middlewares/` (auth, path parse, sign check, rate limits), `common/` (auth, response helpers, privacy hiding), `static/` (embedded frontend serving), and protocol servers `webdav/`, `s3/`, `ftp/`, `sftp/`, `mcp/`. |
| `drivers/` | One package per storage driver, all blank-imported in `drivers/all.go`. `drivers/base/` holds shared HTTP clients and upload helpers; `drivers/template/` is the skeleton for new drivers. |
| `pkg/` | Reusable internal libraries (utils, buffer, http_range, torrent, aria2 RPC, qbittorrent, cron, mq, generic, singleflight, …). |
| `public/dist/` | Embedded frontend assets. Only `README.md` is tracked; everything else is gitignored. |
| `build.sh` | Fetches frontend dist and builds release artifacts for many platforms. Run without arguments for usage. |
| `.github/` | Issue templates, PR template, CI workflows. |

## Quick Start

### 1. Frontend assets (required before the server can start)

At boot the server reads `index.html` from `public/dist` (embedded via `public/public.go`) and exits with `index.html not exist, you may forget to put dist of frontend to public/dist` if it is missing (unless `cdn` or `dist_dir` is configured). Pick one:

- `bash build.sh dev web` — downloads the edge frontend dist into `public/dist` (needs bash, curl, jq and network access; `GITHUB_TOKEN` is optional).
- Or clone `OpenListTeam/OpenList-Frontend`, run `pnpm build`, and copy its dist output into `public/dist/`.
- Or point `dist_dir` in `data/config.json` at a local frontend dist directory.

### 2. Run the server locally

```shell
go run main.go server --dev
```

- Defaults: data directory `./data` (`--data` to change), HTTP on `0.0.0.0:5244`, config created on first run at `<data>/config.json`, SQLite DB at `<data>/data.db`. Health check: `GET /ping` returns `pong`.
- With a fresh data directory, `--dev` seeds dev data: admin `admin` / `admin`, a `Local` storage mounted at `/`, and a test user `Noah` / `hsu`.
- Without `--dev`, no admin account is created automatically unless the `OPENLIST_ADMIN_PASSWORD` environment variable is set; otherwise use the web setup wizard (`POST /api/public/init/setup`).
- Persistent flags (see `cmd/root.go`): `--data`, `--config`, `--debug`, `--dev`, `--no-prefix`, `--force-bin-dir`, `--log-std`.
- Live reload: `air` uses `.air.toml` (builds `./tmp/main` and runs it with the `server` argument).
- There is no `Makefile` and no code-generation step.

### 3. Build

```shell
go build -o openlist .
```

Release builds add `-tags=jsoniter` (Gin's jsoniter JSON codec) and `-ldflags` injecting `internal/conf` version variables; multi-platform/Docker builds go through `build.sh` (see its usage banner). Targets with poor cgo SQLite support (mips/loong64, windows/386, win7 builds) add the `sqlite_cgo_compat` build tag, which switches `internal/bootstrap/sqlite_driver_glebarez.go` (pure-Go default) to `internal/bootstrap/sqlite_driver_gorm.go` (cgo). Keep both files in sync.

### 4. Tests

```shell
go test ./...
```

CI (`.github/workflows/build.yml`) runs a focused subset on Go 1.27.4:

```shell
go test ./internal/db/... ./internal/transcode/... ./internal/media/... ./internal/fs/... ./server/handles/... ./server/common/... ./pkg/torrent/...
```

- Keep tests hermetic: no network access and no dependency on a running frontend or database server. Use `t.TempDir()` and local fakes (for example `fakeResolveMeta` in `server/handles/search_test.go`), and prefer table-driven cases.
- Run `gofmt` (or `go fmt`) on changed Go files before submitting.

## Configuration & Settings

Configuration has two layers:

1. **`data/config.json` → `conf.Config`** (`internal/conf/config.go`): listen addresses/ports, database, log, CORS, S3/FTP/SFTP/MCP servers, temp/cache dirs, task workers, proxy, etc. Environment variables override it with prefix `OPENLIST_` (nested structs use `envPrefix`, e.g. `OPENLIST_DB_TYPE`, `OPENLIST_TASKS_DOWNLOAD_WORKERS` — check the `env`/`envPrefix` tags in `internal/conf/config.go` for exact names). Environment overrides are skipped when `force: true` is set in the config; `--no-prefix` removes the `OPENLIST_` prefix.
2. **Site / feature settings stored in the database** (`model.SettingItem`, table prefix defaults to `x_`): keys are constants in `internal/conf/const.go`, defaults are registered in `InitialSettings()` in `internal/bootstrap/data/setting.go`. Read them with `internal/setting` (`setting.GetStr/GetInt/GetBool`) or `op.GetSettingItemByKey`. Item flags control visibility: `PUBLIC` (exposed via `/api/public/settings`), `PRIVATE`, group (`model.GLOBAL`, `model.SITE`, `model.MEDIA`, …), `DEPRECATED`. To add a setting: add the key constant, add the item entry, and read it through `internal/setting`. After changing values through code, call `op.SettingCacheUpdate()`.

`conf.URL.Path` (derived from `site_url`) is the base path for all routes in `server/router.go`; do not hardcode `/`.

## Architecture & Request Flow

- **Startup**: `main` → `cmd.Execute()` → `server` command → `bootstrap.Init()` → `bootstrap.Start()`. `bootstrap.Start()` loads storages and the task/transcode managers, then serves HTTP/HTTPS/H2C/QUIC/Unix plus S3, FTP, SFTP.
- **Request flow**: `server/router.go` → `server/middlewares` (auth, path parse, sign verification, download limiter, storage-loaded guard) → `server/handles/*` (Gin handlers) → `internal/fs` (mount path resolution, hooks, cache, task enqueue) → `internal/op` (settings, storages, cache, driver map) → driver package in `drivers/<name>`.
- **Responses**: use `common.SuccessResp(c, data)` / `common.ErrorResp(c, err, code)` from `server/common/common.go`. The envelope is `{code, message, data}`. Authenticated routes live under `auth := api.Group("", middlewares.Auth(false))`; `api.Group("/public")` requires no auth.
- **Registries**: driver packages register in `init()` via `op.RegisterDriver(func() driver.Driver { return &X{} })`, and are pulled in by the blank imports in `drivers/all.go` (imported from `cmd/root.go`). Archive and offline-download tools follow the same pattern in `internal/archive/all.go` and `internal/offline_download/all.go`.
- **Errors**: use sentinels from `internal/errs` (`ObjectNotFound`, `NotImplement`, `NotSupport`, `StorageNotFound`, `StorageNotInit`, `WrongArchivePassword`, …), wrap with `errs.NewErr(err, format, args...)`, and check with `errors.Is` or the `errs.Is*Error` helpers. Do not return `(nil, nil)` on failure.
- **Context & cancellation**: propagate `ctx` through all I/O. `Put` implementations must honor context cancellation, report progress through the `up` callback, and apply rate limiting as documented in the `Put`/`PutResult` comments in `internal/driver/driver.go`.
- **Concurrency**: tasks go through `internal/task` / `internal/task_group`; parallel work must be bounded (`errgroup` with `SetLimit`), never unbounded goroutines per chunk.
- **Logging**: use `logrus` (`utils.Log` or the standard `logrus` logger). Never log tokens, secrets, or raw storage additions; privacy redaction lives in `server/common`.

## Common Tasks

### Add a new storage driver

1. Copy `drivers/template/` to `drivers/<name>/` and rename the package.
2. In `meta.go`:
   - Define `Addition` with the user-facing config fields. Struct tags drive the UI and persisted JSON: `json:"<key>"` (required; this is the storage `addition` key), optional `type:"string|text|number|bool|select"`, `options:"a,b,c"`, `default:"..."`, `required:"true"`, `help:"..."`, or `ignore:"true"` to hide a field. Embed `driver.RootPath` and/or `driver.RootID` if the driver uses a root folder. Keep JSON keys backwards compatible once released.
   - Fill `driver.Config` (`internal/driver/config.go`): `Name` (unique, used in storage records), `LocalSort`, `OnlyProxy`, `NoCache`, `NoUpload`, `NeedMs`, `DefaultRoot`, `NoOverwriteUpload`, `NoLinkURL`, `LinkCacheMode`, `OnlyIndices`, `PreferProxy`, `Alert`.
   - Keep `init()` registering via `op.RegisterDriver`.
3. Implement the required `driver.Driver` methods (`Config`, `GetAddition`, `Init`, `Drop`, `List`, `Link`) and any optional capability interfaces you support — see `internal/driver/driver.go` for the full list (`Mkdir`, `Move`, `Rename`, `Copy`, `Remove`, `Put`/`PutResult`, `PutURL`, `Getter`, `GetRooter`, `WithDetails`, `Other`, `ArchiveReader`/`ArchiveDecompress*`, `DirectUploader`, `SeedRapidUploader`, `Reference`, `LinkCacheModeResolver`). Return `errs.NotImplement` for capabilities you intentionally leave to internal fallbacks (archive tools, generic copy/move, etc.).
4. Use `drivers/base` helpers (`base.RestyClient`, `base.NoRedirectClient`, `base.HttpClient`, limits) instead of raw HTTP clients, and `op.MustSaveDriverStorage(d)` for driver-persisted state where needed.
5. Add a blank import to `drivers/all.go` (keep alphabetical order).
6. Add unit tests beside the driver for pure logic (parsing, hashing, path handling).

### Add or change an HTTP API

- Register the route in `server/router.go` under the right group (`api`, `auth`, `public`, download routes with `middlewares.Down` + limiter, `WebDav`, `S3`, `MCP`, …).
- Implement the handler in `server/handles/`; request structs should carry both `json` and `form` tags; respond with `common.SuccessResp` / `common.ErrorResp`.
- Put cross-cutting validation / auth in `server/middlewares` or in helpers under `server/common` (`auth.go`, `check.go`).

### Change the database schema

- Define or update the model in `internal/model/` and add it to the `AutoMigrate(...)` list in `internal/db/db.go`.
- For destructive or semantically incompatible changes (existing columns/tables with changed meaning), follow the guarded migration pattern in `internal/db/db.go` (`migrateMediaItems`): detect the old schema, warn without touching data by default, and require an explicit environment flag (e.g. `OPENLIST_MEDIA_MIGRATE_WIPE=1`) before wiping/rebuilding.
- Always respect `conf.Conf.Database.TablePrefix` (default `x_`); derive table names via GORM rather than hardcoding.
- Backfills and data patches belong in `internal/bootstrap/data` or a new versioned directory under `internal/bootstrap/patch/`.

### Add a site setting

- Add the key constant in `internal/conf/const.go`, then the item in `InitialSettings()` in `internal/bootstrap/data/setting.go` (Key, Value, Type, Group, Flag, Help). Read it with `setting.GetStr/GetInt/GetBool`. Only mark items `model.PUBLIC` when they are safe to expose to unauthenticated clients.

### Fork-specific subsystems

- **Media library** (scanning, scraping, ID3/EXIF, STRM, Emby/OpenSubsonic compatibility): `internal/media/`, `internal/model/media*.go`, `server/handles/media_*.go`, `emby*.go`, `subsonic*.go`.
- **Transcoding**: `internal/transcode/` (manager, scheduler, local runner, cache, protocol), `server/handles/transcode.go`, and the remote worker in `cmd/worker/main.go` (`go build ./cmd/worker`). The protocol structs in `cmd/worker/main.go` must stay in sync with `internal/transcode/protocol.go`, and the ffmpeg arguments with `internal/transcode/local_runner.go`.
- **Transfer seeds / rapid upload (CAS)**: `internal/fs/seed_*.go`, `driver.SeedRapidUploader` / `SeedRapidUploadRequest`, settings prefixed `conf.Seed*`.
- **Multipart uploads, direct upload, hybrid cache**: `internal/multipart/`, `server/handles/multipart.go`, `server/handles/direct_upload.go` + `driver.DirectUploader`, `internal/hybrid_cache/`.

## Conventions & Gotchas

- Never commit runtime/generated files: `data/`, `config.json` and any `*.json` except `renovate.json`, `public/dist/*` except `README.md`, `build/`, `bin/`, `tmp/`.
- A fresh checkout has no frontend in `public/dist`; the server will not start until assets exist (see Quick Start).
- OS-specific code lives in tagged files (`cmd/stop_windows.go`, `drivers/local/*_windows.go`, `internal/mem/mem_*.go`, `internal/db` SQLite build tags). Use build tags rather than runtime checks where the existing code does, and do not break Windows or static-musl builds.
- The server code base is bilingual (English and Chinese); keep comments in the same language as the surrounding file.
- Prefer `utils.Json` (json-iterator) for JSON handling in server code for consistency with the rest of the codebase; `encoding/json` is fine in tests and small tools.
- Keep public contracts stable: `/api/...` JSON field names, storage `addition` keys, config keys, and database table/column names. If a change is breaking, say so explicitly in the PR (see the PR template checkboxes).
- Keep changes small and focused; `gofmt` and `go vet ./...` before submitting.

## Issues

Before creating an issue, review the available issue templates in the `.github` directory.

When drafting the issue:

- Use the most appropriate template.
- Follow the template structure.
- Fill in all required sections.
- Remove sections that the template explicitly marks as optional or not applicable.
- Do not invent reproduction steps, logs, screenshots, or expected behavior.

## Pull Requests

Before creating a pull request, read `.github/PULL_REQUEST_TEMPLATE.md`.

When drafting the pull request:

- Follow the template structure.
- Use the title format required by the template.
- Fill in or remove each section according to the template guidance.
- Include testing details, or explain why testing was not run.
- Do not invent testing results.
- Do not claim validation, verification, or review steps that were not actually performed.
- Note: in addition to the template, `.github/workflows/pr_title_check.yml` enforces that PR titles match `^(feat|docs|fix|style|refactor|chore)\(.+?\)!?: ` — the scope is mandatory and only those six types are accepted for PR titles, with `!` for breaking changes.

## Automated Contributions

Fully automated contributions are not considered equivalent to normal community participation.

A contribution may be considered fully automated if it is submitted through an automated agent, or if the submitting account participates in project discussions through an automated agent, without meaningful human review or intervention.

When making this determination, maintainers may consider the overall behavior of the account, including but not limited to disclosed agent usage, interaction patterns, response characteristics, and other available evidence. No single factor is determinative.

Maintainers reserve the right to accept, reject, modify, or reimplement any contribution independently of any action taken against the submitting account. Acceptance of a contribution does not imply acceptance of the submitting account or its contribution method. If an account is determined to be primarily operated through automated processes, we may need to restrict its future participation in contributions until that determination is rescinded.

## Git Commits

When creating commits, follow the repository `git-commit` skill rules:

- Use Conventional Commits title format: `type(scope): subject`.
- Allowed types: `feat`, `fix`, `refactor`, `perf`, `docs`, `style`, `test`, `build`, `ci`, `chore`, `revert`.
- Use a meaningful scope based on the main module, package, or feature.
- Write the subject in imperative mood and describe the actual change.
- Use a concise Markdown list in the commit body, with each item describing one key change.
- Do not invent changes that are not present in the diff.
- Do not describe behavior, refactors, fixes, or tests that are not reflected in the commit.

Include at most one `Co-authored-by` trailer that matches the AI assistant actually used to produce the change.

Examples:

- `Co-authored-by: Codex <267193182+codex@users.noreply.github.com>`
- `Co-authored-by: GitHub Copilot <copilot@github.com>`
- `Co-authored-by: Claude <81847+claude@users.noreply.github.com>`

If you are not one of the listed assistants, do not add a `Co-authored-by` trailer.

Instead, ask the human collaborator to provide the exact `Co-authored-by` trailer to use. Do not invent, infer, or generate one yourself.
