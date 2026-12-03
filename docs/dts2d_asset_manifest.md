# 常磐大逃杀 2D 实时版（PHPDTS-2D）美术素材与复用清单

> **定位**：规范 M1~M3 阶段美术资源替换路径、规格标准、旧版资产复用策略，以及未就位素材的 PixiJS 程序化白盒兜底规范。所有运行期静态资源统一收敛在 `client/public/assets/`（或经由 `/img/` 直接代理/挂载旧仓库 `backend/public/img/`）。

---

## 1. 直接复用的旧版仓库素材（零新增美术成本）

旧仓库 `backend/public/img/` 已包含 470 个图片文件，Go 后端与 Vite 开发代理均通过 `/img/*` 直接挂载提供访问，UI 与头像层优先 100% 复用：

| 资产类别 | 旧仓库路径规则 | M1 Demo / 正式版用途 | 说明 |
| :--- | :--- | :--- | :--- |
| **参战者女/男头像** | `backend/public/img/f_{icon}.gif`<br>`backend/public/img/m_{icon}.gif` | 左上角玩家头像、战场角色圆盘内嵌肖像、结算名片 | 例如 `f_0.gif`~`f_20.gif`、`m_0.gif`~`m_21.gif` |
| **受伤/特殊状态立绘** | `backend/public/img/f_{icon}a.gif`<br>`backend/public/img/avatar_kh/*_{a,fk}.jpg` | 受伤警报态头像切换、特定角色外观 | 直接按角色 `avatar` ID 映射 |
| **NPC 头像** | `backend/public/img/n_{id}.*`<br>部分复用 `f_7.gif` 等 | Boss（红暮/蓝凝）、全息幻象、杂兵肖像与血条头标 | `npcs.json` 中 `avatar` 字段直接对应 |
| **区域地点缩略图** | `backend/public/img/location/{mid}.jpg` | 右上角地图名称卡配图、右侧菜单 11 图传送选择缩略图 | M1 无月之影直接复用 `location/0.jpg` |
| **旧版 UI 视觉规范** | `frontend/src/styles/main.css` | `#111` / `#1c1c1c` 深色面板、`#98fb98`（薄荷绿）、`#cceafa` 标题等常磐大逃杀经典配色 | 保持老玩家直观辨识度 |

---

## 2. M1~M2 已生成演示素材（7 大地图主题群组，可随时 1:1 覆盖替换）

以下素材由渲染层 `SpriteRegistry`（`client/src/game/assets.ts`）按 `getBiomeForMap(mapId)` 自动映射加载；若文件缺失，自动退化为无月之影默认贴图与与碰撞体 1:1 对齐的矢量白盒图形：

### 2.1 基准公共道具与无月默认层
| 文件名 | 存放路径 | 规格要求 | 用途说明 | 当前状态 |
| :--- | :--- | :--- | :--- | :--- |
| `ground_moonless.png` | `client/public/assets/ground_moonless.png` | `512×512` 无缝平铺 90° 正俯视地面 | `moonless`（无月之影 0 / 端点 1 / 永恒的世界 24 / 英灵殿 34）默认地面 | `[x]` 已生成演示贴图 |
| `prop_cover_crate.png` | `client/public/assets/prop_cover_crate.png` | `256×256` 90° 正俯视方形战术掩体障碍物 | `moonless` 群组 AABB 实体遮挡掩体 | `[x]` 已生成演示贴图 |
| `prop_chest_supply.png` | `client/public/assets/prop_chest_supply.png` | `256×256` 90° 正俯视补给宝箱（含闭合态发光锁芯） | 全地图固定点高价值宝箱（开启后爆散掉落） | `[x]` 已生成演示贴图 |

### 2.2 多地图主题群组资产（覆盖全 35 张地图 `0..34`）
参考旧版 `backend/public/img/location/*.jpg` 背景与对应作品 neta，为其余 6 大地图主题群组分别配套 `512×512` 无缝平铺地面（`client/public/assets/tiles/`）与 `256×256` 正俯视战术掩体（`client/public/assets/props/`）：

| 主题 Biome ID | 对应地图 ID | 风格与原版/Neta 参考 | 地面资产 (`512×512`) | 掩体资产 (`256×256`) | 生成方式 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `daisy_forest` | `33, 16, 29, 22, 6, 25` | 雏菊之丘（Rewrite 灵力月夜雏菊草坡）、常磐森林、风祭森林、梦幻馆、初始之树、妖精驿站 | `tiles/ground_daisy_forest.png` | `props/cover_forest_stone.png` | 地面 AI 生成；掩体受 5h 图像配额限制采用实拍材质羽化合成（可随时 1:1 替换） |
| `school_urban` | `14, 17, 2, 11, 21, 27, 12, 18, 20, 7` | 光坂高校（CLANNAD 暗色食堂砖地与课桌路障）、常磐台中学、RF高校、作战本部、圣Gradius学园、花菱商厦、春夏秋之镇、清水池 | `tiles/ground_school_urban.png` | `props/cover_school_desk.png` | AI 生成 |
| `shrine_eastern` | `15, 8` | 守矢神社（东方 山巅青苔花岗岩参道、御柱朱漆注连绳石座）、白穗神社 | `tiles/ground_shrine_eastern.png` | `props/cover_shrine_pillar.png` | 地面 AI 生成；掩体受 5h 图像配额限制采用实拍花岗岩底纹合成（可随时 1:1 替换） |
| `scifi_facility` | `32, 5, 30, 19, 28, 31` | SCP研究设施（冷青金属走廊格栅与收容立方）、指挥中心、天使队移动格纳库、精灵中心、FARGO前基地、和田町研究所 | `tiles/ground_scifi_facility.png` | `props/cover_scifi_unit.png` | AI 生成 |
| `snow_frost` | `3, 23` | 雪之镇（Kanon 月夜积雪公园石砖与覆雪长椅花坛）、幻想世界 | `tiles/ground_snow_frost.png` | `props/cover_snow_bench.png` | AI 生成 |
| `wasteland_grave` | `26, 9, 13, 4, 10` | 键刃墓场（王国之心 焦土裂隙与插满古剑/键刃的石冢）、墓地、三体星、索拉利斯、麦斯克林 | `tiles/ground_wasteland_grave.png` | `props/cover_grave_monolith.png` | AI 生成 |

---

## 3. 待制作 / 后续替换的正式美术清单（M1 白盒已兜底，按需增补）

### 3.1 战场地形与建筑环境（M2 扩展至 11 张快速模式地图）

| 素材 ID | 目标路径 | 建议尺寸 | 规格与美术要求 | 当前兜底方案 | 状态 / 优先级 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `ground_{biome}.png` | `client/public/assets/tiles/ground_*.png` | `512×512` PNG | 7 大主题无缝平铺地砖，低对比暗色调保证黑雾外轮廓与弹道可读性 | 6 套新群组贴图已落地并随 `mapId` 自动切换 | `[x]` 已完成（M2） |
| `cover_{biome}.png` | `client/public/assets/props/cover_*.png` | `256×256` PNG | 各群组专属 90° 正俯视方形掩体，与 AABB 碰撞盒 1:1 对齐 | 6 套主题掩体已接入 `syncObstacles`（其中 2 套为过渡纹理合成） | `[x]` 已完成（M2） |
| `prop_bush.png` | `client/public/assets/props/bush.png` | `256×256` 透明 PNG | 可进入伪装的半透明草丛/灌木集群，锚点居中 `(0.5, 0.5)` | 随 Biome 自动染色的半透明多边形簇 | P2 |
| `prop_chest_open.png` | `client/public/assets/props/chest_open.png` | `256×256` 透明 PNG | 宝箱开启后的空箱盖表现 | 变暗半透明 `prop_chest_supply.png` | P2 |
| `prop_obstacle_wall.png` | `client/public/assets/props/wall_tile.png` | `256×256` 可平铺 PNG | 室内墙壁/高校墙体九宫格拉伸贴图 | 复用对应 Biome 掩体 | P2 |

### 3.4 Phase 8 建筑墙体、室内地板与场景装饰素材（已实装）

| 素材 ID | 文件路径 | 规格 | 生成方式 | 游戏中对应规则 |
| :--- | :--- | :--- | :--- | :--- |
| `wall_urban.png` | `client/public/assets/props/wall_urban.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `wall`（`urban_wall` / 默认与雪地墙着色） |
| `wall_shrine.png` | `client/public/assets/props/wall_shrine.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `wall`（`shrine_wall` / `wood_wall`） |
| `wall_scifi.png` | `client/public/assets/props/wall_scifi.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `wall`（`scifi_bulkhead`） |
| `wall_ruin.png` | `client/public/assets/props/wall_ruin.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `wall`（`ruin_wall` / `moonless_wall`） |
| `floor_wood_interior.png` | `client/public/assets/tiles/floor_wood_interior.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `scenery`（`floor_wood` / `floor_shrine`） |
| `floor_tile_interior.png` | `client/public/assets/tiles/floor_tile_interior.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `scenery`（`floor_tile` / `floor_stone`） |
| `floor_metal_interior.png` | `client/public/assets/tiles/floor_metal_interior.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `scenery`（`floor_metal`） |
| `prop_torii_gate.png` | `client/public/assets/props/prop_torii_gate.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `scenery`（`torii_gate` / `torii`） |
| `prop_fountain_plaza.png` | `client/public/assets/props/prop_fountain_plaza.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `obstacle`（`kind: "fountain"`） |
| `prop_tree_canopy.png` | `client/public/assets/props/prop_tree_canopy.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `obstacle`（`kind: "tree"` 默认林地树） |
| `prop_tree_sakura.png` | `client/public/assets/props/prop_tree_sakura.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `obstacle`（`kind: "tree"`, `style: "sakura"`） |
| `prop_tree_snow_pine.png` | `client/public/assets/props/prop_tree_snow_pine.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `obstacle`（`kind: "tree"`, `style: "snow_pine"`） |
| `prop_runic_circle.png` | `client/public/assets/props/prop_runic_circle.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `scenery`（`runic_circle` 旋转法阵） |

### 3.2 角色俯视身姿与六系武器动作表现（M1~M2）

> **M1 策略**：角色圆盘内部直接裁剪显示旧版 `f_*.gif` / `m_*.gif` 头像，外圈以高对比度社团色环 + 朝向指针 + 武器挥砍/弹道/爆炸物 VFX 区分，兼具高辨识度与极低工作量；M2/M3 可逐步替换为俯视角纸娃娃或序列帧。

| 素材 ID | 目标路径 | 建议尺寸 / 帧数 | 用途与说明 | 当前兜底方案 | 优先级 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `char_topdown_{club}.png` | `client/public/assets/chars/topdown_{wk,wp,wf,wc,wg,wd}.png` | 每系 `4~6` 帧水平 SpriteSheet（单帧 `128×128`） | 基础 6 系人物俯视持武待机/移动/攻击动作帧 | 复用旧版头像圆盘 + 社团色环 + 武器朝向徽章 | P2 |
| `boss_crimson_sunset.png` | `client/public/assets/chars/boss_hongmu.png` | 单帧 `192×192`（待机/蓄力/弹幕态） | 红暮与三女主 Boss 专属俯视角大体型实体贴图 | 红杀金边大圆盘 + `f_7.gif` 头像 | P1（M3） |

### 3.3 投射物、技能特效与地面拾取图标（M1~M2）

| 素材 ID | 目标路径 | 建议尺寸 | 用途与说明 | 当前兜底方案 | 优先级 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `vfx_slash_arc.png` | `client/public/assets/vfx/slash_arc.png` | `256×256`（含 Alpha） | 斩系三刀连段弧形刀光与偏折盾弧 | Pixi 动态几何弧形 + 拖尾渐变 | P2 |
| `vfx_talisman.png` | `client/public/assets/vfx/talisman.png` | `64×64` 透明 PNG | 灵系（WF）符札/法器旋转飞弹 | 发光青紫菱形符纸矢量 | P2 |
| `vfx_thrown.png` | `client/public/assets/vfx/thrown_blade.png` | `64×64` 透明 PNG | 投系（WC）飞刀/手里剑抛物回旋 | 橙色旋转棱形矢量 + 拖影 | P2 |
| `item_mine_wd.png` | `client/public/assets/items/mine_wd.png` | `64×64` 透明 PNG | 爆系（WD）延迟部署爆炸物本体（未就绪黄灯 / 就绪红灯） | 带闪烁核心与读条外环的金属地雷矢量 | P1 |
| `icon_item_{kind}.png` | `client/public/assets/icons/{weapon,armor,heal,ammo,trap,special}.png` | `64×64` PNG | 地面高亮掉落物与左竖排 `1~7` Hotbar 通用类别小图标 | 按 `ItemSpec.Kind` 著色的高对比度描边徽章 + 悬浮中文名称 | P1 |

---

## 4. 热替换接入规范
1. 将按尺寸规范做好的透明背景 PNG 放入上表对应 `client/public/assets/...` 路径；
2. 在 [`client/src/game/assets.ts`](file:///c:/inetpub/wwwroot/client/src/game/assets.ts) 的清单表中登记对应 URL；
3. 刷新前端或重新执行 `npm --prefix client run build` 即可生效，无需修改任何后端逻辑或碰撞参数。
