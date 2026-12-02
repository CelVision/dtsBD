<?php
if(!defined('IN_ADMIN')) {
	exit('Access Denied');
}
include_once GAME_ROOT.'./include/admin/cfgfile.func.php';

use NMForce\PHPDTS\Engine\Config\JsonConfigEditor;

$cmd_info = '';
if(!isset($command)) $command = 'view';
$registry = admin_json_domain_registry();
$validDomains = array_keys($registry);

// 解析域与模式（优先 POST，其次 GET，默认 loot_pools / 模式1）
$reqDomain = isset($_POST['domain']) ? trim(admin_cfg_decode($_POST['domain'])) : (isset($_GET['domain']) ? trim(admin_cfg_decode($_GET['domain'])) : '');
$domain = in_array($reqDomain, $validDomains, true) ? $reqDomain : 'loot_pools';

$rawCfg = isset($_POST['cfgver']) ? intval($_POST['cfgver']) : (isset($_GET['cfgver']) ? intval($_GET['cfgver']) : (isset($gamecfg) ? intval($gamecfg) : 1));
$allowTestCfg = (PHP_SAPI === 'cli' && $rawCfg === 98);
$cfgver = (in_array($rawCfg, Array(1, 2), true) || $allowTestCfg) ? $rawCfg : 1;

$targetFile = GAME_ROOT."./gamedata/config/{$domain}_{$cfgver}.json";
$fallbackFile = GAME_ROOT."./gamedata/config/{$domain}_1.json";
$modeExists = file_exists($targetFile);
$readFile = $modeExists ? $targetFile : $fallbackFile;

$defaultSubpool = isset($registry[$domain]['default_subpool']) ? $registry[$domain]['default_subpool'] : '';

// 切换域/模式或初始进入菜单时重置子区、搜索与分页状态
if($command === 'jsoncfgmng' || $command === 'switch_target') {
	$subpool = $defaultSubpool;
	$page = 0;
	$q = '';
	$filterVal = '';
} else {
	$subpool = isset($_POST['subpool']) ? trim(admin_cfg_decode($_POST['subpool'])) : (isset($_GET['subpool']) ? trim(admin_cfg_decode($_GET['subpool'])) : '');
	if($subpool === '' && $defaultSubpool !== '') $subpool = $defaultSubpool;
	$page = isset($_POST['page']) ? intval($_POST['page']) : (isset($_GET['page']) ? intval($_GET['page']) : 0);
	$q = isset($_POST['q']) ? trim(admin_cfg_decode($_POST['q'])) : '';
	if(isset($_POST['filter'])) $filterVal = trim(admin_cfg_decode($_POST['filter']));
	elseif(isset($_POST['kindfilter'])) $filterVal = trim(admin_cfg_decode($_POST['kindfilter']));
	else $filterVal = '';
}

if(strpos($command, 'open_') === 0) {
	$subpool = substr($command, 5);
	$page = 0;
	$filterVal = '';
} elseif($command === 'close_subpool') {
	$subpool = $defaultSubpool;
	$page = 0;
} elseif(strpos($command, 'page_') === 0) {
	$page = intval(substr($command, 5));
} elseif($command === 'search') {
	$page = 0;
}
if($page < 0) $page = 0;

// 读取当前 JSON 数据
$data = null;
if(file_exists($readFile)) {
	$rawJson = file_get_contents($readFile);
	if(is_string($rawJson) && $rawJson !== '') {
		$decoded = json_decode($rawJson, true);
		if(is_array($decoded)) $data = $decoded;
	}
}
if(!is_array($data)) {
	$data = Array();
	$cmd_info = "警告：未能读取或解析 {$readFile}。";
}

// ── 派生模式 2 / 恢复备份 ──
if($command === 'clone_mode2') {
	if($cfgver !== 2) {
		$cmd_info = '仅在切换到模式 2 后才能派生独立副本。';
	} elseif($modeExists) {
		$cmd_info = basename($targetFile).' 已存在，无需重复派生。';
	} elseif(!file_exists($fallbackFile)) {
		$cmd_info = '模式 1 源文件不存在，无法派生。';
	} elseif(copy($fallbackFile, $targetFile)) {
		clearstatcache(true, $targetFile);
		if(function_exists('engine_config')) engine_config()->invalidateCache();
		if($domain === 'spawn_rules') admin_compile_gameresource_from_json($cfgver);
		adminlog('jsoncfgmng', 'clone_mode2', $domain.'_2.json');
		$modeExists = true;
		$readFile = $targetFile;
		$cmd_info = '已从模式 1 派生独立配置文件 '.basename($targetFile).'，现在可安全修改。';
	} else {
		$cmd_info = '派生模式 2 独立副本失败，请检查目录写权限。';
	}
} elseif($command === 'restore') {
	if(!$modeExists) {
		$cmd_info = '当前模式尚未建立独立文件，无法恢复备份。';
	} else {
		$bakfile = $targetFile.'.bak';
		if(file_exists($bakfile)) {
			if(copy($bakfile, $targetFile)) {
				clearstatcache(true, $targetFile);
				if(function_exists('engine_config')) engine_config()->invalidateCache();
				if($domain === 'spawn_rules' && in_array($cfgver, Array(1, 2), true)) {
					admin_compile_gameresource_from_json($cfgver);
				}
				adminlog('jsoncfgmng', 'restore', basename($targetFile));
				$decoded = json_decode((string)file_get_contents($targetFile), true);
				if(is_array($decoded)) $data = $decoded;
				$cmd_info = '已从备份恢复 '.basename($targetFile).'（撤销最近一次保存）。';
			} else {
				$cmd_info = '从备份恢复失败，请检查文件权限。';
			}
		} else {
			$cmd_info = '备份文件不存在（保存过一次后才会生成备份）。';
		}
	}
}

$scalarSpecs = JsonConfigEditor::domainScalarSpecs($domain);

// ── 保存全局标量配置 ──
if($command === 'save_scalars') {
	if(!$modeExists) {
		$cmd_info = '模式 '.$cfgver.' 尚未派生独立配置文件，已阻止误改模式 1；请先点击“派生模式2独立副本”。';
	} elseif(empty($scalarSpecs)) {
		$cmd_info = '当前配置域无标量参数可保存。';
	} else {
		$chg = 0;
		foreach($scalarSpecs as $sp) {
			$f = 'scalar_'.$sp['key'];
			if(isset($_POST[$f]) && admin_json_write_scalar($data, $sp, admin_cfg_decode($_POST[$f]))) {
				$chg++;
			}
		}
		if($chg > 0) {
			if(regenerate_json_config_file($targetFile, $data)) {
				if($domain === 'spawn_rules' && in_array($cfgver, Array(1, 2), true)) {
					admin_compile_gameresource_from_json($cfgver);
				}
				adminlog('jsoncfgmng', $domain.'/scalars', basename($targetFile));
				$cmd_info = basename($targetFile)." 全局参数已保存 {$chg} 处修改。";
			} else {
				$cmd_info = '保存 JSON 失败（编码错误或文件不可写）。';
			}
		} else {
			$cmd_info = '未检测到全局参数的有效修改。';
		}
	}
}

// ── 保存当前展开子表（只修改/删除 POST 中呈现的行索引，其余页与过滤外行原样保留）──
if($command === 'submit') {
	if(!$modeExists) {
		$cmd_info = '模式 '.$cfgver.' 尚未派生独立配置文件，已阻止误改模式 1；请先点击“派生模式2独立副本”。';
	} else {
		$ctx = admin_json_resolve_subpool($data, $domain, $subpool);
		if(!$ctx['valid']) {
			$cmd_info = '提交的配置区段无效或尚未展开，未修改。';
		} else {
			$chg = 0;
			$schema = $ctx['schema'];
			$allowAdd = !empty($ctx['allow_add']);
			$origRows = $ctx['rows'];
			$origCount = count($origRows);
			$postMax = isset($_POST['row_max_idx']) ? intval($_POST['row_max_idx']) : $origCount;
			if($postMax < $origCount) $postMax = $origCount;
			if(!$allowAdd) $postMax = $origCount;
			if($postMax > $origCount + 200) $postMax = $origCount + 200;

			$newRows = Array();
			for($i = 0; $i < $postMax; $i++) {
				$del = $allowAdd && !empty($_POST["rowdel_{$i}"]);
				$submitted = admin_json_row_submitted($schema, $i, $_POST);
				if($i < $origCount) {
					if($del) {
						$chg++;
						continue;
					}
					if(!$submitted) {
						$newRows[] = $origRows[$i];
						continue;
					}
					$cand = admin_json_parse_row($schema, $i, $_POST, $origRows[$i]);
					if(json_encode($cand, JSON_UNESCAPED_UNICODE) !== json_encode($origRows[$i], JSON_UNESCAPED_UNICODE)) {
						$chg++;
						$newRows[] = $cand;
					} else {
						$newRows[] = $origRows[$i];
					}
				} else {
					if($del || !$submitted) continue;
					$cand = admin_json_parse_row($schema, $i, $_POST, null);
					if(admin_json_row_is_empty($schema, $cand)) continue;
					$newRows[] = $cand;
					$chg++;
				}
			}

			if($chg > 0) {
				JsonConfigEditor::commitSubpoolRows($data, $domain, $subpool, $newRows);
			}

			// 分级奖池附属元数据（note / rolls.le 阈值）保存
			if($ctx['tiered_key'] !== '' && isset($data['tiered_pools'][$ctx['tiered_key']])) {
				$tp = &$data['tiered_pools'][$ctx['tiered_key']];
				if(isset($_POST['pool_note'])) {
					$newNote = trim(admin_cfg_decode($_POST['pool_note']));
					$oldNote = isset($tp['note']) ? (string)$tp['note'] : '';
					if($newNote !== $oldNote && !($newNote === '' && !isset($tp['note']))) {
						$tp['note'] = $newNote;
						$chg++;
					}
				}
				if(isset($tp['rolls']) && is_array($tp['rolls'])) {
					foreach($tp['rolls'] as $ri => &$rollEntry) {
						if(isset($rollEntry['le']) && isset($_POST["rolls_{$ri}_le"])) {
							$newLe = intval($_POST["rolls_{$ri}_le"]);
							if($newLe !== intval($rollEntry['le'])) {
								$rollEntry['le'] = $newLe;
								$chg++;
							}
						}
					}
					unset($rollEntry);
				}
				unset($tp);
			}

			if($chg > 0) {
				if(regenerate_json_config_file($targetFile, $data)) {
					if($domain === 'spawn_rules' && in_array($cfgver, Array(1, 2), true)) {
						admin_compile_gameresource_from_json($cfgver);
					}
					adminlog('jsoncfgmng', $domain.'/'.$subpool, basename($targetFile));
					$cmd_info = basename($targetFile)." [{$subpool}] 已保存 {$chg} 处修改，并更新备份与缓存。";
				} else {
					$cmd_info = '保存 JSON 失败（编码错误或文件不可写）。';
				}
			} else {
				$cmd_info = "未检测到 [{$subpool}] 的有效修改。";
			}
		}
	}
}

// ── 准备导航与视图数据 ──
$target_short = basename($readFile).($modeExists ? '' : '（回退模式1预览）');
$has_bak = $modeExists && file_exists($targetFile.'.bak');

// 全局标量渲染数据
$scalar_views = Array();
foreach($scalarSpecs as $sp) {
	$scalar_views[] = Array(
		'key' => $sp['key'],
		'label' => htmlspecialchars($sp['label']),
		'size' => intval($sp['size']),
		'val' => htmlspecialchars(admin_json_read_scalar($data, $sp)),
	);
}
$has_scalars = !empty($scalar_views);

// loot_pools 专属平铺/分级树
$flat_summary = Array();
$tiered_summary = Array();
if($domain === 'loot_pools') {
	$flatLabels = $registry['loot_pools']['flat_labels'];
	if(isset($data['flat_pools']) && is_array($data['flat_pools'])) {
		foreach($data['flat_pools'] as $pk => $items) {
			$spKey = 'flat:'.$pk;
			$isActive = ($subpool === $spKey);
			$flat_summary[] = Array(
				'key' => $pk,
				'label' => isset($flatLabels[$pk]) ? $flatLabels[$pk] : $pk,
				'count' => is_array($items) ? count($items) : 0,
				'active' => $isActive,
				'btncmd' => $isActive ? 'close_subpool' : 'open_'.$spKey,
				'btnword' => $isActive ? '收起' : '展开',
			);
		}
	}
	$tieredLabels = $registry['loot_pools']['tiered_labels'];
	if(isset($data['tiered_pools']) && is_array($data['tiered_pools'])) {
		foreach($data['tiered_pools'] as $pk => $poolObj) {
			$tierBtns = Array();
			if(isset($poolObj['tiers']) && is_array($poolObj['tiers'])) {
				foreach($poolObj['tiers'] as $tk => $titems) {
					$spKey = 'tier:'.$pk.':'.$tk;
					$tierBtns[] = Array(
						'name' => $tk,
						'count' => is_array($titems) ? count($titems) : 0,
						'sp_key' => $spKey,
						'active' => ($subpool === $spKey),
					);
				}
			}
			$metaSummary = '';
			if(!empty($poolObj['rolls']) && is_array($poolObj['rolls'])) {
				$parts = Array();
				foreach($poolObj['rolls'] as $re) {
					$dest = isset($re['tier']) ? $re['tier'] : (isset($re['external_pools']) ? implode('+', $re['external_pools']) : '?');
					if(isset($re['le'])) $parts[] = '≤'.$re['le'].'→'.$dest;
					elseif(!empty($re['else'])) $parts[] = '其余→'.$dest;
				}
				$metaSummary = implode(' | ', $parts);
			} elseif(!empty($poolObj['note'])) {
				$metaSummary = (string)$poolObj['note'];
			}
			$tiered_summary[] = Array(
				'key' => $pk,
				'label' => isset($tieredLabels[$pk]) ? $tieredLabels[$pk] : $pk,
				'meta' => htmlspecialchars($metaSummary),
				'tiers' => $tierBtns,
			);
		}
	}
}

// 通用多区段导航（special_craft / setitems / audio / club21 / elementmix / combatcfg）
$section_summary = Array();
if($domain !== 'loot_pools' && !empty($registry[$domain]['sections']) && $defaultSubpool === '') {
	foreach($registry[$domain]['sections'] as $sk => $slabel) {
		$secCtx = admin_json_resolve_subpool($data, $domain, $sk);
		$cnt = !empty($secCtx['valid']) ? count($secCtx['rows']) : 0;
		$isActive = ($subpool === $sk);
		$section_summary[] = Array(
			'key' => $sk,
			'label' => $slabel,
			'count' => $cnt,
			'active' => $isActive,
			'btncmd' => $isActive ? 'close_subpool' : 'open_'.$sk,
			'btnword' => $isActive ? '收起' : '展开',
		);
	}
}
$has_sections = !empty($section_summary);

// ── 准备展开区编辑表格与分页 ──
$editor_active = false;
$editor_title = '';
$editor_orig_count = 0;
$editor_pagelen = 50;
$editor_allow_add = true;
$editor_has_close = ($defaultSubpool === '');
$editor_header_html = '';
$editor_rows_html = '';
$editor_pagebtns_html = '';
$editor_cols_attr = '';
$editor_tiered_meta = false;
$editor_tiered_note = '';
$editor_rolls = Array();
$has_editor_rolls = false;
$filter_label = '';
$filter_opts = Array();
$has_filter_opts = false;

$ctxView = admin_json_resolve_subpool($data, $domain, $subpool);
if(!empty($ctxView['valid'])) {
	$editor_active = true;
	$schema = $ctxView['schema'];
	$editor_title = $ctxView['title'];
	$editor_allow_add = !empty($ctxView['allow_add']);
	$allRows = $ctxView['rows'];
	$editor_orig_count = count($allRows);

	$filterField = !empty($ctxView['filter_field']) ? (string)$ctxView['filter_field'] : '';
	if($filterField !== '') {
		$filter_label = !empty($ctxView['filter_label']) ? (string)$ctxView['filter_label'] : $filterField;
		$fCounts = Array();
		foreach($allRows as $row) {
			$fv = isset($row[$filterField]) ? (string)$row[$filterField] : '';
			if(!isset($fCounts[$fv])) $fCounts[$fv] = 0;
			$fCounts[$fv]++;
		}
		if($filterField === 'kind' || $filterField === 'tier') {
			ksort($fCounts, SORT_NUMERIC);
		}
		foreach($fCounts as $fv => $cnt) {
			$filter_opts[] = Array(
				'val' => htmlspecialchars($fv),
				'label' => htmlspecialchars($fv.'（'.$cnt.'条）'),
				'sel' => ($filterVal !== '' && $filterVal === (string)$fv) ? ' selected' : '',
			);
		}
		$has_filter_opts = !empty($filter_opts);
	}

	$matchedIndices = Array();
	foreach($allRows as $idx => $row) {
		if($filterField !== '' && $filterVal !== '' && (string)(isset($row[$filterField]) ? $row[$filterField] : '') !== $filterVal) {
			continue;
		}
		if($q !== '' && !admin_json_row_matches($schema, $row, $q)) {
			continue;
		}
		$matchedIndices[] = $idx;
	}
	$totalMatched = count($matchedIndices);
	$maxPage = $totalMatched > 0 ? (int)ceil($totalMatched / $editor_pagelen) - 1 : 0;
	if($page > $maxPage) $page = $maxPage;
	$sliceIndices = array_slice($matchedIndices, $page * $editor_pagelen, $editor_pagelen);

	$editor_header_html = admin_json_table_header($schema, $editor_allow_add);
	$editor_rows_html = admin_json_table_rows($schema, $allRows, $sliceIndices, $editor_allow_add);
	$editor_pagebtns_html = admin_json_pagebtns($page, $totalMatched, $editor_pagelen);

	$colSpecs = Array();
	foreach(admin_json_schema_columns($schema) as $c) {
		$colSpecs[] = Array('key' => $c['key'], 'size' => intval($c['size']), 'readonly' => !empty($c['readonly']));
	}
	$editor_cols_attr = htmlspecialchars(json_encode($colSpecs), ENT_QUOTES);

	if(!empty($ctxView['tiered_key']) && isset($data['tiered_pools'][$ctxView['tiered_key']])) {
		$editor_tiered_meta = true;
		$tp = $data['tiered_pools'][$ctxView['tiered_key']];
		$editor_tiered_note = htmlspecialchars(isset($tp['note']) ? (string)$tp['note'] : '');
		if(isset($tp['rolls']) && is_array($tp['rolls'])) {
			foreach($tp['rolls'] as $ri => $re) {
				$dest = isset($re['tier']) ? (string)$re['tier'] : (isset($re['external_pools']) ? implode('+', $re['external_pools']) : '');
				$editor_rolls[] = Array(
					'idx' => $ri,
					'dice' => htmlspecialchars(isset($re['dice']) ? (string)$re['dice'] : ''),
					'has_le' => isset($re['le']),
					'le' => isset($re['le']) ? intval($re['le']) : 0,
					'is_else' => !empty($re['else']),
					'dest' => htmlspecialchars($dest),
					'achvar' => htmlspecialchars(isset($re['achvar']) ? (string)$re['achvar'] : ''),
				);
			}
		}
		$has_editor_rolls = !empty($editor_rolls);
	}
}
unset($ctxView);

$domain_opts = Array();
foreach($registry as $dk => $meta) {
	$domain_opts[] = Array(
		'val' => $dk,
		'label' => $meta['label'],
		'sel' => ($domain === $dk ? ' selected' : ''),
	);
}
$domain_desc = htmlspecialchars($registry[$domain]['desc']);
$subpool_h = htmlspecialchars($subpool);
$q_h = htmlspecialchars($q);
$filter_h = htmlspecialchars($filterVal);
$has_active_filter = ($q !== '' || $filterVal !== '');
$cfg1_sel = ($cfgver == 1 ? ' selected' : '');
$cfg2_sel = ($cfgver == 2 ? ' selected' : '');
$cfg98_sel = ($cfgver == 98 ? ' selected' : '');

include template('admin_jsoncfgmng');
