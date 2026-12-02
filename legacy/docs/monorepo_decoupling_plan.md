# 常磐大逃杀（PHPDTS）前后端分离与 Monorepo 演进详细计划

> 本文档配合总蓝图 [engine_rebuild_plan.md](file:///c:/inetpub/wwwroot/docs/engine_rebuild_plan.md) 制定，聚焦于 **Stage 4.7 之后** 如何安全地将当前 **“37 个根目录 `.php` + 190 个 `.htm` 模板混排”** 仓库演进为 **Monorepo 前后端分包架构（`backend/` + `frontend/` + 共享契约/配置）**，并为 Stage 5 即时互动图形战场扫清目录、协议与部署障碍。
>
> **严禁跳步铁律**：仍遵循绞杀者模式（Strangler Fig），每一步合并后必须保持现有线上/本地文字端、WS 守护进程及全部回归测试套件绿灯。

---

## 1. 现状盘点与核心问题基线

基于当前仓库源码与目录实测扫描（2026-11-23）：

| 维度 | 当前实测基线 | 对前后端分离的阻塞点 |
| :--- | :--- | :--- |
| **根目录入口杂乱** | 根目录平铺 **37 个 `.php`**（其中 **31 个**直接 `require './include/common.inc.php'`），混放玩家入口、百科、管理员控制台、`install.php`、`devtools.php`、`botservice.php`、`record_backend.php`，另附 `damage_calculator.html`、`damage_calc.js`。 | Web DocumentRoot 直接暴露源码、`config.inc.php`、`gamedata/` 与调试工具；[.github/workflows/deploy.yaml](file:///c:/inetpub/wwwroot/.github/workflows/deploy.yaml) 需手工维护排除表，极易误发布。 |
| **前端模板强耦合** | [templates/default/](file:///c:/inetpub/wwwroot/templates/default) 含 **190 个 `.htm`**（总体积 `1,393.9 KB`），经 [template.func.php](file:///c:/inetpub/wwwroot/include/template.func.php) 编译为 `gamedata/templates/1_*.tpl.php`。其中 **48/190 个模板**内嵌 `<!--{eval}-->`、`{$db/$cuser/$cpass}` 或 `<script>`。 | 模板直接调用 PHP 业务函数（如 [profile.htm](file:///c:/inetpub/wwwroot/templates/default/profile.htm) 调 `titles_get_desc()` / `valid_getclublist_t1()`，[game.htm](file:///c:/inetpub/wwwroot/templates/default/game.htm) 调 `init_bgm()`，[command.htm](file:///c:/inetpub/wwwroot/templates/default/command.htm) 计算禁区禁用逻辑），无法直接脱离服务端渲染。 |
| **重型静态百科占比高** | 仅 `itemhelp.htm`（`348 KB`）、`mixhelp.htm`（`284 KB`）、`help.htm`（`110 KB`）、`help_intro.htm`（`95 KB`）4 个百科文件即占全模板总体积 **~59%**。 | 实际数据源已全部 JSON 化至 [gamedata/config/](file:///c:/inetpub/wwwroot/gamedata/config)，却仍由 PHP 拼接庞大静态 HTML。 |
| **脚本/样式归属错位** | 浏览器 JS（`common.js`、`game20130526.js`、`json.js`、`pako.js`、`record.js`）放在 PHP 目录 `include/`；3 份 CSS + 1 份 SCSS 放在缓存目录 `gamedata/cache/`。 | 前端资产无法接入 Vite/npm 构建流水线与缓存指纹控制，构建与运行缓存职责混乱。 |
| **安全与遗留脚本隐患** | [index.php](file:///c:/inetpub/wwwroot/index.php#L142-L157) 尾部挂有失效 `ga.js` XHTML；[header.htm](file:///c:/inetpub/wwwroot/templates/default/header.htm#L9) 硬编码外部统计脚本；[game.php](file:///c:/inetpub/wwwroot/game.php#L127-L164) 向 `$log` 拼 `<script>`；[record.js](file:///c:/inetpub/wwwroot/include/record.js) 默认全量点击抓取 `outerHTML` 发往未校验路径的 [record_backend.php](file:///c:/inetpub/wwwroot/record_backend.php)。 | 存在未鉴权写盘与路径拼接风险、默认全量抓 DOM 拖慢前端以及无法脱离 HTML `<script>` 控制流的问题。 |
| **API 半成品双轨并存** | 已具备 [JsonProtocolAdapter.php](file:///c:/inetpub/wwwroot/src/Engine/Adapter/JsonProtocolAdapter.php)（`phpdts.v2`、`stateDelta`、`digest` 与 WS `pulse`）以及 `is_new` + [api.php](file:///c:/inetpub/wwwroot/api.php) 局部 JSON 分支。 | `command.php?format=v2` 的 `ui.html` 仍返回整块渲染 HTML 字符串；[api.php](file:///c:/inetpub/wwwroot/api.php) 为过程式混写，尚无完整无 HTML 纯状态模型。 |
| **休眠中的 Yii3 骨架** | 存在 [composer.json](file:///c:/inetpub/wwwroot/composer.json)、[config/](file:///c:/inetpub/wwwroot/config)、[public/index.php](file:///c:/inetpub/wwwroot/public/index.php)、[HomeController.php](file:///c:/inetpub/wwwroot/src/Controller/HomeController.php)、[DiscuzTemplateRenderer.php](file:///c:/inetpub/wwwroot/src/View/DiscuzTemplateRenderer.php)。 | 本地无 `vendor/`，多个依赖锁定 `dev-master`，控制器含 PHP 8.0 语法（在当前主力 `PHP 7.4.32` 直接报 `Parse error`），且中间件栈绑定老模板而非前后端分离 API。 |

---

## 2. 目标 Monorepo 仓库蓝图

在完全分离与双端并存过渡完成后，推荐仓库目标树如下（**同仓双包 + 共享只读配置源**）：

```text
phpdts/
├── AGENTS.md                        # AI 与工程规范（随目录迁移同步更新路径）
├── docs/                            # 架构计划、历史变更归档（接管原 pastlogs/）
├── gamedata/config/                 # 【前后端共享权威配置源】11 域 JSON + maps_1/ + map_meta_1.json
│                                    # （或软链/构建复制进 backend/gamedata/config 与 frontend 构建）
├── contracts/                       # 前后端契约文档与自动生成/校验的 TS 类型（phpdts.v2 / WS / DomainEvent）
├── backend/                         # PHP 后端与常驻内存战场服务包
│   ├── bin/                         # CLI 守护与命令行工具（ws_server.php, 原 devtools, 原 bot）
│   ├── config/                      # 环境与数据库连接配置（config.inc.php 迁此，不入 Web Root）
│   ├── gamedata/                    # config/, sql/, cache/, templates/(过渡期), runtime/logs/locks
│   ├── include/                     # 传统引擎核心业务（纯 PHP，剥离全部 JS/CSS）
│   ├── src/Engine/                  # RoomContext, ActorState, RoomInstance, ConfigRepository, Protocol
│   ├── public/                      # 【唯一 Web DocumentRoot】
│   │   ├── index.php                # 统一 Front Controller（/api/* + 过渡期兼容入口分发）
│   │   ├── assets/                  # 传统页面兼容期间所需 img/, map/, js/, css/
│   │   └── web.config               # IIS 规则：/ws -> 127.0.0.1:2346，静态资源优先，其余走 Front Controller
│   ├── composer.json                # 精简清理后的后端依赖定义
│   └── tests/                       # 后端全量回归测试（统一以 backend/ 为基准路径）
├── frontend/                        # 现代前端包（独立构建、独立静态产出）
│   ├── package.json                 # Vite + TypeScript + UI 框架（及 Stage 5 PixiJS/Canvas）
│   ├── vite.config.ts               # 开发期代理 /api 与 /ws 指向本地后端与 WsServer
│   ├── public/                      # 静态游戏图标/地图背景资源引用
│   └── src/
│       ├── api/                     # phpdts.v2 HTTP + WebSocket 客户端与 digest 对齐器
│       ├── stores/                  # 世界/房间/角色/遭遇/聊天状态树
│       ├── pages/
│       │   ├── encyclopedia/        # 百科页（直读配置 JSON，优先上线替代 59% 老模板）
│       │   ├── lobby/               # 大厅、房间管理、个人资料、排行、历史优胜、站内信
│       │   ├── game-text/           # 现代重构版经典文字战场视图
│       │   └── game-canvas/         # [Stage 5] 2D 空间即时互动图形战场视图
│       └── main.ts
├── docker-compose.yml / nginx/      # 指向 backend/public + frontend/dist 与 /ws 反代
└── .github/workflows/deploy.yaml    # 仅打包发布 frontend/dist + backend/(含public，排除tests/docs/dev)
```

---

## 3. 严格执行顺序与依赖路线图（Execution Order Lock）

> **为什么必须严格锁死执行顺序？**
> 1. **先选型定底座（Phase 0），再做 API 纯化（Phase 1）**：否则路由/控制器写到一半再推翻框架决策会直接返工；
> 2. **先做 JSON 协议化（Phase 1），再搬目录拆包（Phase 2）**：目前 31 个根脚本和 48 个带业务逻辑的 `.htm` 与旧路径强绑定，如果在 HTML 耦合未解开时先挪目录，需要为几十个老脚本修相对路径与 `GAME_ROOT` 兼容壳；等核心动作收口至少数端点与 `phpdts.v2` 后再迁移目录，维护面收敛 80%；
> 3. **先立 `backend/public` 唯一站点根与代理边界（Phase 2），再启动 `frontend/`（Phase 3）**：干净的 `/api/*` 与 `/ws` 网关就绪后，Vite 开发代理与产物映射零摩擦接入；
> 4. **先切百科与大厅等外围页（Phase 3A），再切文字对局端（Phase 3B），最后下线 `.htm` 与 `LegacyHtmlAdapter`（Phase 4），最终接 Stage 5 2D 画布（Phase 5）**。

```mermaid
flowchart TD
    P0["Phase 0: 框架选型拍板与安全基线止损\n(定 PHP8.1+Yii3瘦身 或 轻量Native引擎 / 修 record_backend / 清 GA 遗留)"]
    P1["Phase 1: 协议与纯数据 API 收口\n(模板去 eval 与内联 script -> phpdts.v2 纯 JSON ViewModel -> 平台接口补齐)"]
    P2["Phase 2: 仓库清理与 Monorepo 目录重构\n(资产移出 include/cache -> 工具归入 bin/tools -> backend/public 唯一 WebRoot)"]
    P3["Phase 3: 创建 frontend/ 并分三批替换页面\n(3A 静态百科淘汰59%模板 -> 3B 大厅/档案/后台 -> 3C 现代文字对局端)"]
    P4["Phase 4: 传统模板层彻底退役\n(下线 190 个 .htm / parse_template / game20130526.js / LegacyHtmlAdapter)"]
    P5["Phase 5: 接入 Stage 5 即时图形战场\n(frontend 挂载 2D Canvas + 对接 RoomInstance 10-20Hz 空间 Tick)"]

    P0 --> P1 --> P2 --> P3 --> P4 --> P5
```

---

### Phase 0：架构决策冻结与安全/卫生止损（不动目录结构）

- **目标**：消除阻断后续演进的不明确技术债务与直接安全漏洞，锁定后端技术栈。
- **具体任务**：
  1. **后端 HTTP 骨架与 PHP 目标版本（已拍板：路线 A 瘦身）**（详见下文第 4 节 Yii3 深度评估）：
     - [x] **路线 A 首轮瘦身已完成**：已从 `composer.json`、`config/` 与 `src/` 中剪除 `yiisoft/view`、`yiisoft/yii-view`、`yiisoft/csrf`、`yiisoft/session`、`yiisoft/active-record`、`rector` 及 `dev-master` 调试工具，移除 `DiscuzTemplateRenderer` / `ApplicationViewInjection` / `yii-view.php` / `rector.php`，`HomeController` 切换为 `DataResponseFactoryInterface` 无状态 JSON 输出，`config/common/params.php` 自动复用 `config.inc.php` DB 配置；刷新 `composer.lock` 并更新外层 [README.md](file:///c:/inetpub/wwwroot/README.md) 部署要求。
     - [x] **全引擎 PHP 8.1+ 兼容适配已完成**：改造 `RoomContext::bindToGlobals()` / `LegacyBridge::bindRoomToGlobals()` 适配 PHP 8.1+ `$GLOBALS` 只读规则，修复 `game.func.php::init_mapdata()`、`clubslct.func.php`、`templates/default/dialogue.htm`、`profile.htm` 与 `LegacyHtmlAdapter` 在 PHP 8.1 下的强类型/未定义常量/空计数问题；全部 16 套回归测试已在 `PHP 8.1` 与 `PHP 7.4` 双环境同步验证通过。
  2. **清理明显历史遗留与安全风险**：
     - [x] [record_backend.php](file:///c:/inetpub/wwwroot/record_backend.php)：补全登录账号与权限校验（未登录返回 HTTP 403），强制基于已登录 `$cuser` 消毒目录并限制载荷大小；[record.js](file:///c:/inetpub/wwwroot/include/record.js) 与 [header.htm](file:///c:/inetpub/wwwroot/templates/default/header.htm) 默认改为未开启录制，仅手动触发。
     - [x] [index.php](file:///c:/inetpub/wwwroot/index.php#L137-L143)：清理尾部失效 XHTML 与 `google-analytics.com/ga.js` 片段。
     - [x] **A1（`header.htm:9` 第三方统计开关化）**：已改为受 [system.php](file:///c:/inetpub/wwwroot/gamedata/system.php#L12-L15) `$allowumami`（默认 `0` 关闭）、`$umami_src`、`$umami_website_id` 控制，并在后台 [systemmng.php](file:///c:/inetpub/wwwroot/include/admin/systemmng.php) 开放配置开关；
     - [x] **已确认冻结决策（2026-11-23）**：
       - **A2（`vendor/` 与 `pdo_mysql`）**：不改宿主机 `C:\soft\8.1\php.ini`，已通过 `composer install --no-dev --no-scripts --ignore-platform-req=ext-pdo_mysql` 安装精简依赖至 `vendor/`；线上运行 `ConnectionPDO`/`yiisoft/db-mysql` 时再由用户启用 `extension=pdo_mysql`；
       - **A3（Phase 2 时机）**：Phase 1 全量纯 JSON API 收口及双端测试通过，等待确认前端文字端/技术栈定位后进入 Phase 2；
       - **A4（Phase 3 前端选型）**：暂保留现有 PHP 模板 UI 稳定运行，正在评估继续沿用文字版前端分包 vs 切换现代 SPA 技术栈的工作量。
- **Phase 0 验收门槛**：全套 16 个测试全绿；IIS 页面无异常外链、无未鉴权写盘漏洞。

---

### Phase 1：契约统一与无 HTML 注入的纯 JSON 接口收口

> **前置条件**：Phase 0 技术栈决策已锁定。  
> **核心原则**：**先做到“同一个后端动作，既能吐兼容老页面的 `innerHTML`，也能吐不带 HTML 标签的纯数据 `phpdts.v2`”**。

- **具体任务**：
  1. **消除后端返回体中的 `<script>` 控制流副作用**：
     - [x] 将 [game.php](file:///c:/inetpub/wwwroot/game.php) 与 [game.func.php](file:///c:/inetpub/wwwroot/include/game.func.php)（`init_bgm`）中的服务端内联 `<script>` 副作用移除，冷却定时器与对话框改为 `engine_log()->appendCooldownTimer()` + `ActionResult` 元数据 + [game.htm](file:///c:/inetpub/wwwroot/templates/default/game.htm) 模板声明式钩子。
  2. **合并 `api.php` 与 `JsonProtocolAdapter`，补全对局 ViewModel**：
     - [x] 新增 [ViewModelBuilder.php](file:///c:/inetpub/wwwroot/src/Engine/Adapter/ViewModelBuilder.php)，从 `RoomContext` + `ActorState` + `ActionResult` 提取零 HTML/零脚本的纯数据 `viewModel`（`world` / `actor` / `actions` / `logs` / `uiHints`）。
     - [x] 升级 [JsonProtocolAdapter.php](file:///c:/inetpub/wwwroot/src/Engine/Adapter/JsonProtocolAdapter.php)、[command.php](file:///c:/inetpub/wwwroot/command.php)、[game.php](file:///c:/inetpub/wwwroot/game.php) 与 [api.php](file:///c:/inetpub/wwwroot/api.php)，支持 `?format=v2&no_html=1`（及 `X-Protocol: phpdts.v2`）纯数据返回并保留向后兼容。
  3. **补齐非对局平台端 JSON API 端点**：
     - [x] **认证态双兼容**：扩展 [TokenAuth.php](file:///c:/inetpub/wwwroot/src/Engine/Gateway/TokenAuth.php) (`issueAccessToken` / `verifyAccessToken`) 与 [ApiAuthService.php](file:///c:/inetpub/wwwroot/src/Service/ApiAuthService.php)，同时支持 Bearer Token 与老 Cookie (`{$tablepre}user`/`{$tablepre}pass`)；新增参数化 SQL 网关 [ApiDatabase.php](file:///c:/inetpub/wwwroot/src/Service/ApiDatabase.php)（`pdo_mysql` 优先、`mysqli` 自动回退）。
     - [x] **平台 API 分组补齐**：在 slimmed Yii3 [routes.php](file:///c:/inetpub/wwwroot/config/web/routes.php) 挂载 `/api/v2/health`、`/api/v2/config/*`（`ETag` + `304` 缓存）、`/api/v2/auth/*`、`/api/v2/user/profile`、`/api/v2/messages*`、`/api/v2/lobby/*`（大厅/新闻/存活/排行/优胜/地图）、`/api/v2/rooms*` 及 `/api/v2/admin/status`（[ConfigController.php](file:///c:/inetpub/wwwroot/src/Controller/Api/ConfigController.php)、[AuthController.php](file:///c:/inetpub/wwwroot/src/Controller/Api/AuthController.php)、[UserController.php](file:///c:/inetpub/wwwroot/src/Controller/Api/UserController.php)、[LobbyController.php](file:///c:/inetpub/wwwroot/src/Controller/Api/LobbyController.php)、[AdminController.php](file:///c:/inetpub/wwwroot/src/Controller/Api/AdminController.php)）。
- **Phase 1 验收门槛**：
  - [x] 新增 [test_engine_phase1_api.php](file:///c:/inetpub/wwwroot/tests/test_engine_phase1_api.php)，已在 PHP 7.4 与 PHP 8.1 双环境及全部 17 套回归测试套件验证通过（IIS 下现有文字端页面正常运行）。

---

### Phase 2：Monorepo 仓库清理与物理隔离重组

> **前置条件**：Phase 1 核心契约稳固，API 入口已可枚举与统一代理。  
> **目标**：把 **Web 公开目录** 与 **服务端代码/配置文件** 物理隔离开，消灭根目录 37 个 `.php` 与资产混堆状态。

- **具体步骤（建议分两步合入，严防路径断裂）**：
  - **Step 2A（静态资产与边缘工具先行迁出 — 已完成）**：
    1. [x] 建立独立静态资产区：将 `include/*.js` + `include/javascript/jquery.min.js` 迁至 `public/assets/js/`，将 `gamedata/cache/*.{css,scss}` 迁至 `public/assets/css/`（修正 CSS `url("../../../img/")` 路径），将 `damage_calculator.html` + `damage_calc.js` 迁至 `public/tools/`，并更新 [header.htm](file:///c:/inetpub/wwwroot/templates/default/header.htm) 引用路径。
    2. [x] 边缘脚本与历史归档：将 `devtools.php` 迁入 [bin/devtools.php](file:///c:/inetpub/wwwroot/bin/devtools.php)（支持 CLI `--action=...` 与非 CLI 管理员校验），`botservice.php` 并入 [bot/botservice.php](file:///c:/inetpub/wwwroot/bot/botservice.php)，历史 `pastlogs/` 16 个更新日志归档进 `docs/pastlogs/`。
  - **Step 2B（`backend/` 归位与 `backend/public/` 唯一 WebRoot 切换 — 已完成）**：
    1. [x] 将服务端整体迁入 `backend/`（`src/`, `include/`, `gamedata/`, `bin/`, `bot/`, `config/`, `templates/`, `tests/`, `vendor/`, `install/`, `runtime/`, `.env`, `config.inc.php` 及兼容期 32 个过程入口），媒体资源 `img/`、`map/`、`records/` 及 `favicon.ico`/`BRLOGO.jpg` 归位至 `backend/public/`。
    2. [x] 升级 `backend/public/index.php` 统一 Front Controller（`/api/v2/*` & `/health` 走 Yii3 JSON 网关，白名单老入口在 `chdir(backend/)` 下兼容执行，直接探测 `config.inc.php`/`gamedata/`/`include/` 一律拦截返回 404；保护 `records/*.txt` 返回 403）。
    3. [x] 同步更新：`backend/public/web.config`、`nginx/conf.d/default.conf`、`Dockerfile`、`.github/workflows/deploy.yaml`、`.gitignore`、`AGENTS.md`、`README.md` 与 `backend/templates/default/header.htm` / `style_20190718.css`。
- **Phase 2 验收门槛（已全量通过 2026-11-23）**：
  - [x] 文件级物理隔离与 Front Controller 测试（[test_phase2_layout.php](file:///c:/inetpub/wwwroot/backend/tests/test_phase2_layout.php)、[test_engine_phase1_api.php](file:///c:/inetpub/wwwroot/backend/tests/test_engine_phase1_api.php) 等）通过；实机 HTTP 验证 `/api/v2/*`、兼容老入口 `/` 与 `/index.php` 200 及越权探测 `config.inc.php`/`gamedata/sql/all.sql` 返回 404、`records/*.txt` 返回 403。
  - [x] 本机 IIS 站点物理路径切换至 [backend/public/](file:///c:/inetpub/wwwroot/backend/public) 后，实测 **18/18** 全套回归在 `PHP 7.4` 与 `PHP 8.1` 双环境下零失败（含 [test_engine_stage1_bridge.php](file:///c:/inetpub/wwwroot/backend/tests/test_engine_stage1_bridge.php) 与 [test_engine_stage3_ws.php](file:///c:/inetpub/wwwroot/backend/tests/test_engine_stage3_ws.php) 的 IIS 80 端口与 `/ws` 握手验收）。

---

### Phase 3：落地 `frontend/`（Vue 3 独立包）、远端部署适配与渐进替换

> **前置条件**：Phase 2 目录隔离与 `backend/public/` 统一 WebRoot 已全部通过 18/18 验收；本机 IIS 已切换至 **PHP 8.1.25**（实测 `http://127.0.0.1/api/v2/health`、`http://127.0.0.1/api/v2/config/system`、`http://127.0.0.1/index.php` 均返回 `200 OK`，`mysqli` 与 `pdo_mysql` 均已就绪）。  
> **前端技术栈已拍板**：**Vue 3（`<template>` SFC 贴近 HTML）+ TypeScript + Vite + Pinia + Vue Router + Tailwind CSS v4 + CSS 主题变量 + 强类型 `contracts/` SDK**。

#### Step 3.0：本地工具链与远端服务器部署架构改造（已完成 2026-11-23）
- [x] **Node.js 工具链与独立前端包初始化**：完成 `Node v26.13.1` / `npm 11.20.0` 验证，新建 [contracts/](file:///c:/inetpub/wwwroot/contracts)（共享 TS 类型契约）与 [frontend/](file:///c:/inetpub/wwwroot/frontend)（Vue 3 SFC + TypeScript + Vite + Pinia + Vue Router + Tailwind CSS v4）。
- [x] **无缝切换部署模型与可选 CORS 网关**：
  - [Vite 配置](file:///c:/inetpub/wwwroot/frontend/vite.config.ts) 支持通过 `VITE_APP_BASE`（默认 `/app/` -> 输出至 `backend/public/app/`，或设为 `/` 独立部署）与 `VITE_API_BASE` 一键切换，且构建后纯静态托管，**远端服务器无需 Node.js**；
  - 新增按需生效的 [CorsMiddleware.php](file:///c:/inetpub/wwwroot/backend/src/Middleware/CorsMiddleware.php)（同域默认零开销，独立域名部署时仅需配置 `CORS_ALLOWED_ORIGINS`）。
- [x] **远端服务器部署配置全平台补齐（Docker / Nginx / Apache / FTP / IIS）**：
  - **GitHub Actions FTP（[.github/workflows/deploy.yaml](file:///c:/inetpub/wwwroot/.github/workflows/deploy.yaml)）**：补齐 PHP 8.1 `composer install --no-dev` 与 Node `npm run build` 流程，`exclude:` 屏蔽 `frontend/` 源码与 `node_modules/`，只上传后端与编译后的 `backend/public/app/`；
  - **Docker / Linux VPS（[Dockerfile](file:///c:/inetpub/wwwroot/Dockerfile)、[docker-compose.yml](file:///c:/inetpub/wwwroot/docker-compose.yml)、[nginx/conf.d/default.conf](file:///c:/inetpub/wwwroot/nginx/conf.d/default.conf)）**：升级为 Node + Composer + PHP 8.1-FPM 三阶段构建，新增独立 `ws` 容器运行 [ws_server.php](file:///c:/inetpub/wwwroot/backend/bin/ws_server.php)，修正 `/ws` 上游并配置 `/app` SPA History 回退与长缓存；
  - **Apache / IIS**：新增 [backend/public/.htaccess](file:///c:/inetpub/wwwroot/backend/public/.htaccess) 并同步更新 [web.config](file:///c:/inetpub/wwwroot/backend/public/web.config) 与 [backend/public/index.php](file:///c:/inetpub/wwwroot/backend/public/index.php) 的 `/app/*` History 回退。

#### 按依赖顺序分 4 个独立交付批次推进
- **Batch 3A：百科图鉴与伤害计算工具（已完成并完成原版美术风格复原 2026-11-23）**
  - [x] **后端 Config API 扩展**：在 [ConfigController.php](file:///c:/inetpub/wwwroot/backend/src/Controller/Api/ConfigController.php) 与 [routes.php](file:///c:/inetpub/wwwroot/backend/config/web/routes.php) 新增 `GET /api/v2/config/maps`、`GET /api/v2/config/titles`、`GET /api/v2/config/clubskills`、`GET /api/v2/config/vnmix` 与官方分组 NPC 端点 `GET /api/v2/config/npc_help`（修正 `img/n_{icon}.gif` 与悬停 `.icona` 差分索引）。
  - [x] **原版视觉与布局复原**：基于 `style_20190718.css`、`header.htm`、`headlink.htm`、`footer.htm`、`style_messages.20180221.css` 全量复原 `#111` + `img/PB.gif` 背景、`#cceafa` 标题、`>>` 顶部导航与紫色下拉菜单、`.b1`/`.b3` 墨绿暗黑边框表格、`[tooltip]` 霓虹浮层及传统脚注；重构 `NpcsView`、`MapsView`、`MixView`、`ItemsView`、`GuideView`、`CalculatorView` 贴合传统 `.htm` 排版。

- **Batch 3B：游戏外围与大厅系统（已完成 2026-11-23）**
  - [x] **后端 REST 升级与入场控制器**：
    1. 新增 [GameEntryController.php](file:///c:/inetpub/wwwroot/backend/src/Controller/Api/GameEntryController.php)（`GET/POST /api/v2/game/entry`），兼容 `v4_clean` 与 `v3_compat` 表结构，提供入场社团抽选（`t1_list`/`t2_list`）、头衔校验与角色初始化激活；
    2. 扩展 [LobbyController.php](file:///c:/inetpub/wwwroot/backend/src/Controller/Api/LobbyController.php)（`state` 公告/未读/倒计时、`news` 结构化战况与聊天频道、`alive` `PlayerRowCodec::decodeRow` 解码 `teamIconImg`、`winners` 战果详情/历代文本与 `.gz` 回放链接）；
    3. 扩展 [UserController.php](file:///c:/inetpub/wwwroot/backend/src/Controller/Api/UserController.php)（成就分类/图标解析与 `POST /api/v2/user/daily/refresh` 每日挑战刷新），并修复 [ApiDatabase.php](file:///c:/inetpub/wwwroot/backend/src/Service/ApiDatabase.php) PDO `LIMIT ?` 整型绑定。
  - [x] **前端 Batch 3B 页面交付**：交付传统布局一致的 [HomeView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/HomeView.vue)（状态统计、实时倒计时、登录控制台、公告与建房/加房面板）、[RegisterView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/RegisterView.vue)、[EntryView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/EntryView.vue)（含 `validover` 回执）、[MapStatusView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/MapStatusView.vue)、[NewsView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/NewsView.vue)、[AliveView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/AliveView.vue)、[WinnerView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/WinnerView.vue)、[RankView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/RankView.vue)、[ProfileView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/ProfileView.vue) 与 [MessagesView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/MessagesView.vue)。

- **Batch 3C-0：对局纯 JSON 协议收口与地图轮换池同步（已完成 2026-11-23）**
  - [x] **打通 WS 纯 JSON 控制流**：改造 [BattleActionRunner.php](file:///c:/inetpub/wwwroot/backend/src/Engine/Battle/BattleActionRunner.php)、[JsonProtocolAdapter.php](file:///c:/inetpub/wwwroot/backend/src/Engine/Adapter/JsonProtocolAdapter.php) 与 [WsServer.php](file:///c:/inetpub/wwwroot/backend/src/Engine/Gateway/WsServer.php)，支持 `?protocol=phpdts.v2&no_html=1` 协商、`no_html => true` 纯结构化脉冲（附 `newLogs` 与 `viewModel`，省略旧 HTML 片段）及 WS 上行聊天 `type: 'chat'`；
  - [x] **补全 [ViewModelBuilder.php](file:///c:/inetpub/wwwroot/backend/src/Engine/Adapter/ViewModelBuilder.php) 缺失子面板模型并适配轮换池**：补齐安全箱（`depot`）、合成/元素合成（`emixInfo`）、探索记忆（`smeo`）、探索队列（`searchQueue`）、雷达（`radar`）、剧情对话（`dialogue`）、社团 21/37 状态（`club21`/`club37`/`clbparaFlags`）、技能等级与升级消耗（`skills`）、商店分类与队伍态（`shopCategories`/`team`），并按 `game.mapinfo` 轮换分支解析房间有效地图；
  - [x] **抽离聊天与结算接口 & 同步大厅轮换池**：新增 [GameRestController.php](file:///c:/inetpub/wwwroot/backend/src/Controller/Api/GameRestController.php)（`GET /api/v2/game/session`、`GET/POST /api/v2/game/chat`、`GET /api/v2/game/end`）；同步更新 [LobbyController.php](file:///c:/inetpub/wwwroot/backend/src/Controller/Api/LobbyController.php)（`map`/`news`/`alive` 基于 `game.mapinfo` 活跃轮换地图与分支 0/1 坐标元数据）、[MapsView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/MapsView.vue) 与 [MapStatusView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/MapStatusView.vue) 的轮换池标注与空分支回退展示。

- **Batch 3C-1：现代重构版经典文字对局客户端（已完成 2026-11-23）**
  - [x] 新增 [gameStore.ts](file:///c:/inetpub/wwwroot/frontend/src/stores/gameStore.ts)、[GameView.vue](file:///c:/inetpub/wwwroot/frontend/src/views/GameView.vue) 与 [GameModals.vue](file:///c:/inetpub/wwwroot/frontend/src/components/GameModals.vue)（接入 `/game` 路由并联动大厅/入场直达，同时保留 `[切传统页]` 回退入口）：基于 `phpdts.v2`（WebSocket 优先 + `command.php?format=v2&no_html=1` 自动兜底）实现战区/禁区预警与轮换分支识别、移动/探索队列读条、装备/背包 0–6 槽卡组、遭遇战/尸体搜刮/商店/合成/元素合成/安全箱/社团专精/队伍/技能表/雷达弹窗、剧情开场白、实时聊天与战场进行状况切换、以及经典热键绑定。

- **Batch 3C-2：管理后台渐进 REST 化（不阻塞玩家端上线）**
  - 在过渡期内，拥有权限的管理员仍可通过 [backend/public/index.php](file:///c:/inetpub/wwwroot/backend/public/index.php) 白名单无缝使用 [admin.php](file:///c:/inetpub/wwwroot/backend/admin.php) 全部 17 个管理面板；随后逐步扩展 [AdminController.php](file:///c:/inetpub/wwwroot/backend/src/Controller/Api/AdminController.php)，优先将高频工具（`systemmng`、`roommng`、`gameinfomng`、`jsoncfgmng`、`npcdictmng`、`resourcemng`）迁入 `/api/v2/admin/*` 与前端管理工作台。

- **Phase 3 验收门槛**：Batch 3A → 3B → 3C-1 各阶段前后端均可独立构建验证；玩家从登录、大厅、建房/进房、开局、全流程文字战斗、聊天到结算优胜回放可 100% 在 `frontend/` 内闭环完成，全量后端与前端回归绿灯，`.github/workflows/deploy.yaml`、`nginx/` 与 `web.config` 同步接入前端构建产物。

---

### Phase 4：传统服务端模板层彻底退役

> **前置条件**：Phase 3A–3C 上线稳定且确认不再需要老文字端 HTML 回退路径。

- **清理清单**：
  1. 彻底移除 `templates/default/`（190 个 `.htm` 与 `templates.lang.php`）、`include/template.func.php`、`gamedata/templates/` 编译目录。
  2. 移除 `LegacyHtmlAdapter`、旧静态脚本 `game20130526.js`/`common.js`/`record.js`/`json.js`/`pako.js` 与 3 份旧 CSS（或收归历史归档分支）。
  3. 清理 `command.php` / `game.php` / `index.php` 的旧兼容入口与 `is_new` 分叉，`ActionResult` 不再生成 `$log` HTML，全面收口为结构化事件数组。
  4. 按需要评估是否在此时把完全无耦合的 `frontend/` 拆往独立仓库（仅此时拆分才具备成熟前提）。

---

### Phase 5：承接引擎路线二 Stage 5 — 即时互动图形战场

> **前置条件**：前后端已纯数据化通信、Monorepo `frontend/` + `backend/bin/ws_server.php` 契约稳定。

- **实施对接**：
  1. 在 `backend/src/Engine/` 中为 `gamecfg=3` 扩展局部地图 `spatial` 状态（`(x, y, vx, vy, radius, facing)`），复用 `RoomInstance` 开启 `10–20Hz` 空间 Tick 与 AOI 视野裁剪推送。
  2. 在 `frontend/src/pages/game-canvas/` 中集成 2D Canvas / WebGL 引擎（如 PixiJS / Phaser），读取与经典模式完全一致的 `maps_1/`、`map_meta_1.json` 与 `npc_dict_1.json` 资产。
  3. **终态成果**：经典文字战棋 UI 与 2D 即时动作 UI 作为 `frontend/` 的两套表现层视图共存，共享同一套规则引擎、玩家账号体系与配置中心。

---

## 4. Yii3 骨架专项评估：前后端大改后的适配度与取舍对比

> 对仓库现有 Yii3 配置与文件（[composer.json](file:///c:/inetpub/wwwroot/composer.json)、[config/](file:///c:/inetpub/wwwroot/config)、[HomeController.php](file:///c:/inetpub/wwwroot/src/Controller/HomeController.php)、[DiscuzTemplateRenderer.php](file:///c:/inetpub/wwwroot/src/View/DiscuzTemplateRenderer.php)）做代码级实测诊断，评估其在本项目目标终态中的真实适配度。

### 4.1 现状客观审计（事实基线）
1. **当前并未启用且与主力 PHP 7.4 不兼容**：
   - 本地不存在 `vendor/` 目录；现有 Web 入口全部走过程式 `*.php` + [include/engine.inc.php](file:///c:/inetpub/wwwroot/include/engine.inc.php) 原生 PSR-4 加载器。
   - [HomeController.php](file:///c:/inetpub/wwwroot/src/Controller/HomeController.php#L14) 与 [DiscuzTemplateRenderer.php](file:///c:/inetpub/wwwroot/src/View/DiscuzTemplateRenderer.php#L24) 使用了 PHP 8.0 构造器属性提升语法；实测 `C:\soft\7.4\php.exe -l` **直接报 `Parse error` 失败**，仅 `C:\soft\8.1\php.exe -l` 通过（而当前线上测试与 [AGENTS.md](file:///c:/inetpub/wwwroot/AGENTS.md) 规范主力运行时为 `PHP 7.4.32`）。
2. **现存配置面向“老模板服务端渲染”，而非“前后端分离 API”**：
   - [config/web/di/yii-application.php](file:///c:/inetpub/wwwroot/config/web/di/yii-application.php) 默认挂载了全套有状态 HTML 表单中间件：`ErrorCatcher`、`SessionMiddleware`、`CsrfMiddleware`、`Router`；
   - [config/web/di/yii-view.php](file:///c:/inetpub/wwwroot/config/web/di/yii-view.php) 将 `WebView` 绑定给 `DiscuzTemplateRenderer` 去渲染 `.htm`；
   - [config/common/params.php](file:///c:/inetpub/wwwroot/config/common/params.php) 仍写死着历史数据库账号（`root/mylittlepony`），未对接 [config.inc.php](file:///c:/inetpub/wwwroot/config.inc.php)；
   - `composer.json` 中多个核心数据组件仍锁定为 **`dev-master`**（`yiisoft/db`、`yiisoft/db-mysql`、`yiisoft/active-record`、`yiisoft/request-model`、`yiisoft/yii-middleware`、`yiisoft/yii-debug*`、`yiisoft/yii-gii`）。

---

### 4.2 前后端大改后的适配度分场景评估

未来后端由**两大独立运行时**构成，Yii3 在两者上的适配度截然不同：

#### 1. 常驻内存战场端 & WebSocket 网关（[bin/ws_server.php](file:///c:/inetpub/wwwroot/bin/ws_server.php) + `RoomInstance`）
- **适配度：低（不适合引入 Yii3）**
- **原因**：
  - Yii3 `yii-runner-http` / `Application` 的核心设计前提是 PSR-7 **HTTP 请求-响应模型**，不原生管理长连接 WebSocket 帧编解码（[WsFrameCodec.php](file:///c:/inetpub/wwwroot/src/Engine/Gateway/WsFrameCodec.php)）、`1Hz RoomTimer` 心跳或 Stage 5 的 `10–20Hz` 内存 Tick 循环。
  - 在高频常驻循环里复用 Yii 容器/ActiveRecord 极易引入请求级状态残留与隐性 GC 开销；当前纯正、零外部依赖的 `src/Engine/Battle/` + `src/Engine/Gateway/` 反而是最轻最快的最优解。

#### 2. 平台端 HTTP REST API 网关（账号、大厅、房间管理、百科、排行、站内信、管理后台 REST）
- **适配度：中高 —— 但前提是“统一升至 PHP 8.1+ 并对现存 Yii3 配置做大幅瘦身”**
- **在大改后它能带来的实质优势**：
  1. **标准化 PSR-7 / PSR-15 中间件管道**：用路由分发和标准中间件替代 37 个根目录文件里的大量 `if(!$cuser||!$cpass) ...` 重复鉴权模板代码，方便统一接入 CORS、Bearer Token 解析、速率限制与 JSON 异常拦截（`FormatDataResponseAsJson`）。
  2. **优雅的分组路由（`yiisoft/router-fastroute`）**：天然契合前后端分离 `/api/v2/auth/*`、`/api/v2/rooms/*`、`/api/v2/admin/*` 与静态配置只读路由的统一声明，告别在每个 `.php` 顶部手工 `define('CURSCRIPT', ...)`。
  3. **DI 容器与可测试性（`yiisoft/di` + `yiisoft/definitions`）**：能把目前靠 `engine_room()` / `engine_kernel()` 静态单例串联的服务转为规范构造注入，各 Controller/Handler 极易做隔离单元测试，减少对 `$GLOBALS` 的残余依赖。
  4. **参数化数据库抽象（`yiisoft/db-mysql`）**：平台端低频持久化表（`users`, `winners`, `messages`, `vnmixitem`）若改用 `ConnectionPDO` 参数化查询与迁移管理，可彻底根除历史字符串拼接 SQL（如 `WHERE username='$cuser'`）带来的 SQL 注入与数据类型隐患。
- **现存缺点与隐含改造成本**：
  1. **包体量大、版本链锁维护成本高**：仅仅为了充当轻量 JSON API 路由器，安装现行 `composer.json` 会引入 30+ 依赖包及多个不稳定的 `dev-master` 组件；且生产部署若仍采用 FTP 同步，每次携带 `vendor/` 上万个小文件会极大拖慢部署。
  2. **老代码 PHP 8.1 全量兼容回归成本**：若为使用新版 Yii3 而全面把主服务运行环境切到 `C:\soft\8.1\php.exe` / `php:8.1-fpm`，必须对 `include/` 下所有过程式旧代码（如隐式变量、动态 `$array['key']` 未初始化访问、已废弃特性等 PHP 8.1 严格 Error/Deprecation）做一轮完整全量回归排查。
  3. **当前骨架必须“先拆掉一半再重构”**：原 `SessionMiddleware`、`CsrfMiddleware`、`yiisoft/view`、`DiscuzTemplateRenderer`、`ApplicationViewInjection` 全部属于旧渲染体系，前后端分离下不但无用还会拦截纯 Token JSON 请求，必须摘除。

---

### 4.3 最终选型对比矩阵与务实建议

| 对比维度 | **路线 A：瘦身版 Yii3 作为平台 API 网关** | **路线 B：基于 `src/Engine/` 自研轻量 API 内核（+ 极简 PSR 路由）** |
| :--- | :--- | :--- |
| **PHP 版本要求** | 须全库切至 **PHP 8.1+**（对齐 `Dockerfile`） | **PHP 7.4 / 8.1 双兼容**（零阻断平滑迁移） |
| **核心优势** | 路由/DI/PSR-15 中间件/PDO 查询器工业级完备，适合后续快速膨胀的平台系统（赛季、RBAC 后台、OAuth、OpenAPI） | 沿用现有 `src/Engine/` + `GameKernel` + `ConfigRepository`，零重框架黑盒，进程极快，FTP 部署无需传上万个 `vendor` 小文件 |
| **与 `WsServer` 协作** | `WsServer` 仍需独立轻量运行，`Yii3` 只管 HTTP 层（需共享部分 Repository） | HTTP API 与 `WsServer` 共用同一套极简 `src/Engine/` 服务层，零双份模型维护 |
| **改造工期与风险** | 中偏高（安装锁稳定版依赖 + 清空旧 View/CSRF 绑定 + 全量适配 PHP 8.1 兼容性） | **低（风险可控，与 Phase 0–3 最顺滑衔接）** |
| **后续可维护性** | 若团队熟悉标准现代 PHP 框架工程规范，长期扩展性极强 | 若需新增少量中间件/DTO校验需自行补薄层（~300–500 行），代码自足透明 |

#### 结论建议
- **如果未来“平台侧业务”重度扩展**（如独立社交社区、复杂后台多权限体系、OAuth/第三方接入、规范化大型团队协作）且准备告别 FTP + 升级全站至 `PHP 8.1+` 容器化发布：
  **保留 Yii3 仅作为 HTTP JSON API 网关**，但在 **Phase 0 立即清理掉 `yiisoft/view`、`DiscuzTemplateRenderer`、`CsrfMiddleware`、`yii-gii` 与 `dev-master` 锁**，锁定稳定版本并重新定位 `public/index.php` 只做 REST 分发；战场内存与 WS 仍由 `src/Engine/` 独立运行。
- **如果当前核心目标是以最高确定性、最小复杂度落地“Monorepo + 前后端分离 + Stage 5 2D 即时战场”**（继续沿用轻量部署与现有经过 16 套测试严密验证的引擎内核）：
  **建议采用路线 B（彻底清理废弃的 Yii3 半残留骨架）**，把 `src/Engine/` 演进为统一的后端内核——前端控制器只保留极薄路由器（原生或仅引 `nikic/fast-route` 等极轻单包），可避免同时维护“过程式旧逻辑 + 轻量 Engine + 休眠 Yii3”三套范式的认知割裂，把开发精力 100% 集中到 **纯 JSON 契约（Phase 1）** 与 **`frontend/` 新前端建设（Phase 3 / Stage 5）**。
