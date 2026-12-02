<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Gateway;

use NMForce\PHPDTS\Engine\Adapter\JsonProtocolAdapter;
use NMForce\PHPDTS\Engine\Battle\BattleActionRunner;
use NMForce\PHPDTS\Engine\Battle\BattleCommandQueue;
use NMForce\PHPDTS\Engine\Battle\InMemoryDbDriver;
use NMForce\PHPDTS\Engine\Battle\RoomInstance;
use NMForce\PHPDTS\Engine\Kernel\GameKernel;

/**
 * Native PHP 7.4 non-blocking RFC 6455 WebSocket gateway with 1Hz RoomTimer,
 * in-memory room settlement queue, and push-queue fan-out.
 */
class WsServer
{
    private string $host;
    private int $port;
    private string $secret;
    private bool $enableRoomTimer;

    /** @var resource|null */
    private $serverSocket = null;

    /** @var array<int, array<string, mixed>> */
    private array $clients = [];

    /** @var array<int, RoomInstance> */
    private array $roomInstances = [];

    /** @var array<int, InMemoryDbDriver> */
    private array $roomDrivers = [];

    /** @var array<int, BattleCommandQueue> */
    private array $roomQueues = [];

    private ?BattleActionRunner $actionRunner = null;

    private float $lastTimerTickAt = 0.0;
    private float $lastDbPingAt = 0.0;
    private float $lastFlushAt = 0.0;
    private bool $running = false;

    public function __construct(
        string $host = '127.0.0.1',
        int $port = 2346,
        string $secret = 'phpdts_ws_secret',
        bool $enableRoomTimer = true
    ) {
        $this->host = $host;
        $this->port = $port;
        $this->secret = $secret;
        $this->enableRoomTimer = $enableRoomTimer;
    }

    /**
     * Enqueue a push hint for the running WS daemon (no-op when daemon heartbeat is absent).
     *
     * @param array<string, mixed> $event
     */
    public static function enqueuePush(array $event): void
    {
        if (!RoomTimer::isDaemonAlive()) {
            return;
        }
        $path = RoomTimer::getPushQueuePath();
        $line = json_encode($event, JSON_UNESCAPED_UNICODE) . "\n";
        $fp = @fopen($path, 'ab');
        if ($fp) {
            if (@flock($fp, LOCK_EX)) {
                @fwrite($fp, $line);
                @fflush($fp);
                @flock($fp, LOCK_UN);
            }
            @fclose($fp);
        }
    }

    public static function notifyActor(int $pid, int $roomId = 0, string $reason = 'passive_log'): void
    {
        if ($pid <= 0) {
            return;
        }
        self::enqueuePush([
            'scope' => 'actor',
            'pid' => $pid,
            'roomId' => $roomId,
            'reason' => $reason,
            'time' => time(),
        ]);
    }

    /**
     * @param array<string, mixed> $extra
     */
    public static function notifyRoom(int $roomId, string $reason = 'room_state', array $extra = []): void
    {
        $payload = array_merge([
            'scope' => 'room',
            'roomId' => $roomId,
            'reason' => $reason,
            'time' => time(),
        ], $extra);
        self::enqueuePush($payload);
    }

    public function start(): void
    {
        $addr = "tcp://{$this->host}:{$this->port}";
        $socket = @stream_socket_server($addr, $errno, $errstr);
        if (!$socket) {
            throw new \RuntimeException("Failed to bind WebSocket server on {$addr}: [{$errno}] {$errstr}");
        }
        stream_set_blocking($socket, false);
        $this->serverSocket = $socket;
        $this->lastTimerTickAt = microtime(true);
        $this->lastDbPingAt = microtime(true);
        $this->lastFlushAt = microtime(true);
        $this->actionRunner = new BattleActionRunner(RoomTimer::getGameRoot());
        $this->running = true;
        RoomTimer::writeHeartbeat($this->port, 0);
    }

    public function stop(): void
    {
        $this->running = false;
        $this->flushAllDirtyRooms();
        foreach (array_keys($this->clients) as $cid) {
            $this->closeClient($cid, false);
        }
        if ($this->serverSocket !== null) {
            @fclose($this->serverSocket);
            $this->serverSocket = null;
        }
        RoomTimer::clearHeartbeat();
    }

    public function registerRoomInstance(RoomInstance $instance, ?InMemoryDbDriver $driver = null): void
    {
        $roomId = $instance->getRoomId();
        $this->roomInstances[$roomId] = $instance;
        $this->roomDrivers[$roomId] = $driver !== null ? $driver : new InMemoryDbDriver($instance, $GLOBALS['db'] ?? null);
        if (!isset($this->roomQueues[$roomId])) {
            $this->roomQueues[$roomId] = new BattleCommandQueue($roomId);
        }
    }

    public function getOrLoadRoomInstance(int $roomId): ?RoomInstance
    {
        if (isset($this->roomInstances[$roomId])) {
            return $this->roomInstances[$roomId];
        }
        $realDb = $GLOBALS['db'] ?? null;
        if ($realDb === null) {
            return null;
        }
        $gtablepre = isset($GLOBALS['gtablepre']) ? (string)$GLOBALS['gtablepre'] : 'bra_';
        $tablepre = $roomId > 0 ? ($gtablepre . 's' . $roomId . '_') : $gtablepre;
        $resFile = RoomTimer::getGameRoot() . "./gamedata/cache/gameresource_room_{$roomId}.php";
        $roomResId = ($roomId > 0 && file_exists($resFile)) ? $roomId : 0;

        $instance = RoomInstance::fromDb($realDb, $roomId, $gtablepre, $tablepre, $roomResId);
        if ($instance === null) {
            return null;
        }
        $this->registerRoomInstance($instance, new InMemoryDbDriver($instance, $realDb));
        return $instance;
    }

    /**
     * Flush dirty changes from all hosted in-memory rooms to persistent DB.
     *
     * @return array<int, array>
     */
    public function flushAllDirtyRooms(): array
    {
        $realDb = $GLOBALS['db'] ?? null;
        if ($realDb === null) {
            return [];
        }
        $results = [];
        foreach ($this->roomInstances as $roomId => $instance) {
            if ($instance->isDirty()) {
                $this->ensureDbAlive();
                $results[$roomId] = $instance->flushDirtySnapshot($GLOBALS['db'] ?? $realDb);
            }
        }
        return $results;
    }

    public function getBoundPort(): int
    {
        if ($this->serverSocket !== null) {
            $name = @stream_socket_get_name($this->serverSocket, false);
            if (is_string($name) && strpos($name, ':') !== false) {
                $parts = explode(':', $name);
                return (int)end($parts);
            }
        }
        return $this->port;
    }

    public function getClientCount(): int
    {
        return count($this->clients);
    }

    public function run(int $maxTicks = 0): void
    {
        if ($this->serverSocket === null) {
            $this->start();
        }

        $ticks = 0;
        while ($this->running) {
            $this->step(0.2);
            $ticks++;
            if ($maxTicks > 0 && $ticks >= $maxTicks) {
                break;
            }
        }
    }

    /**
     * Execute one non-blocking I/O + queue + 1Hz timer cycle.
     */
    public function step(float $timeoutSec = 0.2): void
    {
        if ($this->serverSocket === null) {
            return;
        }

        $read = [$this->serverSocket];
        foreach ($this->clients as $client) {
            $read[] = $client['socket'];
        }

        $write = null;
        $except = null;
        $sec = (int)floor($timeoutSec);
        $usec = (int)(($timeoutSec - $sec) * 1000000);

        $ready = @stream_select($read, $write, $except, $sec, $usec);
        if ($ready !== false && $ready > 0) {
            foreach ($read as $sock) {
                if ($sock === $this->serverSocket) {
                    $conn = @stream_socket_accept($this->serverSocket, 0);
                    if ($conn) {
                        stream_set_blocking($conn, false);
                        $cid = (int)$conn;
                        $this->clients[$cid] = [
                            'socket' => $conn,
                            'handshake' => false,
                            'buffer' => '',
                            'user' => '',
                            'roomId' => 0,
                            'pid' => 0,
                            'digest' => '',
                            'lastActive' => time(),
                        ];
                    }
                } else {
                    $cid = (int)$sock;
                    if (!isset($this->clients[$cid])) {
                        continue;
                    }
                    $chunk = @fread($sock, 65536);
                    if ($chunk === false || $chunk === '') {
                        if (@feof($sock)) {
                            $this->closeClient($cid, false);
                        }
                        continue;
                    }
                    $this->handleClientData($cid, $chunk);
                }
            }
        }

        $this->drainPushQueue();

        $nowFloat = microtime(true);
        if (($nowFloat - $this->lastDbPingAt) >= 30.0) {
            $this->ensureDbAlive();
            $this->lastDbPingAt = $nowFloat;
        }

        if (($nowFloat - $this->lastFlushAt) >= 5.0) {
            $this->lastFlushAt = $nowFloat;
            $this->flushAllDirtyRooms();
        }

        if (($nowFloat - $this->lastTimerTickAt) >= 1.0) {
            $this->lastTimerTickAt = $nowFloat;
            RoomTimer::writeHeartbeat($this->getBoundPort(), count($this->clients));
            if ($this->enableRoomTimer) {
                $this->ensureDbAlive();
                $this->flushAllDirtyRooms();
                $changedRooms = RoomTimer::tickActiveRooms();
                foreach ($changedRooms as $roomId) {
                    if (isset($this->roomInstances[$roomId])) {
                        $this->roomInstances[$roomId]->reloadFromDb($GLOBALS['db'] ?? null);
                    }
                    $this->pushRoomPulse($roomId, 'world_tick');
                }
            }
        }
    }

    private function handleClientData(int $cid, string $chunk): void
    {
        if (!isset($this->clients[$cid])) {
            return;
        }

        $this->clients[$cid]['buffer'] .= $chunk;
        $this->clients[$cid]['lastActive'] = time();

        if (!$this->clients[$cid]['handshake']) {
            $buf = $this->clients[$cid]['buffer'];
            $headerEnd = strpos($buf, "\r\n\r\n");
            if ($headerEnd === false) {
                if (strlen($buf) > 16384) {
                    $this->closeClient($cid, false);
                }
                return;
            }

            $rawHeader = substr($buf, 0, $headerEnd + 4);
            $this->clients[$cid]['buffer'] = substr($buf, $headerEnd + 4);
            $req = WsFrameCodec::parseHttpUpgradeRequest($rawHeader);
            if ($req === null) {
                @fwrite($this->clients[$cid]['socket'], "HTTP/1.1 400 Bad Request\r\nConnection: close\r\n\r\n");
                $this->closeClient($cid, false);
                return;
            }

            $token = isset($req['query']['token']) ? (string)$req['query']['token'] : '';
            $claims = TokenAuth::verify($token, $this->secret);
            if ($claims === null) {
                @fwrite($this->clients[$cid]['socket'], "HTTP/1.1 401 Unauthorized\r\nConnection: close\r\n\r\n");
                $this->closeClient($cid, false);
                return;
            }

            $pureJson = (isset($req['query']['protocol']) && strtolower((string)$req['query']['protocol']) === 'phpdts.v2')
                || !empty($req['query']['no_html']);

            $this->clients[$cid]['handshake'] = true;
            $this->clients[$cid]['user'] = $claims['user'];
            $this->clients[$cid]['roomId'] = $claims['roomId'];
            $this->clients[$cid]['pid'] = $claims['pid'];
            $this->clients[$cid]['pureJson'] = $pureJson;

            $resp = WsFrameCodec::buildHandshakeResponse($req['secKey']);
            @fwrite($this->clients[$cid]['socket'], $resp);
            $this->sendJson($cid, [
                'type' => 'welcome',
                'protocol' => $pureJson ? 'phpdts.v2' : 'legacy',
                'user' => $claims['user'],
                'roomId' => $claims['roomId'],
                'pid' => $claims['pid'],
            ]);

            if ($this->clients[$cid]['buffer'] === '') {
                return;
            }
        }

        $frames = WsFrameCodec::decodeFrames($this->clients[$cid]['buffer']);
        foreach ($frames as $frame) {
            $opcode = $frame['opcode'];
            $payload = $frame['payload'];
            if ($opcode === WsFrameCodec::OPCODE_CLOSE) {
                $this->closeClient($cid, true);
                return;
            }
            if ($opcode === WsFrameCodec::OPCODE_PING) {
                $this->sendRaw($cid, WsFrameCodec::encodeFrame($payload, WsFrameCodec::OPCODE_PONG));
                continue;
            }
            if ($opcode === WsFrameCodec::OPCODE_TEXT) {
                $msg = json_decode($payload, true);
                if (!is_array($msg) || empty($msg['type'])) {
                    continue;
                }
                if ($msg['type'] === 'ping') {
                    $this->sendJson($cid, [
                        'type' => 'pong',
                        'time' => time(),
                        'ts' => isset($msg['ts']) ? $msg['ts'] : 0,
                    ]);
                } elseif ($msg['type'] === 'ack_digest') {
                    if (isset($msg['digest'])) {
                        $this->clients[$cid]['digest'] = (string)$msg['digest'];
                    }
                } elseif ($msg['type'] === 'sync') {
                    if (isset($msg['digest'])) {
                        $this->clients[$cid]['digest'] = (string)$msg['digest'];
                    }
                    $this->pushClientPulse($cid, 'sync');
                } elseif ($msg['type'] === 'cmd') {
                    $params = isset($msg['params']) && is_array($msg['params']) ? $msg['params'] : [];
                    $reqId = isset($msg['reqId']) ? (string)$msg['reqId'] : '';
                    $this->handleClientCommand($cid, $params, $reqId);
                } elseif ($msg['type'] === 'chat') {
                    $this->handleClientChat($cid, $msg);
                }
            }
        }
    }

    /**
     * Dispatch a WebSocket command into the room's single-queue lock-free RAM executor.
     *
     * @param int                  $cid
     * @param array<string, mixed> $params
     * @param string               $reqId
     */
    private function handleClientCommand(int $cid, array $params, string $reqId): void
    {
        if (!isset($this->clients[$cid]) || !$this->clients[$cid]['handshake']) {
            return;
        }
        $user = (string)$this->clients[$cid]['user'];
        $roomId = (int)$this->clients[$cid]['roomId'];
        if ($user === '') {
            $this->sendJson($cid, [
                'type' => 'cmd_result',
                'reqId' => $reqId,
                'ok' => false,
                'error' => 'unauthenticated',
            ]);
            return;
        }

        $roomInst = $this->getOrLoadRoomInstance($roomId);
        if ($roomInst === null) {
            $this->sendJson($cid, [
                'type' => 'cmd_result',
                'reqId' => $reqId,
                'ok' => false,
                'error' => 'room_unavailable',
            ]);
            return;
        }

        $queue = $this->roomQueues[$roomId];
        $driver = $this->roomDrivers[$roomId];
        if ($this->actionRunner === null) {
            $this->actionRunner = new BattleActionRunner(RoomTimer::getGameRoot());
        }
        $runner = $this->actionRunner;

        $isPureJson = !empty($this->clients[$cid]['pureJson']) || !empty($params['no_html']);
        $queue->enqueue($user, $params, $reqId, [
            'cid' => $cid,
            'pid' => (int)$this->clients[$cid]['pid'],
            'pureJson' => $isPureJson,
        ]);

        $outcomes = $queue->drain(static function (array $task) use ($runner, $roomInst, $driver): array {
            $wantPure = !empty($task['meta']['pureJson']);
            return $runner->execute(
                $roomInst,
                $driver,
                (string)$task['playerName'],
                $task['params'],
                [
                    'requestId' => (string)$task['requestId'],
                    'no_html' => $wantPure,
                    'view_model' => true,
                ]
            );
        });

        foreach ($outcomes as $outcome) {
            $task = $outcome['task'];
            $res = $outcome['result'];
            $taskCid = isset($task['meta']['cid']) ? (int)$task['meta']['cid'] : $cid;

            if (isset($this->clients[$taskCid])) {
                $digest = isset($res['digest']) ? (string)$res['digest'] : '';
                if ($digest !== '') {
                    $this->clients[$taskCid]['digest'] = $digest;
                }
                $wantPure = !empty($task['meta']['pureJson']);
                $payload = [
                    'type' => 'cmd_result',
                    'reqId' => (string)$task['requestId'],
                    'ok' => !empty($res['ok']),
                    'roomId' => $roomId,
                    'gamedata' => $wantPure ? [] : (isset($res['gamedata']) ? $res['gamedata'] : []),
                    'envelope' => isset($res['envelope']) ? $res['envelope'] : null,
                    'digest' => $digest,
                    'metrics' => isset($res['metrics']) ? $res['metrics'] : [],
                ];
                $this->sendJson($taskCid, $payload);
            }

            if (isset($res['gamestate']) && (int)$res['gamestate'] === 0 && isset($GLOBALS['db'])) {
                $roomInst->flushDirtySnapshot($GLOBALS['db']);
            }

            $excludePid = isset($res['pid']) ? (int)$res['pid'] : 0;
            $this->pushRoomPulse($roomId, 'command', $excludePid);
        }
    }

    /**
     * Drain `gamedata/ws_push_queue.jsonl` under file lock and fan out pending events.
     */
    public function drainPushQueue(): void
    {
        $path = RoomTimer::getPushQueuePath();
        if (!file_exists($path)) {
            return;
        }

        $fp = @fopen($path, 'c+');
        if (!$fp) {
            return;
        }

        $lines = [];
        if (@flock($fp, LOCK_EX)) {
            $raw = stream_get_contents($fp);
            if (is_string($raw) && $raw !== '') {
                $lines = explode("\n", trim($raw));
            }
            @ftruncate($fp, 0);
            @fflush($fp);
            @flock($fp, LOCK_UN);
        }
        @fclose($fp);

        if (empty($lines)) {
            return;
        }

        foreach ($lines as $line) {
            $evt = json_decode(trim($line), true);
            if (!is_array($evt)) {
                continue;
            }
            $scope = isset($evt['scope']) ? (string)$evt['scope'] : 'room';
            $reason = isset($evt['reason']) ? (string)$evt['reason'] : 'update';
            $roomId = isset($evt['roomId']) ? (int)$evt['roomId'] : 0;

            if (isset($this->roomInstances[$roomId])
                && ($reason === 'command' || $scope === 'actor' || $reason === 'room_state')
            ) {
                $realDb = $GLOBALS['db'] ?? null;
                if ($realDb !== null) {
                    $this->roomInstances[$roomId]->flushDirtySnapshot($realDb);
                    $this->roomInstances[$roomId]->reloadFromDb($realDb);
                }
            }

            if ($scope === 'actor' && !empty($evt['pid'])) {
                $targetPid = (int)$evt['pid'];
                foreach (array_keys($this->clients) as $cid) {
                    if ($this->clients[$cid]['handshake'] && $this->clients[$cid]['pid'] === $targetPid) {
                        $this->pushClientPulse($cid, $reason);
                    }
                }
            } elseif ($reason === 'chat') {
                foreach (array_keys($this->clients) as $cid) {
                    if ($this->clients[$cid]['handshake'] && $this->clients[$cid]['roomId'] === $roomId) {
                        $this->sendJson($cid, [
                            'type' => 'chat',
                            'roomId' => $roomId,
                            'time' => time(),
                        ]);
                    }
                }
            } else {
                $excludePid = isset($evt['excludePid']) ? (int)$evt['excludePid'] : 0;
                $this->pushRoomPulse($roomId, $reason, $excludePid);
            }
        }
    }

    /**
     * Build a structured `pulse` message for a specific room user.
     *
     * @return array<string, mixed>|null
     */
    public function buildActorPulseMessage(int $roomId, string $username, string $lastDigest = '', bool $includeHtml = true): ?array
    {
        $prevDb = $GLOBALS['db'] ?? null;
        $dbConn = isset($this->roomDrivers[$roomId]) ? $this->roomDrivers[$roomId] : $prevDb;
        if ($dbConn === null || $username === '') {
            return null;
        }

        try {
            $GLOBALS['db'] = $dbConn;

            $gtablepre = isset($GLOBALS['gtablepre']) ? (string)$GLOBALS['gtablepre'] : 'bra_';
            $GLOBALS['groomid'] = $roomId;
            $GLOBALS['tablepre'] = $roomId > 0 ? ($gtablepre . 's' . $roomId . '_') : $gtablepre;

            $resFile = RoomTimer::getGameRoot() . "./gamedata/cache/gameresource_room_{$roomId}.php";
            $GLOBALS['room_resource_id'] = ($roomId > 0 && file_exists($resFile)) ? $roomId : 0;

            $room = \engine_kernel()->bootRoomFromGlobals();
            $room->set('db', $dbConn);
            $room->loadFromDb($dbConn);

            $roomCfg = $room->getGameCfg();
            $GLOBALS['gamecfg'] = $roomCfg;
            foreach (['gamecfg', 'resources', 'combatcfg', 'clubskills', 'tooltip', 'titles'] as $cfgSection) {
                foreach ($room->getConfigRepo()->loadVariables($cfgSection, $roomCfg) as $k => $v) {
                    $GLOBALS[$k] = $v;
                }
            }

            $moveut = isset($GLOBALS['moveut']) ? (int)$GLOBALS['moveut'] : 8;
            $moveutmin = isset($GLOBALS['moveutmin']) ? (int)$GLOBALS['moveutmin'] : 0;
            $GLOBALS['now'] = time() + $moveut * 3600 + $moveutmin * 60;

            GameKernel::instance()->events()->clear();

            $actor = null;
            if ($room->getGameState() > 0) {
                $pdata = \fetch_playerdata_by_name($username);
                if ($pdata) {
                    $pdata['clbpara'] = \get_clbpara($pdata['clbpara']);
                    $GLOBALS['pdata'] = $pdata;
                    extract($GLOBALS['pdata'], EXTR_REFS);
                    $actor = GameKernel::instance()->bootActorFromPdata($GLOBALS['pdata']);
                }
            }

            $pulse = JsonProtocolAdapter::buildPulsePayload($room, $actor, $lastDigest, $includeHtml);
            return [
                'type' => 'pulse',
                'pulse' => $pulse,
            ];
        } finally {
            $GLOBALS['db'] = $prevDb;
        }
    }

    /**
     * Handle upstream WS chat frames (`{"type":"chat","chattype":0|1,"chatmsg":"..."}`).
     *
     * @param array<string, mixed> $msg
     */
    private function handleClientChat(int $cid, array $msg): void
    {
        if (!isset($this->clients[$cid]) || !$this->clients[$cid]['handshake']) {
            return;
        }
        $user = (string)$this->clients[$cid]['user'];
        $roomId = (int)$this->clients[$cid]['roomId'];
        $chatText = trim((string)($msg['chatmsg'] ?? ''));
        $chatType = (int)($msg['chattype'] ?? 0);
        if ($user === '' || $chatText === '') {
            return;
        }
        $chatText = mb_substr($chatText, 0, 120, 'UTF-8');

        $this->ensureDbAlive();
        $dbConn = $GLOBALS['db'] ?? null;
        if ($dbConn === null) {
            return;
        }
        $gtablepre = isset($GLOBALS['gtablepre']) ? (string)$GLOBALS['gtablepre'] : 'bra_';
        $tablepre = $roomId > 0 ? ($gtablepre . 's' . $roomId . '_') : $gtablepre;
        $now = time();
        $recv = '';
        if ($chatType === 1) {
            $uRes = @$dbConn->query("SELECT teamID FROM {$tablepre}players WHERE name='" . addslashes($user) . "' AND type=0 LIMIT 1");
            if ($uRes && $dbConn->num_rows($uRes)) {
                $row = $dbConn->fetch_array($uRes);
                $recv = (string)($row['teamID'] ?? '');
            }
        }
        $safeType = $chatType === 1 && $recv !== '' ? '1' : '0';
        $escapedUser = addslashes($user);
        $escapedRecv = addslashes($recv);
        $escapedMsg = addslashes($chatText);
        @$dbConn->query("INSERT INTO {$tablepre}chat (type,`time`,send,recv,msg) VALUES ('{$safeType}','{$now}','{$escapedUser}','{$escapedRecv}','{$escapedMsg}')");

        $event = [
            'type' => 'chat',
            'roomId' => $roomId,
            'chat' => [
                'type' => $safeType,
                'time' => $now,
                'send' => $user,
                'recv' => $recv,
                'msg' => htmlspecialchars($chatText, ENT_QUOTES, 'UTF-8'),
            ],
        ];
        foreach (array_keys($this->clients) as $otherCid) {
            if (!isset($this->clients[$otherCid]) || !$this->clients[$otherCid]['handshake']) {
                continue;
            }
            if ((int)$this->clients[$otherCid]['roomId'] !== $roomId) {
                continue;
            }
            $this->sendJson($otherCid, $event);
        }
    }

    private function pushRoomPulse(int $roomId, string $reason, int $excludePid = 0): void
    {
        foreach (array_keys($this->clients) as $cid) {
            if (!isset($this->clients[$cid]) || !$this->clients[$cid]['handshake']) {
                continue;
            }
            if ($this->clients[$cid]['roomId'] !== $roomId) {
                continue;
            }
            if ($excludePid > 0 && $this->clients[$cid]['pid'] === $excludePid) {
                continue;
            }
            $this->pushClientPulse($cid, $reason);
        }
    }

    private function pushClientPulse(int $cid, string $reason): void
    {
        if (!isset($this->clients[$cid])) {
            return;
        }
        $client = $this->clients[$cid];
        $includeHtml = empty($client['pureJson']);
        $msg = $this->buildActorPulseMessage(
            (int)$client['roomId'],
            (string)$client['user'],
            (string)$client['digest'],
            $includeHtml
        );
        if ($msg === null) {
            return;
        }
        if (isset($msg['pulse']['digest'])) {
            $this->clients[$cid]['digest'] = (string)$msg['pulse']['digest'];
        }
        $msg['reason'] = $reason;
        $this->sendJson($cid, $msg);
    }

    public function sendJson(int $cid, array $data): void
    {
        $json = json_encode($data, JSON_UNESCAPED_UNICODE);
        if ($json === false) {
            return;
        }
        $this->sendRaw($cid, WsFrameCodec::encodeFrame($json, WsFrameCodec::OPCODE_TEXT));
    }

    private function sendRaw(int $cid, string $bytes): void
    {
        if (!isset($this->clients[$cid])) {
            return;
        }
        $written = @fwrite($this->clients[$cid]['socket'], $bytes);
        if ($written === false) {
            $this->closeClient($cid, false);
        } else {
            @fflush($this->clients[$cid]['socket']);
        }
    }

    private function closeClient(int $cid, bool $sendCloseFrame): void
    {
        if (!isset($this->clients[$cid])) {
            return;
        }
        $sock = $this->clients[$cid]['socket'];
        if ($sendCloseFrame) {
            @fwrite($sock, WsFrameCodec::encodeFrame('', WsFrameCodec::OPCODE_CLOSE));
        }
        @fclose($sock);
        unset($this->clients[$cid]);
    }

    private function ensureDbAlive(): void
    {
        $dbConn = $GLOBALS['db'] ?? null;
        if ($dbConn === null) {
            return;
        }
        $ok = @$dbConn->query('SELECT 1', 'SILENT');
        if ($ok) {
            return;
        }

        $cfgFile = RoomTimer::getGameRoot() . './config.inc.php';
        if (file_exists($cfgFile)) {
            $cfgLoader = static function (string $file): array {
                include $file;
                return get_defined_vars();
            };
            $cfg = $cfgLoader($cfgFile);
            if (!empty($cfg['dbhost']) && !empty($cfg['dbuser'])) {
                $dbConn->connect($cfg['dbhost'], $cfg['dbuser'], $cfg['dbpw'] ?? '', $cfg['dbname'] ?? '', 0);
            }
        }
    }
}
