<?php

namespace NMForce\PHPDTS\Engine\Battle;

use NMForce\PHPDTS\Engine\Adapter\JsonProtocolAdapter;
use NMForce\PHPDTS\Engine\Adapter\LegacyHtmlAdapter;
use NMForce\PHPDTS\Engine\Bridge\LegacyBridge;
use NMForce\PHPDTS\Engine\Kernel\GameKernel;
use NMForce\PHPDTS\Engine\State\RoomContext;

/**
 * Isolated helper executing command_runner.inc.php inside a global-aliased scope
 * so legacy `$GLOBALS[...]` and top-level variable mutations stay reference-linked
 * exactly as in HTTP `command.php`, while completely preventing accidental exits
 * or unbuffered stdout leaks inside long-lived WebSocket worker loops.
 *
 * @internal
 */
function command_runner_exec_global(string $__runnerFile): void
{
    $__superGlobals = array(
        'GLOBALS' => true,
        '_GET' => true,
        '_POST' => true,
        '_COOKIE' => true,
        '_FILES' => true,
        '_ENV' => true,
        '_REQUEST' => true,
        '_SERVER' => true,
        'argv' => true,
        'argc' => true,
        'HTTP_RAW_POST_DATA' => true,
        '__runnerFile' => true,
        '__superGlobals' => true,
        '__globalKeys' => true,
        '__gKey' => true,
    );

    $__globalKeys = array_keys($GLOBALS);
    foreach ($__globalKeys as $__gKey) {
        if (!is_string($__gKey) || isset($__superGlobals[$__gKey])) {
            continue;
        }
        if (preg_match('/^[a-zA-Z_\x80-\xff][a-zA-Z0-9_\x80-\xff]*$/', $__gKey)) {
            global ${$__gKey};
        }
    }
    unset($__globalKeys, $__gKey, $__superGlobals);

    require $__runnerFile;
}

/**
 * In-memory command execution engine wrapping legacy `command_runner.inc.php` (M4.2).
 *
 * Replaces per-request HTTP PHP + MySQL round-trips for WebSocket-connected
 * players: binds RoomContext + InMemoryDbDriver to legacy globals, runs the
 * shared command dispatcher inside output-buffer isolation, and emits the
 * exact `$gamedata` payload expected by the frontend (`postCmd` / `showData`).
 */
class BattleActionRunner
{
    /** @var string */
    private $gameRoot;

    /** @var bool */
    private $bootstrapped = false;

    /** @var string */
    private $lastConfigSignature = '';

    /** @var array<int, RoomContext> */
    private $roomContexts = array();

    /** @var array<string, bool> */
    private static $protectedKeys = array(
        'GLOBALS' => true,
        '_GET' => true,
        '_POST' => true,
        '_COOKIE' => true,
        '_FILES' => true,
        '_ENV' => true,
        '_REQUEST' => true,
        '_SERVER' => true,
        'argv' => true,
        'argc' => true,
        'db' => true,
        'realDb' => true,
        'pdata' => true,
        'edata' => true,
        'pid' => true,
        'cuser' => true,
        'cpass' => true,
        'groomid' => true,
        'gamecfg' => true,
        'room_resource_id' => true,
        'gtablepre' => true,
        'tablepre' => true,
        'room_ctx' => true,
        'player_actor' => true,
        'gamedata' => true,
        'action_result' => true,
        'now' => true,
        'sec' => true,
        'min' => true,
        'hour' => true,
        'day' => true,
        'month' => true,
        'year' => true,
        'wday' => true,
        'gamenum' => true,
        'gamestate' => true,
        'arealist' => true,
        'areanum' => true,
        'areatime' => true,
        'areawarn' => true,
        'validnum' => true,
        'alivenum' => true,
        'deathnum' => true,
        'afktime' => true,
        'optime' => true,
        'weather' => true,
        'hack' => true,
        'combonum' => true,
        'gamevars' => true,
        'mapinfo' => true,
        'plsinfo' => true,
        'hplsinfo' => true,
        'xyinfo' => true,
        'iteminfo' => true,
        'cskills' => true,
        'wthinfo' => true,
        'sexinfo' => true,
        'stateinfo' => true,
        'dinfo' => true,
        'chatinfo' => true,
        'inf_sp' => true,
        'language' => true,
    );

    public function __construct(string $gameRoot = '')
    {
        if ($gameRoot !== '') {
            $this->gameRoot = rtrim(str_replace('\\', '/', $gameRoot), '/') . '/';
        } elseif (defined('GAME_ROOT')) {
            $this->gameRoot = GAME_ROOT;
        } else {
            $this->gameRoot = dirname(__DIR__, 3) . '/';
        }
    }

    /**
     * Execute one player command inside an in-memory RoomInstance.
     *
     * @param RoomInstance     $room
     * @param InMemoryDbDriver $dbDriver
     * @param string           $playerName
     * @param array            $params
     * @param array            $options Optional overrides ('now', 'requestId')
     * @return array Structured execution outcome including 'gamedata', 'digest', 'metrics'
     */
    public function execute(
        RoomInstance $room,
        InMemoryDbDriver $dbDriver,
        string $playerName,
        array $params,
        array $options = array()
    ): array {
        $startedAt = microtime(true);
        $this->ensureLegacyBootstrapped();

        $dbDriver->resetMetrics();
        $kernel = GameKernel::instance();
        $kernel->events()->clear();

        $roomId = $room->getRoomId();
        $gameCfg = $room->getGameCfg();
        $roomResourceId = $room->getRoomResourceId();

        $roomCtx = $this->getOrCreateRoomContext($room);
        $prevGlobalDb = isset($GLOBALS['db']) ? $GLOBALS['db'] : null;
        $prevRoomDb = $roomCtx->get('db');
        $prevPost = $_POST;
        $prevRequest = $_REQUEST;

        $injectedGlobalKeys = array();
        $extractedPdataKeys = array();
        $obBaseLevel = ob_get_level();

        try {
            $moveut = isset($GLOBALS['moveut']) ? (int)$GLOBALS['moveut'] : 0;
            $moveutmin = isset($GLOBALS['moveutmin']) ? (int)$GLOBALS['moveutmin'] : 0;
            $now = isset($options['now']) ? (int)$options['now'] : (time() + $moveut * 3600 + $moveutmin * 60);
            list($sec, $min, $hour, $day, $month, $year, $wday) = explode(',', date('s,i,H,j,n,Y,w', $now));

            $GLOBALS['now'] = $now;
            $GLOBALS['sec'] = $sec;
            $GLOBALS['min'] = $min;
            $GLOBALS['hour'] = $hour;
            $GLOBALS['day'] = $day;
            $GLOBALS['month'] = $month;
            $GLOBALS['year'] = $year;
            $GLOBALS['wday'] = $wday;

            $GLOBALS['db'] = $dbDriver;
            $GLOBALS['gtablepre'] = $room->getGlobalTablePrefix();
            $GLOBALS['tablepre'] = $room->getTablePrefix();
            $GLOBALS['groomid'] = $roomId;
            $GLOBALS['gamecfg'] = $gameCfg;
            $GLOBALS['room_resource_id'] = $roomResourceId;
            $GLOBALS['room_ctx'] = $roomCtx;

            $kernel->setCurrentRoom($roomCtx);
            $roomCtx->setRoomId($roomId);
            $roomCtx->setGameCfg($gameCfg);
            $roomCtx->setRoomResourceId($roomResourceId);
            $roomCtx->set('db', $dbDriver);
            LegacyBridge::bindRoomToGlobals($roomCtx);

            // Ensure room-mode static resource arrays match this room
            $this->syncRoomConfigToGlobals($roomCtx, $gameCfg, $roomResourceId);

            // Hydrate live gamevars / mapinfo / arealist / gamestate from RoomInstance RAM (0 MySQL)
            $roomCtx->loadFromDb($dbDriver);
            $gamestate = $roomCtx->getGameState();

            // Fetch player from RoomInstance via InMemoryDbDriver (0 MySQL)
            $filteredName = \gstrfilter($playerName);
            $pdata = \fetch_playerdata_by_name($filteredName);
            if (!is_array($pdata) || empty($pdata)) {
                return array(
                    'ok' => false,
                    'error' => 'player_not_found',
                    'roomId' => $roomId,
                    'gamedata' => array('url' => 'valid.php'),
                    'digest' => '',
                    'gamestate' => $gamestate,
                    'metrics' => $this->buildMetrics($dbDriver, $startedAt),
                );
            }

            if ($gamestate === 0) {
                return array(
                    'ok' => true,
                    'roomId' => $roomId,
                    'pid' => isset($pdata['pid']) ? (int)$pdata['pid'] : 0,
                    'playerName' => $playerName,
                    'gamestate' => 0,
                    'gamedata' => array('url' => 'end.php'),
                    'digest' => '',
                    'metrics' => $this->buildMetrics($dbDriver, $startedAt),
                );
            }

            // Sanitize incoming WS command payload and prevent spoofing server globals
            $filteredParams = \gstrfilter($params);
            if (!is_array($filteredParams)) {
                $filteredParams = array();
            }
            $safeParams = array();
            foreach ($filteredParams as $pk => $pv) {
                if (!is_string($pk) || isset(self::$protectedKeys[$pk])) {
                    continue;
                }
                if (!preg_match('/^[a-zA-Z_\x80-\xff][a-zA-Z0-9_\x80-\xff]*$/', $pk)) {
                    continue;
                }
                $safeParams[$pk] = $pv;
            }

            $_POST = $safeParams;
            $_REQUEST = $safeParams;
            $GLOBALS['cuser'] = $playerName;
            $GLOBALS['cpass'] = isset($pdata['pass']) ? (string)$pdata['pass'] : '';

            // 1) Extract command parameters into $GLOBALS first (matches common.inc.php)
            foreach ($safeParams as $pk => $pv) {
                $GLOBALS[$pk] = $pv;
                $injectedGlobalKeys[] = $pk;
            }

            // 2) Prepare clbpara and extract $pdata fields by reference into $GLOBALS (overrides params cleanly)
            $pdata['clbpara'] = \get_clbpara(isset($pdata['clbpara']) ? $pdata['clbpara'] : '');
            $GLOBALS['pdata'] = &$pdata;
            foreach ($pdata as $pk => &$pv) {
                if (is_string($pk) && !isset(self::$protectedKeys[$pk]) && $pk !== 'GLOBALS') {
                    $GLOBALS[$pk] = &$pv;
                    $extractedPdataKeys[] = $pk;
                }
            }
            unset($pv);

            // 3) Boot OO actor and initialize per-command output buffers
            $playerActor = $kernel->bootActorFromPdata($pdata);
            $GLOBALS['player_actor'] = $playerActor;
            $GLOBALS['log'] = '';
            $GLOBALS['cmd'] = '';
            $GLOBALS['main'] = '';
            $GLOBALS['error'] = '';
            $GLOBALS['url'] = '';
            $GLOBALS['opendialog'] = '';
            $GLOBALS['dialogue_id'] = '';
            $GLOBALS['cmdcdtime'] = 0;
            $GLOBALS['rmcdtime'] = 0;
            $GLOBALS['gamedata'] = array();
            if (!isset($GLOBALS['mode'])) {
                $GLOBALS['mode'] = 'command';
            }
            if (!isset($GLOBALS['command'])) {
                $GLOBALS['command'] = '';
            }
            if (!isset($GLOBALS['subcmd'])) {
                $GLOBALS['subcmd'] = '';
            }
            if (!isset($GLOBALS['moveto'])) {
                $GLOBALS['moveto'] = '';
            }
            \init_playerdata();

            // 4) Run shared command dispatcher under OB isolation
            ob_start();
            command_runner_exec_global($this->gameRoot . './include/game/command_runner.inc.php');

            // 5) Assemble both legacy response and structured phpdts.v2 envelope cleanly
            $noHtml = !empty($options['no_html']) || !empty($params['no_html']) || !empty($params['pure_json']);
            $withViewModel = $noHtml || !empty($options['view_model']) || !empty($params['view_model']);
            $actionResult = LegacyHtmlAdapter::assembleCommandResult($roomCtx, $playerActor);
            $legacyData = $noHtml ? [] : LegacyHtmlAdapter::toLegacyArray($actionResult, true);
            $envelope = JsonProtocolAdapter::toProtocolEnvelope($roomCtx, $playerActor, $actionResult, !$noHtml, $withViewModel);
            $digest = JsonProtocolAdapter::computeStateDigest($roomCtx, $playerActor);

            $room->recordCommandExecuted();

            return array(
                'ok' => true,
                'roomId' => $roomId,
                'pid' => (int)$pdata['pid'],
                'playerName' => $playerName,
                'gamestate' => $roomCtx->getGameState(),
                'gamedata' => $legacyData,
                'envelope' => $envelope,
                'digest' => $digest,
                'events' => $kernel->events()->getEventsAsArray(),
                'metrics' => $this->buildMetrics($dbDriver, $startedAt),
            );
        } finally {
            while (ob_get_level() > $obBaseLevel) {
                ob_end_clean();
            }
            $_POST = $prevPost;
            $_REQUEST = $prevRequest;

            // Remove temporary per-request globals and break ref bindings cleanly
            foreach ($injectedGlobalKeys as $k) {
                if (!isset($pdata[$k])) {
                    unset($GLOBALS[$k]);
                }
            }
            foreach ($extractedPdataKeys as $k) {
                unset($GLOBALS[$k]);
            }
            unset($GLOBALS['pdata'], $GLOBALS['player_actor'], $GLOBALS['log'], $GLOBALS['cmd'], $GLOBALS['main'], $GLOBALS['gamedata']);

            $roomCtx->set('db', $prevRoomDb);
            if ($prevGlobalDb !== null) {
                $GLOBALS['db'] = $prevGlobalDb;
            }
            $kernel->events()->clear();
        }
    }

    public function invalidateConfigCache(): void
    {
        $this->lastConfigSignature = '';
    }

    private function getOrCreateRoomContext(RoomInstance $room): RoomContext
    {
        $roomId = $room->getRoomId();
        if (!isset($this->roomContexts[$roomId])) {
            $this->roomContexts[$roomId] = new RoomContext(
                $roomId,
                $room->getGameCfg(),
                $room->getGlobalTablePrefix(),
                $room->getRoomResourceId()
            );
        }
        return $this->roomContexts[$roomId];
    }

    private function syncRoomConfigToGlobals(RoomContext $roomCtx, int $gameCfg, int $roomResourceId): void
    {
        $sig = $gameCfg . ':' . $roomResourceId;
        if ($this->lastConfigSignature === $sig && isset($GLOBALS['plsinfo']) && isset($GLOBALS['cskills'])) {
            return;
        }

        $repo = $roomCtx->getConfigRepo();
        $repo->setGameCfg($gameCfg);
        $repo->setRoomResourceId($roomResourceId);

        $sections = array(
            'resources',
            'gameresource',
            'gamecfg',
            'combatcfg',
            'clubskills',
            'dialogue',
            'audio',
            'tooltip',
            'titles',
        );
        foreach ($sections as $sec) {
            $path = $repo->resolveDataFile($sec, $gameCfg);
            if ($path !== '' && file_exists($path)) {
                $vars = $repo->loadVariables($sec, $gameCfg);
                foreach ($vars as $k => $v) {
                    if (!isset(self::$protectedKeys[$k]) || in_array($k, array('plsinfo', 'hplsinfo', 'xyinfo', 'iteminfo', 'cskills', 'wthinfo', 'sexinfo', 'stateinfo', 'dinfo', 'chatinfo', 'inf_sp'), true)) {
                        $GLOBALS[$k] = $v;
                    }
                }
            }
        }
        $this->lastConfigSignature = $sig;
    }

    private function ensureLegacyBootstrapped(): void
    {
        if ($this->bootstrapped) {
            return;
        }
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        if (!defined('GAME_ROOT')) {
            define('GAME_ROOT', $this->gameRoot);
        }
        if (!defined('GAMENAME')) {
            define('GAMENAME', 'bra');
        }
        if (!defined('CURSCRIPT')) {
            define('CURSCRIPT', 'ws_server');
        }
        if (!function_exists('gstrfilter')) {
            require_once $this->gameRoot . 'include/global.func.php';
        }
        if (!function_exists('roommng_resolve_gamecfg')) {
            require_once $this->gameRoot . 'include/system.func.php';
        }
        if (!function_exists('udata_check')) {
            require_once $this->gameRoot . 'include/user.func.php';
        }
        if (!function_exists('rs_game')) {
            $initFile = $this->gameRoot . 'include/init.func.php';
            if (file_exists($initFile)) {
                require_once $initFile;
            }
        }
        if (!function_exists('addnews')) {
            $newsFile = $this->gameRoot . 'include/news.func.php';
            if (file_exists($newsFile)) {
                require_once $newsFile;
            }
        }
        if (!function_exists('get_clubskill_para') && file_exists($this->gameRoot . 'include/game/revclubskills.func.php')) {
            require_once $this->gameRoot . 'include/game/revclubskills.func.php';
        }
        if (!function_exists('titles_get_desc') && file_exists($this->gameRoot . 'include/game/titles.func.php')) {
            require_once $this->gameRoot . 'include/game/titles.func.php';
        }
        if (!isset($GLOBALS['charset'])) {
            $GLOBALS['charset'] = 'utf-8';
        }
        if (!isset($GLOBALS['tplrefresh'])) {
            $GLOBALS['tplrefresh'] = 1;
        }
        if (!defined('TPLDIR')) {
            define('TPLDIR', './templates/default');
        }
        if (!defined('TEMPLATEID')) {
            define('TEMPLATEID', 1);
        }
        if (!isset($GLOBALS['language']) || !is_array($GLOBALS['language'])) {
            $langFile = $this->gameRoot . 'templates/default/templates.lang.php';
            if (file_exists($langFile)) {
                $language = array();
                include $langFile;
                if (!isset($language['gamedate'])) {
                    $language['gamedate'] = 'Y年n月j日';
                }
                $GLOBALS['language'] = $language;
            }
        }
        if (!function_exists('init_playerdata')) {
            require_once $this->gameRoot . 'include/game.func.php';
        }
        $this->bootstrapped = true;
    }

    private function buildMetrics(InMemoryDbDriver $dbDriver, float $startedAt): array
    {
        return array(
            'inMemoryQueries' => $dbDriver->getInMemoryQueryCount(),
            'hotFallbackQueries' => $dbDriver->getHotFallbackQueryCount(),
            'platformQueries' => $dbDriver->getPlatformQueryCount(),
            'fallbackQueries' => $dbDriver->getFallbackQueryCount(),
            'elapsedMs' => round((microtime(true) - $startedAt) * 1000.0, 3),
        );
    }
}
