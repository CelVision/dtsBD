<?php

namespace NMForce\PHPDTS\Engine\Battle;

use NMForce\PHPDTS\Engine\Battle\Contract\InitRoomPayload;
use NMForce\PHPDTS\Engine\Battle\Contract\SettleMatchPayload;
use NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec;

/**
 * In-memory authoritative state container for a single active room (M4.2).
 *
 * Holds the room's game row, players (PC + NPC), mapitems, maptraps, and logs
 * in RAM with dirty-row tracking for batched incremental MySQL persistence.
 */
class RoomInstance
{
    /** @var int */
    private $roomId;

    /** @var int */
    private $gameCfg;

    /** @var int */
    private $roomResourceId;

    /** @var string */
    private $globalTablePrefix;

    /** @var string */
    private $tablePrefix;

    /** @var array */
    private $gameRow = array();

    /** @var array<int, array> */
    private $players = array();

    /** @var array<int, array> */
    private $mapItems = array();

    /** @var array<int, array> */
    private $mapTraps = array();

    /** @var array<int, array> */
    private $logs = array();

    /** @var array<int, array<int, bool>> Secondary index: pls => [pid => true] */
    private $playersByPls = array();

    /** @var array<int, array<int, bool>> Secondary index: pls => [iid => true] */
    private $mapItemsByPls = array();

    /** @var array<int, array<int, bool>> Secondary index: pls => [tid => true] */
    private $mapTrapsByPls = array();

    /** @var int */
    private $nextPid = 1;

    /** @var int */
    private $nextIid = 1;

    /** @var int */
    private $nextTid = 1;

    /** @var int */
    private $nextLid = 1;

    /** @var bool */
    private $gameDirty = false;

    /** @var bool */
    private $gameRowPersisted = false;

    /** @var array<int, bool> */
    private $persistedPids = array();

    /** @var array<int, bool> */
    private $persistedIids = array();

    /** @var array<int, bool> */
    private $persistedTids = array();

    /** @var array<int, bool> */
    private $persistedLids = array();

    /** @var array<string, mixed> */
    private $persistedGameSnapshot = array();

    /** @var array<int, array<string, mixed>> */
    private $persistedPlayerSnapshots = array();

    /** @var array<int, array<string, mixed>> */
    private $persistedMapItemSnapshots = array();

    /** @var array<int, array<string, mixed>> */
    private $persistedMapTrapSnapshots = array();

    /** @var array<int, array<string, mixed>> */
    private $persistedLogSnapshots = array();

    /** @var array<int, bool> */
    private $dirtyPlayers = array();

    /** @var array<int, bool> */
    private $deletedPlayers = array();

    /** @var array<int, bool> */
    private $dirtyMapItems = array();

    /** @var array<int, bool> */
    private $deletedMapItems = array();

    /** @var array<int, bool> */
    private $dirtyMapTraps = array();

    /** @var array<int, bool> */
    private $deletedMapTraps = array();

    /** @var array<int, bool> */
    private $dirtyLogs = array();

    /** @var array<int, bool> */
    private $deletedLogs = array();

    /** @var int */
    private $lastFlushAt = 0;

    /** @var int */
    private $lastActivityAt = 0;

    /** @var int */
    private $commandCount = 0;

    /** @var int */
    private $flushCount = 0;

    public function __construct(
        int $roomId,
        int $gameCfg,
        int $roomResourceId,
        string $globalTablePrefix,
        string $tablePrefix
    ) {
        $this->roomId = $roomId;
        $this->gameCfg = $gameCfg > 0 ? $gameCfg : 1;
        $this->roomResourceId = $roomResourceId >= 0 ? $roomResourceId : $roomId;
        $this->globalTablePrefix = $globalTablePrefix;
        $this->tablePrefix = $tablePrefix;
        $this->lastActivityAt = time();
        $this->lastFlushAt = time();
    }

    public static function fromInitPayload(InitRoomPayload $payload): self
    {
        $meta = $payload->getMeta();
        $gtablepre = isset($meta['globalTablePrefix']) ? (string)$meta['globalTablePrefix'] : 'acbra3_';
        $tablepre = isset($meta['tablePrefix']) ? (string)$meta['tablePrefix'] : $gtablepre . ($payload->getRoomId() > 0 ? 's' . $payload->getRoomId() . '_' : '');

        $instance = new self(
            $payload->getRoomId(),
            $payload->getGameCfg(),
            $payload->getRoomResourceId(),
            $gtablepre,
            $tablepre
        );
        $instance->hydrate(
            $payload->getGameRow(),
            $payload->getPlayers(),
            $payload->getMapItems(),
            $payload->getMapTraps(),
            $payload->getPendingLogs(),
            !empty($meta['fromPersistence'])
        );
        return $instance;
    }

    /**
     * Load a complete room snapshot from MySQL ($realDb) into memory.
     *
     * @param mixed $realDb
     */
    public static function fromDb(
        $realDb,
        int $roomId,
        string $globalTablePrefix,
        string $tablePrefix,
        int $roomResourceId = -1
    ): ?self {
        if (!$realDb || !is_object($realDb)) {
            return null;
        }
        $resGame = $realDb->query("SELECT * FROM {$globalTablePrefix}game WHERE groomid = {$roomId}");
        $gameRow = $realDb->fetch_array($resGame);
        if (!is_array($gameRow) || empty($gameRow)) {
            return null;
        }

        $players = array();
        $resPlayers = $realDb->query("SELECT * FROM {$tablePrefix}players");
        if ($resPlayers) {
            while ($row = $realDb->fetch_array($resPlayers)) {
                $players[] = PlayerRowCodec::decodeRow($row);
            }
        }

        $mapItems = array();
        $resItems = $realDb->query("SELECT * FROM {$tablePrefix}mapitem");
        if ($resItems) {
            while ($row = $realDb->fetch_array($resItems)) {
                $mapItems[] = $row;
            }
        }

        $mapTraps = array();
        $resTraps = $realDb->query("SELECT * FROM {$tablePrefix}maptrap");
        if ($resTraps) {
            while ($row = $realDb->fetch_array($resTraps)) {
                $mapTraps[] = $row;
            }
        }

        $pendingLogs = array();
        $resLogs = $realDb->query("SELECT * FROM {$tablePrefix}log WHERE prcsd = 0");
        if ($resLogs) {
            while ($row = $realDb->fetch_array($resLogs)) {
                $pendingLogs[] = $row;
            }
        }

        $payload = InitRoomPayload::fromRoomData(
            $roomId,
            $gameRow,
            $players,
            $mapItems,
            $mapTraps,
            $pendingLogs,
            array(
                'globalTablePrefix' => $globalTablePrefix,
                'tablePrefix' => $tablePrefix,
                'roomResourceId' => $roomResourceId >= 0 ? $roomResourceId : $roomId,
                'fromPersistence' => true,
            )
        );
        return self::fromInitPayload($payload);
    }

    /**
     * Reload state from persistent DB after an external writer (HTTP command or RoomTimer) modified the DB.
     *
     * @param mixed $realDb
     */
    public function reloadFromDb($realDb): bool
    {
        if (!$realDb || !is_object($realDb)) {
            return false;
        }
        $fresh = self::fromDb($realDb, $this->roomId, $this->globalTablePrefix, $this->tablePrefix, $this->roomResourceId);
        if ($fresh === null) {
            return false;
        }
        $this->gameCfg = $fresh->gameCfg;
        $this->gameRow = $fresh->gameRow;
        $this->players = $fresh->players;
        $this->mapItems = $fresh->mapItems;
        $this->mapTraps = $fresh->mapTraps;
        $this->logs = $fresh->logs;
        $this->playersByPls = $fresh->playersByPls;
        $this->mapItemsByPls = $fresh->mapItemsByPls;
        $this->mapTrapsByPls = $fresh->mapTrapsByPls;
        $this->nextPid = $fresh->nextPid;
        $this->nextIid = $fresh->nextIid;
        $this->nextTid = $fresh->nextTid;
        $this->nextLid = $fresh->nextLid;
        $this->gameRowPersisted = true;
        $this->persistedPids = $fresh->persistedPids;
        $this->persistedIids = $fresh->persistedIids;
        $this->persistedTids = $fresh->persistedTids;
        $this->persistedLids = $fresh->persistedLids;
        $this->persistedGameSnapshot = $fresh->persistedGameSnapshot;
        $this->persistedPlayerSnapshots = $fresh->persistedPlayerSnapshots;
        $this->persistedMapItemSnapshots = $fresh->persistedMapItemSnapshots;
        $this->persistedMapTrapSnapshots = $fresh->persistedMapTrapSnapshots;
        $this->persistedLogSnapshots = $fresh->persistedLogSnapshots;
        $this->clearDirtyFlags();
        return true;
    }

    public function hydrate(
        array $gameRow,
        array $players,
        array $mapItems,
        array $mapTraps,
        array $logs,
        bool $persisted = false
    ): void {
        $this->gameRow = $gameRow;
        if (!isset($this->gameRow['groomid'])) {
            $this->gameRow['groomid'] = $this->roomId;
        }
        if (isset($this->gameRow['gamecfg'])) {
            $this->gameCfg = max(1, (int)$this->gameRow['gamecfg']);
        }
        $this->gameRowPersisted = $persisted;
        $this->persistedGameSnapshot = $persisted ? $this->cloneRowSnapshot($this->gameRow) : array();

        $this->players = array();
        $this->playersByPls = array();
        $this->persistedPids = array();
        $this->persistedPlayerSnapshots = array();
        $maxPid = 0;
        foreach ($players as $row) {
            if (!is_array($row)) {
                continue;
            }
            $pid = isset($row['pid']) ? (int)$row['pid'] : 0;
            if ($pid <= 0) {
                $pid = $maxPid + 1;
                $row['pid'] = $pid;
            }
            if ($pid > $maxPid) {
                $maxPid = $pid;
            }
            $this->players[$pid] = $row;
            $pls = isset($row['pls']) ? (int)$row['pls'] : 0;
            $this->playersByPls[$pls][$pid] = true;
            if ($persisted) {
                $this->persistedPids[$pid] = true;
                $this->persistedPlayerSnapshots[$pid] = $this->cloneRowSnapshot($row);
            }
        }
        $this->nextPid = $maxPid + 1;

        $this->mapItems = array();
        $this->mapItemsByPls = array();
        $this->persistedIids = array();
        $this->persistedMapItemSnapshots = array();
        $maxIid = 0;
        foreach ($mapItems as $row) {
            if (!is_array($row)) {
                continue;
            }
            $iid = isset($row['iid']) ? (int)$row['iid'] : 0;
            if ($iid <= 0) {
                $iid = $maxIid + 1;
                $row['iid'] = $iid;
            }
            if ($iid > $maxIid) {
                $maxIid = $iid;
            }
            $this->mapItems[$iid] = $row;
            $pls = isset($row['pls']) ? (int)$row['pls'] : 0;
            $this->mapItemsByPls[$pls][$iid] = true;
            if ($persisted) {
                $this->persistedIids[$iid] = true;
                $this->persistedMapItemSnapshots[$iid] = $this->cloneRowSnapshot($row);
            }
        }
        $this->nextIid = $maxIid + 1;

        $this->mapTraps = array();
        $this->mapTrapsByPls = array();
        $this->persistedTids = array();
        $this->persistedMapTrapSnapshots = array();
        $maxTid = 0;
        foreach ($mapTraps as $row) {
            if (!is_array($row)) {
                continue;
            }
            $tid = isset($row['tid']) ? (int)$row['tid'] : 0;
            if ($tid <= 0) {
                $tid = $maxTid + 1;
                $row['tid'] = $tid;
            }
            if ($tid > $maxTid) {
                $maxTid = $tid;
            }
            $this->mapTraps[$tid] = $row;
            $pls = isset($row['pls']) ? (int)$row['pls'] : 0;
            $this->mapTrapsByPls[$pls][$tid] = true;
            if ($persisted) {
                $this->persistedTids[$tid] = true;
                $this->persistedMapTrapSnapshots[$tid] = $this->cloneRowSnapshot($row);
            }
        }
        $this->nextTid = $maxTid + 1;

        $this->logs = array();
        $this->persistedLids = array();
        $this->persistedLogSnapshots = array();
        $maxLid = 0;
        foreach ($logs as $row) {
            if (!is_array($row)) {
                continue;
            }
            $lid = isset($row['lid']) ? (int)$row['lid'] : 0;
            if ($lid <= 0) {
                $lid = $maxLid + 1;
                $row['lid'] = $lid;
            }
            if (!isset($row['prcsd'])) {
                $row['prcsd'] = 0;
            }
            if ($lid > $maxLid) {
                $maxLid = $lid;
            }
            $this->logs[$lid] = $row;
            if ($persisted) {
                $this->persistedLids[$lid] = true;
                $this->persistedLogSnapshots[$lid] = $this->cloneRowSnapshot($row);
            }
        }
        $this->nextLid = $maxLid + 1;

        $this->clearDirtyFlags();
    }

    public function getRoomId(): int
    {
        return $this->roomId;
    }

    public function getGameCfg(): int
    {
        return $this->gameCfg;
    }

    public function getRoomResourceId(): int
    {
        return $this->roomResourceId;
    }

    public function getGlobalTablePrefix(): string
    {
        return $this->globalTablePrefix;
    }

    public function getTablePrefix(): string
    {
        return $this->tablePrefix;
    }

    public function getGameRow(): array
    {
        return $this->gameRow;
    }

    public function updateGameRow(array $fields, bool $markDirty = true): void
    {
        foreach ($fields as $k => $v) {
            $this->gameRow[$k] = $v;
        }
        if (isset($this->gameRow['gamecfg'])) {
            $this->gameCfg = max(1, (int)$this->gameRow['gamecfg']);
        }
        if ($markDirty) {
            $this->gameDirty = true;
        }
        $this->touchActivity();
    }

    public function getAllPlayers(): array
    {
        return $this->players;
    }

    /**
     * @return array<int, array<string, mixed>>
     */
    public function getPlayersByPls(int $pls): array
    {
        if (empty($this->playersByPls[$pls])) {
            return array();
        }
        $rows = array();
        foreach (array_keys($this->playersByPls[$pls]) as $pid) {
            if (isset($this->players[$pid])) {
                $rows[] = $this->players[$pid];
            }
        }
        return $rows;
    }

    public function getPlayerByPid(int $pid): ?array
    {
        return isset($this->players[$pid]) ? $this->players[$pid] : null;
    }

    public function getPlayerByName(string $name, ?int $type = 0): ?array
    {
        foreach ($this->players as $row) {
            if ((string)(isset($row['name']) ? $row['name'] : '') === $name) {
                if ($type === null || (int)(isset($row['type']) ? $row['type'] : 0) === $type) {
                    return $row;
                }
            }
        }
        return null;
    }

    public function upsertPlayer(array $row, bool $markDirty = true): int
    {
        $pid = isset($row['pid']) ? (int)$row['pid'] : 0;
        if ($pid <= 0) {
            $pid = $this->nextPid++;
            $row['pid'] = $pid;
        } elseif ($pid >= $this->nextPid) {
            $this->nextPid = $pid + 1;
        }
        if (isset($this->players[$pid])) {
            $oldPls = isset($this->players[$pid]['pls']) ? (int)$this->players[$pid]['pls'] : 0;
            unset($this->playersByPls[$oldPls][$pid]);
        }
        $newPls = isset($row['pls']) ? (int)$row['pls'] : 0;
        $this->playersByPls[$newPls][$pid] = true;
        $this->players[$pid] = $row;
        unset($this->deletedPlayers[$pid]);
        if ($markDirty) {
            $this->dirtyPlayers[$pid] = true;
        }
        $this->touchActivity();
        return $pid;
    }

    public function deletePlayerByPid(int $pid, bool $markDirty = true): bool
    {
        if (!isset($this->players[$pid])) {
            return false;
        }
        $oldPls = isset($this->players[$pid]['pls']) ? (int)$this->players[$pid]['pls'] : 0;
        unset($this->playersByPls[$oldPls][$pid]);
        unset($this->players[$pid]);
        unset($this->dirtyPlayers[$pid]);
        if ($markDirty && isset($this->persistedPids[$pid])) {
            $this->deletedPlayers[$pid] = true;
        }
        $this->touchActivity();
        return true;
    }

    public function getAllMapItems(): array
    {
        return $this->mapItems;
    }

    /**
     * @return array<int, array<string, mixed>>
     */
    public function getMapItemsByPls(int $pls): array
    {
        if (empty($this->mapItemsByPls[$pls])) {
            return array();
        }
        $rows = array();
        foreach (array_keys($this->mapItemsByPls[$pls]) as $iid) {
            if (isset($this->mapItems[$iid])) {
                $rows[] = $this->mapItems[$iid];
            }
        }
        return $rows;
    }

    public function getMapItemByIid(int $iid): ?array
    {
        return isset($this->mapItems[$iid]) ? $this->mapItems[$iid] : null;
    }

    public function insertMapItem(array $row, bool $markDirty = true): int
    {
        $iid = isset($row['iid']) ? (int)$row['iid'] : 0;
        if ($iid <= 0) {
            $iid = $this->nextIid++;
            $row['iid'] = $iid;
        } elseif ($iid >= $this->nextIid) {
            $this->nextIid = $iid + 1;
        }
        if (isset($this->mapItems[$iid])) {
            $oldPls = isset($this->mapItems[$iid]['pls']) ? (int)$this->mapItems[$iid]['pls'] : 0;
            unset($this->mapItemsByPls[$oldPls][$iid]);
        }
        $newPls = isset($row['pls']) ? (int)$row['pls'] : 0;
        $this->mapItemsByPls[$newPls][$iid] = true;
        $this->mapItems[$iid] = $row;
        unset($this->deletedMapItems[$iid]);
        if ($markDirty) {
            $this->dirtyMapItems[$iid] = true;
        }
        $this->touchActivity();
        return $iid;
    }

    public function upsertMapItem(array $row, bool $markDirty = true): int
    {
        return $this->insertMapItem($row, $markDirty);
    }

    public function deleteMapItemByIid(int $iid, bool $markDirty = true): bool
    {
        if (!isset($this->mapItems[$iid])) {
            return false;
        }
        $oldPls = isset($this->mapItems[$iid]['pls']) ? (int)$this->mapItems[$iid]['pls'] : 0;
        unset($this->mapItemsByPls[$oldPls][$iid]);
        unset($this->mapItems[$iid]);
        unset($this->dirtyMapItems[$iid]);
        if ($markDirty && isset($this->persistedIids[$iid])) {
            $this->deletedMapItems[$iid] = true;
        }
        $this->touchActivity();
        return true;
    }

    public function getAllMapTraps(): array
    {
        return $this->mapTraps;
    }

    /**
     * @return array<int, array<string, mixed>>
     */
    public function getMapTrapsByPls(int $pls): array
    {
        if (empty($this->mapTrapsByPls[$pls])) {
            return array();
        }
        $rows = array();
        foreach (array_keys($this->mapTrapsByPls[$pls]) as $tid) {
            if (isset($this->mapTraps[$tid])) {
                $rows[] = $this->mapTraps[$tid];
            }
        }
        return $rows;
    }

    public function getMapTrapByTid(int $tid): ?array
    {
        return isset($this->mapTraps[$tid]) ? $this->mapTraps[$tid] : null;
    }

    public function insertMapTrap(array $row, bool $markDirty = true): int
    {
        $tid = isset($row['tid']) ? (int)$row['tid'] : 0;
        if ($tid <= 0) {
            $tid = $this->nextTid++;
            $row['tid'] = $tid;
        } elseif ($tid >= $this->nextTid) {
            $this->nextTid = $tid + 1;
        }
        if (isset($this->mapTraps[$tid])) {
            $oldPls = isset($this->mapTraps[$tid]['pls']) ? (int)$this->mapTraps[$tid]['pls'] : 0;
            unset($this->mapTrapsByPls[$oldPls][$tid]);
        }
        $newPls = isset($row['pls']) ? (int)$row['pls'] : 0;
        $this->mapTrapsByPls[$newPls][$tid] = true;
        $this->mapTraps[$tid] = $row;
        unset($this->deletedMapTraps[$tid]);
        if ($markDirty) {
            $this->dirtyMapTraps[$tid] = true;
        }
        $this->touchActivity();
        return $tid;
    }

    public function upsertMapTrap(array $row, bool $markDirty = true): int
    {
        return $this->insertMapTrap($row, $markDirty);
    }

    public function deleteMapTrapByTid(int $tid, bool $markDirty = true): bool
    {
        if (!isset($this->mapTraps[$tid])) {
            return false;
        }
        $oldPls = isset($this->mapTraps[$tid]['pls']) ? (int)$this->mapTraps[$tid]['pls'] : 0;
        unset($this->mapTrapsByPls[$oldPls][$tid]);
        unset($this->mapTraps[$tid]);
        unset($this->dirtyMapTraps[$tid]);
        if ($markDirty && isset($this->persistedTids[$tid])) {
            $this->deletedMapTraps[$tid] = true;
        }
        $this->touchActivity();
        return true;
    }

    public function getLogs(): array
    {
        return $this->logs;
    }

    public function insertLog(array $row, bool $markDirty = true): int
    {
        $lid = isset($row['lid']) ? (int)$row['lid'] : 0;
        if ($lid <= 0) {
            $lid = $this->nextLid++;
            $row['lid'] = $lid;
        } elseif ($lid >= $this->nextLid) {
            $this->nextLid = $lid + 1;
        }
        if (!isset($row['prcsd'])) {
            $row['prcsd'] = 0;
        }
        $this->logs[$lid] = $row;
        unset($this->deletedLogs[$lid]);
        if ($markDirty) {
            $this->dirtyLogs[$lid] = true;
        }
        $this->touchActivity();
        return $lid;
    }

    public function upsertLog(array $row, bool $markDirty = true): int
    {
        return $this->insertLog($row, $markDirty);
    }

    public function deleteLogByLid(int $lid, bool $markDirty = true): bool
    {
        if (!isset($this->logs[$lid])) {
            return false;
        }
        unset($this->logs[$lid]);
        unset($this->dirtyLogs[$lid]);
        if ($markDirty && isset($this->persistedLids[$lid])) {
            $this->deletedLogs[$lid] = true;
        }
        $this->touchActivity();
        return true;
    }

    public function isDirty(): bool
    {
        return $this->gameDirty
            || !empty($this->dirtyPlayers)
            || !empty($this->deletedPlayers)
            || !empty($this->dirtyMapItems)
            || !empty($this->deletedMapItems)
            || !empty($this->dirtyMapTraps)
            || !empty($this->deletedMapTraps)
            || !empty($this->dirtyLogs)
            || !empty($this->deletedLogs);
    }

    public function getDirtyStats(): array
    {
        return array(
            'roomId' => $this->roomId,
            'isDirty' => $this->isDirty(),
            'gameDirty' => $this->gameDirty,
            'dirtyPlayers' => count($this->dirtyPlayers),
            'deletedPlayers' => count($this->deletedPlayers),
            'dirtyMapItems' => count($this->dirtyMapItems),
            'deletedMapItems' => count($this->deletedMapItems),
            'dirtyMapTraps' => count($this->dirtyMapTraps),
            'deletedMapTraps' => count($this->deletedMapTraps),
            'dirtyLogs' => count($this->dirtyLogs),
            'deletedLogs' => count($this->deletedLogs),
            'commandCount' => $this->commandCount,
            'flushCount' => $this->flushCount,
            'lastFlushAt' => $this->lastFlushAt,
            'lastActivityAt' => $this->lastActivityAt,
        );
    }

    /**
     * Flush only dirty/deleted state changes back to persistent MySQL ($realDb).
     *
     * @param mixed $realDb
     * @return array Summary counts of persisted changes
     */
    public function flushDirtySnapshot($realDb): array
    {
        $summary = array(
            'roomId' => $this->roomId,
            'flushed' => false,
            'gameUpdated' => false,
            'gameColumnsUpdated' => 0,
            'playersUpserted' => 0,
            'playerColumnsUpdated' => 0,
            'playersDeleted' => 0,
            'mapItemsUpserted' => 0,
            'mapItemsDeleted' => 0,
            'mapTrapsUpserted' => 0,
            'mapTrapsDeleted' => 0,
            'logsUpserted' => 0,
            'logsDeleted' => 0,
        );
        if (!$this->isDirty() || !$realDb || !is_object($realDb)) {
            $this->lastFlushAt = time();
            return $summary;
        }

        // 1. Flush game row (column-level diff when previously persisted)
        if ($this->gameDirty && !empty($this->gameRow)) {
            if ($this->gameRowPersisted) {
                $diffRaw = !empty($this->persistedGameSnapshot)
                    ? $this->computeRowDiff($this->gameRow, $this->persistedGameSnapshot, 'groomid')
                    : $this->gameRow;
                unset($diffRaw['groomid']);
                if (!empty($diffRaw)) {
                    $row = $this->escapeRowForDb($realDb, $diffRaw);
                    $realDb->array_update("{$this->globalTablePrefix}game", $row, "groomid = {$this->roomId}");
                    $summary['gameUpdated'] = true;
                    $summary['gameColumnsUpdated'] = count($row);
                }
            } else {
                $fullRow = $this->escapeRowForDb($realDb, $this->gameRow);
                $realDb->array_insert("{$this->globalTablePrefix}game", $fullRow, 1, 'groomid');
                $this->gameRowPersisted = true;
                $summary['gameUpdated'] = true;
                $summary['gameColumnsUpdated'] = count($fullRow);
            }
            $this->persistedGameSnapshot = $this->cloneRowSnapshot($this->gameRow);
            $this->gameDirty = false;
        }

        // 2. Flush players (column-level diff on updates)
        $playerColsUpdated = 0;
        $summary['playersUpserted'] = $this->flushTableUpserts(
            $realDb,
            "{$this->tablePrefix}players",
            'pid',
            $this->players,
            $this->dirtyPlayers,
            $this->persistedPids,
            $this->persistedPlayerSnapshots,
            $playerColsUpdated
        );
        $summary['playerColumnsUpdated'] = $playerColsUpdated;
        $summary['playersDeleted'] = $this->flushTableDeletes(
            $realDb,
            "{$this->tablePrefix}players",
            'pid',
            $this->deletedPlayers,
            $this->persistedPids,
            $this->persistedPlayerSnapshots
        );

        // 3. Flush mapitems
        $summary['mapItemsUpserted'] = $this->flushTableUpserts(
            $realDb,
            "{$this->tablePrefix}mapitem",
            'iid',
            $this->mapItems,
            $this->dirtyMapItems,
            $this->persistedIids,
            $this->persistedMapItemSnapshots
        );
        $summary['mapItemsDeleted'] = $this->flushTableDeletes(
            $realDb,
            "{$this->tablePrefix}mapitem",
            'iid',
            $this->deletedMapItems,
            $this->persistedIids,
            $this->persistedMapItemSnapshots
        );

        // 4. Flush maptraps
        $summary['mapTrapsUpserted'] = $this->flushTableUpserts(
            $realDb,
            "{$this->tablePrefix}maptrap",
            'tid',
            $this->mapTraps,
            $this->dirtyMapTraps,
            $this->persistedTids,
            $this->persistedMapTrapSnapshots
        );
        $summary['mapTrapsDeleted'] = $this->flushTableDeletes(
            $realDb,
            "{$this->tablePrefix}maptrap",
            'tid',
            $this->deletedMapTraps,
            $this->persistedTids,
            $this->persistedMapTrapSnapshots
        );

        // 5. Flush logs
        $summary['logsUpserted'] = $this->flushTableUpserts(
            $realDb,
            "{$this->tablePrefix}log",
            'lid',
            $this->logs,
            $this->dirtyLogs,
            $this->persistedLids,
            $this->persistedLogSnapshots
        );
        $summary['logsDeleted'] = $this->flushTableDeletes(
            $realDb,
            "{$this->tablePrefix}log",
            'lid',
            $this->deletedLogs,
            $this->persistedLids,
            $this->persistedLogSnapshots
        );

        // Prune already-processed logs from RAM once safely persisted
        foreach ($this->logs as $lid => $lrow) {
            if (!empty($lrow['prcsd']) && empty($this->dirtyLogs[$lid])) {
                unset($this->logs[$lid], $this->persistedLogSnapshots[$lid]);
            }
        }

        $summary['flushed'] = true;
        $this->flushCount++;
        $this->lastFlushAt = time();
        return $summary;
    }

    /**
     * Build M4.1 InitRoomPayload from current memory state.
     */
    public function toInitPayload(): InitRoomPayload
    {
        return InitRoomPayload::fromRoomData(
            $this->roomId,
            $this->gameRow,
            array_values($this->players),
            array_values($this->mapItems),
            array_values($this->mapTraps),
            array_values($this->logs),
            array(
                'globalTablePrefix' => $this->globalTablePrefix,
                'tablePrefix' => $this->tablePrefix,
                'roomResourceId' => $this->roomResourceId,
                'fromPersistence' => $this->gameRowPersisted,
            )
        );
    }

    /**
     * Build M4.1 SettleMatchPayload from current memory state.
     */
    public function toSettleMatchPayload(): SettleMatchPayload
    {
        $g = $this->gameRow;
        $winner = isset($g['winner']) ? (string)$g['winner'] : '';
        $summaries = array();
        foreach ($this->players as $p) {
            if ((int)(isset($p['type']) ? $p['type'] : 0) !== 0) {
                continue;
            }
            $name = isset($p['name']) ? (string)$p['name'] : '';
            $hp = isset($p['hp']) ? (int)$p['hp'] : 0;
            $summaries[] = array(
                'pid' => isset($p['pid']) ? (int)$p['pid'] : 0,
                'name' => $name,
                'club' => isset($p['club']) ? (int)$p['club'] : 0,
                'lvl' => isset($p['lvl']) ? (int)$p['lvl'] : 1,
                'hp' => $hp,
                'mhp' => isset($p['mhp']) ? (int)$p['mhp'] : 0,
                'killnum' => isset($p['killnum']) ? (int)$p['killnum'] : 0,
                'state' => isset($p['state']) ? (int)$p['state'] : 0,
                'endtime' => isset($p['endtime']) ? (int)$p['endtime'] : 0,
                'wep' => isset($p['wep']) ? (string)$p['wep'] : '',
                'survived' => $hp > 0 && ((int)(isset($p['state']) ? $p['state'] : 0)) < 10,
                'isWinner' => ($winner !== '' && $winner === $name),
            );
        }

        return new SettleMatchPayload(
            $this->roomId,
            isset($g['gamenum']) ? (int)$g['gamenum'] : 0,
            isset($g['gamestate']) ? (int)$g['gamestate'] : 0,
            isset($g['winmode']) ? (int)$g['winmode'] : 0,
            $winner,
            isset($g['starttime']) ? (int)$g['starttime'] : 0,
            isset($g['endtime']) ? (int)$g['endtime'] : 0,
            isset($g['validnum']) ? (int)$g['validnum'] : 0,
            isset($g['alivenum']) ? (int)$g['alivenum'] : 0,
            isset($g['deathnum']) ? (int)$g['deathnum'] : 0,
            $g,
            $summaries,
            $this->getDirtyStats(),
            time()
        );
    }

    public function recordCommandExecuted(): void
    {
        $this->commandCount++;
        $this->touchActivity();
    }

    public function touchActivity(): void
    {
        $this->lastActivityAt = time();
    }

    public function getLastFlushAt(): int
    {
        return $this->lastFlushAt;
    }

    public function getLastActivityAt(): int
    {
        return $this->lastActivityAt;
    }

    public function getCommandCount(): int
    {
        return $this->commandCount;
    }

    private function clearDirtyFlags(): void
    {
        $this->gameDirty = false;
        $this->dirtyPlayers = array();
        $this->deletedPlayers = array();
        $this->dirtyMapItems = array();
        $this->deletedMapItems = array();
        $this->dirtyMapTraps = array();
        $this->deletedMapTraps = array();
        $this->dirtyLogs = array();
        $this->deletedLogs = array();
    }

    /**
     * @param mixed $realDb
     */
    private function flushTableUpserts(
        $realDb,
        string $tableName,
        string $pkCol,
        array &$rows,
        array &$dirtyMap,
        array &$persistedMap,
        ?array &$persistedSnapshots = null,
        int &$columnsUpdated = 0
    ): int {
        if (empty($dirtyMap)) {
            return 0;
        }
        $isV4PlayerTable = ($pkCol === 'pid' && PlayerRowCodec::detectTableMode($realDb, $tableName) === PlayerRowCodec::MODE_V4_CLEAN);
        $count = 0;
        foreach (array_keys($dirtyMap) as $id) {
            if (!isset($rows[$id])) {
                unset($dirtyMap[$id]);
                continue;
            }
            if (isset($persistedMap[$id])) {
                $baseRow = ($persistedSnapshots !== null && isset($persistedSnapshots[$id]))
                    ? $this->computeRowDiff($rows[$id], $persistedSnapshots[$id], $pkCol)
                    : $rows[$id];
                unset($baseRow[$pkCol]);
                if (empty($baseRow)) {
                    unset($dirtyMap[$id]);
                    continue;
                }
                $writeRaw = $isV4PlayerTable ? PlayerRowCodec::encodeDiffToV4($baseRow, $rows[$id]) : $baseRow;
                if (empty($writeRaw)) {
                    unset($dirtyMap[$id]);
                    continue;
                }
                $upd = $this->escapeRowForDb($realDb, $writeRaw);
                $realDb->array_update($tableName, $upd, "{$pkCol} = " . (int)$id);
                $columnsUpdated += count($upd);
            } else {
                $writeRaw = $isV4PlayerTable ? PlayerRowCodec::encodeToV4($rows[$id], true) : $rows[$id];
                $row = $this->escapeRowForDb($realDb, $writeRaw);
                $realDb->array_insert($tableName, $row, 1, $pkCol);
                $persistedMap[$id] = true;
                $columnsUpdated += count($row);
            }
            if ($persistedSnapshots !== null) {
                $persistedSnapshots[$id] = $this->cloneRowSnapshot($rows[$id]);
            }
            unset($dirtyMap[$id]);
            $count++;
        }
        return $count;
    }

    /**
     * Compute column-level dirty diff comparing current row values against last persisted snapshot.
     *
     * @return array<string, mixed>
     */
    private function computeRowDiff(array $current, array $snapshot, string $pkCol): array
    {
        $diff = array();
        foreach ($current as $col => $val) {
            if ($col === $pkCol) {
                continue;
            }
            if (!array_key_exists($col, $snapshot)) {
                $diff[$col] = $val;
                continue;
            }
            if ($this->normalizeValueForDiff($val) !== $this->normalizeValueForDiff($snapshot[$col])) {
                $diff[$col] = $val;
            }
        }
        return $diff;
    }

    /**
     * @param mixed $val
     */
    private function normalizeValueForDiff($val): string
    {
        if (is_array($val)) {
            return (string)json_encode($val, JSON_UNESCAPED_UNICODE);
        }
        if (is_bool($val)) {
            return $val ? '1' : '0';
        }
        if (is_null($val)) {
            return '';
        }
        return (string)$val;
    }

    /**
     * Deep-clone a row by value so external PHP references (`extract($pdata, EXTR_REFS)`)
     * cannot silently mutate the persisted baseline snapshot.
     */
    private function cloneRowSnapshot(array $row): array
    {
        $copy = array();
        foreach ($row as $k => $v) {
            if (is_array($v)) {
                $copy[$k] = $this->cloneRowSnapshot($v);
            } else {
                $copy[$k] = $v;
            }
        }
        return $copy;
    }

    /**
     * dbstuff interpolates values directly into SQL single-quoted literals;
     * escape string columns when persisting to real dbstuff, while leaving
     * plain array-based unit-test mocks untouched.
     *
     * @param mixed $realDb
     */
    private function escapeRowForDb($realDb, array $row): array
    {
        if (!($realDb instanceof \dbstuff)) {
            return $row;
        }
        $escaped = array();
        foreach ($row as $k => $v) {
            if (is_array($v)) {
                $v = json_encode($v, JSON_UNESCAPED_UNICODE);
            }
            if (is_bool($v)) {
                $escaped[$k] = $v ? 1 : 0;
            } elseif (is_null($v)) {
                $escaped[$k] = '';
            } elseif (is_int($v) || is_float($v)) {
                $escaped[$k] = $v;
            } else {
                $escaped[$k] = addslashes((string)$v);
            }
        }
        return $escaped;
    }

    /**
     * @param mixed $realDb
     */
    private function flushTableDeletes(
        $realDb,
        string $tableName,
        string $pkCol,
        array &$deletedMap,
        array &$persistedMap,
        ?array &$persistedSnapshots = null
    ): int {
        if (empty($deletedMap)) {
            return 0;
        }
        $ids = array();
        foreach (array_keys($deletedMap) as $id) {
            $ids[] = (int)$id;
            unset($deletedMap[$id]);
            unset($persistedMap[$id]);
            if ($persistedSnapshots !== null) {
                unset($persistedSnapshots[$id]);
            }
        }
        if (!empty($ids)) {
            $idList = implode(',', $ids);
            $realDb->query("DELETE FROM {$tableName} WHERE {$pkCol} IN ({$idList})");
        }
        return count($ids);
    }
}
