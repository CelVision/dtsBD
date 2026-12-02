<?php

if(!defined('IN_GAME')) {
	exit('Access Denied');
}
// File to process all dice related actions.
// Moving all logic related to $dice here
// 这样「奇迹的篝火」类头衔也好处理一点。

// So basically, replace all $dice rands and implement new dice items.
// Let's roll.

if (!function_exists('gameerrorhandler')) {
    require_once './include/common.inc.php';
}

function diceroll($dice){
    global $rp, $nick;
    global $log;
    global $nikstatusa, $nikstatuse;
    if(version_compare(PHP_VERSION,'7.0.0','<')){
        $result = rand(0, $dice);
    }else{
        //强壮随机数！
        $result = random_int(0, $dice);
    }

    // process 孤注一掷 (@see StatusSlotRegistry::ACTIVE_SLOTS['nikstatusa'] / ['nikstatuse'])
    $primaryActor = function_exists('engine_kernel') ? engine_kernel()->primaryActor() : null;
    $statusReg = $primaryActor !== null ? $primaryActor->statusFlags() : null;
    $nikMode = $statusReg !== null ? $statusReg->getNickStatusA() : (int)$nikstatusa;

    if($nikMode == 1){
        $result = $dice;
    }elseif($nikMode == 2){
        $result = round($dice / 2);
    }elseif($nikMode == 3){
        $result = 1;
    }
    if($nikMode >= 1 && $nikMode <= 3){
        if($statusReg !== null){
            $statusReg->setNickStatusA(0);
            $statusReg->setNickStatusE(0);
        }
        $nikstatusa = $nikstatuse = 0;
    }

    if($nick == 69){
        if(function_exists('engine_log')){
            engine_log()->info("你本次骰子的检定结果为：<br><span class=\"red\">$result</span>＼<span class=\"yellow\">$dice</span>！<br>", 'dice.roll', array('result' => $result, 'max' => $dice));
        } else {
            $log .= "你本次骰子的检定结果为：<br><span class=\"red\">$result</span>＼<span class=\"yellow\">$dice</span>！<br>";
        }
    }
    return $result;
}

?>