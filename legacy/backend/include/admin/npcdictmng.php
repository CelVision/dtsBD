<?php
if(!defined('IN_ADMIN')) {
	exit('Access Denied');
}
include_once GAME_ROOT.'./include/admin/cfgfile.func.php';

$cmd_info = '';
if(!isset($command)) $command = 'list';

$rawCfg = isset($_POST['cfgver']) ? intval($_POST['cfgver']) : (isset($_GET['cfgver']) ? intval($_GET['cfgver']) : (isset($gamecfg) ? intval($gamecfg) : 1));
$allowTestCfg = (PHP_SAPI === 'cli' && $rawCfg === 98);
$cfgver = (in_array($rawCfg, Array(1, 2), true) || $allowTestCfg) ? $rawCfg : 1;

$targetFile = GAME_ROOT."./gamedata/config/npc_dict_{$cfgver}.json";
$fallbackFile = GAME_ROOT.'./gamedata/config/npc_dict_1.json';
$modeExists = file_exists($targetFile);
$readFile = $modeExists ? $targetFile : $fallbackFile;

$loadNpcDictDoc = static function ($path) {
	if(!file_exists($path)) return null;
	$raw = @file_get_contents($path);
	if(!is_string($raw) || $raw === '') return null;
	$dec = json_decode($raw, true);
	return is_array($dec) ? $dec : null;
};

$dictDoc = $loadNpcDictDoc($readFile);
if(!is_array($dictDoc) || !isset($dictDoc['npcdict']) || !is_array($dictDoc['npcdict'])) {
	$dictDoc = Array('npcdict' => Array(), 'npc_evolve' => Array());
	$cmd_info = "警告：未能读取或解析 {$readFile}。";
}
$npcdict = &$dictDoc['npcdict'];
if(!isset($dictDoc['npc_evolve']) || !is_array($dictDoc['npc_evolve'])) {
	$dictDoc['npc_evolve'] = Array();
}
$npc_evolve = &$dictDoc['npc_evolve'];

$expanded_type = -1;
$expanded_name = '';

$npc_int_fields = array_merge(
	Array('icon','club','lvl','mhp','msp','att','def','money','rage','pose','tactic','skills','skill','rp','state','mode','help_count','killnum','wp','wk','wg','wc','wd','wf',
		'wepe','weps','arbe','arbs','arhe','arhs','arae','aras','arfe','arfs','arte','arts'),
	admin_cfg_num_fields('itme'),
	admin_cfg_num_fields('itms')
);
$npc_str_fields = array_merge(
	Array('gd','inf','teamID','teamPass','wep','wepk','wepsk','arb','arbk','arbsk','arh','arhk','arhsk','ara','arak','arask','arf','arfk','arfsk','art','artk','artsk'),
	admin_cfg_num_fields('itm'),
	admin_cfg_num_fields('itmk'),
	admin_cfg_num_fields('itmsk')
);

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
		adminlog('npcdictmng', 'clone_mode2', 'npc_dict_2.json');
		$modeExists = true;
		$readFile = $targetFile;
		$dictDoc = $loadNpcDictDoc($readFile) ?: $dictDoc;
		$npcdict = &$dictDoc['npcdict'];
		$npc_evolve = &$dictDoc['npc_evolve'];
		$cmd_info = '已从模式 1 派生独立配置 '.basename($targetFile).'，现在可安全修改。';
	} else {
		$cmd_info = '派生模式 2 独立副本失败，请检查目录写权限。';
	}
} elseif(strpos($command,'expand_') === 0) {
	$cparts = explode('_', $command);
	$rn = isset($cparts[1]) ? intval($cparts[1]) : -1;
	$rtype = isset($_POST["rtype_$rn"]) ? intval($_POST["rtype_$rn"]) : -1;
	$rname = isset($_POST["rname_$rn"]) ? trim($_POST["rname_$rn"]) : '';
	$rname = admin_cfg_decode($rname);
	if($rname !== '' && isset($npcdict[$rtype][$rname])) {
		$expanded_type = $rtype;
		$expanded_name = $rname;
	} else {
		$cmd_info = 'NPC条目不存在。';
	}
} elseif($command == 'submit') {
	if(!$modeExists) {
		$cmd_info = '模式 '.$cfgver.' 尚未派生独立配置文件，已阻止误改模式 1；请先点击“从模式 1 派生模式 2 独立副本”。';
	} else {
		$stype = isset($_POST['typeId']) ? intval($_POST['typeId']) : -1;
		$sname = isset($_POST['npcname']) ? admin_cfg_decode(trim($_POST['npcname'])) : '';
		if($sname === '' || !isset($npcdict[$stype][$sname])) {
			$cmd_info = '提交的NPC条目不存在，未修改。';
		} else {
			$chg = 0;
			$d = &$npcdict[$stype][$sname];
			foreach($npc_int_fields as $k) {
				if(isset($_POST[$k]) && array_key_exists($k,$d)) {
					$new = intval(trim($_POST[$k]));
					if($new != $d[$k]) {
						$d[$k] = admin_cfg_typed($d[$k], $new);
						$chg++;
					}
				}
			}
			foreach($npc_str_fields as $k) {
				if(isset($_POST[$k]) && array_key_exists($k,$d)) {
					$new = trim(admin_cfg_decode($_POST[$k]));
					if($new !== (string)$d[$k]) {
						$d[$k] = admin_cfg_typed($d[$k], $new);
						$chg++;
					}
				}
			}
			if(isset($_POST['description']) && array_key_exists('description',$d)) {
				$new = admin_cfg_decode($_POST['description']);
				if($new !== $d['description']) {
					$d['description'] = $new;
					$chg++;
				}
			}
			if(isset($_POST['str_clubskillpara']) && trim($_POST['str_clubskillpara']) !== '') {
				$json = admin_cfg_decode($_POST['str_clubskillpara']);
				$arr = json_decode($json, true);
				if(is_array($arr)) {
					if($arr != $d['clubskillpara']) {
						$d['clubskillpara'] = $arr;
						$chg++;
					}
				} else {
					$cmd_info .= 'clubskillpara JSON解析失败，该字段未修改。<br>';
				}
			}
			unset($d);
			if($chg) {
				if(regenerate_json_config_file($targetFile, $dictDoc)) {
					adminlog('npcdictmng', $stype.'/'.$sname, $cfgver);
					$cmd_info .= "NPC [{$stype}] {$sname} 修改 {$chg} 处并已写入 ".basename($targetFile)."。";
				} else {
					$cmd_info .= '写入 JSON 配置文件失败，请检查文件权限。';
				}
			} else {
				$cmd_info .= "未检测到NPC [{$stype}] {$sname} 的有效修改。";
			}
			$expanded_type = $stype;
			$expanded_name = $sname;
		}
	}
} elseif($command == 'restore') {
	if(!$modeExists) {
		$cmd_info = '当前模式尚未建立独立文件，无法恢复备份。';
	} else {
		$bakfile = $targetFile.'.bak';
		if(file_exists($bakfile)) {
			copy($bakfile, $targetFile);
			clearstatcache(true, $targetFile);
			if(function_exists('engine_config')) engine_config()->invalidateCache();
			adminlog('npcdictmng', 'restore', $cfgver);
			$cmd_info = '已从备份恢复配置文件（撤销最近一次保存）。';
			$reloaded = $loadNpcDictDoc($targetFile);
			if(is_array($reloaded)) {
				$dictDoc = $reloaded;
				$npcdict = &$dictDoc['npcdict'];
				$npc_evolve = &$dictDoc['npc_evolve'];
			}
		} else {
			$cmd_info = '备份文件不存在（保存过一次后才会生成备份）。';
		}
	}
}

$npcdisplay = Array();
$rowidx = 0;
foreach($npcdict as $typeId => $group) {
	foreach($group as $nname => $ndata) {
		$r = Array();
		$r['type'] = $typeId;
		$r['name'] = $nname;
		$r['name_h'] = htmlspecialchars($nname);
		$r['source'] = isset($ndata['source']) ? $ndata['source'] : '';
		$r['lvl'] = isset($ndata['lvl']) ? $ndata['lvl'] : '';
		$r['mhp'] = isset($ndata['mhp']) ? $ndata['mhp'] : '';
		$r['ad'] = (isset($ndata['att']) ? $ndata['att'] : '-').'/'.(isset($ndata['def']) ? $ndata['def'] : '-');
		$r['wep'] = isset($ndata['wep']) ? htmlspecialchars($ndata['wep']) : '';
		if($typeId == $expanded_type && $nname === $expanded_name) {
			$r['expanded'] = true;
			$r['btnword'] = '收起';
			$r['btncmd'] = 'list';
			$r['edittable'] = admin_npcdict_edit_table($ndata);
		} else {
			$r['expanded'] = false;
			$r['btnword'] = '展开';
			$r['btncmd'] = 'expand_'.$rowidx;
		}
		$npcdisplay[] = $r;
		$rowidx++;
	}
}

$dict_short = basename($readFile).($modeExists ? '' : '（回退模式1预览）');
$has_bak = $modeExists && file_exists($targetFile.'.bak');
$cfg1_sel = ($cfgver == 1 ? ' selected' : '');
$cfg2_sel = ($cfgver == 2 ? ' selected' : '');
$cfg98_sel = ($cfgver == 98 ? ' selected' : '');

include template('admin_npcdictmng');
