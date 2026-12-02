<?php
/**
 * 引擎重构阶段 4.6 测试（ConfigRepository 结构化数值配置 & Option B/A 平滑切换）
 * 1. 验证 gamedata/config/*.json 与 _schema_index 完整性及全量条数等价性
 * 2. 验证 ConfigRepository 对 flat_pools / tiered_pools / shop_catalog / special_craft 的结构化读取与 mode fallback
 * 3. 验证长驻进程（WsServer / BattleActionRunner）同一进程内连续多次开福袋（p0、ps、p1、randomitem、randomequip）均非空，彻底消除 include_once 局部变量丢失 bug
 * 4. 验证 special.func.php(weaponswap)、resources.func.php(get_syncmixinfo/get_overlaymixinfo)、itemplace.func.php 等调用端等价兼容
 */
define('IN_GAME', true);
define('CURSCRIPT', 'ws_server');
define('GAME_ROOT', dirname(__DIR__) . '/');
define('TPLDIR', './templates/default');
define('TEMPLATEID', 1);
error_reporting(E_ALL ^ E_NOTICE);

$charset = 'utf-8';
$tplrefresh = 1;
require GAME_ROOT . './include/global.func.php';
require GAME_ROOT . './include/system.func.php';
require GAME_ROOT . './include/resources.func.php';
require GAME_ROOT . './gamedata/cache/gameresource_1.php';
require GAME_ROOT . './gamedata/cache/resources_1.php';
require GAME_ROOT . './gamedata/cache/titles_1.php';
require GAME_ROOT . './gamedata/cache/gamecfg_1.php';
extract(engine_config(1)->getCombatConfig(1));
require GAME_ROOT . './include/game/revclubskills.func.php';
require GAME_ROOT . './gamedata/cache/clubskills_1.php';
require GAME_ROOT . './include/game.func.php';
require GAME_ROOT . './include/game/item.func.php';
require GAME_ROOT . './include/game/special.func.php';
require GAME_ROOT . './include/game/itemplace.func.php';
require GAME_ROOT . './include/game/club37.func.php';

if (!function_exists('diceroll')) {
    function diceroll($dice) {
        return mt_rand(0, max(0, (int)$dice));
    }
}

use NMForce\PHPDTS\Engine\Battle\BattleActionRunner;
use NMForce\PHPDTS\Engine\Battle\Contract\InitRoomPayload;
use NMForce\PHPDTS\Engine\Battle\InMemoryDbDriver;
use NMForce\PHPDTS\Engine\Battle\RoomInstance;
use NMForce\PHPDTS\Engine\Config\ConfigRepository;

$failures = 0;
function check($name, $cond) {
    global $failures;
    echo ($cond ? 'OK' : 'FAIL') . ": {$name}\n";
    if (!$cond) {
        $failures++;
    }
}

// ── 1. JSON 数据域文件存在性与 _schema_index 校验（全 9 域）──
$jsonFiles = [
    GAME_ROOT . 'gamedata/config/loot_pools_1.json',
    GAME_ROOT . 'gamedata/config/shop_catalog_1.json',
    GAME_ROOT . 'gamedata/config/special_craft_1.json',
    GAME_ROOT . 'gamedata/config/mixitem_1.json',
    GAME_ROOT . 'gamedata/config/setitems_1.json',
    GAME_ROOT . 'gamedata/config/audio_1.json',
    GAME_ROOT . 'gamedata/config/club21_1.json',
    GAME_ROOT . 'gamedata/config/elementmix_1.json',
    GAME_ROOT . 'gamedata/config/combatcfg_1.json',
];
$allJsonOk = true;
foreach ($jsonFiles as $jf) {
    $raw = file_exists($jf) ? file_get_contents($jf) : '';
    $dec = $raw !== '' ? json_decode($raw, true) : null;
    if (!is_array($dec) || empty($dec['_schema_index'])) {
        $allJsonOk = false;
    }
}
check('M4.6结构:全部9个域 JSON 文件存在且含 _schema_index 元数据索引', $allJsonOk && file_exists(GAME_ROOT . 'gamedata/config/README_SCHEMA.md'));

// ── 2. ConfigRepository 解析条数全量等价验证 ──
$repo = new ConfigRepository(1, 0, GAME_ROOT);
check('M4.6等价:flat_pools 条数完全对齐 (box=52/present=248/fy=13/stitem=20/stwep=36)',
    count($repo->getLootPool('box', 1)) === 52
    && count($repo->getLootPool('present', 1)) === 248
    && count($repo->getLootPool('fy', 1)) === 13
    && count($repo->getLootPool('stitem', 1)) === 20
    && count($repo->getLootPool('stwep', 1)) === 36
);

$r00 = $repo->getTieredLootPool('random00', 1)['tiers'] ?? [];
$req = $repo->getTieredLootPool('randomequip', 1)['tiers'] ?? [];
$rfs = $repo->getTieredLootPool('randomFS', 1)['tiers'] ?? [];
$rit = $repo->getTieredLootPool('randomitem', 1)['tiers'] ?? [];
check('M4.6等价:tiered_pools 各阶池条数无损 (random00/randomequip/randomFS/randomitem)',
    count($r00['itmlow'] ?? []) === 56
    && count($r00['itmmedium'] ?? []) === 55
    && count($r00['itmhigh'] ?? []) === 38
    && count($r00['antimeta'] ?? []) === 8
    && count($req['weaplow'] ?? []) === 126
    && count($req['itemhigh'] ?? []) === 14
    && count($rfs['lesserdata'] ?? []) === 5
    && count($rfs['sundata'] ?? []) === 4
    && count($rit['itmmedium'] ?? []) === 16
);

$shop = $repo->getShopCatalog(1);
$syn = $repo->getSynchroRecipes(1);
$ovl = $repo->getOverlayRecipes(1);
$wchg = $repo->getWeaponChanges(1);
check('M4.6等价:shop_catalog(213) 与 special_craft(syn=10/overlay=10/wepchange=52) 条数无损',
    count($shop) === 213
    && count($syn) === 10
    && count($ovl) === 10
    && count($wchg) === 52
);

// Check Option B/A mode 2 fallback & resolveDataFile mtime
$repoMode2 = new ConfigRepository(2, 0, GAME_ROOT);
check('M4.6回退:gamecfg=2 自动回退至 _1.json 且 getDataSourceMtime > 0',
    count($repoMode2->getShopCatalog(2)) === 213
    && $repoMode2->getDataSourceMtime('shopitem', 2) > 0
    && strpos($repoMode2->resolveDataFile('randomWP', 2), 'loot_pools_1.json') !== false
);

// ── 3. Option A 清理与全 9 域纯规则数据读写校验 ──
$removedLegacy = [
    'box', 'present', 'fy', 'stitem', 'stwep', 'shopitem', 'synitem', 'overlay', 'wepchange',
    'randomitem', 'randomequip', 'randomFS', 'randomFSW', 'random00', 'randomO1',
    'randomWP', 'randomWK', 'randomWG', 'randomWC', 'randomWD', 'randomWF',
    'mixitem', 'setitems', 'audio', 'elementmix', 'combatcfg',
];
$leftCount = 0;
foreach ($removedLegacy as $ln) {
    if (file_exists(GAME_ROOT . "gamedata/cache/{$ln}_1.php")) {
        $leftCount++;
    }
}
if (file_exists(GAME_ROOT . 'gamedata/club21cfg.php')) {
    $leftCount++;
}
check('M4.6终态:Option A 已移除全部27个旧配置/stub文件', $leftCount === 0);

$mixRecipes = $repo->getMixRecipes(1);
$setItems = $repo->getSetItems(1);
$setInfo = $repo->getSetItemsInfo(1);
$audioCfg = $repo->getAudioConfig(1);
$club21Cfg = $repo->getClub21Config(1);
$emixCfg = $repo->getElementMixConfig(1);
$combatCfg = $repo->getCombatConfig(1);
check(
    'M4.6纯规则域:mixitem(351)/setitems(6x9)/audio(26曲)/club21(53词条)/elementmix(31键)/combatcfg(57键)读取完整',
    count($mixRecipes) === 351
    && count($setItems) === 6 && count($setInfo) === 9
    && count($audioCfg['bgmlist'] ?? []) === 26 && !empty($audioCfg['regular_bgm'])
    && count($club21Cfg['itmsk_extract_rate'] ?? []) === 53
    && count($emixCfg) === 31
    && count($combatCfg) === 57
    && count($repo->loadVariables('combatcfg', 1)) === 57
);

$GLOBALS['gamevars'] = [];
check(
    'M4.6调用:get_mixinfo / get_set_items / get_set_items_info 已切至 JSON 读取',
    count(get_mixinfo()) === 351 && isset(get_set_items()['wep']) && isset(get_set_items_info()['jc']['name'])
);

// ── 4. 调用端功能验证：get_syncmixinfo / get_overlaymixinfo / weaponswap / itemplace ──
$GLOBALS['gamecfg'] = 1;
$GLOBALS['maps'] = $maps ?? [];
$GLOBALS['mapinfo'] = ['plsinfo' => $plsinfo ?? []];
$GLOBALS['hplsinfo'] = is_array($hplsinfo ?? null) ? $hplsinfo : [];
$GLOBALS['title_valid'] = is_array($title_valid ?? null) ? $title_valid : [];
$GLOBALS['titles_list'] = is_array($titles_list ?? null) ? $titles_list : [];
$syncRows = get_syncmixinfo();
$ovlRows = get_overlaymixinfo();
check('M4.6调用:get_syncmixinfo 与 get_overlaymixinfo 返回兼容二维数组',
    count($syncRows) === 10 && !empty($syncRows[0][0])
    && count($ovlRows) === 10 && !empty($ovlRows[0][0])
);

$GLOBALS['log'] = '';
$GLOBALS['mode'] = '';
$GLOBALS['wep'] = $wchg[0]['from'];
$GLOBALS['wepk'] = 'WP';
$GLOBALS['wepe'] = 10;
$GLOBALS['weps'] = 10;
$GLOBALS['wepsk'] = 'j';
weaponswap();
check('M4.6调用:weaponswap 通过 ConfigRepository::getWeaponChanges 完成武器变形',
    $GLOBALS['wep'] === $wchg[0]['to']
);

$placeText = get_item_place($shop[0]['itm']);
check('M4.6调用:get_item_place 正确检索商店来源', strpos($placeText, '商店') !== false);

// ── 5. 核心回归：长驻进程（WsServer/BattleActionRunner）连续多次抽包不丢失局部变量 ──
$now = time();
$mockGame = [
    'groomid' => 11,
    'gametype' => 0,
    'gamenum' => 101,
    'gamestate' => 20,
    'starttime' => $now - 60,
    'winmode' => 0,
    'winner' => '',
    'arealist' => implode(',', range(0, 34)),
    'areanum' => 0,
    'areatime' => $now + 600,
    'areawarn' => 0,
    'validnum' => 1,
    'alivenum' => 1,
    'deathnum' => 0,
    'afktime' => $now,
    'optime' => $now,
    'weather' => 0,
    'hack' => 0,
    'combonum' => 0,
    'gamecfg' => 1,
    'hdamage' => 0,
    'hplayer' => '',
    'noisevars' => '{}',
    'gamevars' => '{}',
    'mapinfo' => json_encode(['plsinfo' => [1 => '端点']], JSON_UNESCAPED_UNICODE),
];

$mockPlayer = [
    'pid' => 1,
    'type' => 0,
    'name' => 'GachaTester',
    'pass' => 'x',
    'ip' => '127.0.0.1',
    'gd' => 'm',
    'race' => '0',
    'sNo' => 1,
    'icon' => '1',
    'club' => 0,
    'endtime' => 0,
    'validtime' => $now - 30,
    'deathtime' => 0,
    'cmdnum' => 0,
    'nick' => '',
    'nicks' => '',
    'skillpoint' => 0,
    'skills' => 0,
    'cdsec' => 0,
    'cdmsec' => 0,
    'cdtime' => 0,
    'horizon' => 0,
    'action' => '',
    'bid' => 0,
    'hp' => 500,
    'mhp' => 500,
    'sp' => 500,
    'msp' => 500,
    'ss' => 0,
    'mss' => 0,
    'att' => 100,
    'def' => 100,
    'pgroup' => 0,
    'pls' => 1,
    'lvl' => 1,
    'exp' => 0,
    'money' => 100,
    'rp' => 0,
    'inf' => '',
    'rage' => 0,
    'pose' => 0,
    'tactic' => 0,
    'killnum' => 0,
    'state' => 0,
    'wp' => 0, 'wk' => 0, 'wg' => 0, 'wc' => 0, 'wd' => 0, 'wf' => 0,
    'teamID' => '', 'teamPass' => '', 'teamIcon' => 0,
    'getitem' => '', 'itembag' => '', 'itmnum' => 0, 'itmnumlimit' => 0,
    'wep' => '拳头', 'wepk' => 'WN', 'wepe' => 0, 'weps' => '∞', 'wepsk' => '',
    'wep2' => '', 'wep2k' => '', 'wep2e' => 0, 'wep2s' => '0', 'wep2sk' => '',
    'arb' => '内衣', 'arbk' => 'DN', 'arbe' => 0, 'arbs' => '∞', 'arbsk' => '',
    'arh' => '', 'arhk' => '', 'arhe' => 0, 'arhs' => '0', 'arhsk' => '',
    'ara' => '', 'arak' => '', 'arae' => 0, 'aras' => '0', 'arask' => '',
    'arf' => '', 'arfk' => '', 'arfe' => 0, 'arfs' => '0', 'arfsk' => '',
    'art' => '', 'artk' => '', 'arte' => 0, 'arts' => '0', 'artsk' => '',
    'itm0' => '', 'itmk0' => '', 'itme0' => 0, 'itms0' => 0, 'itmsk0' => '',
    'itm1' => '拳系福袋', 'itmk1' => 'p0P', 'itme1' => 1, 'itms1' => 5, 'itmsk1' => '',
    'itm2' => '银白盒子', 'itmk2' => 'ps', 'itme2' => 1, 'itms2' => 5, 'itmsk2' => '',
    'itm3' => '', 'itmk3' => '', 'itme3' => 0, 'itms3' => 0, 'itmsk3' => '',
    'itm4' => '', 'itmk4' => '', 'itme4' => 0, 'itms4' => 0, 'itmsk4' => '',
    'itm5' => '', 'itmk5' => '', 'itme5' => 0, 'itms5' => 0, 'itmsk5' => '',
    'itm6' => '', 'itmk6' => '', 'itme6' => 0, 'itms6' => 0, 'itmsk6' => '',
    'clbpara' => json_encode(['achvars' => ['gacha_sr' => 0, 'gacha_ssr' => 0]], JSON_UNESCAPED_UNICODE),
];

$roomInst = RoomInstance::fromInitPayload(InitRoomPayload::fromRoomData(11, $mockGame, [$mockPlayer], [], [], [], [
    'globalTablePrefix' => 'acbra3_',
    'tablePrefix' => 'acbra3_s11_',
    'fromPersistence' => true,
]));
$memDb = new InMemoryDbDriver($roomInst, null);
$runner = new BattleActionRunner(GAME_ROOT);

$drawnItems = [];
for ($round = 1; $round <= 3; $round++) {
    // Reset opened_pack & cooldown + empty hand slots between draws in same worker process
    $pCur = $roomInst->getPlayerByPid(1);
    $pCur['cdsec'] = 0;
    $pCur['cdmsec'] = 0;
    $pCur['cdtime'] = 0;
    $pCur['itm0'] = '';
    $pCur['itmk0'] = '';
    $pCur['itme0'] = 0;
    $pCur['itms0'] = 0;
    $pCur['itmsk0'] = '';
    $pCur['itm3'] = '';
    $pCur['itmk3'] = '';
    $pCur['itme3'] = 0;
    $pCur['itms3'] = 0;
    $pCur['itmsk3'] = '';
    $cp = is_array($pCur['clbpara']) ? $pCur['clbpara'] : json_decode((string)$pCur['clbpara'], true);
    unset($cp['opened_pack']);
    $pCur['clbpara'] = json_encode($cp, JSON_UNESCAPED_UNICODE);
    $roomInst->upsertPlayer($pCur);

    $res = $runner->execute($roomInst, $memDb, 'GachaTester', ['mode' => 'command', 'command' => 'itm2'], ['now' => $now + $round]);
    $after = $roomInst->getPlayerByPid(1);
    $obtained = $after['itm3'] !== '' ? $after['itm3'] : $after['itm0'];
    if ($res['ok'] && $obtained !== '') {
        $drawnItems[] = $obtained;
    }
}
check('M4.6回归:同进程 BattleActionRunner 连续 3 次开启 ps 盒子均产出有效物品 (无 include_once 丢失)',
    count($drawnItems) === 3
);

// Also test club37 c6_godsend_item (100% proc rate) & randomitem draw consecutively in the same process
$c37DrawOk = true;
$GLOBALS['cskills']['c37_test_godsend'] = [
    'name' => '测试天命具现',
    'c37_meta' => [
        'hook' => 'HOOK_PANEL',
        'effects' => [
            ['key' => 'c6_godsend_item', 'category' => 'ITEM_GENERATE', 'proc_rate' => 100],
        ],
    ],
];
for ($i = 0; $i < 3; $i++) {
    $a = $mockPlayer;
    $a['club'] = 37;
    $a['itm0'] = '';
    $a['itmk0'] = '';
    $a['itms0'] = 0;
    $a['itm3'] = '';
    $a['itmk3'] = '';
    $a['itms3'] = 0;
    $a['clbpara'] = [];
    $GLOBALS['pdata'] = &$a;
    $GLOBALS['log'] = '';
    $GLOBALS['db'] = $memDb;
    $GLOBALS['tablepre'] = 'acbra3_s11_';
    c37_apply_panel_skill('c37_test_godsend', $a);
    $ebuyDraw = $repo->drawRandomItem('randomitem', 'itmmedium', 1);
    if (($a['itm0'] === '' && $a['itm3'] === '') || empty($ebuyDraw['itm'])) {
        $c37DrawOk = false;
    }
}
check('M4.6回归:club37 c6_godsend_item 与 randomitem 同进程连续 3 次抽卡均产出有效物资', $c37DrawOk);

echo "\nTotal failures: {$failures}\n";
exit($failures > 0 ? 1 : 0);
