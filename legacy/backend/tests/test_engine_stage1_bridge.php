<?php
/**
 * 引擎重构阶段一（M1.1 ~ M1.3）单元与桥接集成测试
 * 1. PSR-4 引擎自动加载与 PHP 7.4 类实例化
 * 2. 多房间 ConfigRepository 与 RoomContext 实例隔离（互不串台）
 * 3. LegacyBridge 双向零拷贝引用同步（RoomContext <-> $GLOBALS；ActorState <-> $pdata <-> extract()）
 * 4. RoomContext DB 加载/保存与 ActorRepository 读写路径（Mock DB）
 * 5. 快速模式非连续图 ID 移动校验（canMoveTo / check_can_move / sq_unwrap_actor_ref）与隐藏地点校验
 */
define('IN_GAME', TRUE);
define('GAME_ROOT', dirname(__DIR__) . '/');
error_reporting(E_ALL ^ E_NOTICE);

require GAME_ROOT . './include/global.func.php';
require GAME_ROOT . './include/resources.func.php';
require GAME_ROOT . './gamedata/cache/resources_1.php';
require GAME_ROOT . './include/game/revclubskills.func.php';
require GAME_ROOT . './gamedata/cache/clubskills_1.php';
require GAME_ROOT . './include/game.func.php';
require GAME_ROOT . './include/game/search.func.php';
require GAME_ROOT . './include/game/search_queue.func.php';

use NMForce\PHPDTS\Engine\Bridge\LegacyBridge;
use NMForce\PHPDTS\Engine\Config\ConfigRepository;
use NMForce\PHPDTS\Engine\Kernel\GameKernel;
use NMForce\PHPDTS\Engine\State\ActorRepository;
use NMForce\PHPDTS\Engine\State\ActorState;
use NMForce\PHPDTS\Engine\State\RoomContext;

$fail = 0;
function check($name, $cond) {
    global $fail;
    echo ($cond ? 'OK' : 'FAIL') . ": $name\n";
    if (!$cond) {
        $fail++;
    }
}

// Stub minimal helper functions used during player hydrate/save if not already loaded
class engine_stage1_stub_db {
    public $queries = [];
    public $updates = [];
    public $gameRow = null;
    public $playerRow = null;

    public function query($sql) {
        $this->queries[] = $sql;
        return $sql;
    }

    public function queries($sql) {
        $this->queries[] = $sql;
        return true;
    }

    public function num_rows($res) {
        if (is_string($res) && strpos($res, 'players') !== false) {
            return $this->playerRow ? 1 : 0;
        }
        return $this->gameRow ? 1 : 0;
    }

    public function fetch_array($res) {
        if (is_string($res) && strpos($res, 'players') !== false) {
            return $this->playerRow ?: [];
        }
        return $this->gameRow ?: [];
    }

    public function array_update($table, $data, $where) {
        $this->updates[] = [
            'table' => $table,
            'data' => $data,
            'where' => $where,
        ];
        return true;
    }

    public function result($res, $row = 0) {
        return '';
    }

    public function escape_string($s) {
        return addslashes((string)$s);
    }
}

// ── 1. PSR-4 类加载与隔离实例化 ──
check('加载:engine.inc.php 已定义', defined('PHPDTS_ENGINE_LOADED'));
check('加载:ConfigRepository 存在', class_exists(ConfigRepository::class));
check('加载:RoomContext 存在', class_exists(RoomContext::class));
check('加载:ActorState 存在', class_exists(ActorState::class));
check('加载:ActorRepository 存在', class_exists(ActorRepository::class));
check('加载:LegacyBridge 存在', class_exists(LegacyBridge::class));
check('加载:GameKernel 存在', class_exists(GameKernel::class));

// ── 2. 多房间隔离（Room1 常规 mode=1 vs Room2 快速 mode=2）──
$room1 = new RoomContext(1, 1, 'test_');
$room2 = new RoomContext(2, 2, 'test_');

check('隔离:Room1 与 Room2 前缀独立', $room1->getTablePrefix() === 'test_s1_' && $room2->getTablePrefix() === 'test_s2_');
check('隔离:Room1 与 Room2 gamecfg 独立', $room1->getGameCfg() === 1 && $room2->getGameCfg() === 2);

$cfg1Vars = $room1->getConfigRepo()->loadVariables('gamecfg');
$cfg2Vars = $room2->getConfigRepo()->loadVariables('gamecfg');
check('隔离:ConfigRepository 加载不同模式 gamecfg(20 vs 10)', ($cfg1Vars['areahour'] ?? 0) == 20 && ($cfg2Vars['areahour'] ?? 0) == 10);

$room1->setMapInfo([
    'plsinfo' => [0 => '无月之影', 1 => '端点', 34 => '英灵殿'],
    'flags' => [
        0 => ['deepzone', 'norandom_drop', 'norandom_npc'],
        1 => [],
        34 => ['deepzone', 'norandom_drop', 'norandom_npc', 'noesc_tp'],
    ],
]);
$room2->setMapInfo([
    'plsinfo' => [0 => '无月之影', 5 => '指挥中心'],
    'flags' => [
        0 => ['deepzone'],
        5 => [],
    ],
]);
$room1->deriveFlagLists();
$room2->deriveFlagLists();
$room1->setGameState(20);
$room2->setGameState(40);

check('隔离:Room1 deepzones 与 Room2 互不干扰', $room1->getDeepZones() === [0, 34] && $room2->getDeepZones() === [0]);
check('隔离:Room1 plsnum=3 与 Room2 plsnum=2 独立', $room1->getPlsNum() === 3 && $room2->getPlsNum() === 2);
check('隔离:Room1 gamestate=20 与 Room2 gamestate=40 独立', $room1->getGameState() === 20 && $room2->getGameState() === 40);

// ── 3. LegacyBridge 双向零拷贝绑定：RoomContext <-> $GLOBALS ──
GameKernel::reset();
$GLOBALS['groomid'] = 7;
$GLOBALS['gtablepre'] = 'bra_';
$GLOBALS['tablepre'] = 'bra_s7_';
$GLOBALS['gamecfg'] = 2;
$GLOBALS['gamestate'] = 20;
$GLOBALS['mapinfo'] = [
    'plsinfo' => [0 => '无月之影', 5 => '指挥中心', 33 => '雏菊'],
    'flags' => [
        0 => ['deepzone', 'norandom_drop', 'norandom_npc'],
        5 => [],
        33 => ['deepzone'],
    ],
];

$activeRoom = engine_room();
check('桥接:engine_room 读取已有全局 gamestate=20', $activeRoom->getGameState() === 20);
check('桥接:engine_room 读取已有全局 gamecfg=2', $activeRoom->getGameCfg() === 2);

$activeRoom->setGameState(30);
check('桥接:修改 RoomContext -> $GLOBALS[gamestate] 同步为 30', $GLOBALS['gamestate'] === 30);

$GLOBALS['gamestate'] = 40;
check('桥接:修改 $GLOBALS[gamestate] -> RoomContext 同步为 40', $activeRoom->getGameState() === 40);

derive_map_flaglists();
check('桥接:derive_map_flaglists 双向同步到 RoomContext 与 $GLOBALS', $GLOBALS['deepzones'] === [0, 33] && $activeRoom->getDeepZones() === [0, 33]);

// ── 4. LegacyBridge 双向零拷贝绑定：ActorState <-> $pdata <-> extract(EXTR_REFS) ──
$pdata = [
    'pid' => 101,
    'name' => 'Tester',
    'type' => 0,
    'hp' => 500,
    'mhp' => 500,
    'sp' => 400,
    'msp' => 400,
    'pls' => 0,
    'pgroup' => 0,
    'club' => 37,
    'action' => '',
    'bid' => 0,
    'state' => 0,
    'pose' => 1,
    'tactic' => 2,
    'wep' => '木棒',
    'wepk' => 'WP',
    'wepe' => 10,
    'weps' => 20,
    'wepsk' => '',
    'itm1' => '面包',
    'itmk1' => 'HH',
    'itme1' => 50,
    'itms1' => 2,
    'itmsk1' => '',
    'clbpara' => ['skill' => ['c37_base']],
];
extract($pdata, EXTR_REFS);
$actor = engine_kernel()->bootActorFromPdata($pdata);

check('角色:getter/ArrayAccess 初始值一致', $actor->getHp() === 500 && $actor['pls'] === 0 && $actor->isAlive());
check('角色:equip/bag 辅助读取正确', $actor->getEquip('wep')['itm'] === '木棒' && $actor->getBagItem(1)['itm'] === '面包');

$hp = 123;
check('角色:改提取变量 $hp=123 -> $pdata 与 ActorState 同步', $pdata['hp'] === 123 && $actor->getHp() === 123 && $actor['hp'] === 123);

$actor->setHp(456);
check('角色:改 ActorState::setHp(456) -> $pdata 与 $hp 同步', $pdata['hp'] === 456 && $hp === 456);

$actor['pls'] = 33;
check('角色:改 $actor[pls]=33 -> $pdata 与 $pls 同步', $pdata['pls'] === 33 && $pls === 33 && $actor->getPlace() === 33);

$actor['clbpara']['skill'][] = 'test_skill';
check('角色:嵌套引用修改 clbpara 同步', in_array('test_skill', $clbpara['skill'], true) && in_array('test_skill', $pdata['clbpara']['skill'], true));

$unwrapped = &sq_unwrap_actor_ref($actor);
$unwrapped['sp'] = 250;
check('角色:sq_unwrap_actor_ref 不覆写调用方 ActorState 变量且共享引用', ($actor instanceof ActorState) && $sp === 250 && $actor->getSp() === 250);

// ── 5. 快速模式非连续图 ID 移动校验 + 隐藏地点校验 + get_safe_plslist ──
$GLOBALS['arealist'] = [0, 5, 33];
$GLOBALS['areanum'] = 0; // 0号禁区；5 和 33 安全（注意 plsnum = 3，而安全图 ID=33 >= plsnum!）
$GLOBALS['hack'] = 0;
$GLOBALS['hplsinfo'] = [10 => [90 => '测试隐藏图A', 91 => '测试隐藏图B']];

$GLOBALS['log'] = '';
check('移动:快速模式允许移入 plsnum(3) 之外的有效安全图 ID=33', check_can_move(5, 0, 33) === 1 && $GLOBALS['log'] === '');

$GLOBALS['log'] = '';
check('移动:允许以 integer 0 参数在 hack=1 时移动而不触发 0==main 误判', (function () use ($activeRoom) {
    $oldHack = $GLOBALS['hack'];
    $GLOBALS['hack'] = 1;
    $err = '';
    $res = $activeRoom->canMoveTo(5, 0, 0, $err);
    $GLOBALS['hack'] = $oldHack;
    return $res === true && $err === '';
})());

$GLOBALS['log'] = '';
check('移动:禁区 0 在 hack=0 时拒绝移动', check_can_move(5, 0, 0) === 0 && strpos($GLOBALS['log'], '禁区') !== false);

$GLOBALS['log'] = '';
check('移动:未入选本局的图 ID=12 被拒绝', check_can_move(5, 0, 12) === 0 && strpos($GLOBALS['log'], '请选择正确的移动地点') !== false);

$GLOBALS['log'] = '';
check('移动:相同地点拒绝且支持自定义重复文案', check_can_move(5, 0, 5, '相同地点，不需要移动。<br>') === 0 && $GLOBALS['log'] === '相同地点，不需要移动。<br>');

$GLOBALS['log'] = '';
check('移动:隐藏地点组内合法转移允许，越界拒绝', check_can_move(90, 10, 91) === 1 && check_can_move(90, 10, 5) === 0);

check('安全图:get_safe_plslist(1) 排除禁区与 deepzones(0,33) 仅剩 [5]', array_values(get_safe_plslist(1)) === [5]);
check('安全图:get_safe_plslist(0) 仅排除禁区剩 [5,33]', array_values(get_safe_plslist(0)) === [5, 33]);

// ── 6. RoomContext::loadFromDb 与 saveGameInfo / saveCombatInfo (Mock DB) ──
$stubDb = new engine_stage1_stub_db();
$GLOBALS['db'] = $stubDb;
$stubDb->gameRow = [
    'groomid' => 7,
    'gamenum' => 12,
    'gamestate' => 20,
    'starttime' => 1000,
    'winmode' => 0,
    'winner' => '',
    'arealist' => '0,5,33',
    'areanum' => 0,
    'areatime' => 2000,
    'areawarn' => 0,
    'validnum' => 1,
    'alivenum' => 1,
    'deathnum' => 0,
    'afktime' => 1500,
    'optime' => 1500,
    'weather' => 1,
    'hack' => 0,
    'combonum' => 10,
    'hdamage' => 999,
    'hplayer' => 'Tester',
    'gamevars' => json_encode(['test_flag' => true]),
    'mapinfo' => json_encode([
        'plsinfo' => [0 => '无月之影', 5 => '指挥中心'],
        'events' => [0 => [], 5 => []],
        'flags' => [0 => ['deepzone'], 5 => []],
    ], JSON_UNESCAPED_UNICODE),
    'noisevars' => json_encode([
        'noisetime' => 1800,
        'noisepls' => 5,
        'noiseid' => 101,
        'noiseid2' => 102,
        'noisemode' => 'G',
    ]),
];

list($loadedState, $loadedVars) = load_gameinfo();
check('DB加载:load_gameinfo 正确解包并同步至 RoomContext/GLOBALS', $loadedState == 20 && !empty($loadedVars['test_flag']) && $GLOBALS['noisemode'] === 'G' && $GLOBALS['deepzones'] === [0]);

save_combatinfo();
check('DB保存:save_combatinfo 写入 noisevars 与 hdamage=999', count($stubDb->updates) === 1 && $stubDb->updates[0]['data']['hdamage'] === 999);

save_gameinfo();
check('DB保存:save_gameinfo 更新 game 表', count($stubDb->updates) === 2 && $stubDb->updates[1]['data']['gamenum'] == 12);

// Stub player_format / reload helpers for offline DB-less player_save verification
$stubDb->playerRow = $pdata;
$fetched = fetch_playerdata_by_name('Tester');
check('角色仓库:fetch_playerdata_by_name 返回玩家行并解码 clbpara', is_array($fetched) && $fetched['name'] === 'Tester' && is_array($fetched['clbpara']));

$actorFetched = engine_actor_repo()->fetchByPid(101);
check('角色仓库:ActorRepository::fetchByPid 返回 ActorState', $actorFetched instanceof ActorState && $actorFetched->getPid() === 101);

if (file_exists(GAME_ROOT . './gamedata/bak/db_player_structure.config.php')) {
    $stubDb->updates = [];
    $actor->setHp(457);
    player_save($actor);
    check('角色仓库:player_save 支持传入 ActorState 实例写库', count($stubDb->updates) === 1 && $stubDb->updates[0]['table'] === 'bra_s7_players' && $stubDb->updates[0]['data']['hp'] === 457);
    $actor->setHp(456);
}

$stubDb->playerRow = null;
check('角色仓库:未命中返回 NULL（保持传统语义）', fetch_playerdata_by_name('Nobody') === null && engine_actor_repo()->fetchByPid(999) === null);

// ── 7. M1.4 道具、武器切换与社团技能模块 ActorState 对象化验证 ──
require_once GAME_ROOT . './include/game/itemmain.func.php';
require_once GAME_ROOT . './include/game/club37.func.php';

$GLOBALS['nosta'] = '∞';
$GLOBALS['nowep'] = '拳头';
$globalHpBefore = $GLOBALS['pdata']['hp'];

$isoRaw = [
    'pid' => 701,
    'name' => 'IsoActor',
    'type' => 0,
    'club' => 1,
    'lvl' => 5,
    'hp' => 200,
    'mhp' => 200,
    'sp' => 200,
    'msp' => 200,
    'att' => 50,
    'def' => 50,
    'skillpoint' => 5,
    'wep' => '木棒', 'wepk' => 'WP', 'wepe' => 10, 'weps' => 20, 'wepsk' => '',
    'wep2' => '匕首', 'wep2k' => 'WK', 'wep2e' => 15, 'wep2s' => 10, 'wep2sk' => '',
    'itm0' => '', 'itmk0' => '', 'itme0' => 0, 'itms0' => 0, 'itmsk0' => '',
    'itm1' => '面包', 'itmk1' => 'HH', 'itme1' => 50, 'itms1' => 2, 'itmsk1' => '',
    'itm2' => '面包', 'itmk2' => 'HH', 'itme2' => 50, 'itms2' => 3, 'itmsk2' => '',
    'itm3' => '', 'itmk3' => '', 'itme3' => 0, 'itms3' => 0, 'itmsk3' => '',
    'clbpara' => ['skill' => ['s_hp', 's_ad'], 'skillpara' => []],
];
$isoActor = new ActorState($isoRaw);

itemmove(1, 3, $isoActor);
check('M1.4道具:itemmove 接收 ActorState 移入空位且不污染全局 $pdata', $isoActor['itm3'] === '面包' && $isoActor['itm1'] === '' && $GLOBALS['pdata']['itm1'] === '面包');

itemmerge(2, 3, $isoActor);
check('M1.4道具:itemmerge 接收 ActorState 合并叠加数量(2+3=5)', $isoActor['itms3'] == 5 && $isoActor['itms2'] == 0);

change_subwep(2, $isoActor);
check('M1.4武器:change_subwep 接收 ActorState 互换主副武器', $isoActor['wep'] === '匕首' && $isoActor['wep2'] === '木棒');

upgclbskills('s_hp', 1, $isoActor);
check('M1.4技能:upgclbskills 接收 ActorState 升级 s_hp 成功且不污染全局 HP', $isoActor->getMaxHp() > 200 && $isoActor['skillpoint'] === 4 && $GLOBALS['pdata']['hp'] === $globalHpBefore);

$cskillsBackup = $cskills;
$c37Raw = [
    'pid' => 702,
    'name' => 'C37Stage1Actor',
    'type' => 0,
    'club' => 37,
    'lvl' => 10,
    'hp' => 300,
    'mhp' => 300,
    'sp' => 200,
    'msp' => 200,
    'att' => 100,
    'def' => 100,
    'rage' => 50,
    'skillpoint' => 2,
    'clbpara' => ['skill' => [], 'skillpara' => []],
];
$c37Actor = new ActorState($c37Raw);
c37_init_player($c37Actor);
$c37Ok = c37_recompile_slot('c37_sk_1', $c37Actor);
check('M1.4技能:Club 37 初始化与重编译兼容 ActorState', count($c37Actor['clbpara']['c37_skills']) === 5 && $c37Ok && $c37Actor['skillpoint'] === 1);
$cskills = $cskillsBackup;

// ── 8. 本地 MySQL(3306) 与 IIS(80) 只读联动验收 ──
if (file_exists(GAME_ROOT . './config.inc.php') && extension_loaded('mysqli')) {
    $loadCfg = static function () {
        include GAME_ROOT . './config.inc.php';
        return get_defined_vars();
    };
    $cfg = $loadCfg();
    $mysqliTest = @new mysqli($cfg['dbhost'], $cfg['dbuser'], $cfg['dbpw'], $cfg['dbname']);
    if ($mysqliTest && !$mysqliTest->connect_errno) {
        $mysqliTest->close();
        $GLOBALS['charset'] = $cfg['charset'] ?? 'utf-8';
        $GLOBALS['dbcharset'] = $cfg['dbcharset'] ?? 'utf8mb4';
        require_once GAME_ROOT . './include/db_' . $cfg['database'] . '.class.php';
        $liveDb = new dbstuff();
        $liveDb->connect($cfg['dbhost'], $cfg['dbuser'], $cfg['dbpw'], $cfg['dbname'], 0);

        $liveRoom = new RoomContext(0, 1, $cfg['tablepre']);
        list($liveState, $liveVars) = $liveRoom->loadFromDb($liveDb);
        check('实库验收:RoomContext::loadFromDb 读取本地 acbra3_game 成功', is_numeric($liveState) && $liveRoom->getGameNum() > 0 && $liveRoom->getPlsNum() === 35);

        $liveRepo = new ActorRepository($liveRoom);
        $pRes = $liveDb->query("SELECT pid FROM {$cfg['tablepre']}players LIMIT 1");
        if ($liveDb->num_rows($pRes) > 0) {
            $pRow = $liveDb->fetch_array($pRes);
            $liveActor = $liveRepo->fetchByPid((int)$pRow['pid'], $liveDb);
            check('实库验收:ActorRepository::fetchByPid 从实库加载 ActorState 成功', $liveActor instanceof ActorState && $liveActor->getPid() == $pRow['pid']);
        } else {
            check('实库验收:空玩家表状态下未命中安全返回 NULL', $liveRepo->fetchByPid(-1, $liveDb) === null);
        }
    } else {
        echo "SKIP: 本地 MySQL 未连接，跳过实库验收\n";
    }
}

$httpCtx = stream_context_create(['http' => ['timeout' => 2, 'ignore_errors' => true]]);
$iisBody = @file_get_contents('http://127.0.0.1/index.php', false, $httpCtx);
if ($iisBody !== false && isset($http_response_header[0])) {
    check('IIS验收:http://127.0.0.1/index.php 返回 200 OK 且正常渲染', strpos($http_response_header[0], '200') !== false && strlen($iisBody) > 1000);
} else {
    echo "SKIP: 本地 IIS 未响应，跳过 HTTP 验收\n";
}

echo $fail ? "\n*** {$fail} FAILURES ***\n" : "\nALL PASSED\n";
exit($fail ? 1 : 0);
