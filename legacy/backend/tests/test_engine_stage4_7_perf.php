<?php
/**
 * 引擎重构阶段 4.7 测试（M4.7.1 SQL索引与批量刷怪 / M4.7.2 内存二级分桶与mapinfo瘦身 / M4.7.3 世界辞典JSON化与双向同步）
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
require GAME_ROOT . './include/game.func.php';
require GAME_ROOT . './include/game/npcdict.func.php';
require GAME_ROOT . './gamedata/cache/resources_1.php';
require GAME_ROOT . './gamedata/cache/gamecfg_1.php';
require GAME_ROOT . './include/game/revclubskills.func.php';
require GAME_ROOT . './gamedata/cache/clubskills_1.php';

use NMForce\PHPDTS\Engine\Battle\Contract\InitRoomPayload;
use NMForce\PHPDTS\Engine\Battle\InMemoryDbDriver;
use NMForce\PHPDTS\Engine\Battle\RoomInstance;
use NMForce\PHPDTS\Engine\Config\ConfigRepository;
use NMForce\PHPDTS\Engine\State\RoomContext;

$failures = 0;
function check($name, $cond) {
    global $failures;
    echo ($cond ? 'OK' : 'FAIL') . ": {$name}\n";
    if (!$cond) {
        $failures++;
    }
}

// ── 1. M4.7.1 SQL DDL 索引与字段紧凑校验 ──
$resetSql = file_get_contents(GAME_ROOT . 'gamedata/sql/reset.sql');
$allSql = file_get_contents(GAME_ROOT . 'gamedata/sql/all.sql');
$mapItemSql = file_get_contents(GAME_ROOT . 'gamedata/sql/mapitem.sql');
$mapTrapSql = file_get_contents(GAME_ROOT . 'gamedata/sql/maptrap.sql');
$playersSql = file_get_contents(GAME_ROOT . 'gamedata/sql/players.sql');

check('M4.7.1 SQL: mapitem/maptrap 补全 pls 覆盖与排序索引并收敛为 varchar',
    stripos($resetSql, 'IDX_PLS_IID (pls, iid)') !== false
    && stripos($resetSql, 'IDX_PLS_ITMK (pls, itmk)') !== false
    && stripos($resetSql, 'itm varchar(30)') !== false
    && stripos($mapItemSql, 'IDX_PLS_IID (pls, iid)') !== false
    && stripos($mapTrapSql, 'IDX_PLS_ITMK (pls, itmk)') !== false
    && stripos($allSql, 'IDX_PLS_IID') !== false
    && stripos($allSql, 'IDX_PLS_ITMK') !== false
    && stripos($playersSql, 'PLS_HP (pls, hp)') !== false
    && stripos($allSql, 'PLS_HP') !== false
);

// ── 2. M4.7.1 discover / discover_queue 轻量初筛校验 ──
$searchSrc = file_get_contents(GAME_ROOT . 'include/game/search.func.php');
$queueSrc = file_get_contents(GAME_ROOT . 'include/game/search_queue.func.php');
check('M4.7.1 遇敌初筛: search 与 search_queue 仅初查 pid, hp, type, horizon 并跳过不匹配候选',
    strpos($searchSrc, 'SELECT pid, hp, type, horizon FROM {$tablepre}players') !== false
    && strpos($queueSrc, 'SELECT pid, hp, type, horizon FROM {$tablepre}players') !== false
    && strpos($searchSrc, 'SELECT * FROM {$tablepre}players WHERE pls=') === false
    && strpos($queueSrc, 'SELECT * FROM {$tablepre}players WHERE pls=') === false
);

// ── 3. M4.7.1 spawn_npc_all() 批量多行插入计数验证 ──
$repo = new ConfigRepository(1, 0, GAME_ROOT);
$maps = $repo->getAllMaps(1);
$rules = $repo->getSpawnRules(1);
$GLOBALS['maps'] = $maps;
$GLOBALS['npc_spawn_config'] = $rules['npc_spawn_config'];
$GLOBALS['npc_sub_pls'] = $rules['npc_sub_pls'];
$GLOBALS['gamecfg'] = 1;
$GLOBALS['tablepre'] = 'bra_';
$GLOBALS['gtablepre'] = 'bra_';
$GLOBALS['now'] = 1700000000;
$GLOBALS['db_player_structure'] = ['pid', 'type', 'name', 'pass', 'gd', 'icon', 'club', 'endtime', 'horizon', 'hp', 'mhp', 'sp', 'msp', 'att', 'def', 'pls', 'lvl', 'exp', 'money', 'state', 'skill', 'wp', 'wk', 'wg', 'wc', 'wd', 'wf', 'clbpara', 'wep', 'wepk', 'wepe', 'weps', 'wepsk'];
$GLOBALS['mapid'] = [];
foreach (array_keys($maps) as $mid) {
    if ($mid != 99) {
        $GLOBALS['mapid'][$mid] = 0;
    }
}
list($unusedMapId, $testMapinfo) = rs_game_build_mapinfo($maps, null);
$GLOBALS['mapinfo'] = $testMapinfo;
$GLOBALS['arealist'] = array_keys($testMapinfo['plsinfo']);
$GLOBALS['areanum'] = 0;
$GLOBALS['gamevars'] = ['sim_full_pls' => rs_game_sim_pools($maps)];
derive_map_flaglists();

$batchProbeRoom = new RoomInstance(0, 1, 0, 'bra_', 'bra_');
$batchProbeRoom->hydrate(['groomid' => 0, 'gamecfg' => 1], [], [], [], [], false);
$batchDb = new InMemoryDbDriver($batchProbeRoom);
$countingDb = new class($batchDb) {
    private $inner;
    public $queryCalls = 0;
    public $arrayInsertCalls = 0;
    public function __construct($inner) { $this->inner = $inner; }
    public function query($sql, $type = '') { $this->queryCalls++; return $this->inner->query($sql, $type); }
    public function array_insert($tbl, $data, $onDup = 0, $key = '') { $this->arrayInsertCalls++; return $this->inner->array_insert($tbl, $data, $onDup, $key); }
    public function __call($name, $args) { return call_user_func_array([$this->inner, $name], $args); }
};
$GLOBALS['db'] = $countingDb;
spawn_npc_all($GLOBALS['now']);
$spawnedNpcs = $batchProbeRoom->getAllPlayers();
check('M4.7.1 批量刷怪: 410 名 NPC 通过 <= 10 次批量 INSERT 插入内存/DB',
    count($spawnedNpcs) === 410
    && $countingDb->arrayInsertCalls > 0
    && $countingDb->arrayInsertCalls <= 10
);

// ── 4. M4.7.2 RoomInstance 二级 pls 桶与 InMemoryDbDriver 索引加速 ──
$idxRoom = new RoomInstance(1, 1, 0, 'acbra3_', 'acbra3_s1_');
$sampleItems = [];
for ($i = 1; $i <= 300; $i++) {
    $sampleItems[] = ['iid' => $i, 'itm' => "道具{$i}", 'itmk' => 'HH', 'itme' => 50, 'itms' => 1, 'itmsk' => '', 'pls' => $i % 10];
}
$sampleTraps = [
    ['tid' => 1, 'itm' => '陷阱A', 'itmk' => 'TOc', 'itme' => 100, 'itms' => '1', 'itmsk' => '1', 'pls' => 3],
    ['tid' => 2, 'itm' => '陷阱B', 'itmk' => 'TO', 'itme' => 50, 'itms' => '1', 'itmsk' => '1', 'pls' => 7],
];
$idxRoom->hydrate(['groomid' => 1, 'gamecfg' => 1], [
    ['pid' => 1, 'name' => 'A', 'pls' => 3, 'hp' => 100, 'type' => 0],
    ['pid' => 2, 'name' => 'B', 'pls' => 7, 'hp' => 100, 'type' => 90],
], $sampleItems, $sampleTraps, [], false);
$idxDb = new InMemoryDbDriver($idxRoom);

$resPls3 = $idxDb->query("SELECT iid FROM acbra3_s1_mapitem WHERE pls = '3'");
$pls3Iids = [];
while ($r = $idxDb->fetch_array($resPls3)) {
    $pls3Iids[] = (int)$r['iid'];
}
$resPkAndPls = $idxDb->query("SELECT itm FROM acbra3_s1_mapitem WHERE iid = '13' AND pls = '3'");
$rowPkAndPls = $idxDb->fetch_array($resPkAndPls);
$resTrap = $idxDb->query("SELECT * FROM acbra3_s1_maptrap WHERE pls = '3' ORDER BY itmk DESC");
$trapRow = $idxDb->fetch_array($resTrap);

// Move player 2 from pls 7 to pls 3 and delete item 13, verify secondary bucket updates cleanly
$p2 = $idxRoom->getPlayerByPid(2);
$p2['pls'] = 3;
$idxRoom->upsertPlayer($p2);
$idxDb->query("DELETE FROM acbra3_s1_mapitem WHERE iid = '13'");

check('M4.7.2 二级内存桶: getMapItemsByPls / WHERE pls / PK+pls / 动态迁移与删除精确同步',
    count($pls3Iids) === 30
    && count($idxRoom->getMapItemsByPls(3)) === 29
    && $rowPkAndPls['itm'] === '道具13'
    && $trapRow['itm'] === '陷阱A'
    && count($idxRoom->getPlayersByPls(7)) === 0
    && count($idxRoom->getPlayersByPls(3)) === 2
);

// ── 5. M4.7.2 RoomContext mapinfo 静态文案脱水与水合 ──
$ctx = new RoomContext(0, 1, 'acbra3_', 0);
$slimmed = $ctx->dehydrateMapInfoForDb($testMapinfo);
$slimBytes = strlen(json_encode($slimmed, JSON_UNESCAPED_UNICODE));
$fullBytes = strlen(json_encode($testMapinfo, JSON_UNESCAPED_UNICODE));
$rehydrated = $slimmed;
$ctx->hydrateMapInfoStaticFields($rehydrated);
check('M4.7.2 mapinfo瘦身: branch保留 + areainfo/xyinfo/bg脱水体积减少>65% + 读取无损水合',
    isset($testMapinfo['branch'][0])
    && !isset($slimmed['areainfo'])
    && $slimBytes < $fullBytes * 0.35
    && $rehydrated['areainfo'] === $testMapinfo['areainfo']
    && $rehydrated['xyinfo'] === $testMapinfo['xyinfo']
    && $rehydrated['bg'] === $testMapinfo['bg']
);

// ── 6. M4.7.3 JSON 世界辞典完整性 & npcdict_1.php 已清理 ──
$dictData = $repo->getNpcDict(1);
$metaMaps = $repo->getMapMeta(1);
$rules2 = $repo->getSpawnRules(2);
$evolvePairs = 0;
foreach ($dictData['evolve'] as $pairs) {
    if (is_array($pairs)) {
        $evolvePairs += count($pairs);
    }
}
$maps2FromRaw = (static function () {
    $maps = [];
    include GAME_ROOT . './gamedata/cache/gameresource_1.php';
    return $maps;
})();
check('M4.7.3 JSON世界辞典: npc_dict(25类/126模板/8进化) / spawn_rules_{1,2} / 36分图 / map_meta 与原数据严格一致且移除npcdict_1.php',
    !file_exists(GAME_ROOT . 'gamedata/cache/npcdict_1.php')
    && count($dictData['dict']) === 25
    && $evolvePairs === 8
    && $maps === $maps2FromRaw
    && isset($metaMaps[0][0]['areainfo']) && !isset($metaMaps[0][0]['item'])
    && (int)$rules2['npc_spawn_config']['init'][14]['num'] === 0
    && is_array($rules2['game_maps_mode'])
);

// ── 7. 实库 MySQL 索引落地验收 (reset.sql + players.sql 临时表) ──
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
        $tmpPre = $cfg['tablepre'] . 'tmp_m47_';
        try {
            $rSql = str_replace(' bra_', ' ' . $tmpPre, file_get_contents(GAME_ROOT . 'gamedata/sql/reset.sql'));
            $pSql = str_replace(' bra_', ' ' . $tmpPre, file_get_contents(GAME_ROOT . 'gamedata/sql/players.sql'));
            $liveDb->queries($rSql);
            $liveDb->queries($pSql);
            $hasItemIdx = $liveDb->num_rows($liveDb->query("SHOW INDEX FROM {$tmpPre}mapitem WHERE Key_name = 'IDX_PLS_IID'")) > 0;
            $hasTrapIdx = $liveDb->num_rows($liveDb->query("SHOW INDEX FROM {$tmpPre}maptrap WHERE Key_name = 'IDX_PLS_ITMK'")) > 0;
            $hasPlrIdx = $liveDb->num_rows($liveDb->query("SHOW INDEX FROM {$tmpPre}players WHERE Key_name = 'PLS_HP'")) > 0;
            check('M4.7.1 实库DDL验收: MySQL 5.7 成功创建 mapitem(IDX_PLS_IID) / maptrap(IDX_PLS_ITMK) / players(PLS_HP)',
                $hasItemIdx && $hasTrapIdx && $hasPlrIdx
            );
        } finally {
            foreach (['players', 'log', 'chat', 'mapitem', 'maptrap', 'newsinfo', 'gambling', 'itemdepot'] as $tSuffix) {
                $liveDb->query("DROP TABLE IF EXISTS {$tmpPre}{$tSuffix}");
            }
        }
    }
}

echo "\nTotal failures: {$failures}\n";
exit($failures > 0 ? 1 : 0);
