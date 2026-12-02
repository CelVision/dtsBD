# Game Numeric & Rule Configuration Schema (`gamedata/config/`)

> M4.6 / M4.7 Normalized JSON Data Repository — Replaces 27+ legacy heterogeneous cache/config PHP files (`21` original loot/shop/craft files + `6` pure-rule game tables + `npcdict` & decoupled `gameresource` spawn rules/split maps) with **11 structured JSON domains** + **split per-map JSONs** featuring embedded `_schema_index` metadata, process-cached lookups in `ConfigRepository`, and full admin GUI editing via `admin.php?mode=jsoncfgmng` / `npcdictmng` / `resourcemng`.

## Files (All 11 Normalized Domains + Split Map Sources)

| File / Dir | Domain | Absorbed Legacy Files | Reader API (`ConfigRepository` / `engine_config()`) | Admin Editor |
| --- | --- | --- | --- | --- |
| `loot_pools_1.json` | Random loot / gacha / starter / box pools | `random*`, `box_1`, `present_1`, `fy_1`, `stitem_1`, `stwep_1` (17) | `getLootPool()`, `getTieredLootPool()`, `drawRandomItem()` | `jsoncfgmng` |
| `shop_catalog_1.json` | Store purchasable inventory (`{$tablepre}shopitem`) | `shopitem_1` (1) | `getShopCatalog()` | `jsoncfgmng` |
| `special_craft_1.json` | Synchro, Overlay/XYZ, and weapon swap crafts | `synitem_1`, `overlay_1`, `wepchange_1` (3) | `getSynchroRecipes()`, `getOverlayRecipes()`, `getWeaponChanges()` | `jsoncfgmng` |
| `mixitem_1.json` | Regular item synthesis recipes | `mixitem_1` (1) | `getMixRecipes()` | `jsoncfgmng` |
| `setitems_1.json` | Equipment set bonuses & piece mapping | `setitems_1` (1) | `getSetItems()`, `getSetItemsInfo()` | `jsoncfgmng` |
| `audio_1.json` | BGM tracks, playlists, and map/event triggers | `audio_1` (1) | `getAudioConfig()` | `jsoncfgmng` |
| `club21_1.json` | Club 21 (Codewalker) extraction rates & name fragments | `gamedata/club21cfg.php` (1) | `getClub21Config()` | `jsoncfgmng` |
| `elementmix_1.json` | Club 20 (Element Master) split rates, recipes & hints | `elementmix_1` (1) | `getElementMixConfig()` | `jsoncfgmng` |
| `combatcfg_1.json` | Weapon matrices, ex-damage & weather/pose/tactic/pls modifiers | `combatcfg_1` (1) | `getCombatConfig()` | `jsoncfgmng` |
| `spawn_rules_{1,2}.json` | World NPC spawn (`init`/`add`/`sub_pls`) & `game_maps_mode` | Extracted from `gameresource_{1,2}.php` | `getSpawnRules()` (auto-recompiles `gameresource_{cfg}.php`) | `jsoncfgmng` |
| `npc_dict_1.json` | 126 NPC templates (`109` fields) + `npc_evolve` mappings | `gamedata/cache/npcdict_1.php` | `getNpcDict()` | `npcdictmng` + `jsoncfgmng` |
| `maps_1/map_*.json` + `map_meta_1.json` | Split per-map branch defs (`36` files) & slim `RoomContext` hydration cache | Decoupled from `gameresource_1.php` (compiled runtime cache retained) | `getAllMaps()`, `getMapMeta()` | `resourcemng` |

## Shared Type Reference (`ItemTuple`)

Every item entry across `flat_pools`, `tiered_pools`, `shop_catalog`, `special_craft`, and `mixitem` uses the canonical 5-field schema:

| Field | Type | Meaning | Common Codes / Examples |
| --- | --- | --- | --- |
| `itm` | `string` | Display item name | `"面包"`, `"移动PC"`, `"电子龙 ★5"` |
| `itmk` | `string` | Item category code | `WP`/`WK`/`WC`/`WG`/`WD`/`WF` (weapons), `DB`/`DH`/`DA`/`DF`/`A` (armor/accessory), `HH`/`HS`/`HB`/`PB`/`PH` (consumables/poisoned), `p0*`/`p1*`/`ps`/`ygo`/`fy`/`🎆B`/`🎆C` (gacha containers), `X`/`Y`/`Z`/`TO` (materials/special/traps) |
| `itme` | `int \| string` | Power / defense / heal / numeric effect value | `50`, `1200` |
| `itms` | `int \| string` | Stack count or durability (`"∞"` = infinite) | `1`, `15`, `"∞"` |
| `itmsk` | `string` | Packed attribute flag characters | `r` (rapidity/multi), `d` (explosive), `c` (critical), `Z` (immune/special), `j` (transformable via `wepchange`) |

## Mode Fallback (`gamecfg`) & Admin GUI

- `ConfigRepository::resolveDataFile()` checks `gamedata/config/{domain}_{gamecfg}.json` first, then falls back to `gamedata/config/{domain}_1.json`.
- Games mode 2 (`gamecfg=2`) shares mode 1 configs automatically until a `{domain}_2.json` override is cloned inside Admin -> `jsoncfgmng`.
- Admin editing is handled safely by `include/admin/jsoncfgmng.php` + `src/Engine/Config/JsonConfigEditor.php` with pagination, keyword/category filtering, `.bak` backup/restore, and cache invalidation.
