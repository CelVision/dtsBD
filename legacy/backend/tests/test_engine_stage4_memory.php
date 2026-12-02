<?php
/**
 * 引擎重构阶段四（M4.1 ~ M4.2）平台↔战场契约、内存房间驱动与单队列无锁结算测试
 * 1. M4.1 InitRoomPayload / SettleMatchPayload 契约往返序列化与结算摘要构建
 * 2. RoomInstance + InMemoryDbDriver 零 SQL 热表读写、算数更新与条件过滤
 * 3. BattleCommandQueue 同房单队列串行无锁结算：双玩家并发拾取同一地面物品零竞态校验
 * 4. BattleActionRunner 在纯内存模式下执行移动（move）与探索（search）并返回标准 $gamedata
 * 5. flushDirtySnapshot() 增量脏数据持久化与重复刷新幂等性验证
 * 6. WsServer 端到端 WebSocket type:"cmd" -> "cmd_result" 内存执行回环闭环验证
 */
define('IN_GAME', TRUE);
define('CURSCRIPT', 'ws_server');
define('GAME_ROOT', dirname(__DIR__) . '/');
define('TPLDIR', './templates/default');
define('TEMPLATEID', 1);
error_reporting(E_ALL ^ E_NOTICE);

$charset = 'utf-8';
$tplrefresh = 1;
$moveut = 8;
$moveutmin = 0;

require GAME_ROOT . './include/global.func.php';
require GAME_ROOT . './include/system.func.php';
require GAME_ROOT . './include/resources.func.php';
require GAME_ROOT . './gamedata/cache/gameresource_1.php';
require GAME_ROOT . './gamedata/cache/resources_1.php';
require GAME_ROOT . './gamedata/cache/gamecfg_1.php';
extract(engine_config(1)->getCombatConfig(1));
require GAME_ROOT . './include/game/revclubskills.func.php';
require GAME_ROOT . './include/game/titles.func.php';
require GAME_ROOT . './gamedata/cache/clubskills_1.php';
require GAME_ROOT . './gamedata/cache/dialogue_1.php';
extract(engine_config(1)->getAudioConfig(1));
require GAME_ROOT . './gamedata/cache/tooltip_1.php';
require GAME_ROOT . './gamedata/cache/titles_1.php';
require GAME_ROOT . './include/game.func.php';
require_once GAME_ROOT . './include/template.func.php';

if (!function_exists('diceroll')) {
    function diceroll($dice) {
        return mt_rand(0, max(0, (int)$dice));
    }
}

if (file_exists(GAME_ROOT . './templates/default/templates.lang.php')) {
    $language = array();
    include GAME_ROOT . './templates/default/templates.lang.php';
    if (!isset($language['gamedate'])) {
        $language['gamedate'] = 'Y年n月j日';
    }
}

use NMForce\PHPDTS\Engine\Battle\BattleActionRunner;
use NMForce\PHPDTS\Engine\Battle\BattleCommandQueue;
use NMForce\PHPDTS\Engine\Battle\Contract\InitRoomPayload;
use NMForce\PHPDTS\Engine\Battle\Contract\SettleMatchPayload;
use NMForce\PHPDTS\Engine\Battle\InMemoryDbDriver;
use NMForce\PHPDTS\Engine\Battle\RoomInstance;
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

function makeMockPlayer(int $pid, string $name, int $pls = 0, array $overrides = array()): array {
    $base = array(
        'pid' => $pid,
        'name' => $name,
        'pass' => md5('123456'),
        'type' => 0,
        'endtime' => 0,
        'deathtime' => 0,
        'gd' => 'm',
        'sNo' => $pid,
        'icon' => 1,
        'club' => 0,
        'hp' => 400,
        'mhp' => 400,
        'sp' => 400,
        'msp' => 400,
        'att' => 100,
        'def' => 100,
        'pls' => $pls,
        'lvl' => 1,
        'exp' => 0,
        'money' => 100,
        'bid' => 0,
        'inf' => '',
        'rage' => 0,
        'pose' => 0,
        'tactic' => 0,
        'killnum' => 0,
        'state' => 0,
        'wp' => 0,
        'wk' => 0,
        'wg' => 0,
        'wc' => 0,
        'wd' => 0,
        'wf' => 0,
        'teamID' => '',
        'teamPass' => '',
        'teamIcon' => 0,
        'wep' => '拳头',
        'wepk' => 'WN',
        'wepe' => 0,
        'weps' => '∞',
        'wepsk' => '',
        'arb' => '便服',
        'arbk' => 'DN',
        'arbe' => 0,
        'arbs' => '∞',
        'arbsk' => '',
        'arh' => '',
        'arhk' => '',
        'arhe' => 0,
        'arhs' => 0,
        'arhsk' => '',
        'ara' => '',
        'arak' => '',
        'arae' => 0,
        'aras' => 0,
        'arask' => '',
        'arf' => '',
        'arfk' => '',
        'arfe' => 0,
        'arfs' => 0,
        'arfsk' => '',
        'art' => '',
        'artk' => '',
        'arte' => 0,
        'arts' => 0,
        'artsk' => '',
        'itm0' => '',
        'itmk0' => '',
        'itme0' => 0,
        'itms0' => 0,
        'itmsk0' => '',
        'itm1' => '',
        'itmk1' => '',
        'itme1' => 0,
        'itms1' => 0,
        'itmsk1' => '',
        'itm2' => '',
        'itmk2' => '',
        'itme2' => 0,
        'itms2' => 0,
        'itmsk2' => '',
        'itm3' => '',
        'itmk3' => '',
        'itme3' => 0,
        'itms3' => 0,
        'itmsk3' => '',
        'itm4' => '',
        'itmk4' => '',
        'itme4' => 0,
        'itms4' => 0,
        'itmsk4' => '',
        'itm5' => '',
        'itmk5' => '',
        'itme5' => 0,
        'itms5' => 0,
        'itmsk5' => '',
        'itm6' => '',
        'itmk6' => '',
        'itme6' => 0,
        'itms6' => 0,
        'itmsk6' => '',
        'wep2' => '',
        'wep2k' => '',
        'wep2e' => 0,
        'wep2s' => 0,
        'wep2sk' => '',
        'rp' => 0,
        'action' => '',
        'achievement' => '',
        'skillpoint' => 0,
        'clbpara' => json_encode(array(), JSON_UNESCAPED_UNICODE),
        'nskillpara' => '',
        'card' => 0,
        'cdsec' => 0,
        'cdmsec' => 0,
        'cdtime' => 0,
        'cmdnum' => 0,
        'pgroup' => 0,
    );
    return array_merge($base, $overrides);
}

function makeMockGameRow(int $roomId, int $now): array {
    global $maps;
    $plsList = range(0, 34);
    $plsinfoInit = array();
    if (is_array($maps)) {
        foreach ($maps as $mid => $branches) {
            if (is_array($branches) && !empty($branches)) {
                $firstBranch = reset($branches);
                $plsinfoInit[$mid] = isset($firstBranch['plsinfo']) ? $firstBranch['plsinfo'] : ('Area ' . $mid);
            }
        }
    }
    return array(
        'groomid' => $roomId,
        'gametype' => 0,
        'gamenum' => 42,
        'gamestate' => 20,
        'starttime' => $now - 120,
        'winmode' => 0,
        'winner' => '',
        'arealist' => implode(',', $plsList),
        'areanum' => 0,
        'areatime' => $now + 600,
        'areawarn' => 0,
        'validnum' => 2,
        'alivenum' => 2,
        'deathnum' => 0,
        'afktime' => $now,
        'optime' => $now,
        'weather' => 0,
        'hack' => 0,
        'combonum' => 0,
        'gamecfg' => 1,
        'hdamage' => 0,
        'hplayer' => '',
        'noisevars' => json_encode(array('noisetime' => 0, 'noisepls' => 0, 'noiseid' => 0, 'noiseid2' => 0, 'noisemode' => '')),
        'gamevars' => json_encode(array(), JSON_UNESCAPED_UNICODE),
        'mapinfo' => json_encode(array('plsinfo' => $plsinfoInit), JSON_UNESCAPED_UNICODE),
    );
}

// ── 1. M4.1 InitRoomPayload / SettleMatchPayload 契约校验 ──
$fixedNow = 1700002000;
$gtablepre = 'acbra3_';
$tablepre = 'acbra3_s9_';
$initGameRow = makeMockGameRow(9, $fixedNow);
$p1 = makeMockPlayer(1, 'Alice', 1, array(
    'clbpara' => json_encode(array('smeo' => array(array(501, 'itm', '神圣面包'))), JSON_UNESCAPED_UNICODE),
));
$p2 = makeMockPlayer(2, 'Bob', 1, array(
    'clbpara' => json_encode(array('smeo' => array(array(501, 'itm', '神圣面包'))), JSON_UNESCAPED_UNICODE),
));
$mapItem501 = array(
    'iid' => 501,
    'itm' => '神圣面包',
    'itmk' => 'HB',
    'itme' => 50,
    'itms' => 1,
    'itmsk' => '',
    'pls' => 1,
);

$initPayload = InitRoomPayload::fromRoomData(
    9,
    $initGameRow,
    array($p1, $p2),
    array($mapItem501),
    array(),
    array(),
    array('globalTablePrefix' => $gtablepre, 'tablePrefix' => $tablepre, 'roomResourceId' => 0, 'fromPersistence' => true)
);
$initJson = $initPayload->toJson();
$decodedInit = InitRoomPayload::fromJson($initJson);
check(
    'M4.1契约:InitRoomPayload JSON 往返序列化字段一致',
    $decodedInit->getRoomId() === 9
    && $decodedInit->getGameNum() === 42
    && count($decodedInit->getPlayers()) === 2
    && count($decodedInit->getMapItems()) === 1
);

$roomInst = RoomInstance::fromInitPayload($decodedInit);
$settlePayload = $roomInst->toSettleMatchPayload();
$settleJson = $settlePayload->toJson();
$decodedSettle = SettleMatchPayload::fromJson($settleJson);
check(
    'M4.1契约:SettleMatchPayload 构建局内玩家摘要并正确往返',
    $decodedSettle->getRoomId() === 9
    && $decodedSettle->getGameNum() === 42
    && count($decodedSettle->getPlayerSummaries()) === 2
    && !$decodedSettle->isMatchEnded()
);

// ── 2. RoomInstance + InMemoryDbDriver 零 SQL 热表 CRUD ──
$memDb = new InMemoryDbDriver($roomInst, null);
$memDb->query("UPDATE {$tablepre}players SET def=def+30 WHERE pls='1' AND type=0");
$q1 = $memDb->query("SELECT pid, def FROM {$tablepre}players WHERE pid='1'");
$row1 = $memDb->fetch_array($q1);
$qCount = $memDb->query("SELECT COUNT(*) AS cnt FROM {$tablepre}players WHERE hp > 0");
$cntRow = $memDb->fetch_array($qCount);
$memDb->query("INSERT INTO {$tablepre}log (toid,type,time,log,prcsd) VALUES ('2','t','{$fixedNow}','测试内存战报','0')");
$qLog = $memDb->query("SELECT * FROM {$tablepre}log WHERE toid='2' AND prcsd=0");
$logRow = $memDb->fetch_array($qLog);

check(
    'M4.2驱动:InMemoryDbDriver 热表算术更新/COUNT(*)/INSERT/SELECT 零回退 SQL 完成',
    (int)$row1['def'] === 130
    && (int)$cntRow['cnt'] === 2
    && !empty($logRow['log']) && $logRow['log'] === '测试内存战报'
    && $memDb->getHotFallbackQueryCount() === 0
    && $memDb->getInMemoryQueryCount() >= 5
);

// ── 3. BattleCommandQueue 单队列串行无锁结算（同一地面物品双玩家并发拾取竞态测试） ──
$queue = new BattleCommandQueue(9);
$runner = new BattleActionRunner(GAME_ROOT);
$queue->enqueue('Alice', array('mode' => 'command', 'command' => 'memory0'), 'race_1');
$queue->enqueue('Bob', array('mode' => 'command', 'command' => 'memory0'), 'race_2');

$raceResults = $queue->drain(static function (array $task) use ($runner, $roomInst, $memDb, $fixedNow): array {
    return $runner->execute($roomInst, $memDb, (string)$task['playerName'], $task['params'], array('now' => $fixedNow));
});

$aliceAfter = $roomInst->getPlayerByPid(1);
$bobAfter = $roomInst->getPlayerByPid(2);
$itemRemaining = $roomInst->getMapItemByIid(501);
$resAlice = $raceResults[0]['result'];
$resBob = $raceResults[1]['result'];

check(
    'M4.2单队列:并发拾取同一地面物品仅首发 Alice 获得且地面物品已移除，Bob 未触发重复复制',
    count($raceResults) === 2
    && $resAlice['ok'] === true && $resBob['ok'] === true
    && $aliceAfter['itm0'] === '神圣面包' && (int)$aliceAfter['itme0'] === 50
    && $bobAfter['itm0'] === '' && (int)$bobAfter['itme0'] === 0
    && $itemRemaining === null
    && $resAlice['metrics']['hotFallbackQueries'] === 0
    && $resBob['metrics']['hotFallbackQueries'] === 0
);

// 将 Alice 的面包放进 itm1 并清除冷却时间，以便后续 move/search 不被阻塞
$aliceReset = $aliceAfter;
$aliceReset['itm1'] = $aliceReset['itm0'];
$aliceReset['itmk1'] = $aliceReset['itmk0'];
$aliceReset['itme1'] = $aliceReset['itme0'];
$aliceReset['itms1'] = $aliceReset['itms0'];
$aliceReset['itmsk1'] = $aliceReset['itmsk0'];
$aliceReset['itm0'] = '';
$aliceReset['itmk0'] = '';
$aliceReset['itme0'] = 0;
$aliceReset['itms0'] = 0;
$aliceReset['itmsk0'] = '';
$aliceReset['cdsec'] = 0;
$aliceReset['cdmsec'] = 0;
$aliceReset['cdtime'] = 0;
$roomInst->upsertPlayer($aliceReset);

// ── 4. BattleActionRunner 在纯内存模式下执行 move 与 search ──
$memDb->resetMetrics();
$moveRes = $runner->execute(
    $roomInst,
    $memDb,
    'Alice',
    array('mode' => 'command', 'command' => 'move', 'moveto' => '2'),
    array('now' => $fixedNow + 2)
);
$aliceMoved = $roomInst->getPlayerByPid(1);

// 清零行动冷却以连续执行 search（模拟冷却结束后发起下一步操作）
$aliceReadyForSearch = $aliceMoved;
$aliceReadyForSearch['cdsec'] = 0;
$aliceReadyForSearch['cdmsec'] = 0;
$aliceReadyForSearch['cdtime'] = 0;
$roomInst->upsertPlayer($aliceReadyForSearch);

$searchRes = $runner->execute(
    $roomInst,
    $memDb,
    'Alice',
    array('mode' => 'command', 'command' => 'search'),
    array('now' => $fixedNow + 4)
);
$aliceSearched = $roomInst->getPlayerByPid(1);

check(
    'M4.2执行器:纯内存执行 move(->2) 与 search 正确扣减体力并生成完整 $gamedata（0 热表回退 SQL）',
    $moveRes['ok'] === true
    && (int)$aliceMoved['pls'] === 2
    && (int)$aliceMoved['sp'] < 400
    && !empty($moveRes['gamedata']['innerHTML']['log'])
    && !empty($moveRes['gamedata']['innerHTML']['cmd'])
    && $searchRes['ok'] === true
    && (int)$aliceSearched['sp'] < (int)$aliceMoved['sp']
    && $searchRes['metrics']['hotFallbackQueries'] === 0
    && $roomInst->getCommandCount() >= 4
);

// ── 5. flushDirtySnapshot() 增量持久化验证 ──
class RecordingMockRealDb {
    public $inserts = array();
    public $updates = array();
    public $queries = array();

    public function array_insert($table, $data, $onDup = 0, $keycol = '') {
        $this->inserts[] = array('table' => $table, 'data' => $data, 'keycol' => $keycol);
        return '';
    }
    public function array_update($table, $data, $where, $oData = null) {
        $this->updates[] = array('table' => $table, 'data' => $data, 'where' => $where);
        return '';
    }
    public function query($sql, $type = '') {
        $this->queries[] = $sql;
        return true;
    }
}

$mockRealDb = new RecordingMockRealDb();
$dirtyBefore = $roomInst->isDirty();
$flush1 = $roomInst->flushDirtySnapshot($mockRealDb);
$dirtyAfter = $roomInst->isDirty();
$flush2 = $roomInst->flushDirtySnapshot($mockRealDb);

check(
    'M4.2快照:flushDirtySnapshot 仅落盘脏数据与删除键，并清空脏标记避免重复刷写',
    $dirtyBefore === true
    && $flush1['flushed'] === true
    && $flush1['playersUpserted'] >= 2
    && $flush1['mapItemsDeleted'] === 1
    && $flush1['logsUpserted'] >= 1
    && !empty($mockRealDb->queries)
    && strpos($mockRealDb->queries[0], 'DELETE FROM acbra3_s9_mapitem WHERE iid IN (501)') !== false
    && $dirtyAfter === false
    && $flush2['flushed'] === false
);

// ── 6. WsServer 端到端 WebSocket type:"cmd" -> "cmd_result" 内存执行回环验证 ──
$alicePreWs = $roomInst->getPlayerByPid(1);
$alicePreWs['cdsec'] = 0;
$alicePreWs['cdmsec'] = 0;
$alicePreWs['cdtime'] = 0;
$roomInst->upsertPlayer($alicePreWs);

RoomTimer::clearHeartbeat();
$qPath = RoomTimer::getPushQueuePath();
if (file_exists($qPath)) {
    @unlink($qPath);
}

$secret = 'stage4_ws_cmd_secret';
$wsServer = new WsServer('127.0.0.1', 0, $secret, false);
$wsServer->registerRoomInstance($roomInst, $memDb);
$wsServer->start();
$boundPort = $wsServer->getBoundPort();

$aliceToken = TokenAuth::issue('Alice', 9, 1, $secret, 300);
$wsClient = @stream_socket_client("tcp://127.0.0.1:{$boundPort}", $we, $wsErr, 2);
$wsCmdResult = null;
$wsCmdSent = false;

if ($wsClient) {
    stream_set_blocking($wsClient, false);
    $upgrade = "GET /ws?token=" . urlencode($aliceToken) . " HTTP/1.1\r\n"
        . "Host: 127.0.0.1:{$boundPort}\r\n"
        . "Upgrade: websocket\r\n"
        . "Connection: Upgrade\r\n"
        . "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n"
        . "Sec-WebSocket-Version: 13\r\n\r\n";
    fwrite($wsClient, $upgrade);

    $buf = '';
    $got101 = false;
    for ($tick = 0; $tick < 80; $tick++) {
        $wsServer->step(0.02);
        $chunk = @fread($wsClient, 65536);
        if (is_string($chunk) && $chunk !== '') {
            $buf .= $chunk;
        }
        if (!$got101 && strpos($buf, "\r\n\r\n") !== false) {
            $pos = strpos($buf, "\r\n\r\n");
            $buf = substr($buf, $pos + 4);
            $got101 = true;
        }
        if ($got101) {
            $frames = WsFrameCodec::decodeFrames($buf);
            foreach ($frames as $fr) {
                if ($fr['opcode'] !== WsFrameCodec::OPCODE_TEXT) {
                    continue;
                }
                $msg = json_decode($fr['payload'], true);
                if (($msg['type'] ?? '') === 'welcome' && !$wsCmdSent) {
                    $cmdFrame = WsFrameCodec::encodeMaskedFrame(json_encode(array(
                        'type' => 'cmd',
                        'reqId' => 'test_req_1',
                        'params' => array('mode' => 'command', 'command' => 'move', 'moveto' => '3'),
                    ), JSON_UNESCAPED_UNICODE), WsFrameCodec::OPCODE_TEXT);
                    fwrite($wsClient, $cmdFrame);
                    $wsCmdSent = true;
                } elseif (($msg['type'] ?? '') === 'cmd_result') {
                    $wsCmdResult = $msg;
                    break 2;
                }
            }
        }
        usleep(10000);
    }
    fclose($wsClient);
}

$wsServer->stop();
RoomTimer::clearHeartbeat();

$aliceFinal = $roomInst->getPlayerByPid(1);
check(
    'M4.2WS回环:WebSocket 上行 type:cmd 在内存 RoomInstance 完成结算并下推 cmd_result',
    $wsCmdResult !== null
    && !empty($wsCmdResult['ok'])
    && ($wsCmdResult['reqId'] ?? '') === 'test_req_1'
    && (int)$aliceFinal['pls'] === 3
    && !empty($wsCmdResult['gamedata']['innerHTML']['cmd'])
    && ($wsCmdResult['metrics']['hotFallbackQueries'] ?? -1) === 0
);

echo "\nTotal failures: {$fail}\n";
exit($fail > 0 ? 1 : 0);
