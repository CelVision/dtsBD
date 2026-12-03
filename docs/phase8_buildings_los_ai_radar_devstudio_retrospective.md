# 常磐大逃杀 2D — 第八阶段开发复盘文档

> **阶段主题**：7 生态地图建筑布景、墙体视线与溅射遮挡、建筑装饰素材管线、掉落均衡化、NPC AI 防抽搐、玩家中心化战术雷达与全套开发者工坊  
> **基准分支 / 版本**：`v0.2.0-beta.3`  
> **文档日期**：2026-12-03

---

## 一、阶段目标与核心交付概览

本阶段围绕“**战场空间质感升级 + 战术博弈真实化 + 工具链全闭环**”推进，主要完成了以下六大块能力落地：

1. **7 大视觉生态建筑与可进出室内布景**
   - 在 `server/internal/engine/map_layouts.go` 中通过 `BiomeForMapID` 与 `BuildDefaultMapSpatial` 为全部 35 张地图构建 7 类生态空间预设（`moonless`、`school_urban`、`snow_frost`、`wasteland_grave`、`scifi_facility`、`daisy_forest`、`shrine_eastern`）。
   - 支持带门墙体房间（`addBuildingRoom`）、掩体/立柱/树木/喷泉祭坛与非碰撞地面布景（`road`、`plaza`、`snow_plaza`、`ruin_pad`、`floor_wood`、`floor_tile`、`floor_metal`、`floor_stone`、`floor_shrine`、`water_pond`、`flower_bed`、`torii_gate`、`helipad`、`runic_circle`），同时严格保证全图中心 `[35..55, 35..55]` 玩家出生与传送安全区净空以及 Map 0 测试点位可达。
2. **建筑视野遮挡（服务端权威 LOS + 客户端实时 2D 阴影投射）与墙体溅射遮挡**
   - **服务端权威遮挡 (`server/internal/engine/los.go`, `sim.go`, `actions.go`, `weapon_pipeline.go`)**：
     - 实现环面坐标（90m × 90m Torus）精确射线-AABB 切分检测 `segmentHitsRectTorus`、`segmentBlockedByVisionWall`、`segmentBlockedByBlastWall`（对 `Kind == "wall" || Kind == "pillar"` 生效，低矮 `cover` 与树木维持半高掩体特性不完全阻断视野与爆破）。
     - **视野遮挡**：在 `isHiddenFrom` 与 `BuildSnapshotFor` 中对隔墙的敌方角色、地面掉落物、非己方/非同队陷阱、宝箱、尸体、敌方飞行弹道与未引爆地雷进行视野裁剪；同队队友及声纹（`SoundPings`）/ 雷达标记（`RadarMarkers`）保留穿透提示；`Interact`、`PickupGroundItem`、`StartLootCorpse` 与 `LootChestItem` 禁止隔墙拾取或摸箱。
     - **溅射/斩击/波束遮挡**：地雷引爆波（`executeBlastWaveLocked`）、灵系末端/点爆（`detonateBarragePointLocked`）、重炮与抛投落地爆（`detonateLobImpact`）、激光束命中（`fireBeamStrikeLocked`）、近战挥砍判定（`evalMeleeSweepTickLocked`）与魔击波（`performMagicWave`）均受 `segmentBlockedByBlastWall` 拦截；`stepProjectiles` 在重炮撞墙瞬间将起爆点回退至撞墙前一帧坐标，防止墙后实体被误伤。
   - **客户端 2D 墙体实时阴影投射 (`client/src/game/renderer.ts`)**：
     - 在 `renderFog` 的 `fogCanvas` 中对视野范围内墙体与立柱背面边向玩家中心射线外推阴影四边形，在暗部迷雾之上通过 `wallCapGfx` 保留墙体/立柱顶部轮廓高光，并在瞄具开镜（`scopeR`）时同步检测 `clientSegmentBlockedByWall`，彻底消除隔墙透视感。
3. **13 张建筑墙体、室内地板与场景装饰素材生成与接入**
   - 新建/导入 4 张无缝建筑墙体贴图（`wall_urban.png`、`wall_shrine.png`、`wall_scifi.png`、`wall_ruin.png`）、3 张室内地板贴图（`floor_wood_interior.png`、`floor_tile_interior.png`、`floor_metal_interior.png`）及 6 张 2x 超采样透明 RGBA 装饰道具（`prop_torii_gate.png`、`prop_fountain_plaza.png`、`prop_tree_canopy.png`、`prop_tree_sakura.png`、`prop_tree_snow_pine.png`、`prop_runic_circle.png`）。
   - 在 `client/src/game/assets.ts` 与 `renderer.ts` 接入 `TilingSprite` 墙面/地板平铺与动态池化清理，同时为无月中心法阵增加缓慢自转动画。
4. **掉落物平摊平均化与宝箱分层优化**
   - 在 `server/internal/engine/universe.go` 与 `spawns.go` 引入 `classifyMapSpawnTier`、`isRareChestItem`、跨地图 `map_99` 轮询平摊及 `6×6` / `4×4` 空间网格分散选点，避免地面物资扎堆或偏科。
5. **NPC AI 防抽搐与平滑转向**
   - 在 `server/internal/engine/state.go`、`sim.go` 与 `npcs.go` 中引入有序巡逻路径点、多角度触须避障（`steerAroundObstaclesLocked`）、交战距离迟滞（`CombatMoveMode`）、移动矢量平滑插值（`SmoothMoveX/Y`）及 `AimYaw` 角速度限幅，消除 AI 巡逻抖动、贴墙鬼畜与瞬间甩头。
6. **玩家中心化圆形战术雷达与全套开发者工坊（`/dev` & `/api/dev/*`）**
   - 新增 `client/src/components/TacticalRadar.vue`，取代 [GameArena.vue](file:///c:/inetpub/wwwroot/client/src/components/GameArena.vue) 内旧版静态方块小地图，实现 `30m / 45m` 缩放切换、环面相对位置实时绘点与扫描线。
   - 后端新建 `server/internal/config/writer.go`（原子写盘）与 `server/internal/lobby/dev_api.go`（管理员鉴权 + 失败回滚）；前端新建 `/dev` 路由与 `DevStudioView.vue` 四大编辑器（地图空间可视化编辑、掉落物/宝箱价值重分配、NPC 模板/分图刷新编辑、物品目录模板编辑器）。

---

## 二、主要改动文件清单

| 模块层级 | 文件路径 | 核心职责 |
| :--- | :--- | :--- |
| 配置类型与持久化 | `server/internal/config/types.go`, `writer.go` | `SceneryProp`、`RectObstacle.Style`、`WriteJSONFileAtomic`、`SaveMapDef`、`SaveNpcCatalog`、`SaveItemCatalogDomain` |
| 通信协议与前端类型 | `server/internal/protocol/messages.go`, `client/src/game/types.ts` | `ObstacleView.Kind/Style`、`SceneryView`、`WorldSnapshot.Scenery` 及 `Dev*` 前后端 DTO |
| 地图、掉落、AI 与遮挡引擎 | `server/internal/engine/los.go`, `map_layouts.go`, `spawns.go`, `universe.go`, `npcs.go`, `sim.go`, `actions.go`, `weapon_pipeline.go`, `state.go` | 7 生态空间预设、环面墙体 LOS/溅射遮挡、隔墙交互拦截、分区均衡掉落、AI 避障与平滑插值 |
| 引擎自动化测试 | `server/internal/engine/los_occlusion_test.go`, `map_layout_ai_loot_test.go`, `skills_tree_test.go`, `combat_test.go`, `sim_test.go` | 墙体视野/溅射遮挡测试、35 图净空/均衡度/AI 平滑测试、既有测试边界修正 |
| 开发者服务端接口与测试 | `server/internal/lobby/handler.go`, `dev_api.go`, `dev_api_test.go` | `/api/dev/maps`、`/spawns`、`/rebalance-loot`、`/npcs`、`/items` CRUD 与隔离临时目录回归测试 |
| 战场渲染、雷达与预测 | `client/src/game/assets.ts`, `renderer.ts`, `predictor.ts`, `client/src/components/TacticalRadar.vue`, `GameArena.vue` | 13 张建筑装饰贴图接入、2D 墙体阴影投射、圆形战术雷达、环面障碍预测修正 |
| 开发者工坊前端与路由 | `client/src/views/DevStudioView.vue`, `components/dev/{DevMap,DevLoot,DevNpc,DevItem}Editor.vue`, `AdminConsole.vue`, `AppShell.vue`, `App.vue`, `router.ts`, `api.ts` | 四大可视化配置工坊、热重载对接与管理后台直达入口 |
| 美术素材与清单文档 | `client/public/assets/props/*.png`, `client/public/assets/tiles/*.png`, `docs/dts2d_asset_manifest.md` | 4 墙面 + 3 室内地板 + 6 透明建筑装饰图及对应文档清单更新 |

---

## 三、施工过程问题复盘与经验总结

1. **视觉预设变更对既有自动化测试的正向暴露**：
   - `TestM2NpcStageSpawningAndEvolution` 原本假设玩家与女主之间不存在阻挡视线的实体墙，加入室内墙体与隔墙视野遮挡后，测试脚本在距离小于 `1.8m` 却隔墙时原地停步导致无法击杀演化。将其寻路逻辑升级为“未进入可视状态（`!heroineVisible`）则绕墙沿门口切向穿行”，既验证了隔墙不可见/不可隔墙普攻的真实性，也消除了耦合假设。
   - `TestHitExpThrottleAndClubSkillTrees` 在此前调整中误用 `WeatherID = 0`（晴天实际自带 `+10%` 防御修正）导致 `+40` 数值断言偏差为 `+44`，改为中性天气 `WeatherID = 2`（防御修正 `0`）后断言严格成立；`TestTeleportAntiCampAndPhaseAggroClear` 改用按 `OwnerID` 过滤弹道，避免 Map 0 随机游走 NPC 的流弹引起偶发误报。
2. **重炮撞墙起爆点“穿墙中心偏移”隐患**：
   - 当重炮投射物单帧步长跨越墙体前表面时，碰撞瞬间坐标 `p.X, p.Y` 已落入墙体内部（靠近墙背面）。在 `stepProjectiles` 检测撞墙后先将 `(p.X, p.Y)` 回退至上一帧墙外坐标 `(prevX, prevY)` 再触发 `detonateLobImpact`，配合 `segmentBlockedByBlastWall`，保证弹片伤及墙前近身敌人但绝对无法穿透到墙背安全区。
3. **开发者工坊交互细节快速闭环**：
   - **掉落容器初始分级展示**：历史 `map_*.json` 普遍缺省写 `"ground"`（交由引擎自动按装备价值归类）。在 `DevLootEditor.vue` 中接入与服务端一致的 `computeInGameTier` / `normalizeDisplayTier`，加载和新增条目时直接呈现并保留真实的 `large_chest` / `small_chest` / `ground_forced` / `自然陷阱(TO)`，避免一次保存把默认分级全部写死为字面 `"ground"`。
   - **页面嵌套结构检查**：`App.vue` 已在最外层用 `<AppShell>` 包裹所有非战斗视图，`DevStudioView.vue` 移除冗余内层 `<AppShell>` 后顶部导航栏恢复整洁。
   - **生图配额熔断降级预案**：7 张无缝墙面与室内地板顺利通过 AI 贴图生成；后批 6 张建筑装饰图在触发第三方生图接口 `HTTP 429` 限流后，立即采用 `Pillow` `2x` 超采样矢量/程序化贴图流水线补齐（带自然透明通道、无白边或黑底框），保证前端零资源缺失。

---

## 四、验证记录

- **前端生产构建**：`npm --prefix client run build`（`vue-tsc --noEmit && vite build`）零错误通过。
- **服务端全量测试**：`cd server ; go test -count=1 ./...` 全部测试包通过（`internal/config`、`internal/engine`、`internal/lobby`、`internal/store`）。
- **编码规范与服务状态**：全部源码与文档校验均为 UTF-8 无 BOM；新编译二进制已重启上线监听 `:8080` 并完成接口及新增素材 HTTP `200` 冒烟校验。

---

## 五、后续建议

1. **开发者地图画布进一步同步新素材缩略表现**：目前战斗主场景 [renderer.ts](file:///c:/inetpub/wwwroot/client/src/game/renderer.ts) 已全量渲染建筑墙体、室内地板、2D 实时墙影及装饰道具；后续可考虑在 `DevMapEditor.vue` 预览中按比例渲染门洞标识及实体碰撞边界叠加。
2. **门窗半透明与屋顶掀开过渡**：若后续在大型建筑室内外增加更复杂的房间隔断，可基于当前 `scenery` 地板区域触发“进入室内时弱化外墙装饰遮挡 / 显示门框提示”，进一步强化室内外切换反馈。
3. **地图编辑与掉落调整的正式入库**：当前测试留存的 `server/data/maps/map_07.json`（及开发者在工坊校验后的 `map_*.json` 修改）可在人工试玩确认平衡性后统一提交至版本分支。
