<?php

if(!defined('IN_GAME')) {
	exit('Access Denied');
}

// 快速模式抽图：按gameresource的$game_maps_mode配方（tag池抽取+entry锁定+exclude排除）
// 返回本局入选图id列表；无配置/空=全量（常规模式行为不变）
function rs_game_active_maps($maps, $mode_cfg = null)
{
	$allmaps = Array();
	foreach($maps as $mid => $branches) { if($mid != 99) $allmaps[] = $mid; }

	if(empty($mode_cfg) || !is_array($mode_cfg)) return $allmaps;

	$entry = isset($mode_cfg['entry']) ? (int)$mode_cfg['entry'] : 0;
	$exclude = isset($mode_cfg['exclude']) && is_array($mode_cfg['exclude']) ? $mode_cfg['exclude'] : Array();
	$pick = isset($mode_cfg['pick']) && is_array($mode_cfg['pick']) ? $mode_cfg['pick'] : Array();

	// 图级tag池（约定同图各分支同类，取首个非空分支tag）
	$pools = Array();
	foreach($allmaps as $mid) {
		if($mid == $entry || in_array($mid, $exclude)) continue;
		$tag = '';
		foreach($maps[$mid] as $b) { if(!empty($b['tag'])) { $tag = $b['tag']; break; } }
		if($tag !== '') $pools[$tag][] = $mid;
	}

	$active = Array($entry);
	foreach($pick as $tag => $num) {
		if(empty($pools[$tag])) continue;
		$num = min((int)$num, count($pools[$tag]));
		if($num <= 0) continue;
		$picked = $num == 1 ? Array(array_rand(array_flip($pools[$tag]))) : array_rand(array_flip($pools[$tag]), $num);
		foreach($picked as $pmid) $active[] = (int)$pmid;
	}
	return $active;
}

// 开局地图组装：activelist推导→分支轮换（lockbranch数据驱动锁分支）→mapinfo构建
// 从rs_game mode&2抽出为独立函数（可测）；plsinfo等键=入选图id（快速模式为非连续子集）
function rs_game_build_mapinfo($maps, $mode_cfg = null)
{
	$activelist = rs_game_active_maps($maps, $mode_cfg);
	$entry = $activelist[0];

	//生成出一个0和1组成的array，每个位置对应一个地图（entry不轮换）
	$mapid = Array($entry => 0);
	foreach($activelist as $id) {
		if($id == $entry) continue;
		$mapid[$id] = rand(0,99) > 50 ? 1 : 0;
	}
	//lockbranch地图（如英灵殿/雏菊）锁死基础分支不轮换，特性见gameresource地图flags
	foreach($activelist as $id) {
		if(isset($maps[$id][0]['flags']) && in_array('lockbranch', $maps[$id][0]['flags'])) $mapid[$id] = 0;
	}
	//tada!地图序号表：全字段按图id提取；选中分支缺失/空名时兜底0号分支
	$mapinfo = Array();
	$mapinfo['branch'] = Array();
	foreach($activelist as $id) {
		if (!isset($maps[$id][$mapid[$id]]) || empty($maps[$id][$mapid[$id]]['plsinfo']))
		{//32个地图我还没有构思好,有替代就用，没有就用0
			$mapid[$id] = 0;
		}
		$mapinfo['branch'][$id] = (int)$mapid[$id];
		$mapinfo['plsinfo'][$id] = $maps[$id][$mapid[$id]]['plsinfo'];
		$mapinfo['xyinfo'][$id] = $maps[$id][$mapid[$id]]['xyinfo'];
		$mapinfo['areainfo'][$id] = $maps[$id][$mapid[$id]]['areainfo'];
		$mapinfo['events'][$id] = $maps[$id][$mapid[$id]]['events'];
		$mapinfo['bg'][$id] = $maps[$id][$mapid[$id]]['bg'];
		$mapinfo['isindoor'][$id] = $maps[$id][$mapid[$id]]['isindoor'];
		//提取选中分支的特性flags（分支级差异：轮换到不同分支可有不同特性）
		$mapinfo['flags'][$id] = isset($maps[$id][$mapid[$id]]['flags']) ? $maps[$id][$mapid[$id]]['flags'] : Array();
	}
	return Array($mapid, $mapinfo);
}

// 全量模拟落点池：快速模式随机落点“刷到完整大地图再摘出到本局”的数据基础
// 三池：drop(排norandom_drop) / npc(排norandom_npc) / npcdeep(npc池再排deepzone)
// 排除按全量图各分支flags并集（保守：任一分支带排除flag即不入池）；
// 全量模式时本局=全集，摘出无丢弃，行为与原模式一致
function rs_game_sim_pools($maps)
{
	$drop = Array(); $npc = Array(); $deep = Array();
	foreach($maps as $mid => $branches) {
		if($mid == 99) continue;
		$flg = Array();
		foreach($branches as $b) { if(!empty($b['flags'])) $flg = array_unique(array_merge($flg, $b['flags'])); }
		if(!in_array('norandom_drop', $flg)) $drop[] = $mid;
		if(!in_array('norandom_npc', $flg)) $npc[] = $mid;
		if(in_array('deepzone', $flg)) $deep[] = $mid;
	}
	return Array('drop'=>$drop, 'npc'=>$npc, 'npcdeep'=>array_values(array_diff($npc, $deep)));
}

function rs_game($mode = 0) {
	global $db,$gtablepre,$tablepre,$groomid,$gamecfg,$now,$gamestate,$typeinfo,$areanum,$areaadd,$afktime,$combonum,$deathlimit;
//	$stime=getmicrotime();
	$dir = GAME_ROOT.'./gamedata/';
	$sqldir = GAME_ROOT.'./gamedata/sql/'; 
	if ($mode & 1) {
		//重设玩家互动信息、聊天记录、地图道具、地图陷阱、进行状况
		$sql = file_get_contents("{$sqldir}reset.sql");
		$sql = str_replace("\r", "\n", str_replace(' bra_', ' '.$tablepre, $sql));
		
		$db->queries($sql);
		//重设游戏进行状况的时间
		/*if($fp = fopen("{$dir}newsinfo.php", 'wb')) {
			global $checkstr;
			fwrite($fp, $checkstr);
			fclose($fp);
		} else {
			gexit('Can not write to cache files, please check directory ./gamedata/ and ./gamedata/cache/ .', __file__, __line__);
		}*/
		
		//清空战斗信息
		global $hdamage,$hplayer,$noisetime,$noisepls,$noiseid,$noiseid2,$noisemode,$starttime,$gamevars,$mapinfo;
		$hdamage = 0;
		$hplayer = '';
		$noisetime = 0;
		$noisepls = 0;
		$noiseid = 0;
		$noiseid2 = 0;
		$noisemode = '';
		save_combatinfo();
		
		//修改反挂机间隔
		$afktime = $starttime;
		//重设连斗判断死亡数
		$combonum = $deathlimit;
		//重设游戏剧情开关
		$gamevars = Array();
		if (function_exists('engine_room')) {
			engine_room()->setGameVars($gamevars);
		}
		
	}
	if ($mode & 2) {

//生成地图（快速模式按$game_maps_mode抽图，详见 rs_game_active_maps / rs_game_build_mapinfo）
		include config('gameresource',$gamecfg);
		global $mapid, $mapinfo, $gamevars;
		list($mapid, $mapinfo) = rs_game_build_mapinfo($maps, isset($game_maps_mode) ? $game_maps_mode : null);
		//新mapinfo生成后立即派生全局排除表，供同调用的mode&16（物品刷新）使用
		derive_map_flaglists();
		//全量模拟池存入gamevars（持久化）：快速模式随机落点“刷到完整大地图再摘出到本局”用
		//（99池物品落图 mode&16 / 开局NPC随机 sim_npc_pls；全量模式模拟池=全集，无丢弃）
		$gamevars['sim_full_pls'] = rs_game_sim_pools($maps);
		save_gameinfo();
//地图生成部分结束
/*      留个纪念吧

		//-------------------------------------------
		//map_1.php生成部分。common.inc.php似乎是一个绕不过的坎，每次行动都需要引用配置文件中的plsinfo等变量
		//之后想到好办法再重构吧，这里直接走捷径了
		//-------------------------------------------
    
//plsinfo起手
		file_put_contents( GAME_ROOT.'./gamedata/maps_1.php','<?php'.PHP_EOL.'$mapinfo['plsinfo'] = Array('.PHP_EOL,);
        for($i=0 ; $i<35 ;$i++)
       {
		//file_put_contents( GAME_ROOT.'./debug.txt',var_export($mapinfo[$i]['plsinfo'],1),FILE_APPEND);
		file_put_contents( GAME_ROOT.'./gamedata/maps_1.php',var_export($i,1)."=>",FILE_APPEND);
		file_put_contents( GAME_ROOT.'./gamedata/maps_1.php',var_export($mapinfo[$i]['plsinfo'],1),FILE_APPEND);
		file_put_contents( GAME_ROOT.'./gamedata/maps_1.php',','.PHP_EOL,FILE_APPEND);
       }
//areainfo部分
	   file_put_contents( GAME_ROOT.'./gamedata/maps_1.php',');'.PHP_EOL.'$mapinfo['areainfo'] = Array('.PHP_EOL,FILE_APPEND);
	   for($i=0 ; $i<35 ;$i++)
	   {
	
		file_put_contents( GAME_ROOT.'./gamedata/maps_1.php',var_export($i,1)."=>",FILE_APPEND);
		//反斜杠需要处理一下
		$ainfo = var_export($mapinfo[$i]['areainfo'],1);
		$binfo = str_replace('\\', '', $ainfo);
		file_put_contents( GAME_ROOT.'./gamedata/maps_1.php',$binfo,FILE_APPEND);
		file_put_contents( GAME_ROOT.'./gamedata/maps_1.php',','.PHP_EOL,FILE_APPEND);
       }
//结尾，写东西在这行前面写就行
	   file_put_contents( GAME_ROOT.'./gamedata/maps_1.php',');'.PHP_EOL.'function advance_gamestate() {
global $db,$gtablepre,$tablepre,$groomid,$now,$gamestate,$starttime,$startmin,$gamenum,$gamevars,$rsgame_bots;
global $areatime,$areahour,$areawarntime,$areawarn,$areanum,$arealimit,$areaadd,$validnum,$validlimit;
global $alivenum,$deathnum,$afktime,$antiAFKertime,$combolimit,$combonum,$deathlimit,$deathdeno,$deathnume;
global $hdamage,$hplayer,$noisemode,$weather,$hack,$optime,$mapinfo;
$ginfochange = false;

//判定游戏准备
if(!$gamestate)
{
if(($starttime)&&($now > $starttime - $startmin*60)) {
$gamenum++;
$gamestate = 10;
$hdamage = 0;
$hplayer = '';
$noisemode = '';
rs_game(1+2+4+8+16+32);
$ginfochange = true;
}
}
//判定游戏开始
if($gamestate == 10)
{
if($now >= $starttime) {
$gamestate = 20;

# 小房间开始游戏
if(!empty($groomid))
{
addnews($starttime,'newroomgame',$gamenum,$groomid);
}
# 大房间开始游戏
else
{
addnews($starttime,'newgame',$gamenum);
# 是否部署BOT -> 数量;  只有大房间会部署bot
$gamevars['botplayer'] = $rsgame_bots;
}

systemputchat($starttime,'newgame');
$ginfochange = true;
}
}
//判定增加禁区
if (($gamestate > 10)&&($now > $areatime)) {
while($now>$areatime){
$o_areatime = $areatime;
$areatime += $areahour*60;
add_once_area($o_areatime);
$areawarn = 0;
$ginfochange = true;
}
//判定警告增加禁区
}elseif(($gamestate > 10)&&($now > $areatime - $areawarntime)&&(!$areawarn)){
areawarn();
$ginfochange = true;
}

if($gamestate == 20) {
$arealimit = $arealimit > 0 ? $arealimit : 1;
if(($validnum <= 0)&&($areanum >= $arealimit*$areaadd)) {//判定无人参加并结束游戏
gameover($areatime-3599,'end4');
} elseif(($areanum >= $arealimit*$areaadd) || ($validnum >= $validlimit)) {//判定游戏停止激活
$gamestate = 30;
$ginfochange = true;
}
}

if($gamestate < 40 && $gamestate > 20 && $alivenum <= $combolimit) {//判定进入连斗条件1：停止激活时玩家数少于特定值
$gamestate = 40;
addnews($now,'combo');
systemputchat($now,'combo');
$ginfochange = true;
}elseif($gamestate < 40 && $gamestate >= 20 && $combonum && $deathnum >= $combonum){//判定进入连斗条件2：死亡人数超过特定公式计算出的值
$real_combonum = $deathlimit + ceil($validnum/$deathdeno) * $deathnume;
if($deathnum >= $real_combonum){
$gamestate = 40;
addnews($now,'combo');
systemputchat($now,'combo');
}else{
$combonum = $real_combonum;
addnews($now,'comboupdate',$combonum,$deathnum);
systemputchat($now,'comboupdate',$combonum);
}
$ginfochange = true;
}

if (($gamestate >= 40)&&($now > $afktime + $antiAFKertime * 60)) {//判定自动反挂机
antiAFK();
$afktime = $now;
$ginfochange = true;
}

if($gamestate >= 40) {
$result = $db->query("SELECT pid FROM {$tablepre}players WHERE hp>0 AND type=0");
$alivenum = $db->num_rows($result);
save_gameinfo();
if($alivenum <= 1) {
gameover();
}
}

if($ginfochange){
save_gameinfo();
}
}
?>',FILE_APPEND);
	   */


		//控制台初始化(这里也是一开始循环调用了！)
		include GAME_ROOT. './gamedata/controlcfg.php';
		global $gamevars,$log;
		$gamevars['rand_controls'] = Array();
		foreach($controls as $ckey => $clist)
		{
			$c_temp = $clist[0];
			$c_code = explode('-',substr($clist[1],1));
			$c_temp .= rand($c_code[0],$c_code[1]);
			$gamevars['rand_controls'][$ckey] = Array($c_temp,$clist[2]);
			unset($clist);
		}
		save_gameinfo();

		//echo " - 禁区初始化 - ";
		global $rswtharr,$arealist,$areanum,$weather,$hack,$areatime,$starttime,$startmin,$areaadd,$areahour;
		list($sec,$min,$hour,$day,$month,$year,$wday,$yday,$isdst) = localtime($starttime);
		$areatime = (ceil(($starttime + $areahour*60)/600))*600;//$areahour已改为按分钟计算，ceil是为了让禁区分钟为10的倍数
		$plsnum = sizeof($mapinfo['plsinfo']);
		//arealist：本局全部图id随机排序，入口图(0)固定队首；快速模式为非连续键集，从mapinfo派生
		$arealist = array_keys($mapinfo['plsinfo']);
		$arealist = array_values(array_diff($arealist, Array(0)));
		shuffle($arealist);
		array_unshift($arealist,0);
		//file_put_contents( GAME_ROOT.'./debug.txt',var_export($arealist,1),FILE_APPEND);
		$areanum = 0;
		$weather = $rswtharr[array_rand($rswtharr)];
		$hack = 0;
		movehtm($areatime);

		
	}
	if ($mode & 4) {
		//echo " - 角色数据库初始化 - ";
		global $validnum,$alivenum,$deathnum;
		$sql = file_get_contents("{$sqldir}players.sql");
		$sql = str_replace("\r", "\n", str_replace(' bra_', ' '.$tablepre, $sql));
		$db->queries($sql);
		//runquery($sql);
		$validnum = $alivenum = $deathnum = 0;
	}
	if ($mode & 8) {
		//echo " - NPC初始化 - ";
		include_once GAME_ROOT."./include/game/npcdict.func.php";
		spawn_npc_all($now);
	}
	if ($mode & 16) {
		//echo " - 地图道具/陷阱初始化 - ";
		//感谢 Martin1994 提供地图道具数据库化的源代码
		global $gamevars,$mapinfo,$noranddrop_pls;
		$iqry = $tqry = '';
//		if($gamestate == 0){
//			global $checkstr;
//			dir_clear("{$dir}mapitem/");
//			for($i = 0;$i < $plsnum; $i++){
//				$mapfile = GAME_ROOT."./gamedata/mapitem/{$i}mapitem.php";
//				writeover($mapfile,$checkstr);
//			}
//		}



//通过mapid分支选择对应地图的物品列表（item数据已合入gameresource）
		global $mapid, $maps;
		include config('gameresource',$gamecfg);
		$an = $areanum ? ceil($areanum/$areaadd) : 0;
		//遍历本局每个地图ID（快速模式为非连续键集），根据$mapid选择分支
		foreach(array_keys($mapinfo['plsinfo']) as $imap) {
			$ibranch = isset($mapid[$imap]) ? $mapid[$imap] : 0;
			if(!isset($maps[$imap][$ibranch]['item'])) continue;
			foreach($maps[$imap][$ibranch]['item'] as $item) {
				list($iarea,$inum,$iname,$ikind,$ieff,$ista,$iskind) = $item;
				if(($iarea == $an)||($iarea == 99)) {
					//破灭之诗使用后不再刷新无月之影的煤气罐
					if($iname == '煤气罐' && $imap == 0 && (function_exists('engine_room') ? engine_room()->vars()->getFlag('nocoal') : !empty($gamevars['nocoal']))) continue;
					for($j = $inum; $j>0; $j--) {
						if(strpos($ikind,'TO')===0){
							$tqry .= "('$iname', '$ikind','$ieff','$ista','$iskind','$imap'),";
						}else{
							$iqry .= "('$iname', '$ikind','$ieff','$ista','$iskind','$imap'),";
						}
					}
				}
			}
		}
		//处理全图随机掉落物品 (imap=99)
		if(isset($maps[99][0]['item'])) {
			//全图随机池落点：全量模式“刷到完整大地图再摘出到本局”——全量模拟池随机，落点不在本局的丢弃该实例
			//（保持每图物品密度与全量一致；全量模式模拟池=全集无丢弃=行为不变；排除norandom_drop已含在模拟池）
			//快速模式改“平摊”：总量保持，落点直接随机本局图池（不放回废图摘出，每图密度上升适应短局）
			if($gamecfg == 2) {
				$sim_pool = array_diff(array_keys($mapinfo['plsinfo']), $noranddrop_pls);
			} else {
				$simFull = function_exists('engine_room') ? engine_room()->vars()->get('sim_full_pls', array()) : ($gamevars['sim_full_pls'] ?? array());
				$sim_pool = !empty($simFull['drop']) ? $simFull['drop'] : array_diff(array_keys($mapinfo['plsinfo']), $noranddrop_pls);
			}
			if(empty($sim_pool)) $sim_pool = array_keys($mapinfo['plsinfo']);
			foreach($maps[99][0]['item'] as $item) {
				list($iarea,$inum,$iname,$ikind,$ieff,$ista,$iskind) = $item;
				if(($iarea == $an)||($iarea == 99)) {
					for($j = $inum; $j>0; $j--) {
						$rmap = $sim_pool[array_rand($sim_pool)];
						if(!isset($mapinfo['plsinfo'][$rmap])) continue;   // 摘出：落废图丢弃该实例
						if(strpos($ikind,'TO')===0){
							$tqry .= "('$iname', '$ikind','$ieff','$ista','$iskind','$rmap'),";
						}else{
							$iqry .= "('$iname', '$ikind','$ieff','$ista','$iskind','$rmap'),";
						}
					}
				}
			}
		}
		if(!empty($iqry)){
			$iqry = "INSERT INTO {$tablepre}mapitem (itm,itmk,itme,itms,itmsk,pls) VALUES ".substr($iqry, 0, -1);
			$db->query($iqry);
		}
		if(!empty($tqry)){
			$tqry = "INSERT INTO {$tablepre}maptrap (itm,itmk,itme,itms,itmsk,pls) VALUES ".substr($tqry, 0, -1);
			$db->query($tqry);
		}
//		for($imap = 0;$imap<$plsnum;$imap++){
//			if(!empty($iqry[$imap])){
//				$iqry[$imap] = "INSERT INTO {$tablepre}{$imap}mapitem (itm,itmk,itme,itms,itmsk) VALUES ".substr($iqry[$imap], 0, -1);
//				$db->query($iqry[$imap]);
//			}	
//		}
//		if($ifqry != $iqry){//判定是否有数据写入
//			$iqry = substr($iqry, 0, -1);//去除尾部多余的逗号
//			$db->query($iqry);
//		}
//		foreach($mapitem as $map => $itemdata) {
//			$mapfile = GAME_ROOT."./gamedata/mapitem/{$map}mapitem.php";
//			writeover($mapfile,$itemdata,'ab');
//		}
		
		unset($itemlist);unset($iqry);
		//unset($mapitem);
		//挤一挤 仓库道具初始化
		include_once GAME_ROOT.'./include/game/depot.func.php';
		if(isset($npc_depot) && count($npc_depot)>0)
		{
			foreach($npc_depot as $nd_num => $nd_arr)
			{
				foreach($nd_arr['itm'] as $nd_itm_arr)
				{
					$ditm = $nd_itm_arr['itm'];$ditmk = $nd_itm_arr['itmk'];$ditmsk = $nd_itm_arr['itmsk'];
					$ditme = $nd_itm_arr['itme'];$ditms = $nd_itm_arr['itms'];
					$dname = $nd_arr['name'];$dtype = $nd_arr['type'];
					$db->query("INSERT INTO {$tablepre}itemdepot (itm, itmk, itme, itms, itmsk ,itmowner, itmpw) VALUES ('$ditm', '$ditmk', '$ditme', '$ditms', '$ditmsk', '$dname', '$dtype')");
				}
			}
		}
	}
	if ($mode & 32) {

		//echo " - 商店初始化 - ";
		$sql = file_get_contents("{$sqldir}shopitem.sql");
		$sql = str_replace("\r", "\n", str_replace(' bra_', ' '.$tablepre, $sql));
		$db->queries($sql);
		//runquery($sql);
		
		$cfgRepo = function_exists('engine_room')
			? engine_room()->getConfigRepo()
			: new \NMForce\PHPDTS\Engine\Config\ConfigRepository((int)$gamecfg);
		$shopCatalog = $cfgRepo->getShopCatalog($gamecfg);
		$qry = '';
		foreach($shopCatalog as $entry){
			if(!empty($entry['kind'])){
				$kind = (int)$entry['kind'];
				$num = (int)$entry['num'];
				$price = (int)$entry['price'];
				$area = (int)$entry['area'];
				$item = $entry['itm'];
				$itmk = $entry['itmk'];
				$itme = $entry['itme'];
				$itms = $entry['itms'];
				$itmsk = $entry['itmsk'];
				$qry .= "('$kind','$num','$price','$area','$item','$itmk','$itme','$itms','$itmsk'),";
			}
		}
		if(!empty($qry)){
			$qry = "INSERT INTO {$tablepre}shopitem (kind,num,price,area,item,itmk,itme,itms,itmsk) VALUES ".substr($qry, 0, -1);
			$db->query($qry);
		}
		
	}
}

function rs_sttime() {
	//echo " - 游戏开始时间初始化 - ";
	global $starttime,$now,$startmode,$starthour,$startmin;

	list($sec,$min,$hour,$day,$month,$year,$wday,$yday,$isdst) = localtime($now);
	$month++;
	$year += 1900;
	
	if($startmode == 1) {
		if($hour >= $starthour){ $nextday = $day+1;}
		else{$nextday = $day;}
		$nexthour = $starthour;
		$starttime = mktime($nexthour,$startmin,0,$month,$nextday,$year);
	} elseif($startmode == 2) {
		$starthour = $starthour> 0 ? $starthour : 1;
		$startmin = $startmin> 0 ? $startmin : 1;
		$nexthour = $hour + $starthour;
		$starttime = mktime($nexthour,$startmin,0,$month,$day,$year);
	} elseif($startmode == 3) {
		$starthour = $starthour> 0 ? $starthour : 1;
		$nextmin = $min + $starthour;
		$nexthour = $hour;
//		if($nextmin % 60 >= 40){//回避速1禁
//			$nextmin+=20;
//		}
		if($nextmin % 60 == 0){
			$nextmin +=1;
		}
		$starttime = mktime($nexthour,$nextmin,0,$month,$day,$year);
	} else {
		$starttime = 0;
	}
	
	return;
}


function add_once_area($atime) {
	//实际上GAMEOVER的判断是在common.inc.php里
	global $db,$gtablepre,$tablepre,$now,$gamestate,$areaesc,$arealist,$areanum,$arealimit,$areaadd,$mapinfo,$weather,$hack,$validnum,$alivenum,$deathnum;
	global $gamevars,$deepzones,$sentinel_typelist,$npc_away_from_deepzones,$noesc_pls;
	
	if (($gamestate > 10)&&($now > $atime)) {
		$plsnum = sizeof($mapinfo['plsinfo']) - 1;
		if(($areanum >= $arealimit*$areaadd)&&($validnum<=0)) {//无人参加GAMEOVER不是因为这里，这里只是保险。
			gameover($atime,'end4');
			return;
		} elseif(($areanum + $areaadd) >= $plsnum) {
			$areaaddlist = array_slice($arealist,$areanum+1);
			$areanum = $plsnum;
			if($weather <= 9) $weather = rand(0,9);
			//addnews($atime,'addarea',$areaaddlist,$weather);
			addnews($atime, 'addarea',$areaaddlist,$weather);
			storyputchat($now,'areaadd');
			systemputchat($atime,'areaadd',$areaaddlist);
			$query = $db->query("SELECT * FROM {$tablepre}players WHERE type=0 AND hp>0");
			while($sub = $db->fetch_array($query)) {
				$pid = $sub['pid'];
				$hp = 0;
				$state = 11;
				$deathpls = $sub['pls'];
				$bid = 0;
				$endtime = $atime;
				$db->query("UPDATE {$tablepre}players SET hp='$hp', bid='$bid', state='$state', endtime='$endtime' WHERE pid=$pid");
				addnews($endtime,"death$state",$sub['name'],$sub['type'],$deathpls);
			}
			$db->free_result($query);
			$alivenum = 0;
			$dquery = $db->query("SELECT pid FROM {$tablepre}players WHERE hp<=0");
			$deathnum = $db->num_rows($dquery);
			$db->free_result($dquery);
			gameover($atime,'end1');
			return;
		} else {
			if($weather <= 9) $weather = rand(0,9);
			if($hack > 0){$hack--;}
			# 解锁子面板功能后，每次增加禁区时，释放一条被占用的信道
			if(isset($gamevars['apis']) && isset($gamevars['api']) && $gamevars['api'] < $gamevars['apis']) $gamevars['api']++;
			$areaaddlist = array_slice($arealist,$areanum+1,$areaadd);
			$areanum += $areaadd;
			movehtm();
			addnews($atime, 'addarea',$areaaddlist,$weather);
			storyputchat($now,'areaadd');
			systemputchat($atime,'areaadd',$areaaddlist);
			$str_arealist = implode(',',array_slice($arealist,0,$areanum+1));
			$query = $db->query("SELECT * FROM {$tablepre}players WHERE pls IN ($str_arealist) AND hp>0");
			while($sub = $db->fetch_array($query)) {
				$pid = $sub['pid'];
				if(!$sub['type']) {
					if(($gamestate >= 40)||(!$areaesc&&($sub['tactic']!=4))) {
					$hp = 0;
					$state = 11;
					$deathpls = $sub['pls'];
					$bid = 0;
					$endtime = $atime;
					$db->query("UPDATE {$tablepre}players SET hp='$hp', bid='$bid', state='$state', endtime='$endtime' WHERE pid=$pid");
					addnews($endtime,"death$state",$sub['name'],$sub['type'],$deathpls);
					$deathnum++;
					} else {
					//玩家躲禁区传送排除noesc_tp地图（原：写死排34，防被动传送绕过英灵殿gate）
					do{$pls = $arealist[rand($areanum+1,$plsnum)];}while (in_array($pls,$noesc_pls));
					$db->query("UPDATE {$tablepre}players SET pls='$pls' WHERE pid=$pid ");
					}
				//躲避禁区判定
				//} elseif($sub['type'] != 1 && $sub['type'] != 7 && $sub['type'] != 9 && $sub['type'] != 13 && $sub['type'] != 20 && $sub['type'] != 21 && $sub['type'] != 88 && $sub['type'] != 22 && $sub['type'] != 92) {
				}elseif(!in_array($sub['type'],$sentinel_typelist)){
					if(($npc_away_from_deepzones)&&($areanum < $plsnum))
					{	//开启了NPC不会因躲避禁区移动到危险地图的功能
						$safe_pls_num = rand($areanum+1,$plsnum);
						if(empty($safe_pls_num) == false)
						{
						    do{
							$pls = $arealist[rand($areanum+1,$plsnum)];
						    }while (in_array($pls,$deepzones));
						}
						else
						{
						    return;
						}
					}
					else 
					{
					    do{
							$pls = $arealist[rand($areanum+1,$plsnum)];
						}while (in_array($pls,$noesc_pls));
					}
					$db->query("UPDATE {$tablepre}players SET pls='$pls' WHERE pid=$pid");
				}
			}
			$alivenum = $db->result($db->query("SELECT COUNT(*) FROM {$tablepre}players WHERE hp>0 AND type=0"), 0);
			if(($alivenum == 1)&&($gamestate >= 30)) { 
				gameover($atime);
				return;
			} elseif(($alivenum <= 0)&&($gamestate >= 30)) {
				gameover($atime,'end1');
				return $atime;
			} else {
				rs_game(16+32);
				//$areatime += $areahour*3600;
				//addarea($areatime);
				return;
			}
		}
	} else {
		return;
	}
}

function areawarn(){
	global $now,$arealist,$areanum,$areaadd,$areawarn;
	$areaaddlist = array_slice($arealist,$areanum+1,$areaadd);
	$areawarn = 1;
	storyputchat($now,'areawarn');
	systemputchat($now,'areawarn',$areaaddlist);
	return;
}

function duel($time = 0,$keyitm = ''){
	global $now,$gamestate,$name,$nick;
	if($gamestate < 30){
		return 30;
	} elseif($gamestate >= 50) {
		return 51;
	}	else{
		$time = $time == 0 ? $now : $time;
		$gamestate = 50;
		save_gameinfo();
		
		addnews($time,'duelkey',$name,$keyitm,$nick);
		addnews($time,'duel');
		systemputchat($time,'duel');
		return 50;
	}
	
}
//------游戏结束------
//模式：0保留：程序故障；1：全部死亡；2：最后幸存；3：禁区解除；4：无人参加；5：核爆全灭；6：GM中止
function gameover($time = 0, $mode = '', $winname = '') {
	global $gamestate,$winmode,$alivenum,$winner,$now,$gamenum,$db,$gtablepre,$tablepre,$gamenum,$starttime,$validnum,$hdamage,$hplayer;
	global $groomid;
    //遍历 public/records/$gamenum/ 下的所有 txt 文件
    $filelist = glob(GAME_ROOT . "./public/records/$gamenum/**/*.txt");
    //然后gzip压缩
    foreach($filelist as $file){
        $input = fopen($file, 'rb');
        $output = gzopen($file . '.gz', 'wb');
        while (!feof($input)) {
            gzwrite($output, fread($input, 1024));
        }
        fclose($input);
        //删除原文件
        unlink($file);
    }
	if($gamestate < 10){return;}
	if((!$mode)||(($mode==2)&&(!$winname))) {//在没提供游戏结束模式的情况下，自行判断模式
		if($validnum <= 0) {//无激活者情况下，全部死亡
			$alivenum = 0;
			$winmode = 4;
			$winner = '';
			
		} else {//判断谁是最后幸存者
			$result = $db->query("SELECT * FROM {$tablepre}players WHERE hp>0 AND type=0");
			$alivenum = $db->num_rows($result);
			if(!$alivenum) {//全部死亡
				$winmode = 1;
				$winner = '';
			} elseif($alivenum == 1) {//最后幸存
				$winmode = 2;
				$wdata = $db->fetch_array($result);
				$winner = $wdata['name'];
				$db->query("UPDATE {$tablepre}players SET state='5' where pid='{$wdata['pid']}'");
			} else {//不满足游戏结束条件，返回
				save_gameinfo();
				return;
			}
		}
	} else {//提供了游戏结束模式的情况下
		$winmode = substr($mode,3,1);
		$winner = $winname;
	}
	$time = $time ? $time : $now;
	$result = $db->query("SELECT gid FROM {$gtablepre}winners ORDER BY gid DESC LIMIT 1");//判断当前游戏局数是否正确，以优胜列表为准
	if($db->num_rows($result)&&($gamenum <= $db->result($result, 0))) {
		$gamenum = $db->result($result, 0) + 1;
	}
	if($winmode == 4){//无人参加；不需要记录任何资料
		$getime = $time;
		$db->query("INSERT INTO {$gtablepre}winners (gid,wmode,vnum,getime) VALUES ('$gamenum','$winmode','$validnum','$getime')");
	}	elseif(($winmode == 0)||($winmode == 1)||($winmode == 6)){//程序故障、全部死亡、GM中止，不需要记录优胜者资料
		$gstime = $starttime;
		$getime = $time;
		$gtime = $time - $starttime;
		$result = $db->query("SELECT name,killnum FROM {$tablepre}players WHERE type=0 order by killnum desc, lvl desc limit 1");
		$hk = $db->fetch_array($result);
		$hkill = $hk['killnum'];
		$hkp = $hk['name'];
		$db->query("INSERT INTO {$gtablepre}winners (gid,wmode,vnum,gtime,gstime,getime,hdmg,hdp,hkill,hkp) VALUES ('$gamenum','$winmode','$validnum','$gtime','$gstime','$getime','$hdamage','$hplayer','$hkill','$hkp')");
	} else {//最后幸存、锁定解除、核爆全灭，需要记录优胜者资料
		$result = $db->query("SELECT * FROM {$tablepre}players WHERE name='$winner' AND type=0");
		$pdata = $db->fetch_array($result);
		//锁定解除、幻境解离结局，检查是否为队伍获胜……
		if(($winmode == 3 || $winmode == 7) && !empty($pdata['teamID']))
		{
			$team = $pdata['teamID']; $team_mates = Array($pdata['name']); $team_ips = Array($pdata['ip']);
			$tresult = $db->query("SELECT name,ip FROM {$tablepre}players WHERE teamID='$team' AND type=0");
			if($db->num_rows($tresult) > 1)
			{
				while($tpdata = $db->fetch_array($tresult)) 
				{
					if(!in_array($tpdata['name'],$team_mates) && !in_array($tpdata['ip'],$team_ips))
					{
						$team_mates[] = $tpdata['name'];
						$team_ips[] = $tpdata['ip'];
						//队伍获胜时 同队玩家也可以获得对应结局成就
						include_once GAME_ROOT.'./include/game/achievement.func.php';
						check_end_achievement_rev($tpdata['name'],$winmode);
					}
				}
			}
		}
		$result2 = $db->query("SELECT motto FROM {$gtablepre}users WHERE username='$winner'");
		$pdata['motto'] = $db->result($result2, 0);
		$result3 = $db->query("SELECT name,killnum FROM {$tablepre}players WHERE type=0 order by killnum desc, lvl desc limit 1");
		$hk = $db->fetch_array($result3);
		$pdata['hkill'] = $hk['killnum'];
		$pdata['hkp'] = $hk['name'];
		$pdata['wmode'] = $winmode;
		$pdata['vnum'] = $validnum;
		$pdata['gtime'] = $time - $starttime;
		$pdata['gstime'] = $starttime;
		$pdata['getime'] = $time;
		$pdata['hdmg'] = $hdamage;
		$pdata['hdp'] = $hplayer;
		$pdata['teamMate'] = !empty($team_mates) && count($team_mates)>1 ? implode("+",$team_mates) : '';
		//$pdata['teamIcon'] = !empty($team_mates) ? 1 : 0;
		$db->query("INSERT INTO {$gtablepre}winners (gid,nick,name,pass,type,endtime,gd,sNo,icon,club,hp,mhp,sp,msp,ss,mss,att,def,pls,lvl,`exp`,money,bid,inf,rage,pose,tactic,killnum,killnum2,state,wp,wk,wg,wc,wd,wf,teamID,teamPass,teamMate,teamIcon,wep,wepk,wepe,weps,arb,arbk,arbe,arbs,arh,arhk,arhe,arhs,ara,arak,arae,aras,arf,arfk,arfe,arfs,art,artk,arte,arts,itm0,itmk0,itme0,itms0,itm1,itmk1,itme1,itms1,itm2,itmk2,itme2,itms2,itm3,itmk3,itme3,itms3,itm4,itmk4,itme4,itms4,itm5,itmk5,itme5,itms5,itm6,itmk6,itme6,itms6,motto,wmode,vnum,gtime,gstime,getime,hdmg,hdp,hkill,hkp,wepsk,arbsk,arhsk,arask,arfsk,artsk,itmsk0,itmsk1,itmsk2,itmsk3,itmsk4,itmsk5,itmsk6) VALUES ('".$gamenum."','".$pdata['nick']."','".$pdata['name']."','".$pdata['pass']."','".$pdata['type']."','".$pdata['endtime']."','".$pdata['gd']."','".$pdata['sNo']."','".$pdata['icon']."','".$pdata['club']."','".$pdata['hp']."','".$pdata['mhp']."','".$pdata['sp']."','".$pdata['msp']."','".$pdata['ss']."','".$pdata['mss']."','".$pdata['att']."','".$pdata['def']."','".$pdata['pls']."','".$pdata['lvl']."','".$pdata['exp']."','".$pdata['money']."','".$pdata['bid']."','".$pdata['inf']."','".$pdata['rage']."','".$pdata['pose']."','".$pdata['tactic']."','".$pdata['killnum']."','".$pdata['killnum2']."','".$pdata['state']."','".$pdata['wp']."','".$pdata['wk']."','".$pdata['wg']."','".$pdata['wc']."','".$pdata['wd']."','".$pdata['wf']."','".$pdata['teamID']."','".$pdata['teamPass']."','".$pdata['teamMate']."','".$pdata['teamIcon']."','".$pdata['wep']."','".$pdata['wepk']."','".$pdata['wepe']."','".$pdata['weps']."','".$pdata['arb']."','".$pdata['arbk']."','".$pdata['arbe']."','".$pdata['arbs']."','".$pdata['arh']."','".$pdata['arhk']."','".$pdata['arhe']."','".$pdata['arhs']."','".$pdata['ara']."','".$pdata['arak']."','".$pdata['arae']."','".$pdata['aras']."','".$pdata['arf']."','".$pdata['arfk']."','".$pdata['arfe']."','".$pdata['arfs']."','".$pdata['art']."','".$pdata['artk']."','".$pdata['arte']."','".$pdata['arts']."','".$pdata['itm0']."','".$pdata['itmk0']."','".$pdata['itme0']."','".$pdata['itms0']."','".$pdata['itm1']."','".$pdata['itmk1']."','".$pdata['itme1']."','".$pdata['itms1']."','".$pdata['itm2']."','".$pdata['itmk2']."','".$pdata['itme2']."','".$pdata['itms2']."','".$pdata['itm3']."','".$pdata['itmk3']."','".$pdata['itme3']."','".$pdata['itms3']."','".$pdata['itm4']."','".$pdata['itmk4']."','".$pdata['itme4']."','".$pdata['itms4']."','".$pdata['itm5']."','".$pdata['itmk5']."','".$pdata['itme5']."','".$pdata['itms5']."','".$pdata['itm6']."','".$pdata['itmk6']."','".$pdata['itme6']."','".$pdata['itms6']."','".$pdata['motto']."','".$pdata['wmode']."','".$pdata['vnum']."','".$pdata['gtime']."','".$pdata['gstime']."','".$pdata['getime']."','".$pdata['hdmg']."','".$pdata['hdp']."','".$pdata['hkill']."','".$pdata['hkp']."','".$pdata['wepsk']."','".$pdata['arbsk']."','".$pdata['arhsk']."','".$pdata['arask']."','".$pdata['arfsk']."','".$pdata['artsk']."','".$pdata['itmsk0']."','".$pdata['itmsk1']."','".$pdata['itmsk2']."','".$pdata['itmsk3']."','".$pdata['itmsk4']."','".$pdata['itmsk5']."','".$pdata['itmsk6']."')");
	}
	
	//存在获胜者数据时 检查获胜者结局成就
	if(!empty($pdata))
	{
		include_once GAME_ROOT.'./include/game/achievement.func.php';
		check_end_achievement_rev($winner,$winmode,$pdata);
	}
	
	rs_sttime();//重置游戏开始时间和当前游戏状态
	$gamestate = 0;
	save_gameinfo();//先保存一次免得后面的处理过程太长，尽可能避免脏数据
	//echo '**游戏结束**';
	//$gamestate = 0;
	//addnews($time, "end$winmode" , $winner);
	addnews($time, "end$winmode",$winner);
	//addnews($time, 'gameover',$gamenum);
	if($groomid)
	{
		addnews($time, 'roomgameover' ,$gamenum, $groomid);
	}
	else 
	{
		addnews($time, 'gameover' ,$gamenum);
	}	
	systemputchat($time,'gameover');
	include_once './include/news.func.php';
	$newsinfo = nparse_news(0,65535);
	writeover(GAME_ROOT."./gamedata/bak/{$gamenum}_newsinfo.html",$newsinfo,'wb+');
	//writeover(GAME_ROOT."./gamedata/bak/{$gamenum}_newsinfo.php",readover(GAME_ROOT.'./gamedata/newsinfo.php'),'wb+');
	//rs_sttime();
	//save_gameinfo();
	set_credits();
	save_gameinfo();//set_credits()里也有修改$gamevars的需求，再存一次，反正就一条记录读写不可能高并发
	return;
}

function movehtm($atime = 0) {
	global $mapinfo,$arealist,$areanum,$hack,$pls,$xyinfo,$areahour,$areaadd;

	/*$movehtm = GAME_ROOT.TPLDIR.'/move.htm';
	$movedata = '<option value="main">■ 移动 ■<br />';

	foreach($mapinfo['plsinfo'] as $key => $value) {
		if(array_search($key,$arealist) > $areanum || $hack){
		$movedata .= "<option value=\"$key\"><!--{if \$pls == $key}--><--现在位置--><!--{else}-->$value($xyinfo[$key])<!--{/if}--><br />";
		}
	} 
	writeover($movehtm,$movedata);*/
	
	/*$areahtm = GAME_ROOT.TPLDIR.'/areainfo.htm';
	$areadata = '<span class="evergreen"><b>现在的禁区是：</b></span>';
	for($i=0;$i<=$areanum;$i++){
		$areadata .= '&nbsp;'.$mapinfo['plsinfo'][$arealist[$i]];
	}
	$areadata .= '<br><span class="evergreen"><b>下回的禁区是：</b></span>';*/
	
	$areadata = '';
	if(!$atime){
		global $areatime;
		$atime = $areatime;
	}
	if($areanum < count($mapinfo['plsinfo'])) {
		$at= getdate($atime);
		$nexthour = $at['hours'];$nextmin = $at['minutes'];
		while($nextmin >= 60){
			$nexthour +=1;$nextmin -= 60;
		}
		if($nexthour >= 24){$nexthour-=24;}
		$areadata .= "<b>{$nexthour}时{$nextmin}分：</b> ";
		for($i=1;$i<=$areaadd;$i++) {
			$areadata .= '&nbsp;'.$mapinfo['plsinfo'][$arealist[$areanum+$i]].'&nbsp;';
		}
	}
	if($areanum+$areaadd < count($mapinfo['plsinfo'])) {
		$at2= getdate($atime + $areahour*60);
		$nexthour2 = $at2['hours'];$nextmin2 = $at2['minutes'];
		while($nextmin2 >= 60){
			$nexthour2 +=1;$nextmin2 -= 60;
		}
		if($nexthour2 >= 24){$nexthour2-=24;}
		$areadata .= "；<b>{$nexthour2}时{$nextmin2}分：</b> ";
		for($i=1;$i<=$areaadd;$i++) {
			$areadata .= '&nbsp;'.$mapinfo['plsinfo'][$arealist[$areanum+$areaadd+$i]].'&nbsp;';
		}
	}
	if($areanum+$areaadd*2 < count($mapinfo['plsinfo'])) {
		$at3= getdate($atime + $areahour*120);
		$nexthour3 = $at3['hours'];$nextmin3 = $at3['minutes'];
		while($nextmin3 >= 60){
			$nexthour3 +=1;$nextmin3 -= 60;
		}
		if($nexthour3 >= 24){$nexthour3-=24;}
		$areadata .= "；<b>{$nexthour3}时{$nextmin3}分：</b> ";
		for($i=1;$i<=$areaadd;$i++) {
			$areadata .= '&nbsp;'.$mapinfo['plsinfo'][$arealist[$areanum+$areaadd*2+$i]].'&nbsp;';
		}
	}
	return $areadata;
	//writeover($areahtm,$areadata);
	//return;
}

function addnpc($type,$sub,$num,$time = 0,$anpcdata = NULL,$pls_override = NULL) {
	// C4: 委托给新系统 addnpc_compat() -> spawn_npc()
	include_once GAME_ROOT."./include/game/npcdict.func.php";
	return addnpc_compat($type, $sub, $num, $time, $anpcdata, $pls_override);
}

function evonpc($type,$name){
	// C4: 委托给新系统 evolve_npc()
	include_once GAME_ROOT."./include/game/npcdict.func.php";
	return evolve_npc($type, $name);
}

function antiAFK($timelimit = 0){
	global $now,$db,$gtablepre,$tablepre,$antiAFKertime,$alivenum,$deathnum;
	if(empty($timelimit)){
		$timelimit = $antiAFKertime;
	}
	$timelimit *= 60;
	$deadline=$now-$timelimit;
	$result = $db->query("SELECT * FROM {$tablepre}players WHERE type=0 AND endtime < '$deadline' AND hp>'0' AND state<'10'");
	while($al = $db->fetch_array($result)) {
		$afkerlist[$al['pid']]=Array('name' => $al['name'] ,'pls' => $al['pls']);
	}

	if(empty($afkerlist)){return;}
	foreach($afkerlist as $kid => $kcontent){
		$db->query("UPDATE {$tablepre}players SET hp='0',state='32',bid='0' WHERE pid='$kid' AND type='0' AND hp>'0' AND state<'10'");
		if($db->affected_rows()){
			addnews($now,'death32',$kcontent['name'],'',$kcontent['pls']);
			$alivenum--;
			$deathnum++;			


		}
	}
	save_gameinfo();
	return;
}

function set_credits(){
	global $db,$gtablepre,$tablepre,$winmode,$gamenum,$winner,$pdata,$gamblingon;
	$clist = $creditlist = $updatelist = Array();
	$result = $db->query("SELECT * FROM {$gtablepre}users RIGHT JOIN {$tablepre}players ON {$tablepre}players.name={$gtablepre}users.username WHERE {$tablepre}players.type='0'");
	while($data = $db->fetch_array($result)){
		$clist[$data['name']] = $data;
	}
	foreach($clist as $key => $val){
		$credits = get_credit_up($val,$winner,$winmode) + $val['credits'];
		$credits2 = $val['credits2'] + 10;
		$validgames = $val['validgames'] + 1;
		$wingames = $key == $winner ? $val['wingames'] + 1 : $val['wingames'];
		$updatelist[$key] = Array(
			'username' => $key,
			'credits' => $credits,
			'credits2' => $credits2,
			'wingames' => $wingames,
			'validgames' => $validgames,
		);
	}
	$db->multi_update("{$gtablepre}users", $updatelist,'username');
	if($gamblingon){//赌注系统开启
		$updatelist2 = get_gambling_result($clist,$winner,$winmode);
		if($updatelist2){//必须分两次，因为涉及字段不同
			$db->multi_update("{$gtablepre}users", $updatelist2,'username');
		}
	}
	//var_dump($updatelist);
	
	
	//$db->multi_update("{$gtablepre}users", $updatelist2, 'username');
	//$db->multi_update("{$gtablepre}users", $updatelist2, 'username');
//	$result = $db->query("SELECT * FROM {$tablepre}players WHERE type='0'");
//	$list = $creditlist = $updatelist = Array();
//	while($data = $db->fetch_array($result)){
//		$list[$data['name']]['players'] = $data;
//	}	
//	$result = $db->query("SELECT * FROM {$gtablepre}users WHERE lastgame='$gamenum'");
//	while($data = $db->fetch_array($result)){
//		$list[$data['username']]['users'] = $data;
//	}
//	foreach($list as $key => $val){
//		if(isset($val['players']) && isset($val['users'])){
//			$credits = get_credit_up($val['players'],$winner,$winmode) + $val['users']['credits'];
//			$validgames = $val['users']['validgames'] + 1;
//			$wingames = $key == $winner ? $val['users']['wingames'] + 1 : $val['users']['wingames'];
//			$updatelist[] = Array('username' => $key, 'credits' => $credits, 'wingames' => $wingames, 'validgames' => $validgames);
//			if(!empty($obtain)){
//				$udghkey[] = $key;
//				if($pdata['name'] == $key){
//					$pdata['gainhonour'] = $obtain;
//				}else{
//					$udghlist[] = Array('name' => $key, 'gainhonour' => $obtain);
//				}
//			}			
//		}
//	}
//	$db->multi_update("{$gtablepre}users", $updatelist, 'username');
//	if(!empty($udghkey)){
//		$udghkey = implode(',',$udghkey);
//		$db->multi_update("{$tablepre}players", $upghlist, 'name', "name IN ($udghkey)");
//	}
	//更新成就
	//$result = $db->query("SELECT * FROM {$tablepre}players WHERE {$tablepre}players.type='0'");
	//while($data = $db->fetch_array($result)) 
	//{
	//	$dlist[$data['name']] = $data['achievement'];
	//}
	//include_once GAME_ROOT.'./include/game/achievement.func.php';
	//foreach($dlist as $key => $val)
	//{
		//$v=$val; 
		//normalize_achievement($v,$c1,$c2);
		//$res = $db->query("SELECT * FROM {$gtablepre}users WHERE username='".$key."'" );
		//$data=$db->fetch_array($res);
		//$c1+=$data['credits']; $c2+=$data['credits2'];
		//$db->query("UPDATE {$gtablepre}users SET achievement='$v' WHERE username='".$key."'" );
		//$db->query("UPDATE {$gtablepre}users SET credits='$c1' WHERE username='".$key."'" );
		//$db->query("UPDATE {$gtablepre}users SET credits2='$c2' WHERE username='".$key."'" );
	//}
	return;
}

function get_credit_up($data,$winner = '',$winmode = 0){
	if($data['name'] == $winner){//获胜
		if($winmode == 2){$up = 200;}//最后幸存+200
		elseif($winmode == 3){$up = 500;}//解禁+500
		elseif($winmode == 5){$up = 100;}//核爆+100
		elseif($winmode == 7){$up = 10000;}//幻境解离+10000
		else{$up = 50;}//其他胜利方式+50（暂时没有这种胜利方式）
	}
	elseif($data['hp']>0){$up = 25;}//存活但不是获胜者+25
	else{$up = 10;}//死亡+5
	if($data['killnum']){
		$up += $data['killnum'] * 2;//杀一玩家/NPC加2
	}
	if($data['lvl']){
		$up += round($data['lvl'] /2);//等级每2级加1
	}
//	$skill = $data['wp'] + $data['wk'] + $data['wg'] + $data['wc'] + $data['wd'] + $data['wf'];
//	$maxskill = ;
	$skill = array ($data['wp'] , $data['wk'] , $data['wg'] , $data['wc'] , $data['wd'] , $data['wf']);
	rsort ( $skill );
	$maxskill = $skill[0];
	$up += round($maxskill / 25);//熟练度最高的系每25点熟练加1
	$up += round($data['money']/500);//每500点金钱加1
//	foreach(Array('wp','wk','wg','wc','wd','wf') as $val){
//		$skill = $data[$val];
//		$up += round($skill / 100);//每100点熟练加1
//	}
	return $up;
}

//判定赌局结果的烂代码
function get_gambling_result($clist, $winner='',$winmode=''){
	global $db,$tablepre,$gtablepre,$hdamage,$validnum,$now,$areanum,$areaadd,$gamevars;
	$gblog = '';
	//$gbfile = GAME_ROOT.TPLDIR.'/lastgb.htm';
	if(!in_array($winmode,Array(2,3,5,7))){//无人获胜，全部赌注被冴冴吃掉
		$gblog .= '无人获胜，全部切糕被冴冴吃掉！';
		$updatelist = false;
	}else{
		$result = $db->query("SELECT * FROM {$tablepre}gambling WHERE 1");
		if(!$db->num_rows($result)){
			$gblog .= '无人下注！';
			$updatelist = false;
		}else{
			$bwlist = $updatelist = Array();
			$bpool = $bwsum = $bwsum2 = 0;
			while($bdata = $db->fetch_array($result)){
				if($bdata['bname'] == $winner){
					$bwlist[$bdata['uname']] = $bdata;//此处只记录赌赢者的资料
					$bwsum += $bdata['wager'];//赌赢者本金数目
					$bwsum2 += $bdata['wager'] * $bdata['odds'];//赌赢者总系数
				}				
				$bpool += $bdata['wager'];//奖池记录所有玩家的赌注总额
			}
			
			//(所有入场玩家战斗力总和÷1000）×（每名玩家APM达到则1.0—1.1之间的随机数）×（连斗时间从10—0.1递减）=每局基础奖金——飞雪大魔王

			$creditsum = $apmnum = 0;
			foreach($clist as $cdata){
				$creditsum += $cdata['credits'];
				$apm = $cdata['deathtime'] > $cdata['validtime'] ? $cdata['cmdnum'] / ($cdata['deathtime'] - $cdata['validtime']) : $cdata['cmdnum'] / ($now - $cdata['validtime']);
				if($apm >= 1){$apmnum ++;}
			}
			
			$avrcredit = $creditsum / ($validnum > 0 ? $validnum : 1);//平均战斗力
			if($avrcredit > 10000){$creditodds = 1.25;}//平均战斗力超过10000则系数为1.25，否则系数减少，平均战斗力为4000时为1.1；
			else{$creditodds = round((1 + $avrcredit / 40000)*1000)/1000;}
			$apmodds = round(pow(1.02,$apmnum)*1000)/1000;//每有一名玩家达到60APM则乘以1.02
			$timeodds = 1.2 - $areanum/$areaadd * 0.1;//游戏结束时为0禁则系数为1.2，否则每禁系数减少0.1，不会低于0.8
			if($timeodds < 0.8){$timeodds = 0.8;}
			
			
			
//			$result3 = $db->query("SELECT cmdnum FROM {$tablepre}players WHERE type=0 ORDER BY cmdnum DESC LIMIT 10");
//			while($cdata = $db->fetch_array($result3)){
//				$cmdsum += $cdata['cmdnum'];
//			}
//			if($cmdsum <= 10000){$cmdodds = 1;}
//			elseif($cmdsum >= 30000){$cmdodds = 1.25;}
//			else{$cmdodds = 1+($cmdsum-10000)*0.0000125;}
			
			//$dmgprizeodds = 100 + round(pow($hdamage,0.5)) * 2;
			$obpool = $bpool;
			$bpool = round($bpool * $creditodds * $apmodds * $timeodds);
			$gblog = '奖池：'.$obpool.' * '.$creditodds.' * '.$apmodds.' * '.$timeodds.' = '.$bpool.'<br>';
			if($bwlist){
				$bnlist = array_keys($bwlist);
				$bnstr = "('".implode("','",$bnlist)."')";
				$result2 = $db->query("SELECT uid,username,credits2 FROM {$gtablepre}users WHERE username IN $bnstr");
				while($udata = $db->fetch_array($result2)){
					$bwlist[$udata['username']]['credits2'] = $udata['credits2'];
				}
				if($bwsum >= $bpool){//奖池与本金相等，则大家拿回本金
					$gblog .= '奖池少于本金，系统资助判断正确者取回本金。';
					foreach($bwlist as $key => $val){
						$bwlist[$val['uname']]['crup'] = 0;
						$bwlist[$val['uname']]['crrst'] = $val['wager'];
						$credits2 = $val['credits2'] + $val['wager'];
						$updatelist[$key] = Array('username' => $key, 'credits2' => $credits2);
					}
				}else{//奖池大于本金，则大家拿回本金基础上，获胜者分得10%，其他人分掉额外的90%；
					$ext = $bpool - $bwsum;
					foreach($bwlist as $key => $val){
						$crup = ceil($ext * 0.9 * $val['wager'] * $val['odds'] / $bwsum2);
						$bwlist[$val['uname']]['crup'] = $crup;
						$bwlist[$val['uname']]['crrst'] = $val['wager'] + $crup;
						$credits2 = $val['credits2'] + $val['wager'] + $crup;
						$updatelist[$key] = Array('username' => $key, 'credits2' => $credits2);
					}
					$wcrup = ceil($ext * 0.1);
					$bwlist[] = Array('uname' => '获胜者', 'wager' => '', 'bname' => '', 'odds' => '', 'crup' => $wcrup, 'crrst' => $wcrup);
					if(is_array($updatelist) && isset($updatelist[$winner]['credits2'])){
						$updatelist[$winner]['credits2'] += $wcrup;
					}else{
						$result3 = $db->query("SELECT uid,username,credits2 FROM {$gtablepre}users WHERE username='$winner'");
						$wdata = $db->fetch_array($result3);
						$updatelist[$winner] = Array('username' => $winner, 'credits2' => $wdata['credits2'] + $wcrup);
					}
				}
//				foreach($bwlist as $key => $val){//不保证本金，只瓜分奖池90%的奖励
//					$crup = $val['wager'] + round($bpool * 0.9 * $val['wager'] * $val['odds'] / $bwsum2);
//					$bwlist[$val['uname']]['crup'] = $crup;
//					$credits2 = $val['credits2'] + $crup;
//					$updatelist[$key] = Array('username' => $key, 'credits2' => $credits2);				
//				}
				
			}else{
				$gblog .= '无判断正确者，奖池的20%归获胜者。';
				$wcrup = ceil($bpool * 0.2);
				$bwlist[] = Array('uname' => '获胜者', 'wager' => '', 'bname' => '', 'odds' => '', 'crup' => $wcrup, 'crrst' => $wcrup);
				if(is_array($updatelist) && isset($updatelist[$winner]['credits2'])){
					$updatelist[$winner]['credits2'] += $wcrup;
				}else{
					$result3 = $db->query("SELECT uid,username,credits2 FROM {$gtablepre}users WHERE username='$winner'");
					$wdata = $db->fetch_array($result3);
					$updatelist[$winner] = Array('username' => $winner, 'credits2' => $wdata['credits2'] + $wcrup);
				}
			}
		}
	}
	//上一轮赌局结果存入gamevars
	$gamevars['gblog'] = $gblog;
	$gamevars['bwlist'] = $bwlist;
//	ob_start();
//	include template('gbresult');
//	$gbresult = ob_get_contents();
//	ob_end_clean();
//	writeover($gbfile,$gbresult);
	return $updatelist;
}
function advance_gamestate() {
global $db,$gtablepre,$tablepre,$groomid,$now,$gamestate,$starttime,$startmin,$gamenum,$gamevars,$rsgame_bots;
global $areatime,$areahour,$areawarntime,$areawarn,$areanum,$arealimit,$areaadd,$validnum,$validlimit;
global $alivenum,$deathnum,$afktime,$antiAFKertime,$combolimit,$combonum,$deathlimit,$deathdeno,$deathnume;
global $hdamage,$hplayer,$noisemode,$weather,$hack,$optime,$mapinfo;
$ginfochange = false;

//判定游戏准备
if(!$gamestate)
{
if(($starttime)&&($now > $starttime - $startmin*60)) {
$gamenum++;
$gamestate = 10;
$hdamage = 0;
$hplayer = '';
$noisemode = '';
rs_game(1+2+4+8+16+32);
$ginfochange = true;
}
}
//判定游戏开始
if($gamestate == 10)
{
if($now >= $starttime) {
$gamestate = 20;

# 小房间开始游戏
if(!empty($groomid))
{
addnews($starttime,'newroomgame',$gamenum,$groomid);
}
# 大房间开始游戏
else
{
addnews($starttime,'newgame',$gamenum);
# 是否部署BOT -> 数量;  只有大房间会部署bot
$gamevars['botplayer'] = $rsgame_bots;
}

systemputchat($starttime,'newgame');
$ginfochange = true;
}
}
//判定增加禁区
if (($gamestate > 10)&&($now > $areatime)) {
while($now>$areatime){
$o_areatime = $areatime;
$areatime += $areahour*60;
add_once_area($o_areatime);
$areawarn = 0;
$ginfochange = true;
}
//判定警告增加禁区
}elseif(($gamestate > 10)&&($now > $areatime - $areawarntime)&&(!$areawarn)){
areawarn();
$ginfochange = true;
}

if($gamestate == 20) {
$arealimit = $arealimit > 0 ? $arealimit : 1;
if(($validnum <= 0)&&($areanum >= $arealimit*$areaadd)) {//判定无人参加并结束游戏
gameover($areatime-3599,'end4');
} elseif(($areanum >= $arealimit*$areaadd) || ($validnum >= $validlimit)) {//判定游戏停止激活
$gamestate = 30;
$ginfochange = true;
}
}

if($gamestate < 40 && $gamestate > 20 && $alivenum <= $combolimit) {//判定进入连斗条件1：停止激活时玩家数少于特定值
$gamestate = 40;
addnews($now,'combo');
systemputchat($now,'combo');
$ginfochange = true;
}elseif($gamestate < 40 && $gamestate >= 20 && $combonum && $deathnum >= $combonum){//判定进入连斗条件2：死亡人数超过特定公式计算出的值
$real_combonum = $deathlimit + ceil($validnum/$deathdeno) * $deathnume;
if($deathnum >= $real_combonum){
$gamestate = 40;
addnews($now,'combo');
systemputchat($now,'combo');
}else{
$combonum = $real_combonum;
addnews($now,'comboupdate',$combonum,$deathnum);
systemputchat($now,'comboupdate',$combonum);
}
$ginfochange = true;
}

if (($gamestate >= 40)&&($now > $afktime + $antiAFKertime * 60)) {//判定自动反挂机
antiAFK();
$afktime = $now;
$ginfochange = true;
}

if($gamestate >= 40) {
$result = $db->query("SELECT pid FROM {$tablepre}players WHERE hp>0 AND type=0");
$alivenum = $db->num_rows($result);
save_gameinfo();
if($alivenum <= 1) {
gameover();
}
}

if($ginfochange){
save_gameinfo();
}
}
?>
