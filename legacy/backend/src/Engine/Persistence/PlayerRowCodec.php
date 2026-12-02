<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Persistence;

/**
 * Dual-mode player persistence codec supporting both legacy 161-col `v3_compat`
 * and normalized 46-col `v4_clean` (`40 scalar columns + 6 JSON columns`) schemas.
 *
 * v4_clean Schema Index (46 columns total):
 * - Scalar Indexed/Hot Columns (40):
 *   pid, type, name, pass, ip, gd, race, sNo, icon, club,
 *   endtime, validtime, deathtime, cmdnum, horizon, action, bid,
 *   hp, mhp, sp, msp, ss, mss, att, def, pgroup, pls, lvl, exp,
 *   money, rp, inf, rage, pose, tactic, killnum, state, teamID, cdtime, skillpoint
 * - JSON Document Columns (6):
 *   1. `clbpara`     : Skills, dialogue, gacha, club37 & elements JSON (`ClbParaBag`)
 *   2. `slots_json`  : 14 equipment/bag slots (70 legacy cols -> `{wep..art, itm0..itm6}`)
 *   3. `nicks_json`  : Title/nick buffers (`{nick, nicks}`)
 *   4. `bag_json`    : Overflow backpack container (`{getitem, itembag, itmnum, itmnumlimit}`)
 *   5. `status_json` : 5 active opaque status counters (`statusa`, `clbstatusa`, `nikstatusa`, `nikstatuse`, `flare`) + `element0..5`
 *   6. `prof_json`   : Weapon proficiencies (`wp..wf`), `skills`, `cdsec`, `cdmsec`, `teamPass`, `teamIcon`
 */
class PlayerRowCodec
{
    public const MODE_V3_COMPAT = 'v3_compat';
    public const MODE_V4_CLEAN = 'v4_clean';

    /** @var array<int, string> 40 scalar SQL columns in v4_clean */
    public const V4_SCALAR_COLUMNS = [
        'pid', 'type', 'name', 'pass', 'ip', 'gd', 'race', 'sNo', 'icon', 'club',
        'endtime', 'validtime', 'deathtime', 'cmdnum', 'horizon', 'action', 'bid',
        'hp', 'mhp', 'sp', 'msp', 'ss', 'mss', 'att', 'def', 'pgroup', 'pls', 'lvl', 'exp',
        'money', 'rp', 'inf', 'rage', 'pose', 'tactic', 'killnum', 'state', 'teamID', 'cdtime', 'skillpoint',
    ];

    /** @var array<int, string> 6 JSON document columns in v4_clean */
    public const V4_JSON_COLUMNS = [
        'clbpara', 'slots_json', 'nicks_json', 'bag_json', 'status_json', 'prof_json',
    ];

    /** @var array<int, string> Equipment slots encoded into slots_json */
    private const EQUIP_SLOTS = ['wep', 'wep2', 'arb', 'arh', 'ara', 'arf', 'art'];

    /** @var array<int, string> Bag slot indices encoded into slots_json */
    private const BAG_SLOT_INDICES = ['0', '1', '2', '3', '4', '5', '6'];

    /** @var array<int, string> */
    private const PROF_FIELDS = ['wp', 'wk', 'wg', 'wc', 'wd', 'wf', 'skills', 'cdsec', 'cdmsec', 'teamPass', 'teamIcon'];

    /** @var array<int, string> */
    private const STATUS_FIELDS = ['statusa', 'clbstatusa', 'nikstatusa', 'nikstatuse', 'flare', 'element0', 'element1', 'element2', 'element3', 'element4', 'element5'];

    /** @var array<string, string> Cached schema modes per physical table name */
    private static array $detectedModes = [];

    /**
     * Inspect row keys to determine whether a fetched database row came from `v4_clean` or `v3_compat`.
     */
    public static function detectModeFromRow(array $row): string
    {
        if (array_key_exists('slots_json', $row) || array_key_exists('status_json', $row) || array_key_exists('prof_json', $row)) {
            return self::MODE_V4_CLEAN;
        }
        return self::MODE_V3_COMPAT;
    }

    /**
     * Probe table columns once (and cache) to detect `v4_clean` vs `v3_compat`.
     *
     * @param mixed $dbConn
     */
    public static function detectTableMode($dbConn, string $tableName): string
    {
        if (isset(self::$detectedModes[$tableName])) {
            return self::$detectedModes[$tableName];
        }
        if (!$dbConn || !is_object($dbConn)) {
            return self::MODE_V3_COMPAT;
        }
        // InMemoryDbDriver operates directly on hydrated rows in RAM
        if (!($dbConn instanceof \dbstuff)) {
            return self::MODE_V3_COMPAT;
        }
        $res = @$dbConn->query("SHOW COLUMNS FROM {$tableName} LIKE 'slots_json'");
        $mode = ($res && $dbConn->num_rows($res) > 0) ? self::MODE_V4_CLEAN : self::MODE_V3_COMPAT;
        self::$detectedModes[$tableName] = $mode;
        return $mode;
    }

    public static function clearDetectedModeCache(?string $tableName = null): void
    {
        if ($tableName === null) {
            self::$detectedModes = [];
        } else {
            unset(self::$detectedModes[$tableName]);
        }
    }

    /**
     * Decode a database row (`v4_clean` or `v3_compat`) into the canonical associative array
     * expected by legacy game code and `ActorState`.
     *
     * @param array<string, mixed> $row
     * @return array<string, mixed>
     */
    public static function decodeRow(array $row): array
    {
        if (self::detectModeFromRow($row) !== self::MODE_V4_CLEAN) {
            return $row;
        }

        $out = [];
        foreach (self::V4_SCALAR_COLUMNS as $col) {
            if (array_key_exists($col, $row)) {
                $out[$col] = $row[$col];
            }
        }
        $out['clbpara'] = $row['clbpara'] ?? '';

        // 1. slots_json -> wep/wep2/arb/arh/ara/arf/art & itm0..6
        $slots = self::decodeJsonField($row['slots_json'] ?? '');
        foreach (self::EQUIP_SLOTS as $s) {
            $entry = isset($slots[$s]) && is_array($slots[$s]) ? $slots[$s] : [];
            $out[$s] = (string)($entry['itm'] ?? '');
            $out[$s . 'k'] = (string)($entry['itmk'] ?? '');
            $out[$s . 'e'] = (int)($entry['itme'] ?? 0);
            $out[$s . 's'] = $entry['itms'] ?? '0';
            $out[$s . 'sk'] = (string)($entry['itmsk'] ?? '');
        }
        foreach (self::BAG_SLOT_INDICES as $idx) {
            $key = 'itm' . $idx;
            $entry = isset($slots[$key]) && is_array($slots[$key]) ? $slots[$key] : [];
            $out['itm' . $idx] = (string)($entry['itm'] ?? '');
            $out['itmk' . $idx] = (string)($entry['itmk'] ?? '');
            $out['itme' . $idx] = (int)($entry['itme'] ?? 0);
            $out['itms' . $idx] = $entry['itms'] ?? '0';
            $out['itmsk' . $idx] = (string)($entry['itmsk'] ?? '');
        }

        // 2. nicks_json -> nick, nicks
        $nicks = self::decodeJsonField($row['nicks_json'] ?? '');
        $out['nick'] = $nicks['nick'] ?? '';
        $out['nicks'] = $nicks['nicks'] ?? '';

        // 3. bag_json -> getitem, itembag, itmnum, itmnumlimit
        $bag = self::decodeJsonField($row['bag_json'] ?? '');
        $out['getitem'] = $bag['getitem'] ?? '';
        $out['itembag'] = $bag['itembag'] ?? '';
        $out['itmnum'] = (int)($bag['itmnum'] ?? 0);
        $out['itmnumlimit'] = (int)($bag['itmnumlimit'] ?? 0);

        // 4. status_json -> statusa, clbstatusa, nikstatusa, nikstatuse, flare, element0..5
        $status = self::decodeJsonField($row['status_json'] ?? '');
        foreach (self::STATUS_FIELDS as $sf) {
            $out[$sf] = (int)($status[$sf] ?? 0);
        }

        // 5. prof_json -> wp..wf, skills, cdsec, cdmsec, teamPass, teamIcon
        $prof = self::decodeJsonField($row['prof_json'] ?? '');
        foreach (self::PROF_FIELDS as $pf) {
            if ($pf === 'teamPass') {
                $out[$pf] = (string)($prof[$pf] ?? '');
            } else {
                $out[$pf] = (int)($prof[$pf] ?? 0);
            }
        }

        return $out;
    }

    /**
     * Encode a canonical legacy player array into the 46-column `v4_clean` structure.
     *
     * @param array<string, mixed> $canonical
     * @param bool                 $jsonAsStrings Encode the 6 JSON columns as UTF-8 JSON strings for SQL persistence
     * @return array<string, mixed>
     */
    public static function encodeToV4(array $canonical, bool $jsonAsStrings = true): array
    {
        $out = [];
        foreach (self::V4_SCALAR_COLUMNS as $col) {
            if (array_key_exists($col, $canonical)) {
                $out[$col] = $canonical[$col];
            }
        }

        $clbVal = $canonical['clbpara'] ?? [];
        $slots = [];
        foreach (self::EQUIP_SLOTS as $s) {
            $slots[$s] = [
                'itm' => (string)($canonical[$s] ?? ''),
                'itmk' => (string)($canonical[$s . 'k'] ?? ''),
                'itme' => (int)($canonical[$s . 'e'] ?? 0),
                'itms' => $canonical[$s . 's'] ?? '0',
                'itmsk' => (string)($canonical[$s . 'sk'] ?? ''),
            ];
        }
        foreach (self::BAG_SLOT_INDICES as $idx) {
            $slots['itm' . $idx] = [
                'itm' => (string)($canonical['itm' . $idx] ?? ''),
                'itmk' => (string)($canonical['itmk' . $idx] ?? ''),
                'itme' => (int)($canonical['itme' . $idx] ?? 0),
                'itms' => $canonical['itms' . $idx] ?? '0',
                'itmsk' => (string)($canonical['itmsk' . $idx] ?? ''),
            ];
        }

        $nicks = [
            'nick' => $canonical['nick'] ?? '',
            'nicks' => $canonical['nicks'] ?? '',
        ];

        $bag = [
            'getitem' => $canonical['getitem'] ?? '',
            'itembag' => $canonical['itembag'] ?? '',
            'itmnum' => (int)($canonical['itmnum'] ?? 0),
            'itmnumlimit' => (int)($canonical['itmnumlimit'] ?? 0),
        ];

        $status = [];
        foreach (self::STATUS_FIELDS as $sf) {
            $status[$sf] = (int)($canonical[$sf] ?? 0);
        }

        $prof = [];
        foreach (self::PROF_FIELDS as $pf) {
            if ($pf === 'teamPass') {
                $prof[$pf] = (string)($canonical[$pf] ?? '');
            } else {
                $prof[$pf] = (int)($canonical[$pf] ?? 0);
            }
        }

        if ($jsonAsStrings) {
            $out['clbpara'] = is_array($clbVal) ? (string)json_encode($clbVal, JSON_UNESCAPED_UNICODE) : (string)$clbVal;
            if ($out['clbpara'] === '') {
                $out['clbpara'] = '[]';
            }
            $out['slots_json'] = (string)json_encode($slots, JSON_UNESCAPED_UNICODE);
            $out['nicks_json'] = (string)json_encode($nicks, JSON_UNESCAPED_UNICODE);
            $out['bag_json'] = (string)json_encode($bag, JSON_UNESCAPED_UNICODE);
            $out['status_json'] = (string)json_encode($status, JSON_UNESCAPED_UNICODE);
            $out['prof_json'] = (string)json_encode($prof, JSON_UNESCAPED_UNICODE);
        } else {
            $out['clbpara'] = is_array($clbVal) ? $clbVal : self::decodeJsonField((string)$clbVal);
            $out['slots_json'] = $slots;
            $out['nicks_json'] = $nicks;
            $out['bag_json'] = $bag;
            $out['status_json'] = $status;
            $out['prof_json'] = $prof;
        }

        return $out;
    }

    /**
     * Map a canonical column-level dirty diff (`['pls' => 2, 'wep' => '刀']`) into minimal `v4_clean` SQL column updates
     * (`['pls' => 2, 'slots_json' => '...']`), preserving Dirty Diff benefits on v4 schemas.
     *
     * @param array<string, mixed> $canonicalDiff
     * @param array<string, mixed> $fullCanonicalRow
     * @return array<string, mixed>
     */
    public static function encodeDiffToV4(array $canonicalDiff, array $fullCanonicalRow): array
    {
        $v4Full = self::encodeToV4($fullCanonicalRow, true);
        $scalarLookup = array_flip(self::V4_SCALAR_COLUMNS);
        $nicksSet = ['nick' => true, 'nicks' => true];
        $bagSet = ['getitem' => true, 'itembag' => true, 'itmnum' => true, 'itmnumlimit' => true];
        $statusSet = array_flip(self::STATUS_FIELDS);
        $profSet = array_flip(self::PROF_FIELDS);

        $v4Diff = [];
        $dirtyBuckets = [];

        foreach ($canonicalDiff as $col => $val) {
            if ($col === 'pid') {
                continue;
            }
            if (isset($scalarLookup[$col])) {
                $v4Diff[$col] = $val;
            } elseif ($col === 'clbpara') {
                $dirtyBuckets['clbpara'] = true;
            } elseif (isset($nicksSet[$col])) {
                $dirtyBuckets['nicks_json'] = true;
            } elseif (isset($bagSet[$col])) {
                $dirtyBuckets['bag_json'] = true;
            } elseif (isset($statusSet[$col])) {
                $dirtyBuckets['status_json'] = true;
            } elseif (isset($profSet[$col])) {
                $dirtyBuckets['prof_json'] = true;
            } elseif (preg_match('/^(wep2?|arb|arh|ara|arf|art)(k|e|s|sk)?$|^itm(k|e|s|sk)?[0-6]$/', (string)$col)) {
                $dirtyBuckets['slots_json'] = true;
            }
        }

        foreach (array_keys($dirtyBuckets) as $bucketCol) {
            if (array_key_exists($bucketCol, $v4Full)) {
                $v4Diff[$bucketCol] = $v4Full[$bucketCol];
            }
        }

        return $v4Diff;
    }

    /**
     * @param mixed $val
     * @return array<string, mixed>
     */
    private static function decodeJsonField($val): array
    {
        if (is_array($val)) {
            return $val;
        }
        if (!is_string($val) || $val === '') {
            return [];
        }
        $decoded = json_decode($val, true);
        return is_array($decoded) ? $decoded : [];
    }
}
