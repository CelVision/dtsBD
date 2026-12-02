<?php
/**
 * 引擎重构阶段二（M2.1 ~ M2.3）事件模型、适配器与实时增量脉冲测试
 * 1. DomainEvent / EventBus / ActionResult 基础模型与订阅分发
 * 2. ActorRepository::drainPendingLogs() 增量拉取互动日志并触发 actor.passive_log
 * 3. 核心业务模块（道具/装备/技能）触发语义领域事件验证
 * 4. LegacyHtmlAdapter::assembleCommandResult() 与 toLegacyArray() 兼容输出
 * 5. JsonProtocolAdapter::toProtocolEnvelope() 与 buildPulsePayload() 增量摘要与自发推送载荷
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
require GAME_ROOT . './include/game/itemmain.func.php';
require_once GAME_ROOT . './include/template.func.php';

use NMForce\PHPDTS\Engine\Adapter\JsonProtocolAdapter;
use NMForce\PHPDTS\Engine\Adapter\LegacyHtmlAdapter;
use NMForce\PHPDTS\Engine\Event\DomainEvent;
use NMForce\PHPDTS\Engine\Event\EventBus;
use NMForce\PHPDTS\Engine\Kernel\ActionResult;
use NMForce\PHPDTS\Engine\Kernel\GameKernel;
use NMForce\PHPDTS\Engine\State\ActorState;

$fail = 0;
function check($name, $cond) {
    global $fail;
    echo ($cond ? 'OK' : 'FAIL') . ": $name\n";
    if (!$cond) {
        $fail++;
    }
}

class engine_stage2_stub_db {
    public $queries = [];
    public $logRows = [];
    private $fetchIdx = 0;

    public function query($sql) {
        $this->queries[] = $sql;
        if (strpos($sql, 'FROM') !== false && strpos($sql, 'log') !== false) {
            $this->fetchIdx = 0;
        }
        return $sql;
    }

    public function num_rows($res) {
        return 0;
    }

    public function fetch_array($res) {
        if (is_string($res) && strpos($res, 'log') !== false) {
            if ($this->fetchIdx < count($this->logRows)) {
                return $this->logRows[$this->fetchIdx++];
            }
            return false;
        }
        return false;
    }

    public function result($res, $row = 0) {
        return '';
    }
}

// ── 1. M2.1 DomainEvent / EventBus / ActionResult ──
$evt = new DomainEvent('actor.moved', 'actor', ['from' => 1, 'to' => 5], 101, 3, 1700000000);
$evtArr = $evt->toArray();
check('M2.1:DomainEvent 构造与序列化正确', $evt->getType() === 'actor.moved' && $evtArr['actorPid'] === 101 && $evtArr['roomId'] === 3 && $evtArr['payload']['to'] === 5);

$bus = new EventBus();
$bus->setDefaultRoomId(9);
$typedHits = 0;
$allHits = 0;
$bus->subscribe('combat.resolved', function (DomainEvent $e) use (&$typedHits) {
    $typedHits++;
});
$bus->subscribeAll(function (DomainEvent $e) use (&$allHits) {
    $allHits++;
});
$bus->emitEvent('combat.resolved', 'combat', ['dmg' => 88], 101);
$bus->emitEvent('world.area_expanded', 'world', ['areanum' => 2]);
check('M2.1:EventBus 定向与通配订阅正常', $typedHits === 1 && $allHits === 2 && count($bus->getEventsAsArray()) === 2);
$bus->clear();
check('M2.1:EventBus clear 清空缓存事件', count($bus->getEvents()) === 0);

$actionRes = new ActionResult();
$actionRes->setLogHtml('hello');
$actionRes->setCmdHtml('<button/>');
$actionRes->setMainHtml('<div>profile</div>');
$actionRes->setPlsLabel('无月之影');
$actionRes->setAliveNum(12);
$actionRes->setBgPls(0);
$actionRes->setTeamId('TeamA');
check('M2.1:ActionResult innerHTML 与 value 映射正确', $actionRes->getInnerHtml()['log'] === 'hello' && $actionRes->getInnerHtml()['anum'] === '12' && $actionRes->getValues()['teamID'] === 'TeamA');

// ── 2. M2.2 互动日志抽取（drainPendingLogs）与业务事件发射 ──
GameKernel::reset();
$GLOBALS['groomid'] = 5;
$GLOBALS['gtablepre'] = 'bra_';
$GLOBALS['tablepre'] = 'bra_s5_';
$GLOBALS['now'] = 1700000100;
$GLOBALS['nosta'] = '∞';
$GLOBALS['nowep'] = '拳头';
$GLOBALS['tplrefresh'] = 1;
$GLOBALS['alivenum'] = 8;
$GLOBALS['gamestate'] = 20;
$GLOBALS['weather'] = 1;
$GLOBALS['areanum'] = 1;
$GLOBALS['arealist'] = [0, 1, 5, 33];
$GLOBALS['hack'] = 0;
$GLOBALS['mapinfo'] = [
    'plsinfo' => [0 => '无月之影', 1 => '川陀', 5 => '指挥中心', 33 => '雏菊'],
    'bg' => [0 => 0, 1 => 1, 5 => 5, 33 => 33],
    'flags' => [0 => ['deepzone'], 1 => [], 5 => [], 33 => ['deepzone']],
];

$stubDb = new engine_stage2_stub_db();
$GLOBALS['db'] = $stubDb;
$stubDb->logRows = [
    ['lid' => 11, 'time' => 1700000050, 'log' => '红暮向你袭击！造成了120点伤害！', 'type' => 'c'],
    ['lid' => 12, 'time' => 1700000055, 'log' => '禁区警告已发布。', 'type' => 's'],
];

engine_events()->clear();
$drained = engine_actor_repo()->drainPendingLogs(201, $stubDb);
check('M2.2:drainPendingLogs 格式化日志并生成 UPDATE prcsd=1', strpos($drained['html'], '红暮向你袭击') !== false && count($drained['entries']) === 2 && strpos(end($stubDb->queries), 'SET prcsd=1') !== false);
$drainedEvts = engine_events()->getEvents();
check('M2.2:drainPendingLogs 发射 actor.passive_log 事件', count($drainedEvts) === 1 && $drainedEvts[0]->getType() === 'actor.passive_log' && $drainedEvts[0]->getPayload()['count'] === 2);

// 验证道具与技能语义事件发射
engine_events()->clear();
$GLOBALS['log'] = '';
$pdata = [
    'pid' => 201,
    'name' => 'Stage2Player',
    'pass' => 'pw',
    'type' => 0,
    'gd' => 'm',
    'sNo' => 1,
    'icon' => 0,
    'club' => 1,
    'lvl' => 3,
    'exp' => 30,
    'rp' => 10,
    'killnum' => 0,
    'money' => 100,
    'hp' => 500,
    'mhp' => 500,
    'sp' => 400,
    'msp' => 400,
    'att' => 80,
    'def' => 70,
    'wp' => 20, 'wk' => 10, 'wg' => 10, 'wc' => 10, 'wd' => 10, 'wf' => 10,
    'pls' => 5,
    'pgroup' => 0,
    'inf' => '',
    'rage' => 30,
    'pose' => 0,
    'tactic' => 0,
    'state' => 0,
    'action' => '',
    'bid' => 0,
    'endtime' => 1700000090,
    'teamID' => 'Alpha',
    'teamPass' => '123',
    'horizon' => 0,
    'skillpoint' => 3,
    'nick' => 0,
    'wep' => '木棒', 'wepk' => 'WP', 'wepe' => 10, 'weps' => 20, 'wepsk' => '',
    'wep2' => '小刀', 'wep2k' => 'WK', 'wep2e' => 15, 'wep2s' => 10, 'wep2sk' => '',
    'arb' => '校服', 'arbk' => 'DB', 'arbe' => 10, 'arbs' => 10, 'arbsk' => '',
    'arh' => '', 'arhk' => '', 'arhe' => 0, 'arhs' => 0, 'arhsk' => '',
    'ara' => '', 'arak' => '', 'arae' => 0, 'aras' => 0, 'arask' => '',
    'arf' => '', 'arfk' => '', 'arfe' => 0, 'arfs' => 0, 'arfsk' => '',
    'art' => '', 'artk' => '', 'arte' => 0, 'arts' => 0, 'artsk' => '',
    'itm0' => '', 'itmk0' => '', 'itme0' => 0, 'itms0' => 0, 'itmsk0' => '',
    'itm1' => '面包', 'itmk1' => 'HH', 'itme1' => 50, 'itms1' => 2, 'itmsk1' => '',
    'itm2' => '面包', 'itmk2' => 'HH', 'itme2' => 50, 'itms2' => 3, 'itmsk2' => '',
    'itm3' => '', 'itmk3' => '', 'itme3' => 0, 'itms3' => 0, 'itmsk3' => '',
    'itm4' => '', 'itmk4' => '', 'itme4' => 0, 'itms4' => 0, 'itmsk4' => '',
    'itm5' => '', 'itmk5' => '', 'itme5' => 0, 'itms5' => 0, 'itmsk5' => '',
    'itm6' => '', 'itmk6' => '', 'itme6' => 0, 'itms6' => 0, 'itmsk6' => '',
    'clbpara' => ['skill' => ['s_hp', 's_ad'], 'skillpara' => []],
];
extract($pdata, EXTR_REFS);
$room = engine_room();
$actor = engine_kernel()->bootActorFromPdata($pdata);

itemmove(1, 3, $actor);
itemmerge(2, 3, $actor);
change_subwep(2, $actor);
upgclbskills('s_hp', 1, $actor);

$emittedTypes = array_map(function (DomainEvent $e) {
    return $e->getType();
}, engine_events()->getEvents());
check(
    'M2.2:核心动作顺序发射 item_moved/item_merged/weapon_swapped/skill_upgraded',
    $emittedTypes === ['actor.item_moved', 'actor.item_merged', 'actor.weapon_swapped', 'actor.skill_upgraded']
);

// ── 3. M2.2 LegacyHtmlAdapter 组装兼容与 v2 协议信封 ──
// Ensure game configs & language files used by profile/command templates are loaded cleanly
require_once GAME_ROOT . './gamedata/cache/gamecfg_1.php';
extract(engine_config(1)->getCombatConfig(1));
require_once GAME_ROOT . './gamedata/cache/tooltip_1.php';
require_once GAME_ROOT . './gamedata/cache/titles_1.php';
require_once GAME_ROOT . './include/game/titles.func.php';
$GLOBALS['mode'] = 'command';
$GLOBALS['cmd'] = '<input type="button" value="探索"/>';
$GLOBALS['main'] = '';

// Verify chat.htm compiles without PHP syntax errors too
parse_template('chat', 1, './templates/default/');
check('M2.3模板:templates/default/chat.htm 编译后含 state_digest 隐藏域', strpos(file_get_contents(GAME_ROOT . './gamedata/templates/1_chat.tpl.php'), 'state_digest') !== false);

$assembled = LegacyHtmlAdapter::assembleCommandResult($room, $actor);
$legacyArr = LegacyHtmlAdapter::toLegacyArray($assembled, true);
check(
    'M2.2适配器:LegacyHtmlAdapter 输出兼容 showData 所需 innerHTML/value/bgpls/events/stateDelta',
    isset($legacyArr['innerHTML']['main'], $legacyArr['innerHTML']['cmd'], $legacyArr['innerHTML']['log'], $legacyArr['innerHTML']['pls'], $legacyArr['innerHTML']['anum'], $legacyArr['value']['teamID'], $legacyArr['events'], $legacyArr['stateDelta']['digest'])
    && $legacyArr['innerHTML']['pls'] === '指挥中心'
    && $legacyArr['innerHTML']['anum'] === '8'
    && count($legacyArr['events']) === 4
);

$v2Envelope = JsonProtocolAdapter::toProtocolEnvelope($room, $actor, $assembled);
check(
    'M2.3协议:JsonProtocolAdapter::toProtocolEnvelope 输出 phpdts.v2 结构',
    $v2Envelope['protocol'] === 'phpdts.v2'
    && $v2Envelope['roomId'] === 5
    && $v2Envelope['actorPid'] === 201
    && count($v2Envelope['events']) === 4
    && $v2Envelope['ui']['plsLabel'] === '指挥中心'
);

// ── 4. M2.3 实时脉冲 JsonProtocolAdapter::buildPulsePayload() ──
$stubDb->logRows = [];
engine_events()->clear();
$baselineDigest = JsonProtocolAdapter::computeStateDigest($room, $actor);

$pulseNoChange = JsonProtocolAdapter::buildPulsePayload($room, $actor, $baselineDigest);
check(
    'M2.3脉冲:状态未变且无新互动日志时不重绘 profileHtml',
    $pulseNoChange['changed'] === false && $pulseNoChange['newLogHtml'] === '' && !isset($pulseNoChange['profileHtml']) && $pulseNoChange['digest'] === $baselineDigest
);

// 模拟遭人偷袭：DB 新增未读被动战报 + HP 从满血跌至 180
$stubDb->logRows = [
    ['lid' => 99, 'time' => 1700000200, 'log' => '林无月向你袭击！你受到了345点伤害！', 'type' => 'c'],
];
$actor->setHp(180);
engine_events()->clear();

$pulseAmbush = JsonProtocolAdapter::buildPulsePayload($room, $actor, $baselineDigest);
check(
    'M2.3脉冲:遭袭扣血后 changed=true、含被动战报、发射被动日志事件、下发新版 profileHtml',
    $pulseAmbush['changed'] === true
    && strpos($pulseAmbush['newLogHtml'], '林无月向你袭击') !== false
    && $pulseAmbush['hp'] === 180
    && $pulseAmbush['digest'] !== $baselineDigest
    && !empty($pulseAmbush['profileHtml'])
    && strpos($pulseAmbush['profileHtml'], '180') !== false
    && count($pulseAmbush['events']) === 1
    && $pulseAmbush['events'][0]['type'] === 'actor.passive_log'
);

// Pure-JSON mode (includeHtml = false) omits legacy HTML blobs and attaches structured newLogs + viewModel
engine_events()->clear();
$pulsePureJson = JsonProtocolAdapter::buildPulsePayload($room, $actor, $baselineDigest, false);
$skillsById = [];
foreach (($pulsePureJson['viewModel']['actor']['skills'] ?? []) as $skRow) {
    if (isset($skRow['id'])) {
        $skillsById[$skRow['id']] = $skRow;
    }
}
check(
    'M2.3/3C-0纯JSON脉冲:省略 HTML 字段并输出纯文本 newLogs 与扩展 viewModel',
    $pulsePureJson['changed'] === true
    && !isset($pulsePureJson['newLogHtml'])
    && !isset($pulsePureJson['profileHtml'])
    && !isset($pulsePureJson['deathCmdHtml'])
    && count($pulsePureJson['newLogs'] ?? []) === 1
    && strpos($pulsePureJson['newLogs'][0], '林无月向你袭击') !== false
    && strpos($pulsePureJson['newLogs'][0], '<') === false
    && isset(
        $pulsePureJson['viewModel']['actor']['clbparaFlags'],
        $pulsePureJson['viewModel']['actor']['smeo'],
        $pulsePureJson['viewModel']['actions']['team']
    )
    && array_key_exists('depot', $pulsePureJson['viewModel']['actions'])
    && array_key_exists('emixInfo', $pulsePureJson['viewModel']['actions'])
    && isset($skillsById['s_hp'])
    && array_key_exists('lvl', $skillsById['s_hp'])
    && array_key_exists('maxlvl', $skillsById['s_hp'])
    && array_key_exists('cost', $skillsById['s_hp'])
);

// 模拟离线被击杀（HP 归零），应额外推送 deathCmdHtml
$stubDb->logRows = [];
$actor->setHp(0);
$actor->setState(20);
$pulseDeath = JsonProtocolAdapter::buildPulsePayload($room, $actor, $pulseAmbush['digest']);
$pulseDeathPureJson = JsonProtocolAdapter::buildPulsePayload($room, $actor, $pulseAmbush['digest'], false);
check(
    'M2.3脉冲:玩家离线阵亡时主动下发 deathCmdHtml 终止操作界面（纯JSON模式不附带HTML）',
    $pulseDeath['changed'] === true
    && $pulseDeath['isDead'] === true
    && !empty($pulseDeath['deathCmdHtml'])
    && $pulseDeathPureJson['isDead'] === true
    && !isset($pulseDeathPureJson['deathCmdHtml'])
);

echo $fail ? "\n*** {$fail} FAILURES ***\n" : "\nALL PASSED\n";
exit($fail ? 1 : 0);
