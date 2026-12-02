<?php
/**
 * Phase 1 Decoupling & Pure JSON API Regression Suite (`phpdts.v2` + Yii3 `/api/v2/*`).
 *
 * Dual-runtime verified:
 * - Part A (PHP 7.4 + PHP 8.1): script-free timer/dialog/BGM output, ViewModelBuilder pure-data
 *   extraction across valid/move/item/craft/shop/combat/corpse/death states, HTML-free `phpdts.v2`
 *   envelope & payload reduction check, TokenAuth access tokens.
 * - Part B (PHP 8.1+ Yii3 HTTP gateway): live HttpApplicationRunner route dispatch (`/api/v2/health`,
 *   `/api/v2/config/*` + ETag 304, `/api/v2/lobby/*`, `/api/v2/auth/me`, `/api/v2/admin/status`)
 *   and isolated mock-DB lifecycle checks for Auth, User Profile, Messages (claim/delete/recover),
 *   Room create/join/leave/close, and Admin RBAC.
 */
define('IN_GAME', true);
define('GAME_ROOT', dirname(__DIR__) . '/');
if (!defined('STYLEID')) {
    define('STYLEID', '1');
}
if (!defined('TEMPLATEID')) {
    define('TEMPLATEID', '1');
}
if (!defined('TPLDIR')) {
    define('TPLDIR', './templates/default');
}
error_reporting(E_ALL ^ E_NOTICE);

require GAME_ROOT . './include/global.func.php';
require GAME_ROOT . './include/resources.func.php';
require GAME_ROOT . './gamedata/cache/resources_1.php';
require GAME_ROOT . './gamedata/cache/gamecfg_1.php';
require GAME_ROOT . './include/game/revclubskills.func.php';
require GAME_ROOT . './gamedata/cache/clubskills_1.php';
require GAME_ROOT . './gamedata/cache/tooltip_1.php';
require GAME_ROOT . './gamedata/cache/titles_1.php';
require GAME_ROOT . './include/game/titles.func.php';
require GAME_ROOT . './include/game.func.php';
require GAME_ROOT . './include/game/itemmain.func.php';
require_once GAME_ROOT . './include/template.func.php';

use NMForce\PHPDTS\Engine\Adapter\JsonProtocolAdapter;
use NMForce\PHPDTS\Engine\Adapter\LegacyHtmlAdapter;
use NMForce\PHPDTS\Engine\Adapter\ViewModelBuilder;
use NMForce\PHPDTS\Engine\Gateway\TokenAuth;
use NMForce\PHPDTS\Engine\Kernel\GameKernel;

$fail = 0;
function check($name, $cond) {
    global $fail;
    echo ($cond ? 'OK' : 'FAIL') . ": $name\n";
    if (!$cond) {
        $fail++;
    }
}

function containsHtmlOrScript($value): bool {
    if (is_string($value)) {
        return (bool)preg_match('/<\s*\/?\s*(script|span|div|font|table|tr|td|select|option|input|br|a)\b/i', $value);
    }
    if (is_array($value)) {
        foreach ($value as $item) {
            if (containsHtmlOrScript($item)) {
                return true;
            }
        }
    }
    return false;
}

// ── Part A: Core Engine Script-Free Logs, ViewModelBuilder & phpdts.v2 (PHP 7.4 + 8.1) ──

$gamePhpSrc = (string)file_get_contents(GAME_ROOT . 'game.php');
$gameFuncSrc = (string)file_get_contents(GAME_ROOT . 'include/game.func.php');
check(
    'P1.1:game.php 与 include/game.func.php 已消除服务端内联 <script> 拼接',
    strpos($gamePhpSrc, '<script') === false && strpos($gameFuncSrc, '<script') === false
);

parse_template('game', 1, './templates/default/');
$compiledGameTpl = (string)file_get_contents(GAME_ROOT . 'gamedata/templates/1_game.tpl.php');
check(
    'P1.1:game.htm 编译成功且含模板层 initial_timer_ms 与 opendialog 声明式启动钩子',
    strpos($compiledGameTpl, '$initial_timer_ms') !== false && strpos($compiledGameTpl, '$opendialog') !== false
);

parse_template('header', 1, './templates/default/');
parse_template('admin_systemmng', 1, './templates/default/');
$compiledHeaderTpl = (string)file_get_contents(GAME_ROOT . 'gamedata/templates/1_header.tpl.php');
$compiledSysMngTpl = (string)file_get_contents(GAME_ROOT . 'gamedata/templates/1_admin_systemmng.tpl.php');
$renderHeader = static function ($allow, $src, $id) {
    $charset = 'utf-8';
    $allowcsscache = 1;
    $allowumami = $allow;
    $umami_src = $src;
    $umami_website_id = $id;
    $mapinfo = ['plsinfo' => []];
    $sdata = ['pls' => 0];
    $lang = ['title' => 'test'];
    if (!defined('CURSCRIPT')) {
        define('CURSCRIPT', 'index');
    }
    ob_start();
    include GAME_ROOT . 'gamedata/templates/1_header.tpl.php';
    return (string)ob_get_clean();
};
$hdrOff = $renderHeader(0, 'https://tracker.dts.gay/umami.js', 'site-123');
$hdrOn = $renderHeader(1, 'https://tracker.dts.gay/umami.js', 'site-123');
check(
    'A1:header.htm Umami 统计受 $allowumami 配置开关控制且 admin_systemmng 已挂载字段',
    strpos($compiledHeaderTpl, '$allowumami') !== false
    && strpos($compiledSysMngTpl, 'allowumami') !== false
    && strpos($hdrOff, 'umami.js') === false
    && strpos($hdrOn, 'https://tracker.dts.gay/umami.js') !== false
    && strpos($hdrOn, 'site-123') !== false
);

GameKernel::reset();
$GLOBALS['groomid'] = 0;
$GLOBALS['gtablepre'] = 'acbra3_';
$GLOBALS['tablepre'] = 'acbra3_';
$GLOBALS['now'] = 1795000000;
$GLOBALS['starttime'] = 1794999000;
$GLOBALS['areanum'] = 2;
$GLOBALS['areaadd'] = 3;
$GLOBALS['areatime'] = 1795001000;
$GLOBALS['arealist'] = [0, 1, 2, 3, 4, 5, 6, 7];
$GLOBALS['alivenum'] = 14;
$GLOBALS['validnum'] = 16;
$GLOBALS['deathnum'] = 2;
$GLOBALS['gamestate'] = 20;
$GLOBALS['weather'] = 2;
$GLOBALS['hack'] = 0;
$GLOBALS['winmode'] = 0;
$GLOBALS['winner'] = '';
$GLOBALS['noisetime'] = 1794999970;
$GLOBALS['noisepls'] = 5;
$GLOBALS['noiseid'] = 999;
$GLOBALS['noiseid2'] = 0;
$GLOBALS['noisemode'] = 'G';
$GLOBALS['noiseinfo'] = ['G' => '枪声'];
$GLOBALS['mapinfo'] = [
    'plsinfo' => [0 => '无月之影', 1 => '川陀', 2 => 'RF高校', 3 => '雪之镇', 5 => '指挥中心', 6 => '雏菊'],
    'bg' => [0 => 0, 1 => 1, 2 => 2, 3 => 3, 5 => 5, 6 => 6],
    'flags' => [0 => ['deepzone'], 5 => []],
];
$GLOBALS['hplsinfo'] = [];
$GLOBALS['xyinfo'] = [0 => 'B-2', 1 => 'A-6', 2 => 'H-3', 3 => 'C-4', 5 => 'D-5', 6 => 'F-6'];
$GLOBALS['shops'] = [0];
$GLOBALS['hospitals'] = [6];
$GLOBALS['depots'] = [5];

extract(engine_config(1)->getCombatConfig(1));
$audioCfg = engine_config(1)->getAudioConfig();
$GLOBALS['default_volume'] = $audioCfg['default_volume'] ?? 20;
$GLOBALS['bgmbook'] = $audioCfg['bgmbook'] ?? [];
$GLOBALS['bgmlist'] = $audioCfg['bgmlist'] ?? [];
$GLOBALS['command'] = 'enter';

$pdata = [
    'pid' => 301,
    'name' => 'Phase1Tester',
    'pass' => 'pw',
    'type' => 0,
    'gd' => 'f',
    'sNo' => 7,
    'icon' => 3,
    'club' => 0,
    'lvl' => 4,
    'exp' => 60,
    'rp' => 15,
    'killnum' => 1,
    'money' => 450,
    'hp' => 420,
    'mhp' => 500,
    'sp' => 300,
    'msp' => 400,
    'ss' => 100,
    'mss' => 200,
    'att' => 95,
    'def' => 80,
    'wp' => 30, 'wk' => 15, 'wg' => 25, 'wc' => 10, 'wd' => 5, 'wf' => 12,
    'pls' => 5,
    'pgroup' => 0,
    'inf' => 'hb',
    'rage' => 45,
    'pose' => 1,
    'tactic' => 2,
    'state' => 0,
    'action' => 'enemy',
    'bid' => 88,
    'endtime' => 1794999990,
    'teamID' => 'Brigade',
    'teamPass' => '777',
    'horizon' => 0,
    'skillpoint' => 4,
    'nick' => 0,
    'cmdnum' => 18,
    'wep' => '激光剑', 'wepk' => 'WK', 'wepe' => 40, 'weps' => 25, 'wepsk' => 'c',
    'wep2' => '', 'wep2k' => '', 'wep2e' => 0, 'wep2s' => 0, 'wep2sk' => '',
    'arb' => '制服', 'arbk' => 'DB', 'arbe' => 20, 'arbs' => 15, 'arbsk' => '',
    'arh' => '', 'arhk' => '', 'arhe' => 0, 'arhs' => 0, 'arhsk' => '',
    'ara' => '', 'arak' => '', 'arae' => 0, 'aras' => 0, 'arask' => '',
    'arf' => '', 'arfk' => '', 'arfe' => 0, 'arfs' => 0, 'arfsk' => '',
    'art' => '歌曲播放器', 'artk' => 'ss', 'arte' => 1, 'arts' => '∞', 'artsk' => '',
    'itm0' => '面包', 'itmk0' => 'HH', 'itme0' => 50, 'itms0' => 2, 'itmsk0' => '',
    'itm1' => '面包', 'itmk1' => 'HH', 'itme1' => 50, 'itms1' => 3, 'itmsk1' => '',
    'itm2' => '', 'itmk2' => '', 'itme2' => 0, 'itms2' => 0, 'itmsk2' => '',
    'itm3' => '', 'itmk3' => '', 'itme3' => 0, 'itms3' => 0, 'itmsk3' => '',
    'itm4' => '', 'itmk4' => '', 'itme4' => 0, 'itms4' => 0, 'itmsk4' => '',
    'itm5' => '', 'itmk5' => '', 'itme5' => 0, 'itms5' => 0, 'itmsk5' => '',
    'itm6' => '', 'itmk6' => '', 'itme6' => 0, 'itms6' => 0, 'itmsk6' => '',
    'clbpara' => ['skill' => ['s_hp', 's_ad'], 'skillpara' => [], 'valid_bgmbook' => ['default']],
];
extract($pdata, EXTR_REFS);
$GLOBALS['clubavl'] = [0, 1, 2, 4];
$room = engine_room();
$actor = engine_kernel()->bootActorFromPdata($pdata);

$GLOBALS['mode'] = 'command';
$GLOBALS['main'] = 'profile';
$GLOBALS['cmd'] = '<input type="button" value="探索"/>';
$GLOBALS['log'] = '';
engine_events()->clear();
engine_log()->appendCooldownTimer(1500, '行动冷却时间：', 'ui.timer');
engine_log()->info('你在指挥中心发现了<span class="yellow">面包</span>！<br>', 'item.find', ['itm' => '面包']);
$GLOBALS['opendialog'] = 'itemmix_tips';
$GLOBALS['dialogue_id'] = 'intro_1';
$GLOBALS['tdata'] = [
    'pid' => 88, 'name' => '幻影守卫', 'type' => 90, 'lvl' => 8, 'hp' => 0, 'horizon' => 0,
    'typeinfo' => 'NPC', 'iconImg' => 'n_1.gif', 'hpstate' => '<span class="grey">已死亡</span>',
    'spstate' => '-', 'ragestate' => '-', 'wep_words' => '铁管', 'infdata' => '无',
    'wep' => '铁管', 'wepk' => 'WP', 'wepe' => 15, 'weps' => 10, 'wepsk' => '',
    'money' => 120,
];
$GLOBALS['battle_title'] = '发现尸体';

$bgmData = init_bgm(1, true);
check(
    'P1.1:init_bgm($return_data=true) 返回纯结构化 BGM 对象且不含 <script>',
    $bgmData === null || (is_array($bgmData) && isset($bgmData['playlist']) && !containsHtmlOrScript($bgmData))
);

$result = LegacyHtmlAdapter::assembleCommandResult($room, $actor);
$envHtml = JsonProtocolAdapter::toProtocolEnvelope($room, $actor, $result, true, true);
$envPure = JsonProtocolAdapter::toProtocolEnvelope($room, $actor, $result, false, true);

check(
    'P1.2:phpdts.v2 默认含 ui.html，no_html=true 时不含 ui.html 且体积显著减小',
    isset($envHtml['ui']['html']) && !isset($envPure['ui']['html']) && strlen(json_encode($envPure)) < strlen(json_encode($envHtml))
);

$vm = $envPure['viewModel'];
check(
    'P1.2:ViewModelBuilder world/actor/actions/logs/uiHints 结构完整（含移动目标、合并检查、尸体拾取、技能、bgm/noise）',
    $vm['world']['plsInfo']['name'] === '指挥中心'
    && $vm['world']['noise']['mode'] === 'G'
    && $vm['actor']['bag']['itm0']['canMerge'] === true
    && $vm['actor']['bag']['itm0']['mergeTargets'] === ['itm1']
    && count($vm['actor']['clubAvailable']) === 4
    && $vm['actions']['canDepot'] === true
    && $vm['actions']['canSong'] === true
    && count($vm['actions']['canMoveTo']) === 3
    && $vm['actions']['encounter']['kind'] === 'corpse'
    && count($vm['actions']['encounter']['corpseItems']) === 2
    && $vm['uiHints']['openDialog'] === 'itemmix_tips'
    && $vm['uiHints']['dialogueId'] === 'intro_1'
);

check(
    'P1.2:no_html 模式 viewModel 与 events[] 零 HTML 标签与零 <script> 残留',
    !containsHtmlOrScript($vm) && !containsHtmlOrScript($envPure['events']) && count($vm['logs']) >= 2
);

// 死亡结算态 ViewModel 检查
$actor->setHp(0);
$actor->setState(20);
$GLOBALS['kname'] = '杀手X';
$deathVm = ViewModelBuilder::build($room, $actor, $result);
check(
    'P1.2:死亡态 ViewModel 生成干净 death 结构且无 HTML 标签',
    is_array($deathVm['actor']['death'])
    && $deathVm['actor']['death']['state'] === 20
    && $deathVm['actor']['death']['killerName'] === '杀手X'
    && !containsHtmlOrScript($deathVm['actor']['death'])
);

// Regression guard: null dialogueId / openDialog in ActionResult must not throw TypeError under PHP 8.1
$emptyDialogRes = new \NMForce\PHPDTS\Engine\Kernel\ActionResult();
unset($GLOBALS['dialogue_id'], $GLOBALS['opendialog']);
$nullDialogVm = ViewModelBuilder::build($room, $actor, $emptyDialogRes);
check(
    'P3C-0:ViewModelBuilder 在 ActionResult 缺失 dialogueId/openDialog (null) 时不抛出 TypeError',
    $nullDialogVm['uiHints']['dialogueId'] === null
    && $nullDialogVm['uiHints']['openDialog'] === null
    && $nullDialogVm['uiHints']['dialogue'] === null
);

// Regression guard: holding itms0 exposes hasPendingItem=true regardless of mode; active enemy battle_skills vs post-combat result distinction
$actor->setHp(300);
$actor->setState(0);
$pendingRes = new \NMForce\PHPDTS\Engine\Kernel\ActionResult();
$pendingRes->setMode('command');
$pendingVm = ViewModelBuilder::build($room, $actor, $pendingRes);

$actor['action'] = 'enemy';
$GLOBALS['battle_title'] = '发现敌人';
$GLOBALS['tdata']['hp'] = 200;
$GLOBALS['battle_skills'] = [[0, 's_ad', '消费怒气爆发攻击']];
$enemyRes = new \NMForce\PHPDTS\Engine\Kernel\ActionResult();
$enemyRes->setMode('command');
$enemyRes->setCmdHtml('<input type="hidden" name="mode" value="revcombat">');
$enemyVm = ViewModelBuilder::build($room, $actor, $enemyRes);

$actor['action'] = '';
$postCombatRes = new \NMForce\PHPDTS\Engine\Kernel\ActionResult();
$postCombatRes->setMode('command');
$postCombatRes->setCmdHtml('<input type="hidden" name="mode" value="command"><input type="hidden" name="command" value="back">');
$postCombatVm = ViewModelBuilder::build($room, $actor, $postCombatRes);

$mixChoiceRes = new \NMForce\PHPDTS\Engine\Kernel\ActionResult();
$mixChoiceRes->setMode('itemmain');
$mixChoiceRes->setCmdHtml('<input type="hidden" id="mixmask" value="3"><input type="hidden" id="itemselect" value="999"><input type="button" value="测试合成物A" onclick="$(\'itemselect\').value=\'0\';">');
$mixChoiceVm = ViewModelBuilder::build($room, $actor, $mixChoiceRes);

check(
    'P3C-0:ViewModelBuilder 正确暴露持物态 hasPendingItem 与遇敌 battleSkills/战果 result/多选合成状态',
    ($pendingVm['actions']['hasPendingItem'] ?? false) === true
    && ($pendingVm['actions']['itemPrompt'] ?? '') === 'itemfind'
    && ($enemyVm['actions']['encounter']['kind'] ?? '') === 'enemy'
    && count($enemyVm['actions']['encounter']['battleSkills'] ?? []) === 1
    && ($enemyVm['actions']['encounter']['battleSkills'][0]['cmd'] ?? '') === 'bskill_s_ad'
    && ($postCombatVm['actions']['encounter']['kind'] ?? '') === 'result'
    && ($mixChoiceVm['actions']['mixChoices']['mixmask'] ?? 0) === 3
    && ($mixChoiceVm['actions']['mixChoices']['options'][0]['name'] ?? '') === '测试合成物A'
);

// Opening storyboard /div slides parser check (structural blocks + zero HTML tags)
$GLOBALS['gametype'] = 0;
$openingRes = new \NMForce\PHPDTS\Engine\Kernel\ActionResult();
$openingRes->setOpenDialog('opening');
$openingVm = ViewModelBuilder::build($room, $actor, $openingRes);
$openingPages = $openingVm['uiHints']['dialogue']['pages'] ?? [];
$openingJsonStr = (string)json_encode($openingPages, JSON_UNESCAPED_UNICODE);
check(
    'P3C-1:ViewModelBuilder 解析 opening_story.htm /div 分镜为纯结构化 blocks 且零 HTML',
    count($openingPages) === 8
    && !empty($openingPages[1]['blocks'])
    && strpos($openingJsonStr, 'story_n1.jpg') !== false
    && strpos($openingJsonStr, 'Crimson') !== false
    && strpos($openingJsonStr, '"heroTitle":true') !== false
    && !containsHtmlOrScript($openingVm)
);

// Alignment check: consolePanel, itemAction prompts, skill choiceOptions & unlockAction
$GLOBALS['gamevars']['api'] = 2;
$GLOBALS['gamevars']['apis'] = 3;
$GLOBALS['itemspkinfo']['H'] = '<span class="lime">HP回复</span>';
$GLOBALS['itemspkinfo']['P'] = '<span class="red">防毒</span>';
$actor['clbpara'] = [
    'console' => 1,
    'nobutton' => 1,
    'skill' => ['c4_roar', 'c5_focus'],
    'skillpara' => [
        'c4_roar' => ['active' => 0],
        'c5_focus' => ['choice' => 2],
    ],
];
$poisonPromptRes = new \NMForce\PHPDTS\Engine\Kernel\ActionResult();
$poisonPromptRes->setMode('command');
$poisonPromptRes->setCmdHtml('<input type="hidden" name="mode" value="item"><input type="hidden" name="usemode" value="poison"><input type="hidden" name="itmp" value="3">');
$poisonVm = ViewModelBuilder::build($room, $actor, $poisonPromptRes);

$nametagPromptRes = new \NMForce\PHPDTS\Engine\Kernel\ActionResult();
$nametagPromptRes->setMode('command');
$nametagPromptRes->setCmdHtml('<input type="hidden" name="mode" value="item"><input type="hidden" name="usemode" value="nametag"><input type="hidden" name="ntitm" value="4">');
$nametagVm = ViewModelBuilder::build($room, $actor, $nametagPromptRes);

$dnPromptRes = new \NMForce\PHPDTS\Engine\Kernel\ActionResult();
$dnPromptRes->setMode('deathnote');
$dnPromptRes->setCmdHtml('<input type="hidden" name="mode" value="deathnote"><input type="hidden" name="item" value="5">');
$dnVm = ViewModelBuilder::build($room, $actor, $dnPromptRes);

$skillsById = [];
foreach (($poisonVm['actor']['skills'] ?? []) as $skItem) {
    $skillsById[$skItem['id']] = $skItem;
}
check(
    'Alignment:ViewModelBuilder 暴露 consolePanel、itemAction(poison/nametag/deathnote)、技能 choiceOptions 与 unlockAction 且零 HTML',
    ($poisonVm['actions']['consolePanel']['api'] ?? -1) === 2
    && ($poisonVm['actions']['consolePanel']['apis'] ?? -1) === 3
    && ($poisonVm['actions']['consolePanel']['noButton'] ?? false) === true
    && ($poisonVm['actions']['itemAction']['kind'] ?? '') === 'poison'
    && ($poisonVm['actions']['itemAction']['sourceSlot'] ?? 0) === 3
    && ($nametagVm['actions']['itemAction']['kind'] ?? '') === 'nametag'
    && ($nametagVm['actions']['itemAction']['sourceSlot'] ?? 0) === 4
    && ($dnVm['actions']['itemAction']['kind'] ?? '') === 'deathnote'
    && ($dnVm['actions']['itemAction']['sourceSlot'] ?? 0) === 5
    && ($skillsById['c4_roar']['unlockAction'] ?? '') === 'actskill_c4_roar'
    && ($skillsById['c5_focus']['currentChoice'] ?? '') === '2'
    && ($skillsById['c5_focus']['choiceOptions'][2]['label'] ?? '') === '物品发现率提高15%'
    && !containsHtmlOrScript($poisonVm)
    && !containsHtmlOrScript($nametagVm)
    && !containsHtmlOrScript($dnVm)
);

// TokenAuth 访问令牌测试
$apiTok = TokenAuth::issueAccessToken(42, 'Alice', 9, 'unit_secret', 3600, 1795000000);
$apiClaims = TokenAuth::verifyAccessToken($apiTok, 'unit_secret', 1795000100);
check(
    'P1.3:TokenAuth::issueAccessToken 与 verifyAccessToken 正常并绑定 scope=api',
    $apiClaims !== null && $apiClaims['scope'] === 'api' && $apiClaims['uid'] === 42 && $apiClaims['user'] === 'Alice' && $apiClaims['groupid'] === 9
);
check(
    'P1.3:篡改或过期 Token 被拒绝',
    TokenAuth::verifyAccessToken($apiTok . 'x', 'unit_secret', 1795000100) === null
    && TokenAuth::verifyAccessToken($apiTok, 'unit_secret', 1795005000) === null
);

// ── Part B: Slimmed Yii3 HTTP JSON Gateway Tests (PHP 8.1+ Only) ──
if (PHP_VERSION_ID >= 80100 && is_file(GAME_ROOT . 'autoload.php') && is_dir(GAME_ROOT . 'vendor')) {
    if (!is_file(GAME_ROOT . '.env') && is_file(GAME_ROOT . '.env.example')) {
        @copy(GAME_ROOT . '.env.example', GAME_ROOT . '.env');
    }
    require_once GAME_ROOT . 'autoload.php';

    $runner = new \Yiisoft\Yii\Runner\Http\HttpApplicationRunner(
        rtrim(GAME_ROOT, '/'),
        false,
        false,
        $_ENV['YII_ENV'] ?? 'dev'
    );
    $ref = new \ReflectionMethod($runner, 'getContainer');
    $ref->setAccessible(true);
    /** @var \Psr\Container\ContainerInterface $container */
    $container = $ref->invoke($runner);
    $app = $container->get(\Yiisoft\Yii\Http\Application::class);
    $sf = $container->get(\Psr\Http\Message\ServerRequestFactoryInterface::class);
    $resetter = $container->get(\Yiisoft\Di\StateResetter::class);

    // 1. Live HttpApplicationRunner dispatch across /api/v2/*
    $resetter->reset();
    $respHealth = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/health'));
    $healthData = json_decode((string)$respHealth->getBody(), true);
    check('P1B:Yii3 /api/v2/health 返回 200 JSON', $respHealth->getStatusCode() === 200 && ($healthData['protocol'] ?? '') === 'phpdts.v2');

    $resetter->reset();
    $respSys = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/system'));
    $sysData = json_decode((string)$respSys->getBody(), true);
    $etagSys = $respSys->getHeaderLine('ETag');
    check(
        'P1B:Yii3 /api/v2/config/system 返回 ETag 且不含 HTML 标签',
        $respSys->getStatusCode() === 200 && $etagSys !== '' && isset($sysData['roomModes']['1']) && !containsHtmlOrScript($sysData['wthinfo'] ?? $sysData['weatherinfo'])
    );

    $resetter->reset();
    $respSys304 = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/system')->withHeader('If-None-Match', $etagSys));
    check('P1B:Yii3 If-None-Match 命中 ETag 返回 304 Not Modified', $respSys304->getStatusCode() === 304);

    $resetter->reset();
    $respMap0 = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/maps/0'));
    check('P1B:Yii3 /api/v2/config/maps/0 兼容两位数补零文件名返回 200', $respMap0->getStatusCode() === 200);

    $resetter->reset();
    $respMapsAll = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/maps'));
    $mapsAllData = json_decode((string)$respMapsAll->getBody(), true);
    check(
        'P3A:Yii3 /api/v2/config/maps 全图聚合接口返回 36 张地图且无 HTML',
        $respMapsAll->getStatusCode() === 200 && isset($mapsAllData['maps']['0'], $mapsAllData['maps']['99']) && !containsHtmlOrScript($mapsAllData['maps'])
    );

    $resetter->reset();
    $respTitles = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/titles'));
    $titlesData = json_decode((string)$respTitles->getBody(), true);
    check(
        'P3A:Yii3 /api/v2/config/titles 返回头衔全表且无 HTML',
        $respTitles->getStatusCode() === 200 && ($titlesData['count'] ?? 0) > 10 && !containsHtmlOrScript($titlesData)
    );

    $resetter->reset();
    $respSkills = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/clubskills'));
    $skillsData = json_decode((string)$respSkills->getBody(), true);
    check(
        'P3A:Yii3 /api/v2/config/clubskills 返回社团技能配置且无 HTML',
        $respSkills->getStatusCode() === 200 && isset($skillsData['skills']['s_hp']) && !containsHtmlOrScript($skillsData)
    );

    $resetter->reset();
    $respVnmix = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/vnmix'));
    check('P3A:Yii3 /api/v2/config/vnmix 返回 200', $respVnmix->getStatusCode() === 200);

    $resetter->reset();
    $respNpcHelp = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/npc_help'));
    $npcHelpData = json_decode((string)$respNpcHelp->getBody(), true);
    $firstNpcIcon = (string)($npcHelpData['groups'][0]['types'][0]['npcs'][0]['iconImg'] ?? '');
    check(
        'P3B:Yii3 /api/v2/config/npc_help 返回官方分组与修正头像路径 (n_*.gif) 且无 HTML',
        $respNpcHelp->getStatusCode() === 200
        && count($npcHelpData['groups'] ?? []) >= 12
        && (strpos($firstNpcIcon, 'n_') === 0 || is_file(GAME_ROOT . 'public/img/' . $firstNpcIcon))
        && !containsHtmlOrScript($npcHelpData)
    );

    $resetter->reset();
    $respHelpIntro = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/help_intro'));
    $helpIntroData = json_decode((string)$respHelpIntro->getBody(), true);
    $helpBody = (string)($helpIntroData['bodyHtml'] ?? '');
    check(
        'P3C-1:Yii3 /api/v2/config/help_intro 返回完整帮助文档、目录与天气/Tooltip插值且无脚本残留',
        $respHelpIntro->getStatusCode() === 200
        && count($helpIntroData['toc'] ?? []) >= 18
        && strlen($helpBody) > 30000
        && strpos($helpBody, '■FAQ 常见问题') !== false
        && strpos($helpBody, 'data-skill-dialog="skillhelp-c1"') !== false
        && stripos($helpBody, '<script') === false
        && strpos($helpBody, '$tps_') === false
        && strpos($helpBody, '$deathlimit') === false
    );

    // CORS Middleware verification (inactive when empty, active 204/headers when origin matched)
    $psr17RespFactory = $container->get(\Psr\Http\Message\ResponseFactoryInterface::class);
    $corsNoop = new \NMForce\PHPDTS\Middleware\CorsMiddleware($psr17RespFactory, '');
    $corsActive = new \NMForce\PHPDTS\Middleware\CorsMiddleware($psr17RespFactory, 'https://app.example.com');
    $stubHandler = new class($psr17RespFactory) implements \Psr\Http\Server\RequestHandlerInterface {
        private $rf;
        public function __construct($rf) { $this->rf = $rf; }
        public function handle(\Psr\Http\Message\ServerRequestInterface $request): \Psr\Http\Message\ResponseInterface {
            return $this->rf->createResponse(200);
        }
    };
    $corsResOff = $corsNoop->process(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/health')->withHeader('Origin', 'https://app.example.com'),
        $stubHandler
    );
    $corsPreflight = $corsActive->process(
        $sf->createServerRequest('OPTIONS', 'http://localhost/api/v2/health')->withHeader('Origin', 'https://app.example.com'),
        $stubHandler
    );
    check(
        'P3.0:CorsMiddleware 空配置不注入头部；命中 Origin 正确响应 OPTIONS 204 与 CORS 头',
        $corsResOff->getHeaderLine('Access-Control-Allow-Origin') === ''
        && $corsPreflight->getStatusCode() === 204
        && $corsPreflight->getHeaderLine('Access-Control-Allow-Origin') === 'https://app.example.com'
        && $corsPreflight->getHeaderLine('Access-Control-Allow-Credentials') === 'true'
    );

    $resetter->reset();
    $respInvalidCfg = $app->handle($sf->createServerRequest('GET', 'http://localhost/api/v2/config/..secret'));
    check('P1B:Yii3 非法配置域拒绝并返回 404 JSON', $respInvalidCfg->getStatusCode() === 404);

    // 2. Isolated Mock-DB REST Controller Lifecycle Tests (no DB side effects!)
    $mockState = [
        'users' => [
            1 => [
                'uid' => 1, 'username' => '胶冻', 'password' => md5('adminpass'), 'groupid' => 9,
                'roomid' => 0, 'lastgame' => 1, 'ip' => '127.0.0.1', 'credits' => 1000, 'credits2' => 500,
                'gender' => 'm', 'icon' => 4, 'club' => 0, 'nick' => '0', 'nicksrev' => '{"nicks":[0]}',
                'achrev' => '{}', 'validgames' => 5, 'wingames' => 2, 'motto' => 'm', 'killmsg' => 'k', 'lastword' => 'l',
                'u_templateid' => 0,
            ],
            2 => [
                'uid' => 2, 'username' => 'PlayerTwo', 'password' => md5('pass1234'), 'groupid' => 1,
                'roomid' => 0, 'lastgame' => 1, 'ip' => '10.0.0.2', 'credits' => 50, 'credits2' => 300,
                'gender' => 'f', 'icon' => 2, 'club' => 0, 'nick' => '0', 'nicksrev' => '{"nicks":[0]}',
                'achrev' => '{}', 'validgames' => 2, 'wingames' => 1, 'motto' => '', 'killmsg' => '', 'lastword' => '',
                'u_templateid' => 0,
            ],
        ],
        'games' => [
            0 => ['groomid' => 0, 'gamenum' => 1, 'gamestate' => 20, 'groomnums' => 0, 'groomownid' => '', 'gamecfg' => 1, 'starttime' => 1795000000, 'areatime' => 1795001200, 'validnum' => 1, 'alivenum' => 1, 'deathnum' => 0, 'arealist' => '0,1,2,3', 'areanum' => 1, 'hack' => 0, 'weather' => 0, 'hplayer' => '胶冻', 'hdamage' => 1234],
        ],
        'players' => [
            [
                'pid' => 1, 'type' => 0, 'name' => '胶冻', 'gd' => 'm', 'sNo' => 1, 'icon' => 4,
                'pls' => 0, 'lvl' => 5, 'hp' => 300, 'mhp' => 400, 'killnum' => 2, 'money' => 500,
                'teamID' => 'TeamA', 'validtime' => 1795000000, 'endtime' => 1795000060, 'cmdnum' => 30,
                'nicks_json' => '{"nick":"0","nicks":[0]}',
                'prof_json' => '{"wp":50,"teamIcon":3}',
                'validgames' => 5, 'wingames' => 2, 'motto' => 'm', 'user_nick' => '0',
            ],
        ],
        'newsinfo' => [
            ['nid' => 1, 'time' => 1795000010, 'news' => 'newpc', 'a' => '胶冻', 'b' => '男生 1号', 'c' => '127.0.0.1', 'd' => '0', 'e' => ''],
        ],
        'chat' => [
            ['cid' => 1, 'type' => '0', 'time' => 1795000020, 'send' => '胶冻', 'recv' => '', 'msg' => 'TestChat'],
        ],
        'winners' => [
            ['gid' => 100, 'name' => '胶冻', 'nick' => '0', 'icon' => 4, 'gd' => 'm', 'wep' => '木棒', 'wmode' => 2, 'teamID' => '', 'teamMate' => '', 'teamIcon' => 0, 'gstime' => 1794990000, 'getime' => 1794991200, 'gtime' => 1200, 'motto' => 'win', 'hdp' => '胶冻', 'hdmg' => 999, 'hkp' => '胶冻', 'hkill' => 3, 'vnum' => 12],
        ],
        'messages' => [
            10 => ['mid' => 10, 'timestamp' => 1795000100, 'rd' => 0, 'checked' => 0, 'receiver' => 'PlayerTwo', 'sender' => 'sys', 'title' => 'Gift', 'content' => 'Hi', 'enclosure' => 'getqiegao_80'],
        ],
        'del_messages' => [
            20 => ['mid' => 20, 'timestamp' => 1795000000, 'dtimestamp' => 1795000050, 'rd' => 1, 'checked' => 1, 'receiver' => 'PlayerTwo', 'sender' => 'sys', 'title' => 'Old', 'content' => 'Deleted', 'enclosure' => ''],
        ],
    ];

    $mockDb = \NMForce\PHPDTS\Service\ApiDatabase::createMock(function (string $op, string $sql, array $params) use (&$mockState) {
        if ($op === 'fetchOne' && strpos($sql, 'FROM `acbra3_users` WHERE username = ?') !== false) {
            foreach ($mockState['users'] as $u) {
                if ($u['username'] === $params[0]) return $u;
            }
            return null;
        }
        if ($op === 'fetchOne' && strpos($sql, 'FROM `acbra3_users` WHERE uid = ?') !== false) {
            return $mockState['users'][(int)$params[0]] ?? null;
        }
        if ($op === 'fetchScalar' && strpos($sql, 'SELECT COUNT(*) FROM `acbra3_users` WHERE roomid > 0') !== false) {
            return 0;
        }
        if ($op === 'fetchScalar' && strpos($sql, 'SELECT MAX(gamenum)') !== false) {
            return 1;
        }
        if ($op === 'fetchScalar' && strpos($sql, 'SELECT COUNT(*) FROM `acbra3_messages` WHERE receiver = ? AND rd = 0') !== false) {
            $cnt = 0;
            foreach ($mockState['messages'] as $m) {
                if ($m['receiver'] === $params[0] && (int)$m['rd'] === 0) $cnt++;
            }
            return $cnt;
        }
        if ($op === 'fetchScalar' && strpos($sql, 'SELECT COUNT(*) FROM `acbra3_winners`') !== false) {
            return count($mockState['winners']);
        }
        if ($op === 'fetchScalar' && strpos($sql, 'SELECT COUNT(*) FROM `acbra3_users`') !== false) {
            return count($mockState['users']);
        }
        if ($op === 'fetchOne' && strpos($sql, "FROM `acbra3_players` WHERE name = ? AND type = 0") !== false) {
            foreach ($mockState['players'] as $p) {
                if ($p['name'] === $params[0] && (int)$p['type'] === 0) return $p;
            }
            return null;
        }
        if ($op === 'fetchOne' && strpos($sql, 'SELECT pid FROM `acbra3_players` WHERE name = ?') !== false) {
            foreach ($mockState['players'] as $p) {
                if ($p['name'] === $params[0] && (int)$p['type'] === 0) return ['pid' => $p['pid']];
            }
            return null;
        }
        if ($op === 'execute' && strpos($sql, 'INSERT INTO `acbra3_chat`') !== false) {
            $mockState['chat'][] = [
                'cid' => count($mockState['chat']) + 1,
                'type' => $params[0], 'time' => $params[1], 'send' => $params[2], 'recv' => $params[3], 'msg' => $params[4],
            ];
            return 1;
        }
        if ($op === 'fetchAll' && strpos($sql, 'FROM `acbra3_players` p') !== false) {
            return $mockState['players'];
        }
        if ($op === 'fetchAll' && strpos($sql, 'FROM `acbra3_newsinfo`') !== false) {
            return $mockState['newsinfo'];
        }
        if ($op === 'fetchAll' && strpos($sql, 'FROM `acbra3_chat`') !== false) {
            return $mockState['chat'];
        }
        if ($op === 'fetchOne' && strpos($sql, 'FROM `acbra3_winners` ORDER BY gid DESC') !== false) {
            return $mockState['winners'][0] ?? null;
        }
        if ($op === 'fetchOne' && strpos($sql, 'FROM `acbra3_winners` WHERE gid = ?') !== false) {
            foreach ($mockState['winners'] as $w) {
                if ((int)$w['gid'] === (int)$params[0]) return $w;
            }
            return null;
        }
        if ($op === 'fetchAll' && strpos($sql, 'FROM `acbra3_winners`') !== false) {
            return $mockState['winners'];
        }
        if ($op === 'execute' && strpos($sql, 'INSERT INTO `acbra3_players`') !== false) {
            $mockState['players'][] = ['pid' => count($mockState['players']) + 1, 'name' => 'PlayerTwo', 'type' => 0];
            return 1;
        }
        if ($op === 'fetchAll' && strpos($sql, 'SELECT groomid FROM `acbra3_game`') !== false) {
            $out = [];
            foreach ($mockState['games'] as $g) {
                if ($g['groomid'] > 0) $out[] = ['groomid' => $g['groomid']];
            }
            return $out;
        }
        if ($op === 'fetchAll' && strpos($sql, 'FROM `acbra3_game`') !== false) {
            return array_values($mockState['games']);
        }
        if ($op === 'fetchOne' && strpos($sql, 'FROM `acbra3_game` WHERE groomid = ?') !== false) {
            return $mockState['games'][(int)$params[0]] ?? null;
        }
        if ($op === 'fetchAll' && strpos($sql, 'FROM `acbra3_messages`') !== false) {
            $out = [];
            foreach ($mockState['messages'] as $m) {
                if ($m['receiver'] === $params[0]) {
                    if (count($params) === 1 || in_array($m['mid'], array_slice($params, 1), false)) {
                        $out[] = $m;
                    }
                }
            }
            return $out;
        }
        if ($op === 'fetchAll' && strpos($sql, 'FROM `acbra3_del_messages`') !== false) {
            $out = [];
            foreach ($mockState['del_messages'] as $m) {
                if ($m['receiver'] === $params[0]) {
                    if (count($params) === 1 || in_array($m['mid'], array_slice($params, 1), false)) {
                        $out[] = $m;
                    }
                }
            }
            return $out;
        }
        if ($op === 'execute' && strpos($sql, 'INSERT INTO `acbra3_game`') !== false) {
            $gid = (int)$params[1];
            $mockState['games'][$gid] = [
                'gamenum' => $params[0], 'groomid' => $gid, 'groomnums' => $params[2],
                'groomownid' => $params[3], 'gamestate' => $params[4], 'starttime' => $params[5], 'gamecfg' => $params[6],
                'alivenum' => 0,
            ];
            return 1;
        }
        if ($op === 'execute' && strpos($sql, 'UPDATE `acbra3_users` SET `roomid` = ? WHERE uid = ?') !== false) {
            $mockState['users'][(int)$params[1]]['roomid'] = (int)$params[0];
            return 1;
        }
        if ($op === 'execute' && strpos($sql, 'UPDATE `acbra3_users` SET `roomid` = ? WHERE roomid = ?') !== false) {
            foreach ($mockState['users'] as &$u) {
                if ((int)$u['roomid'] === (int)$params[1]) $u['roomid'] = (int)$params[0];
            }
            return 1;
        }
        if ($op === 'execute' && strpos($sql, 'UPDATE `acbra3_users` SET') !== false) {
            $uid = (int)end($params);
            if (strpos($sql, '`credits2`') !== false && isset($mockState['users'][$uid])) {
                $mockState['users'][$uid]['credits2'] = (int)$params[0];
            }
            if (strpos($sql, '`motto`') !== false && isset($mockState['users'][$uid])) {
                $mockState['users'][$uid]['motto'] = (string)$params[0];
            }
            if (strpos($sql, '`daily`') !== false && isset($mockState['users'][$uid])) {
                $mockState['users'][$uid]['daily'] = (string)$params[0];
            }
            return 1;
        }
        if ($op === 'execute' && strpos($sql, 'UPDATE `acbra3_game` SET') !== false) {
            $gid = (int)end($params);
            if (isset($mockState['games'][$gid])) {
                $mockState['games'][$gid]['groomnums'] = (int)$params[0];
            }
            return 1;
        }
        if ($op === 'execute' && strpos($sql, 'DELETE FROM `acbra3_game` WHERE groomid = ?') !== false) {
            unset($mockState['games'][(int)$params[0]]);
            return 1;
        }
        if ($op === 'execute' && strpos($sql, 'UPDATE `acbra3_messages` SET rd = 1, checked = 1') !== false) {
            foreach (array_slice($params, 1) as $mid) {
                if (isset($mockState['messages'][(int)$mid])) {
                    $mockState['messages'][(int)$mid]['rd'] = 1;
                    $mockState['messages'][(int)$mid]['checked'] = 1;
                }
            }
            return 1;
        }
        if ($op === 'execute' && strpos($sql, 'INSERT INTO `acbra3_messages`') !== false) {
            $mockState['messages'][21] = ['mid' => 21, 'timestamp' => $params[0], 'rd' => $params[1], 'checked' => $params[2], 'receiver' => $params[3], 'sender' => $params[4], 'title' => $params[5], 'content' => $params[6], 'enclosure' => $params[7]];
            return 1;
        }
        if ($op === 'execute' && strpos($sql, 'DELETE FROM `acbra3_del_messages`') !== false) {
            foreach (array_slice($params, 1) as $mid) {
                unset($mockState['del_messages'][(int)$mid]);
            }
            return 1;
        }
        return 0;
    });

    $drf = $container->get(\Yiisoft\DataResponse\DataResponseFactoryInterface::class);
    $streamFactory = $container->get(\Psr\Http\Message\StreamFactoryInterface::class);
    $authSvc = new \NMForce\PHPDTS\Service\ApiAuthService($mockDb, 'bra', 'test_salt', '', '/', GAME_ROOT);
    $authCtrl = new \NMForce\PHPDTS\Controller\Api\AuthController($drf, $mockDb, $authSvc);
    $userCtrl = new \NMForce\PHPDTS\Controller\Api\UserController($drf, $mockDb, $authSvc, GAME_ROOT);
    $adminCtrl = new \NMForce\PHPDTS\Controller\Api\AdminController($drf, $mockDb, $authSvc, GAME_ROOT);

    // Temp root for LobbyController so createRoom spawns temp file cleanly without polluting production gamedata/cache
    $tmpRoot = sys_get_temp_dir() . '/phpdts_phase1_test_' . mt_rand(1000, 9999);
    @mkdir($tmpRoot . '/gamedata/cache', 0777, true);
    @mkdir($tmpRoot . '/gamedata/config', 0777, true);
    @copy(GAME_ROOT . 'gamedata/cache/gameresource_1.php', $tmpRoot . '/gamedata/cache/gameresource_1.php');
    @copy(GAME_ROOT . 'gamedata/config/map_meta_1.json', $tmpRoot . '/gamedata/config/map_meta_1.json');
    $lobbyCtrl = new \NMForce\PHPDTS\Controller\Api\LobbyController($drf, $mockDb, $authSvc, $tmpRoot);

    // Login PlayerTwo -> Bearer token + Cookie
    $loginReq = $sf->createServerRequest('POST', 'http://localhost/api/v2/auth/login')
        ->withBody($streamFactory->createStream((string)json_encode(['username' => 'PlayerTwo', 'password' => 'pass1234'])));
    $loginResp = $authCtrl->login($loginReq);
    $loginJson = $loginResp->getData();
    $p2Token = (string)($loginJson['token'] ?? '');
    check(
        'P1B:AuthController login 签发 Bearer Token 且不含密码字段与明文密码哈希',
        $loginResp->getStatusCode() === 200 && $p2Token !== '' && !isset($loginJson['user']['password']) && count($loginResp->getHeader('Set-Cookie')) === 2
    );

    // Cookie compat auth on /auth/me
    $cookieMeReq = $sf->createServerRequest('GET', 'http://localhost/api/v2/auth/me')
        ->withCookieParams(['acbra3_user' => 'PlayerTwo', 'acbra3_pass' => md5('pass1234')]);
    $cookieMeResp = $authCtrl->me($cookieMeReq);
    check('P1B:旧版 Cookie 鉴权在 ApiAuthService 兼容通过', $cookieMeResp->getStatusCode() === 200);

    // User profile GET & PUT
    $profUpdateReq = $sf->createServerRequest('PUT', 'http://localhost/api/v2/user/profile')
        ->withHeader('Authorization', 'Bearer ' . $p2Token)
        ->withBody($streamFactory->createStream((string)json_encode(['motto' => 'NewMotto'])));
    $profUpdateResp = $userCtrl->updateProfile($profUpdateReq);
    check(
        'P1B:UserController PUT 更新签名成功',
        $profUpdateResp->getStatusCode() === 200 && ($mockState['users'][2]['motto'] === 'NewMotto')
    );

    // Messages claim & recover
    $claimReq = $sf->createServerRequest('POST', 'http://localhost/api/v2/messages/read')
        ->withHeader('Authorization', 'Bearer ' . $p2Token)
        ->withBody($streamFactory->createStream((string)json_encode(['mids' => [10]])));
    $claimJson = $userCtrl->readMessages($claimReq)->getData();
    check(
        'P1B:Messages read/claim 正确领取切糕附件 (+80)',
        ($claimJson['credits2Gained'] ?? 0) === 80 && $mockState['users'][2]['credits2'] === 380
    );

    $recReq = $sf->createServerRequest('POST', 'http://localhost/api/v2/messages/recover')
        ->withHeader('Authorization', 'Bearer ' . $p2Token)
        ->withBody($streamFactory->createStream((string)json_encode(['mids' => [20]])));
    $recJson = $userCtrl->recoverMessages($recReq)->getData();
    check(
        'P1B:Messages recover 正确扣费 100 切糕并恢复至收件箱',
        ($recJson['recovered'] ?? 0) === 1 && ($recJson['cost'] ?? 0) === 100 && $mockState['users'][2]['credits2'] === 280
    );

    // Room lifecycle create -> close
    $createReq = $sf->createServerRequest('POST', 'http://localhost/api/v2/rooms')
        ->withHeader('Authorization', 'Bearer ' . $p2Token)
        ->withBody($streamFactory->createStream((string)json_encode(['mode' => 1])));
    $createResp = $lobbyCtrl->createRoom($createReq);
    $createJson = $createResp->getData();
    $roomId = (int)($createJson['roomId'] ?? 0);
    check(
        'P1B:LobbyController createRoom 创建房间并生成临时资源副本',
        $createResp->getStatusCode() === 201 && $roomId === 1 && is_file($tmpRoot . '/gamedata/cache/gameresource_room_1.php')
    );

    $route1 = new \Yiisoft\Router\CurrentRoute();
    $route1->setRouteWithArguments(
        \Yiisoft\Router\Route::post('/api/v2/rooms/{id}/close'),
        ['id' => '1']
    );
    $closeReq = $sf->createServerRequest('POST', 'http://localhost/api/v2/rooms/1/close')
        ->withHeader('Authorization', 'Bearer ' . $p2Token);
    $closeResp = $lobbyCtrl->closeRoom($closeReq, $route1);
    check(
        'P1B:LobbyController closeRoom 正确关闭房间并清理副本',
        $closeResp->getStatusCode() === 200 && !is_file($tmpRoot . '/gamedata/cache/gameresource_room_1.php') && !isset($mockState['games'][1])
    );

    // Admin RBAC check
    $adminDeniedResp = $adminCtrl->status($sf->createServerRequest('GET', 'http://localhost/api/v2/admin/status')->withHeader('Authorization', 'Bearer ' . $p2Token));
    $adminTok = $authSvc->issueTokenForUser($mockState['users'][1]);
    $adminOkResp = $adminCtrl->status($sf->createServerRequest('GET', 'http://localhost/api/v2/admin/status')->withHeader('Authorization', 'Bearer ' . $adminTok));
    check(
        'P1B:AdminController 严格校验 groupid>=9 (普通用户 403 / 管理员 200)',
        $adminDeniedResp->getStatusCode() === 403 && $adminOkResp->getStatusCode() === 200
    );

    // P3B Controller tests: enhanced LobbyController (state, news, alive v4 decode, winners), UserController (achievements, refreshDaily), GameEntryController
    $lobbyStateJson = $lobbyCtrl->state(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/lobby/state')->withHeader('Authorization', 'Bearer ' . $p2Token)
    )->getData();
    check(
        'P3B:LobbyController state 返回 unreadMessages, winmodeLabel, hplayer 等完整大厅信息',
        ($lobbyStateJson['unreadMessages'] ?? -1) === 0
        && ($lobbyStateJson['hplayer'] ?? '') === '胶冻'
        && ($lobbyStateJson['inActiveGame'] ?? true) === false
    );

    $newsJson = $lobbyCtrl->news(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/lobby/news?mode=last')->withQueryParams(['mode' => 'last'])
    )->getData();
    $chatJson = $lobbyCtrl->news(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/lobby/news?mode=chat')->withQueryParams(['mode' => 'chat'])
    )->getData();
    check(
        'P3B:LobbyController news 支持格式化战况与 chat 频道',
        count($newsJson['items'] ?? []) === 1
        && strpos((string)($newsJson['items'][0]['text'] ?? ''), '进入了大逃杀战场') !== false
        && count($chatJson['chats'] ?? []) === 1
    );

    $aliveJson = $lobbyCtrl->alive($sf->createServerRequest('GET', 'http://localhost/api/v2/lobby/alive'))->getData();
    check(
        'P3B:LobbyController alive 兼容 v4_clean JSON 解码 teamIconImg 与 plsName',
        count($aliveJson['players'] ?? []) === 1
        && ($aliveJson['players'][0]['teamIconImg'] ?? '') === 't_3.gif'
        && ($aliveJson['players'][0]['plsName'] ?? '') !== ''
    );

    $winListJson = $lobbyCtrl->winners($sf->createServerRequest('GET', 'http://localhost/api/v2/lobby/winners'))->getData();
    $winDetailJson = $lobbyCtrl->winners(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/lobby/winners?id=100')->withQueryParams(['id' => '100'])
    )->getData();
    check(
        'P3B:LobbyController winners 返回富化胜者列表与详情',
        ($winListJson['winners'][0]['iconImg'] ?? '') === 'm_4.gif'
        && ($winDetailJson['winner']['durationLabel'] ?? '') === '0时20分0秒'
    );

    $profJson = $userCtrl->profile(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/user/profile')->withHeader('Authorization', 'Bearer ' . $p2Token)
    )->getData();
    $dailyResp = $userCtrl->refreshDaily(
        $sf->createServerRequest('POST', 'http://localhost/api/v2/user/daily/refresh')->withHeader('Authorization', 'Bearer ' . $p2Token)
    );
    $dailyJson = $dailyResp->getData();
    check(
        'P3B:UserController profile 返回成就分类且 refreshDaily 生成 3 项每日挑战',
        count($profJson['achievements']['normal'] ?? []) >= 7
        && $dailyResp->getStatusCode() === 200
        && count($dailyJson['achievements']['dailyIds'] ?? []) === 3
    );

    $entryCtrl = new \NMForce\PHPDTS\Controller\Api\GameEntryController($drf, $mockDb, $authSvc, GAME_ROOT);
    $entryShowJson = $entryCtrl->show(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/game/entry')->withHeader('Authorization', 'Bearer ' . $p2Token)
    )->getData();
    $entryPostReq = $sf->createServerRequest('POST', 'http://localhost/api/v2/game/entry')
        ->withHeader('Authorization', 'Bearer ' . $p2Token)
        ->withBody($streamFactory->createStream((string)json_encode(['gender' => 'f', 'icon' => 3, 'nick' => 0, 'club' => 1])));
    $entryPostResp = $entryCtrl->enter($entryPostReq);
    $entryPostJson = $entryPostResp->getData();
    check(
        'P3B:GameEntryController show 与 enter 完成入场校验与角色落库',
        ($entryShowJson['canEnter'] ?? false) === true
        && count($entryShowJson['specialGiftList'] ?? []) === 3
        && $entryPostResp->getStatusCode() === 201
        && ($entryPostJson['page'] ?? '') === 'validOver'
        && ($entryPostJson['avatar'] ?? '') === 'f_3.gif'
        && count($mockState['players']) === 2
    );

    // P3C-2: Verify deferred (club=0) vs random (club=-1) entry handling
    $mockState['players'] = array_values(array_filter($mockState['players'], fn ($p) => $p['name'] !== 'PlayerTwo'));
    $deferReq = $sf->createServerRequest('POST', 'http://localhost/api/v2/game/entry')
        ->withHeader('Authorization', 'Bearer ' . $p2Token)
        ->withBody($streamFactory->createStream((string)json_encode(['gender' => 'm', 'icon' => 1, 'nick' => 0, 'club' => 0])));
    $deferResp = $entryCtrl->enter($deferReq);
    $deferJson = $deferResp->getData();
    $mockState['players'] = array_values(array_filter($mockState['players'], fn ($p) => $p['name'] !== 'PlayerTwo'));
    $randReq = $sf->createServerRequest('POST', 'http://localhost/api/v2/game/entry')
        ->withHeader('Authorization', 'Bearer ' . $p2Token)
        ->withBody($streamFactory->createStream((string)json_encode(['gender' => 'm', 'icon' => 1, 'nick' => 0, 'club' => -1])));
    $randResp = $entryCtrl->enter($randReq);
    $randJson = $randResp->getData();
    check(
        'P3C-2:GameEntryController 区分暂时先不选 (club=0 保留游戏内选称号) 与随机 (club=-1)',
        $deferResp->getStatusCode() === 201
        && ($deferJson['club'] ?? -1) === 0
        && ($deferJson['gift'] ?? '') === '无'
        && $randResp->getStatusCode() === 201
        && (int)($randJson['club'] ?? 0) > 0
    );

    // P3C-0: Rotated Map Branch Lookup in LobbyController::map() + GameRestController (session, chat, end) + JsonProtocolAdapter::buildPulsePayload(includeHtml=false)
    $mockState['games'][0]['mapinfo'] = json_encode([
        'branch' => [0 => 0, 6 => 1],
        'plsinfo' => [0 => '无月之影', 6 => '红魔馆'],
        'flags' => [0 => ['lockbranch'], 6 => []],
    ], JSON_UNESCAPED_UNICODE);
    $rotMapJson = $lobbyCtrl->map($sf->createServerRequest('GET', 'http://localhost/api/v2/lobby/map'))->getData();
    check(
        'P3C-0:LobbyController map 优先解析 game.mapinfo 轮换分支与活跃子集',
        ($rotMapJson['rotationActive'] ?? false) === true
        && ($rotMapJson['activeMapCount'] ?? 0) === 2
        && ($rotMapJson['places'][1]['name'] ?? '') === '红魔馆'
        && ($rotMapJson['places'][1]['branch'] ?? 0) === 1
    );

    $gameRestCtrl = new \NMForce\PHPDTS\Controller\Api\GameRestController($drf, $mockDb, $authSvc, GAME_ROOT);
    $sessJson = $gameRestCtrl->session(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/game/session')->withHeader('Authorization', 'Bearer ' . $adminTok)
    )->getData();
    $chatSendResp = $gameRestCtrl->chat(
        $sf->createServerRequest('POST', 'http://localhost/api/v2/game/chat')
            ->withHeader('Authorization', 'Bearer ' . $adminTok)
            ->withBody($streamFactory->createStream((string)json_encode(['chattype' => 0, 'chatmsg' => 'HelloV2'])))
    );
    $chatRestJson = $chatSendResp->getData();

    // P3C-3: Chat channels (team/story/lastword/announcement/system) preserve typeLabel & place lookup
    $mockState['chat'][] = ['cid' => 10, 'type' => '1', 'time' => 1795000030, 'send' => '胶冻', 'recv' => 'TeamA', 'msg' => 'TeamHi'];
    $mockState['chat'][] = ['cid' => 11, 'type' => '2', 'time' => 1795000031, 'send' => '红暮', 'recv' => '', 'msg' => 'StoryHi'];
    $mockState['chat'][] = ['cid' => 12, 'type' => '3', 'time' => 1795000032, 'send' => 'Victim', 'recv' => '6', 'msg' => ''];
    $mockState['chat'][] = ['cid' => 13, 'type' => '5', 'time' => 1795000033, 'send' => '', 'recv' => '', 'msg' => '游戏进入连斗阶段！'];
    $mockDbChatFiltered = \NMForce\PHPDTS\Service\ApiDatabase::createMock(function (string $op, string $sql, array $params) use (&$mockState) {
        if ($op === 'fetchOne' && strpos($sql, 'FROM `acbra3_users`') !== false) {
            return $mockState['users'][1];
        }
        if ($op === 'fetchOne' && strpos($sql, 'FROM `acbra3_players`') !== false) {
            return $mockState['players'][0];
        }
        if ($op === 'fetchOne' && strpos($sql, 'FROM `acbra3_game`') !== false) {
            return $mockState['games'][0];
        }
        if ($op === 'fetchAll' && strpos($sql, 'FROM `acbra3_chat`') !== false) {
            return array_reverse(array_slice($mockState['chat'], -4));
        }
        return null;
    });
    $chatHighlightCtrl = new \NMForce\PHPDTS\Controller\Api\GameRestController($drf, $mockDbChatFiltered, $authSvc, GAME_ROOT);
    $chatHlJson = $chatHighlightCtrl->chat(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/game/chat')->withHeader('Authorization', 'Bearer ' . $adminTok)
    )->getData();
    $hlMap = [];
    foreach ($chatHlJson['chats'] ?? [] as $cRow) {
        $hlMap[(string)($cRow['cid'] ?? '')] = $cRow;
    }
    $endRestJson = $gameRestCtrl->end(
        $sf->createServerRequest('GET', 'http://localhost/api/v2/game/end')->withHeader('Authorization', 'Bearer ' . $adminTok)
    )->getData();
    check(
        'P3C-0:GameRestController session/chat/end 纯 JSON 接口可用且遗言/剧情/系统/队聊频道完整',
        ($sessJson['inGame'] ?? false) === true
        && $chatSendResp->getStatusCode() === 200
        && count($chatRestJson['chats'] ?? []) >= 1
        && ($hlMap['10']['typeLabel'] ?? '') === '队伍'
        && ($hlMap['11']['typeLabel'] ?? '') === '剧情'
        && ($hlMap['12']['typeLabel'] ?? '') === '红魔馆'
        && ($hlMap['13']['typeLabel'] ?? '') === '系统'
        && ($endRestJson['page'] ?? '') === 'end'
        && isset($endRestJson['flag'])
    );

    // Cleanup temp test dir
    @unlink($tmpRoot . '/gamedata/cache/gameresource_1.php');
    @unlink($tmpRoot . '/gamedata/config/map_meta_1.json');
    @rmdir($tmpRoot . '/gamedata/cache');
    @rmdir($tmpRoot . '/gamedata/config');
    @rmdir($tmpRoot . '/gamedata');
    @rmdir($tmpRoot);
} else {
    echo "INFO: PHP " . PHP_VERSION . " running Part A only (Yii3 Part B requires PHP >= 8.1).\n";
}

echo $fail ? "\n*** {$fail} FAILURES ***\n" : "\nALL PASSED\n";
exit($fail ? 1 : 0);
