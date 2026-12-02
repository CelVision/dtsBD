<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Gateway;

/**
 * Coordinates active 1Hz room state-machine ticks and WebSocket gateway daemon liveness.
 */
class RoomTimer
{
    /** @var int Default max heartbeat age (seconds) before HTTP fallback resumes */
    public const DEFAULT_MAX_AGE = 4;

    public static function getGameRoot(): string
    {
        return defined('GAME_ROOT') ? GAME_ROOT : (dirname(__DIR__, 3) . '/');
    }

    public static function getHeartbeatPath(): string
    {
        return self::getGameRoot() . './gamedata/ws_gateway.heartbeat.json';
    }

    public static function getPushQueuePath(): string
    {
        return self::getGameRoot() . './gamedata/ws_push_queue.jsonl';
    }

    public static function writeHeartbeat(int $port, int $clientCount = 0, ?int $now = null): void
    {
        $ts = $now !== null ? $now : time();
        $data = [
            'pid' => function_exists('getmypid') ? (int)getmypid() : 0,
            'port' => $port,
            'clients' => $clientCount,
            'time' => $ts,
        ];
        $path = self::getHeartbeatPath();
        @file_put_contents($path, json_encode($data, JSON_UNESCAPED_UNICODE), LOCK_EX);
    }

    public static function clearHeartbeat(): void
    {
        $path = self::getHeartbeatPath();
        if (file_exists($path)) {
            @unlink($path);
        }
    }

    /**
     * Check whether the WebSocket gateway daemon has refreshed its heartbeat recently.
     */
    public static function isDaemonAlive(int $maxAgeSeconds = self::DEFAULT_MAX_AGE, ?int $now = null): bool
    {
        $path = self::getHeartbeatPath();
        if (!file_exists($path)) {
            return false;
        }

        $raw = @file_get_contents($path);
        if (!is_string($raw) || $raw === '') {
            return false;
        }

        $decoded = json_decode($raw, true);
        if (!is_array($decoded) || empty($decoded['time'])) {
            return false;
        }

        $current = $now !== null ? $now : time();
        return ($current - (int)$decoded['time']) <= $maxAgeSeconds;
    }

    /**
     * Advance game state across lobby and active rooms, returning room IDs whose key world state changed.
     *
     * @param object|null $db
     * @return int[]
     */
    public static function tickActiveRooms($db = null, string $gtablepre = ''): array
    {
        $dbConn = $db !== null ? $db : ($GLOBALS['db'] ?? null);
        if ($dbConn === null) {
            return [];
        }

        $prefix = $gtablepre !== ''
            ? $gtablepre
            : (isset($GLOBALS['gtablepre']) ? (string)$GLOBALS['gtablepre'] : 'bra_');

        $moveut = isset($GLOBALS['moveut']) ? (int)$GLOBALS['moveut'] : 8;
        $moveutmin = isset($GLOBALS['moveutmin']) ? (int)$GLOBALS['moveutmin'] : 0;
        $nowTs = time() + $moveut * 3600 + $moveutmin * 60;
        $GLOBALS['now'] = $nowTs;
        list($sec, $min, $hour, $day, $month, $year, $wday) = explode(',', date('s,i,H,j,n,Y,w', $nowTs));
        $GLOBALS['sec'] = $sec;
        $GLOBALS['min'] = $min;
        $GLOBALS['hour'] = $hour;
        $GLOBALS['day'] = $day;
        $GLOBALS['month'] = $month;
        $GLOBALS['year'] = $year;
        $GLOBALS['wday'] = $wday;

        $res = $dbConn->query("SELECT groomid, gamenum, gamestate, areanum, areawarn, alivenum, weather, hack, gamecfg FROM {$prefix}game WHERE groomid = 0 OR gamestate > 0 OR groomnums > 0");
        $rooms = [];
        while ($row = $dbConn->fetch_array($res)) {
            $rooms[] = $row;
        }

        $changedRooms = [];
        foreach ($rooms as $row) {
            $roomId = (int)$row['groomid'];
            $roomCfg = isset($row['gamecfg']) && (int)$row['gamecfg'] > 0 ? (int)$row['gamecfg'] : 1;
            $roomPrefix = $roomId > 0 ? ($prefix . 's' . $roomId . '_') : $prefix;
            $resFile = self::getGameRoot() . "./gamedata/cache/gameresource_room_{$roomId}.php";
            $roomResourceId = ($roomId > 0 && file_exists($resFile)) ? $roomId : 0;

            $GLOBALS['gtablepre'] = $prefix;
            $GLOBALS['groomid'] = $roomId;
            $GLOBALS['tablepre'] = $roomPrefix;
            $GLOBALS['gamecfg'] = $roomCfg;
            $GLOBALS['room_resource_id'] = $roomResourceId;

            $roomCtx = \engine_kernel()->bootRoomFromGlobals();
            $cfgVars = $roomCtx->getConfigRepo()->loadVariables('gamecfg', $roomCfg);
            foreach ($cfgVars as $ck => $cv) {
                $GLOBALS[$ck] = $cv;
            }
            $resVars = $roomCtx->getConfigRepo()->loadVariables('resources', $roomCfg);
            foreach ($resVars as $rk => $rv) {
                $GLOBALS[$rk] = $rv;
            }

            $lockName = $roomId > 0 ? "process_room{$roomId}.lock" : 'process.lock';
            $lockPath = self::getGameRoot() . './gamedata/' . $lockName;
            $plock = @fopen($lockPath, 'ab');
            if ($plock) {
                @flock($plock, LOCK_EX);
            }

            $before = [
                'gamenum' => (int)$row['gamenum'],
                'gamestate' => (int)$row['gamestate'],
                'areanum' => (int)$row['areanum'],
                'areawarn' => (int)$row['areawarn'],
                'alivenum' => (int)$row['alivenum'],
                'weather' => (int)$row['weather'],
                'hack' => (int)$row['hack'],
            ];

            $roomCtx->loadFromDb($dbConn);
            if (function_exists('advance_gamestate')) {
                \advance_gamestate();
            }

            $after = [
                'gamenum' => (int)($GLOBALS['gamenum'] ?? 0),
                'gamestate' => (int)($GLOBALS['gamestate'] ?? 0),
                'areanum' => (int)($GLOBALS['areanum'] ?? 0),
                'areawarn' => (int)($GLOBALS['areawarn'] ?? 0),
                'alivenum' => (int)($GLOBALS['alivenum'] ?? 0),
                'weather' => (int)($GLOBALS['weather'] ?? 0),
                'hack' => (int)($GLOBALS['hack'] ?? 0),
            ];

            if ($plock) {
                @flock($plock, LOCK_UN);
                @fclose($plock);
            }

            if ($before !== $after) {
                $changedRooms[] = $roomId;
            }
        }

        return $changedRooms;
    }
}
