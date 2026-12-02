<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\State;

use NMForce\PHPDTS\Engine\Config\ConfigRepository;

/**
 * Encapsulates a single room's match state, derived map flag lists, config repository, and persistence.
 *
 * Operates in two interchangeable modes:
 * - Isolated mode: backs state in its own internal array so multiple rooms can coexist cleanly.
 * - Bridged mode: via `bindStoreRef($GLOBALS)`, aliases internal storage directly to `$GLOBALS`
 *   with zero copying so legacy global-based code and OO engine code see identical live state.
 */
class RoomContext
{
    /** @var array<int, string> Core room/world globals mirrored when bridging under PHP 8.1+ */
    private const GLOBAL_BRIDGE_KEYS = [
        'groomid', 'gamecfg', 'room_resource_id', 'gtablepre', 'tablepre', 'now',
        'db', 'db_player_structure', 'db_player_structure_types',
        'gamenum', 'gamestate', 'starttime', 'winmode', 'winner',
        'arealist', 'areanum', 'areatime', 'areawarn',
        'validnum', 'alivenum', 'deathnum', 'afktime', 'optime',
        'weather', 'hack', 'hdamage', 'hplayer', 'combonum',
        'mapinfo', 'gamevars', 'noisevars',
        'noisetime', 'noisepls', 'noiseid', 'noiseid2', 'noisemode',
        'hplsinfo', 'deepzones', 'noranddrop_pls', 'norandnpc_pls', 'noesc_pls',
        'plsinfo', 'xyinfo', 'areainfo', 'bg',
    ];

    /** @var array<string, mixed> */
    private array $store = [];

    private ConfigRepository $configRepo;

    private bool $bridgedToGlobals = false;

    private ?GameVarsBag $varsBag = null;

    public function __construct(
        int $groomid = 0,
        int $gamecfg = 1,
        string $gtablepre = 'bra_',
        int $roomResourceId = 0
    ) {
        $tablepre = $groomid > 0 ? ($gtablepre . 's' . $groomid . '_') : $gtablepre;
        $this->store = [
            'groomid' => $groomid,
            'gamecfg' => $gamecfg > 0 ? $gamecfg : 1,
            'room_resource_id' => $roomResourceId > 0 ? $roomResourceId : 0,
            'gtablepre' => $gtablepre,
            'tablepre' => $tablepre,
            'now' => time(),
            'arealist' => [],
            'areanum' => 0,
            'hack' => 0,
            'weather' => 0,
            'gamevars' => [],
            'mapinfo' => [],
            'hplsinfo' => [],
            'deepzones' => [],
            'noranddrop_pls' => [],
            'norandnpc_pls' => [],
            'noesc_pls' => [],
        ];
        $this->configRepo = new ConfigRepository(
            $this->store['gamecfg'],
            $this->store['room_resource_id']
        );
    }

    /**
     * Alias this room's underlying store directly to an external symbol array (e.g. $GLOBALS on PHP < 8.1).
     * Existing keys in $externalStore are preserved untouched.
     */
    public function bindStoreRef(array &$externalStore, bool $isGlobals = false): void
    {
        $this->store = &$externalStore;
        $this->bridgedToGlobals = $isGlobals;
        $this->syncConfigRepoFromStore();
    }

    /**
     * Bridge this RoomContext cleanly to `$GLOBALS` on both PHP 7.4 and PHP 8.1+.
     *
     * On PHP < 8.1 `$GLOBALS` itself is aliasable via `bindStoreRef($GLOBALS, true)`.
     * On PHP 8.1+, `$GLOBALS` cannot be passed by reference as a whole, so each key
     * is bidirectionally aliased (`$GLOBALS[$key] =& $this->store[$key]`).
     */
    public function bindToGlobals(): void
    {
        if (PHP_VERSION_ID < 80100) {
            $this->bindStoreRef($GLOBALS, true);
            return;
        }

        $this->bridgedToGlobals = true;
        foreach (self::GLOBAL_BRIDGE_KEYS as $key) {
            $this->aliasGlobalKey($key);
        }
        $this->syncConfigRepoFromStore();
    }

    private function aliasGlobalKey(string $key): void
    {
        if (!$this->bridgedToGlobals || PHP_VERSION_ID < 80100) {
            return;
        }
        if (array_key_exists($key, $GLOBALS)) {
            $this->store[$key] = &$GLOBALS[$key];
        } else {
            if (!array_key_exists($key, $this->store)) {
                $this->store[$key] = null;
            }
            $GLOBALS[$key] = &$this->store[$key];
        }
    }

    public function &getStoreRef(): array
    {
        return $this->store;
    }

    public function isBridgedToGlobals(): bool
    {
        return $this->bridgedToGlobals;
    }

    public function syncConfigRepoFromStore(): void
    {
        if ($this->bridgedToGlobals && PHP_VERSION_ID >= 80100) {
            foreach (['gamecfg', 'room_resource_id', 'groomid', 'gtablepre', 'tablepre', 'db'] as $syncKey) {
                if (array_key_exists($syncKey, $GLOBALS)) {
                    $this->store[$syncKey] = &$GLOBALS[$syncKey];
                }
            }
        }
        if (isset($this->store['gamecfg'])) {
            $this->configRepo->setGameCfg((int)$this->store['gamecfg']);
        }
        if (isset($this->store['room_resource_id'])) {
            $this->configRepo->setRoomResourceId((int)$this->store['room_resource_id']);
        } else {
            $this->configRepo->setRoomResourceId(0);
        }
    }

    public function getConfigRepo(): ConfigRepository
    {
        $this->syncConfigRepoFromStore();
        return $this->configRepo;
    }

    public function getRoomId(): int
    {
        return (int)($this->store['groomid'] ?? 0);
    }

    public function setRoomId(int $groomid): void
    {
        $this->store['groomid'] = $groomid;
        $gtablepre = $this->getGlobalTablePrefix();
        $this->store['tablepre'] = $groomid > 0 ? ($gtablepre . 's' . $groomid . '_') : $gtablepre;
    }

    public function getGameCfg(): int
    {
        return isset($this->store['gamecfg']) && (int)$this->store['gamecfg'] > 0
            ? (int)$this->store['gamecfg']
            : 1;
    }

    public function setGameCfg(int $gamecfg): void
    {
        $normalized = $gamecfg > 0 ? $gamecfg : 1;
        $this->store['gamecfg'] = $normalized;
        $this->configRepo->setGameCfg($normalized);
    }

    public function getRoomResourceId(): int
    {
        return (int)($this->store['room_resource_id'] ?? 0);
    }

    public function setRoomResourceId(int $roomResourceId): void
    {
        $normalized = $roomResourceId > 0 ? $roomResourceId : 0;
        $this->store['room_resource_id'] = $normalized;
        $this->configRepo->setRoomResourceId($normalized);
    }

    public function getGlobalTablePrefix(): string
    {
        return (string)($this->store['gtablepre'] ?? ($this->store['tablepre'] ?? 'bra_'));
    }

    public function getTablePrefix(): string
    {
        return (string)($this->store['tablepre'] ?? $this->getGlobalTablePrefix());
    }

    public function getNow(): int
    {
        return (int)($this->store['now'] ?? time());
    }

    public function getGameState(): int
    {
        return (int)($this->store['gamestate'] ?? 0);
    }

    public function setGameState(int $gamestate): void
    {
        $this->store['gamestate'] = $gamestate;
    }

    public function getGameNum(): int
    {
        return (int)($this->store['gamenum'] ?? 0);
    }

    public function setGameNum(int $gamenum): void
    {
        $this->store['gamenum'] = $gamenum;
    }

    public function getWeather(): int
    {
        return (int)($this->store['weather'] ?? 0);
    }

    public function setWeather(int $weather): void
    {
        $this->store['weather'] = $weather;
    }

    public function getHack(): int
    {
        return (int)($this->store['hack'] ?? 0);
    }

    public function setHack(int $hack): void
    {
        $this->store['hack'] = $hack;
    }

    public function getAreaList(): array
    {
        return isset($this->store['arealist']) && is_array($this->store['arealist'])
            ? $this->store['arealist']
            : [];
    }

    public function setAreaList(array $arealist): void
    {
        $this->store['arealist'] = $arealist;
    }

    public function getAreaNum(): int
    {
        return (int)($this->store['areanum'] ?? 0);
    }

    public function setAreaNum(int $areanum): void
    {
        $this->store['areanum'] = $areanum;
    }

    public function getMapInfo(): array
    {
        return isset($this->store['mapinfo']) && is_array($this->store['mapinfo'])
            ? $this->store['mapinfo']
            : [];
    }

    public function setMapInfo(array $mapinfo): void
    {
        $this->store['mapinfo'] = $mapinfo;
    }

    public function getGameVars(): array
    {
        return isset($this->store['gamevars']) && is_array($this->store['gamevars'])
            ? $this->store['gamevars']
            : [];
    }

    public function setGameVars(array $gamevars): void
    {
        $this->store['gamevars'] = $gamevars;
    }

    public function getDeepZones(): array
    {
        return isset($this->store['deepzones']) && is_array($this->store['deepzones'])
            ? $this->store['deepzones']
            : [];
    }

    public function getNoRandDropPls(): array
    {
        return isset($this->store['noranddrop_pls']) && is_array($this->store['noranddrop_pls'])
            ? $this->store['noranddrop_pls']
            : [];
    }

    public function getNoRandNpcPls(): array
    {
        return isset($this->store['norandnpc_pls']) && is_array($this->store['norandnpc_pls'])
            ? $this->store['norandnpc_pls']
            : [];
    }

    public function getNoEscPls(): array
    {
        return isset($this->store['noesc_pls']) && is_array($this->store['noesc_pls'])
            ? $this->store['noesc_pls']
            : [];
    }

    public function getPlsNum(): int
    {
        $mapinfo = $this->getMapInfo();
        return isset($mapinfo['plsinfo']) && is_array($mapinfo['plsinfo'])
            ? count($mapinfo['plsinfo'])
            : 0;
    }

    public function get(string $key, $default = null)
    {
        if (array_key_exists($key, $this->store)) {
            return $this->store[$key];
        }
        if ($this->bridgedToGlobals && PHP_VERSION_ID >= 80100 && array_key_exists($key, $GLOBALS)) {
            $this->store[$key] = &$GLOBALS[$key];
            return $this->store[$key];
        }
        return $default;
    }

    public function set(string $key, $value): void
    {
        if ($this->bridgedToGlobals && PHP_VERSION_ID >= 80100 && !array_key_exists($key, $this->store)) {
            if (array_key_exists($key, $GLOBALS)) {
                $this->store[$key] = &$GLOBALS[$key];
            } else {
                $GLOBALS[$key] = &$this->store[$key];
            }
        }
        $this->store[$key] = $value;
    }

    /**
     * Backfill default map flags for legacy matches started prior to map-flag configuration.
     */
    public function migrateMapInfoFlags(array &$mapinfo): bool
    {
        if (!isset($mapinfo['plsinfo'])) {
            return false;
        }
        $mapinfo['flags'] = [];
        foreach ($mapinfo['plsinfo'] as $id => $plsname) {
            if ($id == 0) {
                $mapinfo['flags'][$id] = ['deepzone', 'norandom_drop', 'norandom_npc'];
            } elseif ($id == 32 || $id == 33) {
                $mapinfo['flags'][$id] = ['deepzone'];
            } elseif ($id == 34) {
                $mapinfo['flags'][$id] = ['deepzone', 'norandom_drop', 'norandom_npc', 'noesc_tp'];
            } else {
                $mapinfo['flags'][$id] = [];
            }
        }
        return true;
    }

    /**
     * Derive exclusion lists (`deepzones`, `noranddrop_pls`, `norandnpc_pls`, `noesc_pls`)
     * from `$this->store['mapinfo']['flags']`.
     */
    public function deriveFlagLists(): void
    {
        $this->store['deepzones'] = [];
        $this->store['noranddrop_pls'] = [];
        $this->store['norandnpc_pls'] = [];
        $this->store['noesc_pls'] = [];

        if (empty($this->store['mapinfo']['flags']) || !is_array($this->store['mapinfo']['flags'])) {
            return;
        }

        foreach ($this->store['mapinfo']['flags'] as $fid => $ffl) {
            if (!is_array($ffl)) {
                continue;
            }
            if (in_array('deepzone', $ffl, true)) {
                $this->store['deepzones'][] = $fid;
            }
            if (in_array('norandom_drop', $ffl, true)) {
                $this->store['noranddrop_pls'][] = $fid;
            }
            if (in_array('norandom_npc', $ffl, true)) {
                $this->store['norandnpc_pls'][] = $fid;
            }
            if (in_array('noesc_tp', $ffl, true)) {
                $this->store['noesc_pls'][] = $fid;
            }
        }
    }

    /**
     * Strip static read-only fields (`areainfo`, `xyinfo`, `bg`) from `game.mapinfo` before DB persistence
     * whenever the room has a selected `branch` map and lightweight `map_meta` config is available.
     *
     * @param array<string, mixed> $mapinfo
     * @return array<string, mixed>
     */
    public function dehydrateMapInfoForDb(array $mapinfo): array
    {
        if ($this->getRoomResourceId() > 0 || empty($mapinfo['branch']) || !is_array($mapinfo['branch'])) {
            return $mapinfo;
        }
        if (!$this->getConfigRepo()->hasMapMeta($this->getGameCfg())) {
            return $mapinfo;
        }
        $slim = $mapinfo;
        unset($slim['areainfo'], $slim['xyinfo'], $slim['bg']);
        return $slim;
    }

    /**
     * Re-hydrate stripped static map fields (`areainfo`, `xyinfo`, `bg`) on read using lightweight
     * `map_meta` config (falling back to full `gameresource` for room overrides if needed).
     *
     * @param array<string, mixed> $mapinfo
     */
    public function hydrateMapInfoStaticFields(array &$mapinfo): void
    {
        if (empty($mapinfo['branch']) || !is_array($mapinfo['branch'])) {
            return;
        }
        $needsArea = !isset($mapinfo['areainfo']) || !is_array($mapinfo['areainfo']);
        $needsXy = !isset($mapinfo['xyinfo']) || !is_array($mapinfo['xyinfo']);
        $needsBg = !isset($mapinfo['bg']) || !is_array($mapinfo['bg']);
        if (!$needsArea && !$needsXy && !$needsBg) {
            return;
        }

        $repo = $this->getConfigRepo();
        $cfg = $this->getGameCfg();
        $meta = $this->getRoomResourceId() === 0 && $repo->hasMapMeta($cfg)
            ? $repo->getMapMeta($cfg)
            : ($repo->loadVariables('gameresource', $cfg)['maps'] ?? []);
        if (!is_array($meta) || empty($meta)) {
            return;
        }

        if ($needsArea) {
            $mapinfo['areainfo'] = [];
        }
        if ($needsXy) {
            $mapinfo['xyinfo'] = [];
        }
        if ($needsBg) {
            $mapinfo['bg'] = [];
        }

        foreach ($mapinfo['branch'] as $id => $bid) {
            $branch = $meta[$id][$bid] ?? ($meta[$id][0] ?? null);
            if (!is_array($branch)) {
                continue;
            }
            if ($needsArea && !isset($mapinfo['areainfo'][$id])) {
                $mapinfo['areainfo'][$id] = $branch['areainfo'] ?? '';
            }
            if ($needsXy && !isset($mapinfo['xyinfo'][$id])) {
                $mapinfo['xyinfo'][$id] = $branch['xyinfo'] ?? '';
            }
            if ($needsBg && !isset($mapinfo['bg'][$id])) {
                $mapinfo['bg'][$id] = $branch['bg'] ?? (string)$id;
            }
        }
    }

    /**
     * Load game row from `{$gtablepre}game` for this room and hydrate room state & derived flag lists.
     *
     * @param object|null $db
     * @return array{0: mixed, 1: mixed}
     */
    public function loadFromDb($db = null): array
    {
        $dbConn = $db !== null ? $db : ($this->store['db'] ?? ($GLOBALS['db'] ?? null));
        $gtablepre = $this->getGlobalTablePrefix();
        $groomid = $this->getRoomId();

        $result = $dbConn->query("SELECT * FROM {$gtablepre}game WHERE groomid = {$groomid}");
        $gameinfo = $dbConn->fetch_array($result);
        if (!empty($gameinfo) && is_array($gameinfo)) {
            foreach ($gameinfo as $key => $val) {
                if (!is_int($key)) {
                    $this->store[$key] = $val;
                }
            }
        }

        $rawArealist = isset($gameinfo['arealist']) ? (string)$gameinfo['arealist'] : '';
        $this->store['arealist'] = explode(',', $rawArealist);

        $this->store['gamevars'] = is_string($this->store['gamevars'] ?? null)
            ? json_decode($this->store['gamevars'], true)
            : ($this->store['gamevars'] ?? null);

        $this->store['mapinfo'] = is_string($this->store['mapinfo'] ?? null)
            ? json_decode($this->store['mapinfo'], true)
            : ($this->store['mapinfo'] ?? null);
        if (is_array($this->store['mapinfo'])) {
            $this->hydrateMapInfoStaticFields($this->store['mapinfo']);
        }

        $noisevars = is_string($this->store['noisevars'] ?? null)
            ? json_decode($this->store['noisevars'], true)
            : ($this->store['noisevars'] ?? null);
        $this->store['noisevars'] = $noisevars;
        if (!empty($noisevars) && is_array($noisevars)) {
            foreach ($noisevars as $nkey => $nval) {
                $this->store[$nkey] = $nval;
            }
        }

        if (is_array($this->store['gamevars'])
            && isset($this->store['gamevars']['sanmaact'])
            && isset($this->store['gamevars']['sanmadead'])
        ) {
            unset($this->store['gamevars']['sanmaact']);
        }

        $mapinfo = &$this->store['mapinfo'];

        // Migration: populate $mapinfo['events'] if missing (game started before events refactor)
        if (!empty($mapinfo) && is_array($mapinfo) && !isset($mapinfo['events']) && isset($mapinfo['plsinfo'])) {
            $resVars = $this->getConfigRepo()->loadVariables('gameresource', $this->getGameCfg());
            $maps = $resVars['maps'] ?? [];
            $mapinfo['events'] = [];
            $mapinfo['bg'] = [];
            foreach ($mapinfo['plsinfo'] as $id => $plsname) {
                $mapinfo['events'][$id] = [];
                $mapinfo['bg'][$id] = $id;
                if (isset($maps[$id])) {
                    foreach ($maps[$id] as $branch) {
                        if (isset($branch['plsinfo']) && $branch['plsinfo'] === $plsname && isset($branch['events'])) {
                            $mapinfo['events'][$id] = $branch['events'];
                            if (isset($branch['bg'])) {
                                $mapinfo['bg'][$id] = $branch['bg'];
                            }
                            break;
                        }
                    }
                }
            }
            $gameinfoUpdate = [
                'mapinfo' => addslashes(json_encode($mapinfo, JSON_UNESCAPED_UNICODE)),
            ];
            $dbConn->array_update("{$gtablepre}game", $gameinfoUpdate, "groomid = {$groomid}");
        }

        // Migration: populate $mapinfo['flags'] if missing (game started before map flags refactor)
        if (!empty($mapinfo) && is_array($mapinfo) && !isset($mapinfo['flags']) && isset($mapinfo['plsinfo']) && $this->migrateMapInfoFlags($mapinfo)) {
            $gameinfoUpdate = [
                'mapinfo' => addslashes(json_encode($mapinfo, JSON_UNESCAPED_UNICODE)),
            ];
            $dbConn->array_update("{$gtablepre}game", $gameinfoUpdate, "groomid = {$groomid}");
        }

        $this->deriveFlagLists();

        return [
            $this->store['gamestate'] ?? null,
            $this->store['gamevars'] ?? null,
        ];
    }

    /**
     * Persist match metadata and serialized gamevars/mapinfo to `{$gtablepre}game`.
     *
     * @param object|null $db
     */
    public function saveGameInfo($db = null): void
    {
        if (!isset($this->store['gamenum']) || !isset($this->store['gamestate'])) {
            return;
        }

        $dbConn = $db !== null ? $db : ($this->store['db'] ?? ($GLOBALS['db'] ?? null));
        $gtablepre = $this->getGlobalTablePrefix();
        $tablepre = $this->getTablePrefix();
        $groomid = $this->getRoomId();
        $now = $this->getNow();
        $gamestate = $this->getGameState();

        if ($gamestate > 10) {
            $result = $dbConn->query("SELECT pid FROM {$tablepre}players WHERE type=0");
            $validnum = $dbConn->num_rows($result);
            $result = $dbConn->query("SELECT pid FROM {$tablepre}players WHERE hp>0 AND type=0");
            $alivenum = $dbConn->num_rows($result);
            $result = $dbConn->query("SELECT pid FROM {$tablepre}players WHERE hp<=0 OR state>=10");
            $deathnum = $dbConn->num_rows($result);
        } else {
            $validnum = $alivenum = $deathnum = 0;
        }

        $this->store['validnum'] = $validnum;
        $this->store['alivenum'] = $alivenum;
        $this->store['deathnum'] = $deathnum;

        if (empty($this->store['afktime'])) {
            $this->store['afktime'] = $now;
        }
        if (empty($this->store['optime'])) {
            $this->store['optime'] = $now;
        }

        $arealist = $this->getAreaList();
        $gamevars = $this->store['gamevars'] ?? [];
        $mapinfo = $this->store['mapinfo'] ?? [];
        $persistedMapInfo = is_array($mapinfo) ? $this->dehydrateMapInfoForDb($mapinfo) : $mapinfo;

        $gameinfo = [
            'gamenum' => $this->store['gamenum'],
            'gamestate' => $gamestate,
            'starttime' => $this->store['starttime'] ?? 0,
            'winmode' => $this->store['winmode'] ?? 0,
            'winner' => $this->store['winner'] ?? '',
            'arealist' => implode(',', $arealist),
            'areanum' => $this->store['areanum'] ?? 0,
            'areatime' => $this->store['areatime'] ?? 0,
            'areawarn' => $this->store['areawarn'] ?? 0,
            'validnum' => $validnum,
            'alivenum' => $alivenum,
            'deathnum' => $deathnum,
            'afktime' => $this->store['afktime'],
            'optime' => $this->store['optime'],
            'weather' => $this->store['weather'] ?? 0,
            'gamevars' => addslashes(json_encode($gamevars, JSON_UNESCAPED_UNICODE)),
            'mapinfo' => addslashes(json_encode($persistedMapInfo, JSON_UNESCAPED_UNICODE)),
            'hack' => $this->store['hack'] ?? 0,
            'combonum' => $this->store['combonum'] ?? 0,
        ];

        $dbConn->array_update("{$gtablepre}game", $gameinfo, "groomid = {$groomid}");
    }

    /**
     * Persist highest damage & gunshot/noise metadata (`hdamage`, `hplayer`, `noisevars`).
     *
     * @param object|null $db
     */
    public function saveCombatInfo($db = null): void
    {
        $dbConn = $db !== null ? $db : ($this->store['db'] ?? ($GLOBALS['db'] ?? null));
        $gtablepre = $this->getGlobalTablePrefix();
        $groomid = $this->getRoomId();

        if (empty($this->store['hdamage'])) {
            $this->store['hdamage'] = 0;
        }
        if (empty($this->store['noisetime'])) {
            $this->store['noisetime'] = 0;
        }
        if (empty($this->store['noisepls'])) {
            $this->store['noisepls'] = 0;
        }
        if (empty($this->store['noiseid'])) {
            $this->store['noiseid'] = 0;
        }
        if (empty($this->store['noiseid2'])) {
            $this->store['noiseid2'] = 0;
        }
        if (empty($this->store['noisemode'])) {
            $this->store['noisemode'] = '';
        }

        $noisevarsArr = [
            'noisetime' => $this->store['noisetime'],
            'noisepls' => $this->store['noisepls'],
            'noiseid' => $this->store['noiseid'],
            'noiseid2' => $this->store['noiseid2'],
            'noisemode' => $this->store['noisemode'],
        ];
        $this->store['noisevars'] = json_encode($noisevarsArr, JSON_UNESCAPED_UNICODE);

        $nginfo = [
            'hdamage' => $this->store['hdamage'],
            'hplayer' => $this->store['hplayer'] ?? '',
            'noisevars' => $this->store['noisevars'],
        ];

        $dbConn->array_update("{$gtablepre}game", $nginfo, "groomid = {$groomid}");
    }

    /**
     * Check whether a place ID is currently a restricted area (forbidden zone).
     */
    public function isAreaRestricted(int $pls): bool
    {
        if ($this->getHack()) {
            return false;
        }
        $arealist = $this->getAreaList();
        $areanum = $this->getAreaNum();
        $idx = array_search($pls, $arealist);
        return $idx !== false && $idx <= $areanum;
    }

    /**
     * Return safe (non-restricted) place IDs in arealist order, optionally excluding deepzones.
     */
    public function getSafePlaceList(bool $excludeDeepZones = true): array
    {
        $arealist = $this->getAreaList();
        $areanum = $this->getAreaNum();
        $hack = $this->getHack();
        $deepzones = $this->getDeepZones();

        $r = $hack ? $arealist : array_slice($arealist, $areanum + 1);
        if ($excludeDeepZones) {
            $r = array_diff($r, $deepzones);
        }
        return $r;
    }

    /**
     * Validate movement from `$fromPls` (with hidden-place group `$pgroup`) to `$moveto`.
     * Handles both Quick Mode non-continuous map IDs (`$mapinfo['plsinfo']` keys) and hidden place groups (`$hplsinfo`).
     *
     * @param int         $fromPls
     * @param int         $pgroup
     * @param int|string  $moveto
     * @param string      $errorLog      Appended with user-facing error HTML on failure
     * @param string      $repeatMsg     Message used when $fromPls == $moveto
     */
    public function canMoveTo(
        int $fromPls,
        int $pgroup,
        $moveto,
        string &$errorLog = '',
        string $repeatMsg = "不能重复移动。<br>"
    ): bool {
        if ($fromPls == $moveto && $moveto !== 'main' && is_numeric($moveto)) {
            $errorLog .= $repeatMsg;
            return false;
        }

        $mapinfo = $this->getMapInfo();
        $plsinfo = isset($mapinfo['plsinfo']) && is_array($mapinfo['plsinfo']) ? $mapinfo['plsinfo'] : [];
        $hplsinfo = isset($this->store['hplsinfo']) && is_array($this->store['hplsinfo']) ? $this->store['hplsinfo'] : [];

        if (!isset($plsinfo[$fromPls]) && isset($hplsinfo[$pgroup])) {
            if (!array_key_exists($moveto, $hplsinfo[$pgroup])) {
                $targetLabel = isset($hplsinfo[$pgroup][$moveto]) ? $hplsinfo[$pgroup][$moveto] : '';
                $errorLog .= "地图上没有{$targetLabel}啊？<br>";
                return false;
            }
            return true;
        }

        if ($moveto === 'main' || !is_numeric($moveto) || (int)$moveto < 0 || !array_key_exists($moveto, $plsinfo)) {
            $errorLog .= '请选择正确的移动地点。<br>';
            return false;
        }

        if ($this->isAreaRestricted((int)$moveto)) {
            $errorLog .= $plsinfo[$moveto] . '是禁区，还是离远点吧！<br>';
            return false;
        }

        return true;
    }

    /**
     * Semantic lifecycle facade over room `$gamevars` (`world`, `boss_events`, `counters`).
     */
    public function vars(): GameVarsBag
    {
        if (!isset($this->store['gamevars']) || !is_array($this->store['gamevars'])) {
            $this->store['gamevars'] = [];
        }
        if ($this->varsBag === null) {
            $this->varsBag = new GameVarsBag($this->store['gamevars']);
        } else {
            $this->varsBag->bindRef($this->store['gamevars']);
        }
        return $this->varsBag;
    }
}
