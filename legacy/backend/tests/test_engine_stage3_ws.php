<?php
/**
 * 引擎重构阶段三（M3.1 ~ M3.3）WebSocket 网关、Token 鉴权与 1Hz 心跳测试
 * 1. TokenAuth 签发、验签、篡改拒绝与过期拦截
 * 2. WsFrameCodec 握手解析（含 X-Original-URL）、101 响应、掩码帧编解码与半包/粘包拆包
 * 3. RoomTimer 心跳存活检测与 WsServer 推送信箱队列投递
 * 4. 回环本地 WsServer 异步握手、Ping/Pong 与认证拦截（401）
 * 5. 本机 IIS /ws 反向代理 + bin/ws_server.php + MySQL 端到端链路联调（环境可用时执行）
 */
define('IN_GAME', TRUE);
define('GAME_ROOT', dirname(__DIR__) . '/');
define('TPLDIR', 'templates/default');
define('TEMPLATEID', 1);
error_reporting(E_ALL ^ E_NOTICE);

require GAME_ROOT . './include/global.func.php';
require GAME_ROOT . './include/resources.func.php';
require GAME_ROOT . './gamedata/cache/resources_1.php';
require GAME_ROOT . './include/game/revclubskills.func.php';
require GAME_ROOT . './gamedata/cache/clubskills_1.php';
require GAME_ROOT . './include/game.func.php';
require_once GAME_ROOT . './include/template.func.php';

use NMForce\PHPDTS\Engine\Gateway\RoomTimer;
use NMForce\PHPDTS\Engine\Gateway\TokenAuth;
use NMForce\PHPDTS\Engine\Gateway\WsFrameCodec;
use NMForce\PHPDTS\Engine\Gateway\WsServer;

$fail = 0;
function check($name, $cond) {
    global $fail;
    echo ($cond ? 'OK' : 'FAIL') . ": $name\n";
    if (!$cond) {
        $fail++;
    }
}

// 确保起始无残留网关状态
RoomTimer::clearHeartbeat();
$qPath = RoomTimer::getPushQueuePath();
if (file_exists($qPath)) {
    @unlink($qPath);
}

// ── 1. M3.1 TokenAuth 签发与验签 ──
$secret = 'test_secret_ef4fb6';
$nowFixed = 1700001000;
$token = TokenAuth::issue('Tester', 3, 201, $secret, 300, $nowFixed);
$claims = TokenAuth::verify($token, $secret, $nowFixed + 100);
check(
    'M3.1鉴权:合法 Token 解码字段一致',
    $claims !== null && $claims['user'] === 'Tester' && $claims['roomId'] === 3 && $claims['pid'] === 201
);

$tampered = $token . 'x';
check('M3.1鉴权:签名篡改被拒绝', TokenAuth::verify($tampered, $secret, $nowFixed + 100) === null);
check('M3.1鉴权:密钥错误被拒绝', TokenAuth::verify($token, 'wrong_secret', $nowFixed + 100) === null);
check('M3.1鉴权:过期 Token 被拒绝', TokenAuth::verify($token, $secret, $nowFixed + 400) === null);

// ── 2. M3.1 WsFrameCodec 握手解析与帧编解码 ──
$rawUpgrade = "GET /ws?ignored=1 HTTP/1.1\r\n"
    . "Host: 127.0.0.1:2346\r\n"
    . "Upgrade: websocket\r\n"
    . "Connection: Upgrade\r\n"
    . "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n"
    . "X-Original-URL: /ws?token=abc.xyz\r\n\r\n";
$parsedReq = WsFrameCodec::parseHttpUpgradeRequest($rawUpgrade);
check(
    'M3.1编解码:解析 IIS X-Original-URL 与查询参数 token',
    $parsedReq !== null
    && $parsedReq['path'] === '/ws'
    && ($parsedReq['query']['token'] ?? '') === 'abc.xyz'
    && $parsedReq['secKey'] === 'dGhlIHNhbXBsZSBub25jZQ=='
);

$handshakeResp = WsFrameCodec::buildHandshakeResponse('dGhlIHNhbXBsZSBub25jZQ==');
check(
    'M3.1编解码:RFC 6455 Sec-WebSocket-Accept 计算准确',
    strpos($handshakeResp, '101 Switching Protocols') !== false
    && strpos($handshakeResp, 'Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=') !== false
);

// 掩码帧 + 中长度(>125字节) + 粘包/半包测试
$longPayload = str_repeat('PHPDTS-WS-', 25); // 250 bytes -> 126 extended len
$frame1 = WsFrameCodec::encodeMaskedFrame('{"type":"ping"}', WsFrameCodec::OPCODE_TEXT);
$frame2 = WsFrameCodec::encodeMaskedFrame($longPayload, WsFrameCodec::OPCODE_TEXT);
$combined = $frame1 . $frame2;
$half1 = substr($combined, 0, strlen($frame1) + 10);
$half2 = substr($combined, strlen($frame1) + 10);

$streamBuf = $half1;
$out1 = WsFrameCodec::decodeFrames($streamBuf);
$streamBuf .= $half2;
$out2 = WsFrameCodec::decodeFrames($streamBuf);
check(
    'M3.1编解码:支持掩码帧拆包/粘包/126扩展长度解码',
    count($out1) === 1 && $out1[0]['payload'] === '{"type":"ping"}'
    && count($out2) === 1 && $out2[0]['payload'] === $longPayload
    && $streamBuf === ''
);

// ── 3. M3.2 RoomTimer 心跳检测与 Push 队列投递 ──
check('M3.2心跳:初始状态下 isDaemonAlive 返回 false', RoomTimer::isDaemonAlive() === false);
RoomTimer::writeHeartbeat(2346, 1, time());
check('M3.2心跳:写入心跳后 isDaemonAlive 返回 true', RoomTimer::isDaemonAlive() === true);
WsServer::notifyActor(201, 0, 'passive_log');
check('M3.2信箱:存活态下 notifyActor 写入 ws_push_queue.jsonl', file_exists($qPath) && strpos((string)file_get_contents($qPath), '"pid":201') !== false);
RoomTimer::clearHeartbeat();
if (file_exists($qPath)) {
    @unlink($qPath);
}
check('M3.2心跳:清理心跳后 isDaemonAlive 回退 false', RoomTimer::isDaemonAlive() === false);

// ── 4. M3.1/3.2 本地回环 WsServer 握手、鉴权拦截与 Ping/Pong 测试 ──
$wsLoopServer = new WsServer('127.0.0.1', 0, $secret, false);
$wsLoopServer->start();
$ephemeralPort = $wsLoopServer->getBoundPort();

// 4a. 无效 Token 返回 401
$badClient = stream_socket_client("tcp://127.0.0.1:{$ephemeralPort}", $eno, $estr, 2);
fwrite($badClient, "GET /ws?token=invalid HTTP/1.1\r\nHost: 127.0.0.1\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n\r\n");
for ($i = 0; $i < 6; $i++) {
    $wsLoopServer->step(0.03);
}
$badResp = fread($badClient, 4096);
fclose($badClient);
check('M3.1网关:非法 Token 返回 401 Unauthorized', strpos((string)$badResp, '401 Unauthorized') !== false);

// 4b. 合法 Token 完成 101 握手、收到 welcome 帧并响应 ping -> pong
$okToken = TokenAuth::issue('WsTester', 0, 555, $secret, 300);
$goodClient = stream_socket_client("tcp://127.0.0.1:{$ephemeralPort}", $eno2, $estr2, 2);
stream_set_blocking($goodClient, false);
fwrite($goodClient, "GET /ws?token=" . urlencode($okToken) . " HTTP/1.1\r\nHost: 127.0.0.1\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n\r\n");
$clientBuf = '';
$welcomeMsg = null;
$pongMsg = null;
$sentPing = false;

for ($i = 0; $i < 25; $i++) {
    $wsLoopServer->step(0.03);
    $chunk = @fread($goodClient, 8192);
    if (is_string($chunk) && $chunk !== '') {
        $clientBuf .= $chunk;
    }
    if ($welcomeMsg === null && strpos($clientBuf, "\r\n\r\n") !== false) {
        $pos = strpos($clientBuf, "\r\n\r\n");
        $hdr = substr($clientBuf, 0, $pos + 4);
        $clientBuf = substr($clientBuf, $pos + 4);
        if (strpos($hdr, '101 Switching Protocols') !== false) {
            $frames = WsFrameCodec::decodeFrames($clientBuf);
            foreach ($frames as $fr) {
                if ($fr['opcode'] === WsFrameCodec::OPCODE_TEXT) {
                    $decoded = json_decode($fr['payload'], true);
                    if (($decoded['type'] ?? '') === 'welcome') {
                        $welcomeMsg = $decoded;
                    }
                }
            }
        }
    } elseif ($welcomeMsg !== null) {
        if (!$sentPing) {
            fwrite($goodClient, WsFrameCodec::encodeMaskedFrame('{"type":"ping","ts":1700001234567}', WsFrameCodec::OPCODE_TEXT));
            $sentPing = true;
        }
        $frames = WsFrameCodec::decodeFrames($clientBuf);
        foreach ($frames as $fr) {
            if ($fr['opcode'] === WsFrameCodec::OPCODE_TEXT) {
                $decoded = json_decode($fr['payload'], true);
                if (($decoded['type'] ?? '') === 'pong') {
                    $pongMsg = $decoded;
                    break 2;
                }
            }
        }
    }
    usleep(15000);
}
fclose($goodClient);
$wsLoopServer->stop();
check('M3.1网关:合法 Token 建连收到 welcome 且 Ping 返回 Pong（含 ts 回显）', $welcomeMsg !== null && $welcomeMsg['user'] === 'WsTester' && $pongMsg !== null && (int)($pongMsg['ts'] ?? 0) === 1700001234567);

// ── 5. M3.3 模板编译检查（chat.htm 含 ws_token/initGameWebSocket，game.htm 含 net_latency_hud）──
parse_template('chat', 1, './templates/default/');
$compiledChat = file_get_contents(GAME_ROOT . './gamedata/templates/1_chat.tpl.php');
parse_template('game', 1, './templates/default/');
$compiledGame = file_get_contents(GAME_ROOT . './gamedata/templates/1_game.tpl.php');
check(
    'M3.3模板:chat.htm 与 game.htm 编译后包含 ws_token、initGameWebSocket 与 net_latency_hud',
    strpos($compiledChat, 'ws_token') !== false
    && strpos($compiledChat, 'initGameWebSocket') !== false
    && strpos($compiledGame, 'net_latency_hud') !== false
);

// ── 6. 端到端 IIS /ws 反向代理 + bin/ws_server.php 实库联调 ──
$phpBin = 'C:\\soft\\7.4\\php.exe';
$cfgFile = GAME_ROOT . './config.inc.php';
$canTestIis = file_exists($phpBin) && file_exists($cfgFile);
if ($canTestIis) {
    $probe2346 = @stream_socket_client('tcp://127.0.0.1:2346', $pe, $ps, 0.3);
    $probe80 = @stream_socket_client('tcp://127.0.0.1:80', $pe2, $ps2, 0.5);
    if ($probe2346) {
        fclose($probe2346);
        echo "SKIP: 2346 端口已被现有 WS 守护进程占用，跳过重复拉起子进程测试\n";
    } elseif (!$probe80) {
        echo "SKIP: 本机 IIS 80 端口未开启，跳过 /ws 反代联调\n";
    } else {
        fclose($probe80);
        $cfgLoader = static function (string $f): array {
            include $f;
            return get_defined_vars();
        };
        $cfg = $cfgLoader($cfgFile);
        $iisSecret = !empty($cfg['salt']) ? (string)$cfg['salt'] : (!empty($cfg['authkey']) ? (string)$cfg['authkey'] : 'phpdts_ws_secret');
        $iisToken = TokenAuth::issue('IisLiveCheck', 0, 999, $iisSecret, 300);

        $desc = [
            0 => ['pipe', 'r'],
            1 => ['pipe', 'w'],
            2 => ['pipe', 'w'],
        ];
        $proc = proc_open("\"{$phpBin}\" bin/ws_server.php --port=2346 --max-ticks=30", $desc, $pipes, GAME_ROOT);
        $daemonReady = false;
        for ($w = 0; $w < 30; $w++) {
            if (RoomTimer::isDaemonAlive()) {
                $daemonReady = true;
                break;
            }
            usleep(100000);
        }

        $iisGot101 = false;
        $iisGotWelcome = false;
        $iisGotPulse = false;

        if ($daemonReady) {
            $sock = @stream_socket_client('tcp://127.0.0.1:80', $ie, $is, 3);
            if ($sock) {
                stream_set_blocking($sock, false);
                $upgradeReq = "GET /ws?token=" . urlencode($iisToken) . " HTTP/1.1\r\n"
                    . "Host: 127.0.0.1\r\n"
                    . "Upgrade: websocket\r\n"
                    . "Connection: Upgrade\r\n"
                    . "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n"
                    . "Sec-WebSocket-Version: 13\r\n\r\n";
                fwrite($sock, $upgradeReq);

                $buf = '';
                $sentSync = false;
                for ($k = 0; $k < 60; $k++) {
                    $c = @fread($sock, 8192);
                    if (is_string($c) && $c !== '') {
                        $buf .= $c;
                    }
                    if (!$iisGot101 && strpos($buf, "\r\n\r\n") !== false) {
                        $pos = strpos($buf, "\r\n\r\n");
                        $hdr = substr($buf, 0, $pos + 4);
                        $buf = substr($buf, $pos + 4);
                        if (strpos($hdr, '101 Switching Protocols') !== false) {
                            $iisGot101 = true;
                        }
                    }
                    if ($iisGot101) {
                        $frames = WsFrameCodec::decodeFrames($buf);
                        foreach ($frames as $fr) {
                            if ($fr['opcode'] === WsFrameCodec::OPCODE_TEXT) {
                                $msg = json_decode($fr['payload'], true);
                                if (($msg['type'] ?? '') === 'welcome') {
                                    $iisGotWelcome = true;
                                } elseif (($msg['type'] ?? '') === 'pulse' && isset($msg['pulse']['gamestate'])) {
                                    $iisGotPulse = true;
                                    break 2;
                                }
                            }
                        }
                        if ($iisGotWelcome && !$sentSync) {
                            fwrite($sock, WsFrameCodec::encodeMaskedFrame('{"type":"sync","digest":""}', WsFrameCodec::OPCODE_TEXT));
                            $sentSync = true;
                        }
                    }
                    usleep(50000);
                }
                fclose($sock);
            }
        }

        if (is_resource($proc)) {
            @proc_terminate($proc);
            foreach ($pipes as $p) {
                @fclose($p);
            }
            @proc_close($proc);
        }
        RoomTimer::clearHeartbeat();

        check('IIS端到端:通过 80 端口 /ws 完成 101 握手、鉴权 welcome 与 pulse 下推', $daemonReady && $iisGot101 && $iisGotWelcome && $iisGotPulse);
    }
}

echo $fail ? "\n*** {$fail} FAILURES ***\n" : "\nALL PASSED\n";
exit($fail ? 1 : 0);
