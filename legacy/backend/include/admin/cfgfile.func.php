<?php
if(!defined('IN_GAME')) {
	exit('Access Denied');
}

// gameresource / npcdict 数据文件重建（管理界面 resourcemng / npcdictmng 使用）
// 三个文件均为纯数据文件（变量定义加结束标记），可用 var_export 整体重建

// 保存前备份（用于恢复）：把当前文件复制为 .bak，保存后可用“从备份恢复”撤销
function admin_cfg_backup($file) {
	if(file_exists($file)) copy($file, $file.'.bak');
}

function regenerate_gameresource_file($file, $maps, $npc_spawn_config, $npc_sub_pls, $game_maps_mode = '__PRESERVE__') {
	$roomTag = '';
	$isMode2 = (basename($file) === 'gameresource_2.php');
	$preservedModeCfg = null;
	if(file_exists($file)) {
		$existingRaw = @file_get_contents($file);
		if(is_string($existingRaw)) {
			if(preg_match('/^(\/\/\s*⚛\s*房间私有resource副本[^\r\n]*\r?\n)/u', $existingRaw, $rm)) {
				$roomTag = $rm[1];
			}
			if(strpos($existingRaw, '快速模式配置') !== false) {
				$isMode2 = true;
			}
		}
		if($game_maps_mode === '__PRESERVE__') {
			$probe = static function ($__path) {
				$game_maps_mode = null;
				include $__path;
				return isset($game_maps_mode) && is_array($game_maps_mode) ? $game_maps_mode : null;
			};
			$preservedModeCfg = $probe($file);
		}
	}
	if($game_maps_mode === '__PRESERVE__') {
		$game_maps_mode = $preservedModeCfg;
	}

	admin_cfg_backup($file);
	$out = $roomTag . '<?php'."\n";
	if($isMode2 || is_array($game_maps_mode)) {
		$out .= '// ══ 快速模式配置（gameresource_2，由 maps + spawn_rules_2.json 编译派生） ══'."\n";
		$out .= '// ⚛ 与1号的固有差异：抽图配方 $game_maps_mode | init池 typeId14（三女主数据碎片）num=0'."\n\n";
	} else {
		$out .= "\n";
	}
	if(is_array($game_maps_mode)) {
		$out .= '$game_maps_mode = ' . var_export($game_maps_mode, true) . ";\n\n";
	}
	$out .= '// gameresource：地图与资源总配置（管理界面 resourcemng / spawn_rules 编译重建）'."\n";
	$out .= '// \'npc\' 字段：该地图分支初始固定刷新的NPC类别（typeId，指向npcdict辞典模板）'."\n";
	$out .= '// map 99 的 \'npc\'：全图随机刷新池的NPC类别'."\n";
	$out .= '// 完整刷新参数（num/pls/sub级位置）见文末 $npc_spawn_config / $npc_sub_pls'."\n";
	$out .= '$maps = ' . var_export($maps, true) . ";\n\n";
	$out .= '// ── NPC刷新配置 ──'."\n";
	$out .= '// init = 开局刷新(rs_game mode&8)，add = 动态召唤(addnpc)'."\n";
	$out .= '// pls: 0=无月之影, 34=英灵殿, 99=随机, 具体数字=固定地点, array=多地择一, null=按sub配置'."\n";
	$out .= '$npc_spawn_config = ' . var_export($npc_spawn_config, true) . ";\n\n";
	$out .= '// ── sub级别pls覆盖（typeId 92篝火：每个sub有固定刷新位置）──'."\n";
	$out .= '$npc_sub_pls = ' . var_export($npc_sub_pls, true) . ";\n?>\n";
	file_put_contents($file, $out, LOCK_EX);
	clearstatcache(true, $file);
	if(function_exists('engine_config')) {
		engine_config()->invalidateCache();
	}
	return $out;
}

function regenerate_npcdict_file($file, $npcdict, $npc_evolve) {
	admin_cfg_backup($file);
	$out = '<?php'."\n";
	$out .= 'if(!defined(\'IN_GAME\')) exit(\'Access Denied\');'."\n\n";
	$out .= '// NPC辞典 v1 — 自动生成（管理界面 npcdictmng 重建）'."\n";
	$out .= '// 数据来源：npc_1.php + addnpc_1.php + evonpc_1.php'."\n";
	$out .= '// 冲突处理：typeId=1 两版红暮 | typeId=15 取add版 | typeId=19 取add版 | typeId=90 迷之搬运工移至99 | typeId=92 取npc版'."\n\n";
	$out .= '$npcdict = ' . var_export($npcdict, true) . ";\n\n";
	$out .= '$npc_evolve = ' . var_export($npc_evolve, true) . ";\n?>\n";
	file_put_contents($file, $out);
	return $out;
}

// 解码 gstrfilter 的输入：POST 进入 admin 模块时已被 htmlspecialchars 转义
function admin_cfg_decode($str) {
	return htmlspecialchars_decode($str, ENT_COMPAT);
}

// 按“保持原字段类型”的规则写入新值（原字符串存字符串，原整数存整数）
function admin_cfg_typed($old, $new) {
	return is_int($old) ? intval($new) : (string)$new;
}

// 生成 itme0~itme6 等序号字段名列表
function admin_cfg_num_fields($prefix) {
	$a = Array();
	for($i = 0; $i <= 6; $i++) $a[] = $prefix.$i;
	return $a;
}

function admin_cfg_in($name, $value, $size = 10, $maxlength = 250) {
	return '<input size="'.$size.'" type="text" name="'.$name.'" value="'.htmlspecialchars((string)$value).'" maxlength="'.$maxlength.'">';
}

// 地图物品行HTML（resourcemng 展开区/全图随机池共用）
// $base 为全局行号起点（分页用），返回 Array(行HTML, 本页行数)
function admin_map_itemrows($items, $mapitem_cols, $base = 0) {
	$rows = '';
	$cnt = 0;
	$sizes = Array('area'=>6,'num'=>6,'name'=>16,'kind'=>6,'eff'=>6,'sta'=>6,'sk'=>6);
	foreach($items as $it) {
		$gi = $base + $cnt;
		$rows .= '<tr>';
		foreach($mapitem_cols as $ci => $c) {
			$v = htmlspecialchars((string)(isset($it[$ci]) ? $it[$ci] : ''));
			$rows .= '<td><input size="'.$sizes[$c].'" type="text" name="item_'.$gi.'_'.$c.'" value="'.$v.'"></td>';
		}
		$rows .= '<td style="text-align:center"><input type="checkbox" name="itemdel_'.$gi.'" value="1"></td></tr>';
		$cnt++;
	}
	return Array($rows, $cnt);
}

// 物品表分页导航（大列表如全图随机池分页提交，避免超过 max_input_vars）
function admin_cfg_pagebtns($mid, $bi, $page, $total, $pagelen) {
	$pages = $total > 0 ? ceil($total / $pagelen) : 1;
	$b = '<span class="yellow">第'.($page + 1).'/'.$pages.'页</span> ';
	if($page > 0) {
		$b .= '<input type="submit" value="上一页" onclick="$(\'command\').value=\'expand_'.$mid.'_'.$bi.'_'.($page - 1).'\'"> ';
	}
	if(($page + 1) * $pagelen < $total) {
		$b .= '<input type="submit" value="下一页" onclick="$(\'command\').value=\'expand_'.$mid.'_'.$bi.'_'.($page + 1).'\'">';
	}
	return $b;
}

// NPC辞典条目编辑表（npcdictmng 展开区，参考 admin_npcmng 的属性表布局）
function admin_npcdict_edit_table($d) {
	$t = '<tr><th width="80">属性名</th><th width="110">属性值</th><th width="80">属性名</th><th width="110">属性值</th><th width="80">属性名</th><th width="110">属性值</th></tr>';
	$basic = Array(
		Array('性别','gd',8), Array('头像','icon',8), Array('等级','lvl',8),
		Array('社团','club',8), Array('姿态','pose',8), Array('策略','tactic',8),
		Array('生命上限','mhp',8), Array('体力上限','msp',8), Array('金钱','money',8),
		Array('攻击','att',8), Array('防御','def',8), Array('怒气','rage',8),
		Array('技能组','skills',8), Array('技能','skill',8), Array('RP','rp',8),
		Array('杀人数','killnum',8), Array('状态','state',8), Array('帮助计数','help_count',8),
		Array('受伤','inf',8), Array('队伍名','teamID',10), Array('队伍密码','teamPass',10),
	);
	$n = count($basic);
	for($i = 0; $i < $n; $i += 3) {
		$t .= '<tr>';
		for($j = 0; $j < 3; $j++) {
			$k = $i + $j;
			if($k < $n) {
				$t .= '<th>'.$basic[$k][0].'</th><td>'.admin_cfg_in($basic[$k][1], isset($d[$basic[$k][1]]) ? $d[$basic[$k][1]] : '', $basic[$k][2]).'</td>';
			} else {
				$t .= '<th></th><td></td>';
			}
		}
		$t .= '</tr>';
	}
	$prof = Array(Array('殴熟','wp'),Array('斩熟','wk'),Array('枪熟','wg'),Array('投熟','wc'),Array('爆熟','wd'),Array('灵熟','wf'));
	$t .= '<tr>';
	for($i = 0; $i < 6; $i++) $t .= '<th>'.$prof[$i][0].'</th><td>'.admin_cfg_in($prof[$i][1], isset($d[$prof[$i][1]]) ? $d[$prof[$i][1]] : '', 8).'</td>';
	$t .= '</tr>';
	$eqs = Array(Array('武器','wep'),Array('防具(体)','arb'),Array('防具(头)','arh'),Array('防具(腕)','ara'),Array('防具(足)','arf'),Array('饰品','art'));
	$t .= '<tr><th colspan="6" class="tdtitle">装备</th></tr><tr><th>部位</th><th>名字</th><th>类别</th><th>效果</th><th>耐久</th><th>属性</th></tr>';
	foreach($eqs as $eq) {
		$p = $eq[1];
		$k = substr($p, 0, 3);
		$t .= '<tr><th>'.$eq[0].'</th><td>'.admin_cfg_in($p, isset($d[$p]) ? $d[$p] : '', 18)
			.'</td><td>'.admin_cfg_in($k.'k', isset($d[$k.'k']) ? $d[$k.'k'] : '', 6, 20)
			.'</td><td>'.admin_cfg_in($k.'e', isset($d[$k.'e']) ? $d[$k.'e'] : '', 8)
			.'</td><td>'.admin_cfg_in($k.'s', isset($d[$k.'s']) ? $d[$k.'s'] : '', 8)
			.'</td><td>'.admin_cfg_in($k.'sk', isset($d[$k.'sk']) ? $d[$k.'sk'] : '', 8, 40).'</td></tr>';
	}
	$t .= '<tr><th colspan="6" class="tdtitle">包裹</th></tr><tr><th>格位</th><th>名字</th><th>类别</th><th>效果</th><th>耐久</th><th>属性</th></tr>';
	for($i = 0; $i <= 6; $i++) {
		$t .= '<tr><th>包裹'.($i + 1).'</th><td>'.admin_cfg_in('itm'.$i, isset($d['itm'.$i]) ? $d['itm'.$i] : '', 18)
			.'</td><td>'.admin_cfg_in('itmk'.$i, isset($d['itmk'.$i]) ? $d['itmk'.$i] : '', 6, 20)
			.'</td><td>'.admin_cfg_in('itme'.$i, isset($d['itme'.$i]) ? $d['itme'.$i] : '', 8)
			.'</td><td>'.admin_cfg_in('itms'.$i, isset($d['itms'.$i]) ? $d['itms'.$i] : '', 8)
			.'</td><td>'.admin_cfg_in('itmsk'.$i, isset($d['itmsk'.$i]) ? $d['itmsk'.$i] : '', 8, 40).'</td></tr>';
	}
	$t .= '<tr><th>描述</th><td colspan="5"><textarea name="description" cols="90" rows="3">'.htmlspecialchars(isset($d['description']) ? $d['description'] : '').'</textarea></td></tr>';
	$csp = isset($d['clubskillpara']) ? json_encode($d['clubskillpara'], JSON_UNESCAPED_UNICODE) : '';
	$t .= '<tr><th>社团技能参数</th><td colspan="5"><textarea name="str_clubskillpara" cols="90" rows="2">'.htmlspecialchars($csp).'</textarea>（JSON格式，留空表示不修改）</td></tr>';
	return $t;
}

// ── M4.6 JSON 数值配置管理助手（jsoncfgmng 使用，底层委派 JsonConfigEditor）──

function admin_json_domain_registry() {
	return \NMForce\PHPDTS\Engine\Config\JsonConfigEditor::domainRegistry();
}

function admin_json_schema_columns($schemaName) {
	return \NMForce\PHPDTS\Engine\Config\JsonConfigEditor::schemaColumns((string)$schemaName);
}

function admin_json_normalize_scalar($raw, $type, $allowInf = false) {
	return \NMForce\PHPDTS\Engine\Config\JsonConfigEditor::normalizeScalar($raw, (string)$type, (bool)$allowInf);
}

function admin_json_read_row_flat($schemaName, $row) {
	return \NMForce\PHPDTS\Engine\Config\JsonConfigEditor::flattenRow((string)$schemaName, is_array($row) ? $row : Array());
}

function admin_json_write_row_struct($schemaName, $flat, $origRow = null) {
	return \NMForce\PHPDTS\Engine\Config\JsonConfigEditor::buildStructuredRow((string)$schemaName, $flat, is_array($origRow) ? $origRow : null);
}

function admin_json_row_matches($schemaName, $row, $kw) {
	if($kw === '') return true;
	$flat = admin_json_read_row_flat($schemaName, $row);
	foreach($flat as $v) {
		if(stripos((string)$v, $kw) !== false) return true;
	}
	return false;
}

function admin_json_table_header($schemaName, $allowDel = true) {
	$cols = admin_json_schema_columns($schemaName);
	$h = '<tr><th width="40">#</th>';
	foreach($cols as $c) {
		$h .= '<th>'.htmlspecialchars($c['label']).'</th>';
	}
	if($allowDel) {
		$h .= '<th width="36">删</th>';
	}
	$h .= '</tr>';
	return $h;
}

function admin_json_table_rows($schemaName, $rows, $indices, $allowDel = true) {
	$cols = admin_json_schema_columns($schemaName);
	$html = '';
	foreach($indices as $idx) {
		if(!isset($rows[$idx]) || !is_array($rows[$idx])) continue;
		$flat = admin_json_read_row_flat($schemaName, $rows[$idx]);
		$html .= '<tr><td class="grey" style="text-align:center;">'.$idx.'</td>';
		foreach($cols as $c) {
			$k = $c['key'];
			$val = isset($flat[$k]) ? $flat[$k] : '';
			$sz = intval($c['size']);
			$ro = !empty($c['readonly']) ? ' readonly="readonly" style="background:#222;color:#bbb;"' : '';
			$html .= '<td><input size="'.$sz.'" type="text" name="row_'.$idx.'_'.$k.'" value="'.htmlspecialchars((string)$val).'"'.$ro.'></td>';
		}
		if($allowDel) {
			$html .= '<td style="text-align:center;"><input type="checkbox" name="rowdel_'.$idx.'" value="1"></td>';
		}
		$html .= '</tr>';
	}
	return $html;
}

function admin_json_pagebtns($page, $total, $pagelen) {
	$pages = $total > 0 ? (int)ceil($total / $pagelen) : 1;
	$b = '<span class="yellow">第'.($page + 1).'/'.$pages.'页（匹配 '.$total.' 条）</span> ';
	if($page > 0) {
		$b .= '<input type="submit" value="上一页" onclick="$(\'command\').value=\'page_'.($page - 1).'\'"> ';
	}
	if(($page + 1) * $pagelen < $total) {
		$b .= '<input type="submit" value="下一页" onclick="$(\'command\').value=\'page_'.($page + 1).'\'">';
	}
	return $b;
}

function admin_json_row_submitted($schemaName, $idx, $post) {
	$cols = admin_json_schema_columns($schemaName);
	foreach($cols as $c) {
		if(empty($c['readonly']) && isset($post["row_{$idx}_{$c['key']}"])) return true;
	}
	return false;
}

function admin_json_parse_row($schemaName, $idx, $post, $origRow = null) {
	$cols = admin_json_schema_columns($schemaName);
	$flat = Array();
	$origFlat = is_array($origRow) ? admin_json_read_row_flat($schemaName, $origRow) : Array();
	foreach($cols as $c) {
		$k = $c['key'];
		$field = "row_{$idx}_{$k}";
		if(!empty($c['readonly']) && isset($origFlat[$k])) {
			$flat[$k] = $origFlat[$k];
		} elseif(isset($post[$field])) {
			$flat[$k] = admin_cfg_decode($post[$field]);
		} elseif(isset($origFlat[$k])) {
			$flat[$k] = $origFlat[$k];
		} else {
			$flat[$k] = '';
		}
	}
	return admin_json_write_row_struct($schemaName, $flat, $origRow);
}

function admin_json_row_is_empty($schemaName, $row) {
	return \NMForce\PHPDTS\Engine\Config\JsonConfigEditor::isRowEmpty((string)$schemaName, is_array($row) ? $row : Array());
}

function admin_json_read_scalar($data, $spec) {
	if(!empty($spec['path']) && is_array($spec['path'])) {
		$cur = $data;
		foreach($spec['path'] as $seg) {
			if(!is_array($cur) || !array_key_exists($seg, $cur)) return '';
			$cur = $cur[$seg];
		}
		$val = $cur;
	} else {
		$val = isset($data[$spec['key']]) ? $data[$spec['key']] : ($spec['type'] === 'mixedjson' ? null : '');
	}
	if($spec['type'] === 'list') {
		return is_array($val) ? implode(',', $val) : (string)$val;
	}
	if($spec['type'] === 'mixedjson') {
		if($val === null) return 'null';
		if(is_array($val)) return (string)json_encode($val, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
	}
	return (string)$val;
}

function admin_json_write_scalar(&$data, $spec, $rawVal) {
	if($spec['type'] === 'list') {
		$arr = Array();
		foreach(explode(',', (string)$rawVal) as $part) {
			$part = trim($part);
			if($part !== '') $arr[] = $part;
		}
		$parsed = $arr;
	} else {
		$parsed = admin_json_normalize_scalar($rawVal, $spec['type']);
	}
	if(!empty($spec['path']) && is_array($spec['path'])) {
		$ref = &$data;
		foreach($spec['path'] as $seg) {
			if(!isset($ref[$seg]) || !is_array($ref[$seg])) $ref[$seg] = Array();
			$ref = &$ref[$seg];
		}
		$changed = ($ref !== $parsed);
		$ref = $parsed;
		return $changed;
	}
	$old = isset($data[$spec['key']]) ? $data[$spec['key']] : null;
	$changed = ($old !== $parsed);
	$data[$spec['key']] = $parsed;
	return $changed;
}

function regenerate_json_config_file($file, $data) {
	$encoded = json_encode($data, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
	if($encoded === false) {
		return false;
	}
	admin_cfg_backup($file);
	$encoded .= "\n";
	$bytes = file_put_contents($file, $encoded, LOCK_EX);
	if($bytes === false) {
		return false;
	}
	clearstatcache(true, $file);
	if(function_exists('engine_config')) {
		engine_config()->invalidateCache();
	}
	return true;
}

/**
 * Sync split per-map JSON files (`gamedata/config/maps_{cfg}/`) and lightweight `map_meta_{cfg}.json`
 * from an in-memory `$maps` array. When `$onlyMid` is provided and target dir already exists, updates
 * only that map file + `_index.json` + `map_meta_{cfg}.json`.
 */
function admin_sync_map_json_and_meta($cfgver, $maps, $onlyMid = null) {
	$cfgver = intval($cfgver);
	if($cfgver <= 0 || !is_array($maps)) return false;
	$dir = GAME_ROOT."./gamedata/config/maps_{$cfgver}";
	$firstInit = !is_dir($dir) || !file_exists($dir.'/_index.json');
	if(!is_dir($dir)) @mkdir($dir, 0777, true);

	$mapIds = Array();
	$summary = Array();
	$metaMaps = Array();
	foreach($maps as $mid => $branches) {
		$midInt = intval($mid);
		$mapIds[] = $midInt;
		$b0 = reset($branches);
		$summary[(string)$midInt] = Array(
			'name' => $midInt === 99 ? '全图随机池' : (isset($b0['plsinfo']) ? $b0['plsinfo'] : ''),
			'branches' => is_array($branches) ? count($branches) : 0,
			'tag' => isset($b0['tag']) ? $b0['tag'] : '',
		);
		if($midInt !== 99 && is_array($branches)) {
			foreach($branches as $bi => $b) {
				if(!is_array($b)) continue;
				$me = $b;
				unset($me['item'], $me['npc']);
				$metaMaps[$midInt][$bi] = $me;
			}
		}
		if(!$firstInit && $onlyMid !== null && intval($onlyMid) !== $midInt) {
			continue;
		}
		$mapDoc = Array(
			'_schema_index' => Array(
				'domain' => 'maps_split',
				'version' => 'M4.7',
				'types' => Array(
					'mid' => 'int (0..34 standard/special maps, 99 global random drop/NPC pool)',
					'branches' => 'Map<branchId:int, {plsinfo?:string, xyinfo?:string, areainfo?:string, bg?:string, events?:string[], isindoor?:string, flags?:string[], tag?:string, item:array[], npc:array}>',
				),
			),
			'mid' => $midInt,
			'branches' => $branches,
		);
		$fname = $dir.'/map_'.str_pad((string)$midInt, 2, '0', STR_PAD_LEFT).'.json';
		file_put_contents($fname, json_encode($mapDoc, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES)."\n", LOCK_EX);
		clearstatcache(true, $fname);
	}

	$indexDoc = Array(
		'_schema_index' => Array(
			'domain' => 'maps_index',
			'version' => 'M4.7',
			'description' => 'Index of split per-map JSON files used to compile runtime gameresource cache.',
		),
		'cfg' => $cfgver,
		'updated_at' => time(),
		'map_ids' => $mapIds,
		'summary' => $summary,
	);
	$idxFile = $dir.'/_index.json';
	file_put_contents($idxFile, json_encode($indexDoc, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES)."\n", LOCK_EX);
	clearstatcache(true, $idxFile);

	$metaDoc = Array(
		'_schema_index' => Array(
			'domain' => 'map_meta',
			'version' => 'M4.7',
			'description' => 'Lightweight map branch metadata (without item drop arrays) for fast RoomContext::hydrateMapInfoStaticFields().',
		),
		'maps' => $metaMaps,
	);
	$metaFile = GAME_ROOT."./gamedata/config/map_meta_{$cfgver}.json";
	file_put_contents($metaFile, json_encode($metaDoc, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES)."\n", LOCK_EX);
	clearstatcache(true, $metaFile);

	if(function_exists('engine_config')) {
		engine_config()->invalidateCache();
	}
	return true;
}

/**
 * Recompile `gamedata/cache/gameresource_{cfg}.php` from canonical split maps JSON + `spawn_rules_{cfg}.json`.
 */
function admin_compile_gameresource_from_json($cfgver) {
	$cfgver = intval($cfgver);
	if($cfgver <= 0) return false;
	$repo = new \NMForce\PHPDTS\Engine\Config\ConfigRepository($cfgver, 0, GAME_ROOT);
	$maps = $repo->getAllMaps($cfgver, true);
	$rules = $repo->getSpawnRules($cfgver, true);
	if(empty($maps) || empty($rules['npc_spawn_config'])) return false;
	$dst = GAME_ROOT."./gamedata/cache/gameresource_{$cfgver}.php";
	regenerate_gameresource_file(
		$dst,
		$maps,
		$rules['npc_spawn_config'],
		$rules['npc_sub_pls'],
		isset($rules['game_maps_mode']) && is_array($rules['game_maps_mode']) ? $rules['game_maps_mode'] : null
	);
	if(function_exists('engine_config')) {
		engine_config()->invalidateCache();
	}
	return true;
}

function admin_json_resolve_subpool(&$data, $domain, $subpool) {
	return \NMForce\PHPDTS\Engine\Config\JsonConfigEditor::resolveSubpool($data, (string)$domain, (string)$subpool);
}
