<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Adapter;

use NMForce\PHPDTS\Engine\Kernel\ActionResult;
use NMForce\PHPDTS\Engine\Kernel\GameKernel;
use NMForce\PHPDTS\Engine\State\ActorState;
use NMForce\PHPDTS\Engine\State\RoomContext;

/**
 * Serializes engine results and incremental real-time pulses into structured JSON envelopes (`phpdts.v2`).
 */
class JsonProtocolAdapter
{
    public const PROTOCOL_VERSION = 'phpdts.v2';

    /**
     * Build the full structured protocol envelope for a command action.
     *
     * @return array<string, mixed>
     */
    public static function toProtocolEnvelope(
        RoomContext $room,
        ?ActorState $actor,
        ActionResult $result,
        bool $includeHtml = true,
        bool $includeViewModel = false
    ): array {
        $events = $result->getEventsAsArray();
        if (!$includeHtml) {
            foreach ($events as &$evt) {
                if (isset($evt['payload']) && is_array($evt['payload'])) {
                    unset($evt['payload']['html']);
                }
            }
            unset($evt);
        }

        $ui = [
            'mode' => $result->getMode(),
            'mainTemplate' => $result->getMainTemplate(),
            'redirectUrl' => $result->getRedirectUrl(),
            'openDialog' => $result->getOpenDialog(),
            'dialogueId' => $result->getDialogueId(),
            'timerMs' => $result->getTimerMs(),
            'bgPls' => $result->getBgPls(),
            'plsLabel' => $result->getPlsLabel(),
            'aliveNum' => $result->getAliveNum(),
            'values' => $result->getValues(),
        ];
        if ($includeHtml) {
            $ui['html'] = $result->getInnerHtml();
        }

        $envelope = [
            'protocol' => self::PROTOCOL_VERSION,
            'roomId' => $room->getRoomId(),
            'gameNum' => $room->getGameNum(),
            'gameState' => $room->getGameState(),
            'timestamp' => $room->getNow(),
            'actorPid' => $actor !== null ? $actor->getPid() : null,
            'events' => $events,
            'stateDelta' => $result->getStateDelta(),
            'ui' => $ui,
        ];

        if (!$includeHtml || $includeViewModel) {
            $envelope['viewModel'] = ViewModelBuilder::build($room, $actor, $result);
        }

        return $envelope;
    }

    /**
     * Compute a deterministic digest covering world state and key actor metrics for diff detection.
     */
    public static function computeStateDigest(RoomContext $room, ?ActorState $actor): string
    {
        $snapshot = [
            'world' => [
                'gamecfg' => $room->getGameCfg(),
                'gamenum' => $room->getGameNum(),
                'gamestate' => $room->getGameState(),
                'areanum' => $room->getAreaNum(),
                'weather' => $room->getWeather(),
                'hack' => $room->getHack(),
                'alivenum' => (int)$room->get('alivenum', 0),
            ],
            'actor' => null,
        ];

        if ($actor !== null) {
            $raw = $actor->toArray();
            $snapshot['actor'] = [
                'pid' => (int)($raw['pid'] ?? 0),
                'hp' => (int)($raw['hp'] ?? 0),
                'mhp' => (int)($raw['mhp'] ?? 0),
                'sp' => (int)($raw['sp'] ?? 0),
                'msp' => (int)($raw['msp'] ?? 0),
                'pls' => (int)($raw['pls'] ?? 0),
                'pgroup' => (int)($raw['pgroup'] ?? 0),
                'inf' => (string)($raw['inf'] ?? ''),
                'rage' => (int)($raw['rage'] ?? 0),
                'lvl' => (int)($raw['lvl'] ?? 0),
                'money' => (int)($raw['money'] ?? 0),
                'state' => (int)($raw['state'] ?? 0),
                'action' => (string)($raw['action'] ?? ''),
                'bid' => (int)($raw['bid'] ?? 0),
                'club' => (int)($raw['club'] ?? 0),
                'wep' => (string)($raw['wep'] ?? ''),
                'weps' => (string)($raw['weps'] ?? ''),
                'arb' => (string)($raw['arb'] ?? ''),
                'arbs' => (string)($raw['arbs'] ?? ''),
                'itm0' => (string)($raw['itm0'] ?? ''),
                'itms0' => (string)($raw['itms0'] ?? ''),
            ];
        }

        return md5((string)json_encode($snapshot, JSON_UNESCAPED_UNICODE));
    }

    /**
     * Build the lightweight incremental pulse payload piggybacked on `chat.php` polling.
     *
     * @return array<string, mixed>
     */
    public static function buildPulsePayload(
        RoomContext $room,
        ?ActorState $actor,
        string $clientDigest = '',
        bool $includeHtml = true
    ): array {
        $gamestate = $room->getGameState();
        $aliveNum = (int)$room->get('alivenum', 0);
        $digest = self::computeStateDigest($room, $actor);

        $pulse = [
            'protocol' => self::PROTOCOL_VERSION,
            'timestamp' => $room->getNow(),
            'gameNum' => $room->getGameNum(),
            'gamestate' => $gamestate,
            'aliveNum' => $aliveNum,
            'weather' => $room->getWeather(),
            'areanum' => $room->getAreaNum(),
            'digest' => $digest,
            'changed' => false,
        ];
        if ($includeHtml) {
            $pulse['newLogHtml'] = '';
        } else {
            $pulse['newLogs'] = [];
        }

        if ($actor !== null) {
            $raw = $actor->toArray();
            $pid = $actor->getPid();
            $drained = GameKernel::instance()->actorRepository()->drainPendingLogs($pid);
            $newLogHtml = $drained['html'];

            $pls = (int)($raw['pls'] ?? 0);
            $pgroup = (int)($raw['pgroup'] ?? 0);
            $mapinfo = $room->getMapInfo();
            $hplsinfo = $room->get('hplsinfo', []);
            $plsName = '';
            if (!isset($mapinfo['plsinfo'][$pls]) && is_array($hplsinfo) && isset($hplsinfo[$pgroup][$pls])) {
                $plsName = (string)$hplsinfo[$pgroup][$pls];
            } elseif (isset($mapinfo['plsinfo'][$pls])) {
                $plsName = (string)$mapinfo['plsinfo'][$pls];
            }
            $bgPls = isset($mapinfo['bg'][$pls]) ? (int)$mapinfo['bg'][$pls] : $pls;

            $changed = ($newLogHtml !== '') || ($clientDigest !== '' && $clientDigest !== $digest);

            $pulse['changed'] = $changed;
            if ($includeHtml) {
                $pulse['newLogHtml'] = $newLogHtml;
            } else {
                $pulse['newLogs'] = ViewModelBuilder::stripHtmlToLines($newLogHtml);
            }
            $pulse['hp'] = $actor->getHp();
            $pulse['mhp'] = $actor->getMaxHp();
            $pulse['sp'] = $actor->getSp();
            $pulse['msp'] = $actor->getMaxSp();
            $pulse['pls'] = $pls;
            $pulse['pgroup'] = $pgroup;
            $pulse['plsName'] = ViewModelBuilder::stripHtmlInline($plsName);
            $pulse['bgpls'] = $bgPls;
            $pulse['state'] = $actor->getState();
            $pulse['isDead'] = $actor->getHp() <= 0;

            if ($changed) {
                $prevMode = $GLOBALS['mode'] ?? null;
                if (!isset($GLOBALS['mode'])) {
                    $GLOBALS['mode'] = 'command';
                }
                if (function_exists('init_playerdata')) {
                    \init_playerdata($actor->rawRef());
                }
                if (function_exists('init_profile')) {
                    \init_profile($actor->rawRef());
                }
                if ($actor->getHp() <= 0) {
                    $endtime = (int)($raw['endtime'] ?? time());
                    $bid = (int)($raw['bid'] ?? 0);
                    $kname = '';
                    $db = $room->get('db') ?? ($GLOBALS['db'] ?? null);
                    $tablepre = $room->getTablePrefix();
                    if ($bid && $db !== null) {
                        $qRes = $db->query("SELECT name FROM {$tablepre}players WHERE pid='$bid'");
                        if ($db->num_rows($qRes)) {
                            $kname = (string)$db->result($qRes, 0);
                        }
                    }
                    $GLOBALS['dtime'] = date('Y年m月d日H时i分s秒', $endtime);
                    $GLOBALS['kname'] = $kname;
                }

                if ($includeHtml) {
                    $profileHtml = LegacyHtmlAdapter::renderTemplate('profile', $actor->toArray());
                    if ($profileHtml !== '') {
                        $pulse['profileHtml'] = $profileHtml;
                    }
                    if ($actor->getHp() <= 0) {
                        $deathHtml = LegacyHtmlAdapter::renderTemplate('death', $actor->toArray());
                        if ($deathHtml !== '') {
                            $pulse['deathCmdHtml'] = $deathHtml;
                        }
                    }
                } else {
                    $pulse['viewModel'] = ViewModelBuilder::build($room, $actor, null);
                }

                if ($prevMode === null) {
                    unset($GLOBALS['mode']);
                }
            }
        } else {
            $pulse['changed'] = ($clientDigest !== '' && $clientDigest !== $digest);
        }

        $events = GameKernel::instance()->events()->getEventsAsArray();
        if (!$includeHtml) {
            foreach ($events as &$evt) {
                if (isset($evt['payload']) && is_array($evt['payload'])) {
                    unset($evt['payload']['html']);
                }
            }
            unset($evt);
        }
        $pulse['events'] = $events;
        return $pulse;
    }
}
