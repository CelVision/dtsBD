# 常磐大逃杀 2D（GODTS / PHPDTS-2D）Agent Guidelines

## 1. Environment & Repository Architecture
- **Active 2D Codebase**:
  - `server/`: Authoritative 30Hz Go (`dts2d`, Go 1.23) real-time simulation engine (`server/internal/engine/`), WebSocket/HTTP lobby (`server/internal/lobby/`), SQLite persistence (`server/internal/store/`), protocol definitions (`server/internal/protocol/`), and normalized JSON configs (`server/data/`).
  - `client/`: Decoupled PixiJS v8 + Vue 3 + TypeScript + Vite + Tailwind v4 SPA (`client/src/`) and static runtime assets (`client/public/assets/`, `client/public/img/`).
  - `docs/`: Active 2D design documents and refactor plans.
- **Legacy Reference Archive (`legacy/`)**:
  - `legacy/` holds the archived PHP + Yii3 + legacy SPA monorepo (`legacy/backend/`, `legacy/frontend/`, `legacy/contracts/`, `legacy/nginx/`, `legacy/Dockerfile`, `legacy/docker-compose.yml`, `legacy/docs/`, `legacy/deploy-ftp.yaml`), preserved strictly for gameplay parity inspection and historical comparison.
  - Never add runtime dependencies from `client/` or `server/` back into `legacy/`.
- **File Encoding**:
  - All source code, configs, JSON catalogs, and docs MUST be saved in **UTF-8 without BOM**. Avoid PowerShell `Set-Content` defaults; use .NET `[System.IO.File]::WriteAllText(..., (New-Object System.Text.UTF8Encoding($false)))` or agent editing tools.

## 2. Asset & Data Boundaries
- **Authoritative Game Data**: Stored in `server/data/` (including split `server/data/items/*.json`, `server/data/maps/map_*.json`, `npcs.json`, `recipes.json`, `shops.json`, `special_craft.json`, `weapon_actions.json`, `clubs_base6.json`, `audio.json`). Manage item catalog edits through `server/cmd/catalog-ctl/` or direct JSON updates, never by overwriting from `legacy/`.
- **Static Media (`/img/` and `/assets/`)**: Active runtime avatars, location thumbnails, UI graphics, tile textures, props, and VFX reside under `client/public/img/` and `client/public/assets/`. `server/cmd/server/main.go` defaults `-img-dir` to `../client/public/img` and `-web-dir` to `../client/dist`.

## 3. Repository Hygiene
- Keep temporary scripts and scratch dumps exclusively in `scratch/` (gitignored) and clean them up after tasks finish.
- Keep `server/bin/`, `server/*.db*`, `client/node_modules/`, and `client/dist/` gitignored.
- Do not add `legacy/` paths into active 2D workflows, builds, or client imports.

## 4. Verification & Test Suite
Always verify both backend and frontend before committing:
```powershell
npm --prefix client run build
cd server ; go test -count=1 ./...
cd server ; go build -o bin/dts2d-server.exe ./cmd/server
```
If inspecting or maintaining `legacy/backend/` PHP code separately, PHP 7.4 (`C:\soft\7.4\php.exe`) / PHP 8.1 (`C:\soft\8.1\php.exe`) tests live under `legacy/backend/tests/`.
