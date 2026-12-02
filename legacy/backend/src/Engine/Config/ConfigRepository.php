<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Config;

/**
 * Resolves, caches, and normalizes game configuration and loot/shop/recipe datasets per `(gamecfg, roomResourceId)`.
 *
 * Legacy resolution rules preserved:
 * 1. When `$file === 'gameresource'` and `$roomResourceId > 0` and not forced,
 *    prefer `gamedata/cache/gameresource_room_{roomResourceId}.php`.
 * 2. Otherwise check `gamedata/cache/{file}_{cfg}.php` and fall back to `{file}_1.php`.
 *
 * M4.6 Normalized Data Schema Index:
 * - ItemTuple: `{itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}`
 *   - `itm`: Item display name; `itmk`: Type code (`WP`/`WK`/`WC`/`WG`/`WD`/`WF` weapons, `DB`/`DH`/`DA`/`DF`/`A` armor/acc,
 *     `HB`/`HS`/`HH`/`PB`/`PH` consumables, `p0*`/`p1*`/`ps`/`ygo`/`fy`/`🎆B`/`🎆C` gacha containers, `Y`/`Z`/`X` special/materials)
 *   - `itme`: Effect / power / defense / attribute value; `itms`: Stack / durability (`'∞'` supported for infinite items)
 *   - `itmsk`: Compact single/multi-char property flag string (e.g. `r`, `d`, `c`, `Z`, `j`)
 * - ShopEntry: `{kind: int, num: int, price: int, area: int, itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}`
 * - SynchroRecipe: `{result: ItemTuple, star: int, req_tuner: string, req_materials: string[], raw_row: array}`
 * - OverlayRecipe: `{result: ItemTuple, star: int, material_count: int, raw_row: array}`
 * - WeaponChange: `{from: string, to: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}`
 */
class ConfigRepository
{
    private int $gamecfg;
    private int $roomResourceId;
    private string $gameRoot;

    /** @var array<string, array<string, mixed>> */
    private array $loadedVarsCache = [];

    /** @var array<string, mixed> Process-wide parsed dataset cache keyed by resolved source path + reader */
    private static array $parsedDataCache = [];

    /** @var array<string, int> Mtime tracking for auto-invalidation when config files change */
    private static array $parsedDataMtime = [];

    /** @var array<string, bool> Re-entrancy guard against circular forwarding includes */
    private static array $activeIncludes = [];

    /** @var array<string, string> Mapping of legacy dataset names -> unified M4.6 JSON domains */
    private const LEGACY_TO_JSON_DOMAIN = [
        'box' => 'loot_pools',
        'present' => 'loot_pools',
        'fy' => 'loot_pools',
        'stitem' => 'loot_pools',
        'stwep' => 'loot_pools',
        'randomitem' => 'loot_pools',
        'randomequip' => 'loot_pools',
        'randomFS' => 'loot_pools',
        'randomFSW' => 'loot_pools',
        'random00' => 'loot_pools',
        'randomO1' => 'loot_pools',
        'randomWP' => 'loot_pools',
        'randomWK' => 'loot_pools',
        'randomWG' => 'loot_pools',
        'randomWC' => 'loot_pools',
        'randomWD' => 'loot_pools',
        'randomWF' => 'loot_pools',
        'shopitem' => 'shop_catalog',
        'synitem' => 'special_craft',
        'overlay' => 'special_craft',
        'wepchange' => 'special_craft',
        'mixitem' => 'mixitem',
        'setitems' => 'setitems',
        'audio' => 'audio',
        'club21cfg' => 'club21',
        'club21' => 'club21',
        'elementmix' => 'elementmix',
        'combatcfg' => 'combatcfg',
        'npcdict' => 'npc_dict',
        'npc_dict' => 'npc_dict',
        'spawn_rules' => 'spawn_rules',
        'map_meta' => 'map_meta',
    ];

    /** @var array<int, string> All normalized M4.6 / M4.7 JSON domain identifiers */
    private const JSON_DOMAINS = [
        'loot_pools',
        'shop_catalog',
        'special_craft',
        'mixitem',
        'setitems',
        'audio',
        'club21',
        'elementmix',
        'combatcfg',
        'npc_dict',
        'spawn_rules',
        'map_meta',
    ];

    public function __construct(int $gamecfg = 1, int $roomResourceId = 0, string $gameRoot = '')
    {
        $this->gamecfg = $gamecfg > 0 ? $gamecfg : 1;
        $this->roomResourceId = $roomResourceId > 0 ? $roomResourceId : 0;
        if ($gameRoot === '') {
            $this->gameRoot = defined('GAME_ROOT') ? GAME_ROOT : (dirname(__DIR__, 3) . '/');
        } else {
            $this->gameRoot = $gameRoot;
        }
    }

    public function getGameCfg(): int
    {
        return $this->gamecfg;
    }

    public function setGameCfg(int $cfg): void
    {
        $this->gamecfg = $cfg > 0 ? $cfg : 1;
    }

    public function getRoomResourceId(): int
    {
        return $this->roomResourceId;
    }

    public function setRoomResourceId(int $rid): void
    {
        $this->roomResourceId = $rid > 0 ? $rid : 0;
    }

    /**
     * Resolve the filesystem path for a cache configuration file.
     *
     * @param string     $file  Config section name (e.g. 'gameresource', 'gamecfg', 'resources')
     * @param int|string|null $cfg Mode ID or special suffix (e.g. 'room_123'); null defaults to room gamecfg
     * @param bool       $force When true, bypass room-specific gameresource override
     */
    public function resolvePath(string $file = '', $cfg = null, bool $force = false): string
    {
        $cfgKey = ($cfg === null || $cfg === '') ? $this->gamecfg : $cfg;

        if (!$force && $file === 'gameresource' && !is_string($cfgKey) && $this->roomResourceId > 0) {
            $roomFile = $this->gameRoot . "./gamedata/cache/{$file}_room_{$this->roomResourceId}.php";
            if (file_exists($roomFile)) {
                return $roomFile;
            }
        }

        $target = $this->gameRoot . "./gamedata/cache/{$file}_{$cfgKey}.php";
        if (file_exists($target)) {
            return $target;
        }

        return $this->gameRoot . "./gamedata/cache/{$file}_1.php";
    }

    /**
     * Resolve the normalized data file path for a domain/legacy section name.
     * Prefers `gamedata/config/{domain}_{cfg}.json` (or `_1.json`) when present,
     * falling back to legacy `gamedata/cache/{legacyFile}_{cfg}.php`.
     *
     * @param string          $file Legacy name ('box', 'shopitem', 'randomWP') or JSON domain ('loot_pools', 'shop_catalog', 'special_craft')
     * @param int|string|null $cfg
     */
    public function resolveDataFile(string $file, $cfg = null): string
    {
        $domain = self::LEGACY_TO_JSON_DOMAIN[$file] ?? $file;
        if (in_array($domain, self::JSON_DOMAINS, true)) {
            $cfgKey = ($cfg === null || $cfg === '') ? $this->gamecfg : $cfg;
            $jsonTarget = $this->gameRoot . "./gamedata/config/{$domain}_{$cfgKey}.json";
            if (file_exists($jsonTarget)) {
                return $jsonTarget;
            }
            $jsonFallback = $this->gameRoot . "./gamedata/config/{$domain}_1.json";
            if (file_exists($jsonFallback)) {
                return $jsonFallback;
            }
        }
        return $this->resolvePath($file, $cfg);
    }

    /**
     * Return file modification timestamp for either the M4.6 JSON dataset or legacy cache file.
     *
     * @param int|string|null $cfg
     */
    public function getDataSourceMtime(string $file, $cfg = null): int
    {
        $path = $this->resolveDataFile($file, $cfg);
        return ($path !== '' && file_exists($path)) ? (int)@filemtime($path) : 0;
    }

    /**
     * Load a flat loot pool (`box`, `present`, `fy`, `stitem`, `stwep`) as normalized ItemTuples.
     *
     * @param string          $poolId
     * @param int|string|null $cfg
     * @return array<int, array{itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}>
     */
    public function getLootPool(string $poolId, $cfg = null): array
    {
        $json = $this->loadJsonDomain('loot_pools', $cfg);
        if (is_array($json) && isset($json['flat_pools'][$poolId]) && is_array($json['flat_pools'][$poolId])) {
            return $this->normalizeItemList($json['flat_pools'][$poolId]);
        }

        $path = $this->resolvePath($poolId, $cfg);
        $cacheKey = 'loot_flat:' . $poolId . ':' . $path;
        return $this->rememberParsed($cacheKey, $path, function () use ($path): array {
            $rows = $this->readLegacyCsvLines($path);
            $items = [];
            foreach ($rows as $row) {
                $cols = array_pad(explode(',', $row), 5, '');
                $tuple = $this->normalizeItemTuple($cols);
                if ($tuple['itm'] !== '' || $tuple['itmk'] !== '') {
                    $items[] = $tuple;
                }
            }
            return $items;
        });
    }

    /**
     * Load a multi-tier gacha/loot pool (`randomitem`, `randomequip`, `randomFS`, `randomFSW`, `random00`, `randomO1`, `randomWP`..`randomWF`).
     * Uses isolated variable evaluation + process caching so repeated calls inside long-lived workers never lose local variables.
     *
     * @param string          $poolId
     * @param int|string|null $cfg
     * @return array{tiers: array<string, array<int, array{itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}>>}
     */
    public function getTieredLootPool(string $poolId, $cfg = null): array
    {
        $json = $this->loadJsonDomain('loot_pools', $cfg);
        if (is_array($json) && isset($json['tiered_pools'][$poolId]) && is_array($json['tiered_pools'][$poolId])) {
            $entry = $json['tiered_pools'][$poolId];
            $tiersRaw = isset($entry['tiers']) && is_array($entry['tiers']) ? $entry['tiers'] : $entry;
            $tiers = [];
            foreach ($tiersRaw as $tierName => $rows) {
                if (!is_array($rows)) {
                    continue;
                }
                $tiers[(string)$tierName] = $this->normalizeItemList($rows);
            }
            return ['tiers' => $tiers];
        }

        $path = $this->resolvePath($poolId, $cfg);
        $cacheKey = 'loot_tiered:' . $poolId . ':' . $path;
        return $this->rememberParsed($cacheKey, $path, function () use ($poolId, $cfg): array {
            $vars = $this->loadVariables($poolId, $cfg);
            $tiers = [];
            foreach ($vars as $varName => $rawBlob) {
                if (!is_string($rawBlob)) {
                    continue;
                }
                $items = [];
                $lines = preg_split("/\r\n|\r|\n/", $rawBlob);
                if (is_array($lines)) {
                    foreach ($lines as $ln) {
                        $trimmed = trim($ln);
                        if ($trimmed === '') {
                            continue;
                        }
                        $cols = array_pad(explode(',', rtrim($trimmed)), 5, '');
                        $items[] = $this->normalizeItemTuple($cols);
                    }
                }
                $tiers[(string)$varName] = $items;
            }
            return ['tiers' => $tiers];
        });
    }

    /**
     * Draw one uniformly random item tuple from a flat pool or named tier of a tiered pool.
     *
     * @param string          $poolId
     * @param string|null     $tier
     * @param int|string|null $cfg
     * @return array{itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}|null
     */
    public function drawRandomItem(string $poolId, ?string $tier = null, $cfg = null): ?array
    {
        if ($tier === null) {
            $items = $this->getLootPool($poolId, $cfg);
        } else {
            $tiered = $this->getTieredLootPool($poolId, $cfg);
            $items = $tiered['tiers'][$tier] ?? [];
        }
        if (empty($items)) {
            return null;
        }
        return $items[array_rand($items)];
    }

    /**
     * Load shop catalog entries (`shopitem`).
     *
     * @param int|string|null $cfg
     * @return array<int, array{kind: int, num: int, price: int, area: int, itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}>
     */
    public function getShopCatalog($cfg = null): array
    {
        $json = $this->loadJsonDomain('shop_catalog', $cfg);
        if (is_array($json) && isset($json['items']) && is_array($json['items'])) {
            $out = [];
            foreach ($json['items'] as $entry) {
                if (!is_array($entry)) {
                    continue;
                }
                $tuple = $this->normalizeItemTuple([
                    $entry['itm'] ?? ($entry['item'] ?? ''),
                    $entry['itmk'] ?? '',
                    $entry['itme'] ?? 0,
                    $entry['itms'] ?? 0,
                    $entry['itmsk'] ?? '',
                ]);
                $out[] = [
                    'kind' => (int)($entry['kind'] ?? 0),
                    'num' => (int)($entry['num'] ?? 0),
                    'price' => (int)($entry['price'] ?? 0),
                    'area' => (int)($entry['area'] ?? 0),
                    'itm' => $tuple['itm'],
                    'itmk' => $tuple['itmk'],
                    'itme' => $tuple['itme'],
                    'itms' => $tuple['itms'],
                    'itmsk' => $tuple['itmsk'],
                ];
            }
            return $out;
        }

        $path = $this->resolvePath('shopitem', $cfg);
        $cacheKey = 'shop_catalog:' . $path;
        return $this->rememberParsed($cacheKey, $path, function () use ($path): array {
            $rows = $this->readLegacyCsvLines($path);
            $out = [];
            foreach ($rows as $row) {
                if (strpos($row, ',') === false) {
                    continue;
                }
                $cols = array_pad(explode(',', $row), 9, '');
                $tuple = $this->normalizeItemTuple([$cols[4], $cols[5], $cols[6], $cols[7], $cols[8]]);
                $out[] = [
                    'kind' => (int)$cols[0],
                    'num' => (int)$cols[1],
                    'price' => (int)$cols[2],
                    'area' => (int)$cols[3],
                    'itm' => $tuple['itm'],
                    'itmk' => $tuple['itmk'],
                    'itme' => $tuple['itme'],
                    'itms' => $tuple['itms'],
                    'itmsk' => $tuple['itmsk'],
                ];
            }
            return $out;
        });
    }

    /**
     * Load synchro craft recipes (`synitem`).
     *
     * @param int|string|null $cfg
     * @return array<int, array{result: array{itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}, star: int, req_tuner: string, req_materials: array<int, string>, raw_row: array<int, string>}>
     */
    public function getSynchroRecipes($cfg = null): array
    {
        $json = $this->loadJsonDomain('special_craft', $cfg);
        if (is_array($json) && isset($json['synitem']) && is_array($json['synitem'])) {
            $out = [];
            foreach ($json['synitem'] as $entry) {
                if (!is_array($entry)) {
                    continue;
                }
                $resRaw = isset($entry['result']) && is_array($entry['result']) ? $entry['result'] : [];
                $tuple = $this->normalizeItemTuple([
                    $resRaw['itm'] ?? '',
                    $resRaw['itmk'] ?? '',
                    $resRaw['itme'] ?? 0,
                    $resRaw['itms'] ?? 0,
                    $resRaw['itmsk'] ?? '',
                ]);
                $star = (int)($entry['star'] ?? 0);
                $reqTuner = (string)($entry['req_tuner'] ?? '-1');
                $reqMaterials = isset($entry['req_materials']) && is_array($entry['req_materials'])
                    ? array_values(array_map('strval', $entry['req_materials']))
                    : [];
                $rawRow = [
                    $tuple['itm'],
                    $tuple['itmk'],
                    (string)$tuple['itme'],
                    (string)$tuple['itms'],
                    $tuple['itmsk'],
                    (string)$star,
                    $reqTuner,
                ];
                foreach ($reqMaterials as $mat) {
                    $rawRow[] = $mat;
                }
                if (empty($reqMaterials)) {
                    $rawRow[] = '';
                }
                $out[] = [
                    'result' => $tuple,
                    'star' => $star,
                    'req_tuner' => $reqTuner,
                    'req_materials' => $reqMaterials,
                    'raw_row' => $rawRow,
                ];
            }
            return $out;
        }

        $path = $this->resolvePath('synitem', $cfg);
        $cacheKey = 'synitem:' . $path;
        return $this->rememberParsed($cacheKey, $path, function () use ($path): array {
            $rows = $this->readLegacyCsvLines($path);
            $out = [];
            foreach ($rows as $row) {
                if (strpos($row, ',') === false) {
                    continue;
                }
                $cols = explode(',', $row);
                $colsPadded = array_pad($cols, 7, '');
                $tuple = $this->normalizeItemTuple($colsPadded);
                $reqMaterials = [];
                $cnt = count($cols);
                for ($i = 7; $i < $cnt; $i++) {
                    $m = trim((string)$cols[$i]);
                    if ($m !== '') {
                        $reqMaterials[] = $m;
                    }
                }
                $out[] = [
                    'result' => $tuple,
                    'star' => (int)$colsPadded[5],
                    'req_tuner' => (string)$colsPadded[6],
                    'req_materials' => $reqMaterials,
                    'raw_row' => $cols,
                ];
            }
            return $out;
        });
    }

    /**
     * Load overlay/XYZ craft recipes (`overlay`).
     *
     * @param int|string|null $cfg
     * @return array<int, array{result: array{itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}, star: int, material_count: int, raw_row: array<int, string>}>
     */
    public function getOverlayRecipes($cfg = null): array
    {
        $json = $this->loadJsonDomain('special_craft', $cfg);
        if (is_array($json) && isset($json['overlay']) && is_array($json['overlay'])) {
            $out = [];
            foreach ($json['overlay'] as $entry) {
                if (!is_array($entry)) {
                    continue;
                }
                $resRaw = isset($entry['result']) && is_array($entry['result']) ? $entry['result'] : [];
                $tuple = $this->normalizeItemTuple([
                    $resRaw['itm'] ?? '',
                    $resRaw['itmk'] ?? '',
                    $resRaw['itme'] ?? 0,
                    $resRaw['itms'] ?? 0,
                    $resRaw['itmsk'] ?? '',
                ]);
                $star = (int)($entry['star'] ?? 0);
                $matCnt = (int)($entry['material_count'] ?? 2);
                $out[] = [
                    'result' => $tuple,
                    'star' => $star,
                    'material_count' => $matCnt,
                    'raw_row' => [
                        $tuple['itm'],
                        $tuple['itmk'],
                        (string)$tuple['itme'],
                        (string)$tuple['itms'],
                        $tuple['itmsk'],
                        (string)$star,
                        (string)$matCnt,
                    ],
                ];
            }
            return $out;
        }

        $path = $this->resolvePath('overlay', $cfg);
        $cacheKey = 'overlay:' . $path;
        return $this->rememberParsed($cacheKey, $path, function () use ($path): array {
            $rows = $this->readLegacyCsvLines($path);
            $out = [];
            foreach ($rows as $row) {
                if (strpos($row, ',') === false) {
                    continue;
                }
                $cols = array_pad(explode(',', $row), 7, '');
                $out[] = [
                    'result' => $this->normalizeItemTuple($cols),
                    'star' => (int)$cols[5],
                    'material_count' => (int)$cols[6],
                    'raw_row' => $cols,
                ];
            }
            return $out;
        });
    }

    /**
     * Load transformable weapon pairs (`wepchange`).
     *
     * @param int|string|null $cfg
     * @return array<int, array{from: string, to: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}>
     */
    public function getWeaponChanges($cfg = null): array
    {
        $json = $this->loadJsonDomain('special_craft', $cfg);
        if (is_array($json) && isset($json['wepchange']) && is_array($json['wepchange'])) {
            $out = [];
            foreach ($json['wepchange'] as $entry) {
                if (!is_array($entry)) {
                    continue;
                }
                $out[] = [
                    'from' => (string)($entry['from'] ?? ''),
                    'to' => (string)($entry['to'] ?? ''),
                    'itmk' => (string)($entry['itmk'] ?? ''),
                    'itme' => $this->normalizeNumericOrString($entry['itme'] ?? 0),
                    'itms' => $this->normalizeNumericOrString($entry['itms'] ?? 0, true),
                    'itmsk' => (string)($entry['itmsk'] ?? ''),
                ];
            }
            return $out;
        }

        $path = $this->resolvePath('wepchange', $cfg);
        $cacheKey = 'wepchange:' . $path;
        return $this->rememberParsed($cacheKey, $path, function () use ($path): array {
            $rows = $this->readLegacyCsvLines($path);
            $out = [];
            foreach ($rows as $row) {
                if (strpos($row, ',') === false) {
                    continue;
                }
                $cols = array_pad(explode(',', $row), 6, '');
                $out[] = [
                    'from' => (string)$cols[0],
                    'to' => (string)$cols[1],
                    'itmk' => (string)$cols[2],
                    'itme' => $this->normalizeNumericOrString($cols[3]),
                    'itms' => $this->normalizeNumericOrString($cols[4], true),
                    'itmsk' => (string)$cols[5],
                ];
            }
            return $out;
        });
    }

    /**
     * Load normal item synthesis recipes (`mixitem`) in legacy `$mixinfo` compatible shape.
     *
     * @param int|string|null $cfg
     * @return array<int, array<string, mixed>>
     */
    public function getMixRecipes($cfg = null): array
    {
        $json = $this->loadJsonDomain('mixitem', $cfg);
        if (is_array($json) && isset($json['recipes']) && is_array($json['recipes'])) {
            $out = [];
            foreach ($json['recipes'] as $entry) {
                if (!is_array($entry)) {
                    continue;
                }
                $resRaw = isset($entry['result']) && is_array($entry['result']) ? $entry['result'] : [];
                $tuple = $this->normalizeItemTuple([
                    $resRaw['itm'] ?? ($resRaw[0] ?? ''),
                    $resRaw['itmk'] ?? ($resRaw[1] ?? ''),
                    $resRaw['itme'] ?? ($resRaw[2] ?? 0),
                    $resRaw['itms'] ?? ($resRaw[3] ?? 0),
                    $resRaw['itmsk'] ?? ($resRaw[4] ?? ''),
                ]);
                $rec = [
                    'class' => (string)($entry['class'] ?? ''),
                    'stuff' => isset($entry['stuff']) && is_array($entry['stuff']) ? array_values(array_map('strval', $entry['stuff'])) : [],
                    'result' => [
                        $tuple['itm'],
                        $tuple['itmk'],
                        $tuple['itme'],
                        $tuple['itms'],
                        $tuple['itmsk'],
                    ],
                ];
                if (isset($entry['karma1'])) {
                    $rec['karma1'] = $entry['karma1'];
                }
                if (isset($entry['karma2'])) {
                    $rec['karma2'] = $entry['karma2'];
                }
                $out[] = $rec;
            }
            return $out;
        }

        $vars = $this->loadLegacyPhpVariables('mixitem', $cfg);
        return isset($vars['mixinfo']) && is_array($vars['mixinfo']) ? $vars['mixinfo'] : [];
    }

    /**
     * Load equipment set slot-to-setId mapping (`set_items`).
     *
     * @param int|string|null $cfg
     * @return array<string, array<string, string>>
     */
    public function getSetItems($cfg = null): array
    {
        $json = $this->loadJsonDomain('setitems', $cfg);
        if (is_array($json) && isset($json['set_items']) && is_array($json['set_items'])) {
            return $json['set_items'];
        }
        $vars = $this->loadLegacyPhpVariables('setitems', $cfg);
        return isset($vars['set_items']) && is_array($vars['set_items']) ? $vars['set_items'] : [];
    }

    /**
     * Load equipment set metadata (`set_items_info`).
     *
     * @param int|string|null $cfg
     * @return array<string, array{name: string, active: array<int, int>}>
     */
    public function getSetItemsInfo($cfg = null): array
    {
        $json = $this->loadJsonDomain('setitems', $cfg);
        if (is_array($json) && isset($json['set_items_info']) && is_array($json['set_items_info'])) {
            return $json['set_items_info'];
        }
        $vars = $this->loadLegacyPhpVariables('setitems', $cfg);
        return isset($vars['set_items_info']) && is_array($vars['set_items_info']) ? $vars['set_items_info'] : [];
    }

    /**
     * Load BGM / playlist settings (`audio`).
     *
     * @param int|string|null $cfg
     * @return array<string, mixed>
     */
    public function getAudioConfig($cfg = null): array
    {
        $vars = $this->loadJsonDomainStripped('audio', $cfg);
        return $vars !== null ? $vars : $this->loadLegacyPhpVariables('audio', $cfg);
    }

    /**
     * Load Club 21 (Codewalker) extraction rates & fragment lists (`club21`).
     *
     * @param int|string|null $cfg
     * @return array<string, mixed>
     */
    public function getClub21Config($cfg = null): array
    {
        $json = $this->loadJsonDomain('club21', $cfg);
        if (is_array($json) && isset($json['itmsk_extract_rate'])) {
            $rates = isset($json['scalar_rates']) && is_array($json['scalar_rates']) ? $json['scalar_rates'] : [];
            return [
                'itmsk_extract_rate' => $json['itmsk_extract_rate'],
                'itms_extract_rate' => $rates['itms_extract_rate'] ?? 1,
                'itms_infinite_extract_rate' => $rates['itms_infinite_extract_rate'] ?? 50,
                'itme_extract_rate' => $rates['itme_extract_rate'] ?? 1,
                'insert_rate' => $rates['insert_rate'] ?? 50,
                'merge_rate' => $rates['merge_rate'] ?? 0,
                'item_name_fragment_list' => $json['item_name_fragment_list'] ?? [],
                'name_fragment_rate' => $json['name_fragment_rate'] ?? [],
                'name_fragment_available_num' => $json['name_fragment_available_num'] ?? [],
            ];
        }
        $legacy = $this->gameRoot . './gamedata/club21cfg.php';
        if (file_exists($legacy)) {
            $loader = static function (string $__p): array {
                include $__p;
                $v = get_defined_vars();
                unset($v['__p']);
                return $v;
            };
            return $loader($legacy);
        }
        return [];
    }

    /**
     * Load Element Master rules & affix dictionaries (`elementmix`).
     *
     * @param int|string|null $cfg
     * @return array<string, mixed>
     */
    public function getElementMixConfig($cfg = null): array
    {
        $vars = $this->loadJsonDomainStripped('elementmix', $cfg);
        return $vars !== null ? $vars : $this->loadLegacyPhpVariables('elementmix', $cfg);
    }

    /**
     * Load combat rates & modifier tables (`combatcfg`).
     *
     * @param int|string|null $cfg
     * @return array<string, mixed>
     */
    public function getCombatConfig($cfg = null): array
    {
        $vars = $this->loadJsonDomainStripped('combatcfg', $cfg);
        return $vars !== null ? $vars : $this->loadLegacyPhpVariables('combatcfg', $cfg);
    }

    /**
     * Check whether lightweight map metadata JSON (`map_meta_{cfg}.json`) exists.
     *
     * @param int|string|null $cfg
     */
    public function hasMapMeta($cfg = null): bool
    {
        $cfgKey = ($cfg === null || $cfg === '') ? $this->gamecfg : $cfg;
        return file_exists($this->gameRoot . "./gamedata/config/map_meta_{$cfgKey}.json")
            || file_exists($this->gameRoot . './gamedata/config/map_meta_1.json');
    }

    /**
     * Load lightweight map metadata (`map_meta_{cfg}.json`, stripped of item drop arrays).
     *
     * @param int|string|null $cfg
     * @return array<int|string, array<int|string, mixed>>
     */
    public function getMapMeta($cfg = null): array
    {
        $json = $this->loadJsonDomainStripped('map_meta', $cfg);
        if (is_array($json) && isset($json['maps']) && is_array($json['maps'])) {
            return $this->rekeyNumericKeys($json['maps']);
        }
        $vars = $this->loadLegacyPhpVariables('gameresource', $cfg);
        return isset($vars['maps']) && is_array($vars['maps']) ? $vars['maps'] : [];
    }

    /**
     * Load NPC template dictionary (`npcdict`) and evolution mapping (`npc_evolve`).
     * Prefers `gamedata/config/npc_dict_{cfg}.json` with fallback to legacy `npcdict_{cfg}.php`.
     *
     * @param int|string|null $cfg
     * @return array{dict: array<int, array<string, array<string, mixed>>>, evolve: array<int, array<string, string>>}
     */
    public function getNpcDict($cfg = null): array
    {
        $json = $this->loadJsonDomainStripped('npc_dict', $cfg);
        if (is_array($json) && isset($json['npcdict']) && is_array($json['npcdict'])) {
            return [
                'dict' => $this->rekeyNumericKeys($json['npcdict']),
                'evolve' => isset($json['npc_evolve']) && is_array($json['npc_evolve'])
                    ? $this->rekeyNumericKeys($json['npc_evolve'])
                    : [],
            ];
        }
        $vars = $this->loadLegacyPhpVariables('npcdict', $cfg);
        return [
            'dict' => isset($vars['npcdict']) && is_array($vars['npcdict']) ? $vars['npcdict'] : [],
            'evolve' => isset($vars['npc_evolve']) && is_array($vars['npc_evolve']) ? $vars['npc_evolve'] : [],
        ];
    }

    /**
     * Load world NPC spawning & quick-mode map picking rules (`spawn_rules_{cfg}.json`),
     * honoring room private resource overrides when `$roomResourceId > 0`.
     *
     * @param int|string|null $cfg
     * @return array{game_maps_mode: ?array<string, mixed>, npc_spawn_config: array<string, mixed>, npc_sub_pls: array<int|string, mixed>}
     */
    public function getSpawnRules($cfg = null, bool $force = false): array
    {
        if (!$force && !is_string($cfg) && $this->roomResourceId > 0) {
            $roomFile = $this->gameRoot . "./gamedata/cache/gameresource_room_{$this->roomResourceId}.php";
            if (file_exists($roomFile)) {
                $vars = $this->loadLegacyPhpVariables('gameresource', $cfg, false);
                return [
                    'game_maps_mode' => isset($vars['game_maps_mode']) && is_array($vars['game_maps_mode']) ? $vars['game_maps_mode'] : null,
                    'npc_spawn_config' => isset($vars['npc_spawn_config']) && is_array($vars['npc_spawn_config']) ? $vars['npc_spawn_config'] : ['init' => [], 'add' => []],
                    'npc_sub_pls' => isset($vars['npc_sub_pls']) && is_array($vars['npc_sub_pls']) ? $vars['npc_sub_pls'] : [],
                ];
            }
        }

        $json = $this->loadJsonDomainStripped('spawn_rules', $cfg);
        if (is_array($json) && isset($json['npc_spawn_config']) && is_array($json['npc_spawn_config'])) {
            $spawnCfg = [];
            foreach ($json['npc_spawn_config'] as $phase => $rules) {
                $spawnCfg[$phase] = is_array($rules) ? $this->rekeyNumericKeys($rules) : [];
            }
            $subPls = isset($json['npc_sub_pls']) && is_array($json['npc_sub_pls'])
                ? $this->rekeyNumericKeys($json['npc_sub_pls'])
                : [];
            return [
                'game_maps_mode' => isset($json['game_maps_mode']) && is_array($json['game_maps_mode']) ? $json['game_maps_mode'] : null,
                'npc_spawn_config' => $spawnCfg,
                'npc_sub_pls' => $subPls,
            ];
        }

        $vars = $this->loadLegacyPhpVariables('gameresource', $cfg, $force);
        return [
            'game_maps_mode' => isset($vars['game_maps_mode']) && is_array($vars['game_maps_mode']) ? $vars['game_maps_mode'] : null,
            'npc_spawn_config' => isset($vars['npc_spawn_config']) && is_array($vars['npc_spawn_config']) ? $vars['npc_spawn_config'] : ['init' => [], 'add' => []],
            'npc_sub_pls' => isset($vars['npc_sub_pls']) && is_array($vars['npc_sub_pls']) ? $vars['npc_sub_pls'] : [],
        ];
    }

    /**
     * Load split per-map definitions from `gamedata/config/maps_{cfg}/map_{mid}.json`
     * (falling back to `maps_1/` and compiled `gameresource` when needed).
     *
     * @param int|string|null $cfg
     * @return array<int, array<int, array<string, mixed>>>
     */
    public function getAllMaps($cfg = null, bool $force = false): array
    {
        if (!$force && !is_string($cfg) && $this->roomResourceId > 0) {
            $roomFile = $this->gameRoot . "./gamedata/cache/gameresource_room_{$this->roomResourceId}.php";
            if (file_exists($roomFile)) {
                $vars = $this->loadLegacyPhpVariables('gameresource', $cfg, false);
                return isset($vars['maps']) && is_array($vars['maps']) ? $vars['maps'] : [];
            }
        }

        $cfgKey = ($cfg === null || $cfg === '') ? $this->gamecfg : $cfg;
        $dir = $this->gameRoot . "./gamedata/config/maps_{$cfgKey}";
        if (!is_dir($dir)) {
            $dir = $this->gameRoot . './gamedata/config/maps_1';
        }
        $idxFile = $dir . '/_index.json';
        if (is_dir($dir) && file_exists($idxFile)) {
            $cacheKey = 'maps_dir:' . $dir;
            $maps = $this->rememberParsed($cacheKey, $idxFile, function () use ($dir, $idxFile): array {
                $idxRaw = @file_get_contents($idxFile);
                $idxDec = is_string($idxRaw) ? json_decode($idxRaw, true) : null;
                $mapIds = isset($idxDec['map_ids']) && is_array($idxDec['map_ids']) ? $idxDec['map_ids'] : [];
                $out = [];
                foreach ($mapIds as $mid) {
                    $mpath = $dir . '/map_' . str_pad((string)(int)$mid, 2, '0', STR_PAD_LEFT) . '.json';
                    if (!file_exists($mpath)) {
                        continue;
                    }
                    $mraw = @file_get_contents($mpath);
                    $mdec = is_string($mraw) ? json_decode($mraw, true) : null;
                    if (is_array($mdec) && isset($mdec['branches']) && is_array($mdec['branches'])) {
                        $out[(int)$mid] = $this->normalizeMapBranches($mdec['branches']);
                    }
                }
                return $out;
            });
            if (!empty($maps)) {
                return $maps;
            }
        }

        $vars = $this->loadLegacyPhpVariables('gameresource', $cfg, $force);
        return isset($vars['maps']) && is_array($vars['maps']) ? $vars['maps'] : [];
    }

    /**
     * Load all variables defined by a cache config file (preferring normalized M4.6 JSON domains).
     *
     * @param string          $file
     * @param int|string|null $cfg
     * @param bool            $force
     * @return array<string, mixed>
     */
    public function loadVariables(string $file, $cfg = null, bool $force = false): array
    {
        if ($file === 'npcdict' || $file === 'npc_dict') {
            $d = $this->getNpcDict($cfg);
            return [
                'npcdict' => $d['dict'],
                'npc_evolve' => $d['evolve'],
            ];
        }
        if ($file === 'combatcfg') {
            return $this->getCombatConfig($cfg);
        }
        if ($file === 'audio') {
            return $this->getAudioConfig($cfg);
        }
        if ($file === 'elementmix') {
            return $this->getElementMixConfig($cfg);
        }
        if ($file === 'club21' || $file === 'club21cfg') {
            return $this->getClub21Config($cfg);
        }
        if ($file === 'setitems') {
            return [
                'set_items' => $this->getSetItems($cfg),
                'set_items_info' => $this->getSetItemsInfo($cfg),
            ];
        }
        if ($file === 'mixitem') {
            return ['mixinfo' => $this->getMixRecipes($cfg)];
        }
        return $this->loadLegacyPhpVariables($file, $cfg, $force);
    }

    /**
     * @param int|string|null $cfg
     * @return array<string, mixed>
     */
    private function loadLegacyPhpVariables(string $file, $cfg = null, bool $force = false): array
    {
        $path = $this->resolvePath($file, $cfg, $force);
        if (isset($this->loadedVarsCache[$path])) {
            return $this->loadedVarsCache[$path];
        }
        if ($path === '' || !file_exists($path) || isset(self::$activeIncludes[$path])) {
            return [];
        }

        self::$activeIncludes[$path] = true;
        try {
            $loader = static function (string $__configPath): array {
                include $__configPath;
                $vars = get_defined_vars();
                unset($vars['__configPath']);
                return $vars;
            };

            $this->loadedVarsCache[$path] = $loader($path);
            return $this->loadedVarsCache[$path];
        } finally {
            unset(self::$activeIncludes[$path]);
        }
    }

    /**
     * @param int|string|null $cfg
     * @return array<string, mixed>|null
     */
    private function loadJsonDomainStripped(string $domain, $cfg = null): ?array
    {
        $json = $this->loadJsonDomain($domain, $cfg);
        if (!is_array($json)) {
            return null;
        }
        unset($json['_schema_index']);
        return $json;
    }

    /**
     * Clear cached config variable arrays (all entries, or those matching a room resource ID).
     */
    public function invalidateCache(?int $roomResourceId = null): void
    {
        if ($roomResourceId === null) {
            $this->loadedVarsCache = [];
            self::$parsedDataCache = [];
            self::$parsedDataMtime = [];
            return;
        }

        $needle = "_room_{$roomResourceId}.php";
        foreach (array_keys($this->loadedVarsCache) as $path) {
            if (strpos($path, $needle) !== false) {
                unset($this->loadedVarsCache[$path]);
            }
        }
        foreach (array_keys(self::$parsedDataCache) as $k) {
            if (strpos($k, $needle) !== false) {
                unset(self::$parsedDataCache[$k], self::$parsedDataMtime[$k]);
            }
        }
    }

    /**
     * @param int|string|null $cfg
     * @return array<string, mixed>|null
     */
    private function loadJsonDomain(string $domain, $cfg = null): ?array
    {
        $cfgKey = ($cfg === null || $cfg === '') ? $this->gamecfg : $cfg;
        $target = $this->gameRoot . "./gamedata/config/{$domain}_{$cfgKey}.json";
        if (!file_exists($target)) {
            $target = $this->gameRoot . "./gamedata/config/{$domain}_1.json";
        }
        if (!file_exists($target)) {
            return null;
        }

        $cacheKey = 'json:' . $target;
        return $this->rememberParsed($cacheKey, $target, static function () use ($target): ?array {
            $raw = @file_get_contents($target);
            if (!is_string($raw) || $raw === '') {
                return null;
            }
            $decoded = json_decode($raw, true);
            return is_array($decoded) ? $decoded : null;
        });
    }

    /**
     * @return mixed
     */
    private function rememberParsed(string $cacheKey, string $path, callable $builder)
    {
        $mtime = ($path !== '' && file_exists($path)) ? (int)@filemtime($path) : 0;
        if (array_key_exists($cacheKey, self::$parsedDataCache) && (self::$parsedDataMtime[$cacheKey] ?? -1) === $mtime) {
            return self::$parsedDataCache[$cacheKey];
        }
        $value = $builder();
        self::$parsedDataCache[$cacheKey] = $value;
        self::$parsedDataMtime[$cacheKey] = $mtime;
        return $value;
    }

    /**
     * Read legacy CSV cache file lines, skipping empty lines and PHP guard tags (`<?php ... ?>`).
     *
     * @return array<int, string>
     */
    private function readLegacyCsvLines(string $path): array
    {
        if ($path === '' || !file_exists($path)) {
            return [];
        }
        $raw = @file_get_contents($path);
        if (!is_string($raw) || $raw === '') {
            return [];
        }
        $lines = preg_split("/\r\n|\r|\n/", $raw);
        if (!is_array($lines)) {
            return [];
        }
        $out = [];
        foreach ($lines as $ln) {
            $trimmed = trim($ln);
            if ($trimmed === '' || strpos($trimmed, '<?') === 0 || $trimmed === '?>') {
                continue;
            }
            $out[] = rtrim($ln, "\r\n");
        }
        return $out;
    }

    /**
     * @param array<int, mixed> $rows
     * @return array<int, array{itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}>
     */
    private function normalizeItemList(array $rows): array
    {
        $out = [];
        foreach ($rows as $row) {
            if (!is_array($row)) {
                continue;
            }
            if (isset($row['itm']) || isset($row['itmk'])) {
                $out[] = $this->normalizeItemTuple([
                    $row['itm'] ?? '',
                    $row['itmk'] ?? '',
                    $row['itme'] ?? 0,
                    $row['itms'] ?? 0,
                    $row['itmsk'] ?? '',
                ]);
            } else {
                $out[] = $this->normalizeItemTuple(array_values($row));
            }
        }
        return $out;
    }

    /**
     * @param array<int, mixed> $cols
     * @return array{itm: string, itmk: string, itme: int|string, itms: int|string, itmsk: string}
     */
    private function normalizeItemTuple(array $cols): array
    {
        $cols = array_pad($cols, 5, '');
        return [
            'itm' => (string)$cols[0],
            'itmk' => (string)$cols[1],
            'itme' => $this->normalizeNumericOrString($cols[2]),
            'itms' => $this->normalizeNumericOrString($cols[3], true),
            'itmsk' => (string)$cols[4],
        ];
    }

    /**
     * Preserve integer values while keeping symbolic strings like `∞` intact.
     *
     * @param mixed $val
     * @return int|string
     */
    private function normalizeNumericOrString($val, bool $allowInfinity = false)
    {
        if (is_int($val)) {
            return $val;
        }
        $str = trim((string)$val);
        if ($allowInfinity && ($str === '∞' || $str === 'INF')) {
            return $str;
        }
        if ($str === '') {
            return 0;
        }
        if (preg_match('/^-?\d+$/', $str)) {
            return (int)$str;
        }
        return $str;
    }

    /**
     * Convert numeric-looking string keys at the top level into integer PHP keys.
     *
     * @param array<mixed, mixed> $arr
     * @return array<int|string, mixed>
     */
    private function rekeyNumericKeys(array $arr): array
    {
        $out = [];
        foreach ($arr as $k => $v) {
            $nk = (is_string($k) && preg_match('/^-?\d+$/', $k)) ? (int)$k : $k;
            $out[$nk] = $v;
        }
        return $out;
    }

    /**
     * Normalize decoded branch dictionaries for a single map ID while preserving exact legacy value types.
     *
     * @param array<mixed, mixed> $branches
     * @return array<int|string, array<string, mixed>>
     */
    private function normalizeMapBranches(array $branches): array
    {
        $out = [];
        foreach ($branches as $bi => $b) {
            if (!is_array($b)) {
                continue;
            }
            $nbi = (is_string($bi) && preg_match('/^-?\d+$/', $bi)) ? (int)$bi : $bi;
            if (isset($b['npc']) && is_array($b['npc'])) {
                $b['npc'] = $this->rekeyNumericKeys($b['npc']);
            }
            if (isset($b['events']) && is_array($b['events'])) {
                $b['events'] = array_values($b['events']);
            }
            if (isset($b['flags']) && is_array($b['flags'])) {
                $b['flags'] = array_values($b['flags']);
            }
            if (isset($b['item']) && is_array($b['item'])) {
                $items = [];
                foreach ($b['item'] as $it) {
                    $items[] = is_array($it) ? array_values($it) : $it;
                }
                $b['item'] = $items;
            }
            $out[$nbi] = $b;
        }
        return $out;
    }
}
