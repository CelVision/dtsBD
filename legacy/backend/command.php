<?php

define('CURSCRIPT', 'game');

require './include/common.inc.php';
//$t_s=getmicrotime();
//require_once GAME_ROOT.'./include/JSON.php';
require GAME_ROOT.'./include/game.func.php';

//判断是否进入游戏
if(!$cuser||!$cpass) { gexit($_ERROR['no_login'],__file__,__line__); } 

//$result = $db->query("SELECT * FROM {$tablepre}players WHERE name = '$cuser' AND type = 0");
$pdata = fetch_playerdata_by_name($cuser);

if(!$pdata) { header("Location: valid.php");exit(); }

//$pdata = $db->fetch_array($result);

//判断是否密码错误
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

//判断游戏状态和玩家状态，如果符合条件则忽略指令
if($gamestate == 0) {
	$gamedata['url'] = 'end.php';
	ob_clean();
	$jgamedata = compatible_json_encode($gamedata);
	echo $jgamedata;
	ob_end_flush();
	exit();
}

//初始化各变量
$pdata['clbpara'] = get_clbpara($pdata['clbpara']);
extract($pdata,EXTR_REFS);
$player_actor = engine_kernel()->bootActorFromPdata($pdata);
$log = $cmd = $main = '';
$gamedata = array();
init_playerdata();




require GAME_ROOT.'./include/game/command_runner.inc.php';
$action_result = \NMForce\PHPDTS\Engine\Adapter\LegacyHtmlAdapter::assembleCommandResult($room_ctx, $player_actor);
$gamedata = \NMForce\PHPDTS\Engine\Adapter\LegacyHtmlAdapter::toLegacyArray($action_result, true);
ob_clean();
$jgamedata = compatible_json_encode($gamedata);
if (isset($_GET['format']) && $_GET['format'] === 'v2') {
	$noHtml = !empty($_GET['no_html']) || (isset($_SERVER['HTTP_X_PROTOCOL']) && strtolower((string)$_SERVER['HTTP_X_PROTOCOL']) === 'phpdts.v2' && empty($_GET['with_html']));
	$withViewModel = $noHtml || !empty($_GET['view_model']) || !empty($_GET['viewmodel']);
	echo compatible_json_encode(
		\NMForce\PHPDTS\Engine\Adapter\JsonProtocolAdapter::toProtocolEnvelope(
			$room_ctx,
			$player_actor,
			$action_result,
			!$noHtml,
			$withViewModel
		)
	);
} elseif (isset($_GET['is_new'])) {
	include './api.php';
} else {
	echo $jgamedata;
}

ob_end_flush();
//$t_e=getmicrotime();
//putmicrotime($t_s,$t_e,'cmd_time');

?>
