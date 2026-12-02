# 常磐大逃杀（PHPDTS）核心引擎与机制渐进重构总计划

> 本文档作为后续引擎重构与路线二演进（玩家平台端与内存战场端隔离 + WebSocket 实时事件流 + 即时互动图形战场）的总蓝图与进度追踪基线。所有后续开发均应遵循本文档定义的阶段边界、兼容性规范与里程碑验收标准。

---

## 1. 文档定位与总体原则（Overview & Guiding Principles）

### 1.1 终极目标（路线二）
将系统从当前的 **“全过程式 PHP + 全局变量 + HTTP 点击刷新”** 平滑演进为：
- **玩家平台端（Lobby / Platform Server）**：继续保留现有 PHP + MySQL（账号、成就、头衔、切糕积分、房间匹配、管理后台、历史战报）。
- **游戏战场端（Battle / Room Server）**：独立常驻内存进程，以房间为单位维护对局状态与主动心跳时钟，通过 **WebSocket** 向客户端实时推送事件与增量状态。
- **双前端模式并存**：在底层统一事件驱动模型之上，先让**经典文字模式**获得实时自发刷新能力，最终扩展出支持 **10–20Hz 局部空间同步与 Canvas/WebGL 即时图形交互**的新战场模式。

### 1.2 演进铁律（绞杀者模式 / Strangler Fig）
1. **随时可运行、随时可回退**：
   - 严禁大爆炸式断档重写。每一个子里程碑合入后，现有文字版入口（[index.php](file:///c:/inetpub/wwwroot/index.php)、[valid.php](file:///c:/inetpub/wwwroot/valid.php)、[game.php](file:///c:/inetpub/wwwroot/game.php)、[command.php](file:///c:/inetpub/wwwroot/command.php)、[chat.php](file:///c:/inetpub/wwwroot/chat.php)）与 `tests/test_*.php` 回归测试必须全部绿灯通过。
2. **PHP 7.4 语法兼容与零重依赖**：
   - 当前生产与测试运行时为 `C:\soft\7.4\php.exe`（PHP 7.4.32）。`src/Engine/` 下所有新增类库允许使用 PHP 7.4 类型属性（Typed Properties）与返回类型声明，**严禁使用 PHP 8.0+ 特性**（如构造器属性提升、`match` 表达式、联合类型、命名参数）。
   - 通过轻量级引导文件 `include/engine.inc.php`（内含原生 `spl_autoload_register` 映射 `NMForce\PHPDTS\Engine\` → `src/Engine/`）按需加载引擎类，**不强依赖 `vendor/autoload.php` 或 Yii3 运行时**，保证命令行测试与 IIS 生产入口零额外开销。
3. **先解耦状态与表现，再切换传输与进程**：
   - **阶段一（对象化）** 与 **阶段二（事件化）** 完全在现有 HTTP / IIS 架构内完成，不改变运维部署形态。
   - **阶段三（WebSocket）** 与 **阶段四（双端内存隔离）** 在底层对象与事件契约稳固后接入常驻网关。
   - **阶段五（即时图形战场）** 基于前四阶段产出的“内存房间状态机 + 事件协议”扩展 2D 空间坐标与渲染层。
4. **编码规范**：
   - 所有源码、配置与文档严格保存为 **UTF-8 无 BOM**（遵循 [AGENTS.md](file:///c:/inetpub/wwwroot/AGENTS.md)）。

---

## 2. 五阶段路线图与里程碑总表（Roadmap & Milestones）

### 2.1 架构演进流向图

```mermaid
flowchart LR
    P0["现状：过程式 PHP\n$GLOBALS + HTTP 点击刷新"] --> P1["M1 阶段一：状态与上下文对象化\nRoomContext / ActorState / LegacyBridge\n(保留 HTTP + 文字 UI)"]
    P1 --> P2["M2 阶段二：结算与表现解耦\nActionResult + DomainEvent\n(文字 UI 改由事件适配器驱动)"]
    P2 --> P3["M3 阶段三：WebSocket + 主动心跳\n常驻网关接管 1Hz RoomTimer\n(文字版实现零延迟主动推送)"]
    P3 --> P4["M4 阶段四：玩家端与战场端隔离\n对局全内存化 + 单队列串行结算\n(数据库退出战斗热路径)"]
    P4 --> P5["M5 阶段五：即时图形战场 (路线二)\n10-20Hz 空间 Tick + Canvas/WebGL\n(经典文字模式与图形模式并存)"]
```

### 2.2 里程碑总览表

| 里程碑 | 阶段名称 | 核心目标与关键产出 | 运维/部署影响 | 阶段验收门槛 |
| :--- | :--- | :--- | :--- | :--- |
| **M1** | **阶段一：状态与上下文对象化** | 盘点并收口全局状态；落地 `ConfigRepository`、`RoomContext`、`ActorState`、`LegacyBridge`、`GameKernel`；核心链路试点去 `$GLOBALS` / `extract()`。 | 无变化（纯 PHP / HTTP） | 新增 `tests/test_engine_stage1_bridge.php` 与现有全套 `tests/test_*.php` 全过。 |
| **M2** | **阶段二：结算与表现解耦（事件化）** | 落地 `ActionResult` 与 `DomainEvent`；剥离逻辑层直接拼接 `$log` HTML 与模板名；实现 `LegacyHtmlAdapter` 与 `JsonProtocolAdapter` 双输出；可先用增量轮询验证自发刷新。 | 无变化（可附带增量轮询） | 同一底层动作可同时输出兼容文字 `innerHTML` 与纯结构化 JSON 事件流。 |
| **M3** | **阶段三：WebSocket 接入与服务端主动心跳** | 引入 Workerman / Swoole 常驻进程；`advance_gamestate()` 升级为 1Hz 主动 `RoomTimer`；建立 `ws://` 频道实现遭遇/受伤/禁区/聊天实时推送。 | 需常驻进程守护 + Nginx/IIS WS 反代 | 不点击页面即可秒级收到遭袭提示、禁区警报、存活数变化与聊天。 |
| **M4** | **阶段四：玩家服务端与内存战场端隔离** | 房间开局将地图/NPC/道具全量载入内存 `RoomInstance`；同房间指令单队列串行无锁结算；定期异步快照 + 局末回写 MySQL。 | 平台端与战场端通过 Token / 内网 RPC 通信 | 压测下消除 `players`/`mapitem` 并发竞态与 SQL 热路径瓶颈，支持断点恢复。 |
| **M5** | **阶段五：即时互动图形战场（路线二）** | `ActorState` 扩展局部地图 2D 坐标 `(x, y, vx, vy, radius)`；10–20Hz 空间 Tick + AOI 裁剪广播；接入 Canvas/WebGL 图形前端。 | 增加空间帧同步流量（按需切二进制） | 图形模式与文字模式基于同一 `ConfigRepository` 与规则内核稳定并存。 |

---

## 3. 阶段一详细设计：状态与上下文对象化（Stage 1 Detailed Design）

> **阶段一核心命题**：如何在不打破现有 20+ 个 `include/game/*.func.php` 业务模块的前提下，把隐式依赖 `$GLOBALS` 与 `extract()` 的状态收口为可多实例化的对象（为常驻内存多房间并发扫清障碍）？

### 3.1 现状全局状态盘点（Global State Audit）

通过审计 [common.inc.php](file:///c:/inetpub/wwwroot/include/common.inc.php)、[global.func.php](file:///c:/inetpub/wwwroot/include/global.func.php)、[system.func.php](file:///c:/inetpub/wwwroot/include/system.func.php)、[game.php](file:///c:/inetpub/wwwroot/game.php) 与 [command.php](file:///c:/inetpub/wwwroot/command.php)，当前运行时全局状态可分为四层：

| 层级 | 状态来源 | 代表性全局变量 | 阶段一目标归属 |
| :--- | :--- | :--- | :--- |
| **1. 请求与环境级** | `common.inc.php` | `$now`, `$cuser`, `$cpass`, `$udata`, `$groomid`, `$gamecfg`, `$room_resource_id`, `$gtablepre`, `$tablepre`, `$db`, 经 `gstrfilter()` + `extract()` 注入的请求输入参数 | `RequestContext` / `RoomContext` / 显式传参 |
| **2. 房间对局级** | `load_gameinfo()` / `save_gameinfo()` / `save_combatinfo()` / `derive_map_flaglists()` | `$gamenum`, `$gamestate`, `$starttime`, `$winmode`, `$winner`, `$arealist`, `$areanum`, `$areatime`, `$areawarn`, `$validnum`, `$alivenum`, `$deathnum`, `$afktime`, `$optime`, `$weather`, `$hack`, `$combonum`, `$gamevars`, `$mapinfo`, `$hdamage`, `$hplayer`, `$noisetime`, `$noisepls`, `$noiseid`, `$noiseid2`, `$noisemode`, 派生表 `$deepzones`, `$noranddrop_pls`, `$norandnpc_pls`, `$noesc_pls` | `RoomContext` |
| **3. 角色实体级** | `fetch_playerdata_by_*` + `extract($pdata, EXTR_REFS)`（含战斗 `$pa`/`$pd`/`$edata`） | `$pdata`, `pid`, `name`, `type`, `hp`, `mhp`, `sp`, `msp`, `att`, `def`, `pls`, `lvl`, `exp`, `money`, `bid`, `inf`, `rage`, `pose`, `tactic`, `killnum`, `state`, `wp`~`wf`, `teamID`, `teamPass`, `wep`/`arb`/`arh`/`ara`/`arf`/`art`（含 `k`/`e`/`s`/`sk`）, `itm0`~`itm6`（含 `itmk`/`itme`/`itms`/`itmsk`）, `rp`, `action`, `skillpoint`, `clbpara`（解码后数组） | `ActorState`（`PlayerState` / `NpcState`） |
| **4. 静态配置级** | `config('...', $gamecfg)` 加载的缓存文件 | `resources`, `gamecfg`, `combatcfg`, `clubskills`, `dialogue`, `audio`, `tooltip`, `titles`, `gameresource`（含 `gameresource_room_{id}.php`）, `npcdict`, `mixitem`, `shopitem`, `synitem`, `overlay`, `elementmix` | `ConfigRepository` |
| **5. 运行时表现缓冲（阶段二主力收口）** | 行动过程累加 | `$log`, `$cmd`, `$main`, `$mode`, `$command`, `$error`, `$opendialog`, `$dialogue_id`, `$url`, `$rmcdtime`, `$gamedata` | 阶段一保留全局变量，阶段二收口至 `ActionResult` |

### 3.2 目录与命名空间规划（Directory & Namespace Layout）

复用现有 PSR-4 根命名空间 `NMForce\PHPDTS\`（映射至 `src/`），在阶段一建立如下结构：

```text
include/
  engine.inc.php                    # 轻量级引导：注册 NMForce\PHPDTS\Engine\ 自动加载器 + engine_context() 辅助函数
src/
  Engine/
    Config/
      ConfigRepository.php          # 按 (gamecfg, roomResourceId) 缓存与隔离只读配置，消除函数内重复 include config()
    State/
      RoomContext.php               # 封装单房间对局状态、地图 flag 派生表、表前缀 ($tablepre)、时钟 ($now) 与持久化
      ActorState.php                # 封装角色(玩家/NPC)完整属性与 clbpara，实现 \ArrayAccess 兼容数组访问
      ActorRepository.php           # 封装 fetch_by_name / fetch_by_pid / save（收口 player_save 与字段结构校验）
    Bridge/
      LegacyBridge.php              # 阶段一核心过渡层：将 RoomContext / ActorState 与 $GLOBALS / $pdata 双向引用绑定
    Kernel/
      GameKernel.php                # 编排单次请求/Tick 生命周期：bootRoom -> advanceWorldTick -> loadPlayer -> dispatch -> persist
    Event/                          # [阶段二预留] DomainEvent / EventCollector
    Gateway/                        # [阶段三预留] WebSocket 协议与 RoomTimer 适配
```

### 3.3 核心类职责与接口约定（PHP 7.4 兼容）

#### (1) `ConfigRepository`
- **职责**：集中解析与缓存配置，解决同一常驻进程内同时存在 `gamecfg=1`（常规）、`gamecfg=2`（快速）以及 `gameresource_room_{id}.php`（房间私有副本）时的配置隔离问题。
- **核心方法草案**：
  - `public static function forRoom(int $gamecfg, int $roomResourceId = 0): self`
  - `public function get(string $section)`：按需懒加载并返回配置数组（如 `gameresource`、`npcdict`、`clubskills`、`combatcfg`、`resources`、`gamecfg`）。
  - `public function invalidateRoom(int $roomResourceId): void`：后台编辑器保存或关房时清除对应缓存。
- **注意**：原 `config('gameresource', $gamecfg)` 中的 `room_resource_id` 优先级规则必须完全保留并由 `ConfigRepository` 复现。

#### (2) `RoomContext`
- **职责**：持有单房间完整世界状态，取代裸露的 `$gameinfo` 散落全局变量与 `load_gameinfo()`/`save_gameinfo()`/`save_combatinfo()`/`derive_map_flaglists()`。
- **内部状态字段**：
  - `private int $roomId;`（对应 `$groomid`）
  - `private int $gamecfg;`
  - `private int $roomResourceId;`
  - `private string $globalPrefix;`（对应 `$gtablepre`）
  - `private string $roomPrefix;`（对应 `$tablepre`，大房间为 `$gtablepre`，小房间为 `"{$gtablepre}s{$groomid}_"`）
  - `private int $now;`
  - `private array $gameInfo = [];`（完整承载 `game` 表行及解包后的 `arealist`, `gamevars`, `mapinfo`, `noisevars`）
  - `private array $flagLists = ['deepzones' => [], 'noranddrop_pls' => [], 'norandnpc_pls' => [], 'noesc_pls' => []];`
  - `private ConfigRepository $configs;`
  - `private $db;`
- **核心方法草案**：
  - `loadFromDb(): void`：等价替换 `load_gameinfo()` 中的读取、JSON 解码、旧局迁移（`events` 与 `migrate_mapinfo_flags()`）及 `deriveFlagLists()`。
  - `saveGameInfo(): void`、`saveCombatInfo(): void`：等价替换原持久化函数。
  - `deriveFlagLists(): void`：从 `$gameInfo['mapinfo']['flags']` 重新计算 4 张排除表。
  - `getGameVar(string $key, $default = null)` / `setGameVar(string $key, $val): void`、`getMapInfo()`、`getFlagList(string $flagName): array`。

#### (3) `ActorState`（实现 `\ArrayAccess`）
- **职责**：统一表达玩家（`type == 0`）与 NPC（`type > 0`），既能以面向对象 API 读写，又能当作传统 `$pdata` / `$pa` / `$pd` 关联数组直接传给尚未迁移的旧函数。
- **关键设计**：
  - 实现 `\ArrayAccess`（`offsetExists`, `offsetGet`, `offsetSet`, `offsetUnset`）与 `toArray(): array`。
  - 领域辅助方法：
    - `isAlive(): bool`、`getPid(): int`、`getName(): string`、`getPlace(): int`、`setPlace(int $pls): void`
    - `getHp(): int`、`getMaxHp(): int`、`setHp(int $hp): void`、`applyDamage(int $dmg): int`
    - `getEquip(string $slot): array`（统一 `wep`/`arb`/`arh`/`ara`/`arf`/`art` 的 `name/k/e/s/sk` 五元组）
    - `getBagItem(int $slot): array` / `setBagItem(int $slot, array $item): void`（统一 `itm0`~`itm6`）
    - `getClbPara(string $key = null, $default = null)` / `setClbPara(string $key, $val): void`
    - `getAction(): string` / `setAction(string $action, int $bid = 0): void`

### 3.4 双向引用桥接机制（`LegacyBridge`）

> **为什么需要双向引用桥接？**
> 仓库里有 20 多个业务文件（如 [revcombat.func.php](file:///c:/inetpub/wwwroot/include/game/revcombat.func.php)、[item.func.php](file:///c:/inetpub/wwwroot/include/game/item.func.php)、[club37.func.php](file:///c:/inetpub/wwwroot/include/game/club37.func.php)）通过 `global $hp, $pls, $mapinfo, ...;` 或 `extract($pdata, EXTR_REFS)` 直接修改局部变量/全局变量。如果新旧两套数据各自拷贝一份，只要有任意一个未迁移函数改了全局变量，对象就会出现“状态撕裂”。

**阶段一采用“单份底层存储 + PHP 引用别名”的零拷贝方案**：

1. **房间级双向绑定（`LegacyBridge::bindRoomGlobals(RoomContext $room)`）**：
   - 将 `RoomContext` 内部 `$gameInfo` 与 `$flagLists` 中的关键字段以引用形式挂载到 `$GLOBALS`：
     - 例如 `$GLOBALS['gamestate'] =& $room->ref('gamestate');`
     - `$GLOBALS['mapinfo'] =& $room->ref('mapinfo');`
     - `$GLOBALS['gamevars'] =& $room->ref('gamevars');`
     - `$GLOBALS['deepzones'] =& $room->refFlagList('deepzones');`（同理绑定其余 3 张排除表与 `noisevars` 解包字段）。
   - **效果**：任何旧函数执行 `global $areanum; $areanum += 3;` 后，`$room->get('areanum')` 即时为新值；反之通过 `$room->set('areanum', ...)` 修改时，旧代码里的 `global $areanum` 也同步改变。
2. **主视角角色双向绑定（`LegacyBridge::bindActorToPdata(ActorState $actor, array &$pdata)`）**：
   - `ActorState` 内部直接持有引用数组 `$data`（或把 `$pdata` 设为外部引用仓库）：
     - 新代码调用 `$player->setPlace(5)`，直接修改内部 `$this->data['pls']`；
     - 由于外部仍保留 `extract($pdata, EXTR_REFS)`（其中 `$pdata` 与 `$actor` 共享同一底层引用存储），旧函数里的 `global $pls; $pls = 5;` 会同步反映到 `$player->getPlace()`。
   - **特别注意 PHP 引用陷阱**：
     - 严禁在桥接后对 `$pdata = ...` 或 `$gamevars = ...` 做整数组重新赋值（会切断引用关系），应就地修改键或通过 `LegacyBridge::syncArrayInPlace()` 更新键值。
     - 对 `clbpara` 解码统一只在 `ActorRepository::hydrate()` 中执行一次，保证 `$actor['clbpara']` 始终为数组，避免重复 `json_decode` 破坏引用。
3. **退场机制（Stage 1 末期 → Stage 2）**：
   - 随着 `include/game/` 下各模块逐一改造成显式接收 `(RoomContext $room, ActorState $player, ...)` 参数，调用链不再依赖 `global $hp` 时，只需撤掉 `LegacyBridge` 绑定即可完成无痛脱钩。

### 3.5 阶段一子里程碑切分与验收标准（M1.1 ~ M1.4）

- **M1.1：基础设施与双向桥接验证**
  - **交付物**：
    - [include/engine.inc.php](file:///c:/inetpub/wwwroot/include/engine.inc.php)
    - `src/Engine/Config/ConfigRepository.php`
    - `src/Engine/State/RoomContext.php`
    - `src/Engine/State/ActorState.php`
    - `src/Engine/State/ActorRepository.php`
    - `src/Engine/Bridge/LegacyBridge.php`
    - 新增单元测试：`tests/test_engine_stage1_bridge.php`
  - **验收标准**：
    - `tests/test_engine_stage1_bridge.php` 验证：多 `RoomContext` / `ActorState` 实例互不串台；`ArrayAccess` 与方法访问一致；通过 `LegacyBridge` 绑定后，“改全局变量 → 对象同步”与“改对象 → `$GLOBALS`/`$pdata` 同步”全部双向精确匹配。
    - 全量既有 `tests/test_*.php` 绿灯。

- **M1.2：房间状态与世界心跳收口**
  - **改动范围**：
    - 将 [global.func.php](file:///c:/inetpub/wwwroot/include/global.func.php) 中的 `load_gameinfo()`、`save_gameinfo()`、`save_combatinfo()`、`derive_map_flaglists()` 内部实现委托给当前活跃的 `RoomContext`（保留原有全局函数名作兼容壳）。
    - 将 [system.func.php](file:///c:/inetpub/wwwroot/include/system.func.php) 中的 `advance_gamestate()`、`rs_game()`、`add_once_area()`、`gameover()` 逐步迁移为可接收 `RoomContext $room` 的方法（默认参数 `null` 时回退取桥接的当前房间）。
    - 在 [common.inc.php](file:///c:/inetpub/wwwroot/include/common.inc.php) 与 [chat.php](file:///c:/inetpub/wwwroot/chat.php) 中接入 `GameKernel::bootRoom()`。
  - **验收标准**：
    - `tests/test_map_flags.php`、`tests/test_maps_mode.php`、`tests/test_room_mode.php`、`tests/test_admin_cfgmng.php` 全绿；游戏内禁区推进、开房/关房、房间私有副本（`gameresource_room_N`）行为与改造前 100% 等价。

- **M1.3：玩家实体收口与首个核心链路试点（移动与探索）**
  - **改动范围**：
    - 将 [game.func.php](file:///c:/inetpub/wwwroot/include/game.func.php) 的 `fetch_playerdata_by_name()`、`fetch_playerdata_by_pid()`、`player_save()` 收口至 `ActorRepository`（返回 `ActorState` 实例，兼容数组访问）。
    - 试点改造高频探索模块 [search_queue.func.php](file:///c:/inetpub/wwwroot/include/game/search_queue.func.php) 与 [search.func.php](file:///c:/inetpub/wwwroot/include/game/search.func.php)（`move_queue`、`search_forward`、`search_backward`、`discover`），抽离出接收 `(RoomContext $room, ActorState $player)` 的核心函数，旧入口保留薄兼容包装。
    - [game.php](file:///c:/inetpub/wwwroot/game.php) 与 [command.php](file:///c:/inetpub/wwwroot/command.php) 使用 `ActorRepository` 加载主视角 `$pdata`。
  - **验收标准**：
    - 全套 `tests/test_*.php` 全绿；实际对局中移动、前后探索、物品队列、隐藏地点与遇敌跳转正常。

- **M1.4：战斗、道具与技能主干对象化**
  - **改动范围**（按风险从低到高分批推进）：
    1. 道具与合成：[itemmain.func.php](file:///c:/inetpub/wwwroot/include/game/itemmain.func.php)、[item.func.php](file:///c:/inetpub/wwwroot/include/game/item.func.php)（逐步将 `extract($pdata)` 替换为显式 `ActorState $player` + `RoomContext $room`）。
    2. 战斗结算：[revbattle.func.php](file:///c:/inetpub/wwwroot/include/game/revbattle.func.php)、[revcombat.func.php](file:///c:/inetpub/wwwroot/include/game/revcombat.func.php)、[revattr.func.php](file:///c:/inetpub/wwwroot/include/game/revattr.func.php)（明确 `$attacker: ActorState` 与 `$defender: ActorState` 参数传递）。
    3. 技能引擎：[revclubskills.func.php](file:///c:/inetpub/wwwroot/include/game/revclubskills.func.php)、[club37.func.php](file:///c:/inetpub/wwwroot/include/game/club37.func.php)。
  - **验收标准**：
    - `tests/test_club37.php` 及全量 `tests/test_*.php` 全绿；`command.php` 逐步减少对全局作用域 `extract()` 的依赖。

---

## 4. 阶段二 ~ 阶段五预留设计空间（Architecture Placeholders）

为确保阶段一的类结构可以直接承接后续阶段而不返工，在阶段一设计中为后四个阶段预留如下抽象边界：

### 4.1 阶段二预留：事件驱动与表现解耦（`ActionResult` & `DomainEvent`）
- **核心接口草案**：
  - `src/Engine/Event/DomainEvent.php`：包含 `string $type`、`int $timestamp`、`int $roomId`、`?int $targetPid`（为空表示房间广播，有值表示定向玩家私信/状态变更）、`array $payload`。
  - `src/Engine/Kernel/ActionResult.php`：收集单次指令或 Tick 产出的所有 `DomainEvent[]`、受影响的 `ActorState[]` 脏实体标记、以及 UI 指令提示（如冷却 `cooldownMs`、跳转 `redirectUrl`、弹窗 `dialogId`）。
- **四类核心事件分类**：
  1. `WorldEvent`：`GAME_PREPARED`, `GAME_STARTED`, `ZONE_WARNED`, `ZONE_EXPANDED`, `WEATHER_CHANGED`, `NOISE_HEARD`, `GAME_ENDED`
  2. `ActorEvent`：`ACTOR_MOVED`, `HP_CHANGED`, `SP_CHANGED`, `INF_CHANGED`, `ITEM_OBTAINED`, `ITEM_CONSUMED`, `SKILL_COMPILED`, `ACTOR_DIED`
  3. `CombatEvent`：`ENCOUNTER_STARTED`, `ATTACK_RESOLVED`, `COUNTER_RESOLVED`, `ESCAPED`
  4. `UiHintEvent` / `LegacyLogEvent`：过渡期保留富文本日志载体，供文字端无缝渲染。
- **双适配器（Adapter）规划**：
  - `LegacyHtmlAdapter`：消费 `ActionResult` 渲染 `templates/default/*.htm`，输出给 [command.php](file:///c:/inetpub/wwwroot/command.php) 的 `showData()` 格式（`{innerHTML, value, timer, bgpls, url}`）。
  - `JsonProtocolAdapter`：直接输出轻量 `{ seq, events, stateDelta }`，升级替换 [api.php](file:///c:/inetpub/wwwroot/api.php) 的底层拼装，并可直接作为**过渡期 2–5s 增量轮询**与**阶段三 WebSocket 推送**的统一负载。

### 4.2 阶段三预留：WebSocket 网关与服务端主动心跳
- **目录与进程预留**：`bin/battle_ws.php`（或 `src/Server/WsGateway.php`，基于 Workerman / Swoole）。
- **连接与频道模型**：
  - 浏览器凭平台端签发的短期 HMAC/JWT Token 建立 `wss://.../ws?token=...` 连接，网关校验后将连接绑定至频道 `room:{groomid}` 与 `actor:{pid}`。
- **消息信封协议预留**：
  - **上行（Client → Server）**：`{ "seq": 102, "cmd": "search", "payload": { ... } }`
  - **下行（Server → Client）**：`{ "ack": 102, "tick": 14820, "events": [...], "delta": { ... } }`（主动推送时 `ack` 为 `null`）。
- **主动时钟**：由常驻网关以 `1Hz` 驱动每个活跃房间的 `RoomContext` 检查 `advance_gamestate()`，替代当前依赖 HTTP 请求与 [chat.php](file:///c:/inetpub/wwwroot/chat.php) 顺带推动的被动心跳。

### 4.3 阶段四预留：玩家平台端与内存战场端隔离
- **边界切分**：
  - **玩家服务端（HTTP + MySQL）**：保留登录注册、用户信息（`users`）、个人历史成就、大厅展示、后台配置编辑（`admin.php`）与“开房/进房鉴权”。
  - **游戏战场端（常驻内存多房间实例）**：每个运行中的房间为一个内存 `RoomInstance`（包含 `RoomContext`、全部 `ActorState` 索引表、地面道具池 `mapitem`、陷阱池 `maptrap`、聊天环形缓冲）。
- **并发与持久化契约预留**：
  - **房间单队列串行执行**：同一 `roomId` 内所有玩家指令与定时 Tick 进入该房间的 FIFO 事件队列串行结算——彻底消除当前 `command.php` 脱离 `flock` 后的数据库竞态与死锁。
  - **异步快照与局末结算**：战场端后台每 5–10 秒把脏状态异步快照至 DB/Redis（用于崩溃重启恢复），对局 `gameover` 时向平台端提交标准结算负载 `SettleMatchPayload`（胜者、击杀、死亡、成就触发事件、积分结算）。

### 4.4 阶段 4.5 专项设计：领域模型规范化、遗留低效表达渐进清理与新一代数据库管理架构

> **设计原则（绞杀者模式 / Strangler Pattern）**：严禁一次性大刀阔斧修改百余个存量函数或直接删除表列。全部治理按 **“先双向兼容门面 → 再双轨语义日志 → 后分批平滑替换业务代码 → 最后列级 Diff 与表结构收敛”** 的渐进路线推进，任何一步提交都必须保持全部 13 套自动化测试与线上兼容性 100% 绿灯。

#### 4.4.1 现状扫描量化基线
1. **`$clbpara` 万能垃圾桶化**：全库共使用 **52 个顶层 Key**，横跨 7 类毫不相干的职责：
   - 社团技能本职：`skill`（59 处）、`skillpara`（48 处）、`c37_skills`（25 处）、`starttimes`、`lasttimes`、`lastturns`、`c37_last_lvl`、`c37_milestones_granted`；
   - 探索与视野队列：`smeo`（16 处）、`itmq`（14 处）；
   - 单局成就计数：`achvars`（**70 处**）；
   - 装备与元素衍生：`elements`（32 处，与表列 `element0..5` 双轨重复）、`setitems`（12 处）、`smartmix`、`consumpt`；
   - 战斗临时态：`battle_turns`（21 处）、`mercchase`、`coveratk`、`mate`、`zombieid`、`zombieoid`、`sponsor`、`post`、`postid`、`oid`；
   - 前端 UI 与 BGM 越界态：`dialogue`（9 处）、`noskip_dialogue`（5 处）、`nobutton`、`event_bgmbook`（14 处）、`pls_bgmbook`（9 处）、`bgmbook`（8 处）、`valid_bgmbook`；
   - 活动散装变量：`fireseedmax*`（7 个）、`iAmStrong`/`iAmHandsome`/`iAmGreat`/`iAmRich`、`console`、`opened_pack`、`randver1..3` 等。
2. **`players` 表 161 列反范式与僵尸列问题**：
   - **70 列平铺装备/背包槽**：7 装备槽（`wep/wep2/arb/arh/ara/arf/art`）+ 7 背包槽（`itm0..6`）各拆 5 列，迫使业务代码大量使用 `${'itm'.$i}` 等无法被静态分析的动态变量拼接。
   - **27 个不透明状态/光环列**：实测 **22 列全库零引用**（`auraa..e`、`debuffa..c`、`statusb..e`、`clbstatusb..e`、`nikstatusb..d`、`dcloak`、`souls`、`vcode`），仅剩 5 列被隐晦引用（`statusa` 8 处、`clbstatusa` 3 处、`nikstatusa` 7 处、`nikstatuse` 4 处、`flare` 4 处），语义完全无法从列名推断。
   - **数据结构冗余**：`element0..5` 与 `clbpara['elements']` 双轨并存。
3. **`$gamevars` 混杂 18 个顶层 Key**：将开局静态随机表（`name_fragment_list`、`rand_controls`、`rand_emixfixres`、`rand_emixsubres`、`random_mixlist`、`sim_full_pls`）、局内事件（`wth18*`、`sanmadead`、`sanmaact`、`nocoal`）与外部 API/Bot 状态（`api`、`apis`、`botplayer`、`bwlist`、`gblog`）塞入同一 JSON 文本，而部分老 Boss 仍使用独立列 `rdown/bdown/ldown/kdown`。
4. **全库 1,450 处 `$log .= "..."`**：HTML 标签与内联 `<script>` 夹杂在业务逻辑内部，阻碍 2D/3D 客户端彻底摆脱 HTML 拼接。
5. **SQL 基准脚本失配**：[all.sql](file:///c:/inetpub/wwwroot/gamedata/sql/all.sql) 仍为旧版 `acbra2_`（`MyISAM/MEMORY`），与线上实库 `acbra3_` 的 161 列 `players` / 26 列 `game`（`InnoDB + utf8mb4`）脱节。

#### 4.4.2 缓步推进三步法（先兼容 → 再渐进替换 → 后收敛）
- **第一步：零破坏兼容门面与双向引用视图（`M4.5.1`）**
  - 在 `src/Engine/State/` 下引入以下轻量引用包装类（全部内部直接通过引用绑定到 `$pdata` / `$room->store` 的原始键，保持与 `$GLOBALS` 与 `ArrayAccess` 100% 互通）：
    - `ClbParaBag`：划为 6 个语义子域接口——`skills()`、`exploration()`、`combatState()`、`equipment()`、`achievements()`、`uiState()`。
    - `GameVarsBag`：划为 3 个生命周期域——`seed()`、`worldFlags()`、`runtime()`。
    - `ItemSlotView`：统一封装装备槽（`wep..art`）与背包槽（`0..6`），提供 `getName()`、`getKind()`、`getEffect()`、`getDurability()`、`getAttributes()`、`hasAttribute($flag)`、`isEmpty()`、`clear()`、`swapWith()`，取代 `${'itm'.$i}` 魔法拼接。
    - `StatusSlotRegistry`：在代码层声明当前仍活跃的 5 个字母状态列映射（如 `clbstatusa` → `elementBagLost`、`nikstatusa` → `diceFateMode`、`nikstatuse` → `diceBonusState`），禁止新功能再直接读写无名数字母列。
- **第二步：`GameLogger` 语义反馈器与双轨解耦（`M4.5.2`）**
  - 在 `src/Engine/Event/GameLogger.php` 落地 `engine_log()`，提供语义化方法（如 `moved()`、`itemPicked()`、`combatHit()`、`skillTriggered()`、`warn()`、`startCooldownTimer()`）。
  - 每次调用同时完成两件事：**① 向 `$GLOBALS['log']` 追加兼容老文字端的标准化 HTML**；**② 向 `EventBus` 发射结构化 `DomainEvent`**，把内联 `<script>` 统一收口到 `ActionResult::$timerMs`，让后续 2D/3D 前端可直接按事件渲染动画而不必解析 HTML 字符串。
- **第三步：分四批次平滑迁移旧代码（`M4.5.3`，每批独立交付测试）**
  1. **Batch A（探索与地图域）**：`search_queue.func.php`、`search.func.php`、`maphelp.func.php`（清理 `smeo`/`itmq` 裸读写与探索 `$log`）。
  2. **Batch B（装备、背包与合成域）**：`itemmain.func.php`、`itemmix.func.php`、`elementmix.func.php`、`itembag.func.php`（以 `ItemSlotView` 替代动态变量拼接，统一收敛 `elements`）。
  3. **Batch C（战斗、属性与技能域）**：`revcombat.func.php`、`revbattle.func.php`、`revattr.func.php`、`revattr_extra.func.php`、`revclubskills.func.php`、`revclubskills_extra.func.php`、`club37.func.php`、`dice.func.php`（收口 `statusa`/`nikstatus*`、`battle_turns`、伤害文本拼接）。
  4. **Batch D（成就、长尾道具与房间世界域）**：`achievement.func.php`、`item.func.php`、`system.func.php`、`init.func.php`（收口 70 处 `achvars`、`18` 个 `$gamevars` Key 与 `dialogue`/`bgmbook` 至 `uiState()`）。

#### 4.4.3 最契合当前引擎逻辑的高效数据库管理架构
结合阶段四已落地的 **“常驻内存 `RoomInstance` + `InMemoryDbDriver` 零 SQL 结算 + 5s 增量异步落盘”** 架构，数据库不再承担每次点击的高频事务锁压力，而应当彻底围绕 **“快取整行、按变化写列、按用途分层存储”** 设计：

1. **存储引擎优化（M4.5.4，无需改线上表结构即可立即提速）**
   - **列级 Dirty Diff 增量落盘**：升级 `ActorRepository::save()` 与 `RoomInstance::flushDirtySnapshot()`。在内存实例水合（`hydrate`）或上次刷盘后保留一份行级快照 `$persistedRowSnapshots[$pid]`，持久化时只对真正发生变化的字段生成 `UPDATE {$tablepre}players SET ... WHERE pid=?`（一次移动或搜索通常只变 `sp, pls, cdsec, cdtime, cmdnum, clbpara` 共 4~6 列，不再每次全量传输与比对 161 列，SQL 体积与拼接开销降低 **85% 以上**）。
   - **权威 Schema v3.5 文档对齐**：同步重构 [all.sql](file:///c:/inetpub/wwwroot/gamedata/sql/all.sql)、[players.sql](file:///c:/inetpub/wwwroot/gamedata/sql/players.sql)、[reset.sql](file:///c:/inetpub/wwwroot/gamedata/sql/reset.sql)，统一表前缀占位规范、字符集 `utf8mb4` 与引擎 `InnoDB`，淘汰过时的 `acbra2_` 与 `ENGINE=MEMORY`。

2. **目标态数据库 Schema v4（M4.5.5 混合范式收官：161 列 → 46 列高内聚结构）**
   待 `M4.5.3` 全部业务函数已通过 `ActorState` / `RoomContext` 语义接口读写数据、彻底摆脱对裸列的直接 SQL 引用后，切换至与内存对象模型一一对应的 **混合范式 Schema v4**：
   - **`players` 表（从 161 列精简为 46 列，精简 71%）**：
     1. **SQL 索引与高频查询标量列（40 列）**：仅保留 `WHERE` / `ORDER BY` / 排行与局内核心标量，保证原生态 SQL 索引毫秒级命中：
        - 身份与位置（10）：`pid`, `type`, `name`, `pass`, `sNo`, `gd`, `icon`, `club`, `pls`, `pgroup`
        - 核心数值（14）：`hp`, `mhp`, `sp`, `msp`, `ss`, `mss`, `att`, `def`, `lvl`, `exp`, `money`, `rp`, `rage`, `killnum`
        - 行动姿态（7）：`state`, `pose`, `tactic`, `action`, `bid`, `cmdnum`, `skillpoint`
        - 队伍与计时（9）：`teamID`, `teamPass`, `teamIcon`, `endtime`, `validtime`, `deathtime`, `cdsec`, `cdmsec`, `cdtime`
     2. **结构化容器 JSON 列（2 列，替代原 70 列平铺 + `itembag`/`getitem`）**：
        - `equip_json`：`{wep, wep2, arb, arh, ara, arf, art}` 标准装备对象字典。
        - `bag_json`：`{slots: [0..6], pack: [...]}` 统一手持位、背包位与扩容背包。
     3. **四大领域状态 JSON 列（4 列，彻底拆解原 `clbpara` + 27 个杂项/元素列）**：
        - `skills_json`：已习得技能、参数、持续 Buff、`c37_skills`、具名社团/头衔状态位。
        - `explore_json`：`sight_memory`（原 `smeo`）、`item_queue`（原 `itmq`）、`spatial`（阶段五 2D 坐标 `{x, y, vx, vy, facing}`）。
        - `combat_json`：`proficiencies`（`{wp..wf}`）、`injuries`（原 `inf`）、`battle_turns`、佣兵/僵尸关系、`elements`、`setitems`。
        - `meta_json`：单局成就 `achvars`、头衔 `nick/nicks`、`dialogue`/`bgmbook`、IP/种族等审计扩展项。
   - **`game` 表规范化**：废除废弃列 `rdown/bdown/ldown/kdown`，收敛为高频控制标量 + `map_state_json`（地图信息/禁区）+ `world_vars_json`（分 `seed/world/runtime` 三段）+ `combat_noise_json`。
   - **双模无缝过渡器（`PlayerRowCodec`）**：内置 `v3_compat`（161 列双向解码/回写）与 `v4_clean`（46 列直存直取）双模式；业务迁移阶段零停机运行 `v3_compat`，全部迁移完成并执行一次性 SQL 升级脚本后切换至 `v4_clean`。

### 4.5 阶段 4.6 专项设计：`gamedata/cache/` 配置标准化与常驻内存安全加载

#### 4.5.1 `gamedata/cache/` 现状扫描诊断
全量扫描 [gamedata/cache/](file:///c:/inetpub/wwwroot/gamedata/cache) 发现 **4 种异构格式** 混堆在同一目录且一律使用 `.php` 后缀：
1. **无 PHP 访问保护的裸 CSV（5 个）**：`box_1.php`、`present_1.php`、`fy_1.php`、`overlay_1.php`、`synitem_1.php`。Web 直连直接暴露明文文本，且每次调用通过 `openfile()` 读盘 + `explode(',', ...)` 硬切列。
2. **仅带守卫头部的裸 CSV（4 个）**：`stwep_1.php`、`stitem_1.php`、`shopitem_1.php`、`wepchange_1.php`（其中 `shopitem_1` 靠 `kind = 0` 混插分类标题行）。
3. **`<<<EOT` Heredoc 多段文本块（12 个福袋/随机池）**：`random00_1`、`randomequip_1`、`randomFS_1`、`randomFSW_1`、`randomitem_1`、`randomO1_1`、`randomWC_1`、`randomWD_1`、`randomWF_1`、`randomWG_1`、`randomWK_1`、`randomWP_1`。该模式存在两个直接隐患：
   - **Stage 4 常驻进程致命 Bug**：[item.func.php](file:///c:/inetpub/wwwroot/include/game/item.func.php#L946) 与 [club37.func.php](file:///c:/inetpub/wwwroot/include/game/club37.func.php#L1706) 在函数内使用 `include_once config('random...', $gamecfg)` 来把 `$itmlow/$itmmedium/$itmhigh/$antimeta` 引入局部变量。在 `WsServer` 常驻内存中，**同款福袋第二次被打开时 `include_once` 不再执行，局部变量为空，导致开出空道具或异常**！
   - **`\r\n` 硬编码脆弱性**：`explode("\r\n", $itemflag)` 在文件被 LF 换行保存后会直接崩溃。
4. **原生 PHP 数组格式（`gameresource_*`, `gamecfg_*`, `npcdict_*`, `clubskills_*`, `resources_*`, `mixitem_*` 等）**：目录同时混放了运行时生成产物（`db_player_structure.php`、`gameresource_room_*.php`）与静态前端资源（`style_*.css`、`typed.scss`）。

#### 4.5.2 M4.6 渐进标准化四步走（JSON 聚合总表 + 方案 B 本地验证 → 方案 A 彻底收官）
- **M4.6.1 扩展 `ConfigRepository` 统一数据加载器（双格式兼容 + 根除 `include_once` Bug）**
  - 新增常驻内存只读缓存 API：`getLootPool($poolName, $cfg)`、`getTieredLootPool($poolName, $cfg)`、`getShopCatalog($cfg)`、`getSynchroRecipes($cfg)`、`getOverlayRecipes($cfg)`、`getWeaponChanges($cfg)`。
  - **多层级回退加载**：优先读取 `gamedata/config/{domain}_{cfg}.json`（带进程内存缓存 `$parsedDataCache`，启动后 **0 磁盘 IO**）；若新 JSON 尚未生成则平滑回退解析旧版 `gamedata/cache/` 的 `<<<EOT` 或裸 CSV（统一按 `/\r\n|\r|\n/` 切行），并统一规范为含具名键的标准条目结构。
- **M4.6.2 业务消费端全面迁出 `include_once` 与裸 CSV 解析**
  - 优先替换 [item.func.php](file:///c:/inetpub/wwwroot/include/game/item.func.php)、[club37.func.php](file:///c:/inetpub/wwwroot/include/game/club37.func.php)、[valid.php](file:///c:/inetpub/wwwroot/valid.php)、[system.func.php](file:///c:/inetpub/wwwroot/include/system.func.php)、[itemmain.func.php](file:///c:/inetpub/wwwroot/include/game/itemmain.func.php)、[special.func.php](file:///c:/inetpub/wwwroot/include/game/special.func.php) 及 `help*`/`itemplace.func.php` 中的所有直接文件切分与 `include_once config(...)` 调用，彻底根除常驻内存二次开箱丢失局部变量的 Bug。
- **M4.6.3 落地 3 张 `gamedata/config/*.json` 聚合总表 + 方案 B 薄兼容壳（`localhost` 全量验证期）**
  - 按游戏领域在新建权威目录 `gamedata/config/` 下收敛为 **3 张高内聚 JSON 总表**（每份 JSON 顶层均内嵌 `_schema_index` 类型索引注释，并配套生成 `gamedata/config/README_SCHEMA.md` 全局数据类型速查手册）：
    1. `gamedata/config/loot_pools_1.json`：聚合 12 个 `random*` 福袋 + `present_1`、`box_1`、`fy_1`、`stwep_1`、`stitem_1`（共 17 个奖池/发装碎片）。
    2. `gamedata/config/shop_catalog_1.json`：聚合 `shopitem_1.php`（将原 `kind=0` 分栏行结构化为 `categories` 与 `items`）。
    3. `gamedata/config/special_craft_1.json`：聚合 `synitem_1.php`（同调）、`overlay_1.php`（超量）、`wepchange_1.php`（武器切换/形态转换）。
  - **方案 B 过渡兼容壳**：在 `localhost` 实机验证阶段，先将 `gamedata/cache/` 下的 21 个旧文件改写为**带 `IN_GAME` 守卫头与数据类型注释的薄兼容转发桩**（仍可兼容旧式直读/全局导出），同步新增 `tests/test_engine_stage4_6_cache_config.php` 对每件物品、每条概率、每个合成配方执行 **100% 逐项等价断言**。
- **M4.6.4 `localhost` 验证闭环后切换至方案 A（彻底清理 21 个旧碎片）**
  - 在本机 IIS + MySQL + `ws_server.php` 全链路实测（开局发装、全种类福袋二次连续开启、商店刷新、超量/同调/武器变装、百科 `help.php`/`helpmix.php`）全部通过且确认无任何隐式残留引用后，正式移除 `gamedata/cache/` 下那 21 个过渡碎片桩文件，使 `gamedata/config/*.json` 成为唯一权威游戏数值源（并同步更新 `.github/workflows/deploy.yaml` 同步策略）。

#### 4.5.3 数据类型索引与字段规范概览（同步写入配置文件头注释与领域类 PHPDoc）
> 开发与策划编辑 [gamedata/config/](file:///c:/inetpub/wwwroot/gamedata/config) 及 [src/Engine/State/](file:///c:/inetpub/wwwroot/src/Engine/State) 时统一遵循下表索引（每份 JSON 与 PHP 领域类头部均留存对应速查注释）：

1. **配置数据标准类型（`gamedata/config/`）**
   - **`ItemDef`（通用道具定义）**：`{ itm: string, itmk: string, itme: int, itms: int|"∞", itmsk: string }`
     - **`itmk` 常见类别码**：`WP/WK/WG/WC/WD/WF/WB/WJ` 武器类（殴/斩/射/投/爆/灵/弓/重炮）、`DB/DH/DA/DF` 防具类（体/头/臂/足）、`A*` 饰品、`HH/HS/HB/HR/HM/HT` 恢复类、`PH/PS/PB` 毒物、`TN/TO` 陷阱、`Y/X/Z` 特殊/材料、`p/ps/p0/p1/ygo/fy` 礼盒福袋。
   - **`ShopItemDef`（商店商品条目）**：`{ kind: int (1..17), num: int, price: int, area: int, ...ItemDef }`
   - **`CraftDef`（特殊合成与变形）**：
     - `synchro`：`{ star: int, tuner: string ("-1" 表示任意调整), materials: string[], result: ItemDef }`
     - `overlay`：`{ star: int, count: int, result: ItemDef }`
     - `wepchange`：`{ from_itm: string, to: ItemDef }`
2. **玩家与房间领域状态类型（`src/Engine/State/`）**
   - **`ClbParaBag`（6 大语义子域）**：`skills()`（技能/参数/时效/`c37_skills`）、`exploration()`（`smeo` 记忆/`itmq` 队列/`spatial`）、`combatState()`（`battle_turns`/`mercchase`/`coveratk`/`mate`/`zombie*`）、`equipment()`（`elements`/`setitems`/`smartmix`/`consumpt`）、`achievements()`（`achvars`）、`uiState()`（`dialogue`/`noskip_dialogue`/`*bgmbook`）。
   - **`GameVarsBag`（3 大生命周期）**：`seed()`（开局只读配方池）、`worldFlags()`（局内 Boss 与特殊天气状态）、`runtime()`（API/Bot 运行状态）。
   - **`StatusSlotRegistry`（5 活跃具名映射）**：`clbstatusa -> elementBagLost`、`nikstatusa -> diceFateMode`、`nikstatuse -> diceBonusState`、`statusa -> combatExtraStatusA`、`flare -> achievementFlareFlag`（其余 22 个零引用字母列冻结待 `M4.5.5` 移除）。

### 4.6 阶段 4.7 专项设计：世界辞典解耦与掉落/NPC 存取性能调优

> **设计动机**：在 `M4.5`（模型与 `players` 规范化）及 `M4.6`（纯规则表 JSON 化）落地后，对开局链路与存储层的全量量化审计表明：当前仅靠“单局分房小表 + Stage 4 内存驻留”掩盖了索引缺失、冗余全表扫描、410 次单行插入、掉落物理行 5.7× 膨胀及静态地图文本每请求重复编解码等结构性低效。本阶段专攻 **“数据库/内存热路径止损 + 世界辞典合理拆解”**，兼顾零风险渐进上线与高性价比性能收益。

#### 4.6.1 现状量化审计基线
1. **两大遗留核心辞典现状（尚未纳入 `M4.6` JSON 体系）**：
   - **[npcdict_1.php](file:///c:/inetpub/wwwroot/gamedata/cache/npcdict_1.php)**（`240,955` bytes）：含 **25** 个 `typeId`、**126** 个已展平模板（`source`：`sub` 63 / `asub` 55 / `esub` 8，单模板含 109 字段、序列化约 `2,368` bytes）及 `$npc_evolve` 进化映射 **8** 条。常规探索不加载，由 [get_npcdict()](file:///c:/inetpub/wwwroot/include/game/npcdict.func.php#L69-L80) 以函数 `static` 缓存按需加载。
   - **[gameresource_1.php](file:///c:/inetpub/wwwroot/gamedata/cache/gameresource_1.php)**（`281,159` bytes，PHP 内存增量 `~806 KB`）与 **[gameresource_2.php](file:///c:/inetpub/wwwroot/gamedata/cache/gameresource_2.php)**（`282,455` bytes）：含 36 个顶级地图键（`0..34` + `99` 随机池）、共 **68** 个分支、**1,201** 条掉落配方；并在文末混放全局刷怪规则 `$npc_spawn_config`（`init` 6 类 / `add` 17 类）、`$npc_sub_pls` 与抽图配方 `$game_maps_mode`。此外 Stage 4 Worker 每次房间切换时会把整份 `gameresource` 纳入预加载段。
2. **开局 `rs_game()` 初始化瓶颈**：
   - **`mode & 8`（`spawn_npc_all()`）410 次单行往返**：合并地图分支计划（`get_map_npc_plan()` 26 名）与全局 `init` 池（384 名，含 `type=90` 280 名、`type=92` 100 名）后，全量 0 分支共生成 **410** 条 NPC；循环中逐条调用 `array_insert`，造成 410 次独立 INSERT 往返。
   - **`mode & 16`（及后续 `add_once_area()` `rs_game(16+32)`）掉落物理行膨胀**：`for ($j = $inum; ...)` 将同名同属性物品物理展开为多行（全量 0 分支 `area=0/99` 一次性插入 `mapitem` 约 **5,211** 行、`maptrap` 约 **154** 行；跨阶段共 `6,346` 实体实际上仅对应 **`1,109`** 个 `(pls, 属性)` 唯一组合，物理行数膨胀约 **5.7 倍**）。
3. **热路径数据库与内存存储低效点**：
   - **`pls` 索引缺失**：[reset.sql](file:///c:/inetpub/wwwroot/gamedata/sql/reset.sql) / [all.sql](file:///c:/inetpub/wwwroot/gamedata/sql/all.sql) 的 `mapitem`、`maptrap`（及 v3 [players.sql](file:///c:/inetpub/wwwroot/gamedata/sql/players.sql)）均只有主键而无 `pls` 索引。`gen_item_queue()`（`SELECT iid FROM mapitem WHERE pls=?`）、`search`/`search_queue` 陷阱判定（`SELECT * FROM maptrap WHERE pls=? ORDER BY itmk DESC`）与遇敌判定在直连 MySQL 时全部退化为全表扫描 + `filesort`。
   - **Stage 4 内存查询线性扫描**：[InMemoryDbDriver](file:///c:/inetpub/wwwroot/src/Engine/Battle/InMemoryDbDriver.php#L641-L647) 查询 `WHERE pls = X` 时依赖 `RoomInstance::getAllMapItems()` / `getAllPlayers()` 遍历全房 5,000+ 对象，缺少按 `pls` 分桶。
   - **遇敌二次回查与尸体滞留**：[discover()](file:///c:/inetpub/wwwroot/include/game/search.func.php#L605-L626) 与 [discover_queue()](file:///c:/inetpub/wwwroot/include/game/search_queue.func.php#L281-L300) 先 `SELECT * FROM players WHERE pls=? AND pid!=?` 拉取全部生死角色整行，抽中 `$eid` 后立即再调用一次 `fetch_playerdata_by_pid($eid)` 重复查询整行；且 NPC/玩家死后留表使 `WHERE pls=?` 越扫越重。
   - **静态文案高频序列化开销**：`acbra3_game.mapinfo` 存储整份 `$mapinfo` JSON（分支 0 全量 **6,767** bytes），其中只读 HTML 文案 `areainfo` 占 **5,142 bytes（76%）**，每次 HTTP 请求 `load_gameinfo()` / `save_gameinfo()` 都伴随无谓的传输与编解码。
   - **字符列类型冗余**：`mapitem` / `maptrap` 采用固定宽度 `char(30/40/10)`（`utf8mb4` 下空属性 `itmsk char(40)` 仍占固定字节填充），且 `gen_item_queue()` 将百余个未去重 `iid` 写入每位玩家 `clbpara['itmq']`（~1.1 KB/人），放大移动/探索的 `clbpara` 脏写体积。

#### 4.6.2 渐进优化四步法（M4.7.1 ~ M4.7.4）
- **M4.7.1：索引补全、批量刷怪与二次回查消除（零结构风险、立即可用）**
  1. **补齐核心索引并收敛变长列**：在 [reset.sql](file:///c:/inetpub/wwwroot/gamedata/sql/reset.sql)、[all.sql](file:///c:/inetpub/wwwroot/gamedata/sql/all.sql)、[mapitem.sql](file:///c:/inetpub/wwwroot/gamedata/sql/mapitem.sql) 与 [maptrap.sql](file:///c:/inetpub/wwwroot/gamedata/sql/maptrap.sql) 中为 `mapitem` 添加 `INDEX IDX_PLS_IID (pls, iid)`（使 `gen_item_queue()` 命中覆盖索引免回表），为 `maptrap` 添加 `INDEX IDX_PLS_ITMK (pls, itmk)`（消除全表扫描与 `filesort`），并将两表 `itm/itmk/itms/itmsk` 改为 `varchar`；同时确保 v3 [players.sql](file:///c:/inetpub/wwwroot/gamedata/sql/players.sql) 同步补齐 `INDEX PLS_HP (pls, hp)`（与 `players_v4.sql` 对齐）。
  2. **消灭遇敌二次查库**：改造 [search.func.php](file:///c:/inetpub/wwwroot/include/game/search.func.php) 与 [search_queue.func.php](file:///c:/inetpub/wwwroot/include/game/search_queue.func.php) 的遇敌初筛 SQL，首查仅拉取 `pid, type, hp, horizon`（及尸体初筛或轻列），仅对随机命中的唯一 `$eid` 调用一次 `fetch_playerdata_by_pid($eid)`。
  3. **开局 `spawn_npc_all()` 改批量插入**：重构 [npcdict.func.php](file:///c:/inetpub/wwwroot/include/game/npcdict.func.php) 中的 `spawn_npc_all()`，按每批 50–100 条拼接多行 `INSERT`（并确保 `InMemoryDbDriver` 批插入或直通 `RoomInstance::upsertPlayer()`），将 410 次往返压缩至 ~5 次。

- **M4.7.2：Stage 4 内存二级桶索引与 `game.mapinfo` 瘦身**
  1. **`RoomInstance` 按 `pls` 分桶索引**：在 [RoomInstance.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/RoomInstance.php) 维护 `$mapItemsByPls`、`$mapTrapsByPls`、`$playersByPls` 二级索引（在 `hydrate` / `insert` / `update` / `delete` 时同步维护），并让 [InMemoryDbDriver::execSelect()](file:///c:/inetpub/wwwroot/src/Engine/Battle/InMemoryDbDriver.php#L543) 对简单 `pls = N` 查询直走分桶 $O(1)$ 定位，单图探索过滤耗时降低 ~30 倍。
  2. **剥离 `acbra3_game.mapinfo` 中的静态 `areainfo`**：在 [system.func.php](file:///c:/inetpub/wwwroot/include/system.func.php) 与 [RoomContext.php](file:///c:/inetpub/wwwroot/src/Engine/State/RoomContext.php) 中使 `game.mapinfo` 仅持久化轻量的动态选图/分支结果（如 `$mapid` 与自定义覆盖），静态 `areainfo`、`xyinfo`、`bg` 运行时按 `(pls, branchId)` 从 `ConfigRepository` 内存缓存水合读取（保持兼容老局完整 `mapinfo` 字段读入），削减 75%+ `game` 表 JSON 编解码体积。
  3. **无效尸体快速跳过标记（可选）**：配合已舔空判定引入轻量状态位或配合 `players_v4` 的 `(pls, hp)` 索引快速绕过无价值尸体。

- **M4.7.3：世界辞典解耦 JSON 化（保留 `resourcemng` / 房间隔离与编辑友好性）**
  > 原则：不为“一刀切转 JSON”而制造数百 KB 的单文件巨型 JSON；按访问频次与人类可编辑性拆分边界。
  1. **`npcdict` 全面 JSON 化**：将 `npcdict_1.php`（126 模板 + `$npc_evolve`）转为 `gamedata/config/npc_dict_1.json`（附 `_schema_index` 并接入 `ConfigRepository` 进程缓存，由 [npcdict.func.php](file:///c:/inetpub/wwwroot/include/game/npcdict.func.php) 统一读取，后台同步接入 `npcdictmng` / `jsoncfgmng`）。
  2. **`gameresource` 规则与地图本体分离**：
     - 将文末轻量刷怪与抽图规则（`$npc_spawn_config`、`$npc_sub_pls`、`$game_maps_mode`）独立迁移至 `gamedata/config/spawn_rules_1.json`（按需衍生 `_2.json`），可直接挂载 `jsoncfgmng` 可视化编辑；
     - 地图本体 `$maps`（含 68 分支 HTML 文案与 1,201 条配方）**按“分图源数据 JSON（如 `gamedata/config/maps/map_{id}.json` 或 `resourcemng` 维护）→ 房间编译缓存/私有副本 `gameresource_room_{id}`”** 演进，保证单图 Diff 清晰、HTML 可编辑性与房主房间自定义副本零回归。

- **M4.7.4：地上掉落堆叠聚合（阶段五前高收益可选评估项）**
  - 为 `mapitem` 评估引入 `qty SMALLINT UNSIGNED NOT NULL DEFAULT 1` 将同类同属性系统掉落聚合存储（`5,211` 行 → `~1,109` 行），但**前置准入门槛**是 `gen_item_queue()` / 探索抽取必须同步改为按 `qty` 展开队列权重或按 `qty` 加权抽样，并新增统计分布测试证明不改变现有“高数量基础消耗品更高摸出率”的玩法数学期望后才允许合入。

---

### 4.7 阶段五预留：即时互动图形战场（路线二空间层）
- **状态空间扩展点**（在 `ActorState` 与地面物品数据结构中预留 `spatial` 槽位）：
  - `pls`（所在区域大地图 ID）保持与经典模式一致，用于跨区传送、禁区判定与配置复用。
  - 区域内部增加连续空间属性：`x: float`, `y: float`, `vx: float`, `vy: float`, `facing: float`, `radius: float`。
- **空间模拟与图形渲染预留**：
  - 为 `gamecfg` 新增实时图形模式标识（例如模式 `3`，保留模式 `1/2` 经典文字玩法）。
  - 在 `RoomInstance` 上开启 `10–20Hz` 的空间 Tick 子循环（位置推进、碰撞/射程判定、AOI 视野裁剪），复用阶段二/三的 WebSocket 通道按固定 Tick 广播轻量位置快照（高频帧可按需切换 MessagePack / 二进制 `ArrayBuffer`），前端挂载 PixiJS / Phaser Canvas 渲染层。

---

## 5. 开发推进与进度追踪清单（Tracking Checklist）

> 每次完成一个子里程碑后，应更新下方复选框，记录实际改动文件与通过的测试命令。

### 阶段一：状态与上下文对象化（M1）
- [x] **M1.1**：搭建 `include/engine.inc.php` 与 `src/Engine/` 基础骨架（`ConfigRepository`、`RoomContext`、`ActorState`、`ActorRepository`、`LegacyBridge`、`GameKernel`），完成 `tests/test_engine_stage1_bridge.php`。
- [x] **M1.2**：房间级状态收口（`config` / `load_gameinfo` / `save_gameinfo` / `save_combatinfo` / `derive_map_flaglists` / `migrate_mapinfo_flags` 委托给 `RoomContext`，并在 `common.inc.php` 与 `chat.php` 引导 `GameKernel::bootRoomFromGlobals()`；`advance_gamestate` / `rs_game` 通过零拷贝 `$GLOBALS` 桥接运行在统一 `RoomContext` 上），通过全套既有回归测试。
- [x] **M1.3**：角色读取/保存收口至 `ActorRepository`，完成 `game.php` / `command.php` 主角引导与 `search_queue.func.php` / `search.func.php` 试点改造（统一 `RoomContext::canMoveTo()` 与 `ActorState` 解包，并修复 `move_queue()` 在快速模式下的 `$moveto >= $plsnum` 越界误判）。
- [x] **M1.4**：完成 `itemmain` / `item` / `revbattle` / `revcombat` / `revattr` / `revclubskills` / `revclubskills_extra` / `club37` 的 `ActorState` 对象化与 `engine_unwrap_actor_ref()` 解包迁移，彻底兼容显式 `ActorState` 传参与 `GameKernel::primaryActor()` 绑定。

### 阶段二：结算与表现解耦（M2）
- [x] **M2.1**：设计并落地 `DomainEvent`、`EventBus` 与 `ActionResult` 模型（集成至 `GameKernel::events()` 与 `engine_events()` / `engine_emit()`）。
- [x] **M2.2**：核心逻辑（移动/探索/道具获取丢弃合并移动/副武器切换/技能升级切换/战斗结算/被动战报抽取）发射语义领域事件，并通过 `LegacyHtmlAdapter` 重构 `command.php` 输出组装，保持文字前端 `showData()` 100% 兼容。
- [x] **M2.3**：落地 `JsonProtocolAdapter`（支持 `phpdts.v2` 协议信封与增量摘要），并在 `chat.php` + `chat.htm` + `game20130526.js` 接入 3–5s 增量状态脉冲，实现文字前端无需手动点击即可自发刷新存活数、被动遇袭日志、血量状态栏、禁区自动传送位置/背景与阵亡/结束状态。

### 阶段三：WebSocket 接入与服务端主动心跳（M3）
- [x] **M3.1**：搭建纯 PHP 7.4 原生常驻 WebSocket 网关进程（`TokenAuth`、`WsFrameCodec`、`WsServer`、`bin/ws_server.php`），并通过 IIS ARR / URL Rewrite（`web.config` `/ws`）代理转发实测。
- [x] **M3.2**：落地 `1Hz RoomTimer` 主动接管 `advance_gamestate()` 心跳，并在 `common.inc.php` / `chat.php` 实现“守护进程在线免 HTTP 抢锁 + 离线自动兜底”；在 `logsave()` / `chat.php` / `command.php` 接入异步推送出站队列即时广播 `pulse` 与 `chat`。
- [x] **M3.3**：文字前端（`game.php` + `chat.htm` + `game20130526.js`）接入 `initGameWebSocket()` 接收毫秒级下行推送并保持断线平滑降级回阶段二 HTTP 脉冲轮询。

### 阶段四：玩家服务端与内存战场端隔离（M4）
- [x] **M4.1**：定义平台端 ↔ 战场端开房与局末结算接口契约（`InitRoomPayload` / `SettleMatchPayload`）。
- [x] **M4.2**：对局实体与地面物/陷阱全内存化，实现单房间串行队列无锁结算（`RoomInstance` / `InMemoryDbDriver` / `BattleCommandQueue` / `BattleActionRunner` + `WsServer` 上行 `cmd` 指令直通与 5s 异步快照持久化）。

### 阶段 4.5：领域模型规范化、遗留低效表达清理与高效数据库管理（M4.5）
- [x] **M4.5.1**：落地兼容门面与双向引用视图（`ClbParaBag` 6 子域、`GameVarsBag` 3 生命周期域、`ItemSlotView`、`StatusSlotRegistry`），保持与旧 `$pdata` / `$GLOBALS` 100% 互通。
- [x] **M4.5.2**：落地 `GameLogger`（`engine_log()`）语义反馈器与核心路径 `$log .=` 双轨解耦（同步产出兼容 HTML 与结构化 `DomainEvent`，收口内联 `<script>`）。
- [x] **M4.5.3**：按“Batch A 探索 → Batch B 装备背包 → Batch C 战斗技能 → Batch D 成就与世界状态”四批次缓步替换旧表达（每批全绿回归）。
- [x] **M4.5.4**：落地 `RoomInstance` / `ActorRepository` 列级 Dirty Diff 增量持久化，并对齐更新 `gamedata/sql/` 权威基准脚本（InnoDB + `utf8mb4`）。
- [x] **M4.5.5**：落地 `PlayerRowCodec` 双模适配器与 Schema v4 迁移脚本（`players` 表 161 列 → 46 列高内聚结构，零停机切换）。

### 阶段 4.6：`gamedata/cache/` 游戏配置表标准化与统一加载架构（M4.6）
- [x] **M4.6.1**：扩展 `ConfigRepository` 统一配置读取器（`getLootPool` / `getTieredLootPool` / `getShopCatalog` / `getSynchroRecipes` / `getOverlayRecipes` / `getWeaponChanges`），支持 `gamedata/config/*.json` 优先与旧 CSV/`<<<EOT` 兼容兜底，并内置常驻进程缓存。
- [x] **M4.6.2**：将 `item.func.php`、`club37.func.php`、`valid.php`、`system.func.php`、`itemmain.func.php`、`special.func.php`、`itemplace.func.php`、`resources.func.php`、`devtools/printitm.func.php` 及 `help*.php` 切换至统一读取器，彻底修复 Stage 4 常驻进程 `include_once` 二次开箱变量丢失 Bug。
- [x] **M4.6.3**：在 `gamedata/config/` 生成 3 张含 `_schema_index` 注释的聚合 JSON 总表（`loot_pools_1.json`、`shop_catalog_1.json`、`special_craft_1.json`）及索引手册 `README_SCHEMA.md`；先采用**方案 B**将 21 个旧文件改造为带数据类型注释的薄兼容转发桩，并在 `localhost` 完成 `tests/test_engine_stage4_6_cache_config.php` 与全链路实机验证。
- [x] **M4.6.4**：在 `localhost` 全量验证无误并确认无任何隐式依赖后，切换为**方案 A**正式删除 `gamedata/cache/` 下 21 个过渡碎片桩文件，使 `gamedata/config/*.json` 成为唯一权威游戏数值源。

### 阶段 4.7：世界辞典解耦与掉落/NPC 存取性能调优（M4.7）
- [x] **M4.7.1**：为 `mapitem`（`IDX_PLS_IID (pls, iid)`）、`maptrap`（`IDX_PLS_ITMK (pls, itmk)`）及 v3 `players`（`PLS_HP (pls, hp)`）补全热点索引并收敛 `mapitem`/`maptrap` 为 `varchar`；消除 `discover()` / `discover_queue()` 遇敌二次全行回查；将 `spawn_npc_all()` 410 次单行插入改为批量多行插入。
- [x] **M4.7.2**：在 `RoomInstance` / `InMemoryDbDriver` 落地按 `pls` 分桶的内存二级索引；将只读静态 `areainfo`/`xyinfo`/`bg` 剥离出 `acbra3_game.mapinfo` 持久化体积（按 `(pls, branchId)` 动态水合），并可选引入无效尸体跳过标记。
- [x] **M4.7.3**：将 `npcdict` 转为 `gamedata/config/npc_dict_{cfg}.json`（接入 `ConfigRepository` 与后台编辑）；将 `gameresource` 文末规则（`$npc_spawn_config`、`$npc_sub_pls`、`$game_maps_mode`）独立抽离为规则 JSON，地图 `$maps` 本体采用分图 JSON/编辑源码 + 编译/房间副本隔离策略。
- [ ] **M4.7.4**（可选）：在完成概率分布等价性严格测试前提下，评估 `mapitem` 堆叠 `qty` 与 `gen_item_queue()` 加权展开方案。

### 阶段五：即时互动图形战场（M5）
- [ ] **M5.1**：`ActorState` 与局部地图扩展 2D 空间坐标与碰撞规则。
- [ ] **M5.2**：实现 10–20Hz 空间 Tick、AOI 裁剪与二进制帧压缩（按需），接入 Canvas/WebGL 前端完成路线二闭环。

---

## 6. 阶段推进日志（Execution Log）

### 2026-11-18 — 阶段一：M1.1 / M1.2 / M1.3 完成
- **M1.1（引擎基础设施与双向零拷贝桥接）**：
  - 新增轻量引导 [include/engine.inc.php](file:///c:/inetpub/wwwroot/include/engine.inc.php)，注册 `NMForce\PHPDTS\Engine\` PSR-4 自动加载器并提供 `engine_kernel()` / `engine_room()` / `engine_actor_repo()` 入口，全程兼容 PHP 7.4.32 且无 `vendor/` 强依赖。
  - 落地 [ConfigRepository.php](file:///c:/inetpub/wwwroot/src/Engine/Config/ConfigRepository.php)（支持 `room_resource_id` 私有副本解析、按模式隔离变量缓存 `loadVariables()` 与显式缓存失效）、[RoomContext.php](file:///c:/inetpub/wwwroot/src/Engine/State/RoomContext.php)（支持多房间隔离存储模式与 `$GLOBALS` 零拷贝绑定模式）、[ActorState.php](file:///c:/inetpub/wwwroot/src/Engine/State/ActorState.php)（实现引用型 `\ArrayAccess` / `\IteratorAggregate` / `\Countable` 与领域方法）、[ActorRepository.php](file:///c:/inetpub/wwwroot/src/Engine/State/ActorRepository.php)、[LegacyBridge.php](file:///c:/inetpub/wwwroot/src/Engine/Bridge/LegacyBridge.php) 与 [GameKernel.php](file:///c:/inetpub/wwwroot/src/Engine/Kernel/GameKernel.php)。
  - 新增单元与集成测试 [test_engine_stage1_bridge.php](file:///c:/inetpub/wwwroot/tests/test_engine_stage1_bridge.php)，验证多房间隔离、双向零拷贝同步、DB 读写与快速模式非连续图 ID 移动校验（40/40 断言通过）。
- **M1.2（房间状态与配置/世界桥接收口）**：
  - 在 [global.func.php](file:///c:/inetpub/wwwroot/include/global.func.php) 中引入 `engine.inc.php`，并将 `config()`、`load_gameinfo()`、`derive_map_flaglists()`、`migrate_mapinfo_flags()`、`save_gameinfo()`、`save_combatinfo()` 收口至 `RoomContext` / `ConfigRepository`。
  - 在 [common.inc.php](file:///c:/inetpub/wwwroot/include/common.inc.php) 与 [chat.php](file:///c:/inetpub/wwwroot/chat.php) 中引导 `GameKernel::bootRoomFromGlobals()`，保持 [test_room_mode.php](file:///c:/inetpub/wwwroot/tests/test_room_mode.php) 的既有源码探测序断言；[system.func.php](file:///c:/inetpub/wwwroot/include/system.func.php) 中的 `advance_gamestate()` / `rs_game()` 通过零拷贝 `$GLOBALS` 别名与同一 `RoomContext` 联动（其显式 `$room` 参数签名的完全去全局化将在后续按需跟进，无源码断言冲突）。
- **M1.3（玩家实体收口与探索移动试点）**：
  - 在 [game.func.php](file:///c:/inetpub/wwwroot/include/game.func.php) 中将 `fetch_playerdata_by_name()`、`fetch_playerdata_by_pid()`、`player_save()` 收口至 `ActorRepository`，将 `get_safe_plslist()` 收口至 `RoomContext::getSafePlaceList()`。
  - 在 [game.php](file:///c:/inetpub/wwwroot/game.php) 与 [command.php](file:///c:/inetpub/wwwroot/command.php) 中接入 `engine_kernel()->bootActorFromPdata($pdata)` 建立主视角 `ActorState` 与提取变量的双端同步。
  - 在 [search.func.php](file:///c:/inetpub/wwwroot/include/game/search.func.php)（`check_can_move`）与 [search_queue.func.php](file:///c:/inetpub/wwwroot/include/game/search_queue.func.php)（`sq_unwrap_actor_ref`、`move_queue`、`search_forward`、`search_backward`、`discover_queue`、`focus_item_queue` 等）中完成 `ActorState` 参数兼容与 `RoomContext::canMoveTo()` / `isAreaRestricted()` 收口，并一并修复了 `move_queue()` 遗留的快速模式 `($moveto >= $plsnum)` 错误拦截高编号地图 Bug。
- **M1.4（道具、战斗与技能模块上下文对象化，阶段一圆满闭环）**：
  - 在 [include/engine.inc.php](file:///c:/inetpub/wwwroot/include/engine.inc.php) 新增通用解包助手 `engine_unwrap_actor_ref(&$data = null)`（`search_queue.func.php` 的 `sq_unwrap_actor_ref()` 同步复用该助手），支持统一将 `ActorState`、原生数组或缺省上下文（回退 `GameKernel::primaryActor()` / 全局 `$pdata`）解包为底层引用数组且不覆写调用方 `ActorState` 变量。
  - 完成核心模块改造：[itemmain.func.php](file:///c:/inetpub/wwwroot/include/game/itemmain.func.php)（`trap`/`itemfind`/`itemget`/`itemdrop`/`itemoff`/`itemadd`/`itemmerge`/`itemmove`/`itembuy`/`getcorpse`/`change_subwep` 移除函数内零散 `global ${'itm'.$i}` 与 `global $pdata` 依赖）、[item.func.php](file:///c:/inetpub/wwwroot/include/game/item.func.php)（`itemuse`）、[revbattle.func.php](file:///c:/inetpub/wwwroot/include/game/revbattle.func.php)（`revbattle_prepare`）、[revcombat.func.php](file:///c:/inetpub/wwwroot/include/game/revcombat.func.php)（战后刷新同步重建 `bootActorFromPdata($pdata)`）、[revattr.func.php](file:///c:/inetpub/wwwroot/include/game/revattr.func.php)（`deal_ex_damage_prepare_events`）、[revclubskills.func.php](file:///c:/inetpub/wwwroot/include/game/revclubskills.func.php)（`upgclbskills` / `check_can_upgclbskills` / `switchclbskills`，并消除 `upgclbskills` 中 `global $$snm_key` 对隔离角色属性引用的覆盖）、[revclubskills_extra.func.php](file:///c:/inetpub/wwwroot/include/game/revclubskills_extra.func.php)（技能事件、佣兵及特技助手）；保留 [club37.func.php](file:///c:/inetpub/wwwroot/include/game/club37.func.php) 既有实现不变，实测可直接驱动 `ActorState`。
  - 在 [test_engine_stage1_bridge.php](file:///c:/inetpub/wwwroot/tests/test_engine_stage1_bridge.php) 新增 M1.4 隔离对象测试（`itemmove` / `itemmerge` / `change_subwep` / `upgclbskills` / `Club 37`）及本地 MySQL（`localhost:3306` `acdts3` 只读加载）+ IIS（`http://127.0.0.1/index.php` HTTP 200）联动验收，48/48 断言通过。
- **验证基线**：10 套测试脚本（`test_map_flags`、`test_maps_mode`、`test_room_mode`、`test_admin_cfgmng`、`test_init_pool`、`test_spawn_config_equiv`、`test_tpl_compile`、`test_map_npc_spawn`、`test_club37`、`test_engine_stage1_bridge`）与本地 IIS / MySQL 实库只读验收全部通过，零 UTF-8 BOM。

### 2026-11-18 — 阶段二：M2.1 / M2.2 / M2.3 完成
- **M2.1（领域事件与协议中立结果模型）**：
  - 落地 [DomainEvent.php](file:///c:/inetpub/wwwroot/src/Engine/Event/DomainEvent.php)、[EventBus.php](file:///c:/inetpub/wwwroot/src/Engine/Event/EventBus.php) 与 [ActionResult.php](file:///c:/inetpub/wwwroot/src/Engine/Kernel/ActionResult.php)，并在 [GameKernel.php](file:///c:/inetpub/wwwroot/src/Engine/Kernel/GameKernel.php) 与 [include/engine.inc.php](file:///c:/inetpub/wwwroot/include/engine.inc.php) 提供 `engine_events()` 与 `engine_emit()`。
- **M2.2（核心动作事件化与表现解耦适配）**：
  - 在 [ActorRepository.php](file:///c:/inetpub/wwwroot/src/Engine/State/ActorRepository.php) 新增 `drainPendingLogs()` 收口 [game.php](file:///c:/inetpub/wwwroot/game.php) / [command.php](file:///c:/inetpub/wwwroot/command.php) 的被动战报读取与 `prcsd=1` 标记，并在命中新战报时发射 `actor.passive_log`。
  - 在 [search_queue.func.php](file:///c:/inetpub/wwwroot/include/game/search_queue.func.php)、[itemmain.func.php](file:///c:/inetpub/wwwroot/include/game/itemmain.func.php)、[revclubskills.func.php](file:///c:/inetpub/wwwroot/include/game/revclubskills.func.php) 与 [revcombat.func.php](file:///c:/inetpub/wwwroot/include/game/revcombat.func.php) 接入 `actor.moved`、`actor.searched`、`actor.item_acquired`、`actor.item_dropped`、`actor.item_moved`、`actor.item_merged`、`actor.weapon_swapped`、`actor.skill_upgraded`、`actor.skill_switched`、`combat.resolved` 事件发射。
  - 落地 [LegacyHtmlAdapter.php](file:///c:/inetpub/wwwroot/src/Engine/Adapter/LegacyHtmlAdapter.php)，将 [command.php](file:///c:/inetpub/wwwroot/command.php) 的模板渲染与响应组装收口为 `ActionResult` → `$gamedata` 适配，保留既有 `showData()` 全部 DOM 合约同时附加 `events` 与 `stateDelta`。
- **M2.3（`phpdts.v2` 协议适配与文字前端自发实时脉冲）**：
  - 落地 [JsonProtocolAdapter.php](file:///c:/inetpub/wwwroot/src/Engine/Adapter/JsonProtocolAdapter.php)，实现 `toProtocolEnvelope()`（支持 `command.php?format=v2`）、状态摘要 `computeStateDigest()` 与轻量增量脉冲 `buildPulsePayload()`。
  - 接入 [chat.php](file:///c:/inetpub/wwwroot/chat.php)、[chat.htm](file:///c:/inetpub/wwwroot/templates/default/chat.htm)（`#state_digest` 隐藏域）与 [game20130526.js](file:///c:/inetpub/wwwroot/include/game20130526.js)（`applyPulseData()`）：复用既有聊天轮询定时器，在未发生任何手动点击时自动刷新存活人数、追加被动遭袭战报、在非战斗界面无感更新血量/状态面板、同步禁区传送后地点与背景图，并响应离线阵亡或开局结束。
- **验证与部署说明**：新增 [test_engine_stage2_events.php](file:///c:/inetpub/wwwroot/tests/test_engine_stage2_events.php)；全部 11 套测试脚本、IIS 页面冒烟与模板编译均通过；阶段二运行在现有 IIS + PHP 7.4 + MySQL 架构内，**无需新增守护进程或调整服务器配置**。

> **下一里程碑**：进入 **阶段三（M3：WebSocket 网关与 `1Hz RoomTimer` 主动心跳）**——届时需开启常驻 PHP CLI/Workerman 进程与 IIS/Nginx WS 反向代理。

### 2026-11-18 — 阶段三：M3.1 / M3.2 / M3.3 完成（先行完成 `heritage` 分支备份）
- **版本基线备份**：先将阶段一、阶段二完整产出提交至 `main` 并切出只读备份分支 `heritage`（commit `fc2a0ed`），再在 `main` 上推进阶段三。
- **M3.1（原生 PHP 7.4 WebSocket 网关与 HMAC 鉴权）**：
  - 落地 [TokenAuth.php](file:///c:/inetpub/wwwroot/src/Engine/Gateway/TokenAuth.php)（基于 `$salt` 签发与校验 `user` / `roomId` / `pid` / `exp` 短期 HMAC-SHA256 Token）、[WsFrameCodec.php](file:///c:/inetpub/wwwroot/src/Engine/Gateway/WsFrameCodec.php)（完整 RFC 6455 握手解析与 IIS `X-Original-URL` 兼容、掩码/非掩码帧编解码）、[WsServer.php](file:///c:/inetpub/wwwroot/src/Engine/Gateway/WsServer.php) 与守护入口 [ws_server.php](file:///c:/inetpub/wwwroot/bin/ws_server.php)（默认监听 `127.0.0.1:2346` 承接 IIS [web.config](file:///c:/inetpub/wwwroot/web.config) `/ws` 反向代理，零 Composer 外部依赖）。
- **M3.2（1Hz `RoomTimer` 主动心跳与事件推送信箱）**：
  - 落地 [RoomTimer.php](file:///c:/inetpub/wwwroot/src/Engine/Gateway/RoomTimer.php)：每秒刷新 `$now` 并按房加锁执行 `advance_gamestate()`，当房态变更时直接触发全房推送；通过心跳存活检测使 [common.inc.php](file:///c:/inetpub/wwwroot/include/common.inc.php) 与 [chat.php](file:///c:/inetpub/wwwroot/chat.php) 在网关在线时跳过 HTTP 被动心跳、离线时自动兜底。
  - 在 [global.func.php](file:///c:/inetpub/wwwroot/include/global.func.php)（`logsave`）、[chat.php](file:///c:/inetpub/wwwroot/chat.php) 与 [command.php](file:///c:/inetpub/wwwroot/command.php) 接入非阻塞推送队列 `gamedata/ws_push_queue.jsonl`，被动战报、聊天与房内变动可在 0.2s 内定向触达目标玩家与同房成员。
- **M3.3（前端 WS 客户端与平滑降级）**：
  - 在 [game.php](file:///c:/inetpub/wwwroot/game.php)、[chat.htm](file:///c:/inetpub/wwwroot/templates/default/chat.htm) 与 [game20130526.js](file:///c:/inetpub/wwwroot/include/game20130526.js) 接入 `initGameWebSocket()`（含 25s 应用层 Ping 保活防 IIS ARR 超时与 `ack_digest` 摘要对齐），复用阶段二 `applyPulseData()` 实现实时更新，并在断线或网关未启时无缝回退至 3s HTTP 脉冲轮询。
- **验证与联调**：新增 [test_engine_stage3_ws.php](file:///c:/inetpub/wwwroot/tests/test_engine_stage3_ws.php)，全套 12 项测试、模板编译、零 BOM 检查以及经由本机 **IIS 80 `/ws` 反代 → `bin/ws_server.php`（2346）→ MySQL 3306** 真实握手与 `pulse` 下推联调全部通过。

### 2026-11-18 — 阶段四：M4.1 / M4.2 完成
- **M4.1（平台端 ↔ 战场端开房与局末结算契约）**：
  - 落地 [InitRoomPayload.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/Contract/InitRoomPayload.php) 与 [SettleMatchPayload.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/Contract/SettleMatchPayload.php)，标准 JSON 化隔离平台开房快照（`gameRow` / `players` / `mapItems` / `mapTraps` / `pendingLogs`）与对局结算摘要（胜负状态、击杀生存面板与增量脏数据统计）。
- **M4.2（全内存房间、单队列无锁结算、WS 上行命令直通与异步快照）**：
  - 落地 [RoomInstance.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/RoomInstance.php) 与 [InMemoryDbDriver.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/InMemoryDbDriver.php)：将活跃房间的 `game` / `players` / `mapitem` / `maptrap` / `log` 全量托管于 PHP 常驻内存并提供与 `dbstuff` 等价的 SQL/数组驱动接口与增量脏标记 `flushDirtySnapshot()`（平台外围表 `users`/`chat`/`shopitem` 等自动回落直连 MySQL）。
  - 抽离 [command.php](file:///c:/inetpub/wwwroot/command.php) 主体业务至共享执行器 [command_runner.inc.php](file:///c:/inetpub/wwwroot/include/game/command_runner.inc.php)，并落地单房间 FIFO 队列 [BattleCommandQueue.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/BattleCommandQueue.php) 与全局符号隔离执行器 [BattleActionRunner.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/BattleActionRunner.php)，实现同一房间指令严格串行零竞态结算。
  - 在 [WsServer.php](file:///c:/inetpub/wwwroot/src/Engine/Gateway/WsServer.php) 与 [game20130526.js](file:///c:/inetpub/wwwroot/include/game20130526.js) 接入 `type: "cmd"` → `"cmd_result"` 全双工 WS 通道（内置 4s 超时与断线自动回退 HTTP `command.php` 降级机制）、5s 周期/局末/关服自动快照写回、以及与 1Hz `RoomTimer` 和外部 HTTP 指令的刷新重加载联动。
- **验证与联调**：新增 [test_engine_stage4_memory.php](file:///c:/inetpub/wwwroot/tests/test_engine_stage4_memory.php)，覆盖契约序列化、纯内存零 SQL 驱动、双玩家拾取同一物品串行竞态消除、`move`/`search` 内存执行、增量脏写回与 WS `cmd` 回环闭环，全部 13 套测试与 IIS 冒烟通过。

### 2026-11-23 — 阶段 4.5 与 阶段 4.6 完成（M4.5.1–M4.5.5 + M4.6.1–M4.6.4）
- **M4.6（配置表 JSON 标准化与 Option B → Option A 切换）**：
  - 扩展 [ConfigRepository.php](file:///c:/inetpub/wwwroot/src/Engine/Config/ConfigRepository.php)（`getLootPool`、`getTieredLootPool`、`drawRandomItem`、`getShopCatalog`、`getSynchroRecipes`、`getOverlayRecipes`、`getWeaponChanges`、`getDataSourceMtime`），内置进程缓存、UTF-8 多字节换行安全拆分（避免 `\R` 无 `/u` 误拆 UTF-8 `0x85` 字节）及重入保护。
  - 将 [item.func.php](file:///c:/inetpub/wwwroot/include/game/item.func.php)、[club37.func.php](file:///c:/inetpub/wwwroot/include/game/club37.func.php)、[valid.php](file:///c:/inetpub/wwwroot/valid.php)、[system.func.php](file:///c:/inetpub/wwwroot/include/system.func.php)、[itemmain.func.php](file:///c:/inetpub/wwwroot/include/game/itemmain.func.php)、[special.func.php](file:///c:/inetpub/wwwroot/include/game/special.func.php)、[resources.func.php](file:///c:/inetpub/wwwroot/include/resources.func.php)、[itemplace.func.php](file:///c:/inetpub/wwwroot/include/game/itemplace.func.php)、[printitm.func.php](file:///c:/inetpub/wwwroot/include/devtools/printitm.func.php)、[help.php](file:///c:/inetpub/wwwroot/help.php) 与 [helpmix.php](file:///c:/inetpub/wwwroot/helpmix.php) 全部迁移至 `ConfigRepository`，修复 Stage 4 常驻网关二次开袋局部变量丢失 bug。
  - 落地 `gamedata/config/` 3 张含 `_schema_index` 注释的聚合 JSON（[loot_pools_1.json](file:///c:/inetpub/wwwroot/gamedata/config/loot_pools_1.json)、[shop_catalog_1.json](file:///c:/inetpub/wwwroot/gamedata/config/shop_catalog_1.json)、[special_craft_1.json](file:///c:/inetpub/wwwroot/gamedata/config/special_craft_1.json)）与 [README_SCHEMA.md](file:///c:/inetpub/wwwroot/gamedata/config/README_SCHEMA.md)；经方案 B 在 `localhost` 全量验通后切换为方案 A，正式删除 `gamedata/cache/` 下 21 个旧过渡文件。
- **M4.5.1–M4.5.3（领域门面、双轨日志与四批次渐进清理）**：
  - 落地双向零拷贝门面 [ClbParaBag.php](file:///c:/inetpub/wwwroot/src/Engine/State/ClbParaBag.php)（6 子域）、[GameVarsBag.php](file:///c:/inetpub/wwwroot/src/Engine/State/GameVarsBag.php)（3 生命周期）、[ItemSlotView.php](file:///c:/inetpub/wwwroot/src/Engine/State/ItemSlotView.php) 与 [StatusSlotRegistry.php](file:///c:/inetpub/wwwroot/src/Engine/State/StatusSlotRegistry.php)（显式映射 5 活跃 status 槽位并标记 22 零引用废弃列 `@deprecated`），挂载至 `ActorState` / `RoomContext`。
  - 落地双轨 [GameLogger.php](file:///c:/inetpub/wwwroot/src/Engine/Event/GameLogger.php) 与 `engine_log()`，收口 `command_runner.inc.php` 眩晕内联 `<script>` 计时器至 `ActionResult::$timerMs`，并按 Batch A–D 完成 `search_queue` / `search` / `elementmix` / `itemmix` / `dice` / `revattr_extra` / `revbattle` / `item` / `system` 语义改造。
- **M4.5.4–M4.5.5（列级 Dirty Diff、SQL 对齐与 Schema v4 双模演进）**：
  - 升级 [RoomInstance.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/RoomInstance.php) 与 [ActorRepository.php](file:///c:/inetpub/wwwroot/src/Engine/State/ActorRepository.php) 实现列级 Dirty Diff 增量更新（仅落盘变更列）与 Schema 无关批改助手 `batchPatchWhere()`；同步重构 [club37.func.php](file:///c:/inetpub/wwwroot/include/game/club37.func.php)、[song.inc.php](file:///c:/inetpub/wwwroot/include/game/song.inc.php)、[special.func.php](file:///c:/inetpub/wwwroot/include/game/special.func.php) 与 [item.func.php](file:///c:/inetpub/wwwroot/include/game/item.func.php) 中的 5 处非标量 `players` 原生 `UPDATE`。
  - 对齐更新 [players.sql](file:///c:/inetpub/wwwroot/gamedata/sql/players.sql)、[reset.sql](file:///c:/inetpub/wwwroot/gamedata/sql/reset.sql)、[shopitem.sql](file:///c:/inetpub/wwwroot/gamedata/sql/shopitem.sql) 与 [all.sql](file:///c:/inetpub/wwwroot/gamedata/sql/all.sql) 至 `InnoDB + utf8mb4` 权威基准；落地 [PlayerRowCodec.php](file:///c:/inetpub/wwwroot/src/Engine/Persistence/PlayerRowCodec.php)、[players_v4.sql](file:///c:/inetpub/wwwroot/gamedata/sql/players_v4.sql)（40 标量列 + 6 JSON 列）与 [migrate_v3_to_v4.sql](file:///c:/inetpub/wwwroot/gamedata/sql/migrate_v3_to_v4.sql)，并在本机 MySQL 5.7.44 临时 v4 表上验证通过。
- **验证与存档**：新增 [test_engine_stage4_5_normalization.php](file:///c:/inetpub/wwwroot/tests/test_engine_stage4_5_normalization.php) 与 [test_engine_stage4_6_cache_config.php](file:///c:/inetpub/wwwroot/tests/test_engine_stage4_6_cache_config.php)，15 套全量测试与 IIS 全入口冒烟全通（0 BOM，0 语法错误）。

### 2026-11-23 — M4.6-v2 扩展：全 9 域纯规则配置 JSON 化与后台 `jsoncfgmng` 可视化入口
- **纯规则表扩展迁移（共吸收 27 个旧 PHP 数据文件至 9 张标准 JSON）**：
  - 将 `mixitem_1.php`、`setitems_1.php`、`audio_1.php`、`gamedata/club21cfg.php`、`elementmix_1.php`、`combatcfg_1.php` 经严格 1:1 类型与键值等价校验转为 `mixitem_1.json`、`setitems_1.json`、`audio_1.json`、`club21_1.json`、`elementmix_1.json`、`combatcfg_1.json`，更新 `ConfigRepository`（及 `engine_config()`）、`common.inc.php`、`botservice.php`、`help.php`/`helpmix.php`、`valid.php`、`resources.func.php`、`revattr.func.php`、`club21.func.php`、`elementmix.calc.php`/`func.php`、`BattleActionRunner`、`help.htm`/`help_intro.htm` 并清理对应 6 个旧 PHP 源文件。
- **后台可视化管理入口 `jsoncfgmng`**：
  - 落地 [JsonConfigEditor.php](file:///c:/inetpub/wwwroot/src/Engine/Config/JsonConfigEditor.php)、[jsoncfgmng.php](file:///c:/inetpub/wwwroot/include/admin/jsoncfgmng.php) 与 [admin_jsoncfgmng.htm](file:///c:/inetpub/wwwroot/templates/default/admin_jsoncfgmng.htm)，挂载至 [admin.php](file:///c:/inetpub/wwwroot/admin.php) 与 [admin_menu.htm](file:///c:/inetpub/wwwroot/templates/default/admin_menu.htm)（权限 8）；支持全部 9 个 JSON 域的按需子区展开、50 行分页、类目/等级/关键词筛选（真实下标增量合并，不覆盖未显示项）、`combatcfg` 定长平衡矩阵、`.bak` 自动备份与还原、以及模式 2 未派生前防误改模式 1 保护。

### 2026-11-23 — 阶段 4.7 完成（M4.7.1–M4.7.3：存取性能调优、世界辞典 JSON 化与管理界面双向同步）
- **M4.7.1（SQL 索引补全、遇敌单查与批量刷怪）**：
  - 对齐更新 [reset.sql](file:///c:/inetpub/wwwroot/gamedata/sql/reset.sql)、[all.sql](file:///c:/inetpub/wwwroot/gamedata/sql/all.sql)、[mapitem.sql](file:///c:/inetpub/wwwroot/gamedata/sql/mapitem.sql)、[maptrap.sql](file:///c:/inetpub/wwwroot/gamedata/sql/maptrap.sql) 与 [players.sql](file:///c:/inetpub/wwwroot/gamedata/sql/players.sql)：为 `mapitem` 补建 `IDX_PLS_IID (pls, iid)`、为 `maptrap` 补建 `IDX_PLS_ITMK (pls, itmk)` 并收敛两表短文本为 `varchar`，同时为 v3 `players` 补齐 `PLS_HP (pls, hp)` 索引。
  - 优化 [search.func.php](file:///c:/inetpub/wwwroot/include/game/search.func.php) `discover()` 与 [search_queue.func.php](file:///c:/inetpub/wwwroot/include/game/search_queue.func.php) `discover_queue()`：初筛仅拉取 `pid, hp, type, horizon` 轻列并在内存跳过视界不匹配或已无效死亡候选，仅对随机命中的单个目标执行一次 `fetch_playerdata_by_pid($eid)`。
  - 改造 [npcdict.func.php](file:///c:/inetpub/wwwroot/include/game/npcdict.func.php) `spawn_npc_all()`：按每 50 名 NPC 批次构造多行 `INSERT`（兼容 v3 161 列与 v4 46 列），将 410 次开局单行往返压缩至 `<= 10` 次。
- **M4.7.2（内存 `pls` 二级分桶与 `game.mapinfo` 瘦身）**：
  - 在 [RoomInstance.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/RoomInstance.php) 维护 `$playersByPls`、`$mapItemsByPls`、`$mapTrapsByPls` 二级桶索引，并在 [InMemoryDbDriver.php](file:///c:/inetpub/wwwroot/src/Engine/Battle/InMemoryDbDriver.php) 实现主键（`pid`/`iid`/`tid`）与 `pls`/`pls IN (...)` 约束的索引直取路由（覆盖 `SELECT`/`UPDATE`/`DELETE`）。
  - 在 [system.func.php](file:///c:/inetpub/wwwroot/include/system.func.php)（`rs_game_build_mapinfo()` 记录 `branch`）与 [RoomContext.php](file:///c:/inetpub/wwwroot/src/Engine/State/RoomContext.php)（`dehydrateMapInfoForDb()` / `hydrateMapInfoStaticFields()`）实现 `acbra3_game.mapinfo` 只读文案（`areainfo`/`xyinfo`/`bg`）脱水存储与轻量 `map_meta` 动态水合（单局持久化 JSON 体积缩减 >65%），房间私有副本保持兼容直存。
- **M4.7.3（世界辞典 JSON 化与管理后台全量双向同步）**：
  - 落地 [npc_dict_1.json](file:///c:/inetpub/wwwroot/gamedata/config/npc_dict_1.json)（126 模板 + 8 进化对，清理旧 `npcdict_1.php`）、[spawn_rules_1.json](file:///c:/inetpub/wwwroot/gamedata/config/spawn_rules_1.json) / [spawn_rules_2.json](file:///c:/inetpub/wwwroot/gamedata/config/spawn_rules_2.json)、分图源 [maps_1/](file:///c:/inetpub/wwwroot/gamedata/config/maps_1)（36 张地图独立 JSON + `_index.json`）及轻量元数据 [map_meta_1.json](file:///c:/inetpub/wwwroot/gamedata/config/map_meta_1.json)，并在 [ConfigRepository.php](file:///c:/inetpub/wwwroot/src/Engine/Config/ConfigRepository.php) 新增 `getNpcDict` / `getSpawnRules` / `getAllMaps` / `getMapMeta`；迁出 [npcdict.func.php](file:///c:/inetpub/wwwroot/include/game/npcdict.func.php)、[help.php](file:///c:/inetpub/wwwroot/help.php)、[helpnpc.php](file:///c:/inetpub/wwwroot/helpnpc.php) 与 [maphelp.php](file:///c:/inetpub/wwwroot/maphelp.php) 的旧 PHP 辞典硬包含。
  - **同步更新全部后台配置编辑器**：升级 [npcdictmng.php](file:///c:/inetpub/wwwroot/include/admin/npcdictmng.php) / [admin_npcdictmng.htm](file:///c:/inetpub/wwwroot/templates/default/admin_npcdictmng.htm) 直接编辑 `npc_dict_{cfg}.json`（含模式 2 安全派生保护）；修复 [cfgfile.func.php](file:///c:/inetpub/wwwroot/include/admin/cfgfile.func.php) `regenerate_gameresource_file()` 过去保存会丢失 `$game_maps_mode` 与快速模式头部标记的问题，并在 [resourcemng.php](file:///c:/inetpub/wwwroot/include/admin/resourcemng.php) 保存/打标/恢复主模式时双向同步分图 JSON 与 `map_meta`；扩展 [JsonConfigEditor.php](file:///c:/inetpub/wwwroot/src/Engine/Config/JsonConfigEditor.php) 与 [jsoncfgmng.php](file:///c:/inetpub/wwwroot/include/admin/jsoncfgmng.php) 支持第 10、11 域 `spawn_rules`（自动重编译 `gameresource_{cfg}.php`）与 `npc_dict`（补齐 `npc_evolve` 与基础模板总览编辑）。
- **验证与存档**：新增 [test_engine_stage4_7_perf.php](file:///c:/inetpub/wwwroot/tests/test_engine_stage4_7_perf.php) 并扩展 [test_admin_cfgmng.php](file:///c:/inetpub/wwwroot/tests/test_admin_cfgmng.php)，全量 16 套测试与实库 MySQL 5.7 DDL 索引验收通过。

> **下一里程碑**：进入 **阶段五（M5：2D 空间坐标与即时互动图形战场）**（`M4.7.4` 地上掉落堆叠为可选性能预留）。
>
> **前后端解耦与 Monorepo 演进子计划**：关于 `.htm` 模板退役、根目录 37 个入口收敛、`backend/` 与 `frontend/` 同仓分包执行顺序，以及 Yii3 骨架适配度对比，详见 [monorepo_decoupling_plan.md](file:///c:/inetpub/wwwroot/docs/monorepo_decoupling_plan.md)。
