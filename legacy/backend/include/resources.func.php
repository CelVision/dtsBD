<?php

if(!defined('IN_GAME')) {
	exit('Access Denied');
}
# TODO: NO GLOBAL

# resources_1.php
function get_equip_list($mode=0)
{
	//装备列表
	$equip_list = Array('wep','wep2','arb','arh','ara','arf','art');
	$equip_list2 = Array
	(
		'W' => 'wep',
		'DB' => 'arb',
		'DH' => 'arh',
		'DA' => 'ara',
		'DF' => 'arf',
		'A' => 'art',
	);
	if($mode) return $equip_list2;
	return $equip_list;
}

# mixitem_1.json; vnmixitem_1.php;
function get_mixinfo()
{
	global $gamecfg,$gamevars;
	$mixinfo = engine_config()->getMixRecipes($gamecfg);

	# 向合成列表中加入玩家自定义合成
	if(file_exists(config("vnmixitem",$gamecfg)))
	{
		include config("vnmixitem",$gamecfg);
	}
	if(!empty($vn_mixinfo)) $mixinfo = array_merge($mixinfo,$vn_mixinfo);

	# 向合成列表中加入每局随机合成
	if(!empty($gamevars['random_mixlist']))  $mixinfo = array_merge($mixinfo,$gamevars['random_mixlist']);

	return $mixinfo;
}
function get_syncmixinfo()
{
	global $gamecfg;
	$cfgRepo = function_exists('engine_room')
		? engine_room()->getConfigRepo()
		: new \NMForce\PHPDTS\Engine\Config\ConfigRepository((int)$gamecfg);
	$prp_res = array();
	foreach($cfgRepo->getSynchroRecipes($gamecfg) as $rec){
		$prp_res[] = $rec['raw_row'];
	}
	return $prp_res;
}
function get_overlaymixinfo()
{
	global $gamecfg;
	$cfgRepo = function_exists('engine_room')
		? engine_room()->getConfigRepo()
		: new \NMForce\PHPDTS\Engine\Config\ConfigRepository((int)$gamecfg);
	$prp_res = array();
	foreach($cfgRepo->getOverlayRecipes($gamecfg) as $rec){
		$prp_res[] = $rec['raw_row'];
	}
	return $prp_res;
}

# achievement_1.php
function get_achtype($mode=0)
{
	include config("achievement",1);
	if($mode) return $diary_type;
	return $ach_type;
}
function get_hidden_achtype()
{
	include config("achievement",1);
	return $hidden_ach_type;
}
function get_achlist($a=NULL)
{
	include config("achievement",1);
	if(isset($a) && isset($ach_list[$a])) return $ach_list[$a];
	return $ach_list;
}

# setitems_1.json
function get_set_items()
{
	return engine_config()->getSetItems();
}
function get_set_items_info()
{
	return engine_config()->getSetItemsInfo();
}


?>
