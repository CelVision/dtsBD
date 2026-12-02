<?php

define('CURSCRIPT', 'chat');

require './include/common.inc.php';
//require_once GAME_ROOT.'./include/JSON.php';

if(!$cuser || !defined('IN_GAME')) {
	exit('Not in game.');
}

// 状态机心跳：WS常驻网关在线时跳过HTTP被动推进，仅离线兜底时驱动游戏状态推进
$room_ctx = engine_kernel()->bootRoomFromGlobals();
if(!\NMForce\PHPDTS\Engine\Gateway\RoomTimer::isDaemonAlive()) {
	$lockfile = !empty($groomid) ? "process_room{$groomid}.lock" : 'process.lock';
	$plock = fopen(GAME_ROOT.'./gamedata/'.$lockfile, 'ab');
	 flock($plock, LOCK_EX);
	 load_gameinfo();
	 advance_gamestate();
	 fclose($plock);
} else {
	load_gameinfo();
}

if(($sendmode == 'send')&&$chatmsg) {
	$result = $db->query("SELECT pid FROM {$tablepre}players WHERE name='$cuser' AND type='0'");
	if(!$db->num_rows($result)) exit('Not in game.');
	if(strpos($chatmsg,'/') === 0) {
		$result = $db->query("SELECT groupid FROM {$gtablepre}users WHERE username='$cuser'");
		$groupid = $db->result($result);
		if($groupid > 1) {
			if(strpos($chatmsg,'/post') === 0) {
				$chatmsg = substr($chatmsg,6);
				if($chatmsg){
					$db->query("INSERT INTO {$tablepre}chat (type,`time`,send,msg) VALUES ('4','$now','$cuser','$chatmsg')");
				}
			} else {
				$chatdata = array('lastcid' => $lastcid, 'msg' => Array('<span class="red">指令错误。</span><br>'));
			}
		} else {
			$chatdata = array('lastcid' => $lastcid, 'msg' => Array('<span class="red">聊天信息不能用 / 开头。</span><br>'));
		}
	} else { 
		if($chattype == 0) {
			$db->query("INSERT INTO {$tablepre}chat (type,`time`,send,msg) VALUES ('0','$now','$cuser','$chatmsg')");
		} elseif($chattype == 1) {
			$db->query("INSERT INTO {$tablepre}chat (type,`time`,send,recv,msg) VALUES ('1','$now','$cuser','$teamID','$chatmsg')");
		}
	}
	\NMForce\PHPDTS\Engine\Gateway\WsServer::notifyRoom((int)$groomid, 'chat');
}
if(!$chatdata) {
	$chatdata = getchat($lastcid,$teamID);
}
if(!$emdata) {	
	$emdata = get_emdata();
}
include_once GAME_ROOT.'./include/game.func.php';
$pulseActor = null;
if($gamestate > 0) {
	$pdata = fetch_playerdata_by_name($cuser);
	if($pdata) {
		$pdata['clbpara'] = get_clbpara($pdata['clbpara']);
		extract($pdata, EXTR_REFS);
		$pulseActor = engine_kernel()->bootActorFromPdata($pdata);
	}
}
$chatdata['pulse'] = \NMForce\PHPDTS\Engine\Adapter\JsonProtocolAdapter::buildPulsePayload(
	$room_ctx,
	$pulseActor,
	isset($state_digest) ? (string)$state_digest : ''
);
ob_clean();
//$json = new Services_JSON();
//$jgamedata = $json->encode($chatdata);
$jgamedata = compatible_json_encode($chatdata);
echo $jgamedata;
ob_end_flush();


?>