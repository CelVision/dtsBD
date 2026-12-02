<?php

define('CURSCRIPT', 'game');
require './include/common.inc.php';
require GAME_ROOT.'./include/game.func.php';


if(!$cuser||!$cpass) { gexit($_ERROR['no_login'],__file__,__line__); } 
if(isset($mode) && $mode == 'quit') {

	gsetcookie('user','');
	gsetcookie('pass','');
	header("Location: index.php");
	exit();

}
//$result = $db->query("SELECT * FROM {$tablepre}players WHERE name = '$cuser' AND type = 0");
$pdata = fetch_playerdata_by_name($cuser);
if(!$pdata) { header("Location: valid.php".'?'.$_SERVER['QUERY_STRING']);exit(); }

//$pdata = $db->fetch_array($result);
if($pdata['pass'] != $cpass) {
	$tr = $db->query("SELECT `password` FROM {$gtablepre}users WHERE username='$cuser'");
	$tp = $db->fetch_array($tr);
	$password = $tp['password'];
	if($password == $cpass) {
		$db->query("UPDATE {$tablepre}players SET pass='$password' WHERE name='$cuser'");
	} else {
		gexit($_ERROR['wrong_pw'],__file__,__line__);
	}
}

if($gamestate == 0) {
	header("Location: end.php");exit();
}

//临时用
$gametype = 0;

$pdata['clbpara'] = get_clbpara($pdata['clbpara']);
extract($pdata,EXTR_REFS);
$player_actor = engine_kernel()->bootActorFromPdata($pdata);
init_playerdata();
init_profile();

$log = '';
//读取聊天信息
$chatdata = getchat(0,$teamID);
//读取表情信息
$emdata = get_emdata();
//读取玩家互动信息
$drainedLogs = engine_actor_repo()->drainPendingLogs((int)$pid);
$log .= $drainedLogs['html'];
if($hp > 0){//判断冷却时间是否过去
	//显示枪声信息
	if(($now <= $noisetime+$noiselimit)&&$noisemode&&($noiseid!=$pid)&&($noiseid2!=$pid)) {
		if(($now-$noisetime) < 60) {
			$noisesec = $now - $noisetime;
			$log .= "<span class=\"yellow\">{$noisesec}秒前，{$mapinfo['plsinfo'][$noisepls]}传来了{$noiseinfo[$noisemode]}。</span><br>";
		} else {
			$noisemin = floor(($now-$noisetime)/60);
			$log .= "<span class=\"yellow\">{$noisemin}分钟前，{$mapinfo['plsinfo'][$noisepls]}传来了{$noiseinfo[$noisemode]}。</span><br>";
		}
	}
	if($coldtimeon){
		$cdover = $cdsec*1000 + $cdmsec + $cdtime;
		$nowmtime = floor(getmicrotime()*1000);
		$rmcdtime = $nowmtime >= $cdover ? 0 : $cdover - $nowmtime;
	}
}
//var_dump($itm3);
if($hp <= 0){
	$dtime = date("Y年m月d日H时i分s秒",$endtime);
	$kname='';
	if($bid) {
		$result = $db->query("SELECT name FROM {$tablepre}players WHERE pid='$bid'");
		if($db->num_rows($result)) { $kname = $db->result($result,0); }
	}
	$mode = 'death';
} elseif($state ==1 || $state == 2 || $state == 3){
	$mode = 'rest';
} elseif($itms0){
	$mode = 'itemmain';
} else {
	$mode = 'command';
}
$command = 'enter';
$cmd = $main = '';
if($action == 'corpse' || $action == 'pacorpse' && $gamestate<40){
	$cid = $bid;
	if($cid){
		$result = $db->query("SELECT * FROM {$tablepre}players WHERE pid='$cid' AND hp=0");
		if($db->num_rows($result)>0){
			$edata = $db->fetch_array($result);
			include_once GAME_ROOT.'./include/game/battle.func.php';
			findcorpse($edata);
			extract($edata,EXTR_PREFIX_ALL,'w');
			init_battle_rev($pdata,$edata,1);
			$main = 'battle_rev';
		}
	}	
}
elseif($action == 'chase' || $action == 'pchase' || $action == 'dfight'){
	$enemyid = $bid;
	$result = $db->query("SELECT * FROM {$tablepre}players WHERE pid='$enemyid' AND hp>0 AND pls='$pls'");
	if($db->num_rows($result)>0){
		$edata = $db->fetch_array($result);
		include_once GAME_ROOT.'./include/game/revbattle.func.php';
		\revbattle\findenemy_rev($edata);
		$main = 'battle_rev';
	}
}
elseif($action == 'neut'){
	$nid = $bid;
	if($nid){
		$result = $db->query("SELECT * FROM {$tablepre}players WHERE pid='$nid' AND hp>0");
		if($db->num_rows($result)>0){
			$edata = $db->fetch_array($result);
			include_once GAME_ROOT.'./include/game/revbattle.func.php';
			\revbattle\findneut($edata,1);
			extract($edata,EXTR_PREFIX_ALL,'w');
			init_battle_rev($pdata,$edata,1);
			$main = 'battle_rev';
		}
	}	
}
$initial_timer_ms = 0;
if($hp > 0 && $coldtimeon && $showcoldtimer && $rmcdtime){
	$initial_timer_ms = (int)$rmcdtime;
	engine_log()->appendCooldownTimer($initial_timer_ms, '行动冷却时间：', 'ui.timer');
}
//如果身上存在时效性技能，检查技能是否超时
if($hp > 0 && !empty($clbpara['lasttimes']))
{
	$flag = check_skilllasttimes($pdata);
	if($flag)
	{
		player_save($pdata);
		$pdata = fetch_playerdata_by_name($cuser);
		$pdata['clbpara'] = get_clbpara($pdata['clbpara']);
		extract($pdata,EXTR_REFS);
		$player_actor = engine_kernel()->bootActorFromPdata($pdata);
		init_playerdata();
		init_profile();
	}
}
if($hp > 0 && !empty($clbpara['skill']) && in_array('inf_dizzy',$clbpara['skill']))
{
	$dizzy_times = (int)((($clbpara['starttimes']['inf_dizzy'] + $clbpara['lasttimes']['inf_dizzy']) - $now)*1000);
	$initial_timer_ms = max(0, $dizzy_times);
	engine_log()->appendCooldownTimer(
		$initial_timer_ms,
		'<span class="yellow">你现在处于眩晕状态，什么都做不了！</span><br>眩晕状态持续时间还剩：',
		'status.dizzy'
	);
}
if ($club==0)
{
	include_once GAME_ROOT.'./include/game/clubslct.func.php';
	getclub($name,$c1,$c2,$c3);
	$clubavl[0]=0; $clubavl[1]=$c1; $clubavl[2]=$c2; $clubavl[3]=$c3;
}
if(!empty($clbpara['dialogue']) || !empty($clbpara['noskip_dialogue']))
{
	$opendialog = $clbpara['noskip_dialogue'];
	if(!empty($clbpara['dialogue'])) $dialogue_id = $clbpara['dialogue'];
}
	
$initial_state_digest = \NMForce\PHPDTS\Engine\Adapter\JsonProtocolAdapter::computeStateDigest($room_ctx, $player_actor);
$ws_secret = !empty($salt) ? (string)$salt : (!empty($authkey) ? (string)$authkey : 'phpdts_ws_secret');
$ws_token = \NMForce\PHPDTS\Engine\Gateway\RoomTimer::isDaemonAlive()
	? \NMForce\PHPDTS\Engine\Gateway\TokenAuth::issue((string)$cuser, (int)$groomid, (int)$pid, $ws_secret)
	: '';

//if (!strstr($_SERVER['HTTP_REFERER'], 'php') && $_SERVER['HTTP_REFERER'] != '') {
if (isset($_GET['format']) && $_GET['format'] === 'v2') {
	$noHtml = !empty($_GET['no_html']) || (isset($_SERVER['HTTP_X_PROTOCOL']) && strtolower((string)$_SERVER['HTTP_X_PROTOCOL']) === 'phpdts.v2' && empty($_GET['with_html']));
	$action_result = \NMForce\PHPDTS\Engine\Adapter\LegacyHtmlAdapter::assembleCommandResult($room_ctx, $player_actor);
	if ($initial_timer_ms > 0 && $action_result->getTimerMs() === null) {
		$action_result->setTimerMs($initial_timer_ms);
	}
	echo compatible_json_encode(
		\NMForce\PHPDTS\Engine\Adapter\JsonProtocolAdapter::toProtocolEnvelope($room_ctx, $player_actor, $action_result, !$noHtml, true)
	);
} elseif (isset($_GET['is_new'])) {
	include './api.php';
} else {
	include template('game');
}

?>
