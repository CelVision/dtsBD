<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\State;

use NMForce\PHPDTS\Engine\Kernel\GameKernel;
use NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec;

/**
 * Repository for loading, hydrating, and persisting player and NPC records within a RoomContext.
 */
class ActorRepository
{
    private RoomContext $room;

    /** @var array<string, array<string, string>> Canonical baseline snapshots keyed by `tablepre:pid` */
    private array $baselineSnapshots = [];

    /** @var int Number of columns written in the most recent `save()` call (for telemetry/tests) */
    private int $lastSavedColumnCount = 0;

    public function __construct(RoomContext $room)
    {
        $this->room = $room;
    }

    /**
     * Wrap an associative player row inside an ActorState bound by reference.
     * Note: wrapping in-memory arrays must NOT overwrite persisted DB baselines;
     * baselines are captured strictly at DB fetch/save boundaries (`fetchRow*` / `save`).
     */
    public function hydrate(array &$row): ActorState
    {
        return new ActorState($row);
    }

    /**
     * Fetch a raw hydrated row by actor name & type (returns null when not found).
     *
     * @param object|null $db
     * @return array<string, mixed>|null
     */
    public function fetchRowByName(string $name, int $type = 0, $db = null): ?array
    {
        $dbConn = $db !== null ? $db : ($this->room->get('db') ?? ($GLOBALS['db'] ?? null));
        $tablepre = $this->room->getTablePrefix();
        $result = $dbConn->query("SELECT * FROM {$tablepre}players WHERE name = '$name' AND type = {$type}");
        if (!$dbConn->num_rows($result)) {
            return null;
        }
        $data = $dbConn->fetch_array($result);
        $data = PlayerRowCodec::decodeRow($data);
        if (function_exists('check_player_misc_states')) {
            \check_player_misc_states($data);
        }
        if (isset($data['pid']) && (int)$data['pid'] > 0) {
            $this->recordBaselineSnapshot((int)$data['pid'], $data, $tablepre);
        }
        return $data;
    }

    public function fetchByName(string $name, int $type = 0, $db = null): ?ActorState
    {
        $row = $this->fetchRowByName($name, $type, $db);
        if ($row === null) {
            return null;
        }
        return new ActorState($row);
    }

    /**
     * Fetch a raw hydrated row by pid (returns null when not found).
     *
     * @param object|null $db
     * @return array<string, mixed>|null
     */
    public function fetchRowByPid(int $pid, $db = null): ?array
    {
        $dbConn = $db !== null ? $db : ($this->room->get('db') ?? ($GLOBALS['db'] ?? null));
        $tablepre = $this->room->getTablePrefix();
        $result = $dbConn->query("SELECT * FROM {$tablepre}players WHERE pid = '$pid'");
        if (!$dbConn->num_rows($result)) {
            return null;
        }
        $data = $dbConn->fetch_array($result);
        $data = PlayerRowCodec::decodeRow($data);
        if (function_exists('check_player_misc_states')) {
            \check_player_misc_states($data);
        }
        if (isset($data['pid']) && (int)$data['pid'] > 0) {
            $this->recordBaselineSnapshot((int)$data['pid'], $data, $tablepre);
        }
        return $data;
    }

    public function fetchByPid(int $pid, $db = null): ?ActorState
    {
        $row = $this->fetchRowByPid($pid, $db);
        if ($row === null) {
            return null;
        }
        return new ActorState($row);
    }

    /**
     * Persist an ActorState or associative player array back to `{$tablepre}players` using Column-Level Dirty Diff.
     *
     * @param ActorState|array<string, mixed> $actorOrArray
     * @param object|null                     $db
     */
    public function save($actorOrArray, $db = null): void
    {
        if ($actorOrArray instanceof ActorState) {
            $data = &$actorOrArray->rawRef();
        } elseif (is_array($actorOrArray)) {
            $data = &$actorOrArray;
        } else {
            return;
        }

        if (!isset($data['pid'])) {
            return;
        }

        $pid = (int)$data['pid'];
        $dbConn = $db !== null ? $db : ($this->room->get('db') ?? ($GLOBALS['db'] ?? null));
        $tablepre = $this->room->getTablePrefix();

        $achFile = (defined('GAME_ROOT') ? GAME_ROOT : dirname(__DIR__, 3) . '/') . './include/game/achievement.func.php';
        if (file_exists($achFile)) {
            include_once $achFile;
            if (function_exists('check_misc_achievement_rev')) {
                \check_misc_achievement_rev($data);
            }
        }

        $tableName = "{$tablepre}players";
        $schemaMode = PlayerRowCodec::detectTableMode($dbConn, $tableName);

        if ($schemaMode === PlayerRowCodec::MODE_V4_CLEAN) {
            if (function_exists('reload_equip_items')) {
                \reload_equip_items($data);
            }
            $ndata = $data;
        } elseif (function_exists('player_format_with_db_structure')) {
            $ndata = \player_format_with_db_structure($data);
        } else {
            $ndata = $data;
        }

        $canonicalCurrent = $this->canonicalizeForDiff($data, $ndata);
        $snapKey = $tablepre . ':' . $pid;

        if (isset($this->baselineSnapshots[$snapKey])) {
            $baseline = $this->baselineSnapshots[$snapKey];
            $canonicalDiff = [];
            foreach ($ndata as $col => $formattedVal) {
                if ($col === 'pid') {
                    continue;
                }
                $curCanon = $canonicalCurrent[$col] ?? '';
                if (!array_key_exists($col, $baseline) || $curCanon !== $baseline[$col]) {
                    $canonicalDiff[$col] = $formattedVal;
                }
            }
            if (empty($canonicalDiff)) {
                $this->lastSavedColumnCount = 0;
                return;
            }
            $this->lastSavedColumnCount = count($canonicalDiff);
            if ($schemaMode === PlayerRowCodec::MODE_V4_CLEAN) {
                $mergedCanonical = array_merge($data, ['clbpara' => $data['clbpara'] ?? []]);
                $v4Payload = PlayerRowCodec::encodeDiffToV4($canonicalDiff, $mergedCanonical);
                $v4Escaped = $this->escapeForDb($dbConn, $v4Payload);
                $dbConn->array_update($tableName, $v4Escaped, "pid='$pid'");
            } else {
                $dbConn->array_update($tableName, $canonicalDiff, "pid='$pid'");
            }
        } else {
            if ($schemaMode === PlayerRowCodec::MODE_V4_CLEAN) {
                $v4Full = PlayerRowCodec::encodeToV4($data, true);
                unset($v4Full['pid']);
                $this->lastSavedColumnCount = count($v4Full);
                $v4Escaped = $this->escapeForDb($dbConn, $v4Full);
                $dbConn->array_update($tableName, $v4Escaped, "pid='$pid'");
            } else {
                $this->lastSavedColumnCount = count($ndata);
                $dbConn->array_update($tableName, $ndata, "pid='$pid'");
            }
        }

        $this->baselineSnapshots[$snapKey] = $canonicalCurrent;
    }

    /**
     * Schema-agnostic bulk patch updating matching players across both `v3_compat` and `v4_clean` tables.
     * Eliminates direct SQL writes to folded slot/equip columns (`wep`, `itms0..6`, `artk`, etc.).
     *
     * @param string               $whereSql
     * @param array<string, mixed> $canonicalFields
     * @param object|null          $db
     * @return int Affected player row count
     */
    public function batchPatchWhere(string $whereSql, array $canonicalFields, $db = null): int
    {
        if (empty($canonicalFields)) {
            return 0;
        }
        $dbConn = $db !== null ? $db : ($this->room->get('db') ?? ($GLOBALS['db'] ?? null));
        if ($dbConn === null) {
            return 0;
        }
        $tableName = "{$this->room->getTablePrefix()}players";
        $schemaMode = PlayerRowCodec::detectTableMode($dbConn, $tableName);

        // Fast direct SQL path only on v3_compat or InMemoryDbDriver when caller didn't need JSON packing
        if ($schemaMode !== PlayerRowCodec::MODE_V4_CLEAN) {
            $res = $dbConn->query("SELECT pid FROM {$tableName} WHERE {$whereSql}");
            $pids = [];
            while ($r = $dbConn->fetch_array($res)) {
                if (!is_array($r) || !isset($r['pid'])) {
                    break;
                }
                $pids[] = (int)$r['pid'];
            }
            if (empty($pids)) {
                return 0;
            }
            $escaped = $this->escapeForDb($dbConn, $canonicalFields);
            $dbConn->array_update($tableName, $escaped, $whereSql);
            foreach ($pids as $pid) {
                $this->invalidateSnapshot($pid);
            }
            return count($pids);
        }

        $res = $dbConn->query("SELECT * FROM {$tableName} WHERE {$whereSql}");
        $rows = [];
        while ($r = $dbConn->fetch_array($res)) {
            if (!is_array($r) || !isset($r['pid'])) {
                break;
            }
            $rows[] = PlayerRowCodec::decodeRow($r);
        }
        foreach ($rows as $row) {
            $updated = $row;
            foreach ($canonicalFields as $k => $v) {
                $updated[$k] = $v;
            }
            $v4Diff = PlayerRowCodec::encodeDiffToV4($canonicalFields, $updated);
            if (!empty($v4Diff)) {
                $v4Escaped = $this->escapeForDb($dbConn, $v4Diff);
                $dbConn->array_update($tableName, $v4Escaped, "pid='" . (int)$row['pid'] . "'");
            }
            $this->invalidateSnapshot((int)$row['pid']);
        }
        return count($rows);
    }

    /**
     * @param mixed                $dbConn
     * @param array<string, mixed> $row
     * @return array<string, mixed>
     */
    private function escapeForDb($dbConn, array $row): array
    {
        if (!($dbConn instanceof \dbstuff)) {
            return $row;
        }
        $out = [];
        foreach ($row as $k => $v) {
            if (is_array($v)) {
                $v = (string)json_encode($v, JSON_UNESCAPED_UNICODE);
            }
            if (is_bool($v)) {
                $out[$k] = $v ? 1 : 0;
            } elseif (is_null($v)) {
                $out[$k] = '';
            } elseif (is_int($v) || is_float($v)) {
                $out[$k] = $v;
            } else {
                $out[$k] = addslashes((string)$v);
            }
        }
        return $out;
    }

    public function getLastSavedColumnCount(): int
    {
        return $this->lastSavedColumnCount;
    }

    public function invalidateSnapshot(?int $pid = null): void
    {
        if ($pid === null) {
            $this->baselineSnapshots = [];
            return;
        }
        $tablepre = $this->room->getTablePrefix();
        unset($this->baselineSnapshots[$tablepre . ':' . $pid]);
    }

    private function recordBaselineSnapshot(int $pid, array $rawRow, ?string $tablepre = null): void
    {
        $prefix = $tablepre !== null ? $tablepre : $this->room->getTablePrefix();
        $this->baselineSnapshots[$prefix . ':' . $pid] = $this->canonicalizeForDiff($rawRow, $rawRow);
    }

    /**
     * Build an unslashed canonical string map across keys in `$ndata` + `$rawRow` for deterministic diffing.
     *
     * @return array<string, string>
     */
    private function canonicalizeForDiff(array $rawRow, array $formattedRow): array
    {
        $canon = [];
        foreach ($formattedRow as $k => $v) {
            if (array_key_exists($k, $rawRow) && is_array($rawRow[$k])) {
                $canon[(string)$k] = (string)json_encode($rawRow[$k], JSON_UNESCAPED_UNICODE);
            } elseif (is_array($v)) {
                $canon[(string)$k] = (string)json_encode($v, JSON_UNESCAPED_UNICODE);
            } elseif (is_bool($v)) {
                $canon[(string)$k] = $v ? '1' : '0';
            } elseif (is_null($v)) {
                $canon[(string)$k] = '';
            } else {
                $canon[(string)$k] = (string)$v;
            }
        }
        return $canon;
    }

    /**
     * Fetch, format, and mark processed all pending passive logs (`{$tablepre}log` where `prcsd = 0`) for `$pid`.
     *
     * @param int         $pid
     * @param object|null $db
     * @return array{html: string, entries: array<int, array<string, mixed>>}
     */
    public function drainPendingLogs(int $pid, $db = null): array
    {
        if ($pid <= 0) {
            return ['html' => '', 'entries' => []];
        }

        $dbConn = $db !== null ? $db : ($this->room->get('db') ?? ($GLOBALS['db'] ?? null));
        if ($dbConn === null) {
            return ['html' => '', 'entries' => []];
        }

        $tablepre = $this->room->getTablePrefix();
        $result = $dbConn->query("SELECT lid,time,log,type FROM {$tablepre}log WHERE toid = '$pid' AND prcsd = 0 ORDER BY time,lid");
        $html = '';
        $entries = [];
        $lids = [];

        while ($row = $dbConn->fetch_array($result)) {
            $lid = (int)$row['lid'];
            $time = (int)$row['time'];
            $logMsg = (string)$row['log'];
            $formatted = date('H:i:s', $time) . '，' . $logMsg . '<br />';
            $html .= $formatted;
            $lids[] = $lid;
            $entries[] = [
                'lid' => $lid,
                'time' => $time,
                'type' => isset($row['type']) ? (string)$row['type'] : '',
                'log' => $logMsg,
                'formatted' => $formatted,
            ];
        }

        if (!empty($lids)) {
            $idList = '(' . implode(',', $lids) . ')';
            $dbConn->query("UPDATE {$tablepre}log SET prcsd=1 WHERE toid = '$pid' AND lid IN {$idList}");
            GameKernel::instance()->events()->emitEvent(
                'actor.passive_log',
                'actor',
                [
                    'count' => count($entries),
                    'lids' => $lids,
                    'html' => $html,
                ],
                $pid,
                $this->room->getRoomId()
            );
        }

        return [
            'html' => $html,
            'entries' => $entries,
        ];
    }
}
