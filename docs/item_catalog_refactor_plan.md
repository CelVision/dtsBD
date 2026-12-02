# 物品中央图鉴化与武器重构进度跟踪文档

> **当前阶段定位**：先评估并落地**全物品中央图鉴表模式（Phase 0 ~ Phase 4）**；待物品 `TemplateID` / 原型与实例双层模型全部跑通且回归通过后，再启动 **武器子分类与攻击模块设计（Phase 5）**。

---

## 一、核心结论：能否“完美迁移”？

**结论：不能通过简单“抽取一张全局 ID 表并 1:1 替换所有字段”实现零成本无损平移；但通过「`ItemTemplate`（静态原型） + `ItemInstance`（运行期实例）」双层解耦，并前置清理 7 类数据与架构阻碍，可以实现高质量、可验证、无数据失真的平滑迁移。**

核心原因在于：
1. 原版 PHP 并没有真正的“中央物品数据库”，而是散落在各个业务文件里复制属性；
2. 现有 Go 数据文件（`server/data/`）沿用了 PHP 的平铺复制结构，同时混入了同名多档位、同名跨 `kind`、动态创建缺失原型等历史包袱；
3. 游戏玩法本身允许**运行期就地改写物品的 `Name`、`Kind`、`Effect`、`Stack`、`Flags`**（改名卡、安雅改造、宝石强化、食物掺毒、水果刀削皮），如果“图鉴 ID”和“实例字段”不解耦，迁移会破坏游戏机制或重新退化回字符串匹配。

---

## 二、全量数据审计基线（2026-11-30 实测）

### 1. 原版 PHP `itmlist` 对比
- `backend/include/devtools/printitm.func.php` 生成的 `backend/gamedata/cache/itmlist_1.php` 只是一张 **`index => '物品名'` 的扁平名字索引表**（包含 `1,966` 行条目，末尾甚至存在 `1964 =>` 重复键）。
- 它**不包含任何 `kind` / `effect` / `stack` / `flags` 定义**，无法直接作为图鉴数值真相源复用。

### 2. Go 端 `server/data/` 全量扫描统计
扫描范围覆盖：`maps/map_*.json`（1,201 条）、`npcs.json`（898 条）、`loot_pools.json`（分级池 698 条 + 扁平池 369 条）、`recipes.json` 产物（351 条）、`shops.json`（194 条）、`special_craft.json`（wepchange 52 条 + synchro 10 条 + overlay 10 条）：

| 指标 | 数值 | 说明 |
| :--- | :---: | :--- |
| 配置文件中 `ItemSpec` 总记录数 | **3,783** | 同一物品在多地图/NPC/池中大量重复拷贝 |
| 显式填写 `itemId` 的记录数 | **0** | 全部在 `Compile()` 阶段现场算临时哈希 |
| 独立物品名称 (`name`) | **2,028** | 存在大量同名不同规格/跨系别物品 |
| 独立 `(name, kind)` 组合 | **2,196** | — |
| 独立 `(name, kind, effect, stack, flags, meta)` | **2,524** | 去重后约可消除 **1,259 条**纯冗余记录 |
| 带非空 `meta` 的记录数 | **86** | 承载天气 ID、雷达模式、技能 ID、水果标签等 |
| 全部武器记录 (`W*`) | **1,497** | **1,005** 个独立武器名，**1,158** 种规格，跨 **33** 种 `kind` |

---

## 三、完美迁移的 7 大阻碍与破局方案

### 阻碍 1：同名同 `kind` 下的多档位 / 多词条严重碰撞（236 组冲突）
- **现状问题**：
  - `server/internal/config/item_registry.go` (`slugItemID`) 仅对 `kind + ':' + name` 做 FNV-32a 哈希生成 `DefaultItemID`，完全忽略 `effect`、`stack`、`flags`、`meta`。
  - 实测存在 **236 组 `(name, kind)` 在不同出处属性不一致**；即便排除掉仅发放数量 `stack` 不同的耗材（如 `手枪子弹|GB` 有 `stk=12/10/6`、`机枪子弹|GBr` 有 `stk=20/40`、`水|HS` 有多个堆叠数），仍有 **194 组核心属性/词条碰撞**：
    - 功能耗材多档位：`磨刀石|Y` 共有 **15 种规格**（`eff=2..777`）；`针线包|Y` 有 9 种；`钉|Y` 有 7 种；`生命探测器|ER` 有 4 种（`eff=1/3/5/7`）；`★阔剑地雷★|TN` 有 3 种（`eff=450/500/800`）。
    - 武器/防具同名变体：`镰刀|WK` 有 6 套 `eff/stk`；`棍棒|WP` 有 7 套 `eff/stk`；`『扭曲力场』|DB` 同时存在 `[I,U]`、`[E,q]`、`[D,W]` 三种截然不同的元素护甲版本；`◆焰火|A` 有带 `[x]` 与不带 `[x]` 两版。
- **破局方案**：
  - 图鉴表的主键 `templateId` **绝不能按 `(name, kind)` 合并**。
  - **两类合并边界**：
    1. `effect` / `flags` / `meta` 任一不同 → **拆分为独立图鉴变体**（如 `y_whetstone_10` vs `y_whetstone_20`、`db_distortion_iu` vs `db_distortion_eq`）；
    2. 仅初始发放数量 `stack` 不同的耗材/弹药/食物（如不同地图刷新 6 发或 12 发 `手枪子弹`）→ 图鉴保留唯一标准原型，地图/NPC/奖池引用层支持可选字段 **`"stack": N`（引用期覆写）**，避免图鉴产生无意义碎片 ID。

---

### 阻碍 2：104 个物品名跨多个 `kind`，而合成/套装/变换全按纯名字字符串关联
- **现状问题**：
  - 实测 **104 个中文名称横跨 2~20 种 `kind`**：如 `脸` 跨越 **20 个 `kind`**（`WP/WK/WG/WC/WD/WF/DB/DH/DA/DF/A/HH/HS/HB/PH/PS/PB/X/Y/Z`）、`寂寞` 跨越 **12 个 `kind`**、`[数据删除]` 跨越 **9 个 `kind`**、`红色的丝带` 跨越 **5 个 `kind`**、`水/苹果/香蕉/疗伤药` 同时存在 `H*` 与投毒态 `P*`。
  - 与此同时，三大关联系统的配置全部按**纯名称字符串**索引：
    1. **合成表 (`recipes.json`)**：`stuff` 为纯字符串数组；前后端（`actions.go:240` 与 `RightMenu.vue:1036`）均按 `it.Name == reqName` 判定；
    2. **套装表 (`setitems.json`)**：`setItems` 按“部位槽 -> 物品名 -> 套装 Key”索引（如 `wep["寂寞"] = "jm"`、`arb["节操"] = "jc"`；注：套装逻辑目前在 `engine` 尚未实现）；
    3. **多重形态 (`special_craft.json` `wepchange`)**：`actions.go:779` 直接按 `cand.From == wep.Name` 查找下一形态。
- **破局方案**：
  - 保留每个原型的显示名 `name`，引入**双向检索规则**：
    - **图鉴显式唯一引用**（如 `wepchange` 形态链、`synchro` 专属调整者、NPC 固定掉落）→ 迁移为精确 `templateId` 引用（并在编译期建立双向链表检验）；
    - **多型同名通用材料 / 套装**（如“任意形态的 `脸`”“任一 `寂寞` 武器”）→ 在合成材料字段同时支持 **按 `templateId` 精确匹配** 与 **按 `name` / `ingredientGroup` 同名族匹配**，避免强转成唯一 ID 反而把原本可通用的同名材料锁死。

---

### 阻碍 3：44 个合成素材缺失静态原型 + 个别引用脏数据
- **现状问题**：
  - 对 `recipes.json`（351 条配方）全部 **491 个独特材料名** 校验后发现，有 **44 个材料名在全库静态 `ItemSpec`（地图/NPC/商店/奖池/合成产物）中完全无定义**：
    1. **运行期动态产出但未入静态库**：如 **`悲叹之种`**（仅在 `items_special.go:523` 宝石强化碎裂时构造 `{Name:"悲叹之种", Kind:"X"}`，多条合成高阶武器如 `『Last Remote』`、`★悔悟之棍棒★` 依赖它）；
    2. **遗漏定义或未实装特殊道具**：如 `红杀铁剑`、`银色盒子`、`■秋刀鱼罐头■`、`《计算机硬件概论》`、`键 希望弹模样的杏仁豆腐` 等；
    3. **占位条件文本/废案条目**：如 `破则战术「我头四」` 配方中的 `"神秘条件"`、`【我太帅啦！】`、`乌黑的脸`、`○白泽甲虫○` 等。
  - 另外 `special_craft.json` 中 `wepchange` 原版继承了 2 项游戏王数据历史遗留：
    1. `"「电子龙」 ★5" -> "游戏王五星素材 " (WK05, Jj)` 与返程 `"游戏王五星素材 " -> "「电子龙」 ★5" (X, j)`，原版游戏设计上 **所有 YGO 怪兽转为 `游戏王X星素材` 均为单向不可逆切换（`→`）**（上述 `X` 形态实为失效合成专用壳，并不能切回武器本身），且尾部多余空格会导致生成重复的 `游戏王五星素材` 与虚空 `X` 卡片；
    2. `"「僵尸之主」 ★4" -> "游戏王四星素材"` 在原版 `wepchange` 重复出现了 2 条，`超念力枪手 ★9` 在 `synitem` 未配置 `'j'` 词条却存在于 `wepchange`。
  - 同时，原版 PHP (`itemmix.func.php`: `itemmix_sync_check` / `itemmix_overlay_check` / `itemmix_option_show`) 的 **同调（Synchro）与超量（Overlay）会按星数/素材匹配多种产物并弹窗由玩家自选**（如 8 星同调有 3 种、`救世龙 ★1+星尘龙 ★8` 有 3 种、4 阶×2 超量有 4 种）。
- **破局方案**：
  - 在构建 `items_catalog.json` 时进行一次全量外键完整性扫描：
    - 将动态衍生道具（`悲叹之种`、`★残骸★`、`空手`、`xx皮` 等）正式纳入图鉴表（可标注 `"obtainable": "dynamic_only"` 供校验豁免地图产出警告）；
    - 清洗 `"游戏王五星素材 "` 尾空格，使 `「电子龙」 ★5` 与 `「吸血鬼领主」 ★5` 统一单向不可逆转为唯一 `WK05 (J)` 原型（移除失效 `X` 废壳及重复 `「僵尸之主」 ★4` 条目），并通过 `WepChangeRecipe.Reversible` 显式区分“可循环形态切换（27 条 / 9 系）”与“单向素材化（23 条 YGO）”；
    - 在 Go 引擎与前端同步补齐原版 `EvaluateMix` / `CraftMix` 同调与超量多结果自选合成流程（含 `ProcessMixName` 前后缀剥离与 `itemreduce` 消耗语义）。

---

### 阻碍 4：运行期直接“就地突变 (In-Place Mutation)”原始字段
- **现状问题**：
  游戏核心玩法广泛存在**改写背包/装备原物属性**的机制：
  1. `useRenameEquipLocked`（`残响兵器`）：直接改写 `targetPtr.Name`；
  2. `useAnyaRewardLocked`（`安雅`）：直接追加 `"-改"` 并把 `wep.Kind` 前缀替换为玩家最高熟练度系别（如 `WG -> WK`）；
  3. `useGemEnhanceLocked`（宝石强化）：给名字加 `[+1]`..`[+N]`，超过 30 字直接整把改名为 `★破灭的中二之魂★` 并成倍放大 `Effect`；
  4. `usePoisonLocked`（下毒）：直接把 `H*` 的 `Kind` 改为 `P*` 并写 `Meta = "poisoner:..."`；
  5. `useFruitKnifeLocked`（`水果刀`）：直接把带有 `meta=🍎` 语义的食物变成 `★残骸★` 或 `xxx皮` (`Kind: "TN"`)；
  6. `磨刀石/钉/防具修补/消音器/枪械耗弹与换弹`：高频改写 `Effect`、`Stack`、`Flags`。
  同时，`types.go:22` 的 `Compile()` 只在 `ItemID == ""` 时计算 ID，且一旦被改名，`SwapWeaponMode`（多重切换）、图鉴追踪、未来武器子分类绑定都会**直接失效**。
- **破局方案**：
  - 彻底区分 **不可变的起源标识** 与 **可变的实例状态**：
    - `TemplateID`（只读出身 ID，如 `wep_dual_blade_a`）：改名、加 `[+4]`、加 `-改` 时**保持不变**（仅当“安雅实质转系”或“水果刀将其物理变为完全另一件物品 `xxx皮`”等根本换物时，才显式更新 `WeaponClass`/切换为新 `TemplateID`）；
    - 运行时物品结构中增设结构化字段（如 `EnhanceLevel`、`CraftedSuffix` / `CustomName`、`PoisonerID`、`Silenced` 等）逐步替代正则解析 `[+N]` 和字符串拼接，确保任何改名都不破坏 `SwapWeaponMode` 和合成/图鉴归属。

---

### 阻碍 5：Go 引擎中的硬编码 `ItemSpec` 字面量、按名称分支与混杂 `meta`
- **现状问题**：
  1. **绕过数据的硬编码 `ItemSpec{...}` 字面量**：
     - `actions.go:169` / `combat.go:1150,1509,1709` / `items_special.go:517` 硬编码 `{Name:"空手", Kind:"WN"}`；
     - `spawns.go:73-116` 开局装备与补给包硬编码 `男生/女生校服`、`练习用木刀`、`杂炊`、`面包`、`矿泉水`、`武器/防具/道具补给包`；
     - `sim.go:456-531,1038,1065,1141` 测试宝箱保底、默认子弹、训练点道具均直接字面量构造。
  2. **按名称/子串触发特殊业务逻辑**：
     - `item_registry.go`：`exactSpecialNameMap` 按中文全名映射 50+ 特效道具，另有 `HasPrefix(name, "提示纸条")`、`Contains(name, "磨刀石") / ("钉") / ("绷带")`；
     - `items_special.go:707` 按 `Contains(radar.Name, "广域")` 判全图扫描；`453` 按 `Contains(Name, "宝石』")` 防嵌套强化；
     - `actions.go:849-873` 按歌词卡名称 `Contains` 匹配 `Alicemagic / Crow Song / 恋歌`；
     - `spawns.go:313,343` 按 `Name == "煤气罐"` 判断。
  3. **`meta` 字段语义过载（86 条记录使用）**：
     - 同一 `meta` 字符串在静态配置中既表示天气编号（`EW` 的 `meta="10".."99"`）、广域雷达（`ER` 的 `meta="2"`）、学习技能（`VS` 的 `meta="tl_cstick"`）、可削水果（`meta="🍎"`）、预设毒物值（`PB/PB2` 的 `meta="18,19,267,268"`），运行期又复用为下毒者信息 `"poisoner:<id>:<name>"`。
- **破局方案**：
  - 建立中央图鉴服务工厂方法（如 `gd.NewItemInstance(templateID)`），替换引擎中所有手工拼装的 `ItemSpec{...}` 字面量（确保全系统不存在“未注册图鉴的外来物品”）；
  - 将 `exactSpecialNameMap` 和名称子串判定收口至图鉴原型字段（`behaviorId` + 结构化参数 `params`，例如 `weatherId`、`scanWide`、`learnSkillId`、`songEffectId`、`isFruit`），逐步剥离运行期对中文名字的依赖。

---

### 阻碍 6：数据生成链路（`migrate-data`）与单一真相源冲突
- **现状问题**：
  - `server/cmd/migrate-data/main.go` 原本负责从 `../backend/gamedata/config` 单向导出 `server/data/*.json`，但后续如 `server/data/weapon_actions.json` 等文件已在 `server/data/` 下直接演进修改。
- **破局方案**：
  - 明确将 **`server/data/items_catalog.json` 确立为 2D 端唯一物品真相源 (Single Source of Truth)**；
  - 将 `migrate-data` 改造为一次性的“图鉴抽取与去重归档工具”（或增加校验子命令），迁移验收完成后锁定/停止覆盖 `server/data/`，防止旧 PHP 数据误覆盖已 ID 化的配置与后续武器分类标定。

---

### 阻碍 7：客户端 & API 响应结构对全量字段的强依赖
- **现状问题**：
  - `lobby/handler.go` 直接把 `s.GameData.Recipes` 和 `s.GameData.Shops` 原样 JSON 序列化给 `/api/config/recipes` 与 `/api/config/shops`；
  - `client/src/components/RightMenu.vue`、`GameArena.vue`、`dragDrop.ts` 等 6 个前端文件共 120 余处直接读取物品展开后的 `name / kind / effect / stack / flags`。
- **破局方案**：
  - 采用 **“磁盘存储归一化引用，内存/API/WS 运行时自动展开”** 策略：
    - **磁盘 JSON**：`maps` / `npcs` / `shops` / `loot_pools` / `recipes` / `special_craft` 只写 `templateId`（+ 可选局部覆写）；
    - **服务端 `config.LoadAll()`**：启动时读入 `items_catalog.json` 并一键编译展开到内存索引，同时校验 100% 数值等价；
    - **HTTP/WS 协议**：继续向前端输出兼容的展开字段（`name/kind/effect/stack/flags`）并携带真实权威的 `itemId / templateId`，前端无需在首轮改写本地大图鉴缓存即可无缝衔接，随后再平滑切换合成匹配逻辑。

---

## 四、目标架构蓝图（Phase A 完成后形态）

```text
server/data/items_catalog.json   <-- 唯一物品原型真相源 (~2,300 个唯一原型)
  ├── templateId   (稳定语义ID，如 "wep_wk_katana_01", "util_whetstone_10")
  ├── name / kind / effect / stack / flags / behaviorId
  ├── params       (结构化拆解原 meta：weatherId, learnSkillId, songId, scanWide, fruit 等)
  ├── tags         (如 ["ingredient:脸", "set:jm"] 供同名族/套装匹配)
  └── [Phase 5 预留] weaponClass (武器子分类 ID)

引用方磁盘 JSON (maps / npcs / shops / loot_pools / recipes / special_craft / setitems)
  └── 仅引用 templateId (+ 可选 override: stack / effect / flags)
          │
          ▼ LoadAll() 启动校验 & 展开 + 静态单元测试保证与迁移前数值 100% 一致
          │
运行时实例 (ItemInstance / 编译后 ItemSpec)
  ├── TemplateID   (不可变：改名/强化/+改不丢失出身，支撑多重切换/图鉴/后续武器攻击类)
  ├── BehaviorID   (功能驱动标识)
  └── 可变状态     (Name / Kind / Effect / Stack / Flags / Meta / EnhanceLv)
```

---

## 五、全局牵扯范围清单（代码、脚本、测试与构建边界）

在正式修改前，明确所有会被“中央图鉴化”波及（以及明确**不波及**）的文件与脚本，避免遗漏角落或误改无关链路：

### 1. 构建、部署与脚本边界（先厘清“谁受影响，谁不受”）
- **`server/cmd/migrate-data/main.go`（高危源头脚本）**：
  - 内部含 `migrateMaps` / `migrateNPCs` / `migrateRecipes` / `migrateShops` / `migrateLootPools` / `migrateSpecialCraft` / `migrateSetItems` / `writeWeaponActions` / `writeItemsBehavior` 等生成逻辑，当前会读取 `../backend/gamedata/config` 并直接**覆写 `server/data/*.json`**。
  - **风险**：图鉴化完成后若误运行 `migrate-data`，会整盘冲掉 `items_catalog.json`、引用关系以及手改过的 `weapon_actions.json`（Phase 1 需将其改造成一次性抽取/校验工具，Phase 2.5 后禁止覆盖正式数据）。
- **旧栈与 CI 部署隔离（不受本次改动影响）**：
  - 根目录 `Dockerfile`、`docker-compose.yml`、`.github/workflows/deploy.yaml`、`backend/`、`frontend/`、`contracts/src/index.ts` 目前服务的是 PHP 旧版 + `frontend/` SPA，**不参与 Go 2D (`server/`) 与 `client/` 的编译运行**。2D 端入口为 `server/cmd/server/main.go` 与 `client/package.json`。
- **数据库存储层（零存量包袱）**：
  - `server/internal/store/schema.sql` 与 `repository.go` 当前仅持久化 `users` / `matches` / `match_participants`（战绩汇总），**不存储场内角色背包/装备的 JSON 快照**。因此图鉴化**无需编写 SQL 数据迁移脚本**，只需重启对局房间即生效。

### 2. Go 服务端核心受影响模块

| 模块 | 文件路径 | 具体牵扯位置与改造点 |
| :--- | :--- | :--- |
| **配置模型与加载** | `server/internal/config/types.go`<br>`server/internal/config/loader.go`<br>`server/internal/config/item_registry.go`<br>`server/internal/config/flags.go` | `LoadAll()` 是全仓库**唯一读取 `server/data/*.json` 的入口**（其余包无直读）。`ItemSpec` 被嵌套在地图、NPC、商店、奖池、合成、同调/超量共计 9 处结构中；`item_registry.go` 中的 `exactSpecialNameMap`、`slugItemID`、`ResolveItemBehavior` 需平滑转为图鉴原型查表。 |
| **出生与掉落生成** | `server/internal/engine/spawns.go`<br>`server/internal/engine/sim.go` | `RollEntryStarterLoadout` (`spawns.go:57-134`) 硬编码校服/木刀/食物/补给包；`addStackedChestItem` (`spawns.go:258-275`) 按 `Name/Kind/Effect/Flags` 合并箱子物品；`spawnStageLootAndTrapsLocked` (`spawns.go:313,343`) 按 `"煤气罐"` 名字特判；`sim.go:456-531,694-708,1038,1065,1141` 存在保底/训练/Bot 初始字面量构造。 |
| **NPC 生成与克隆** | `server/internal/engine/npcs.go` | `cloneValidItem` (`npcs.go:101-118`) 执行深拷贝；`pickNpcWeapon` (`npcs.go:131`) 硬编码 `"制式长刀"` 兜底；NPC 升级/进化重装装备需保持新 `TemplateID`。 |
| **合成、商店与切换** | `server/internal/engine/actions.go` | `CraftRecipe` (`actions.go:221-270`) 按 `it.Name == reqName` 匹配材料；`SwapWeaponMode` (`actions.go:750-812`) 按 `cand.From == wep.Name` 查找形态切换；`Sing` (`actions.go:849-873`) 按歌名子串匹配歌词效果。 |
| **特殊道具与实例突变** | `server/internal/engine/items_special.go` | `drawFromPoolLocked` (`L70`) 使用结构体值拷贝；`useWhetstoneLocked` (`L323,326`) / `useSilencerLocked` (`L416`) 直接 `append(wep.Flags, ...)`；宝石强化/安雅/改名卡/下毒/水果刀直接修改 `Name/Kind/Effect/Meta/Flags`；`useRadarLocked` (`L707`) 靠 `"广域"` 名字判定。 |
| **战斗、弹药与协议视图** | `server/internal/engine/combat.go`<br>`server/internal/engine/sim.go`<br>`server/internal/protocol/messages.go`<br>`server/internal/lobby/handler.go` | `combat.go:1150,1509,1709` 硬编码 `"空手"`；`sim.go:4015-4086` 构建快照 `EquipSlotView`/`BagItemView`/`GroundItemView` 透传 `ItemID`/`BehaviorID`；`lobby/handler.go:190,194` 直接输出 `/api/config/recipes` 与 `/api/config/shops`，`/api/rooms/*/entry-prepare` 输出 `EntryRollTicket`。 |

### 3. 前端 (`client/src/`) 受影响位置
- **`client/src/components/RightMenu.vue`**（最高频，48 处字段读取）：尤其 **`L1033-1063` (`categorizedRecipes`)** 在客户端独立用背包 `it.name` 匹配 `rec.stuff` 计算可合成/潜在配方列表，必须与服务端 `CraftRecipe` 口径保持完全一致；另包含商店列表、宝箱/地面列表、多重切换按钮判定。
- **`client/src/components/GameArena.vue`**（46 处字段读取）：装备栏/背包渲染、拖放规则、目标道具过滤（`food` / `gem_equip` / `rename_item`）、歌词卡判断。
- **`client/src/views/EntryView.vue`**：展示 `/api/rooms/*/entry-prepare` 返回的初始武器、校服和背包道具。
- **`client/src/game/{types.ts, itemMeta.ts, dragDrop.ts, renderer.ts}`** & **`client/src/views/HelpView.vue`**：`types.ts` 对接快照与配置 DTO；`HelpView.vue:118,215` 后续接 `/api/config/recipes` 与商店/图鉴浏览页时可直接消费新图鉴或展开后的标准 API。

### 4. Go 单元测试影响面（9 个测试文件）
按涉及物品/数据引用的密度排序：
- `combat_test.go`（131 处）、`round1_internal_test.go`（95 处）、`sim_test.go`（77 处）、`round1_features_test.go`（37 处，含直接测 `ResolveItemBehavior` 与 `slugItemID` 的 `TestSpecialItemsAndBehaviorIDsRegistry`）、`round1_entry_test.go`（26 处）、`loader_test.go`（18 处，强断言 36 地图 / 126 NPC / 351 配方 / `Stack == -1`）、`lobby_test.go`（18 处）、`skills_tree_test.go`（16 处）、`torus_test.go`（4 处）。
- **测试夹具兼容策略**：单测中大量存在直接内联 `&config.ItemSpec{Name: "名刀", Kind: "WK", ...}` 的孤立构造。重构后**不应强迫所有纯数学单测去查真实图鉴表才能运行**，而应区分：
  - 正式业务路径（开局、刷图、合成、掉落）：一律走图鉴工厂 `NewItem(templateID)` 并在 `LoadAll()` 做严格外键校验；
  - 单元测试夹具：允许保留独立的测试内联构造并通过 `Compile()` 自动填充兜底行为与默认规则。

---

## 六、后续开发与长期维护评估

1. **图鉴文件组织：单一 `items_catalog.json` vs 按域拆分**
   - 2,300~2,500 个原型放在一个 JSON 文件中约 15,000~18,000 行，单人维护尚可，但多人协作调数值或对比 Git Diff 较痛苦，且单行逗号误删会阻塞整个服务启动。
   - **推荐折中**：逻辑上仍是一张统一的 **`ItemCatalog`（共享唯一 `templateId` 命名空间，启动时全量加载入同一个 `TemplatesByID` Map 校验查重）**；物理磁盘可以视可读性放在 `server/data/items/` 分域文件（如 `weapons.json`、`armor.json`、`consumables.json`、`materials.json`、`special.json`），也可以在 Phase 1 先导出为分好类的文件结构，兼顾“单一真相源索引”与“日常平衡调整可读性”。
2. **`templateId` 生命周期契约（向后兼容铁律）**
   - 一旦进入正式数据，`templateId` **只增不改、废弃也不复用旧 ID**。需要调平衡时仅改数值字段；需要下线某个旧配置时标注 `"deprecated": true`（仅从掉落/商店移除但图鉴保留），避免配方、多重链路、测试或脚本报错崩溃。
3. **强制深拷贝规范（防范 Go Slice 隐性共享污染）**
   - 目前只有 `npcs.go:114` 的 `cloneValidItem` 显式深拷贝了 `Flags []string`，而 `items_special.go:70` (`cp := cand`)、`spawns.go:82` (`weapon = cand`)、`spawns.go:311` (`itCopy := sp.Item`)、`actions.go:803` (`*wep = res`) 都是浅拷贝。
   - 未来所有实例必须经 **`Template.NewInstance()` 或 `ItemSpec.Clone()`** 产出（显式拷贝 `Flags` 等引用字段），禁止任何业务代码直接 `&catalogEntry` 或浅拷贝后做 `append(Flags, ...)`。
4. **“图鉴先行，热调优不进代码”开发工作流**
   - 以后新增任何道具/武器/任务物，标准开发顺序固定为：`补录图鉴原型 (templateId + behaviorId + params)` → `配置引用 (地图/NPC/商店/配方)` → `只在需要全新机制时修改引擎`。严禁再到 `sim.go`/`spawns.go` 里写 `ItemSpec{Name: "..."}`。

---

## 七、Bug 排查与 Traceback 速查手册

> 当后续开发或联调中出现异常时，优先对照下表定位疑似破坏点与排查路径：

| 异常现象（Symptom） | 高概率根因（Root Cause） | Traceback 首选检查点（文件与位置） |
| :--- | :--- | :--- |
| **一人给武器装消音器/磨黑刀/修改词条，全服同款武器/宝箱/NPC 装备跟着变** | 浅拷贝共享了底层 `Flags []string` 切片数组，直接 `append` 篡改了全局 `GameData` 图鉴缓存 | 检查是否绕过 `Clone()`：`items_special.go:70,323,326,416`、`spawns.go:82,311`、`actions.go:803`、`npcs.go:114` |
| **武器改名（残响）、`-改`（安雅）或强化 `[+N]` 后，多重形态切换失效或提示“无法继续变换形态”** | 某处逻辑仍按 `wep.Name` 做精确比对，或强化/改名后覆盖/丢失了原始 `TemplateID` | `actions.go:779` (`SwapWeaponMode`)、`items_special.go:501,607,669`、`config/types.go:19-24` (`Compile()`) |
| **同名多档位道具（如不同 `effect` 的磨刀石/探测器/扭曲力场）显示错乱或被错误合并** | 哈希/主键仍按 `(name, kind)` 碰撞合并，或引用处遗漏局部 `override` 字段 | `config/item_registry.go:114-120` (`slugItemID`)、`config/loader.go` 引用展开器、`spawns.go:265` (`addStackedChestItem`) |
| **前端“自动合成”显示可合成（绿字），点击后服务端报错“缺少材料”（或相反）** | 前端与服务端原料匹配口径漂移（前端仅认 `it.name`，服务端改认 `templateId`/族标签或改名后名称不匹配） | `client/src/components/RightMenu.vue:1033-1063` vs `server/internal/engine/actions.go:221-250` |
| **在图鉴修改了武器/防具/食物数值，但进游戏拿到的仍是旧数值** | 1) 某个出生/兜底/Bot 路径仍使用代码内硬编码 `ItemSpec{...}` 字面量；<br>2) 误运行了旧导出工具覆盖了 JSON | `spawns.go:73-116`、`sim.go:456-531,694-708,1038,1065`、`npcs.go:131`、`combat.go:1150,1509,1709`、`cmd/migrate-data/main.go` |
| **某个特殊道具（天气卡/广域雷达/歌词卡/煤气罐/水果）突然不触发特效** | `BehaviorID` 或 `params` 未从图鉴正确透传到实例，或残留逻辑仍在做旧中文 `Name` / 旧 `Meta` 字符串判断 | `config/item_registry.go:exactSpecialNameMap`、`actions.go:849-873`、`items_special.go:453,707,937`、`spawns.go:313,343` |
| **启动时报图鉴外键缺失 / 44 种素材报错 / `loader_test` 数量断言失败** | 引用 JSON 中存在旧测试遗留占位符、尾空格，或迁移脚本与单测预期数量（351配方等）未同步 | `recipes.json` / `special_craft.json` 脏引用校验日志、`config/loader_test.go`、`cmd/migrate-data/main.go` |
| **改完代码跑 `go test` 报“空 ItemID / BehaviorID”或大量战斗测试用例断言失败** | 孤立单测构造了裸 `ItemSpec{}` 未调 `Compile()`，或强校验误拦了未走图鉴的测试夹具 | `round1_features_test.go:150-185`、`combat_test.go`、`round1_internal_test.go`、`sim_test.go` |

---

## 八、开发者维护方案与管理员专属入口设计

为降低中央图鉴化后的日常配置成本、在线调优验证门槛与线上故障排障耗时，规划一套与玩家权限完全隔离的**开发者 + 管理员（`user.Role == "admin"`）维护入口体系**，全部复用现有 `lobby/admin.go` (`requireAdmin`) 与 `AdminConsole.vue` 架构：

### 1. 管理员 Web 控制台专属入口 (`AdminConsole.vue` + `/api/admin/catalog/*`)
所有接口强制通过 `s.requireAdmin(w, r)` 校验（仅 `role === 'admin'` 可调用）：
- **图鉴检索与引用反查面板 (`GET /api/admin/catalog/items`)**：
  - 支持按 `templateId`、`name`、`kind`、`behaviorId`、`tag`、`deprecated` 检索全量原型；
  - 展示该道具的**全链路反向索引（Where Used）**：出现在哪些地图 `map_XX`、NPC 装备/掉落、商店、奖池、合成配方/产出、多重变换链中，一眼看清“删改一个道具会影响多少地方”。
- **图鉴健康诊断与一致性巡检 (`GET /api/admin/catalog/health`)**：
  - 实时暴露引用完整性检查结果（缺失外键、废弃 `deprecated` 仍被掉落池引用、未拆解完全的散装 `meta` 告警、硬编码回退命中次数等），替代人工翻日志。
- **在线校验与安全热重载 (`POST /api/admin/catalog/validate` & `reload`)**：
  - 修改完 `server/data/` 下图鉴或配置 JSON 后，先在控制台触发 `validate` 做不重启 Dry-Run 全量校验（含外键与语法检查）；
  - 校验全绿后可触发热加载到 `GameData` 新版本槽位（新开房间/重置房间立即生效，正在进行的旧对局保留原只读快照不中途破坏）。
- **沙盒/调试直发物品入口 (`POST /api/admin/rooms/{id}/grant-item`)**：
  - 仅在 `demo` 房间（或管理员显式调试授权）开放：输入 `templateId`（支持临时填 `effect` / `stack` / `flags` 覆写），直接发放至指定在线玩家背包槽位或掉落在角色脚边，快速实测宝石 `[+4]`、安雅改造、多重切换、毒药及全套合成链。

### 2. 局内开发者调试命令与实例检视 (`ws.go` + 权限双校验)
- 在 `ws.go` 中扩展调试消息（强制校验 `room.Mode == "demo"` 且建议附带 `admin` 身份校验）：
  - `admin_spawn_item`：输入 `templateId` 快捷刷物到包/地面；
  - `admin_inspect_item`：选中装备/背包槽位或地面道具，在战斗/系统日志直接输出底层 **`ItemInstance` 完整诊断快照**（原始不可变 `TemplateID` vs 运行期变异后的 `Name/Kind/Effect/Stack/Flags/Params`），配合第七节 Traceback 表实现真机秒级定界。

### 3. 开发者 CLI 静态守门工具 (`server/cmd/catalog-ctl` 或 `go test` 集成)
- `catalog-ctl validate`（纳入 `go test` 常驻测试）：
  1. 图鉴主键唯一性校验、必需字段校验、`Flags` 合法性校验；
  2. 全引用域（地图/NPC/商店/奖池/合成/多重/套装）`templateId` 外键 100% 闭合校验；
  3. 对已标记为 `deprecated` 但仍在有效掉落池/商店出售的条目报错阻止合入。
- `catalog-ctl check-usage` / `catalog-ctl scaffold`：
  - 快速生成规范命名的新道具 JSON 骨架，并扫描引擎源码是否违规新增裸 `ItemSpec{...}` 字面量或按中文 `Name` 字符串硬编码判断。

---

## 九、分阶段进度追踪表 (Progress Checklist)

> 约定：每完成一个小阶段并通过测试后，即时更新本表状态 `[ ]` -> `[x]` 并附带验证记录。

### Phase 0：图鉴 Schema、克隆语义与 ID 命名规范定案
- [x] **0.1** 确定图鉴结构（按域拆分 `server/data/items/{weapons,armor,accessories,consumables,ammo_traps,special_materials}.json`，启动统一加载进 `TemplatesByID`）与 `ItemTemplate` 字段规范（`templateId`、结构化 `params`、`tags`、预留 `weaponClass`）。
- [x] **0.2** 确定引用侧 Schema：通过 `ItemSpec.UnmarshalJSON` 指针字段追踪覆写位，兼容 `{ "templateId": "..." }` 与 `{ "templateId": "...", "stack": N }`（精确区分 `0` / `-1` 与缺省）。
- [x] **0.3** 确定运行期 `ItemSpec` 边界：保留只读 `TemplateID`、`OriginName`、`EnhanceLv`，全链路提供 `ItemSpec.Clone()` / `ItemTemplate.NewInstance()` 深拷贝孤立 `Flags` slice。
- [x] **0.4** 解决 44 个配方缺失原料与 YGO 转换脏数据：`悲叹之种` 与 `乌黑的脸` 已正式入库（其余 42 项未定义旧时代素材留存 `Health.UnresolvedIngredients` 审计清单）；`「电子龙」 ★5 -> 游戏王五星素材` 统一修正为单向不可逆转 `WK05 (J)` 原型（清除失效 `X` 幻影卡片与重复 `「僵尸之主」 ★4` 条目）。

### Phase 1：自动化抽取、去重与 100% 等价回归工具
- [x] **1.1** 实现 `server/cmd/catalog-ctl/main.go`（`extract`）：扫描 `3,783` 条静态记录 + `15` 条引擎合成/开局原型，按碰撞规则抽取并经 YGO 去冗清洗后收口为 **2,476** 个唯一样板原型。
- [x] **1.2** 输出详细冲突与归并统计（61 组堆叠覆写、197 组同名同系多档位、105 组同名跨系、3 处仅 `flags` 排列差异条目归一化）并完成全量外键审查。
- [x] **1.3** 实现 `catalog-ctl verify-parity`：对照迁移前全量备份与图鉴重构后配置执行逐条字段比对，验证结果 **0 diffs**。

### Phase 2：配置加载器改造与各数据域引用迁移
- [x] **2.1** 升级 `server/internal/config` (`catalog.go`, `types.go`, `loader.go`, `item_registry.go`)：优先加载 `data/items/*.json`，建立 `TemplatesByID` / `TemplatesByName` / `TemplatesByKey` 索引与严格校验 `ValidateCatalogStrict()`。
- [x] **2.2** 迁移 `shops.json`、`loot_pools.json`、`special_craft.json` (`wepchange`/`synchro`/`overlay`) 为 `templateId` 引用（清洗为 `50` 条 `wepchange` = `27` 条可逆循环 + `23` 条单向 YGO 素材化，并在加载期自动标定 `Reversible`）。
- [x] **2.3** 迁移 `npcs.json` 与 `maps/map_*.json` (36 张地图) 为 `templateId` 引用。
- [x] **2.4** 迁移 `recipes.json` (351 条产物改引用，原料保留同名族匹配) 与 `setitems.json` (`WhereUsed` 兼容索引)。
- [x] **2.5** 加锁 `server/cmd/migrate-data/main.go`：发现 `data/items` 时默认拒绝覆写，须显式传 `-force-overwrite-catalog` 才允许强覆盖。

### Phase 3：引擎运行时解耦、深拷贝加固与硬编码清理
- [x] **3.1** 用 `gd.NewItemBySpec` / `gd.NewUnarmedWeapon` / `gd.NewGriefSeed` 与 `Clone()` 替换 `sim.go`、`spawns.go`、`actions.go`、`combat.go`、`npcs.go`、`items_special.go` 中运行时实例化与浅拷贝点。
- [x] **3.2** 修复运行期变更追踪：`SwapWeaponMode` 优先按不可变 `TemplateID` 匹配切换（并区分循环切换与单向素材化）；`残响兵器`/`安雅`/`宝石强化` 改名后完整保留 `TemplateID` 与 `OriginName`。
- [x] **3.3** 清理运行期业务名判定并补齐 YGO 特召引擎：`useWeatherControllerLocked` 读 `Params.WeatherID`、`Sing` 读 `Params.SongKey`、`useRadarLocked` 读 `Params.ScanWide`、`useFruitKnifeLocked` 检测 `IsFruitItem()`；在 `config/crafting.go` 与 `actions.go` 实现原版 **同调 (`Synchro`) / 超量 (`Overlay`) 多结果匹配 (`EvaluateMix` / `CraftMix`)**、`ProcessMixName` 前后缀剥离及 `itemreduce` 消耗规则。
- [x] **3.4** 补充 `round1_internal_test.go` (`TestCatalogProvenanceCloneIsolationAndMutations`、`TestYGOSynchroOverlayMultiResultAndNameProc`) 与 `loader_test.go` 严格图鉴及多结果特召单测。

### Phase 4：API / 前端契约对齐与图鉴化核心验收
- [x] **4.1** `protocol/messages.go` (`EquipSlotView`/`BagItemView`/`GroundItemView`) 与 `sim.go` 透传 `TemplateID`、`ItemID`、`OriginName`、`EnhanceLv`；新增 `/api/config/special-craft` 接口与 `craft_mix` WebSocket 指令。
- [x] **4.2** 对齐 `client/src/game/types.ts`、`client/src/game/crafting.ts`、`RightMenu.vue`（手选自由组合台 + 同调/超量多结果自选召唤 + 单向/可逆切换按钮语义区分）与 `GameArena.vue`（HUD 按钮单向/循环提示 + `gem_equip` 过滤）。
- [x] **4.3** 全量跑通 `go test -count=1 ./...`、`npm --prefix client run build` 与 `:8080` 实机服务校验 (`/healthz` + `/api/config/summary` + `/api/config/special-craft`)。

### Phase 5：开发者维护体系与管理员专属入口
- [x] **5.1** 实现 `WhereUsed` 反向引用索引、`CatalogHealthReport` 健康巡检与 `catalog-ctl validate` / `inspect`（并已挂入 `loader_test.go` 常驻检查）。
- [x] **5.2** 在 `server/internal/lobby/admin.go`（与 `handler.go`/`manager.go`/`room.go`）新增严格受 `requireAdmin` 保护的 `/api/admin/catalog/{items,health,validate,reload}` 与 `/api/admin/rooms/{id}/{actors,grant-item}` 接口（并在 `lobby_test.go` 覆盖 RBAC/校验/重载/沙盒发包测试）。
- [x] **5.3** 在 `client/src/components/AdminConsole.vue` 上线「中央物品图鉴运维工具」面板（健康巡检、Dry-Run 校验、热重载、检索与 `WhereUsed` 反查、沙盒发包），并在 `ws.go` 新增受 `room.Mode == "demo" || wsIsAdmin` 保护的 `admin_spawn_item` / `admin_inspect_item` 调试指令。
- [x] **5.4** 全量回归验证通过，**中央图鉴化与开发者维护体系正式封板**；下一步可进入 Phase 6（武器子分类与攻击模块）。

---

### Phase 6：【后续阶段】武器子分类与模块化攻击系统（前置依赖 Phase 0~5 完成）
> 本阶段在中央图鉴化与维护体系封板后再展开细化，此处仅记录入口挂载点：
- [ ] **6.1** 基于已生成的中央图鉴（1,005 把独立武器 / 33 种 `W*` `kind`），设计 16~22 个强类型武器子分类 `WeaponClass`（`WK`/`WP`/`WG`/`WJ`/`WB`/`WC`/`WD`/`WF` 细化 + 复合系处理）。
- [ ] **6.2** 在 `ItemTemplate` 中为所有武器标定 `weaponClass` 与动作参数覆写，并将 `WeaponActionsCatalog` 从 8 类扩展为子分类档案库。
- [ ] **6.3** 拆分 `sim.go` 巨型 `switch wepKey`，重构为 `TriggerModule` / `DeliveryModule` / `ResourceModule` / `SecondaryAction` 正交组件流水线（同时保留伤害/熟练度按原版 `Kind` 与复合系准确结算）。
- [ ] **6.4** 前端接入子分类准星、攻击判定预览、连段/蓄力条与动画节奏。
