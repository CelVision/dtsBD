<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Controller\Api;

use NMForce\PHPDTS\Engine\Gateway\RoomTimer;
use NMForce\PHPDTS\Engine\Gateway\TokenAuth;
use NMForce\PHPDTS\Engine\Gateway\WsServer;
use NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec;
use NMForce\PHPDTS\Service\ApiAuthService;
use NMForce\PHPDTS\Service\ApiDatabase;
use Psr\Http\Message\ResponseInterface;
use Psr\Http\Message\ServerRequestInterface;
use Yiisoft\DataResponse\DataResponseFactoryInterface;
use Yiisoft\Http\Status;

/**
 * Pure JSON game peripheral controller (`/api/v2/game/*`):
 * - `GET /api/v2/game/session` (WS token + active character check)
 * - `GET|POST /api/v2/game/chat` (pure JSON in-game public/team chat + emojis, replacing `chat.php`)
 * - `GET /api/v2/game/end` (pure JSON round ending/death summary, replacing `end.php`)
 */
final class GameRestController extends AbstractApiController
{
    private string $gameRoot;

    public function __construct(
        DataResponseFactoryInterface $responseFactory,
        private ApiDatabase $db,
        private ApiAuthService $auth,
        ?string $gameRoot = null,
    ) {
        parent::__construct($responseFactory);
        $this->gameRoot = $gameRoot ?? dirname(__DIR__, 3);
    }

    public function session(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $roomId = max(0, (int)($user['roomid'] ?? 0));
        $username = (string)($user['username'] ?? '');
        $gameTable = $this->db->table('game');
        $gameRow = $this->db->fetchOne("SELECT groomid, gamenum, gamestate, gamecfg FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        $gamestate = (int)($gameRow['gamestate'] ?? 0);

        $playersTable = $this->db->roomTable($roomId, 'players');
        $playerRow = null;
        try {
            $playerRow = $this->db->fetchOne(
                "SELECT * FROM `{$playersTable}` WHERE name = ? AND type = 0 LIMIT 1",
                [$username]
            );
        } catch (\Throwable) {
            $playerRow = null;
        }
        $pid = (int)($playerRow['pid'] ?? 0);
        $decoded = $playerRow !== null ? PlayerRowCodec::decodeRow($playerRow) : [];

        $wsAlive = RoomTimer::isDaemonAlive();
        $wsSecret = $this->resolveWsSecret();
        $wsToken = ($wsAlive && $pid > 0)
            ? TokenAuth::issue($username, $roomId, $pid, $wsSecret)
            : '';

        return $this->ok([
            'username' => $username,
            'roomId' => $roomId,
            'gamenum' => (int)($gameRow['gamenum'] ?? 0),
            'gamestate' => $gamestate,
            'gamecfg' => (int)($gameRow['gamecfg'] ?? 1),
            'inGame' => $playerRow !== null,
            'pid' => $pid,
            'teamId' => (string)($decoded['teamID'] ?? ''),
            'hp' => (int)($decoded['hp'] ?? 0),
            'wsAlive' => $wsAlive,
            'wsToken' => $wsToken,
        ]);
    }

    public function chat(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $roomId = max(0, (int)($user['roomid'] ?? 0));
        $username = (string)($user['username'] ?? '');
        $playersTable = $this->db->roomTable($roomId, 'players');
        $playerRow = $this->db->fetchOne("SELECT * FROM `{$playersTable}` WHERE name = ? AND type = 0 LIMIT 1", [$username]);
        if ($playerRow === null) {
            return $this->error('not_in_game', 'No active character in this room.', Status::CONFLICT);
        }
        $decoded = PlayerRowCodec::decodeRow($playerRow);
        $teamId = (string)($decoded['teamID'] ?? '');
        $chatTable = $this->db->roomTable($roomId, 'chat');
        $gameTable = $this->db->table('game');
        $gameRow = $this->db->fetchOne("SELECT gamecfg, mapinfo FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        $cfg = $gameRow !== null ? max(1, (int)($gameRow['gamecfg'] ?? 1)) : 1;

        $query = $request->getQueryParams();
        $body = $request->getMethod() === 'POST' ? $this->parseBody($request) : [];
        $sendMsg = trim((string)($body['chatmsg'] ?? ($body['msg'] ?? '')));
        $chatType = (int)($body['chattype'] ?? 0);
        $lastCid = max(0, (int)($body['lastcid'] ?? ($query['lastcid'] ?? 0)));
        $limit = min(200, max(10, (int)($query['limit'] ?? 60)));

        $notice = null;
        if ($request->getMethod() === 'POST' && $sendMsg !== '') {
            $now = time();
            $sendMsg = mb_substr($sendMsg, 0, 120, 'UTF-8');
            if (strpos($sendMsg, '/') === 0) {
                $groupid = (int)($user['groupid'] ?? 0);
                if ($groupid > 1 && strpos($sendMsg, '/post ') === 0) {
                    $postText = trim(substr($sendMsg, 6));
                    if ($postText !== '') {
                        $this->db->insert($chatTable, [
                            'type' => '4',
                            'time' => $now,
                            'send' => $username,
                            'recv' => '',
                            'msg' => $postText,
                        ]);
                    }
                } else {
                    $notice = $groupid > 1 ? '指令格式错误（支持 /post <内容>）。' : '聊天信息不能以 / 开头。';
                }
            } else {
                $finalType = ($chatType === 1 && $teamId !== '') ? '1' : '0';
                $recv = $finalType === '1' ? $teamId : '';
                $this->db->insert($chatTable, [
                    'type' => $finalType,
                    'time' => $now,
                    'send' => $username,
                    'recv' => $recv,
                    'msg' => $sendMsg,
                ]);
            }
            if (class_exists(WsServer::class)) {
                try {
                    WsServer::notifyRoom($roomId, 'chat');
                } catch (\Throwable) {
                    // Ignore when daemon not active
                }
            }
        }

        $chatMeta = $this->loadChatResources($cfg, $gameRow);
        $tplsinfo = $chatMeta['tplsinfo'];
        $rows = [];
        try {
            $rows = $this->db->fetchAll(
                "SELECT cid, type, `time`, send, recv, msg FROM `{$chatTable}` "
                . "WHERE cid > ? AND (type != '1' OR (type = '1' AND recv = ?)) "
                . "ORDER BY cid DESC LIMIT ?",
                [$lastCid, $teamId, $limit]
            );
        } catch (\Throwable) {
            $rows = [];
        }

        $maxCid = $lastCid;
        $chats = [];
        foreach (array_reverse($rows) as $crow) {
            $cid = (int)($crow['cid'] ?? 0);
            if ($cid > $maxCid) {
                $maxCid = $cid;
            }
            $ctype = (string)($crow['type'] ?? '0');
            $recvStr = (string)($crow['recv'] ?? '');
            $rawMsg = (string)($crow['msg'] ?? '');
            if ($ctype === '3') {
                $place = $tplsinfo[$recvStr] ?? ($tplsinfo[(int)$recvStr] ?? '');
                $typeLabel = $place !== '' ? $this->stripText((string)$place) : (string)($chatMeta['chatinfo']['3'] ?? '遗言');
            } else {
                $typeLabel = (string)($chatMeta['chatinfo'][$ctype] ?? '全员');
            }
            $chats[] = [
                'cid' => $cid,
                'type' => $ctype,
                'typeLabel' => $typeLabel,
                'time' => (int)($crow['time'] ?? 0),
                'clock' => date('H:i:s', (int)($crow['time'] ?? 0)),
                'send' => (string)($crow['send'] ?? ''),
                'recv' => $recvStr,
                'msg' => $rawMsg,
            ];
        }

        return $this->ok([
            'roomId' => $roomId,
            'lastcid' => $maxCid,
            'teamId' => $teamId,
            'notice' => $notice,
            'chats' => $chats,
            'emojis' => $chatMeta['emojis'],
        ]);
    }

    public function end(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $roomId = max(0, (int)($user['roomid'] ?? 0));
        $username = (string)($user['username'] ?? '');
        $gameTable = $this->db->table('game');
        $gameRow = $this->db->fetchOne("SELECT * FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        $cfg = $gameRow !== null ? max(1, (int)($gameRow['gamecfg'] ?? 1)) : 1;
        $gamestate = (int)($gameRow['gamestate'] ?? 0);
        $winmode = (int)($gameRow['winmode'] ?? 0);
        $winner = (string)($gameRow['winner'] ?? '');

        $playersTable = $this->db->roomTable($roomId, 'players');
        $playerRow = $this->db->fetchOne("SELECT * FROM `{$playersTable}` WHERE name = ? AND type = 0 LIMIT 1", [$username]);
        if ($playerRow === null) {
            return $this->error('player_not_found', 'Character was not found in this room.', Status::NOT_FOUND);
        }
        $decoded = PlayerRowCodec::decodeRow($playerRow);
        $hp = (int)($decoded['hp'] ?? 0);
        $state = (int)($decoded['state'] ?? 0);
        $endtime = (int)($decoded['endtime'] ?? 0);
        $bid = (int)($decoded['bid'] ?? 0);
        $gd = ((string)($decoded['gd'] ?? 'm')) === 'f' ? 'f' : 'm';

        $kname = null;
        if ($bid > 0 && ($hp <= 0 || $state >= 10)) {
            $killerRow = $this->db->fetchOne("SELECT name FROM `{$playersTable}` WHERE pid = ? LIMIT 1", [$bid]);
            if ($killerRow !== null) {
                $kname = (string)($killerRow['name'] ?? '');
            }
        }

        $res = $this->loadEndResources($cfg);
        $stateTitle = $hp <= 0
            ? $this->stripText((string)($res['stateinfo'][$state] ?? ('状态#' . $state)))
            : $this->stripText((string)($res['gwin'][$winmode] ?? '游戏结束'));

        return $this->ok([
            'page' => 'end',
            'ended' => $gamestate === 0 || $hp <= 0 || $state >= 10,
            'gamestate' => $gamestate,
            'title' => $stateTitle,
            'deadInfo' => $hp <= 0 ? [
                'avatar' => $gd . '_' . ((int)($decoded['icon'] ?? 0)) . '.gif',
                'motto' => (string)($user['lastword'] ?? ''),
                'info' => $this->stripText((string)($res['dinfo'][$state] ?? '阵亡')),
                'time' => $endtime > 0 ? date('Y年m月d日H时i分s秒', $endtime) : '',
                'killer' => ($kname !== '' && $state >= 10) ? $kname : null,
            ] : null,
            'flag' => [
                'number' => (int)($decoded['sNo'] ?? 0),
                'killNum' => (int)($decoded['killnum'] ?? 0),
                'winner' => $winner,
                'winmode' => $winmode,
                'winmodeLabel' => $this->stripText((string)($res['gwin'][$winmode] ?? (string)$winmode)),
                'state' => $state,
            ],
        ]);
    }

    private function resolveWsSecret(): string
    {
        $root = rtrim($this->gameRoot, '/\\') . '/';
        $salt = '';
        $authkey = '';
        if (is_file($root . 'config.inc.php')) {
            $loader = static function (string $file): array {
                include $file;
                return get_defined_vars();
            };
            $vars = $loader($root . 'config.inc.php');
            $salt = (string)($vars['salt'] ?? '');
            $authkey = (string)($vars['authkey'] ?? '');
        }
        return $salt !== '' ? $salt : ($authkey !== '' ? $authkey : 'phpdts_ws_secret');
    }

    /**
     * @param array<string, mixed>|null $gameRow
     * @return array{chatinfo: array<int|string, string>, emojis: array<int, string>, tplsinfo: array<int|string, string>}
     */
    private function loadChatResources(int $cfg = 1, ?array $gameRow = null): array
    {
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        $root = rtrim($this->gameRoot, '/\\') . '/';
        $chatinfo = [0 => '全员', 1 => '队伍', 2 => '剧情', 3 => '遗言', 4 => '公告', 5 => '系统'];
        $resPath = $root . "gamedata/cache/resources_{$cfg}.php";
        if (!is_file($resPath)) {
            $resPath = $root . 'gamedata/cache/resources_1.php';
        }
        if (is_file($resPath)) {
            include $resPath;
        }
        $mapinfo = [];
        $hplsinfo = [];
        $gameResPath = $root . "gamedata/cache/gameresource_{$cfg}.php";
        if (!is_file($gameResPath)) {
            $gameResPath = $root . 'gamedata/cache/gameresource_1.php';
        }
        if (is_file($gameResPath)) {
            include $gameResPath;
        }
        $tplsinfo = [];
        if (isset($mapinfo['plsinfo']) && is_array($mapinfo['plsinfo'])) {
            foreach ($mapinfo['plsinfo'] as $pid => $pname) {
                $tplsinfo[$pid] = (string)$pname;
            }
        }
        if (is_array($hplsinfo)) {
            foreach ($hplsinfo as $hpls) {
                if (is_array($hpls)) {
                    foreach ($hpls as $pid => $pname) {
                        $tplsinfo[$pid] = (string)$pname;
                    }
                }
            }
        }
        if (is_array($gameRow) && !empty($gameRow['mapinfo'])) {
            $liveMap = is_string($gameRow['mapinfo'])
                ? json_decode($gameRow['mapinfo'], true)
                : (is_array($gameRow['mapinfo']) ? $gameRow['mapinfo'] : null);
            if (is_array($liveMap['plsinfo'] ?? null)) {
                foreach ($liveMap['plsinfo'] as $pid => $pname) {
                    $tplsinfo[$pid] = (string)$pname;
                }
            }
        }
        $emojis = [];
        foreach (glob($root . 'public/img/emoticons/*.png') ?: [] as $file) {
            $emojis[] = basename($file, '.png');
        }
        sort($emojis, SORT_STRING);
        return [
            'chatinfo' => is_array($chatinfo) ? $chatinfo : [0 => '全员', 1 => '队伍', 2 => '剧情', 3 => '遗言', 4 => '公告', 5 => '系统'],
            'emojis' => $emojis,
            'tplsinfo' => $tplsinfo,
        ];
    }

    /**
     * @return array{stateinfo: array<int|string, string>, dinfo: array<int|string, string>, gwin: array<int|string, string>}
     */
    private function loadEndResources(int $cfg): array
    {
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        $root = rtrim($this->gameRoot, '/\\') . '/';
        $stateinfo = [];
        $dinfo = [];
        $gwin = [];
        $path = $root . "gamedata/cache/resources_{$cfg}.php";
        if (!is_file($path)) {
            $path = $root . 'gamedata/cache/resources_1.php';
        }
        if (is_file($path)) {
            include $path;
        }
        return [
            'stateinfo' => is_array($stateinfo) ? $stateinfo : [],
            'dinfo' => is_array($dinfo) ? $dinfo : [],
            'gwin' => is_array($gwin) ? $gwin : [],
        ];
    }

    private function stripText(string $html): string
    {
        return trim(html_entity_decode(strip_tags($html), ENT_QUOTES | ENT_HTML5, 'UTF-8'));
    }
}
