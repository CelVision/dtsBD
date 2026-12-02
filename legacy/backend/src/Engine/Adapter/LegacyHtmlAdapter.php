<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Adapter;

use NMForce\PHPDTS\Engine\Kernel\ActionResult;
use NMForce\PHPDTS\Engine\Kernel\GameKernel;
use NMForce\PHPDTS\Engine\State\ActorState;
use NMForce\PHPDTS\Engine\State\RoomContext;

/**
 * Bridges engine ActionResult / DomainEvent state back into legacy command.php JSON & template HTML.
 */
class LegacyHtmlAdapter
{
    /**
     * Render a PHPDTS `.htm` template inside a local scope hydrated with `$GLOBALS` and actor attributes.
     *
     * @param string               $__engineTplName
     * @param array<string, mixed> $__engineActorVars
     */
    public static function renderTemplate(string $__engineTplName, array $__engineActorVars = []): string
    {
        if (!function_exists('template')) {
            return '';
        }
        if (!defined('CURSCRIPT')) {
            define('CURSCRIPT', 'game');
        }

        extract($GLOBALS, EXTR_REFS | EXTR_SKIP);
        if (!empty($__engineActorVars)) {
            extract($__engineActorVars, EXTR_OVERWRITE);
        }

        $__engineObjFile = \template($__engineTplName);
        if (!$__engineObjFile || !file_exists($__engineObjFile)) {
            return '';
        }

        ob_start();
        include $__engineObjFile;
        return (string)ob_get_clean();
    }

    /**
     * Build a structured ActionResult for the current request's room, actor, and global UI buffers.
     */
    public static function assembleCommandResult(RoomContext $room, ActorState $actor): ActionResult
    {
        $result = new ActionResult();
        $result->setEvents(GameKernel::instance()->events()->getEvents());

        if (function_exists('init_profile')) {
            \init_profile();
        }

        $actorRaw = $actor->toArray();
        $hp = (int)($actorRaw['hp'] ?? 0);
        $state = (int)($actorRaw['state'] ?? 0);
        $bid = (int)($actorRaw['bid'] ?? 0);
        $itms0 = $actorRaw['itms0'] ?? 0;
        $pls = (int)($actorRaw['pls'] ?? 0);
        $pgroup = (int)($actorRaw['pgroup'] ?? 0);
        $endtime = (int)($actorRaw['endtime'] ?? time());

        $mode = isset($GLOBALS['mode']) ? (string)$GLOBALS['mode'] : 'command';
        $cmd = isset($GLOBALS['cmd']) ? (string)$GLOBALS['cmd'] : '';
        $main = isset($GLOBALS['main']) ? (string)$GLOBALS['main'] : '';
        $log = isset($GLOBALS['log']) ? (string)$GLOBALS['log'] : '';

        $legacyGlobalData = isset($GLOBALS['gamedata']) && is_array($GLOBALS['gamedata'])
            ? $GLOBALS['gamedata']
            : [];
        if (isset($legacyGlobalData['innerHTML']) && is_array($legacyGlobalData['innerHTML'])) {
            foreach ($legacyGlobalData['innerHTML'] as $key => $val) {
                $result->setInnerHtml((string)$key, (string)$val);
            }
            if (isset($legacyGlobalData['innerHTML']['notice'])) {
                $result->setNoticeHtml((string)$legacyGlobalData['innerHTML']['notice']);
            }
            if (isset($legacyGlobalData['innerHTML']['ingamebgm'])) {
                $result->setBgmHtml((string)$legacyGlobalData['innerHTML']['ingamebgm']);
            }
        }
        if (isset($legacyGlobalData['timer'])) {
            $result->setTimerMs((int)$legacyGlobalData['timer']);
        }

        if ($hp <= 0) {
            $dtime = date('Y年m月d日H时i分s秒', $endtime);
            $kname = '';
            $db = $room->get('db') ?? ($GLOBALS['db'] ?? null);
            $tablepre = $room->getTablePrefix();
            if ($bid && $db !== null) {
                $qRes = $db->query("SELECT name FROM {$tablepre}players WHERE pid='$bid'");
                if ($db->num_rows($qRes)) {
                    $kname = (string)$db->result($qRes, 0);
                }
            }
            $GLOBALS['dtime'] = $dtime;
            $GLOBALS['kname'] = $kname;
            $result->setCmdHtml(self::renderTemplate('death', $actorRaw));
            $mode = 'death';
            $GLOBALS['mode'] = 'death';
        } elseif ($cmd !== '') {
            $result->setCmdHtml($cmd);
        } elseif (!empty($itms0)) {
            $result->setCmdHtml(self::renderTemplate('itemfind', $actorRaw));
        } elseif ($state === 1 || $state === 2 || $state === 3) {
            $result->setCmdHtml(self::renderTemplate('rest', $actorRaw));
        } else {
            $tplDir = defined('TPLDIR') ? TPLDIR : 'templates/default';
            $targetMode = ($mode !== '' && defined('GAME_ROOT') && file_exists(GAME_ROOT . $tplDir . '/' . $mode . '.htm'))
                ? $mode
                : 'command';
            $result->setCmdHtml(self::renderTemplate($targetMode, $actorRaw));
        }

        $result->setMode($mode);

        if (isset($GLOBALS['opendialog'])) {
            $opendialog = (string)$GLOBALS['opendialog'];
            $result->setOpenDialog($opendialog);
            $log .= '<span style="display:none" id="open-dialog">' . $opendialog . '</span>';
            $GLOBALS['log'] = $log;
        }
        if (isset($GLOBALS['dialogue_id'])) {
            $result->setDialogueId((string)$GLOBALS['dialogue_id']);
        }

        if (isset($GLOBALS['url'])) {
            $result->setRedirectUrl((string)$GLOBALS['url']);
        }

        $mapinfo = $room->getMapInfo();
        $hplsinfo = $room->get('hplsinfo', []);
        $plsLabel = '';
        if (!isset($mapinfo['plsinfo'][$pls]) && is_array($hplsinfo) && isset($hplsinfo[$pgroup][$pls])) {
            $plsLabel = (string)$hplsinfo[$pgroup][$pls];
        } elseif (isset($mapinfo['plsinfo'][$pls])) {
            $plsLabel = (string)$mapinfo['plsinfo'][$pls];
        }
        $result->setPlsLabel($plsLabel);

        $aliveNum = (int)$room->get('alivenum', 0);
        $result->setAliveNum($aliveNum);

        $bgPls = isset($mapinfo['bg'][$pls]) ? (int)$mapinfo['bg'][$pls] : $pls;
        $result->setBgPls($bgPls);

        $mainTpl = $main !== '' ? $main : 'profile';
        $result->setMainTemplate($mainTpl);
        $result->setMainHtml(self::renderTemplate($mainTpl, $actorRaw));
        $result->setLogHtml($log);

        if (isset($GLOBALS['error'])) {
            $result->setErrorHtml((string)$GLOBALS['error']);
        }

        $teamID = (string)($actorRaw['teamID'] ?? ($GLOBALS['teamID'] ?? ''));
        $result->setTeamId($teamID);
        $chatinfo = isset($GLOBALS['chatinfo']) && is_array($GLOBALS['chatinfo'])
            ? $GLOBALS['chatinfo']
            : [0 => '全员', 1 => '队伍'];
        if ($teamID !== '') {
            $result->setChatTypeHtml("<select name=\"chattype\" value=\"2\"><option value=\"0\" selected>{$chatinfo[0]}<option value=\"1\" >{$chatinfo[1]}</select>");
        } else {
            $result->setChatTypeHtml("<select name=\"chattype\" value=\"2\"><option value=\"0\" selected>{$chatinfo[0]}</select>");
        }

        $result->setStateDelta([
            'pid' => $actor->getPid(),
            'hp' => $actor->getHp(),
            'mhp' => $actor->getMaxHp(),
            'sp' => $actor->getSp(),
            'msp' => $actor->getMaxSp(),
            'pls' => $pls,
            'pgroup' => $pgroup,
            'plsName' => $plsLabel,
            'bgpls' => $bgPls,
            'aliveNum' => $aliveNum,
            'gamestate' => $room->getGameState(),
            'weather' => $room->getWeather(),
            'areanum' => $room->getAreaNum(),
            'state' => $state,
            'action' => $actor->getAction(),
            'bid' => $bid,
            'digest' => JsonProtocolAdapter::computeStateDigest($room, $actor),
        ]);

        return $result;
    }

    /**
     * Convert an ActionResult into the `$gamedata` payload expected by `showData()` in `game20130526.js`.
     *
     * @return array<string, mixed>
     */
    public static function toLegacyArray(ActionResult $result, bool $includeMeta = true): array
    {
        $gamedata = [
            'innerHTML' => $result->getInnerHtml(),
            'value' => $result->getValues(),
        ];

        $display = $result->getDisplay();
        if (!empty($display)) {
            $gamedata['display'] = $display;
        }
        if ($result->getTimerMs() !== null) {
            $gamedata['timer'] = $result->getTimerMs();
        }
        if ($result->getBgPls() !== null) {
            $gamedata['bgpls'] = $result->getBgPls();
        }
        if ($result->getRedirectUrl() !== null) {
            $gamedata['url'] = $result->getRedirectUrl();
        }

        if ($includeMeta) {
            $gamedata['events'] = $result->getEventsAsArray();
            $gamedata['stateDelta'] = $result->getStateDelta();
        }

        return $gamedata;
    }
}
