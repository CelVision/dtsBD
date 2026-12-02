# Phase 7 实施计划：恢复经典默认 UI 与偏好开关、清理 Demo/矢量残余、近战武器挥舞动画、地落像素图标与代号去泄密

> **制定依据**：结合原版 PHPDTS 资源辞典（`backend/gamedata/cache/resources_1.php` `$iteminfo`/`$attinfo`、`backend/templates/default/battle_rev.htm` `$wepk_words`、`backend/include/admin/resourcemng.php` 地图池标签规范）与 2D 实时版武器子类库（`server/data/items/weapons.json`、`server/data/weapon_actions.json`、`docs/phase6_weapon_subclass_design.md`、`docs/weapon_subclass_inventory.md`）。

---

## 一、核心目标与边界确认

### 0. UI 默认主题回退与前端清理
1. **默认恢复经典旧版 UI（`classic`）**：
   - 将首屏静态注入（`client/index.html`）与主题状态模块（`client/src/game/uiTheme.ts`）默认值恢复为 `'classic'`，仅在玩家主动开启 `'neo'` 时启用实验性新版布局，解决 Edge 浏览器中新版战场 HUD 堆叠遮挡问题。
   - 在 **账号资料（`client/src/views/ProfileView.vue`）** 中新增显式的「界面风格偏好设置（UI Preference）」开关卡片（经典旧版界面 / 新版战术终端 UI），清理经典顶栏中的临时切换文字，保持原版经典头部纯净。
2. **清理前端 Demo UI 与矢量图形残余**：
   - 移除 `GameArena.vue` 中暴露给玩家的沙盒演示工具栏（`六系试验切换 (Demo)`、`测试: 挂伤/异常`、`推进禁区`、`重置至 0禁` 等），清理 `LobbyView.vue` / `EntryView.vue` 玩家界面中的 `沙盒Demo` / `试验场` 措辞，并将 `assets.ts` 中的 `loadDemoTextures` 更名为 `loadArenaTextures`。
   - 彻底清理 `renderer.ts` 中的矢量地面方块（`roundRect` 掉落物与红叉尸体方块）与静态即发扇形矢量弧光，统一升级为像素贴图与动态挥舞动画。

### 1. 斩系（WK）、殴系（WP）、空手（WN）与射系枪托（gunbutt）真实挥舞动画
摒弃“一帧瞬时填充整块扇形 (`arc.fill`)”的矢量表现，按现有 `weaponClass` 子类模板驱动真实**像素武器贴图动画 + 动态扫掠刀痕/冲击残影**：

| 系别 | 子类 ID (`weaponClass`) | 动画动作模板 | 视觉细节与手感特征 |
| :--- | :--- | :--- | :--- |
| 斩系 | `wk_blade`（锐器·刀） | **斜劈挥砍弧**（`170ms`） | 弯刀贴图沿 `yaw - half → yaw + half` 高速摆斩（随连段交替正反向），只绘制刀尖已扫过角度的渐变新月剑风 |
| 斩系 | `wk_sword`（锐器·剑） | **半圆宽幅大斩**（`230ms`） | 宽剑/大剑贴图扫过 `180°` 半圆，附带更宽阔的弧形剑光余韵 |
| 斩系 | `wk_rapier`（锐器·刺剑） | **高速直线突刺**（`150ms`） | 不做横扫，刺剑贴图沿准星 `yaw` 向前高速刺出并迅速回拉，搭配穿刺流线与剑尖闪星 |
| 斩系 | `wk_claw`（锐器·爪） | **贴身极速连抓**（`130ms`） | 钢爪在 `1.0m` 内快速交叉挥掠，同步划出 3 道平行撕裂爪痕 |
| 殴系 | `wp_club`（钝器·棍） | **横扫棍击**（`230ms`） | 棍棒沿扇形平滑摆动横扫，中心撞击瞬间生成微震圆环 |
| 殴系 | `wp_heavy_club`（钝器·棒） | **过顶纵砸重击**（`250ms`） | 重锤/铁柱贴图由上而下前砸落向目标矩形区，触地溅起碎裂冲击波与重击震环 |
| 殴系 | `wp_gauntlet`（钝器·拳套） | **踏步冲拳直击**（`190ms`） | 拳套贴图沿 `yaw` 前冲挥拳，前方推开弧形气浪锥与拳风尾迹 |
| 殴系 | `wp_whip`（钝器·鞭） | **分段长鞭抽甩**（`240ms`） | 多节点动力学鞭影自手部甩出扫过攻击扇面，蓄满时仅外环抽击爆出高亮鞭花、保留近身真空直观感受 |
| 殴系 | `wp_brick`（钝器·板砖） | **短距拍砸挥击**（`210ms`） | 板砖/摆件短弧线沉重下拍，着地触发琥珀/金黄撞击火花 |
| 空手 | `wn_unarmed`（空手/拳脚） | **左右勾摆拳交替**（`150ms`） | 无兵器徒手挥拳摆臂与短距拳风弧 |
| 射系枪托 | `gunbutt`（含 `wg_semi` vs `wg_*`/`wj_heavy`） | **轻量砸柄 / 重枪托横抡** | 服务端随 `gunbutt` 透传当前枪械 `weaponClass`：`wg_semi` 用手枪斜向砸柄（`185ms`）；长枪/重炮用步枪/狙击/炮管像素图横抡枪托（`225ms`）+ 金属撞击火花 |

### 2. 各子类别武器地面掉落与通用物资/尸体像素图标（32×32 → 64×64 最近邻像素风）
- 后端协议 `GroundItemView`、`BagItemView`、`EquipSlotView` 补充 `weaponClass` 字段（确保相同大类 `WK`/`WP`/`WG`/`WC` 在地面即刻区分刀/剑/刺剑/爪、棍/锤/拳套/鞭/板砖、手枪/步枪/霰弹/气枪/激光/重炮、平投/抛投/星卡）。
- 在 `client/public/assets/items/` 与 `props/` 生成独立透明 PNG 像素图标（PixiJS 纹理设置 `scaleMode: 'nearest'`）：
  - **斩系**：`wep_wk_blade.png`、`wep_wk_sword.png`、`wep_wk_rapier.png`、`wep_wk_claw.png`
  - **殴系**：`wep_wp_club.png`、`wep_wp_heavy_club.png`、`wep_wp_gauntlet.png`、`wep_wp_whip.png`、`wep_wp_brick.png`
  - **射系**：`wep_wg_semi.png`、`wep_wg_burst.png`、`wep_wg_shotgun.png`、`wep_wg_gas.png`、`wep_wg_laser.png`、`wep_wg_cannon.png`、`wep_wj_heavy.png`
  - **投/弓/爆/灵/复合**：`wep_wc_flat.png`、`wep_wc_lob.png`、`wep_wc_card.png`、`wep_wb_bow.png`、`wep_wd_mine.png`、`wep_wf_orb.png`、`wep_compound.png`
  - **非武器通用地落与尸体**：`item_armor.png`、`item_accessory.png`、`item_heal.png`、`item_potion.png`、`item_ammo.png`、`item_special.png`、`props/prop_corpse.png`

### 3. 消灭前端及玩家可见日志中的内部代号、地图标签与函数/文件泄漏
- **武器与物品大类代号清零**：
  - 对照原版 `resources_1.php` `$iteminfo` 补全 `itemMeta.ts`（含 `MA/MD/MS/MV/PB2/PH2/PS2/PM2/DA04/DH04/DF05/TN*/TO/BE/BR/ygo/ps/WC01..12/WK01..10/WQ(→'？？？？')`），任何未知类别绝不回显原始英文代号（如 `HS`→「体力恢复」、`HB`→「命体恢复」、`WK`→「锐器」、`WG`→「远程兵器」、`GB`→「手枪弹药」、`WQ`→「？？？？」，头像角标使用单字「斩/殴/射/投/爆/灵/拳/重/弓」）。
  - 彻底清除 `renderer.ts` 角色头顶 `[WK]`/`[WQ]`、`EnemyIntelCard.vue` `[WG]`、`GameArena.vue` 弹药 `[GB]` / 熟练与不匹配提示、背包 `[HS]`、`RightMenu.vue` (`WP 殴熟` / `殴WP` / `(ss)` / `templateId` / `itemId`)、`EntryView.vue` (`[WEP]/[ARB]/...` 与 `(WK)` / `HS`) 与 `HelpView.vue` 中的英文代码泄漏。
  - 同步清理 Go 后端 `actions.go` / `combat.go` / `items_special.go` / `skills.go` 下发给玩家的 `pushLog` 中的 `(WN)/(WK)/(WP)/(WG/WJ)` 字符串与 `clubs_base6.json` 说明文字。
- **地图池标签去泄密**：
  - 移除 `EntryView.vue`、`RightMenu.vue` 传送列表及 `StatusPagesView.vue` 地图状态页中直接打印后台抽图标签 `growth`、`equip`、`shop`、`seed` 的展示，仅保留原版游戏就存在的地图名称、区域描述与「商店 / 禁区 / 危险区」状态标签。
- **开发者类名 / 路由 / 函数名泄漏清理**：
  - 清理 `StatusPagesView.vue` / `HelpView.vue` / `ProfileView.vue` 中暴露给玩家的 `/api/...` 接口路径、`SQLite match_participants`、`.icon`、`.ach_box` 等实现细节。
  - 重命名客户端纹理加载函数 `loadDemoTextures` → `loadArenaTextures`。

---

## 二、待执行与待集中反馈事项记录
施工完成与自动化测试验证后，以下需要拍板或确认的细节将在最终报告中集中列出供审阅：
1. 新版 Neo 布局（战场 HUD 堆叠重组规划）是否先保持仅在「账号资料」实验开关内可选，待桌面常见分辨率专项重排后再重新推成默认。
2. 复合武器（`WKP`/`WCP`/`WGK` 等）与 `WF` 未标配符卡、`WB` 弓弩当前采用通用模板图标，后续是否按具体条目细分专用挥砍/射箭骨骼或帧序列动画。
3. 地面隐蔽草丛（半透明绿区）与部署地雷光圈当前保留功能性几何标示（像素化地雷贴图可按需继续扩展）。
4. 原管理员测试房 / 六系切换是否完全迁入 `AdminConsole` 或额外保留隐藏命令。
