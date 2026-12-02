<?php
/**
 * 管理界面配置文件管理（resourcemng/npcdictmng）功能测试
 * 使用 _98 临时配置文件，不触碰真实 _1 数据
 */
define('IN_GAME', TRUE);
define('IN_ADMIN', TRUE);
define('GAME_ROOT', dirname(__DIR__) . '/');
define('TPLDIR', 'templates/default');
define('TEMPLATEID', 1);
require GAME_ROOT.'./include/global.func.php';
include GAME_ROOT.'./include/template.func.php';
include GAME_ROOT.'./include/admin/admin.lang.php';
include GAME_ROOT.'./include/admin/cfgfile.func.php';
$tplrefresh = 1;
$gamecfg = 98;
$GLOBALS['magic_quotes_gpc'] = false;

function adminlog($op,$an1='',$an2='',$an3=''){}

$fail = 0;
function check($name, $cond) {
	global $fail;
	echo ($cond ? 'OK' : 'FAIL') . ": $name\n";
	if(!$cond) $fail++;
}

// npc字段→表单值（结构化typeId=>num输出"typeId:num"；扁平输出"typeId"，与编辑器渲染逻辑一致）
function npcword_of($narr) {
	$narr = $narr ?: Array();
	$keys = array_keys($narr);
	if(!empty($keys) && $keys !== range(0, count($keys) - 1)) {
		$w = Array();
		foreach($narr as $t => $n) $w[] = $t . ':' . $n;
		return implode(',', $w);
	}
	return implode(',', $narr);
}

// 临时文件路径必须显式指定_98，严禁用config()（_98不存在时会回退到_1导致误写误删真实数据）
$res98 = GAME_ROOT.'./gamedata/cache/gameresource_98.php';
$dict98Json = GAME_ROOT.'./gamedata/config/npc_dict_98.json';
if(substr($res98, -15) !== 'resource_98.php' || substr($dict98Json, -16) !== 'npc_dict_98.json') exit('路径守卫失败');

// ── 1. 重建回环：gameresource ──
include config('gameresource', 1);
$orig_maps = $maps;
$orig_spawn = $npc_spawn_config;
$orig_spls = $npc_sub_pls;
regenerate_gameresource_file($res98, $maps, $npc_spawn_config, $npc_sub_pls);
unset($maps, $npc_spawn_config, $npc_sub_pls);
include $res98;
check('gameresource重建后maps一致', $maps == $orig_maps);
check('gameresource重建后spawn配置一致', $npc_spawn_config == $orig_spawn);
check('gameresource重建后sub_pls一致', $npc_sub_pls == $orig_spls);

// ── 2. 重建回环：npc_dict JSON ──
$dictRaw1 = json_decode(file_get_contents(GAME_ROOT.'./gamedata/config/npc_dict_1.json'), true);
$orig_dict = $dictRaw1['npcdict'];
$orig_evo = $dictRaw1['npc_evolve'];
regenerate_json_config_file($dict98Json, $dictRaw1);
$repoNpc98 = new \NMForce\PHPDTS\Engine\Config\ConfigRepository(98, 0, GAME_ROOT);
$loaded98 = $repoNpc98->getNpcDict(98);
check('npc_dict重建后辞典一致', $loaded98['dict'] == $orig_dict);
check('npc_dict重建后进化表一致', $loaded98['evolve'] == $orig_evo);

// ── 3. resourcemng 列表渲染 ──
$command = 'list';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('resourcemng列表含展开按钮', strpos($out, 'expand_0_0') !== false);
check('resourcemng列表含无月之影', strpos($out, '无月之影') !== false);
check('resourcemng列表含待补充标记', strpos($out, '（待补充）') !== false);

// ── 4. resourcemng 展开渲染 ──
$command = 'expand_0_0';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('展开后含plsinfo输入框', strpos($out, 'name="plsinfo"') !== false);
check('展开后含物品行输入', strpos($out, 'name="item_0_area"') !== false);
check('展开后含保存按钮', strpos($out, "value='submit'") !== false);
check('展开后含新增行JS', strpos($out, 'add_item_row') !== false);

// ── 5. resourcemng 保存（改名字+改1行+删1行）──
$b0 = $maps[0][0];
$_POST = Array(
	'mid' => '0',
	'bi' => '0',
	'plsinfo' => gstrfilter('无月之影·改'),
	'xyinfo' => gstrfilter($b0['xyinfo']),
	'bg' => gstrfilter($b0['bg']),
	'areainfo' => gstrfilter($b0['areainfo']),
	'isindoor' => '0',
	'events' => gstrfilter(implode(',', $b0['events'])),
	'npcword' => gstrfilter(npcword_of($b0['npc'])),
	'itemcount' => (string)count($b0['item']),
);
$itemcols = Array('area','num','name','kind','eff','sta','sk');
foreach($b0['item'] as $i => $it) {
	foreach($itemcols as $ci => $c) {
		$_POST["item_{$i}_{$c}"] = gstrfilter((string)$it[$ci]);
	}
}
$editidx = 5;
$delidx = 3;
$_POST["item_{$editidx}_num"] = gstrfilter('12');
$_POST["itemdel_{$delidx}"] = '1';
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
unset($maps);
include $res98;
$nb = $maps[0][0];
check('resourcemng保存:plsinfo已改', $nb['plsinfo'] === '无月之影·改');
check('resourcemng保存:物品行数减1', count($nb['item']) == count($b0['item']) - 1);
check('resourcemng保存:编辑行num改12且保持字符串', $nb['item'][$editidx - 1][1] === '12');
check('resourcemng保存:未改动行严格不变', $nb['item'][0] === $b0['item'][0]);
check('resourcemng保存:删除行后索引前移', $nb['item'][$delidx] === $b0['item'][$delidx + 1]);
check('resourcemng保存:npc未变', $nb['npc'] === $b0['npc']);
check('resourcemng保存:areainfo仅反斜杠规范化', str_replace('\\','',$nb['areainfo']) === str_replace('\\','',$b0['areainfo']));
check('resourcemng保存:提示信息', strpos($saveinfo, '修改') !== false);
check('resourcemng保存:其他地图未受影响', $maps[1][0]['plsinfo'] === $orig_maps[1][0]['plsinfo']);

// ── 6. resourcemng 空修改 ──
$b0 = $maps[0][0];
$_POST = Array(
	'mid' => '0', 'bi' => '0',
	'plsinfo' => gstrfilter($b0['plsinfo']),
	'xyinfo' => gstrfilter($b0['xyinfo']),
	'bg' => gstrfilter($b0['bg']),
	'areainfo' => gstrfilter($b0['areainfo']),
	'isindoor' => '0',
	'events' => gstrfilter(implode(',', $b0['events'])),
	'npcword' => gstrfilter(npcword_of($b0['npc'])),
	'itemcount' => (string)count($b0['item']),
);
foreach($b0['item'] as $i => $it) {
	foreach($itemcols as $ci => $c) {
		$_POST["item_{$i}_{$c}"] = gstrfilter((string)$it[$ci]);
	}
}
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
check('resourcemng空修改:提示无有效修改', strpos($saveinfo, '未检测到') !== false);

// ── 6b. 全图随机池渲染（99不是地图，单独区块）──
$command = 'list';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('列表不含99地图行', strpos($out, '>99-0<') === false);
check('列表含全图随机池区块', strpos($out, '全图随机') !== false);
check('池区含展开按钮expand_99_0', strpos($out, 'expand_99_0') !== false);

$command = 'expand_99_0';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('池展开含物品行输入', strpos($out, 'name="item_0_area"') !== false);
check('池展开含NPC类别输入', strpos($out, 'name="npcword"') !== false);
check('池展开无地图名字段', strpos($out, 'name="plsinfo"') === false);
check('池展开含分页导航', strpos($out, '下一页') !== false);
check('池展开仅渲染第一页100行', substr_count($out, 'name="item_99_area"') == 1 && strpos($out, 'name="item_100_area"') === false);

// ── 6c. 池保存：仅提交第1页（0~99行），改NPC+删1行，其余页保持原样 ──
$p0 = $maps[99][0];
$p0cnt = count($p0['item']);
$_POST = Array(
	'mid' => '99',
	'bi' => '0',
	'npcword' => gstrfilter('14,90'),
	'itemcount' => (string)$p0cnt,
);
for($i = 0; $i < 100 && $i < $p0cnt; $i++) {
	foreach($itemcols as $ci => $c) {
		$_POST["item_{$i}_{$c}"] = gstrfilter((string)$p0['item'][$i][$ci]);
	}
}
$_POST['itemdel_5'] = '1';
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
unset($maps);
include $res98;
$np = $maps[99][0];
check('池保存:npc改为14,90', $np['npc'] === Array(14,90));
check('池保存:仅删除页内1行', count($np['item']) == $p0cnt - 1);
check('池保存:页外行保持原样', $np['item'][100] === $p0['item'][101]);
check('池保存:页内未删行原样', $np['item'][0] === $p0['item'][0]);

// ── 6d. 从备份恢复（撤销6c的保存）──
check('恢复前备份文件已生成', file_exists($res98.'.bak'));
$command = 'restore';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
check('恢复:提示成功', strpos($saveinfo, '已从备份恢复') !== false);
check('恢复:回到6c保存前状态(npc=14,90,91)', $maps[99][0]['npc'] === Array(14,90,91));
check('恢复:池物品数回到原值', count($maps[99][0]['item']) == $p0cnt);
check('恢复:此前保存的地图改动仍在', $maps[0][0]['plsinfo'] === '无月之影·改');

// ── 6e. flags编辑：修改34-0特性，验证保存生效 ──
$_POST = Array(
	'mid' => '34', 'bi' => '0',
	'flagsword' => gstrfilter('deepzone,noesc_tp'),
	'npcword' => gstrfilter(npcword_of($maps[34][0]['npc'])),
	'itemcount' => '0',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
unset($maps);
include $res98;
check('flags保存:34-0改为deepzone,noesc_tp', $maps[34][0]['flags'] === Array('deepzone','noesc_tp'));
check('flags保存:0-0原flags未受影响', $maps[0][0]['flags'] === Array('deepzone','norandom_drop','norandom_npc','lockbranch'));

// ── 6f. flags清空：POST空flagsword → 空数组 ──
$_POST['flagsword'] = gstrfilter('');
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
ob_end_clean();
unset($maps);
include $res98;
check('flags清空:34-0变空数组', $maps[34][0]['flags'] === Array());

// ── 6g. 未POST flagsword（其他字段保存）→ flags保持原样 ──
$_POST = Array(
	'mid' => '34', 'bi' => '0',
	'npcword' => gstrfilter(npcword_of($maps[34][0]['npc'])),
	'itemcount' => '0',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
ob_end_clean();
unset($maps);
include $res98;
check('flags保留:未POST时保持空数组', $maps[34][0]['flags'] === Array());

// ── 6h. flags新增：给原无flags键的1-0加特性 ──
$_POST = Array(
	'mid' => '1', 'bi' => '0',
	'flagsword' => gstrfilter('deepzone'),
	'npcword' => gstrfilter(npcword_of($maps[1][0]['npc'])),
	'itemcount' => '0',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
ob_end_clean();
unset($maps);
include $res98;
check('flags新增:1-0加上deepzone', $maps[1][0]['flags'] === Array('deepzone'));

// ── 6i. flags渲染：展开区含flags输入框 ──
$command = 'expand_0_0';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('flags渲染:展开区含flagsword输入框', strpos($out, 'name="flagsword"') !== false);
check('flags渲染:值含deepzone', strpos($out, 'deepzone') !== false);
check('flags渲染:含flags说明行', strpos($out, 'flags说明') !== false);
$command = 'expand_99_0';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('flags渲染:99池无flagsword输入框', strpos($out, 'name="flagsword"') === false);

// ── 6i2. tag编辑：34-0设growth ──
$_POST = Array(
	'mid' => '34', 'bi' => '0',
	'tagword' => gstrfilter('growth'),
	'itemcount' => '0',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
ob_end_clean();
unset($maps);
include $res98;
check('tag保存:34-0设为growth', isset($maps[34][0]['tag']) && $maps[34][0]['tag'] === 'growth');
check('tag保存:0-0未受影响无tag键', !isset($maps[0][0]['tag']));

// ── 6i3. tag清空：空tagword → 键移除 ──
$_POST['tagword'] = gstrfilter('');
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
ob_end_clean();
unset($maps);
include $res98;
check('tag清空:34-0键移除', !isset($maps[34][0]['tag']));

// ── 6i4. tag非法值拒收（视为未分类）──
$_POST = Array(
	'mid' => '34', 'bi' => '0',
	'tagword' => gstrfilter('evil'),
	'itemcount' => '0',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
ob_end_clean();
unset($maps);
include $res98;
check('tag非法值:evil未生效无键', !isset($maps[34][0]['tag']));

// ── 6i5. 未POST tagword → 保持原样 ──
$_POST = Array(
	'mid' => '34', 'bi' => '0',
	'tagword' => gstrfilter('equip'),
	'itemcount' => '0',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
ob_end_clean();
unset($maps);
include $res98;
check('tag重设:34-0设为equip', isset($maps[34][0]['tag']) && $maps[34][0]['tag'] === 'equip');
$_POST = Array(
	'mid' => '34', 'bi' => '0',
	'itemcount' => '0',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
ob_end_clean();
unset($maps);
include $res98;
check('tag保留:未POST时保持equip', isset($maps[34][0]['tag']) && $maps[34][0]['tag'] === 'equip');

// ── 6i6. tag渲染：展开区含tag下拉/说明/选中态 ──
$command = 'expand_0_0';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('tag渲染:展开区含tag下拉', strpos($out, 'name="tagword"') !== false);
check('tag渲染:含tag说明行', strpos($out, 'tag说明') !== false);
$ptag = strpos($out, '<select name="tagword">');
$seg = substr($out, $ptag, 130);
check('tag渲染:未分类图首项无选中', $ptag !== false && strpos($seg, '<option value="">未分类') !== false && strpos($seg, 'selected') === false);
$command = 'expand_34_0';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('tag渲染:34-0选中equip', strpos($out, 'value="equip" selected') !== false);
$command = 'expand_99_0';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('tag渲染:99池无tag下拉', strpos($out, 'name="tagword"') === false);

// ── 6i7. 批量打标savetags：图级统一写入全部分支 ──
$_POST = Array(
	'tagmap' => gstrfilter(Array(
		'0' => 'growth',
		'2' => 'equip',
		'5' => 'evil',
	)),
);
$command = 'savetags';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
unset($maps);
include $res98;
check('批量:0-0设为growth', isset($maps[0][0]['tag']) && $maps[0][0]['tag'] === 'growth');
check('批量:2双分支统一equip', isset($maps[2][0]['tag']) && $maps[2][0]['tag'] === 'equip' && isset($maps[2][1]['tag']) && $maps[2][1]['tag'] === 'equip');
check('批量:非法值evil→未分类', !isset($maps[5][0]['tag']));
check('批量:未POST的34-0保持equip', isset($maps[34][0]['tag']) && $maps[34][0]['tag'] === 'equip');
check('批量:提示完成', strpos($saveinfo, '批量打标完成') !== false);

// ── 6i8. 批量未改再提交 → 无修改提示 ──
$command = 'savetags';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
check('批量:同值重提无修改', strpos($saveinfo, '未检测到任何修改') !== false);

// ── 6i9. 批量打标区渲染 ──
$command = 'list';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('批量渲染:含保存所有按钮', strpos($out, 'value="保存所有"') !== false);
check('批量渲染:含tagmap下拉', strpos($out, 'name="tagmap[0]"') !== false);
check('批量渲染:2-0下拉选中equip', strpos($out, 'value="equip" selected') !== false);
check('批量渲染:两列均有行', strpos($out, 'tagmap[0]"') !== false && strpos($out, 'tagmap[34]"') !== false);

// ── 6j. npcword结构化语法：32-0保存88:5 ──
$_POST = Array(
	'mid' => '32', 'bi' => '0',
	'npcword' => gstrfilter('88:5'),
	'itemcount' => '0',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
unset($maps);
include $res98;
check('npc语法:32-0保存88:5为结构化', $maps[32][0]['npc'] === Array(88 => 5));

// ── 6k. 混合语法（扁平+结构化）拒绝且保持原值 ──
$_POST['npcword'] = gstrfilter('88, 20:3');
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
unset($maps);
include $res98;
check('npc语法:混合输入被拒绝', strpos($saveinfo, 'NPC类别格式错误') !== false);
check('npc语法:混合输入npc未变(仍88=>5)', $maps[32][0]['npc'] === Array(88 => 5));

// ── 6l. 非法项拒绝 ──
$_POST['npcword'] = gstrfilter('abc');
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$saveinfo = $cmd_info;
ob_end_clean();
unset($maps);
include $res98;
check('npc语法:非法项被拒绝', strpos($saveinfo, 'NPC类别格式错误') !== false);
check('npc语法:非法项npc未变', $maps[32][0]['npc'] === Array(88 => 5));

// ── 6m. npcword结构化渲染 ──
$command = 'expand_32_0';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('npc语法:展开区渲染88:5', strpos($out, '88:5') !== false);
check('npc语法:输入框含新语法提示', strpos($out, 'typeId:数量') !== false);
$command = 'expand_34_0';
ob_start();
include GAME_ROOT.'./include/admin/resourcemng.php';
$out = ob_get_clean();
check('npc语法:34多type结构化渲染(20:10与26:1)', strpos($out, '20:10') !== false && strpos($out, '26:1') !== false);

// ── 7. npcdictmng 列表渲染（基于 _98.json）──
$_GET = Array('cfgver' => '98');
$_POST = Array('cfgver' => '98');
$command = 'list';
ob_start();
include GAME_ROOT.'./include/admin/npcdictmng.php';
$out = ob_get_clean();
check('npcdictmng列表含红暮-自动托管', strpos($out, '红暮-自动托管') !== false);
check('npcdictmng列表含行标识', strpos($out, 'name="rtype_0"') !== false);
check('npcdictmng列表含展开按钮', strpos($out, 'expand_0') !== false);

// ── 8. npcdictmng 展开渲染 ──
$_POST = Array('cfgver' => '98', 'rtype_0' => '1', 'rname_0' => gstrfilter('红暮-自动托管'));
$command = 'expand_0';
ob_start();
include GAME_ROOT.'./include/admin/npcdictmng.php';
$out = ob_get_clean();
check('展开后含mhp输入框', strpos($out, 'name="mhp"') !== false && strpos($out, 'value="7500"') !== false);
check('展开后含武器输入', strpos($out, 'name="wep"') !== false);
check('展开后含描述文本域', strpos($out, 'name="description"') !== false);
check('展开后含clubskillpara', strpos($out, 'name="str_clubskillpara"') !== false);

// ── 9. npcdictmng 保存（mhp+clubskillpara）──
$d1 = $npcdict[1]['红暮-自动托管'];
$csp = $d1['clubskillpara'];
$csp['c4_stable']['lvl'] = 6;
$_POST = Array(
	'cfgver' => '98',
	'typeId' => '1',
	'npcname' => gstrfilter('红暮-自动托管'),
	'mhp' => '8000',
	'str_clubskillpara' => gstrfilter(json_encode($csp, JSON_UNESCAPED_UNICODE)),
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/npcdictmng.php';
$saveinfo = $cmd_info;
ob_end_clean();
$docAfter9 = json_decode(file_get_contents($dict98Json), true);
$nd = $docAfter9['npcdict'][1]['红暮-自动托管'];
check('npcdictmng保存:mhp改8000保持整型', $nd['mhp'] === 8000);
check('npcdictmng保存:att未变', $nd['att'] === 750);
check('npcdictmng保存:描述未变', $nd['description'] === $d1['description']);
check('npcdictmng保存:clubskillpara已更新', $nd['clubskillpara']['c4_stable']['lvl'] === 6);
check('npcdictmng保存:武器未变', $nd['wep'] === $d1['wep']);
check('npcdictmng保存:条目总数不变', count($docAfter9['npcdict'], COUNT_RECURSIVE) == count($orig_dict, COUNT_RECURSIVE));
check('npcdictmng保存:进化表与schema未变', $docAfter9['npc_evolve'] == $orig_evo && !empty($docAfter9['_schema_index']));

// ── 10. npcdictmng 非法JSON拒绝 ──
$d10 = $docAfter9['npcdict'][1]['红暮-自动托管'];
$_POST = Array(
	'cfgver' => '98',
	'typeId' => '1',
	'npcname' => gstrfilter('红暮-自动托管'),
	'str_clubskillpara' => 'not-json{{',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/npcdictmng.php';
$saveinfo = $cmd_info;
ob_end_clean();
$docAfter10 = json_decode(file_get_contents($dict98Json), true);
check('npcdictmng非法JSON:提示解析失败', strpos($saveinfo, '解析失败') !== false);
check('npcdictmng非法JSON:数据未变', $docAfter10['npcdict'][1]['红暮-自动托管']['clubskillpara'] == $d10['clubskillpara']);

// ── 10b. 从备份恢复（撤销场景9的保存）──
check('npcdict备份文件已生成', file_exists($dict98Json.'.bak'));
$_POST = Array('cfgver' => '98');
$command = 'restore';
ob_start();
include GAME_ROOT.'./include/admin/npcdictmng.php';
$saveinfo = $cmd_info;
ob_end_clean();
$docAfterRestore = json_decode(file_get_contents($dict98Json), true);
check('npcdict恢复:提示成功', strpos($saveinfo, '已从备份恢复') !== false);
check('npcdict恢复:mhp回到7500', $docAfterRestore['npcdict'][1]['红暮-自动托管']['mhp'] === 7500);
check('npcdict恢复:clubskillpara回到lvl5', $docAfterRestore['npcdict'][1]['红暮-自动托管']['clubskillpara']['c4_stable']['lvl'] === 5);

// ── 11. jsoncfgmng JSON数值配置编辑（使用 _98.json 临时文件）──
$json98Files = Array(
	'loot_pools' => GAME_ROOT.'./gamedata/config/loot_pools_98.json',
	'shop_catalog' => GAME_ROOT.'./gamedata/config/shop_catalog_98.json',
	'special_craft' => GAME_ROOT.'./gamedata/config/special_craft_98.json',
);
copy(GAME_ROOT.'./gamedata/config/loot_pools_1.json', $json98Files['loot_pools']);
copy(GAME_ROOT.'./gamedata/config/shop_catalog_1.json', $json98Files['shop_catalog']);
copy(GAME_ROOT.'./gamedata/config/special_craft_1.json', $json98Files['special_craft']);

// 11a. 初始概览与 flat_pools 展开分页（50行上限保护 max_input_vars）
$_GET = Array();
$_POST = Array('domain' => 'loot_pools', 'cfgver' => '98');
$command = 'jsoncfgmng';
ob_start();
include GAME_ROOT.'./include/admin/jsoncfgmng.php';
$out = ob_get_clean();
check('jsoncfgmng总览含平铺与分级奖池', strpos($out, 'flat:present') !== false && strpos($out, 'tier:random00:itmlow') !== false);

$_POST = Array('domain' => 'loot_pools', 'cfgver' => '98');
$command = 'open_flat:present';
ob_start();
include GAME_ROOT.'./include/admin/jsoncfgmng.php';
$out = ob_get_clean();
check('jsoncfgmng展开present分页仅50行', strpos($out, 'name="row_49_itm"') !== false && strpos($out, 'name="row_50_itm"') === false);

// 11b. 关键词筛选 + 部分提交（保留未显示行）+ .bak 生成
$lpOrig = json_decode(file_get_contents($json98Files['loot_pools']), true);
$origPresentCnt = count($lpOrig['flat_pools']['present']);
$_POST = Array(
	'domain' => 'loot_pools',
	'cfgver' => '98',
	'subpool' => 'flat:present',
	'q' => '脸',
	'row_max_idx' => (string)($origPresentCnt + 1),
	'row_0_itm' => gstrfilter('测试改名道具'),
	'row_0_itmk' => 'WP',
	'row_0_itme' => '99',
	'row_0_itms' => '∞',
	'row_0_itmsk' => 'c',
	"row_{$origPresentCnt}_itm" => gstrfilter('新增测试赠礼'),
	"row_{$origPresentCnt}_itmk" => 'HH',
	"row_{$origPresentCnt}_itme" => '250',
	"row_{$origPresentCnt}_itms" => '3',
	"row_{$origPresentCnt}_itmsk" => '',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/jsoncfgmng.php';
$out = ob_get_clean();
$lpSaved = json_decode(file_get_contents($json98Files['loot_pools']), true);
check('jsoncfgmng筛选保存:总数+1保留未提交行', count($lpSaved['flat_pools']['present']) === $origPresentCnt + 1);
check('jsoncfgmng筛选保存:row_0修改与无穷耐久保留', $lpSaved['flat_pools']['present'][0]['itm'] === '测试改名道具' && $lpSaved['flat_pools']['present'][0]['itms'] === '∞' && $lpSaved['flat_pools']['present'][0]['itme'] === 99);
check('jsoncfgmng筛选保存:末尾新增行类型正确', $lpSaved['flat_pools']['present'][$origPresentCnt]['itm'] === '新增测试赠礼' && $lpSaved['flat_pools']['present'][$origPresentCnt]['itme'] === 250);
check('jsoncfgmng筛选保存:未提交第2条原样保留', $lpSaved['flat_pools']['present'][2] === $lpOrig['flat_pools']['present'][2]);
check('jsoncfgmng备份文件已生成', file_exists($json98Files['loot_pools'].'.bak'));

// 11c. 备份恢复
$_POST = Array('domain' => 'loot_pools', 'cfgver' => '98', 'subpool' => 'flat:present');
$command = 'restore';
ob_start();
include GAME_ROOT.'./include/admin/jsoncfgmng.php';
$out = ob_get_clean();
$lpRestored = json_decode(file_get_contents($json98Files['loot_pools']), true);
check('jsoncfgmng恢复备份成功', count($lpRestored['flat_pools']['present']) === $origPresentCnt && $lpRestored['flat_pools']['present'][0]['itm'] === $lpOrig['flat_pools']['present'][0]['itm']);

// 11d. 分级奖池权重阈值 + ConfigRepository 实时生效
$_POST = Array(
	'domain' => 'loot_pools',
	'cfgver' => '98',
	'subpool' => 'tier:random00:itmhigh',
	'rolls_0_le' => '566',
	'row_max_idx' => (string)count($lpOrig['tiered_pools']['random00']['tiers']['itmhigh']),
	'row_0_itm' => gstrfilter('殴系速成书·改'),
	'row_0_itmk' => 'VP',
	'row_0_itme' => '300',
	'row_0_itms' => '2',
	'row_0_itmsk' => '',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/jsoncfgmng.php';
ob_end_clean();
$lpTiered = json_decode(file_get_contents($json98Files['loot_pools']), true);
check('jsoncfgmng分级池:rolls权重更新保持整型', $lpTiered['tiered_pools']['random00']['rolls'][0]['le'] === 566);
$cfgRepo98 = new \NMForce\PHPDTS\Engine\Config\ConfigRepository(98, 0, GAME_ROOT);
$tiersLoaded = $cfgRepo98->getTieredLootPool('random00', 98)['tiers'];
check('jsoncfgmng与ConfigRepository实时读取一致', $tiersLoaded['itmhigh'][0]['itm'] === '殴系速成书·改' && $tiersLoaded['itmhigh'][0]['itme'] === 300);

// 11e. shop_catalog 类目过滤与保存（不误删 kind=0 占位第0行）
$scOrig = json_decode(file_get_contents($json98Files['shop_catalog']), true);
$cannedIdx = -1;
foreach($scOrig['items'] as $si => $srow) {
	if($srow['itm'] === '圆形罐头') { $cannedIdx = $si; break; }
}
$_POST = Array(
	'domain' => 'shop_catalog',
	'cfgver' => '98',
	'subpool' => 'items',
	'kindfilter' => '1',
	'row_max_idx' => (string)count($scOrig['items']),
	"row_{$cannedIdx}_kind" => '1',
	"row_{$cannedIdx}_num" => '60',
	"row_{$cannedIdx}_price" => '88',
	"row_{$cannedIdx}_area" => '1',
	"row_{$cannedIdx}_itm" => '圆形罐头',
	"row_{$cannedIdx}_itmk" => 'HS',
	"row_{$cannedIdx}_itme" => '600',
	"row_{$cannedIdx}_itms" => '1',
	"row_{$cannedIdx}_itmsk" => '',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/jsoncfgmng.php';
ob_end_clean();
$scSaved = json_decode(file_get_contents($json98Files['shop_catalog']), true);
check('jsoncfgmng商店编辑:价格改88且总数与第0条不变', $cannedIdx > 0 && $scSaved['items'][$cannedIdx]['price'] === 88 && count($scSaved['items']) === count($scOrig['items']) && $scSaved['items'][0] === $scOrig['items'][0]);

// 11f. special_craft synitem 嵌套结构与删除行
$spOrig = json_decode(file_get_contents($json98Files['special_craft']), true);
$_POST = Array(
	'domain' => 'special_craft',
	'cfgver' => '98',
	'subpool' => 'synitem',
	'row_max_idx' => (string)count($spOrig['synitem']),
	'row_0_itm' => '星尘龙 ★8',
	'row_0_itmk' => 'WC08',
	'row_0_itme' => '210',
	'row_0_itms' => '100',
	'row_0_itmsk' => 'wMc',
	'row_0_star' => '8',
	'row_0_req_tuner' => '',
	'row_0_req_materials' => '测试素材A, 测试素材B',
	'rowdel_3' => '1',
);
$command = 'submit';
ob_start();
include GAME_ROOT.'./include/admin/jsoncfgmng.php';
ob_end_clean();
$spSaved = json_decode(file_get_contents($json98Files['special_craft']), true);
check('jsoncfgmng同调配方:嵌套result与素材数组且删除row_3', count($spSaved['synitem']) === count($spOrig['synitem']) - 1 && $spSaved['synitem'][0]['result']['itme'] === 210 && $spSaved['synitem'][0]['req_materials'] === Array('测试素材A', '测试素材B'));

// 11g. 新增6个纯规则域编辑验收（mixitem / setitems / audio / club21 / elementmix / combatcfg）
$extraDomains = Array(
	'mixitem' => GAME_ROOT.'./gamedata/config/mixitem_98.json',
	'setitems' => GAME_ROOT.'./gamedata/config/setitems_98.json',
	'audio' => GAME_ROOT.'./gamedata/config/audio_98.json',
	'club21' => GAME_ROOT.'./gamedata/config/club21_98.json',
	'elementmix' => GAME_ROOT.'./gamedata/config/elementmix_98.json',
	'combatcfg' => GAME_ROOT.'./gamedata/config/combatcfg_98.json',
);
foreach($extraDomains as $dk => $dstPath) {
	copy(GAME_ROOT."./gamedata/config/{$dk}_1.json", $dstPath);
	$json98Files[$dk] = $dstPath;
}

// mixitem: 按类别过滤 + 改效果值
$mixOrig = json_decode(file_get_contents($extraDomains['mixitem']), true);
$_POST = Array(
	'domain' => 'mixitem', 'cfgver' => '98', 'subpool' => 'recipes', 'filter' => 'h',
	'row_max_idx' => (string)count($mixOrig['recipes']),
	'row_0_class' => 'h', 'row_0_stuff' => '杂炊,松茸',
	'row_0_itm' => '松茸御饭', 'row_0_itmk' => 'HS', 'row_0_itme' => '180', 'row_0_itms' => '10', 'row_0_itmsk' => '',
	'row_0_karma1' => '', 'row_0_karma2' => '',
);
$command = 'submit'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$mixSaved = json_decode(file_get_contents($extraDomains['mixitem']), true);
check('jsoncfgmng mixitem保存: 效果改180且无karma污染', $mixSaved['recipes'][0]['result']['itme'] === 180 && !array_key_exists('karma1', $mixSaved['recipes'][0]) && count($mixSaved['recipes']) === count($mixOrig['recipes']));

// setitems: 套装信息改名
$setOrig = json_decode(file_get_contents($extraDomains['setitems']), true);
$_POST = Array(
	'domain' => 'setitems', 'cfgver' => '98', 'subpool' => 'sets',
	'row_max_idx' => (string)count($setOrig['set_items_info']),
	'row_0_id' => 'jc', 'row_0_name' => '超有节操！', 'row_0_active_min' => '1', 'row_0_active_max' => '6',
);
$command = 'submit'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$setSaved = json_decode(file_get_contents($extraDomains['setitems']), true);
check('jsoncfgmng setitems保存: 套装名更新且其他套装保留', $setSaved['set_items_info']['jc']['name'] === '超有节操！' && count($setSaved['set_items_info']) === count($setOrig['set_items_info']));

// audio: 全局标量修改
$_POST = Array('domain' => 'audio', 'cfgver' => '98', 'scalar_default_volume' => '35', 'scalar_regular_bgm' => 'besynthed');
$command = 'save_scalars'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$audSaved = json_decode(file_get_contents($extraDomains['audio']), true);
check('jsoncfgmng audio全局标量: default_volume改35', $audSaved['default_volume'] === 35 && $audSaved['regular_bgm'] === Array('besynthed'));

// club21: tier_rates 浮点倍率修改
$_POST = Array(
	'domain' => 'club21', 'cfgver' => '98', 'subpool' => 'tier_rates',
	'row_max_idx' => '4',
	'row_0_rate' => '1.25', 'row_0_avail_num' => '48',
);
$command = 'submit'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$c21Saved = json_decode(file_get_contents($extraDomains['club21']), true);
check('jsoncfgmng club21倍率保存: float 1.25 与 avail 48', $c21Saved['name_fragment_rate'][0] == 1.25 && $c21Saved['name_fragment_available_num'][0] === 48);

// elementmix: 浮点数 split_itmk_r 保存
$emOrig = json_decode(file_get_contents($extraDomains['elementmix']), true);
$_POST = Array(
	'domain' => 'elementmix', 'cfgver' => '98', 'subpool' => 'split_itmk_r',
	'row_max_idx' => (string)count($emOrig['split_itmk_r']),
	'row_0_key' => 'T', 'row_0_val' => '0.45',
);
$command = 'submit'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$emSaved = json_decode(file_get_contents($extraDomains['elementmix']), true);
check('jsoncfgmng elementmix拆解系数保存: T->0.45', abs($emSaved['split_itmk_r']['T'] - 0.45) < 1e-6);

// combatcfg: 矩阵对齐与稀疏 ex_inf_r 不误污染 + 无改提交 0 变更
$_POST = Array(
	'domain' => 'combatcfg', 'cfgver' => '98', 'subpool' => 'ex_rates',
	'row_max_idx' => '8',
	'row_3_ex_base_dmg' => '5',
);
$command = 'submit'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$cbtSaved = json_decode(file_get_contents($extraDomains['combatcfg']), true);
check('jsoncfgmng combatcfg矩阵保存: d系base_dmg改5且ex_inf_r未新增d键', $cbtSaved['ex_base_dmg']['d'] === 5 && !array_key_exists('d', $cbtSaved['ex_inf_r']));

// 同值重提应报未检测到修改（验证稀疏键不触发假 diff）
$_POST = Array('domain' => 'combatcfg', 'cfgver' => '98', 'subpool' => 'ex_rates', 'row_max_idx' => '8', 'row_3_ex_base_dmg' => '5');
$command = 'submit'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; $noChgInfo = $cmd_info; ob_end_clean();
check('jsoncfgmng combatcfg空修改: 不产生假diff', strpos($noChgInfo, '未检测到') !== false);

// 11h. 模式 2 未派生独立副本时阻止保存误改模式 1
if(!file_exists(GAME_ROOT.'./gamedata/config/loot_pools_2.json')) {
	$_POST = Array('domain' => 'loot_pools', 'cfgver' => '2', 'subpool' => 'flat:box', 'row_max_idx' => '10', 'row_0_itm' => '误操作');
	$command = 'submit';
	ob_start();
	include GAME_ROOT.'./include/admin/jsoncfgmng.php';
	$warnInfo = $cmd_info;
	ob_end_clean();
	check('jsoncfgmng模式2保护:未派生时阻止保存误改模式1', strpos($warnInfo, '已阻止误改模式 1') !== false);
}

// 11i. M4.7 新增域（spawn_rules / npc_dict）+ gameresource_2 保留 $game_maps_mode 验证
$spawn98Json = GAME_ROOT.'./gamedata/config/spawn_rules_98.json';
copy(GAME_ROOT.'./gamedata/config/spawn_rules_1.json', $spawn98Json);
$json98Files['spawn_rules'] = $spawn98Json;
$json98Files['npc_dict'] = $dict98Json;

// spawn_rules: game_maps_mode 写入与置 null 往返 + init[92] 保留 exclude
$_POST = Array(
	'domain' => 'spawn_rules', 'cfgver' => '98',
	'scalar_game_maps_mode' => '{"entry":0,"pick":{"growth":2},"exclude":[34]}',
);
$command = 'save_scalars'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$sp98 = json_decode(file_get_contents($spawn98Json), true);
check('jsoncfgmng spawn_rules: game_maps_mode 写为数组', is_array($sp98['game_maps_mode']) && $sp98['game_maps_mode']['pick']['growth'] === 2);

$_POST = Array('domain' => 'spawn_rules', 'cfgver' => '98', 'scalar_game_maps_mode' => 'null');
$command = 'save_scalars'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$sp98Null = json_decode(file_get_contents($spawn98Json), true);
check('jsoncfgmng spawn_rules: 填 null 无损还原全量模式', $sp98Null['game_maps_mode'] === null);

$_POST = Array(
	'domain' => 'spawn_rules', 'cfgver' => '98', 'subpool' => 'init',
	'row_max_idx' => (string)count($sp98Null['npc_spawn_config']['init']),
	'row_0_typeId' => '14', 'row_0_num' => '5', 'row_0_pls' => '99', 'row_0_exclude' => '',
);
$command = 'submit'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$sp98Init = json_decode(file_get_contents($spawn98Json), true);
check('jsoncfgmng spawn_rules: init 修改 num=5 且未污染 exclude 与其他类', $sp98Init['npc_spawn_config']['init'][14]['num'] === 5 && !array_key_exists('exclude', $sp98Init['npc_spawn_config']['init'][14]) && $sp98Init['npc_spawn_config']['init'][92]['pls'] === null);

// npc_dict: templates 改基础属性并完整保留 clubskillpara + evolve
$nd98Orig = json_decode(file_get_contents($dict98Json), true);
$ndOrigAuto = $nd98Orig['npcdict'][1]['红暮-自动托管'];
$_POST = Array(
	'domain' => 'npc_dict', 'cfgver' => '98', 'subpool' => 'templates',
	'row_max_idx' => '126',
	'row_0_lvl' => (string)$ndOrigAuto['lvl'], 'row_0_mhp' => '8888', 'row_0_msp' => (string)$ndOrigAuto['msp'],
	'row_0_att' => (string)$ndOrigAuto['att'], 'row_0_def' => (string)$ndOrigAuto['def'],
	'row_0_money' => (string)$ndOrigAuto['money'], 'row_0_club' => (string)$ndOrigAuto['club'],
	'row_0_wep' => gstrfilter($ndOrigAuto['wep']), 'row_0_wepe' => (string)$ndOrigAuto['wepe'],
);
$command = 'submit'; ob_start(); include GAME_ROOT.'./include/admin/jsoncfgmng.php'; ob_end_clean();
$nd98Saved = json_decode(file_get_contents($dict98Json), true);
check('jsoncfgmng npc_dict: 修改 mhp=8888 同时完整保留 clubskillpara 等扩展字段',
	$nd98Saved['npcdict'][1]['红暮-自动托管']['mhp'] === 8888
	&& $nd98Saved['npcdict'][1]['红暮-自动托管']['clubskillpara'] === $ndOrigAuto['clubskillpara']
);

// regenerate_gameresource_file() 在模式 2 副本下保留 $game_maps_mode 与快速模式标记
$res2Probe = file_get_contents(GAME_ROOT.'./gamedata/cache/gameresource_2.php');
file_put_contents($res98, $res2Probe);
$maps = $npc_spawn_config = $npc_sub_pls = $game_maps_mode = null;
include $res98;
regenerate_gameresource_file($res98, $maps, $npc_spawn_config, $npc_sub_pls);
$res98After = file_get_contents($res98);
check('gameresource重建保真: 模式2编辑重建后保留 $game_maps_mode 与快速模式标记',
	strpos($res98After, '快速模式配置') !== false
	&& strpos($res98After, '$game_maps_mode =') !== false
);

// ── 清理 ──
foreach($json98Files as $jf) {
	if(substr($jf, -8) === '_98.json') {
		if(file_exists($jf)) unlink($jf);
		if(file_exists($jf.'.bak')) unlink($jf.'.bak');
	}
}
if(substr($res98, -15) === 'resource_98.php') {
	unlink($res98);
	if(file_exists($res98.'.bak')) unlink($res98.'.bak');
}
if(substr($dict98Json, -16) === 'npc_dict_98.json') {
	if(file_exists($dict98Json)) unlink($dict98Json);
	if(file_exists($dict98Json.'.bak')) unlink($dict98Json.'.bak');
}

echo $fail == 0 ? "\n=== 管理配置功能测试全部通过 ===\n" : "\n=== 存在 $fail 项失败 ===\n";
exit($fail == 0 ? 0 : 1);
