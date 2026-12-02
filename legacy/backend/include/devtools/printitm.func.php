<?php

function print_itm_namelist()
{
	global $checkstr,$gamecfg,$exit;
	$in_file = config('itmlist',$gamecfg);
	if(!file_exists($in_file))
	{
		$iarr=Array();
		//获取所有地图刷新道具道具名（item数据已合入gameresource）
		global $maps;
		include config('gameresource',$gamecfg);
		foreach($maps as $imap => $branches)
		{
			foreach($branches as $ibranch => $branch)
			{
				if(empty($branch['item'])) continue;
				foreach($branch['item'] as $item)
				{
					$iname = $item[2];
					if(!in_array($iname,$iarr)) $iarr[] = $iname;
				}
			}
		}
		$cfgRepo = function_exists('engine_room')
			? engine_room()->getConfigRepo()
			: new \NMForce\PHPDTS\Engine\Config\ConfigRepository((int)$gamecfg);
		//获取所有商店出售道具道具名
		foreach($cfgRepo->getShopCatalog($gamecfg) as $entry)
		{
			if(!empty($entry['itm']) && !in_array($entry['itm'],$iarr)) $iarr[] = $entry['itm'];
		}
		//获取所有合成列表中的合成结果
		foreach($cfgRepo->getMixRecipes($gamecfg) as $lst)
		{
			if(!in_array($lst['result'][0],$iarr)) $iarr[] = $lst['result'][0];
		}	
		//获取同调结果
		foreach($cfgRepo->getSynchroRecipes($gamecfg) as $rec)
		{
			$in = $rec['result']['itm'];
			if($in !== '' && !in_array($in,$iarr)) $iarr[] = $in;
		}
		//获取超量结果
		foreach($cfgRepo->getOverlayRecipes($gamecfg) as $rec)
		{
			$in = $rec['result']['itm'];
			if($in !== '' && !in_array($in,$iarr)) $iarr[] = $in;
		}
		//获取礼品盒/游戏王/浮云/开局道具
		foreach(array('present','box','fy','stitem','stwep') as $poolId)
		{
			foreach($cfgRepo->getLootPool($poolId, $gamecfg) as $entry)
			{
				if($entry['itm'] !== '' && !in_array($entry['itm'],$iarr)) $iarr[] = $entry['itm'];
			}
		}
		//多重武器
		foreach($cfgRepo->getWeaponChanges($gamecfg) as $chg)
		{
			if($chg['from'] !== '' && !in_array($chg['from'],$iarr)) $iarr[] = $chg['from'];
			if($chg['to'] !== '' && !in_array($chg['to'],$iarr)) $iarr[] = $chg['to'];
		}
		//福袋 鹅鹅鹅鹅鹅鹅鹅鹅鹅鹅鹅鹅鹅鹅
		foreach(Array('00','O1','WC','WD','WF','WG','WK','WP','') as $rnm)
		{
			$poolId = 'random'.$rnm;
			$tiers = $cfgRepo->getTieredLootPool($poolId, $gamecfg)['tiers'] ?? array();
			foreach(Array('itmlow','itmmedium','itmhigh','antimeta') as $rlvl)
			{
				if(empty($tiers[$rlvl])) continue;
				foreach($tiers[$rlvl] as $entry)
				{
					if($entry['itm'] !== '' && !in_array($entry['itm'],$iarr)) $iarr[] = $entry['itm'];
				}
			}
		}
		//NPC掉落
		include_once GAME_ROOT.'./include/game/npcdict.func.php';
		$d = get_npcdict();
		foreach($d['dict'] as $ntype => $npcs)
		{
			foreach($npcs as $nname => $npc)
			{
				foreach(array('wep','arb','arh','ara','arf','art','itm1','itm2','itm3','itm4','itm5','itm6') as $nipval)
				{
					if(isset($npc[$nipval]) && $npc[$nipval] && !in_array($npc[$nipval],$iarr)) $iarr[] = $npc[$nipval];
				}
			}
		}
		//头衔附赠
		global $title_valid;
		foreach($title_valid as $tv => $tvarr)
		{
			foreach($tvarr as $tvkey => $tvitm)
			{
				if(in_array($tvkey,array('wep','arb','arh','ara','arf','art','itm1','itm2','itm3','itm4','itm5','itm6')) && !in_array($tvitm,$iarr))
				{
					$iarr[] = $tvitm;
				}
			}
		}
		//加入些特殊道具
		$sp_arr = Array('悲叹之种','面包','矿泉水','秋刀鱼罐头',);
		foreach($sp_arr as $spi)
		{
			if(!in_array($spi,$iarr)) $iarr[] = $spi;
		}
		$cont = '';
		$cont = str_replace('?>','',str_replace('<?','<?php',$checkstr));
		$cont .= '$item_namelist = ' . var_export($iarr,1).";\r\n?>";
		writeover($in_file, $cont);
		chmod($in_file,0777);
		echo "成功生成了道具名列表。<br>".$exit;
	}
	else 
	{
		echo "道具名列表已存在，如需要重新生成，请删除{$in_file}后再次打开本页面。<br>".$exit;
	}
}

?>
