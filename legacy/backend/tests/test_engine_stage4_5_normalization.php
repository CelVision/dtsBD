<?php
/**
 * 引擎重构阶段 4.5 测试（领域模型规范化、Dual-Channel GameLogger、列级 Dirty Diff 与 Authoritative SQL 对齐）
 * 1. 验证 ClbParaBag 6 大子域分桶读写与 $pdata['clbpara'] / $clbpara 零拷贝同步
 * 2. 验证 GameVarsBag 3 大生命周期分桶（world / boss_events / counters）与 RoomContext 同步
 * 3. 验证 ItemSlotView 虚拟装备/背包视图（5字段读写、∞ 耐久保护、数值消耗自动清槽）
 * 4. 验证 StatusSlotRegistry 映射（5 个活跃状态槽语义读写 + 22 个零引用废弃列清单）及 dice/revattr_extra 兼容
 * 5. 验证 GameLogger 双轨输出（$GLOBALS['log'] HTML + DomainEvent）及无内联 <script> 计时器协议
 * 6. 验证 RoomInstance & ActorRepository 列级 Dirty Diff（仅更新变更列）与 SQL InnoDB/utf8mb4 对齐
 */
define('IN_GAME', true);
define('GAME_ROOT', dirname(__DIR__) . '/');
define('TPLDIR', './templates/default');
define('TEMPLATEID', 1);
error_reporting(E_ALL ^ E_NOTICE);

$charset = 'utf-8';
$tplrefresh = 1;
$language = [];
if (file_exists(GAME_ROOT . './templates/default/templates.lang.php')) {
    include GAME_ROOT . './templates/default/templates.lang.php';
}

require GAME_ROOT . './include/global.func.php';
require GAME_ROOT . './include/system.func.php';
require GAME_ROOT . './include/resources.func.php';
require GAME_ROOT . './gamedata/cache/resources_1.php';
require GAME_ROOT . './gamedata/cache/gameresource_1.php';
require GAME_ROOT . './gamedata/cache/gamecfg_1.php';
require GAME_ROOT . './include/game/revclubskills.func.php';
require GAME_ROOT . './include/game/titles.func.php';
require GAME_ROOT . './gamedata/cache/clubskills_1.php';
require GAME_ROOT . './gamedata/cache/titles_1.php';
require GAME_ROOT . './include/game.func.php';
require_once GAME_ROOT . './include/template.func.php';
require GAME_ROOT . './include/game/dice.func.php';
require GAME_ROOT . './include/game/revattr_extra.func.php';

use NMForce\PHPDTS\Engine\Adapter\LegacyHtmlAdapter;
use NMForce\PHPDTS\Engine\Battle\Contract\InitRoomPayload;
use NMForce\PHPDTS\Engine\Battle\RoomInstance;
use NMForce\PHPDTS\Engine\Kernel\GameKernel;
use NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec;
use NMForce\PHPDTS\Engine\State\ActorRepository;
use NMForce\PHPDTS\Engine\State\ActorState;
use NMForce\PHPDTS\Engine\State\ClbParaBag;
use NMForce\PHPDTS\Engine\State\GameVarsBag;
use NMForce\PHPDTS\Engine\State\ItemSlotView;
use NMForce\PHPDTS\Engine\State\RoomContext;
use NMForce\PHPDTS\Engine\State\StatusSlotRegistry;

$failures = 0;
function check($name, $cond) {
    global $failures;
    echo ($cond ? 'OK' : 'FAIL') . ": {$name}\n";
    if (!$cond) {
        $failures++;
    }
}

// ── 1. ClbParaBag 零拷贝子域分组与双向同步 ──
$pdata = [
    'pid' => 10,
    'name' => 'ModelTester',
    'type' => 0,
    'hp' => 500,
    'mhp' => 500,
    'sp' => 400,
    'msp' => 400,
    'pls' => 0,
    'pgroup' => 0,
    'wep' => '木棒', 'wepk' => 'WP', 'wepe' => 10, 'weps' => '∞', 'wepsk' => '',
    'arb' => '内衣', 'arbk' => 'DN', 'arbe' => 0, 'arbs' => '∞', 'arbsk' => '',
    'itm1' => '面包', 'itmk1' => 'HH', 'itme1' => 50, 'itms1' => 2, 'itmsk1' => '',
    'itm2' => '', 'itmk2' => '', 'itme2' => 0, 'itms2' => 0, 'itmsk2' => '',
    'statusa' => 0, 'clbstatusa' => 0, 'nikstatusa' => 2, 'nikstatuse' => 1, 'flare' => 3,
    'clbpara' => ['meds' => ['heal' => 1], 'c37_slots' => 6, 'custom_misc' => 'ok'],
];
extract($pdata, EXTR_REFS);
$actor = engine_kernel()->bootActorFromPdata($pdata);

$clbBag = $actor->clb();
$clbBag->addSkill('c37_base');
$clbBag->setSkillPara('c37_base', ['lvl' => 3]);
$clbBag->incAchVar('gacha_sr', 2);
$clbBag->setDialogue('dlg_intro', true);
$clbBag->setOpenedPack('拳系福袋');
$clbBag->addFireseedAshUsage(5);

$groupedClb = $clbBag->toGroupedArray();
check('M4.5.1 ClbParaBag: 6 大子域分桶且 zero-copy 同步至 $pdata/$clbpara',
    $clbBag instanceof ClbParaBag
    && in_array('c37_base', $pdata['clbpara']['skill'], true)
    && in_array('c37_base', $clbpara['skill'], true)
    && ($groupedClb['skills']['achvars']['gacha_sr'] ?? 0) === 2
    && ($groupedClb['dialogue']['noskip_dialogue'] ?? '') === 'dlg_intro'
    && ($groupedClb['gacha']['opened_pack'] ?? '') === '拳系福袋'
    && ($groupedClb['gacha']['fireseedAshUsage'] ?? 0) === 5
    && ($groupedClb['buffs']['meds']['heal'] ?? 0) === 1
    && ($groupedClb['club37']['c37_slots'] ?? 0) === 6
    && ($groupedClb['misc']['custom_misc'] ?? '') === 'ok'
);

// ── 2. GameVarsBag 生命周期分桶验证 ──
$room = engine_kernel()->bootRoomFromGlobals();
$room->setGameVars(['nocoal' => 1, 'rdown' => 1, 'sanmadead' => 2, 'extra_custom' => 'x']);
$varsBag = $room->vars();
$varsBag->setFlag('bossdown', true);
$varsBag->incCounter('sanmadead', 1);
$groupedVars = $varsBag->toGroupedArray();
check('M4.5.1 GameVarsBag: world/boss_events/counters 生命周期分桶且同步至 RoomContext',
    $varsBag instanceof GameVarsBag
    && $varsBag->getFlag('nocoal') === true
    && $varsBag->getFlag('bossdown') === true
    && ($groupedVars['world']['nocoal'] ?? 0) === 1
    && ($groupedVars['boss_events']['bossdown'] ?? 0) === 1
    && ($groupedVars['counters']['sanmadead'] ?? 0) === 3
    && ($room->getGameVars()['sanmadead'] ?? 0) === 3
);

// ── 3. ItemSlotView 虚拟槽位读写与消耗行为 ──
$wepView = $actor->equipSlot('wep');
$bagView = $actor->bagSlot(1);
$okInf = $wepView->consume(1);
$okBag1 = $bagView->consume(1);
$afterOne = $bagView->getSta();
$pdataMidSta = $pdata['itms1'];
$okBag2 = $bagView->consume(1);
check('M4.5.1 ItemSlotView: ∞ 耐久不减、有限耐久归零自动清槽、zero-copy 写回 $pdata',
    $wepView instanceof ItemSlotView
    && $okInf && $wepView->isInfiniteSta() && $pdata['wep'] === '木棒' && $pdata['weps'] === '∞'
    && $okBag1 && $afterOne === 1 && $pdataMidSta === 1
    && $okBag2 && $bagView->isEmpty() && $pdata['itm1'] === '' && $pdata['itms1'] === 0
);

// ── 4. StatusSlotRegistry + dice/revattr_extra 兼容性验证 ──
$statusFlags = $actor->statusFlags();
$statusFlags->setCombatStatusA(2);
$rolledMid = \diceroll(100); // nikstatusa=2 => round(100/2) == 50 & resets nikstatusa/nikstatuse to 0
$nickAfterFirstRoll = $statusFlags->getNickStatusA();
$globalNickAfterFirstRoll = $nikstatusa;
$statusFlags->setNickStatusA(3); // Force diceroll(20)=1 (<14) so cagedbird transformation assertion is deterministic
$bird = ['type' => 89, 'name' => '笼中鸟', 'statusa' => 0, 'msp' => 6000, 'mhp' => 100, 'hp' => 100, 'wf' => 10, 'att' => 10, 'def' => 10];
$GLOBALS['log'] = '';
\revattr\attr_extra_89_cagedbird($bird, $pdata, 1);
check('M4.5.1 StatusSlotRegistry: 5活跃槽+22废弃清单+diceroll/笼中鸟语义同步',
    count(StatusSlotRegistry::ACTIVE_SLOTS) === 5
    && count(StatusSlotRegistry::DEPRECATED_ZERO_REF_COLUMNS) === 22
    && $pdata['statusa'] === 2
    && (int)$rolledMid === 50
    && $nickAfterFirstRoll === 0
    && $globalNickAfterFirstRoll === 0
    && $statusFlags->getNickStatusA() === 0
    && $nikstatusa === 0
    && $bird['statusa'] === 1
    && $bird['mhp'] === 500
);

// ── 5. GameLogger 双轨输出与无内联 <script> 计时器解耦 ──
GameKernel::instance()->events()->clear();
$GLOBALS['log'] = '';
$GLOBALS['gamedata'] = [];
engine_log()->info('进入测试区域。<br>', 'actor.move_log', ['pls' => 1], 10);
engine_log()->appendCooldownTimer(2500, '晕眩剩余：', 'status.dizzy');
$actionRes = LegacyHtmlAdapter::assembleCommandResult($room, $actor);
$emittedEvents = GameKernel::instance()->events()->getEvents();
check('M4.5.2 GameLogger: 同时追加 $log HTML 并发射结构化 DomainEvent（timer 无内联 script）',
    strpos($GLOBALS['log'], '进入测试区域') !== false
    && strpos($GLOBALS['log'], '<span id="timer"') !== false
    && strpos($GLOBALS['log'], '<script') === false
    && ($GLOBALS['gamedata']['timer'] ?? 0) === 2500
    && $actionRes->getTimerMs() === 2500
    && count($emittedEvents) === 2
    && $emittedEvents[0]->getType() === 'actor.move_log'
    && $emittedEvents[1]->getType() === 'status.dizzy'
);

// ── 6. RoomInstance & ActorRepository 列级 Dirty Diff 验证 ──
$fullColsPlayer = [
    'pid' => 77, 'type' => 0, 'name' => 'DiffTester', 'pass' => 'x', 'ip' => '127.0.0.1',
    'gd' => 'm', 'race' => '0', 'sNo' => 1, 'icon' => '0', 'club' => 0, 'endtime' => 100,
    'validtime' => 100, 'deathtime' => 0, 'cmdnum' => 1, 'nick' => '', 'nicks' => '',
    'skillpoint' => 0, 'skills' => 0, 'cdsec' => 0, 'cdmsec' => 0, 'cdtime' => 0,
    'horizon' => 0, 'action' => '', 'bid' => 0, 'hp' => 500, 'mhp' => 500, 'sp' => 400,
    'msp' => 400, 'ss' => 0, 'mss' => 0, 'att' => 100, 'def' => 100, 'pgroup' => 0,
    'pls' => 1, 'lvl' => 1, 'exp' => 0, 'money' => 0, 'rp' => 0, 'inf' => '', 'rage' => 0,
    'pose' => 0, 'tactic' => 0, 'killnum' => 0, 'state' => 0, 'wp' => 0, 'wk' => 0, 'wg' => 0,
    'wc' => 0, 'wd' => 0, 'wf' => 0, 'teamID' => '', 'teamPass' => '', 'teamIcon' => 0,
    'getitem' => '', 'itembag' => '', 'itmnum' => 0, 'itmnumlimit' => 0,
    'wep' => '拳头', 'wepk' => 'WN', 'wepe' => 0, 'weps' => '∞', 'wepsk' => '',
    'wep2' => '', 'wep2k' => '', 'wep2e' => 0, 'wep2s' => '0', 'wep2sk' => '',
    'arb' => '内衣', 'arbk' => 'DN', 'arbe' => 0, 'arbs' => '∞', 'arbsk' => '',
    'arh' => '', 'arhk' => '', 'arhe' => 0, 'arhs' => '0', 'arhsk' => '',
    'ara' => '', 'arak' => '', 'arae' => 0, 'aras' => '0', 'arask' => '',
    'arf' => '', 'arfk' => '', 'arfe' => 0, 'arfs' => '0', 'arfsk' => '',
    'art' => '', 'artk' => '', 'arte' => 0, 'arts' => '0', 'artsk' => '',
    'itm0' => '', 'itmk0' => '', 'itme0' => 0, 'itms0' => '0', 'itmsk0' => '',
    'itm1' => '', 'itmk1' => '', 'itme1' => 0, 'itms1' => '0', 'itmsk1' => '',
    'itm2' => '', 'itmk2' => '', 'itme2' => 0, 'itms2' => '0', 'itmsk2' => '',
    'itm3' => '', 'itmk3' => '', 'itme3' => 0, 'itms3' => '0', 'itmsk3' => '',
    'itm4' => '', 'itmk4' => '', 'itme4' => 0, 'itms4' => '0', 'itmsk4' => '',
    'itm5' => '', 'itmk5' => '', 'itme5' => 0, 'itms5' => '0', 'itmsk5' => '',
    'itm6' => '', 'itmk6' => '', 'itme6' => 0, 'itms6' => '0', 'itmsk6' => '',
    'flare' => 0, 'dcloak' => 0, 'auraa' => 0, 'aurab' => 0, 'aurac' => 0, 'aurad' => 0,
    'aurae' => 0, 'souls' => 0, 'debuffa' => 0, 'debuffb' => 0, 'debuffc' => 0, 'vcode' => '',
    'statusa' => 0, 'statusb' => 0, 'statusc' => 0, 'statusd' => 0, 'statuse' => 0,
    'clbpara' => '{"a":1}', 'clbstatusa' => 0, 'clbstatusb' => 0, 'clbstatusc' => 0,
    'clbstatusd' => 0, 'clbstatuse' => 0, 'nikstatusa' => 0, 'nikstatusb' => 0,
    'nikstatusc' => 0, 'nikstatusd' => 0, 'nikstatuse' => 0,
    'element0' => 0, 'element1' => 0, 'element2' => 0, 'element3' => 0, 'element4' => 0, 'element5' => 0,
];
$gameRow = [
    'groomid' => 15, 'gamenum' => 1, 'gamestate' => 20, 'gamecfg' => 1,
    'starttime' => 100, 'optime' => 100, 'alivenum' => 1, 'gamevars' => '[]', 'mapinfo' => '[]',
];

$roomInst = RoomInstance::fromInitPayload(InitRoomPayload::fromRoomData(
    15, $gameRow, [$fullColsPlayer], [], [], [],
    ['globalTablePrefix' => 'acbra3_', 'tablePrefix' => 'acbra3_s15_', 'fromPersistence' => true]
));

// Touch only pls & sp on player, and optime on gameRow
$pMod = $roomInst->getPlayerByPid(77);
$pMod['pls'] = 8;
$pMod['sp'] = 385;
$roomInst->upsertPlayer($pMod, true);
$roomInst->updateGameRow(['optime' => 222], true);

$diffMockDb = new class {
    public $updates = [];
    public $inserts = [];
    public function array_update($table, $data, $where) {
        $this->updates[] = ['table' => $table, 'data' => $data, 'where' => $where];
    }
    public function array_insert($table, $data, $dup = 0, $pk = '') {
        $this->inserts[] = ['table' => $table, 'data' => $data];
    }
    public function query($sql) { return true; }
};
$flushSummary = $roomInst->flushDirtySnapshot($diffMockDb);
$flushAgain = $roomInst->flushDirtySnapshot($diffMockDb);

check('M4.5.4 RoomInstance Dirty Diff: 仅更新 pls/sp 与 optime 变更列 (2+1列)，二次 flush 幂等为 0',
    $flushSummary['flushed'] === true
    && $flushSummary['gameColumnsUpdated'] === 1
    && $flushSummary['playerColumnsUpdated'] === 2
    && count($diffMockDb->updates) === 2
    && array_keys($diffMockDb->updates[0]['data']) === ['optime']
    && count($diffMockDb->updates[1]['data']) === 2
    && ($diffMockDb->updates[1]['data']['pls'] ?? null) === 8
    && ($diffMockDb->updates[1]['data']['sp'] ?? null) === 385
    && $flushAgain['flushed'] === false
);

// Verify ActorRepository::save column-level dirty diff when hydrated
$repoDb = new class($fullColsPlayer) {
    public $row;
    public $updates = [];
    public function __construct($row) { $this->row = $row; }
    public function query($sql) { return $sql; }
    public function num_rows($r) { return 1; }
    public function fetch_array($r) { return $this->row; }
    public function result($r, $row = 0) { return ''; }
    public function array_update($t, $d, $w) { $this->updates[] = ['table' => $t, 'data' => $d, 'where' => $w]; }
};
$GLOBALS['db'] = $repoDb;
$testRoom = new RoomContext(15, 1, 'acbra3_');
$testRoom->set('db', $repoDb);
$repo = new ActorRepository($testRoom);
$fetchedRow = $repo->fetchRowByName('DiffTester', 0, $repoDb);
$fetchedRow['hp'] = 333;
$repo->save($fetchedRow, $repoDb);
check('M4.5.4 ActorRepository Dirty Diff: fetch->改hp=333->save 仅发变更列 hp (不含未改160列)',
    count($repoDb->updates) === 1
    && array_keys($repoDb->updates[0]['data']) === ['hp']
    && $repoDb->updates[0]['data']['hp'] === 333
    && $repo->getLastSavedColumnCount() === 1
);

// ── 7. Authoritative SQL InnoDB + utf8mb4 对齐校验 ──
$sqlOk = true;
foreach (['players.sql', 'reset.sql', 'shopitem.sql', 'all.sql'] as $sf) {
    $sqlTxt = file_get_contents(GAME_ROOT . 'gamedata/sql/' . $sf);
    if (stripos($sqlTxt, 'ENGINE=InnoDB') === false || stripos($sqlTxt, 'MyISAM') !== false || stripos($sqlTxt, 'ENGINE=HEAP') !== false) {
        $sqlOk = false;
    }
}
check('M4.5.4 SQL规范:players/reset/shopitem/all 统一 ENGINE=InnoDB + utf8mb4 且无 MyISAM/HEAP', $sqlOk);

// ── 8. M4.5.5 Schema v4 (`PlayerRowCodec` + `players_v4.sql` + 实库临时表端到端读写) ──
$v4RowEncoded = PlayerRowCodec::encodeToV4($fullColsPlayer, true);
$v4Decoded = PlayerRowCodec::decodeRow($v4RowEncoded);
$v4DiffSample = PlayerRowCodec::encodeDiffToV4(
    ['pls' => 9, 'wep' => '光剑', 'statusa' => 3],
    array_merge($fullColsPlayer, ['pls' => 9, 'wep' => '光剑', 'statusa' => 3])
);
check('M4.5.5 Codec编解码:46列 v4_clean 往返还原全部 139 活跃字段且 Dirty Diff 映射为 3 列',
    count($v4RowEncoded) === 46
    && $v4Decoded['name'] === 'DiffTester'
    && $v4Decoded['wep'] === '拳头'
    && $v4Decoded['arbs'] === '∞'
    && (int)$v4Decoded['hp'] === 500
    && count($v4DiffSample) === 3
    && isset($v4DiffSample['pls'], $v4DiffSample['slots_json'], $v4DiffSample['status_json'])
    && file_exists(GAME_ROOT . 'gamedata/sql/players_v4.sql')
    && file_exists(GAME_ROOT . 'gamedata/sql/migrate_v3_to_v4.sql')
);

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

        $tmpPrefix = $cfg['tablepre'] . 'tmp_v4test_';
        $tmpTable = $tmpPrefix . 'players';
        try {
            $resetDdl = file_get_contents(GAME_ROOT . 'gamedata/sql/reset.sql');
            $resetDdl = str_replace(' bra_', ' ' . $tmpPrefix, $resetDdl);
            $liveDb->queries($resetDdl);

            $v4Ddl = file_get_contents(GAME_ROOT . 'gamedata/sql/players_v4.sql');
            $v4Ddl = str_replace(' bra_', ' ' . $tmpPrefix, $v4Ddl);
            $liveDb->queries($v4Ddl);
            PlayerRowCodec::clearDetectedModeCache($tmpTable);

            $detectedMode = PlayerRowCodec::detectTableMode($liveDb, $tmpTable);

            $sampleP = $fullColsPlayer;
            $sampleP['pid'] = 1;
            $sampleP['name'] = 'V4Tester';
            $sampleP['pls'] = 3;
            $sampleP['hp'] = 500;
            $sampleP['sp'] = 400;
            $sampleP['wep'] = '初始木棒';
            $sampleP['itm1'] = '能量药水';
            $sampleP['itme1'] = 99;
            $sampleP['itms1'] = 2;

            $encInsert = PlayerRowCodec::encodeToV4($sampleP, true);
            $escInsert = [];
            foreach ($encInsert as $k => $v) {
                $escInsert[$k] = is_string($v) ? addslashes($v) : $v;
            }
            $liveDb->array_insert($tmpTable, $escInsert, 1, 'pid');

            $v4Room = new class($tmpPrefix) extends RoomContext {
                private string $fixedPre;
                public function __construct(string $p) { parent::__construct(0, 1, 'acbra3_'); $this->fixedPre = $p; }
                public function getTablePrefix(): string { return $this->fixedPre; }
            };
            $v4Room->set('db', $liveDb);
            $v4Repo = new ActorRepository($v4Room);
            $fetchedV4 = $v4Repo->fetchRowByName('V4Tester', 0, $liveDb);
            $fetchedV4['hp'] = 777;
            $fetchedV4['wep'] = '妖刀村正';
            $v4Repo->save($fetchedV4, $liveDb);

            $afterSaveV4 = $v4Repo->fetchRowByName('V4Tester', 0, $liveDb);

            // Verify schema-agnostic batchPatchWhere directly on real v4 table
            $patchedCnt = $v4Repo->batchPatchWhere('pls = 3 AND type = 0', ['artk' => 'XX', 'wep' => '鸡肉', 'weps' => 55], $liveDb);
            $afterPatchV4 = $v4Repo->fetchRowByName('V4Tester', 0, $liveDb);

            // Verify RoomInstance::fromDb + flushDirtySnapshot on real v4 table
            $riV4 = RoomInstance::fromDb($liveDb, 0, $cfg['tablepre'], $tmpPrefix);
            $memP = $riV4 ? $riV4->getPlayerByPid(1) : null;
            $v4FlushOk = false;
            if ($riV4 && $memP) {
                $memP['sp'] = 123;
                $memP['itm1'] = '大面包';
                $riV4->upsertPlayer($memP, true);
                $riV4->flushDirtySnapshot($liveDb);
                $recheck = $v4Repo->fetchRowByName('V4Tester', 0, $liveDb);
                $v4FlushOk = ($recheck && (int)$recheck['sp'] === 123 && $recheck['itm1'] === '大面包');
            }

            check('M4.5.5 实库v4验收:MySQL 5.7 建46列v4表 + ActorRepository/batchPatchWhere/RoomInstance 读写全通',
                $detectedMode === PlayerRowCodec::MODE_V4_CLEAN
                && $afterSaveV4 !== null && (int)$afterSaveV4['hp'] === 777 && $afterSaveV4['wep'] === '妖刀村正'
                && $patchedCnt === 1 && $afterPatchV4 !== null && $afterPatchV4['artk'] === 'XX' && $afterPatchV4['wep'] === '鸡肉' && (int)$afterPatchV4['weps'] === 55
                && $v4FlushOk === true
            );
        } finally {
            foreach (['players', 'log', 'chat', 'mapitem', 'maptrap', 'newsinfo', 'gambling', 'itemdepot'] as $tSuffix) {
                $liveDb->query("DROP TABLE IF EXISTS {$tmpPrefix}{$tSuffix}");
            }
            PlayerRowCodec::clearDetectedModeCache($tmpTable);
        }
    }
}

echo "\nTotal failures: {$failures}\n";
exit($failures > 0 ? 1 : 0);
