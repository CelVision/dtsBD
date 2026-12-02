# 常磐大逃杀 2D（GODTS / PHPDTS-2D）

基于 **Go 30Hz 实时权威引擎 + PixiJS v8 + Vue 3** 构建的 2D 俯视角实时大逃杀网页游戏；原版 PHP + Yii3 文字大逃杀工程已整体归档至 [`legacy/`](legacy/)，仅用于玩法机制对照与历史参考。

## 1. 仓库结构

```text
.
├── client/                 # 前端：PixiJS v8 + Vue 3 + TypeScript + Tailwind CSS v4 (Vite)
│   └── public/
│       ├── assets/         # 2D 地形、掩体、草丛、掉落物图标与爆炸/溅射特效
│       └── img/            # 角色立绘、NPC 头像、地点缩略图与 UI 静态图
├── server/                 # 后端：Go 1.23 实时物理/战斗引擎 + WebSocket + HTTP API + SQLite
│   ├── cmd/server/         # 主服务入口（默认 :8080，托管 REST/WS 与前端静态包）
│   ├── cmd/catalog-ctl/    # 物品目录校验与维护工具
│   ├── cmd/migrate-data/   # 历史旧版数据一次性迁移工具（默认指向 ../legacy/backend/gamedata/config）
│   ├── data/               # 2D 权威 JSON 数据（地图、NPC、道具目录、合成、武器行为、BGM 等）
│   └── internal/           # config / engine / lobby / protocol / store
├── docs/                   # 2D 版设计文档与重构记录
└── legacy/                 # 旧版 PHP + Yii3 + 初代 SPA 归档（仅对照玩法用，不参与 2D 构建与运行）
```

## 2. 本地开发与运行

### 环境要求
- **Go >= 1.23**
- **Node.js >= 20 / 22 LTS** 与 npm

### 构建前端与启动后端（单端口一体模式 `:8080`）
```powershell
npm --prefix client install
npm --prefix client run build

cd server
go test -count=1 ./...
go build -o bin/dts2d-server.exe ./cmd/server
.\bin\dts2d-server.exe
```
启动后直接访问 `http://127.0.0.1:8080` 即可游玩。默认参数：
- `-addr :8080`
- `-data ./data`
- `-db ./dts2d.db`
- `-web-dir ../client/dist`
- `-img-dir ../client/public/img`

### 前端热更新开发模式
保持 Go 后端运行在 `:8080` 后，另开终端执行：
```powershell
npm --prefix client run dev
```
Vite 开发服务器将在 `:5174` 启动，并将 `/api`、`/img`、`/ws` 自动代理至 `http://127.0.0.1:8080`。

## 3. 旧版 PHP 参考工程说明
原版 PHPDTS 文字端及 Yii3 重构试验工程位于 [`legacy/`](legacy/)（含 `legacy/backend/`、`legacy/frontend/`、`legacy/contracts/`、`legacy/nginx/`、`legacy/Dockerfile`、`legacy/docker-compose.yml` 与 `legacy/docs/`），`client/` 与 `server/` 运行与构建均已与之完全解耦。
