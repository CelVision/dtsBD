# PHPDTS（常磐大逃杀）Cloudflare 部署计划书

> **文档状态**：方案规划（Phase 0–4 实施蓝图）  
> **前置对齐**：经典模式已确认保留原版 `state1.gif` / `state2.gif` 纸娃娃与可点击 `hurt.gif` 受伤准星交互（见 [GameView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/GameView.vue)）。

---

## 1. 核心架构解答：Cloudflare 是否提供源站服务器服务？

**结论：Cloudflare 不提供传统意义上的“持久化云主机（VPS/EC2）”或“托管 MySQL/MariaDB 实例”；你需要自己准备一台轻量源站 VPS（或私有主机），并用 Cloudflare 作为全球接入层（DNS + CDN + WAF + Tunnel + 可选 Workers 静态资源层）。**

以下是针对 PHPDTS 栈的 Cloudflare 官方产品核查对比：

| 组件 / 需求 | Cloudflare 官方对应能力 | 能否直接替代源站执行？ | 原因与官方限制说明 |
| :--- | :--- | :--- | :--- |
| **Vue 3 SPA 前端静态包**（`frontend/` 编译产物） | **Workers + Workers Static Assets**（新站点官方推荐，替代旧 Pages） | **可以** | `npm --prefix frontend run build` 输出纯静态文件，运行期零 Node.js 依赖。 |
| **PHP 8.1 / 7.4 Web 与引擎运行时**（`game.php`, `command.php`, `admin.php`, `api/v2/*`） | **Cloudflare Containers**（Workers Paid \$5/月起 + 按活跃用量计费；绑定 Durable Objects） | **暂不建议直接迁移** | Containers 可运行自定义 Docker 镜像（单实例最高 4 vCPU / 12 GiB 内存 / 20 GiB 磁盘），但官方明确：**默认所有本地磁盘都是临时盘（Ephemeral）**，容器休眠（idle timeout）或重启后本地文件变更（如 `gameresource_room_*.php`、房间锁、`.gz` 战报）会重置丢失；需先把状态剥离出本地盘。 |
| **WebSocket 守护进程**（[ws_server.php](file:///c:/inetpub/wwwroot/backend/bin/ws_server.php) 1Hz `RoomTimer`） | **Durable Objects WebSockets / Containers** | **暂不可直接替换** | `WsServer` 为 PHP 常驻进程，依赖直接读写本地 MySQL 与 `ws_push_queue.jsonl`；Cloudflare 代理原生支持回源代理 WebSocket (`wss://`)，由源站守护进程承载更稳妥。 |
| **MariaDB / MySQL 数据库**（多房间动态分表 `acbra3_s{id}_*`） | **D1（SQLite）** / **Hyperdrive** | **不可替代数据库本体** | Cloudflare **D1 为 SQLite**，不兼容 `mysqli` 与动态 MySQL 表结构；**Hyperdrive** 只是针对**已有外部 MySQL/PostgreSQL** 的连接池代理，不托管数据库存储。 |
| **源站公网安全接入** | **Cloudflare Tunnel (`cloudflared`)** | **强烈推荐（免费可用）** | 从源站出站建立到 Cloudflare 边缘的加密隧道，**源站服务器零公网入站端口暴露**，天然支持 HTTP 与 WebSocket 回源。 |

---

## 2. 推荐部署拓扑对比

### 方案 A：Cloudflare Proxy / Tunnel + 源站 Docker Compose（首选 · 立即可上线）
```text
玩家浏览器 (https://dts.yourdomain.com)
   │  HTTPS + WSS (443)
   ▼
[ Cloudflare Edge: DNS + Universal SSL + WAF + Cache Rules + WebSocket Proxy ]
   │  cloudflared 加密出站隧道（源站不暴露 80/443/2346/3306 公网端口）
   ▼
[ 源站 VPS: Docker Compose (nginx + PHP 8.1-FPM + ws_server.php + MariaDB 10) ]
   ├── /app/*          -> nginx 直接伺服 Vite 编译产物 (backend/public/app/)
   ├── /api/v2/*       -> nginx fastcgi -> PHP 8.1 Yii3 REST 网关
   ├── /*.php          -> nginx fastcgi -> PHP 8.1 遗留/对局/管理入口
   ├── /ws             -> nginx upgrade -> ws_server.php:2346 (1Hz RoomTimer)
   └── /img, /map...   -> nginx 静态资源（由 Cloudflare Edge Cache 缓存加速）
```
**优势**：
1. **同域零跨域（Same-Origin）**：目前 [gameStore.ts](file:///c:/inetpub/wwwroot/frontend/src/stores/gameStore.ts#L212-L300) 调用 `/game.php?format=v2&no_html=1` 与 `/command.php?format=v2&no_html=1` 时通过 `credentials: 'include'` 携带登录 Cookie，同时 `/api/v2/*` 走 Bearer Token（[ApiAuthService.php](file:///c:/inetpub/wwwroot/backend/src/Service/ApiAuthService.php)）。同域部署无需跨站 Cookie 折腾，也无需在 Nginx 为过程式 `.php` 额外写 CORS 头。
2. **源站零改造**：持久化 MariaDB 数据、`gameresource_room_*.php`、`/records/*.gz` 全部落盘源站 SSD，直接复用仓库现有的 [Dockerfile](file:///c:/inetpub/wwwroot/Dockerfile)、[docker-compose.yml](file:///c:/inetpub/wwwroot/docker-compose.yml) 与 [nginx/conf.d/default.conf](file:///c:/inetpub/wwwroot/nginx/conf.d/default.conf)。

### 方案 B：Workers + Workers Static Assets（静态前端卸载）+ Workers 同域回源（进阶可选）
- 用 `VITE_APP_BASE=/ VITE_OUT_DIR=dist npm --prefix frontend run build` 将前端发布到 **Workers + Workers Static Assets**；
- 同域配置 Worker 路由，仅当请求命中 SPA 路由时直接边缘响应，命中 `/api/*`、`/*.php`、`/ws`、`/img/*`、`/map/*` 时透传给源站 Tunnel。
- **适用时机**：高并发场景下希望完全卸载前端 HTML/JS/CSS 与静态资源流量时再启用。

---

## 3. 分阶段上线部署计划（Phase 0 ~ Phase 4）

### Phase 0：源站配置与 Nginx 真实 IP 适配（上线前必做）
1. **源站规格建议**：Linux VPS（推荐 2 vCPU / 2–4 GB RAM / 20+ GB SSD，预装 Docker + Docker Compose）。
2. **修复 Cloudflare 代理下的真实玩家 IP 识别（极重要）**：
   - [user.func.php](file:///c:/inetpub/wwwroot/backend/include/user.func.php#L33-L94) 的 `real_ip()` 仅读取 `HTTP_X_FORWARDED_FOR` 与 `REMOTE_ADDR`，未解析 `HTTP_CF_CONNECTING_IP`。若直接通过 `cloudflared` / Cloudflare Proxy 回源，游戏内的 `$iplimit` 与 `ip_max_rooms` 可能会把全服玩家识别为同一个回源 IP。
   - 实施前需在源站 [nginx/conf.d/default.conf](file:///c:/inetpub/wwwroot/nginx/conf.d/default.conf) 加入 Cloudflare IP 白名单（或 Docker 内网段 `172.16.0.0/12` 对应 `cloudflared` 容器）与 `real_ip_header CF-Connecting-IP;`，让 Nginx 把真实客户端 IP 透传给 PHP `REMOTE_ADDR`。
3. **环境变量与密钥检查**：
   - 复制配置 [backend/.env.example](file:///c:/inetpub/wwwroot/backend/.env.example) 为 `backend/.env`：
     - 设置 `YII_ENV=prod`、`YII_DEBUG=false`；
     - 方案 A 同域模式下 `CORS_ALLOWED_ORIGINS=` 保持为空（Zero CORS 开销，见 [CorsMiddleware.php](file:///c:/inetpub/wwwroot/backend/src/Middleware/CorsMiddleware.php)）。
   - 检查 `backend/config.inc.php`：填好源站数据库连线参数，并将 `$authkey` / `$salt` 改为高强度随机密钥（同时保护登录 Cookie 与 WS Token）。

### Phase 1：源站容器化拉起与本地冒烟验证
1. **数据目录与权限初始化**：
   - 确认源站数据库导入 [backend/gamedata/sql/all.sql](file:///c:/inetpub/wwwroot/backend/gamedata/sql/all.sql) 初始化基础记录。
   - 核实 `backend/gamedata/`、`backend/public/records/`、`backend/runtime/` 对 PHP 进程可写。
2. **构建并启动 Docker 栈**：
   - 通过 `docker compose up -d --build` 拉起 `db`、`dts`、`ws`、`web`。
3. **内网冒烟检查**：
   - `curl -I http://127.0.0.1:8080/api/v2/health` → HTTP 200（`phpdts.v2`）。
   - 确认访问 `/app/` 返回前端页面，访问 `/config.inc.php` 或 `/records/test.txt` 返回 HTTP `403` / `404`。
4. **宿主机防火墙收口**：
   - 仅保留管理 SSH，**关闭公网 `80` / `443` / `2346` / `3306` 入站端口**（避免绕过 Cloudflare 直接攻击源站）。

### Phase 2：接入 Cloudflare DNS 与 Tunnel 回源
1. **域名接入 Cloudflare**：将域名 NS 解析迁移至 Cloudflare。
2. **创建与挂载 Cloudflare Tunnel**：
   - 在 Cloudflare Zero Trust Dashboard 创建 Tunnel，获取 Token，将 `cloudflared` 容器接入 `docker-compose.yml` 同一 Docker 网络中。
   - 在 Tunnel Public Hostname 中绑定 `dts.yourdomain.com` → Service URL 填 `http://web:80`。
   - 若不使用 Tunnel 而使用源站公网 IP 直连，必须在 Nginx 配置 Cloudflare Origin CA 证书并将 SSL 模式设为 **`Full (strict)`**（严禁使用 `Flexible`，否则会导致 PHP HTTPS 检测死循环与 Cookie 异常）。
3. **开启 WebSocket 支持**：
   - 在 Cloudflare Dash → `Network` 中确保 **WebSockets** 为开启状态。
   - 前端 [gameStore.ts](file:///c:/inetpub/wwwroot/frontend/src/stores/gameStore.ts#L128-L132) 已配置每 **12 秒** 自动发送一次 `ping` 帧，可平稳维持长连接不因 idle timeout 断线。

### Phase 3：Cloudflare Cache、WAF 安全与后台隔离策略
1. **Cache Rules（必须严格区分动静态，严禁缓存接口与对局状态）**：
   - **规则 1（Bypass Cache · 必须放最前）**：
     - 匹配路径包含 `/api/*`、`/*.php`、`/ws`、`/app/index.html`、`/records/*` 或请求参数含 `format=v2`。
     - 动作：设为 **Bypass cache**。
   - **规则 2（Edge Cache · 静态提速）**：
     - 匹配路径前缀 `/app/assets/`、`/img/`、`/map/`、`/assets/`。
     - 动作：设为 **Eligible for cache**（浏览器/边缘缓存静态图鉴与带哈希前端脚本）。
2. **WAF / 速率限制（Rate Limiting）**：
   - 对 `/api/v2/auth/login`、`/api/v2/auth/register`、`login.php`、`register.php` 配置防爆破限频。
   - 若开启 Bot Fight Mode，实测确认不会拦截玩家正常高频操作（`command.php` 探索/战斗请求）。
3. **后台 `/admin.php` 二次防护（可选但强烈推荐）**：
   - 使用 **Cloudflare Access** 为 `/admin.php` 与 `/api/v2/admin/*` 增加邮箱验证码/SSO 准入墙，即使管理员密码意外泄露也能阻断未授权访问。

### Phase 4：全链路线上验收与日常运维
1. **线上功能验收清单**：
   - **认证与入场**：注册/登录 → `/app/entry` 测试「暂时先不选」与「随机内定称号」入场 → 进场查看开场 `/div` 剧情。
   - **对局核心**：`WS直连` 绿灯与延迟显示正常；探索拾取、`itm0` 满包处理、遇敌战斗、纸娃娃+身体 `hurt.gif` 准星点击包扎、最新战报栏与搜索冷却按钮均正常；`聊天讯息` 内队伍（青）、剧情（绿）、遗言地名（红）、系统（黄）高亮显示正常。
   - **百科与传统页**：`/app/help/intro` 图文与章节跳转、`/admin.php` 管理面板及房间切换均正常。
   - **IP 核验**：检查数据库 `users` 表登录 IP 是否已正确记录玩家真实公网 IP，而非 Cloudflare 回源节点 IP。
2. **日常备份与运维**：
   - 为 `db` volume 与 `backend/public/records/` 设置定时导出与异地冷备（如同步压缩备份至 Cloudflare R2 存储桶，R2 出站免费且兼容 S3 工具链）。
   - 日后更新版本仅需更新镜像/拉取源码并重新构建 `frontend/` 与重启 `dts` / `ws` 容器。
