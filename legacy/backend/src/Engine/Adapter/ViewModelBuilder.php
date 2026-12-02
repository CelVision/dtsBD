<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Adapter;

use NMForce\PHPDTS\Engine\Kernel\ActionResult;
use NMForce\PHPDTS\Engine\State\ActorState;
use NMForce\PHPDTS\Engine\State\ItemSlotView;
use NMForce\PHPDTS\Engine\State\RoomContext;

/**
 * Builds structured, HTML-free pure JSON view models (`phpdts.v2`) from RoomContext, ActorState, and ActionResult.
 *
 * Replaces procedural HTML/DOM assembly inside `api.php` so both decoupled SPAs and headless clients
 * receive complete game state without HTML markup or inline `<script>` fragments.
 */
class ViewModelBuilder
{
    /**
     * Build the full structured pure-data ViewModel (`world`, `actor`, `actions`, `logs`, `uiHints`).
     *
     * @return array<string, mixed>
     */
    public static function build(RoomContext $room, ?ActorState $actor, ?ActionResult $result = null): array
    {
        $rawActor = $actor !== null ? $actor->toArray() : [];
        $mode = $result !== null ? (string)($result->getMode() ?? 'command') : (string)($GLOBALS['mode'] ?? 'command');
        $mainTpl = $result !== null ? (string)($result->getMainTemplate() ?? 'profile') : (string)($GLOBALS['main'] ?? 'profile');

        return [
            'world' => self::buildWorld($room, $rawActor),
            'actor' => $actor !== null ? self::buildActor($room, $actor) : null,
            'actions' => self::buildActions($room, $actor, $mode, $result),
            'logs' => self::stripHtmlToLines($result !== null ? (string)($result->getLogHtml() ?? '') : (string)($GLOBALS['log'] ?? '')),
            'uiHints' => self::buildUiHints($room, $actor, $result, $mode, $mainTpl),
        ];
    }

    /**
     * Convert HTML log text into plain, ordered text lines (zero HTML tags or script blocks).
     *
     * @return array<int, string>
     */
    public static function stripHtmlToLines(?string $html): array
    {
        $html = (string)($html ?? '');
        if ($html === '') {
            return [];
        }

        // Strip script/style blocks completely before converting breaks to newlines.
        $cleaned = preg_replace('/<(script|style)\b[^>]*>.*?<\/\1>/is', '', $html);
        $cleaned = preg_replace('/<span\b[^>]*id=["\']?open-dialog["\']?[^>]*>.*?<\/span>/is', '', (string)$cleaned);
        $cleaned = preg_replace('/<br\s*\/?>/i', "\n", (string)$cleaned);
        $cleaned = preg_replace('/<\/(div|p|li|tr)>/i', "\n", (string)$cleaned);
        $plain = html_entity_decode(strip_tags((string)$cleaned), ENT_QUOTES | ENT_HTML5, 'UTF-8');

        $lines = [];
        foreach (explode("\n", $plain) as $line) {
            $trimmed = trim(preg_replace('/\s+/u', ' ', $line) ?? $line);
            if ($trimmed !== '') {
                $lines[] = $trimmed;
            }
        }

        return $lines;
    }

    /**
     * Build pure plaintext description string from possible HTML snippet.
     */
    public static function stripHtmlInline(?string $html): string
    {
        $lines = self::stripHtmlToLines($html);
        return implode(' ', $lines);
    }

    /**
     * @param array<string, mixed> $rawActor
     * @return array<string, mixed>
     */
    private static function buildWorld(RoomContext $room, array $rawActor): array
    {
        $mapinfo = $room->getMapInfo();
        $plsinfo = isset($mapinfo['plsinfo']) && is_array($mapinfo['plsinfo']) ? $mapinfo['plsinfo'] : [];
        $hplsinfo = $room->get('hplsinfo', []);
        $arealist = $room->getAreaList();
        $areanum = $room->getAreaNum();
        $areaadd = (int)$room->get('areaadd', 1);
        $hack = (bool)$room->getHack();

        $pls = (int)($rawActor['pls'] ?? 0);
        $pgroup = (int)($rawActor['pgroup'] ?? 0);
        $bgPls = isset($mapinfo['bg'][$pls]) ? (int)$mapinfo['bg'][$pls] : $pls;
        $plsName = self::resolvePlaceName($mapinfo, is_array($hplsinfo) ? $hplsinfo : [], $pls, $pgroup);
        $pos = array_search($pls, $arealist, false);

        $noise = null;
        $now = $room->getNow();
        $noisetime = (int)$room->get('noisetime', 0);
        $noiselimit = (int)($GLOBALS['noiselimit'] ?? 300);
        $noisemode = (string)$room->get('noisemode', '');
        $noisepls = (int)$room->get('noisepls', 0);
        $noiseid = (int)$room->get('noiseid', 0);
        $noiseid2 = (int)$room->get('noiseid2', 0);
        $actorPid = (int)($rawActor['pid'] ?? 0);
        $noiseinfo = is_array($GLOBALS['noiseinfo'] ?? null) ? $GLOBALS['noiseinfo'] : [];
        if ($noisemode !== '' && $now > 0 && ($now <= $noisetime + $noiselimit) && $noiseid !== $actorPid && $noiseid2 !== $actorPid) {
            $noise = [
                'time' => $noisetime,
                'secAgo' => max(0, $now - $noisetime),
                'pls' => $noisepls,
                'plsName' => isset($plsinfo[$noisepls]) ? (string)$plsinfo[$noisepls] : '',
                'mode' => $noisemode,
                'modeLabel' => isset($noiseinfo[$noisemode]) ? (string)$noiseinfo[$noisemode] : $noisemode,
            ];
        }

        $bgm = null;
        if (!empty($rawActor) && function_exists('init_bgm')) {
            $prevPdata = $GLOBALS['pdata'] ?? null;
            $GLOBALS['pdata'] = $rawActor;
            $bgmData = \init_bgm(1, true);
            if ($prevPdata !== null) {
                $GLOBALS['pdata'] = $prevPdata;
            }
            if (is_array($bgmData)) {
                $bgm = $bgmData;
            }
        }

        return [
            'roomId' => $room->getRoomId(),
            'gamecfg' => $room->getGameCfg(),
            'gamenum' => $room->getGameNum(),
            'gamestate' => $room->getGameState(),
            'timestamp' => $now,
            'starttime' => (int)$room->get('starttime', 0),
            'areanum' => $areanum,
            'areaadd' => $areaadd,
            'areatime' => (int)$room->get('areatime', 0),
            'arealist' => array_values(array_map('intval', $arealist)),
            'weather' => $room->getWeather(),
            'hack' => $hack,
            'alivenum' => (int)$room->get('alivenum', 0),
            'validnum' => (int)$room->get('validnum', 0),
            'deathnum' => (int)$room->get('deathnum', 0),
            'winmode' => (int)$room->get('winmode', 0),
            'winner' => (string)$room->get('winner', ''),
            'plsInfo' => [
                'id' => $pls,
                'name' => $plsName,
                'groupId' => $pgroup,
                'bgPls' => $bgPls,
                'branch' => isset($mapinfo['branch'][$pls]) ? (int)$mapinfo['branch'][$pls] : 0,
                'xy' => isset($mapinfo['xyinfo'][$pls]) ? (string)$mapinfo['xyinfo'][$pls] : (string)($GLOBALS['xyinfo'][$pls] ?? ''),
                'isForbidden' => !$hack && $pos !== false && $pos <= $areanum,
                'isNextForbidden' => !$hack && $pos !== false && $pos > $areanum && $pos <= ($areanum + $areaadd),
                'flags' => isset($mapinfo['flags'][$pls]) && is_array($mapinfo['flags'][$pls]) ? array_values($mapinfo['flags'][$pls]) : [],
                'places' => $plsinfo,
                'branches' => isset($mapinfo['branch']) && is_array($mapinfo['branch']) ? $mapinfo['branch'] : [],
            ],
            'noise' => $noise,
            'bgm' => $bgm,
        ];
    }

    /**
     * @return array<string, mixed>
     */
    private static function buildActor(RoomContext $room, ActorState $actor): array
    {
        $raw = $actor->toArray();
        $horizon = (int)($raw['horizon'] ?? 0);
        $clubId = (int)($raw['club'] ?? 0);
        $clbpara = self::decodeClbPara($raw['clbpara'] ?? []);
        $pose = (int)($raw['pose'] ?? 0);
        $tactic = (int)($raw['tactic'] ?? 0);

        $sexinfo = is_array($GLOBALS['sexinfo'] ?? null) ? $GLOBALS['sexinfo'] : ['m' => '男', 'f' => '女'];
        $clubinfo = is_array($GLOBALS['clubinfo'] ?? null) ? $GLOBALS['clubinfo'] : [];
        $tacinfo = is_array($GLOBALS['tacinfo'] ?? null) ? $GLOBALS['tacinfo'] : [];
        $tactips = is_array($GLOBALS['tactips'] ?? null) ? $GLOBALS['tactips'] : [];
        $poseinfo = is_array($GLOBALS['poseinfo'] ?? null) ? $GLOBALS['poseinfo'] : [];
        $posetips = is_array($GLOBALS['posetips'] ?? null) ? $GLOBALS['posetips'] : [];
        $infinfo = is_array($GLOBALS['infinfo'] ?? null) ? $GLOBALS['infinfo'] : [];
        $apose = is_array($GLOBALS['apose'] ?? null) ? $GLOBALS['apose'] : [];
        $atac = is_array($GLOBALS['atac'] ?? null) ? $GLOBALS['atac'] : [];
        $horizoninfo = is_array($GLOBALS['horizoninfo'] ?? null) ? $GLOBALS['horizoninfo'] : [];

        $nickRaw = $raw['nick'] ?? 0;
        $nickText = function_exists('titles_get_desc')
            ? self::stripHtmlInline((string)\titles_get_desc($nickRaw))
            : (string)$nickRaw;

        $clubAvailable = null;
        if ($clubId === 0) {
            if (
                !empty($GLOBALS['udata'])
                && is_array($GLOBALS['udata'])
                && isset($GLOBALS['db'])
                && !function_exists('valid_getclublist_t1')
                && defined('GAME_ROOT')
            ) {
                $clubSlctPath = rtrim((string)GAME_ROOT, '/\\') . '/include/game/clubslct.func.php';
                if (is_file($clubSlctPath)) {
                    include_once $clubSlctPath;
                }
            }
            if (
                function_exists('valid_getclublist_t1')
                && function_exists('valid_getclublist_t2')
                && !empty($GLOBALS['udata'])
                && is_array($GLOBALS['udata'])
                && isset($GLOBALS['db'])
            ) {
                try {
                    $t2List = \valid_getclublist_t2($GLOBALS['udata']);
                    $t1List = \valid_getclublist_t1($GLOBALS['udata']);
                    $clubAvailable = [];
                    if (is_array($t2List)) {
                        foreach ($t2List as $cid) {
                            $cidInt = (int)$cid;
                            if ($cidInt === 0) {
                                continue;
                            }
                            $clubAvailable[] = [
                                'id' => $cidInt,
                                'name' => isset($clubinfo[$cidInt]) ? (string)$clubinfo[$cidInt] : (string)$cidInt,
                                'group' => 'normal',
                            ];
                        }
                    }
                    if (is_array($t1List)) {
                        foreach ($t1List as $cid) {
                            $cidInt = (int)$cid;
                            if ($cidInt === 0) {
                                continue;
                            }
                            $clubAvailable[] = [
                                'id' => $cidInt,
                                'name' => isset($clubinfo[$cidInt]) ? (string)$clubinfo[$cidInt] : (string)$cidInt,
                                'group' => 'special',
                            ];
                        }
                    }
                } catch (\Throwable $e) {
                    $clubAvailable = null;
                }
            }
            if ($clubAvailable === null && isset($GLOBALS['clubavl']) && is_array($GLOBALS['clubavl'])) {
                $clubAvailable = [];
                foreach ($GLOBALS['clubavl'] as $cid) {
                    $cidInt = (int)$cid;
                    $clubAvailable[] = [
                        'id' => $cidInt,
                        'name' => isset($clubinfo[$cidInt]) ? (string)$clubinfo[$cidInt] : (string)$cidInt,
                    ];
                }
            }
        }

        $gd = (string)($raw['gd'] ?? 'm');
        $icon = (int)($raw['icon'] ?? 0);
        $upexp = (int)($GLOBALS['upexp'] ?? 0);
        if ($upexp <= 0 && function_exists('calc_upexp')) {
            $upexp = (int)\calc_upexp((int)($raw['lvl'] ?? 1));
        }

        $equipment = [];
        foreach (['wep', 'wep2', 'arb', 'arh', 'ara', 'arf', 'art'] as $eqSlot) {
            $slotObj = self::buildItemSlot($raw, $eqSlot, $horizon);
            $equipment[$eqSlot] = $slotObj;
        }

        $bag = [];
        for ($i = 0; $i <= 6; $i++) {
            $slotKey = 'itm' . $i;
            $slotObj = self::buildItemSlot($raw, $slotKey, $horizon);
            if ($i === 0 && $slotObj !== null) {
                $mergeTargets = self::findMergeTargets($raw);
                $slotObj['canMerge'] = self::canMergeFoundItem($raw);
                $slotObj['mergeTargets'] = $mergeTargets;
            }
            $bag[$slotKey] = $slotObj;
        }

        $infStr = (string)($raw['inf'] ?? '');
        $infList = [];
        foreach ($infinfo as $infCode => $infLabel) {
            if ($infCode !== '' && strpos($infStr, (string)$infCode) !== false) {
                $infList[] = [
                    'code' => (string)$infCode,
                    'label' => self::stripHtmlInline((string)$infLabel),
                ];
            }
        }

        $itembagRaw = $raw['itembag'] ?? null;
        $itembagDecoded = is_string($itembagRaw) ? json_decode($itembagRaw, true) : (is_array($itembagRaw) ? $itembagRaw : null);

        $death = null;
        $hp = (int)($raw['hp'] ?? 0);
        $state = (int)($raw['state'] ?? 0);
        if ($hp <= 0) {
            $stateinfo = is_array($GLOBALS['stateinfo'] ?? null) ? $GLOBALS['stateinfo'] : [];
            $dinfo = is_array($GLOBALS['dinfo'] ?? null) ? $GLOBALS['dinfo'] : [];
            $endtime = (int)($raw['endtime'] ?? 0);
            $kname = isset($GLOBALS['kname']) ? (string)$GLOBALS['kname'] : null;
            $death = [
                'state' => $state,
                'title' => isset($stateinfo[$state]) ? self::stripHtmlInline((string)$stateinfo[$state]) : '',
                'cause' => isset($dinfo[$state]) ? self::stripHtmlInline((string)$dinfo[$state]) : '',
                'timestamp' => $endtime,
                'time' => $endtime > 0 ? date('Y年m月d日H时i分s秒', $endtime) : '',
                'killerName' => ($kname !== '' && in_array($state, [20, 21, 22, 23, 24, 28, 29], true)) ? $kname : null,
            ];
        }

        $rawAttHtml = isset($GLOBALS['atkinfo']) ? (string)$GLOBALS['atkinfo'] : '';
        $rawDefHtml = isset($GLOBALS['definfo']) ? (string)$GLOBALS['definfo'] : '';
        $attText = $rawAttHtml !== '' ? self::stripHtmlInline($rawAttHtml) : (string)(int)($raw['att'] ?? 0);
        $defText = $rawDefHtml !== '' ? self::stripHtmlInline($rawDefHtml) : (string)(int)($raw['def'] ?? 0);
        $attDetail = preg_match('/tooltip="([^"]*)"/s', $rawAttHtml, $mAtt) ? self::stripHtmlInline($mAtt[1]) : '';
        $defDetail = preg_match('/tooltip="([^"]*)"/s', $rawDefHtml, $mDef) ? self::stripHtmlInline($mDef[1]) : '';

        return [
            'pid' => (int)($raw['pid'] ?? 0),
            'name' => (string)($raw['name'] ?? ''),
            'type' => (int)($raw['type'] ?? 0),
            'nickId' => $nickRaw,
            'nick' => $nickText,
            'sex' => isset($sexinfo[$gd]) ? (string)$sexinfo[$gd] : $gd,
            'gd' => $gd,
            'sNo' => (int)($raw['sNo'] ?? 0),
            'icon' => $icon,
            'avatar' => $gd . '_' . $icon . '.gif',
            'clubId' => $clubId,
            'clubName' => isset($clubinfo[$clubId]) ? self::stripHtmlInline((string)$clubinfo[$clubId]) : '',
            'clubAvailable' => $clubAvailable,
            'teamId' => (string)($raw['teamID'] ?? ''),
            'horizon' => $horizon,
            'horizonName' => isset($horizoninfo[$horizon]) ? self::stripHtmlInline((string)$horizoninfo[$horizon]) : '',
            'cmdnum' => (int)($raw['cmdnum'] ?? 0),
            'hp' => $hp,
            'mhp' => (int)($raw['mhp'] ?? 0),
            'sp' => (int)($raw['sp'] ?? 0),
            'msp' => (int)($raw['msp'] ?? 0),
            'ss' => (int)($raw['ss'] ?? 0),
            'mss' => (int)($raw['mss'] ?? 0),
            'rage' => (int)($raw['rage'] ?? 0),
            'lvl' => (int)($raw['lvl'] ?? 1),
            'exp' => (int)($raw['exp'] ?? 0),
            'upexp' => $upexp,
            'att' => $attText,
            'def' => $defText,
            'attDetail' => $attDetail,
            'defDetail' => $defDetail,
            'baseAtt' => (int)($raw['att'] ?? 0),
            'baseDef' => (int)($raw['def'] ?? 0),
            'money' => (int)($raw['money'] ?? 0),
            'rp' => (int)($raw['rp'] ?? 0),
            'killnum' => (int)($raw['killnum'] ?? 0),
            'state' => $state,
            'action' => (string)($raw['action'] ?? ''),
            'bid' => (int)($raw['bid'] ?? 0),
            'infSp' => (int)($GLOBALS['inf_sp'] ?? 50),
            'shieldInfo' => isset($GLOBALS['shield_info']) ? self::stripHtmlInline((string)$GLOBALS['shield_info']) : '',
            'pose' => [
                'id' => $pose,
                'name' => isset($poseinfo[$pose]) ? self::stripHtmlInline((string)$poseinfo[$pose]) : '',
                'tip' => isset($posetips[$pose]) ? self::stripHtmlInline((string)$posetips[$pose]) : '',
                'options' => $apose,
            ],
            'tactic' => [
                'id' => $tactic,
                'name' => isset($tacinfo[$tactic]) ? self::stripHtmlInline((string)$tacinfo[$tactic]) : '',
                'tip' => isset($tactips[$tactic]) ? self::stripHtmlInline((string)$tactips[$tactic]) : '',
                'options' => $atac,
            ],
            'inf' => $infStr,
            'infList' => $infList,
            'proficiency' => [
                'wp' => (int)($raw['wp'] ?? 0),
                'wk' => (int)($raw['wk'] ?? 0),
                'wg' => (int)($raw['wg'] ?? 0),
                'wc' => (int)($raw['wc'] ?? 0),
                'wd' => (int)($raw['wd'] ?? 0),
                'wf' => (int)($raw['wf'] ?? 0),
            ],
            'equipment' => $equipment,
            'bag' => $bag,
            'itemBag' => [
                'items' => is_array($itembagDecoded) ? $itembagDecoded : [],
                'num' => (int)($raw['itmnum'] ?? 0),
                'limit' => (int)($raw['itmnumlimit'] ?? 0),
                'isEquipped' => strpos((string)($raw['arbsk'] ?? ''), '^') !== false
                    && !empty($raw['arbs'])
                    && !empty($raw['arbe']),
            ],
            'skillPoint' => (int)($raw['skillpoint'] ?? 0),
            'skills' => self::buildSkillsList($raw, $clbpara),
            'elements' => $clubId === 20 ? self::buildElements($raw) : null,
            'smeo' => self::buildSmeoList($clbpara, $room),
            'searchQueue' => function_exists('get_queue_info') ? self::safeQueueInfo($raw) : null,
            'club21' => $clubId === 21 ? self::buildClub21State($raw, $clbpara) : null,
            'club37' => $clubId === 37 ? self::buildClub37State($clbpara) : null,
            'mercenaries' => self::buildMercenaries($room, $raw, $clbpara),
            'clbparaFlags' => [
                'console' => !empty($clbpara['console']),
                'randver' => [
                    (int)($clbpara['randver1'] ?? 0),
                    (int)($clbpara['randver2'] ?? 0),
                    (int)($clbpara['randver3'] ?? 0),
                ],
                'hasMerc' => !empty($clbpara['skillpara']['c11_merc']['id']),
                'club20PocketLost' => $clubId === 20 && (
                    !empty($GLOBALS['clbstatusa'])
                    || (!empty($GLOBALS['player_actor']) && method_exists($GLOBALS['player_actor'], 'statusFlags') && $GLOBALS['player_actor']->statusFlags()->getClubStatusA())
                ),
            ],
            'death' => $death,
        ];
    }

    /**
     * @return array<string, mixed>
     */
    private static function buildActions(RoomContext $room, ?ActorState $actor, string $mode, ?ActionResult $result = null): array
    {
        $raw = $actor !== null ? $actor->toArray() : [];
        $pls = (int)($raw['pls'] ?? 0);
        $club = (int)($raw['club'] ?? 0);
        $hp = (int)($raw['hp'] ?? 0);
        $clbpara = self::decodeClbPara($raw['clbpara'] ?? []);
        $cmdHtml = $result !== null ? (string)($result->getCmdHtml() ?? '') : '';

        $mapinfo = $room->getMapInfo();
        $plsinfo = isset($mapinfo['plsinfo']) && is_array($mapinfo['plsinfo']) ? $mapinfo['plsinfo'] : [];
        $xyinfo = (isset($mapinfo['xyinfo']) && is_array($mapinfo['xyinfo']))
            ? $mapinfo['xyinfo']
            : (is_array($GLOBALS['xyinfo'] ?? null) ? $GLOBALS['xyinfo'] : []);
        $arealist = $room->getAreaList();
        $areanum = $room->getAreaNum();
        $areaadd = (int)$room->get('areaadd', 1);
        $hack = (bool)$room->getHack();

        $moveList = [];
        foreach ($plsinfo as $id => $label) {
            $idInt = (int)$id;
            $pos = array_search($idInt, $arealist, false);
            $isForbidden = !$hack && $pos !== false && $pos <= $areanum;
            if (!$isForbidden) {
                $moveList[] = [
                    'id' => $idInt,
                    'name' => self::stripHtmlInline((string)$label),
                    'xy' => isset($xyinfo[$idInt]) ? (string)$xyinfo[$idInt] : '',
                    'branch' => isset($mapinfo['branch'][$idInt]) ? (int)$mapinfo['branch'][$idInt] : 0,
                    'isNextForbidden' => !$hack && $pos !== false && $pos > $areanum && $pos <= ($areanum + $areaadd),
                ];
            }
        }

        $shops = is_array($GLOBALS['shops'] ?? null) ? $GLOBALS['shops'] : [];
        $hospitals = is_array($GLOBALS['hospitals'] ?? null) ? $GLOBALS['hospitals'] : [];
        $depots = is_array($GLOBALS['depots'] ?? null) ? $GLOBALS['depots'] : [];
        $artk = (string)($raw['artk'] ?? '');
        $arbsk = (string)($raw['arbsk'] ?? '');
        $canEbuy = function_exists('check_skill_unlock') && !empty($raw) ? !\check_skill_unlock('c11_ebuy', $raw) : false;

        $hasPendingItem = $hp > 0 && !empty($raw['itms0']);
        $bagFull = true;
        for ($i = 1; $i <= 6; $i++) {
            if (empty($raw['itms' . $i])) {
                $bagFull = false;
                break;
            }
        }
        $itemPrompt = null;
        if ($hasPendingItem) {
            if (strpos($cmdHtml, 'swapitm') !== false) {
                $itemPrompt = 'itemdrop0';
            } elseif (strpos($cmdHtml, 'name="merge1"') !== false && strpos($cmdHtml, 'name="merge2"') !== false) {
                $itemPrompt = 'itemmerge0';
            } else {
                $itemPrompt = 'itemfind';
            }
        }

        return [
            'mode' => $mode,
            'hasPendingItem' => $hasPendingItem,
            'bagFull' => $bagFull,
            'itemPrompt' => $itemPrompt,
            'mixChoices' => self::extractMixChoices($cmdHtml),
            'canMoveTo' => $moveList,
            'canShop' => in_array($pls, $shops, false) || $canEbuy,
            'canRestHospital' => in_array($pls, $hospitals, false),
            'canDepot' => in_array($pls, $depots, false),
            'canSong' => strpos($artk, 'ss') !== false,
            'canElectric' => $club === 7,
            'canPoison' => $club === 8,
            'canCraft' => $club !== 20,
            'canElementMix' => $club === 20,
            'canItemBag' => strpos($arbsk, '^') !== false && !empty($raw['arbs']) && !empty($raw['arbe']),
            'canConsole' => isset($clbpara['console']),
            'team' => [
                'inTeam' => !empty($raw['teamID']) && $room->getGameState() < 40,
                'teamId' => (string)($raw['teamID'] ?? ''),
                'teamSp' => (int)($GLOBALS['team_sp'] ?? 50),
                'teamJoinSp' => (int)($GLOBALS['teamj_sp'] ?? 50),
            ],
            'attackTypes' => self::buildAttackTypes($raw),
            'encounter' => self::buildEncounter($raw, $result),
            'shopCategories' => self::buildShopCategories(),
            'shopItems' => self::buildShopItems(),
            'depot' => self::buildDepotPanel($raw),
            'emixInfo' => $club === 20 ? self::buildEmixInfo() : null,
            'radar' => self::buildRadarData(),
            'consolePanel' => self::buildConsolePanel($room, $clbpara),
            'itemAction' => self::extractItemActionPrompt($cmdHtml, $mode),
        ];
    }

    /**
     * @param array<string, mixed> $rawActor
     * @return array<string, mixed>|null
     */
    private static function buildItemSlot(array $rawActor, string $slot, int $horizon): ?array
    {
        $view = new ItemSlotView($rawActor, $slot);
        $name = $view->getName();
        $sta = $view->getSta();
        $kind = $view->getKind();

        if ($name === '' && ($sta === 0 || $sta === '0' || $sta === '') && $kind === '') {
            return null;
        }

        $sk = $view->getSk();
        $typeLabel = function_exists('parse_kinfo_desc') ? self::stripHtmlInline((string)\parse_kinfo_desc($kind, $sk)) : $kind;
        $rawSkHtml = function_exists('parse_skinfo_desc') ? (string)\parse_skinfo_desc($sk, $kind, 1) : $sk;
        $skLabel = self::stripHtmlInline($rawSkHtml);
        $skTooltip = preg_match('/tooltip="([^"]*)"/s', $rawSkHtml, $mSk) ? self::stripHtmlInline($mSk[1]) : '';
        $displayName = function_exists('parse_nameinfo_desc') ? self::stripHtmlInline((string)\parse_nameinfo_desc($name, $horizon)) : $name;

        return [
            'slot' => $slot,
            'itm' => $name,
            'displayName' => $displayName,
            'itmk' => $kind,
            'typeLabel' => $typeLabel,
            'itme' => $view->getEff(),
            'itms' => $sta,
            'itmsk' => $sk,
            'skLabel' => $skLabel !== '--' ? $skLabel : '',
            'skTooltip' => $skTooltip,
        ];
    }

    /**
     * @param array<string, mixed> $raw
     * @return array<int, array<string, mixed>>
     */
    private static function buildSkillsList(array $raw, array $clbpara): array
    {
        $cskills = is_array($GLOBALS['cskills'] ?? null) ? $GLOBALS['cskills'] : [];
        if (empty($clbpara['skill']) || !is_array($clbpara['skill']) || empty($cskills)) {
            return [];
        }

        $out = [];
        $itemspkinfo = is_array($GLOBALS['itemspkinfo'] ?? null) ? $GLOBALS['itemspkinfo'] : [];
        $clubinfo = is_array($GLOBALS['clubinfo'] ?? null) ? $GLOBALS['clubinfo'] : [];
        foreach ($clbpara['skill'] as $skid) {
            if (!isset($cskills[$skid]) || !is_array($cskills[$skid])) {
                continue;
            }
            $def = $cskills[$skid];
            $desc = function_exists('parse_skilldesc') ? (string)\parse_skilldesc($skid, $raw) : '';
            $descPlain = self::stripHtmlInline($desc);
            if ($skid === 'c3_enchant' && function_exists('get_skillvars') && function_exists('get_skillpara')) {
                $exdmgarr = \get_skillvars('c3_enchant', 'exdmgarr');
                $exdmgdesc = \get_skillvars('c3_enchant', 'exdmgdesc');
                if (is_array($exdmgarr) && is_array($exdmgdesc)) {
                    $parts = [];
                    foreach ($exdmgdesc as $exk => $exLabel) {
                        $paraKey = $exdmgarr[$exk] ?? null;
                        $exVal = $paraKey !== null ? (int)\get_skillpara('c3_enchant', $paraKey, $clbpara) : 0;
                        $parts[] = self::stripHtmlInline((string)$exLabel) . ':+' . $exVal . '%';
                    }
                    if ($parts !== []) {
                        $descPlain = trim($descPlain . ' ' . implode(' ', $parts));
                    }
                }
            }
            $unlockFlag = function_exists('check_skill_unlock') ? \check_skill_unlock($skid, $raw) : 0;
            $unlockDesc = function_exists('parse_skilllockdesc') ? (string)\parse_skilllockdesc($skid, $unlockFlag) : '';
            $unlockAction = (is_string($unlockFlag) && ($unlockFlag === 'skillpara|c4_roar-active' || $unlockFlag === 'skillpara|c4_sniper-active'))
                ? 'actskill_' . $skid
                : null;
            $choiceOptions = null;
            $currentChoice = null;
            if (isset($def['choice']) && is_array($def['choice'])) {
                $rawChoice = $clbpara['skillpara'][$skid]['choice'] ?? null;
                $currentChoice = $rawChoice !== null ? (string)$rawChoice : null;
                $choiceOptions = [];
                foreach ($def['choice'] as $chVal) {
                    $chStr = (string)$chVal;
                    if ($skid === 'c1_veteran' || $skid === 'c21_creation') {
                        $chLabel = self::stripHtmlInline((string)($itemspkinfo[$chStr] ?? $chStr));
                    } elseif ($skid === 'c10_inspire') {
                        $chLabel = self::stripHtmlInline((string)($clubinfo[$chVal] ?? ($clubinfo[$chStr] ?? $chStr)));
                    } elseif ($skid === 'c5_focus') {
                        $focusMap = ['0' => '无效果', '1' => '遇敌率提高15%', '2' => '物品发现率提高15%'];
                        $chLabel = $focusMap[$chStr] ?? $chStr;
                    } else {
                        $chLabel = $chStr;
                    }
                    $choiceOptions[] = ['value' => $chStr, 'label' => $chLabel];
                }
            }
            $out[] = [
                'id' => (string)$skid,
                'name' => self::stripHtmlInline((string)($def['name'] ?? $skid)),
                'descPlain' => $descPlain,
                'unlocked' => !$unlockFlag,
                'unlockDesc' => self::stripHtmlInline($unlockDesc),
                'unlockAction' => $unlockAction,
                'lvl' => isset($def['maxlvl']) && function_exists('get_skilllvl') ? (int)\get_skilllvl($skid, $raw) : null,
                'maxlvl' => isset($def['maxlvl']) ? (int)$def['maxlvl'] : null,
                'cost' => $def['cost'] ?? null,
                'choice' => isset($def['choice']) && is_array($def['choice']) ? $def['choice'] : null,
                'currentChoice' => $currentChoice,
                'choiceOptions' => $choiceOptions,
                'numInput' => !empty($def['num_input']),
                'action' => isset($def['input']) ? self::stripHtmlInline((string)$def['input']) : '',
                'isEmptySlot' => !empty($def['is_empty_slot']),
                'isC37' => strpos((string)$skid, 'c37_sk_') === 0,
            ];
        }
        return $out;
    }

    /**
     * @param array<string, mixed> $raw
     * @return array<string, mixed>|null
     */
    private static function buildElements(array $raw): ?array
    {
        $elementsInfo = is_array($GLOBALS['elements_info'] ?? null) ? $GLOBALS['elements_info'] : [];
        if (empty($elementsInfo) || !function_exists('emix_calc_maxenum')) {
            return null;
        }
        $elements = [];
        for ($i = 0; $i <= 5; $i++) {
            $elements[] = [
                'index' => $i,
                'title' => (string)($elementsInfo[$i] ?? ('element' . $i)),
                'num' => (int)($raw['element' . $i] ?? 0),
            ];
        }
        return [
            'elements' => $elements,
            'max' => \emix_calc_maxenum(),
        ];
    }

    /**
     * @param array<string, mixed> $raw
     * @return array<int, array<string, string>>
     */
    private static function buildAttackTypes(array $raw): array
    {
        $wepk = (string)($raw['wepk'] ?? '');
        $weps = $raw['weps'] ?? 0;
        $nosta = (string)($GLOBALS['nosta'] ?? '∞');
        $attinfo = is_array($GLOBALS['attinfo'] ?? null) ? $GLOBALS['attinfo'] : [];

        $w1 = strlen($wepk) > 1 ? substr($wepk, 1, 1) : 'P';
        $w2 = strlen($wepk) > 2 ? substr($wepk, 2, 1) : '';
        if ($w2 === '' || is_numeric($w2)) {
            $w2 = '';
        }
        if (($w1 === 'G' || $w1 === 'J') && (string)$weps === $nosta) {
            $w1 = 'P';
        }
        $out = [[
            'id' => $w1,
            'name' => isset($attinfo[$w1]) ? (string)$attinfo[$w1] : $w1,
        ]];
        if ($w2 !== '') {
            $out[] = [
                'id' => $w2,
                'name' => isset($attinfo[$w2]) ? (string)$attinfo[$w2] : $w2,
            ];
        }
        return $out;
    }

    /**
     * @param array<string, mixed> $rawActor
     * @return array<string, mixed>|null
     */
    private static function buildEncounter(array $rawActor, ?ActionResult $result = null): ?array
    {
        $tdata = $GLOBALS['tdata'] ?? null;
        if (!is_array($tdata) || empty($tdata['name'])) {
            return null;
        }
        $action = (string)($rawActor['action'] ?? '');
        $battleTitle = (string)($GLOBALS['battle_title'] ?? '');
        $cmdHtml = $result !== null ? (string)($result->getCmdHtml() ?? '') : '';
        $club = (int)($rawActor['club'] ?? 0);

        $kind = 'enemy';
        if ($action === 'corpse' || $action === 'pacorpse' || $battleTitle === '发现尸体' || ((int)($tdata['hp'] ?? 1) <= 0)) {
            $kind = 'corpse';
        } elseif ($action === 'team' || $battleTitle === '发现队友') {
            $kind = 'teammate';
        } elseif ($action === 'neut') {
            $kind = 'neut';
        } elseif ($action === '' || ($cmdHtml !== '' && strpos($cmdHtml, 'value="revcombat"') === false && strpos($cmdHtml, 'value="back"') !== false)) {
            $kind = 'result';
        }

        $corpseItems = [];
        $corpseOptions = null;
        if ($kind === 'corpse') {
            foreach (['wep', 'wep2', 'arb', 'arh', 'ara', 'arf', 'art', 'itm0', 'itm1', 'itm2', 'itm3', 'itm4', 'itm5', 'itm6'] as $slot) {
                $slotData = self::buildItemSlot($tdata, $slot, (int)($tdata['horizon'] ?? 0));
                if ($slotData !== null) {
                    $corpseItems[] = $slotData;
                }
            }
            if (!empty($tdata['money'])) {
                $corpseItems[] = ['slot' => 'money', 'amount' => (int)$tdata['money']];
            }
            $noDestroyTypes = is_array($GLOBALS['no_destory_corpse_type'] ?? null) ? $GLOBALS['no_destory_corpse_type'] : [];
            $corpseOptions = [
                'allowDestroy' => $club !== 20 && !empty($GLOBALS['allow_destory_corpse']) && !in_array($tdata['type'] ?? 0, $noDestroyTypes, false),
                'club20Split' => $club === 20,
                'club20Zombie' => $club === 20 && function_exists('check_skill_unlock') && !\check_skill_unlock('c20_zombie', $rawActor),
                'canCstick' => !empty($GLOBALS['cstick_flag']),
                'canPickpocket' => !empty($GLOBALS['pickpocket_flag']),
                'canLootDepot' => !empty($GLOBALS['loot_depot_flag']),
            ];
        }

        $battleSkills = [];
        if ($kind === 'enemy' && !empty($GLOBALS['battle_skills']) && is_array($GLOBALS['battle_skills'])) {
            $cskills = is_array($GLOBALS['cskills'] ?? null) ? $GLOBALS['cskills'] : [];
            foreach ($GLOBALS['battle_skills'] as $row) {
                if (!is_array($row) || !isset($row[1])) {
                    continue;
                }
                $skId = (string)$row[1];
                $battleSkills[] = [
                    'id' => $skId,
                    'cmd' => 'bskill_' . $skId,
                    'name' => self::stripHtmlInline((string)($cskills[$skId]['name'] ?? $skId)),
                    'disabled' => !empty($row[0]),
                    'descPlain' => self::stripHtmlInline((string)($row[2] ?? '')),
                ];
            }
        }

        $actorClbpara = self::decodeClbPara($rawActor['clbpara'] ?? []);
        $tClbpara = self::decodeClbPara($tdata['clbpara'] ?? []);
        $enemySkills = [];
        if (!empty($tClbpara['skill']) && is_array($tClbpara['skill'])) {
            $cskills = is_array($GLOBALS['cskills'] ?? null) ? $GLOBALS['cskills'] : [];
            foreach ($tClbpara['skill'] as $tskid) {
                if (isset($cskills[$tskid]['name'])) {
                    $enemySkills[] = self::stripHtmlInline((string)$cskills[$tskid]['name']);
                }
            }
        }

        return [
            'kind' => $kind,
            'isChase' => in_array($action, ['chase', 'pchase', 'dfight', 'cover'], true),
            'pid' => (int)($tdata['pid'] ?? 0),
            'name' => (string)$tdata['name'],
            'type' => (int)($tdata['type'] ?? 0),
            'typeLabel' => self::stripHtmlInline((string)($tdata['typeinfo'] ?? '')),
            'lvl' => (int)($tdata['lvl'] ?? 0),
            'avatar' => (string)($tdata['iconImgB'] ?? ($tdata['iconImg'] ?? '')),
            'hpState' => self::stripHtmlInline((string)($tdata['hpstate'] ?? '')),
            'spState' => self::stripHtmlInline((string)($tdata['spstate'] ?? '')),
            'rageState' => self::stripHtmlInline((string)($tdata['ragestate'] ?? '')),
            'weapon' => self::stripHtmlInline((string)($tdata['wep_words'] ?? '')),
            'hurt' => self::stripHtmlInline((string)($tdata['infdata'] ?? '')),
            'tacLabel' => self::stripHtmlInline((string)($tdata['tacinfo'] ?? '')),
            'poseLabel' => self::stripHtmlInline((string)($tdata['poseinfo'] ?? '')),
            'battleTurns' => isset($actorClbpara['battle_turns']) ? (int)$actorClbpara['battle_turns'] : null,
            'battleTitle' => $battleTitle,
            'canSwapWeapon' => !empty($rawActor['wep2s']),
            'battleSkills' => $battleSkills,
            'enemySkills' => $enemySkills,
            'corpseItems' => $corpseItems,
            'corpseOptions' => $corpseOptions,
        ];
    }

    /**
     * @return array{mixmask: int, options: array<int, array{index: int, name: string}>}|null
     */
    private static function extractMixChoices(string $cmdHtml): ?array
    {
        if ($cmdHtml === '' || strpos($cmdHtml, 'id="itemselect"') === false) {
            return null;
        }
        $mixmask = 0;
        if (preg_match('/id=["\']mixmask["\'][^>]*value=["\'](\d+)["\']/i', $cmdHtml, $mMask)) {
            $mixmask = (int)$mMask[1];
        }
        $options = [];
        if (preg_match_all('/value=["\']([^"\']+)["\'][^>]*itemselect[^0-9]+(\d+)/is', $cmdHtml, $mOpts, PREG_SET_ORDER)) {
            foreach ($mOpts as $opt) {
                $options[] = [
                    'index' => (int)$opt[2],
                    'name' => self::stripHtmlInline($opt[1]),
                ];
            }
        }
        return $options !== [] ? ['mixmask' => $mixmask, 'options' => $options] : null;
    }

    /**
     * @param array<string, mixed> $raw
     */
    private static function canMergeFoundItem(array $raw): bool
    {
        $itmk0 = (string)($raw['itmk0'] ?? '');
        $itms0 = (string)($raw['itms0'] ?? '');
        $nosta = (string)($GLOBALS['nosta'] ?? '∞');
        if ($itms0 === '' || $itms0 === '0' || $itms0 === $nosta) {
            return false;
        }
        if (preg_match('/^(WC|WD|WF|Y|B|C|TN|GB|M|V)/', $itmk0)) {
            $itm0 = (string)($raw['itm0'] ?? '');
            $itme0 = $raw['itme0'] ?? '';
            $itmsk0 = (string)($raw['itmsk0'] ?? '');
            if ($itm0 === (string)($raw['wep'] ?? '') && $itmk0 === (string)($raw['wepk'] ?? '') && $itme0 == ($raw['wepe'] ?? '') && $itmsk0 === (string)($raw['wepsk'] ?? '')) {
                return true;
            }
            for ($i = 1; $i <= 6; $i++) {
                if (!empty($raw['itms' . $i]) && $itm0 === (string)($raw['itm' . $i] ?? '') && $itmk0 === (string)($raw['itmk' . $i] ?? '') && $itme0 == ($raw['itme' . $i] ?? '') && $itmsk0 === (string)($raw['itmsk' . $i] ?? '')) {
                    return true;
                }
            }
            return false;
        }
        return (bool)preg_match('/^H|^P/', $itmk0);
    }

    /**
     * @param array<string, mixed> $raw
     * @return array<int, string>
     */
    private static function findMergeTargets(array $raw): array
    {
        $itm0 = (string)($raw['itm0'] ?? '');
        $itme0 = $raw['itme0'] ?? '';
        $targets = [];
        for ($i = 1; $i <= 6; $i++) {
            if (!empty($raw['itms' . $i]) && $itm0 === (string)($raw['itm' . $i] ?? '') && $itme0 == ($raw['itme' . $i] ?? '') && preg_match('/^(H|P)/', (string)($raw['itmk' . $i] ?? ''))) {
                $targets[] = 'itm' . $i;
            }
        }
        return $targets;
    }

    /**
     * @return array<string, mixed>
     */
    private static function buildUiHints(RoomContext $room, ?ActorState $actor, ?ActionResult $result, string $mode, string $mainTpl): array
    {
        $mapinfo = $room->getMapInfo();
        $hplsinfo = $room->get('hplsinfo', []);
        $raw = $actor !== null ? $actor->toArray() : [];
        $pls = (int)($raw['pls'] ?? 0);
        $pgroup = (int)($raw['pgroup'] ?? 0);

        $dialogueId = (string)($result !== null ? ($result->getDialogueId() ?? '') : ($GLOBALS['dialogue_id'] ?? ''));
        $openDialog = (string)($result !== null ? ($result->getOpenDialog() ?? '') : ($GLOBALS['opendialog'] ?? ''));

        return [
            'mode' => $mode,
            'mainTemplate' => $mainTpl,
            'timerMs' => $result !== null ? $result->getTimerMs() : null,
            'openDialog' => $openDialog !== '' ? $openDialog : null,
            'dialogueId' => $dialogueId !== '' ? $dialogueId : null,
            'dialogue' => self::buildDialoguePayload($dialogueId, $openDialog),
            'redirectUrl' => $result !== null ? $result->getRedirectUrl() : ($GLOBALS['url'] ?? null),
            'bgPls' => $result !== null && $result->getBgPls() !== null
                ? $result->getBgPls()
                : (isset($mapinfo['bg'][$pls]) ? (int)$mapinfo['bg'][$pls] : $pls),
            'plsLabel' => $result !== null && $result->getPlsLabel() !== ''
                ? self::stripHtmlInline($result->getPlsLabel())
                : self::stripHtmlInline(self::resolvePlaceName($mapinfo, is_array($hplsinfo) ? $hplsinfo : [], $pls, $pgroup)),
            'aliveNum' => $result !== null ? $result->getAliveNum() : (int)$room->get('alivenum', 0),
            'teamId' => $result !== null ? $result->getTeamId() : (string)($raw['teamID'] ?? ''),
            'digest' => JsonProtocolAdapter::computeStateDigest($room, $actor),
        ];
    }

    /**
     * @return array<int, array<string, mixed>>
     */
    private static function buildSmeoList(array $clbpara, RoomContext $room): array
    {
        if (empty($clbpara['smeo']) || !is_array($clbpara['smeo'])) {
            return [];
        }
        $mapinfo = $room->getMapInfo();
        $plsinfo = isset($mapinfo['plsinfo']) && is_array($mapinfo['plsinfo']) ? $mapinfo['plsinfo'] : [];
        $out = [];
        foreach ($clbpara['smeo'] as $idx => $entry) {
            if (!is_array($entry)) {
                continue;
            }
            $plsId = (int)($entry[3] ?? 0);
            $out[] = [
                'idx' => $idx,
                'id' => (int)($entry[0] ?? 0),
                'kind' => (string)($entry[1] ?? ''),
                'name' => self::stripHtmlInline((string)($entry[2] ?? '')),
                'pls' => $plsId,
                'plsName' => self::stripHtmlInline((string)($plsinfo[$plsId] ?? '')),
            ];
        }
        return $out;
    }

    /**
     * @param array<string, mixed> $raw
     * @return array<string, mixed>|null
     */
    private static function safeQueueInfo(array $raw): ?array
    {
        try {
            $tmp = $raw;
            $info = \get_queue_info($tmp);
            if (!is_array($info)) {
                return null;
            }
            return [
                'forward' => isset($info['forward']) && $info['forward'] !== null ? self::stripHtmlInline((string)$info['forward']) : null,
                'backward' => isset($info['backward']) && $info['backward'] !== null ? self::stripHtmlInline((string)$info['backward']) : null,
            ];
        } catch (\Throwable $e) {
            return null;
        }
    }

    /**
     * @param array<string, mixed> $raw
     * @return array<string, mixed>
     */
    private static function buildClub21State(array $raw, array $clbpara): array
    {
        $eggs = [];
        for ($i = 1; $i <= 6; $i++) {
            if (strpos((string)($raw['itmk' . $i] ?? ''), '🥚') === 0) {
                $eggs[] = ['slot' => 'itm' . $i, 'index' => $i, 'itm' => (string)($raw['itm' . $i] ?? '')];
            }
        }
        return [
            'eggs' => $eggs,
            'consumedTraits' => (int)($clbpara['c21_consumed'] ?? 0),
        ];
    }

    /**
     * @return array<string, mixed>
     */
    private static function buildClub37State(array $clbpara): array
    {
        $slots = [];
        if (!empty($clbpara['c37_skills']) && is_array($clbpara['c37_skills'])) {
            foreach ($clbpara['c37_skills'] as $slotKey => $def) {
                $slots[] = [
                    'slotKey' => (string)$slotKey,
                    'empty' => empty($def),
                    'name' => is_array($def) ? self::stripHtmlInline((string)($def['name'] ?? $slotKey)) : (string)$slotKey,
                ];
            }
        }
        return ['slots' => $slots];
    }

    /**
     * @param array<string, mixed> $raw
     * @return array<int, array<string, mixed>>
     */
    private static function buildMercenaries(RoomContext $room, array $raw, array $clbpara): array
    {
        $mercIds = $clbpara['skillpara']['c11_merc']['id'] ?? null;
        if (!is_array($mercIds) || $mercIds === [] || !function_exists('fetch_playerdata_by_pid')) {
            return [];
        }
        $db = $GLOBALS['db'] ?? $room->get('db');
        if ($db === null) {
            return [];
        }
        $mapinfo = $room->getMapInfo();
        $plsinfo = isset($mapinfo['plsinfo']) && is_array($mapinfo['plsinfo']) ? $mapinfo['plsinfo'] : [];
        $movep = function_exists('get_skillvars') ? (int)\get_skillvars('c11_merc', 'movep') : 2;
        $atkp = function_exists('get_skillvars') ? (int)\get_skillvars('c11_merc', 'atkp') : 10;
        $mst = function_exists('get_skillvars') ? (int)\get_skillvars('c11_merc', 'mst') : 25;
        $actorPls = (int)($raw['pls'] ?? 0);

        $out = [];
        foreach ($mercIds as $mkey => $mid) {
            $merc = \fetch_playerdata_by_pid((int)$mid);
            if (!is_array($merc) || empty($merc['pid'])) {
                continue;
            }
            $mercClb = self::decodeClbPara($merc['clbpara'] ?? []);
            $paid = (int)($clbpara['skillpara']['c11_merc']['paid'][$mkey] ?? 0);
            $mms = (int)($clbpara['skillpara']['c11_merc']['mms'][$mkey] ?? 0);
            $leave = !empty($clbpara['skillpara']['c11_merc']['leave'][$mkey]);
            $mercPls = (int)($merc['pls'] ?? 0);
            $mercHp = (int)($merc['hp'] ?? 0);
            $mercMhp = (int)($merc['mhp'] ?? 0);
            $hpState = function_exists('init_single_hp_states')
                ? self::stripHtmlInline((string)\init_single_hp_states($merc))
                : "{$mercHp} / {$mercMhp}";
            $friendship = function_exists('init_friedship_states')
                ? self::stripHtmlInline((string)\init_friedship_states($raw, 'c11_merc', $mkey))
                : '';

            $out[] = [
                'mkey' => is_int($mkey) || ctype_digit((string)$mkey) ? (int)$mkey : (string)$mkey,
                'pid' => (int)$merc['pid'],
                'name' => self::stripHtmlInline((string)($merc['name'] ?? '')),
                'icon' => 'n_' . (int)($merc['icon'] ?? 0) . '.gif',
                'hp' => $mercHp,
                'mhp' => $mercMhp,
                'hpState' => $hpState,
                'friendship' => $friendship,
                'pls' => $mercPls,
                'plsName' => self::stripHtmlInline((string)($plsinfo[$mercPls] ?? '')),
                'canCover' => $mercPls === $actorPls,
                'paid' => $paid,
                'movePaid' => $paid * $movep,
                'atkPaid' => $paid * $atkp,
                'nextPaid' => max(0, $mst - $mms),
                'canChase' => !empty($mercClb['mercchase']),
                'leaveDesc' => $leave ? '离开战场' : '留在原地',
            ];
        }
        return $out;
    }

    /**
     * @return array<string, mixed>|null
     */
    private static function buildConsolePanel(RoomContext $room, array $clbpara): ?array
    {
        if (!isset($clbpara['console'])) {
            return null;
        }
        $gamevars = $room->get('gamevars', is_array($GLOBALS['gamevars'] ?? null) ? $GLOBALS['gamevars'] : []);
        if (!is_array($gamevars)) {
            $gamevars = [];
        }
        return [
            'api' => (int)($gamevars['api'] ?? 0),
            'apis' => (int)($gamevars['apis'] ?? 0),
            'noButton' => isset($clbpara['nobutton']),
            'canSearch' => isset($gamevars['apis']),
            'weather' => $room->getWeather(),
        ];
    }

    /**
     * @return array{kind: string, sourceSlot: int}|null
     */
    private static function extractItemActionPrompt(string $cmdHtml, string $mode): ?array
    {
        if ($cmdHtml !== '' && preg_match('/name=["\']usemode["\'][^>]*value=["\'](poison|nametag|supernametag)["\']/i', $cmdHtml, $m)) {
            $kind = strtolower($m[1]);
            $slot = 0;
            if ($kind === 'poison' && preg_match('/name=["\']itmp["\'][^>]*value=["\'](\d+)["\']/i', $cmdHtml, $sm)) {
                $slot = (int)$sm[1];
            } elseif (($kind === 'nametag' || $kind === 'supernametag') && preg_match('/name=["\']ntitm["\'][^>]*value=["\'](\d+)["\']/i', $cmdHtml, $sm)) {
                $slot = (int)$sm[1];
            }
            return ['kind' => $kind, 'sourceSlot' => $slot];
        }
        if ($mode === 'deathnote') {
            $slot = (int)($GLOBALS['item'] ?? 0);
            if ($slot <= 0 && $cmdHtml !== '' && preg_match('/name=["\']item["\'][^>]*value=["\'](\d+)["\']/i', $cmdHtml, $dm)) {
                $slot = (int)$dm[1];
            }
            return ['kind' => 'deathnote', 'sourceSlot' => $slot];
        }
        if ($mode === 'oneonone') {
            return ['kind' => 'oneonone', 'sourceSlot' => 0];
        }
        return null;
    }

    /**
     * @return array<int, array{id: int, label: string}>
     */
    private static function buildShopCategories(): array
    {
        $iteminfo = is_array($GLOBALS['iteminfo'] ?? null) ? $GLOBALS['iteminfo'] : [];
        $wp = (string)($iteminfo['WP'] ?? '殴系兵器');
        $wk = (string)($iteminfo['WK'] ?? '斩系兵器');
        $wg = (string)($iteminfo['WG'] ?? '远程兵器');
        $wc = (string)($iteminfo['WC'] ?? '投系兵器');
        $wd = (string)($iteminfo['WD'] ?? '爆系兵器');
        $wf = (string)($iteminfo['WF'] ?? '灵系兵器');

        $cats = [
            1 => '补给品', 2 => '药剂', 3 => $wp, 4 => $wk, 5 => $wg,
            6 => $wc, 7 => $wd, 8 => $wf . '材料', 9 => '防具', 10 => '书籍',
            11 => '电子装备', 20 => '弹药和箭矢', 12 => '杂物', 17 => '限量福袋',
            13 => '埃克法轻工特供武器', 14 => '林苍月的提示', 15 => 'Key社纪念品专卖',
            16 => 'NPC解锁钥匙', 18 => '上级者向物品',
        ];
        $out = [];
        foreach ($cats as $id => $label) {
            $out[] = ['id' => (int)$id, 'label' => self::stripHtmlInline((string)$label)];
        }
        return $out;
    }

    /**
     * @return array<int, array<string, mixed>>
     */
    private static function buildShopItems(): array
    {
        if (empty($GLOBALS['itemdata']) || !is_array($GLOBALS['itemdata'])) {
            return [];
        }
        $out = [];
        foreach ($GLOBALS['itemdata'] as $row) {
            if (!is_array($row)) {
                continue;
            }
            $out[] = [
                'sid' => (int)($row['sid'] ?? 0),
                'kind' => (int)($row['kind'] ?? 0),
                'num' => (int)($row['num'] ?? 0),
                'price' => (int)($row['price'] ?? 0),
                'area' => (int)($row['area'] ?? 0),
                'item' => self::stripHtmlInline((string)($row['item'] ?? '')),
                'itmk' => (string)($row['itmk'] ?? ''),
                'typeLabel' => self::stripHtmlInline((string)($row['itmk_words'] ?? '')),
                'itme' => (int)($row['itme'] ?? 0),
                'itms' => (string)($row['itms'] ?? '0'),
                'skLabel' => self::stripHtmlInline((string)($row['itmsk_words'] ?? '')),
            ];
        }
        return $out;
    }

    /**
     * @param array<string, mixed> $raw
     * @return array<string, mixed>|null
     */
    private static function buildDepotPanel(array $raw): ?array
    {
        if (!isset($GLOBALS['saveitem_list']) || !is_array($GLOBALS['saveitem_list'])) {
            return null;
        }
        $items = [];
        foreach ($GLOBALS['saveitem_list'] as $row) {
            if (!is_array($row)) {
                continue;
            }
            $items[] = [
                'iid' => (int)($row['iid'] ?? 0),
                'itm' => self::stripHtmlInline((string)($row['itm'] ?? '')),
                'itmk' => (string)($row['itmk'] ?? ''),
                'itme' => (int)($row['itme'] ?? 0),
                'itms' => (string)($row['itms'] ?? '0'),
                'itmsk' => (string)($row['itmsk'] ?? ''),
            ];
        }
        return [
            'items' => $items,
            'maxNum' => (int)($GLOBALS['max_saveitem_num'] ?? 6),
            'saveCost' => (int)($GLOBALS['saveitem_cost'] ?? 20),
            'loadCost' => (int)($GLOBALS['loaditem_cost'] ?? 220),
            'money' => (int)($raw['money'] ?? 0),
        ];
    }

    /**
     * @return array<string, mixed>
     */
    private static function buildEmixInfo(): array
    {
        return [
            'emax' => (int)($GLOBALS['emax'] ?? 100),
            'elementsInfo' => is_array($GLOBALS['elements_info'] ?? null) ? array_values(array_map([self::class, 'stripHtmlInline'], $GLOBALS['elements_info'])) : [],
        ];
    }

    /**
     * @return array<string, mixed>|null
     */
    private static function buildRadarData(): ?array
    {
        $rawHtml = $GLOBALS['radarscreen'] ?? null;
        if (!is_string($rawHtml) || $rawHtml === '') {
            return null;
        }
        $rows = [];
        if (preg_match_all('/<tr[^>]*>(.*?)<\/tr>/is', $rawHtml, $trMatches)) {
            foreach ($trMatches[1] as $trHtml) {
                $cells = [];
                if (preg_match_all('/<td[^>]*>(.*?)<\/td>/is', $trHtml, $tdMatches)) {
                    foreach ($tdMatches[1] as $cellHtml) {
                        $cells[] = self::stripHtmlInline($cellHtml);
                    }
                }
                if ($cells !== []) {
                    $rows[] = $cells;
                }
            }
        }
        return [
            'headers' => $rows[0] ?? [],
            'rows' => array_slice($rows, 1),
        ];
    }

    /**
     * @return array<string, mixed>|null
     */
    private static function buildDialoguePayload(?string $dialogueId, ?string $openDialog): ?array
    {
        $dialogueId = (string)($dialogueId ?? '');
        $openDialog = (string)($openDialog ?? '');
        if ($dialogueId === '' && $openDialog === '') {
            return null;
        }
        $dialogues = is_array($GLOBALS['dialogues'] ?? null) ? $GLOBALS['dialogues'] : [];
        $dialogueIcons = is_array($GLOBALS['dialogue_icon'] ?? null) ? $GLOBALS['dialogue_icon'] : [];
        $pages = [];

        if ($openDialog === 'opening' && $dialogueId === '') {
            foreach (self::loadOpeningStoryPages() as $idx => $rawHtml) {
                $pages[] = [
                    'index' => (int)$idx,
                    'lines' => self::stripHtmlToLines($rawHtml),
                    'blocks' => self::parseStoryHtmlToBlocks($rawHtml),
                    'icon' => null,
                ];
            }
        } elseif ($dialogueId !== '' && isset($dialogues[$dialogueId]) && is_array($dialogues[$dialogueId])) {
            foreach ($dialogues[$dialogueId] as $k => $rawPage) {
                $rawStr = (string)$rawPage;
                $pages[] = [
                    'index' => (int)$k,
                    'lines' => self::stripHtmlToLines($rawStr),
                    'blocks' => self::parseStoryHtmlToBlocks($rawStr),
                    'icon' => isset($dialogueIcons[$dialogueId][$k]) ? (string)$dialogueIcons[$dialogueId][$k] : null,
                ];
            }
        }
        return [
            'id' => $dialogueId !== '' ? $dialogueId : $openDialog,
            'openDialog' => $openDialog !== '' ? $openDialog : null,
            'pages' => $pages,
        ];
    }

    /**
     * Load `/div#op_sht_*` story slides from `templates/default/opening_story.htm`.
     *
     * @return array<int, string>
     */
    private static function loadOpeningStoryPages(): array
    {
        $root = defined('GAME_ROOT') ? rtrim((string)GAME_ROOT, '/\\') . '/' : dirname(__DIR__, 3) . '/';
        $path = $root . 'templates/default/opening_story.htm';
        if (!is_file($path)) {
            return [];
        }
        $src = (string)file_get_contents($path);
        $gametype = (int)($GLOBALS['gametype'] ?? 0);
        // Select standard branch when `$gametype` matches `(0==$gametype || 4==$gametype || 18==$gametype)`
        $useStandard = in_array($gametype, [0, 4, 18], true);
        if ($useStandard && preg_match('/<!--\{if\s+0==\$gametype.*?\}-->(.*?)<!--\{else\}-->/is', $src, $sec)) {
            $branchHtml = $sec[1];
        } elseif (preg_match('/<!--\{else\}-->(.*?)<!--\{\/if\}-->/is', $src, $secElse)) {
            $branchHtml = $secElse[1];
        } else {
            $branchHtml = $src;
        }

        $pages = [];
        if (preg_match_all('/<div\s+id=["\']op_sht_(\d+)["\'][^>]*>(.*?)<\/div>/is', $branchHtml, $matches, PREG_SET_ORDER)) {
            foreach ($matches as $m) {
                $pages[(int)$m[1]] = trim($m[2]);
            }
            ksort($pages, SORT_NUMERIC);
        }
        return $pages;
    }

    /**
     * Convert story HTML into structured, HTML-tag-free display blocks (`image` | `line` with styled runs)
     * so pure-JSON `viewModel` stays 100% free of raw HTML tags while preserving classic `/div` story formatting.
     *
     * @return array<int, array<string, mixed>>
     */
    private static function parseStoryHtmlToBlocks(string $html): array
    {
        if (trim($html) === '' || !class_exists(\DOMDocument::class)) {
            $lines = self::stripHtmlToLines($html);
            return array_map(static fn (string $line): array => [
                'kind' => 'line',
                'runs' => [['text' => $line]],
            ], $lines);
        }

        $doc = new \DOMDocument('1.0', 'UTF-8');
        $prev = libxml_use_internal_errors(true);
        $wrapped = '<!DOCTYPE html><html><head><meta charset="UTF-8"></head><body><div>' . $html . '</div></body></html>';
        $loaded = @$doc->loadHTML('<?xml encoding="UTF-8">' . $wrapped, LIBXML_HTML_NOIMPLIED | LIBXML_HTML_NODEFDTD);
        libxml_clear_errors();
        libxml_use_internal_errors($prev);

        if (!$loaded) {
            return array_map(static fn (string $line): array => [
                'kind' => 'line',
                'runs' => [['text' => $line]],
            ], self::stripHtmlToLines($html));
        }

        $blocks = [];
        $currentRuns = [];
        $flushLine = static function () use (&$blocks, &$currentRuns): void {
            // Trim trailing spaces when empty; push blank spacer if explicit break
            $hasContent = false;
            foreach ($currentRuns as $r) {
                if (trim((string)$r['text']) !== '') {
                    $hasContent = true;
                    break;
                }
            }
            if ($hasContent) {
                $blocks[] = ['kind' => 'line', 'runs' => $currentRuns];
            } elseif (!empty($blocks) && ($blocks[count($blocks) - 1]['kind'] ?? '') !== 'spacer') {
                $blocks[] = ['kind' => 'spacer'];
            }
            $currentRuns = [];
        };

        $walk = null;
        $walk = static function (\DOMNode $node, array $ctx) use (&$walk, &$blocks, &$currentRuns, $flushLine): void {
            if ($node instanceof \DOMText) {
                $text = str_replace(["\r", "\n", "\t"], ' ', $node->nodeValue ?? '');
                $text = preg_replace('/ {2,}/', ' ', $text) ?? $text;
                if ($text !== '' && trim($text) !== '') {
                    $run = ['text' => html_entity_decode($text, ENT_QUOTES | ENT_HTML5, 'UTF-8')];
                    if ($ctx['className'] !== '') {
                        $run['className'] = $ctx['className'];
                    }
                    if (!empty($ctx['bold'])) {
                        $run['bold'] = true;
                    }
                    if (!empty($ctx['isHero'])) {
                        $run['heroTitle'] = true;
                    }
                    $currentRuns[] = $run;
                }
                return;
            }
            if (!($node instanceof \DOMElement)) {
                return;
            }

            $tag = strtolower($node->tagName);
            if ($tag === 'script' || $tag === 'style') {
                return;
            }
            if ($tag === 'br') {
                $flushLine();
                return;
            }
            if ($tag === 'img') {
                $flushLine();
                $src = trim((string)$node->getAttribute('src'));
                $src = ltrim(preg_replace('#^\./#', '', $src) ?? $src, '/');
                if ($src !== '') {
                    $blocks[] = [
                        'kind' => 'image',
                        'src' => $src,
                        'style' => trim((string)$node->getAttribute('style')),
                    ];
                }
                return;
            }
            if ($tag === 'ruby') {
                $base = '';
                $rt = '';
                foreach ($node->childNodes as $child) {
                    if ($child instanceof \DOMElement && strtolower($child->tagName) === 'rt') {
                        $rt .= trim($child->textContent);
                    } else {
                        $base .= $child->textContent;
                    }
                }
                $run = ['text' => trim($base)];
                if ($rt !== '') {
                    $run['ruby'] = $rt;
                }
                if ($ctx['className'] !== '') {
                    $run['className'] = $ctx['className'];
                }
                if (!empty($ctx['bold'])) {
                    $run['bold'] = true;
                }
                $currentRuns[] = $run;
                return;
            }

            $nextCtx = $ctx;
            $cls = trim((string)$node->getAttribute('class'));
            if ($cls !== '') {
                $nextCtx['className'] = trim($nextCtx['className'] . ' ' . $cls);
            }
            if ($tag === 'b' || $tag === 'strong' || strpos(' ' . $cls . ' ', ' b ') !== false) {
                $nextCtx['bold'] = true;
            }
            if ($node->getAttribute('id') === 'br') {
                $nextCtx['isHero'] = true;
            }

            foreach ($node->childNodes as $child) {
                $walk($child, $nextCtx);
            }
        };

        $bodyList = $doc->getElementsByTagName('body');
        $bodyNode = $bodyList->length > 0 ? $bodyList->item(0) : null;
        if ($bodyNode !== null && $bodyNode->firstChild !== null) {
            foreach ($bodyNode->firstChild->childNodes as $child) {
                $walk($child, ['className' => '', 'bold' => false, 'isHero' => false]);
            }
        }
        $flushLine();

        while (!empty($blocks) && ($blocks[count($blocks) - 1]['kind'] ?? '') === 'spacer') {
            array_pop($blocks);
        }
        return $blocks;
    }

    /**
     * @param array<string, mixed> $mapinfo
     * @param array<int|string, mixed> $hplsinfo
     */
    private static function resolvePlaceName(array $mapinfo, array $hplsinfo, int $pls, int $pgroup): string
    {
        if (!isset($mapinfo['plsinfo'][$pls]) && isset($hplsinfo[$pgroup][$pls])) {
            return (string)$hplsinfo[$pgroup][$pls];
        }
        return isset($mapinfo['plsinfo'][$pls]) ? (string)$mapinfo['plsinfo'][$pls] : '';
    }

    /**
     * @param mixed $raw
     * @return array<string, mixed>
     */
    private static function decodeClbPara($raw): array
    {
        if (is_array($raw)) {
            return $raw;
        }
        if (is_string($raw) && $raw !== '') {
            $decoded = json_decode($raw, true);
            if (is_array($decoded)) {
                return $decoded;
            }
        }
        return [];
    }
}
