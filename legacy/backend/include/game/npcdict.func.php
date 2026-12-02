<?php
if(!defined('IN_GAME')) exit('Access Denied');

// NPC辞典化统一spawn系统
// 本文件实现新函数，与旧系统并行运行，完成测试后替换旧系统
//
// 索引方式：spawn_npc($typeId, $npcName, $num, ...)
// 数据来源：$npcdict (npcdict_1.php) + $npc_evolve (进化关系映射)
// 刷新配置：$npc_spawn_config / $npc_sub_pls 迁至 gameresource（gamedata/cache/gameresource_1.php 文末）
// 地图分支 'npc' 字段双语义：扁平 Array(typeId,...)=引用标注（数量查全局config，兼容旧数据）；
// 结构化 Array(typeId => num)=图级固定刷新（数量直接由地图分支定义，试点：88 SCP→图32）；99段为全图随机池

// 懒加载刷新配置（优先经 ConfigRepository 读取 spawn_rules / split maps，兼顾房间副本与旧版回退）
function load_npc_spawn_data() {
	if(isset($GLOBALS['npc_spawn_config']) && isset($GLOBALS['npc_sub_pls']) && isset($GLOBALS['maps'])) return;
	global $gamecfg;
	$repo = function_exists('engine_config')
		? engine_config(isset($gamecfg) ? (int)$gamecfg : null)
		: new \NMForce\PHPDTS\Engine\Config\ConfigRepository(isset($gamecfg) ? (int)$gamecfg : 1);
	if(!isset($GLOBALS['npc_spawn_config']) || !isset($GLOBALS['npc_sub_pls'])) {
		$rules = $repo->getSpawnRules($gamecfg ?? null);
		if(!isset($GLOBALS['npc_spawn_config'])) $GLOBALS['npc_spawn_config'] = $rules['npc_spawn_config'];
		if(!isset($GLOBALS['npc_sub_pls'])) $GLOBALS['npc_sub_pls'] = $rules['npc_sub_pls'];
	}
	if(!isset($GLOBALS['maps'])) {
		$GLOBALS['maps'] = $repo->getAllMaps($gamecfg ?? null);
	}
}

// 获取typeId的spawn配置
function get_npc_spawn_config($type, $mode = 'init') {
	load_npc_spawn_data();
	if(isset($GLOBALS['npc_spawn_config'][$mode][$type])) {
		return $GLOBALS['npc_spawn_config'][$mode][$type];
	}
	return array('num' => 0, 'pls' => 99, 'exclude' => array());
}

// 获取sub级别pls覆盖
function get_npc_sub_pls($type, $name) {
	load_npc_spawn_data();
	if(isset($GLOBALS['npc_sub_pls'][$type][$name])) {
		return $GLOBALS['npc_sub_pls'][$type][$name];
	}
	return null;
}

// 地图分支npc字段结构化（typeId=>num）→ 图级固定刷新计划（试点：88 SCP→图32）
// 扁平 Array(typeId,...) 不入计划，继续走全局 $npc_spawn_config['init']（兼容旧数据）
// 注：同一type配在多图时后者覆盖前者（当前语义：固定刷新type↔图一一对应）
function get_map_npc_plan() {
	global $mapid,$mapinfo;
	load_npc_spawn_data();
	if(empty($GLOBALS['maps']) || !is_array($GLOBALS['maps'])) return array();
	$plan = array();
	foreach($GLOBALS['maps'] as $mid => $branches) {
		if($mid == 99 || !is_array($branches)) continue; // 99池：随机散布类走全局config
		// 本局图集已定时（rs_game后）：未入选图的图级NPC不入计划——图级内容跟随图
		// （快速模式英灵殿34/SCP32等缺席时这些NPC不刷；否则会被"落废图回退随机"撒到本局各图）
		// mapinfo未初始化的上下文（旧测试/工具）不过滤，保持全量plan兼容
		if(!empty($mapinfo['plsinfo']) && !isset($mapinfo['plsinfo'][$mid])) continue;
		$bid = (isset($mapid[$mid]) && isset($branches[$mapid[$mid]])) ? intval($mapid[$mid]) : 0;
		if(!isset($branches[$bid]['npc']) || !is_array($branches[$bid]['npc'])) continue;
		$narr = $branches[$bid]['npc'];
		$keys = array_keys($narr);
		if(empty($keys) || $keys === range(0, count($keys) - 1)) continue; // 扁平引用
		foreach($narr as $type => $num) {
			$plan[intval($type)] = array('num' => intval($num), 'pls' => intval($mid), 'exclude' => array());
		}
	}
	return $plan;
}

// 加载NPC辞典（优先读取 gamedata/config/npc_dict_{cfg}.json，经 ConfigRepository 按 mtime 缓存与失效）
function get_npcdict() {
	global $gamecfg;
	$repo = function_exists('engine_config')
		? engine_config(isset($gamecfg) ? (int)$gamecfg : null)
		: new \NMForce\PHPDTS\Engine\Config\ConfigRepository(isset($gamecfg) ? (int)$gamecfg : 1);
	return $repo->getNpcDict(isset($gamecfg) ? (int)$gamecfg : null);
}

// 获取某个typeId下所有NPC名称列表
function get_npcdict_names($type) {
	$d = get_npcdict();
	if(!isset($d['dict'][$type])) return array();
	return array_keys($d['dict'][$type]);
}

// 获取单个NPC数据（已展平，无需array_merge）
function get_npcdict_data($type, $name) {
	$d = get_npcdict();
	if(!isset($d['dict'][$type][$name])) return null;
	return $d['dict'][$type][$name];
}

// 开局刷新池 — 还原原版 npc_1.php 语义：
// 同组内优先取 sub 来源（原 npc_1.php 条目）；纯 asub 组（如92种火）回退用全部 asub 条目；
// esub（进化目标）与同组内的 asub（addnpc专属召唤，如type1的强版红暮）不参与开局刷新
function get_npc_init_pool($type) {
	$d = get_npcdict();
	if(!isset($d['dict'][$type])) return array();
	$sub_names = $asub_names = array();
	foreach($d['dict'][$type] as $name => $data) {
		$src = isset($data['source']) ? $data['source'] : 'sub';
		if($src == 'sub') $sub_names[] = $name;
		elseif($src == 'asub') $asub_names[] = $name;
	}
	return !empty($sub_names) ? $sub_names : $asub_names;
}

// 统一spawn函数 — 替代 addnpc()
// 参数与 addnpc() 对齐，$sub 数字下标改为 $name 字符串
function spawn_npc($type, $name, $num = 1, $time = 0, $anpcdata = NULL, $pls_override = NULL) {
	global $now,$db,$gtablepre,$tablepre,$log,$mapinfo,$typeinfo,$arealist,$areanum,$gamecfg;
	global $hidding_typelist,$deepzones;
	include_once GAME_ROOT."./include/game/clubslct.func.php";

	$time = $time == 0 ? $now : $time;

	$npcdata = get_npcdict_data($type, $name);
	if(!$npcdata) {
		return;
	}

	$summon_ids = array();
	$namelist = array();

	for($i = 0; $i < $num; $i++) {
		$npc = $npcdata;
		$npc['type'] = $type;
		$npc['endtime'] = $time;
		$npc['exp'] = round(($npc['lvl'] * 2 + 1) * $GLOBALS['baseexp']);
		$npc['sNo'] = $i;
		$npc['hp'] = $npc['mhp'];
		$npc['sp'] = $npc['msp'];
		if(!isset($npc['state'])) $npc['state'] = 0;

		// 六系熟练度：未单独设置的用skill填充
		foreach(array('p','k','g','c','d','f') as $val) {
			if(!isset($npc['w'.$val]) || !$npc['w'.$val]) $npc['w'.$val] = isset($npc['skill']) ? $npc['skill'] : 0;
		}

		// 性别：r=随机
		if($npc['gd'] == 'r') $npc['gd'] = rand(0,1) ? 'm' : 'f';

		// 位置分配：优先级 pls_override > sub_pls配置 > spawn_config('add') > 默认99
		if($pls_override !== NULL) {
			$npc['pls'] = $pls_override;
		} else {
			$sub_pls = get_npc_sub_pls($type, $name);
			if(is_array($sub_pls)) $sub_pls = array_values(array_intersect($sub_pls, array_keys($mapinfo['plsinfo'])));
			if(!empty($sub_pls)) {
				$npc['pls'] = $sub_pls[array_rand($sub_pls)];
			} else {
				$cfg = get_npc_spawn_config($type, 'add');
				$cfg_pls = $cfg['pls'];
				if(is_array($cfg_pls)) {
					$t_pls = array_values(array_intersect($cfg_pls, array_keys($mapinfo['plsinfo'])));
					$npc['pls'] = !empty($t_pls) ? $t_pls[array_rand($t_pls)] : rand_npc_pls(false);
				} elseif($cfg_pls === 99 || $cfg_pls === null) {
					$areaarr = array_slice($arealist, $areanum + 1);
					if(empty($areaarr)) {
						$npc['pls'] = 0;
					} else {
						shuffle($areaarr);
						$npc['pls'] = $areaarr[0];
						if(in_array($npc['type'], $hidding_typelist)) {
							while(in_array($npc['pls'], $deepzones)) {
								shuffle($areaarr);
								$npc['pls'] = $areaarr[0];
							}
						}
					}
				} else {
					// 'name:地图名' 寻靶（免写死坐标，地图数据改名/重排id自动跟随）；其余按字面值固定；落到本局未入选标准图时回退随机
					$npc['pls'] = resolve_npc_target_pls($cfg_pls);
					if($npc['pls'] < 35 && !isset($mapinfo['plsinfo'][$npc['pls']])) $npc['pls'] = rand_npc_pls(false);
				}
			}
		}

		// 称号技能初始化
		if(!empty($npc['club'])) changeclub($npc['club'], $npc);
		// 自定义技能初始化
		if(!empty($npc['clubskill']) || !empty($npc['clubskillpara'])) customtclubskill($npc);

		// 自定义数据覆盖（与addnpc逻辑一致）
		if(!empty($anpcdata)) {
			foreach($anpcdata as $adkey => $advalue) {
				if(is_array($advalue)) continue;
				$npc[$adkey] = $advalue;
			}
			if(isset($anpcdata['clbstatus'])) {
				foreach(array('a','b','c','d','e') as $cbs) {
					if(isset($anpcdata['clbstatus'][$cbs])) $npc['clbstatus'.$cbs] = $anpcdata['clbstatus'][$cbs];
				}
			}
			if(isset($anpcdata['clbpara'])) {
				$npc['clbpara'] = is_array($npc['clbpara']) ? array_merge($npc['clbpara'], $anpcdata['clbpara']) : $anpcdata['clbpara'];
			}
		}

		// 格式化并写入DB
		$npc = player_format_with_db_structure($npc);
		$db->array_insert("{$tablepre}players", $npc);
		$summon_ids[] = $db->insert_id();

		$newsname = $typeinfo[$type] . ' ' . $npc['name'];
		if($num > 1) {
			$namelist[$newsname] += 1;
		} else {
			addnews($now, 'addnpc', $newsname);
		}
		unset($npc);
	}

	if($num > 1) {
		foreach($namelist as $aname => $anum) {
			addnews($now, 'addnpcs', $aname, $anum);
		}
	} else {
		return $summon_ids;
	}
	return;
}

// 位置寻靶：'name:地图名' → 按本局选中分支的 plsinfo 匹配图id（地图id重排/分支改名自动跟随，免写死坐标）
// 匹配不到（改名/删除/未填充分支）时回退全图随机（与 pls=99 同语义）
function resolve_npc_target_pls($pls) {
	global $arealist, $areanum, $mapid, $log;
	if(is_string($pls) && strpos($pls, 'name:') === 0) {
		$tname = trim(substr($pls, 5));
		load_npc_spawn_data();
		if(is_array($GLOBALS['maps'])) {
			foreach($GLOBALS['maps'] as $mid => $branches) {
				if($mid == 99 || !is_array($branches)) continue;
				$bid = (isset($mapid[$mid]) && isset($branches[$mapid[$mid]])) ? intval($mapid[$mid]) : 0;
				if(isset($branches[$bid]['plsinfo']) && $branches[$bid]['plsinfo'] === $tname) return intval($mid);
			}
		}
		// 寻靶失败：回退随机并提示（不中断召唤流程）
		$areaarr = array_slice($arealist, $areanum + 1);
		if(!empty($areaarr)) {
				if(isset($log) && $log !== '') $log .= '但预定目标区域似乎并不存在于这个世界，召唤偏离了预定地点……<br>';
				shuffle($areaarr);
				return $areaarr[0];
		}
		return 0;
	}
	return $pls;
}

// 随机spawn — 从某个typeId下随机选一个NPC生成
// 用于电掣召唤仪等随机召唤场景
function spawn_npc_random($type, $num = 1, $time = 0, $anpcdata = NULL, $pls_override = NULL) {
	$names = get_npcdict_names($type);
	if(empty($names)) return;
	$name = $names[array_rand($names)];
	return spawn_npc($type, $name, $num, $time, $anpcdata, $pls_override);
}

// 随机落点：本局图池排除norandnpc（+躲避类另避deepzone）后随机（池差集，无死循环，等价原do-while分布）
function rand_npc_pls($avoiddeep = false) {
	global $mapinfo,$deepzones,$norandnpc_pls;
	$keys = array_keys($mapinfo['plsinfo']);
	$pool = array_diff($keys, $norandnpc_pls);
	if($avoiddeep) $pool = array_diff($pool, $deepzones);
	if(empty($pool)) $pool = $keys;
	return $pool[array_rand($pool)];
}

// 全图模拟落点（开局批量刷新专用）：“刷到完整大地图再摘出到本局”——全量模拟池随机
// （npc/npcdeep按躲避类型，排除norandom_npc/+deepzone），落点不在本局的返回NULL=丢弃该NPC
// （保持每图NPC密度与全量一致；全量模式模拟池=全集无丢弃；运行时召唤请用 rand_npc_pls）
// 快速模式：改为“平摊”——总量保持，落点直接随机本局图池（不模拟全量、不丢弃），每图密度上升适应短局
function sim_npc_pls($avoiddeep = false) {
	global $gamevars,$mapinfo,$deepzones,$norandnpc_pls,$gamecfg;
	if($gamecfg == 2) return rand_npc_pls($avoiddeep);
	$key = $avoiddeep ? 'npcdeep' : 'npc';
	if(!empty($gamevars['sim_full_pls'][$key])) {
		$sim_pool = $gamevars['sim_full_pls'][$key];
	} else {
		$sim_pool = array_values(array_diff(array_keys($mapinfo['plsinfo']), $norandnpc_pls));
		if($avoiddeep) $sim_pool = array_values(array_diff($sim_pool, $deepzones));
	}
	if(empty($sim_pool)) $sim_pool = array_keys($mapinfo['plsinfo']);
	$pls = $sim_pool[array_rand($sim_pool)];
	return isset($mapinfo['plsinfo'][$pls]) ? $pls : NULL;
}

// 开局批量刷新 — 替代 rs_game() mode&8 的NPC初始化逻辑
// num/pls 从 gameresource 的 $npc_spawn_config['init'] 读取，sub级pls从 $npc_sub_pls 读取
function spawn_npc_all($time = 0) {
	global $now,$db,$gtablepre,$tablepre,$log,$mapinfo,$typeinfo,$arealist,$areanum,$gamecfg;
	global $hidding_typelist,$deepzones,$norandnpc_pls;
	include_once GAME_ROOT."./include/game/clubslct.func.php";

	$time = $time == 0 ? $now : $time;
	$plsnum = sizeof($mapinfo['plsinfo']);
	$d = get_npcdict();

	// 清空旧NPC
	$db->query("DELETE FROM {$tablepre}players WHERE type>0");

	// 地图分支结构化npc（typeId=>num）优先于全局init配置（图级固定刷新，试点：88 SCP→图32）
	$map_plan = get_map_npc_plan();
	$tableName = "{$tablepre}players";
	$isV4Table = class_exists('\\NMForce\\PHPDTS\\Engine\\Persistence\\PlayerRowCodec')
		&& \NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec::detectTableMode($db, $tableName) === \NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec::MODE_V4_CLEAN;
	$isRealDb = ($db instanceof \dbstuff);
	$npcBatch = array();
	$flushBatch = static function () use ($db, $tableName, &$npcBatch) {
		if (!empty($npcBatch)) {
			$db->array_insert($tableName, $npcBatch);
			$npcBatch = array();
		}
	};

	foreach($d['dict'] as $type => $npcs) {
		// 开局刷新池（sub优先/纯asub组回退/排除esub进化目标，见 get_npc_init_pool）
		$names = get_npc_init_pool($type);
		// 从 spawn 配置读取 typeId 级别的 num 和 pls（地图结构化npc优先）
		$cfg = isset($map_plan[$type]) ? $map_plan[$type] : get_npc_spawn_config($type, 'init');
		// 排除不参与开局刷新的NPC
		$exclude = isset($cfg['exclude']) ? $cfg['exclude'] : array();
		if(!empty($exclude)) {
			$names = array_diff($names, $exclude);
			$names = array_values($names);
		}
		$namecount = count($names);
		if($namecount == 0) continue;

		$num = $cfg['num'];
		$cfg_pls = $cfg['pls'];
		if($num <= 0) continue;

		// sub数量大于num时打乱顺序（与原逻辑一致）
		$shuffled = $names;
		if($namecount > $num) shuffle($shuffled);

		for($j = 1; $j <= $num; $j++) {
			// 轮询选择NPC
			$name = $shuffled[($j - 1) % $namecount];
			$npcdata = $npcs[$name];

			$npc = $npcdata;
			$npc['type'] = $type;
			$npc['endtime'] = $time;
			$npc['sNo'] = $j;
			$npc['hp'] = $npc['mhp'];
			$npc['sp'] = $npc['msp'];
			$npc['exp'] = round(2 * $npc['lvl'] * $GLOBALS['baseexp']);
			if(!isset($npc['state'])) $npc['state'] = 0;

			// 六系熟练度
			foreach(array('p','k','g','c','d','f') as $val) {
				if(!isset($npc['w'.$val]) || !$npc['w'.$val]) $npc['w'.$val] = isset($npc['skill']) ? $npc['skill'] : 0;
			}

			// 性别
			if($npc['gd'] == 'r') $npc['gd'] = rand(0,1) ? 'm' : 'f';

			// 称号技能
			if(!empty($npc['club'])) changeclub($npc['club'], $npc);
			if(!empty($npc['clubskill']) || !empty($npc['clubskillpara'])) customtclubskill($npc);

			// 位置：优先 sub_pls配置 > spawn_config('init') > 随机；候选均限制在本局地图集合内（快速模式废图不落点）
			$sub_pls = get_npc_sub_pls($type, $name);
			if(is_array($sub_pls)) $sub_pls = array_values(array_intersect($sub_pls, array_keys($mapinfo['plsinfo'])));
			if(!empty($sub_pls)) {
				$npc['pls'] = $sub_pls[array_rand($sub_pls)];
			} elseif(is_array($cfg_pls)) {
				$t_pls = array_values(array_intersect($cfg_pls, array_keys($mapinfo['plsinfo'])));
				$npc['pls'] = !empty($t_pls) ? $t_pls[array_rand($t_pls)] : rand_npc_pls(in_array($npc['type'], $hidding_typelist));
			} elseif($cfg_pls === 99 || $cfg_pls === null) {
				// 随机区域：模拟全量大地图随机+摘出到本局（每图NPC密度与全量一致）；躲避类另避deepzone；落废图丢弃该NPC
				$spls = sim_npc_pls(in_array($npc['type'], $hidding_typelist));
				if($spls === NULL) continue;
				$npc['pls'] = $spls;
			} else {
				// 'name:地图名' 寻靶（免写死坐标，地图数据改名/重排id自动跟随）；其余按字面值固定；
				// 开局固定刷新：目标图未入选本局→不刷（图级内容跟随图）；
				// 运行时召唤的落废图回退随机在 spawn_npc add 路径，语义不同不共用
				$npc['pls'] = resolve_npc_target_pls($cfg_pls);
				if($npc['pls'] < 35 && !isset($mapinfo['plsinfo'][$npc['pls']])) continue;
			}

			$npc['state'] = 0;
			if ($isV4Table) {
				include_once GAME_ROOT.'./include/game/itemmain.func.php';
				reload_equip_items($npc);
				$formatted = \NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec::encodeToV4($npc, true);
				if ($isRealDb) {
					foreach ($formatted as $fk => $fv) {
						if (is_string($fv)) $formatted[$fk] = addslashes($fv);
					}
				}
			} else {
				$formatted = player_format_with_db_structure($npc);
				if (isset($formatted['pid']) && ($formatted['pid'] === '' || (int)$formatted['pid'] === 0)) {
					unset($formatted['pid']);
				}
			}
			$npcBatch[] = $formatted;
			if (count($npcBatch) >= 50) {
				$flushBatch();
			}
			unset($npc, $formatted);
		}
	}
	$flushBatch();
}

// NPC进化 — 替代 evonpc()
// 用 $npc_evolve 映射查进化目标，从辞典取进化后属性，UPDATE到DB
function evolve_npc($type, $name) {
	global $now,$db,$gtablepre,$tablepre,$log,$mapinfo,$typeinfo,$gamecfg;
	global $club_skillslist,$cskills;

	if(!$type || !$name) return false;

	$d = get_npcdict();
	$evolve_map = $d['evolve'];

	// 查进化目标
	if(!isset($evolve_map[$type][$name])) return false;
	$evo_name = $evolve_map[$type][$name];

	// 同名进化时用_evo后缀取进化后数据
	$lookup_name = ($evo_name == $name) ? $name . '_evo' : $evo_name;
	$evo_data = get_npcdict_data($type, $lookup_name);
	if(!$evo_data) {
		// 尝试不带后缀
		$evo_data = get_npcdict_data($type, $evo_name);
		if(!$evo_data) return false;
	}

	// 查DB中现有NPC
	$result = $db->query("SELECT * FROM {$tablepre}players WHERE type = '$type' AND name = '$name'");
	$num = $db->num_rows($result);
	if(!$num) return false;

	// 用进化后数据覆盖
	$npc = $evo_data;
	$npc['hp'] = $npc['mhp'];
	$npc['sp'] = $npc['msp'];
	$npc['exp'] = round(($npc['lvl'] * 2 + 1) * $GLOBALS['baseexp']);
	if(!isset($npc['state'])) $npc['state'] = 0;

	// 进化后熟练度：全部设为skill（与原evonpc一致）
	$npc['wp'] = $npc['wk'] = $npc['wg'] = $npc['wc'] = $npc['wd'] = $npc['wf'] = $npc['skill'];
	unset($npc['skill']);

	// 进化后技能初始化（与原evonpc一致）
	if(empty($npc['clbpara'])) $npc['clbpara']['skill'] = array();
	if(isset($club_skillslist[$npc['club']])) {
		$npc_csk = $club_skillslist[$npc['club']];
		foreach($npc_csk as $sk) getclubskill($sk, $npc['clbpara']);
	}
	if(!empty($npc['clubskill'])) {
		foreach($npc['clubskill'] as $sk) getclubskill($sk, $npc['clbpara']);
	}
	if(!empty($npc['clubskillpara'])) {
		foreach($npc['clubskillpara'] as $sk => $skarr) {
			foreach($skarr as $skpara => $skvalue) set_skillpara($sk, $skpara, $skvalue, $npc['clbpara']);
		}
	}
	unset($npc['clubskill']);
	unset($npc['clubskillpara']);

	$npc['clbpara'] = json_encode($npc['clbpara'], JSON_UNESCAPED_UNICODE);

	// 用DB结构过滤字段，避免非DB列（source/description/help_count等）
	$npc = player_format_with_db_structure($npc);

	// 构建UPDATE语句（排除pid等不应UPDATE的字段）
	$skip_keys = array_flip(array('pid','type','pass','ip','sNo','endtime','validtime','deathtime','cmdnum','cdsec','cdmsec','cdtime','action','validtime'));
	$qry = '';
	foreach($npc as $key => $val) {
		if(isset($skip_keys[$key])) continue;
		$qry .= "$key = '{$val}',";
	}
	if(!empty($qry)) {
		$qry = substr($qry, 0, -1);
		$db->query("UPDATE {$tablepre}players SET $qry WHERE type = '$type' AND name = '$name'");
	}

	return $npc;
}

// 旧函数兼容层 — 用旧参数(type,sub数字)调用新系统
// 便于渐进迁移：调用方暂不改参数，内部转换后走spawn_npc
function addnpc_compat($type, $sub, $num, $time = 0, $anpcdata = NULL, $pls_override = NULL) {
	$d = get_npcdict();
	if(!isset($d['dict'][$type])) return;
	// 仅取 source='asub' 的条目，与原 addnpc_1.php 的 sub 数组对齐
	$asub_names = array();
	foreach($d['dict'][$type] as $name => $data) {
		if(isset($data['source']) && $data['source'] === 'asub') $asub_names[] = $name;
	}
	if(!isset($asub_names[$sub])) return;
	return spawn_npc($type, $asub_names[$sub], $num, $time, $anpcdata, $pls_override);
}
