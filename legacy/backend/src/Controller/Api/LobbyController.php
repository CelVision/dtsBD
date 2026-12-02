<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Controller\Api;

use NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec;
use NMForce\PHPDTS\Service\ApiAuthService;
use NMForce\PHPDTS\Service\ApiDatabase;
use Psr\Http\Message\ResponseInterface;
use Psr\Http\Message\ServerRequestInterface;
use Yiisoft\DataResponse\DataResponseFactoryInterface;
use Yiisoft\Http\Status;
use Yiisoft\Router\CurrentRoute;

/**
 * Stateless REST controller for lobby overview, rooms lifecycle, news, alive players, leaderboard, winners, and area map.
 */
final class LobbyController extends AbstractApiController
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

    public function state(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        $meta = $this->loadRuntimeMeta(1);
        $gameTable = $this->db->table('game');
        $games = $this->db->fetchAll("SELECT * FROM `{$gameTable}` ORDER BY groomid ASC");

        $now = time();
        $mainLobby = null;
        $rooms = [];
        $currentRoomId = $user !== null ? (int)($user['roomid'] ?? 0) : 0;
        $currentUserName = $user !== null ? (string)($user['username'] ?? '') : '';

        foreach ($games as $row) {
            $gid = (int)($row['groomid'] ?? 0);
            if ($gid === 0) {
                $mainLobby = $row;
                continue;
            }
            $modeId = (int)($row['gamecfg'] ?? 1);
            $gstateInt = (int)($row['gamestate'] ?? 0);
            $owner = (string)($row['groomownid'] ?? '');
            $rooms[] = [
                'id' => $gid,
                'modeId' => isset($meta['roomModes'][$modeId]) ? $modeId : 1,
                'modeLabel' => $meta['roomModes'][$modeId] ?? ($meta['roomModes'][1] ?? '常规模式'),
                'gamestate' => $gstateInt,
                'stateLabel' => $this->stripText((string)($meta['gstate'][$gstateInt] ?? (string)$gstateInt)),
                'gamenum' => (int)($row['gamenum'] ?? 0),
                'owner' => $owner,
                'nums' => (int)($row['groomnums'] ?? 0),
                'validnum' => (int)($row['validnum'] ?? 0),
                'alivenum' => (int)($row['alivenum'] ?? 0),
                'canJoin' => $user !== null && $currentRoomId === 0,
                'canLeave' => $user !== null && $currentRoomId === $gid,
                'canClose' => $user !== null && $currentRoomId === $gid && $owner !== '' && $owner === $currentUserName,
            ];
        }

        $targetRoom = $mainLobby;
        if ($currentRoomId > 0) {
            foreach ($games as $row) {
                if ((int)($row['groomid'] ?? 0) === $currentRoomId) {
                    $targetRoom = $row;
                    break;
                }
            }
        }

        $selectedGameNum = (int)($targetRoom['gamenum'] ?? 0);
        $selectedState = (int)($targetRoom['gamestate'] ?? 0);
        $selectedCfg = max(1, (int)($targetRoom['gamecfg'] ?? 1));
        $roomMeta = $selectedCfg === 1 ? $meta : $this->loadRuntimeMeta($selectedCfg);

        $unreadMessages = 0;
        $inActiveGame = false;
        if ($user !== null && $currentUserName !== '') {
            try {
                $msgTable = $this->db->table('messages');
                $unreadMessages = (int)($this->db->fetchScalar(
                    "SELECT COUNT(*) FROM `{$msgTable}` WHERE receiver = ? AND rd = 0",
                    [$currentUserName]
                ) ?? 0);
            } catch (\Throwable) {
                $unreadMessages = 0;
            }
            try {
                $playersTable = $this->db->roomTable($currentRoomId, 'players');
                $playerRow = $this->db->fetchOne(
                    "SELECT pid FROM `{$playersTable}` WHERE name = ? AND type = 0 LIMIT 1",
                    [$currentUserName]
                );
                $inActiveGame = $playerRow !== null;
            } catch (\Throwable) {
                $inActiveGame = false;
            }
        }

        $starttime = (int)($targetRoom['starttime'] ?? 0);
        $areatime = (int)($targetRoom['areatime'] ?? 0);
        $areanum = (int)($targetRoom['areanum'] ?? 0);
        $winmode = (int)($targetRoom['winmode'] ?? 0);
        $timing = 0;
        if ($selectedState === 0 && $starttime > $now) {
            $timing = $starttime - $now;
        } elseif ($selectedState > 0 && $areatime > $now) {
            $timing = $areatime - $now;
        }

        return $this->ok([
            'serverTime' => $now,
            'currentRoomId' => $currentRoomId,
            'roomModeId' => $selectedCfg,
            'roomModeLabel' => $roomMeta['roomModes'][$selectedCfg] ?? ($roomMeta['roomModes'][1] ?? '常规模式'),
            'gametitle' => $roomMeta['gametitle'] ?? 'ACFUN 大 逃 杀',
            'gamenum' => $selectedGameNum,
            'gamestate' => $selectedState,
            'stateLabel' => $this->stripText((string)($roomMeta['gstate'][$selectedState] ?? (string)$selectedState)),
            'starttime' => $starttime,
            'timing' => $timing,
            'areatime' => $areatime,
            'areahour' => $roomMeta['areaHour'] ?? 20,
            'arealimit' => $roomMeta['areaLimit'] ?? 3,
            'areaadd' => $roomMeta['areaAdd'] ?? 1,
            'areanum' => $areanum,
            'areaesc' => $roomMeta['areaEsc'] ?? 0,
            'areawarn' => (int)($targetRoom['areawarn'] ?? 0),
            'hack' => (bool)($targetRoom['hack'] ?? false),
            'validnum' => (int)($targetRoom['validnum'] ?? 0),
            'alivenum' => (int)($targetRoom['alivenum'] ?? 0),
            'deathnum' => (int)($targetRoom['deathnum'] ?? 0),
            'hplayer' => (string)($targetRoom['hplayer'] ?? ''),
            'hdamage' => (int)($targetRoom['hdamage'] ?? 0),
            'winmode' => $winmode,
            'winmodeLabel' => (string)($roomMeta['gwin'][$winmode] ?? ''),
            'winner' => (string)($targetRoom['winner'] ?? ''),
            'gamblingon' => $roomMeta['gamblingon'] ?? 0,
            'adminmsg' => $this->readNoticeHtml('gamedata/adminmsg.htm'),
            'systemmsg' => $this->readNoticeHtml('gamedata/systemmsg.htm'),
            'unreadMessages' => $unreadMessages,
            'inActiveGame' => $inActiveGame,
            'roomModes' => $meta['roomModes'],
            'maxRooms' => $meta['maxRooms'],
            'canCreateRoom' => $user !== null && $currentRoomId === 0 && count($rooms) < $meta['maxRooms'],
            'rooms' => $rooms,
        ]);
    }

    public function news(ServerRequestInterface $request): ResponseInterface
    {
        $query = $request->getQueryParams();
        $roomId = max(0, (int)($query['roomId'] ?? 0));
        $mode = (string)($query['mode'] ?? 'last');
        if (!in_array($mode, ['last', 'all', 'chat'], true)) {
            $mode = 'last';
        }
        $limit = min(500, max(1, (int)($query['limit'] ?? ($mode === 'all' ? 300 : 50))));

        $gameTable = $this->db->table('game');
        $gameRow = $this->db->fetchOne("SELECT * FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        $cfg = $gameRow !== null ? max(1, (int)($gameRow['gamecfg'] ?? 1)) : 1;
        $meta = $this->loadRuntimeMeta($cfg);
        $mapState = $this->resolveRoomMapState($gameRow, $cfg);
        $plsinfo = $mapState['plsinfo'];

        $arealist = [];
        $rawArea = (string)($gameRow['arealist'] ?? '');
        if ($rawArea !== '') {
            $arealist = array_values(array_map('intval', explode(',', $rawArea)));
        }
        $areanum = (int)($gameRow['areanum'] ?? 0);
        $areaAdd = max(1, (int)($meta['areaAdd'] ?? 1));
        $nextAreas = [];
        if ($arealist !== []) {
            foreach (array_slice($arealist, $areanum + 1, $areaAdd) as $pid) {
                $nextAreas[] = $plsinfo[$pid] ?? ('区' . $pid);
            }
        }
        $weatherId = (int)($gameRow['weather'] ?? 0);

        $chats = [];
        $entries = [];
        if ($mode === 'chat') {
            $chatTable = $this->db->roomTable($roomId, 'chat');
            try {
                $chatRows = $this->db->fetchAll(
                    "SELECT cid, type, `time`, send, recv, msg FROM `{$chatTable}` ORDER BY cid DESC LIMIT ?",
                    [$limit]
                );
            } catch (\Throwable) {
                $chatRows = [];
            }
            foreach ($chatRows as $crow) {
                $ctype = (string)($crow['type'] ?? '0');
                $recvStr = (string)($crow['recv'] ?? '');
                if ($ctype === '3') {
                    $place = $plsinfo[$recvStr] ?? ($plsinfo[(int)$recvStr] ?? '');
                    $typeLabel = $place !== '' ? $this->stripText((string)$place) : (string)($meta['chatinfo']['3'] ?? '遗言');
                } else {
                    $typeLabel = (string)($meta['chatinfo'][$ctype] ?? '全员');
                }
                $chats[] = [
                    'cid' => (int)($crow['cid'] ?? 0),
                    'type' => $ctype,
                    'typeLabel' => $typeLabel,
                    'time' => (int)($crow['time'] ?? 0),
                    'send' => (string)($crow['send'] ?? ''),
                    'recv' => $recvStr,
                    'msg' => (string)($crow['msg'] ?? ''),
                ];
            }
        } else {
            $newsTable = $this->db->roomTable($roomId, 'newsinfo');
            $rows = $this->db->fetchAll(
                "SELECT nid, `time`, news, a, b, c, d, e FROM `{$newsTable}` ORDER BY nid DESC LIMIT ?",
                [$limit]
            );
            $titles = $this->loadTitlesList();
            $cskills = $this->loadClubSkillsNames($cfg);
            foreach ($rows as $row) {
                $formatted = $this->formatNewsEntry($row, $meta, $plsinfo, $titles, $cskills);
                if ($formatted === null) {
                    continue;
                }
                $entries[] = [
                    'nid' => (int)($row['nid'] ?? 0),
                    'time' => (int)($row['time'] ?? 0),
                    'news' => (string)($row['news'] ?? ''),
                    'args' => [
                        (string)($row['a'] ?? ''),
                        (string)($row['b'] ?? ''),
                        (string)($row['c'] ?? ''),
                        (string)($row['d'] ?? ''),
                        (string)($row['e'] ?? ''),
                    ],
                    'text' => $formatted['text'],
                    'tone' => $formatted['tone'],
                ];
            }
        }

        return $this->ok([
            'roomId' => $roomId,
            'mode' => $mode,
            'count' => $mode === 'chat' ? count($chats) : count($entries),
            'game' => [
                'gamestate' => (int)($gameRow['gamestate'] ?? 0),
                'stateLabel' => $this->stripText((string)($meta['gstate'][(int)($gameRow['gamestate'] ?? 0)] ?? '')),
                'weather' => $weatherId,
                'weatherLabel' => (string)($meta['wthinfo'][$weatherId] ?? (string)$weatherId),
                'hack' => (bool)($gameRow['hack'] ?? false),
                'areanum' => $areanum,
                'areaadd' => $areaAdd,
                'areatime' => (int)($gameRow['areatime'] ?? 0),
                'nextAreas' => $nextAreas,
            ],
            'items' => $entries,
            'chats' => $chats,
        ]);
    }

    public function alive(ServerRequestInterface $request): ResponseInterface
    {
        $query = $request->getQueryParams();
        $roomId = max(0, (int)($query['roomId'] ?? 0));
        $mode = (string)($query['mode'] ?? 'last');

        $gameTable = $this->db->table('game');
        $gameRow = $this->db->fetchOne("SELECT * FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        $cfg = $gameRow !== null ? max(1, (int)($gameRow['gamecfg'] ?? 1)) : 1;
        $meta = $this->loadRuntimeMeta($cfg);
        $mapState = $this->resolveRoomMapState($gameRow, $cfg);
        $plsinfo = $mapState['plsinfo'];

        $playersTable = $this->db->roomTable($roomId, 'players');
        $usersTable = $this->db->table('users');

        $limitSql = $mode === 'all' ? '' : ' LIMIT ' . (int)$meta['aliveLimit'];
        // Select p.* so both v3_compat (161-col) and v4_clean (46-col with nicks_json / prof_json) resolve safely
        $rows = $this->db->fetchAll(
            "SELECT p.*, u.validgames, u.wingames, u.motto, u.nick AS user_nick "
            . "FROM `{$playersTable}` p LEFT JOIN `{$usersTable}` u ON p.name = u.username "
            . "WHERE p.type = 0 AND p.hp > 0 ORDER BY p.money DESC, p.killnum DESC{$limitSql}"
        );

        $titles = $this->loadTitlesList();
        $items = [];
        foreach ($rows as $rawRow) {
            $decoded = PlayerRowCodec::decodeRow($rawRow);

            $validGames = (int)($rawRow['validgames'] ?? 0);
            $winGames = (int)($rawRow['wingames'] ?? 0);
            $duration = (int)($decoded['endtime'] ?? 0) - (int)($decoded['validtime'] ?? 0);
            $apm = $duration > 0 ? round(((int)($decoded['cmdnum'] ?? 0) / $duration) * 60, 2) : 0.0;
            $nickKey = (string)($decoded['nick'] ?? ($rawRow['user_nick'] ?? '0'));
            $gd = ((string)($decoded['gd'] ?? 'm')) === 'f' ? 'f' : 'm';
            $plsId = (int)($decoded['pls'] ?? 0);
            $teamIcon = (int)($decoded['teamIcon'] ?? 0);

            $items[] = [
                'pid' => (int)($decoded['pid'] ?? 0),
                'name' => (string)($decoded['name'] ?? ''),
                'gd' => $gd,
                'sNo' => (int)($decoded['sNo'] ?? 0),
                'avatar' => $gd . '_' . ((int)($decoded['icon'] ?? 0)) . '.gif',
                'pls' => $plsId,
                'plsName' => $plsinfo[$plsId] ?? ('区' . $plsId),
                'lvl' => (int)($decoded['lvl'] ?? 1),
                'killnum' => (int)($decoded['killnum'] ?? 0),
                'money' => (int)($decoded['money'] ?? 0),
                'teamId' => (string)($decoded['teamID'] ?? ''),
                'teamIcon' => $teamIcon,
                'teamIconImg' => $teamIcon > 0 ? ('t_' . $teamIcon . '.gif') : '',
                'nickId' => $nickKey,
                'nickLabel' => isset($titles[$nickKey]) ? (string)$titles[$nickKey] : $nickKey,
                'winrate' => $validGames > 0 ? round(($winGames / $validGames) * 100, 1) : 0.0,
                'apm' => $apm,
                'motto' => (string)($rawRow['motto'] ?? ''),
            ];
        }

        return $this->ok([
            'roomId' => $roomId,
            'mode' => $mode === 'all' ? 'all' : 'last',
            'count' => count($items),
            'players' => $items,
        ]);
    }

    public function rank(ServerRequestInterface $request): ResponseInterface
    {
        $query = $request->getQueryParams();
        $sort = (string)($query['sort'] ?? 'credits');
        $limit = min(100, max(1, (int)($query['limit'] ?? 20)));
        $usersTable = $this->db->table('users');

        if ($sort === 'credits2') {
            $sql = "SELECT uid, username, credits, credits2, validgames, wingames, gender, icon, nick, motto FROM `{$usersTable}` WHERE validgames > 0 ORDER BY credits2 DESC, credits DESC, wingames DESC, uid ASC LIMIT ?";
            $params = [$limit];
        } elseif ($sort === 'winrate') {
            $sql = "SELECT uid, username, credits, credits2, validgames, wingames, gender, icon, nick, motto FROM `{$usersTable}` WHERE validgames >= 1 ORDER BY (wingames / validgames) DESC, credits DESC, credits2 DESC, uid ASC LIMIT ?";
            $params = [$limit];
        } else {
            $sort = 'credits';
            $sql = "SELECT uid, username, credits, credits2, validgames, wingames, gender, icon, nick, motto FROM `{$usersTable}` WHERE validgames > 0 ORDER BY credits DESC, credits2 DESC, wingames DESC, uid ASC LIMIT ?";
            $params = [$limit];
        }

        $rows = $this->db->fetchAll($sql, $params);
        $titles = $this->loadTitlesList();
        $list = [];
        $rankNum = 1;

        foreach ($rows as $row) {
            $validGames = (int)($row['validgames'] ?? 0);
            $winGames = (int)($row['wingames'] ?? 0);
            $nickKey = (string)($row['nick'] ?? '0');
            $gd = ((string)($row['gender'] ?? 'm')) === 'f' ? 'f' : 'm';

            $list[] = [
                'rank' => $rankNum++,
                'uid' => (int)($row['uid'] ?? 0),
                'username' => (string)($row['username'] ?? ''),
                'credits' => (int)($row['credits'] ?? 0),
                'credits2' => (int)($row['credits2'] ?? 0),
                'validgames' => $validGames,
                'wingames' => $winGames,
                'winrate' => $validGames > 0 ? round(($winGames / $validGames) * 100, 1) : 0.0,
                'avatar' => $gd . '_' . ((int)($row['icon'] ?? 0)) . '.gif',
                'nickId' => $nickKey,
                'nickLabel' => isset($titles[$nickKey]) ? (string)$titles[$nickKey] : $nickKey,
                'motto' => (string)($row['motto'] ?? ''),
            ];
        }

        return $this->ok([
            'sort' => $sort,
            'count' => count($list),
            'ranking' => $list,
        ]);
    }

    public function winners(ServerRequestInterface $request): ResponseInterface
    {
        $query = $request->getQueryParams();
        $winnersTable = $this->db->table('winners');
        $gidParam = isset($query['id']) ? (int)$query['id'] : 0;
        $subMode = (string)($query['mode'] ?? '');
        $meta = $this->loadRuntimeMeta(1);
        $titles = $this->loadTitlesList();

        if ($gidParam > 0 && $subMode === 'news') {
            $lines = $this->loadArchivedWinnerNews($gidParam);
            return $this->ok([
                'gid' => $gidParam,
                'count' => count($lines),
                'lines' => $lines,
            ]);
        }

        if ($gidParam > 0) {
            $row = $this->db->fetchOne("SELECT * FROM `{$winnersTable}` WHERE gid = ? LIMIT 1", [$gidParam]);
            if ($row === null) {
                return $this->error('winner_not_found', 'Winner record not found.', Status::NOT_FOUND);
            }
            unset($row['pass']);
            $enriched = $this->enrichWinnerRow($row, $meta, $titles);
            $gtime = (int)($row['gtime'] ?? 0);
            $ghour = floor($gtime / 3600);
            $gmin = floor(($gtime % 3600) / 60);
            $gsec = $gtime % 60;
            $enriched['durationLabel'] = $ghour . '时' . $gmin . '分' . $gsec . '秒';
            $gs = (int)($row['gstime'] ?? 0);
            $ge = (int)($row['getime'] ?? 0);
            $enriched['startDate'] = $gs > 0 ? date('Y年n月j日G时i分', $gs) : '';
            $enriched['endDate'] = $ge > 0 ? date('Y年n月j日G时i分', $ge) : '';
            $enriched['hasArchiveNews'] = $this->hasArchivedWinnerNews($gidParam);
            return $this->ok(['winner' => $enriched]);
        }

        $limit = min(100, max(1, (int)($query['limit'] ?? ($meta['winLimit'] ?? 50))));
        $start = max(0, (int)($query['start'] ?? 0));
        try {
            $total = (int)($this->db->fetchScalar("SELECT COUNT(*) FROM `{$winnersTable}`") ?? 0);
        } catch (\Throwable) {
            $total = 0;
        }

        $sql = $start > 0
            ? "SELECT gid, name, nick, icon, gd, wep, wmode, teamID, teamMate, teamIcon, getime, motto, hdp, hdmg, hkp, hkill FROM `{$winnersTable}` ORDER BY gid DESC LIMIT ? OFFSET ?"
            : "SELECT gid, name, nick, icon, gd, wep, wmode, teamID, teamMate, teamIcon, getime, motto, hdp, hdmg, hkp, hkill FROM `{$winnersTable}` ORDER BY gid DESC LIMIT ?";
        $params = $start > 0 ? [$limit, $start] : [$limit];
        $rows = $this->db->fetchAll($sql, $params);

        $winners = [];
        foreach ($rows as $row) {
            $winners[] = $this->enrichWinnerRow($row, $meta, $titles);
        }

        return $this->ok([
            'total' => max($total, count($winners)),
            'start' => $start,
            'limit' => $limit,
            'count' => count($winners),
            'winners' => $winners,
        ]);
    }

    public function map(ServerRequestInterface $request): ResponseInterface
    {
        $query = $request->getQueryParams();
        $roomId = max(0, (int)($query['roomId'] ?? 0));
        $gameTable = $this->db->table('game');

        $gameRow = $this->db->fetchOne("SELECT * FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        $cfg = $gameRow !== null ? max(1, (int)($gameRow['gamecfg'] ?? 1)) : 1;
        $meta = $this->loadRuntimeMeta($cfg);

        $arealist = [];
        $areanum = 0;
        $hack = false;
        if ($gameRow !== null) {
            $rawArea = (string)($gameRow['arealist'] ?? '');
            if ($rawArea !== '') {
                $arealist = array_values(array_map('intval', explode(',', $rawArea)));
            }
            $areanum = (int)($gameRow['areanum'] ?? 0);
            $hack = (bool)($gameRow['hack'] ?? false);
        }

        $mapState = $this->resolveRoomMapState($gameRow, $cfg);
        $places = [];
        foreach ($mapState['plsinfo'] as $plsId => $plsName) {
            $idInt = (int)$plsId;
            $pos = array_search($idInt, $arealist, true);
            $status = 'safe';
            if (!$hack && $pos !== false) {
                if ($pos <= $areanum) {
                    $status = 'forbidden';
                } elseif ($pos <= ($areanum + $meta['areaAdd'])) {
                    $status = 'next_forbidden';
                }
            }
            $places[] = [
                'id' => $idInt,
                'name' => (string)$plsName,
                'xy' => (string)($mapState['xyinfo'][$idInt] ?? ''),
                'status' => $status,
                'branch' => (int)($mapState['branch'][$idInt] ?? 0),
            ];
        }

        return $this->ok([
            'roomId' => $roomId,
            'cfg' => $cfg,
            'areanum' => $areanum,
            'areaadd' => $meta['areaAdd'],
            'hack' => $hack,
            'rotationActive' => $mapState['rotationActive'],
            'activeMapCount' => count($places),
            'rows' => ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J'],
            'cols' => [1, 2, 3, 4, 5, 6, 7, 8, 9, 10],
            'places' => $places,
        ]);
    }

    public function createRoom(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }
        if ((int)($user['roomid'] ?? 0) > 0) {
            return $this->error('alreay_in_room', 'User is already in a room.', Status::CONFLICT);
        }

        $body = $this->parseBody($request);
        $meta = $this->loadRuntimeMeta(1);
        $roomMode = (int)($body['mode'] ?? 1);
        if (!isset($meta['roomModes'][$roomMode])) {
            $roomMode = 1;
        }

        $usersTable = $this->db->table('users');
        $gameTable = $this->db->table('game');

        $ipCount = (int)$this->db->fetchScalar(
            "SELECT COUNT(*) FROM `{$usersTable}` WHERE roomid > 0 AND ip = ?",
            [(string)($user['ip'] ?? '')]
        );
        if ($ipCount >= $meta['ipMaxRooms']) {
            return $this->error('room_ip_limit', 'Active room limit per IP reached.', Status::TOO_MANY_REQUESTS);
        }

        $existingRooms = $this->db->fetchAll("SELECT groomid FROM `{$gameTable}` WHERE groomid > 0 ORDER BY groomid ASC");
        if (count($existingRooms) >= $meta['maxRooms']) {
            return $this->error('room_num_limit', 'Server room capacity reached.', Status::SERVICE_UNAVAILABLE);
        }

        $usedIds = array_map(static fn (array $r): int => (int)$r['groomid'], $existingRooms);
        $available = array_values(array_diff(range(1, $meta['maxRooms']), $usedIds));
        $newRoomId = $available[0] ?? 1;

        $maxGameNum = (int)($this->db->fetchScalar("SELECT MAX(gamenum) FROM `{$gameTable}` WHERE groomid >= 0") ?? 0);
        $now = time();
        $starttime = $now + ($meta['startMin'] * 5);

        $this->db->insert($gameTable, [
            'gamenum' => $maxGameNum,
            'groomid' => $newRoomId,
            'groomnums' => 1,
            'groomownid' => (string)$user['username'],
            'gamestate' => 0,
            'starttime' => $starttime,
            'gamecfg' => $roomMode,
            'arealist' => '',
            'mapinfo' => '',
            'gamevars' => '',
        ]);
        $this->db->update($usersTable, ['roomid' => $newRoomId], 'uid = ?', [(int)$user['uid']]);
        $this->spawnRoomResource($newRoomId, $roomMode, $now);

        return $this->ok([
            'roomId' => $newRoomId,
            'mode' => $roomMode,
            'modeLabel' => $meta['roomModes'][$roomMode] ?? '常规模式',
            'owner' => (string)$user['username'],
        ], Status::CREATED);
    }

    public function joinRoom(ServerRequestInterface $request, CurrentRoute $currentRoute): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }
        if ((int)($user['roomid'] ?? 0) > 0) {
            return $this->error('alreay_in_room', 'User is already in a room.', Status::CONFLICT);
        }

        $roomId = (int)($currentRoute->getArgument('id') ?? 0);
        if ($roomId <= 0) {
            return $this->error('invalid_room_id', 'Room ID must be greater than zero.', Status::BAD_REQUEST);
        }

        $gameTable = $this->db->table('game');
        $room = $this->db->fetchOne("SELECT * FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        if ($room === null) {
            return $this->error('room_not_found', 'Target room does not exist.', Status::NOT_FOUND);
        }

        $usersTable = $this->db->table('users');
        $newCount = (int)($room['groomnums'] ?? 0) + 1;
        $this->db->update($gameTable, ['groomnums' => $newCount], 'groomid = ?', [$roomId]);
        $this->db->update($usersTable, ['roomid' => $roomId], 'uid = ?', [(int)$user['uid']]);

        return $this->ok([
            'roomId' => $roomId,
            'nums' => $newCount,
        ]);
    }

    public function leaveRoom(ServerRequestInterface $request, CurrentRoute $currentRoute): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $roomId = (int)($currentRoute->getArgument('id') ?? 0);
        $currentRoom = (int)($user['roomid'] ?? 0);
        if ($currentRoom <= 0 || ($roomId > 0 && $currentRoom !== $roomId)) {
            return $this->error('not_in_room', 'User is not in the specified room.', Status::CONFLICT);
        }

        $gameTable = $this->db->table('game');
        $usersTable = $this->db->table('users');
        $room = $this->db->fetchOne("SELECT * FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$currentRoom]);
        $closed = false;

        if ($room !== null) {
            $remaining = max(0, (int)($room['groomnums'] ?? 1) - 1);
            if ($remaining > 0) {
                $updates = ['groomnums' => $remaining];
                if ((string)($room['groomownid'] ?? '') === (string)$user['username']) {
                    $nextOwner = $this->db->fetchOne(
                        "SELECT username FROM `{$usersTable}` WHERE roomid = ? AND username != ? LIMIT 1",
                        [$currentRoom, (string)$user['username']]
                    );
                    if ($nextOwner !== null) {
                        $updates['groomownid'] = (string)$nextOwner['username'];
                    }
                }
                $this->db->update($gameTable, $updates, 'groomid = ?', [$currentRoom]);
            } else {
                $this->cleanupRoomResource($currentRoom);
                $this->db->execute("DELETE FROM `{$gameTable}` WHERE groomid = ?", [$currentRoom]);
                $closed = true;
            }
        }

        $this->db->update($usersTable, ['roomid' => 0], 'uid = ?', [(int)$user['uid']]);

        return $this->ok([
            'leftRoomId' => $currentRoom,
            'closed' => $closed,
        ]);
    }

    public function closeRoom(ServerRequestInterface $request, CurrentRoute $currentRoute): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $roomId = (int)($currentRoute->getArgument('id') ?? 0);
        if ($roomId <= 0 || (int)($user['roomid'] ?? 0) !== $roomId) {
            return $this->error('not_in_room', 'User is not inside this room.', Status::CONFLICT);
        }

        $gameTable = $this->db->table('game');
        $usersTable = $this->db->table('users');
        $room = $this->db->fetchOne("SELECT * FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        if ($room === null) {
            $this->db->update($usersTable, ['roomid' => 0], 'uid = ?', [(int)$user['uid']]);
            return $this->error('room_not_found', 'Target room does not exist.', Status::NOT_FOUND);
        }

        if ((string)($room['groomownid'] ?? '') !== (string)$user['username']) {
            return $this->error('room_close_limit', 'Only the room owner can close this room.', Status::FORBIDDEN);
        }
        if ((int)($room['gamestate'] ?? 0) > 10 && (int)($room['alivenum'] ?? 0) > 0) {
            return $this->error('room_close_limit2', 'Cannot close a room with active alive players.', Status::CONFLICT);
        }

        $this->db->update($usersTable, ['roomid' => 0], 'roomid = ?', [$roomId]);
        $this->cleanupRoomResource($roomId);
        $this->db->execute("DELETE FROM `{$gameTable}` WHERE groomid = ?", [$roomId]);

        return $this->ok([
            'closedRoomId' => $roomId,
        ]);
    }

    private function spawnRoomResource(int $roomId, int $mode, int $now): void
    {
        $cacheDir = rtrim($this->gameRoot, '/\\') . '/gamedata/cache';
        if (!is_dir($cacheDir)) {
            return;
        }
        $src = $cacheDir . "/gameresource_{$mode}.php";
        if (!is_file($src)) {
            $src = $cacheDir . '/gameresource_1.php';
        }
        if (!is_file($src)) {
            return;
        }
        $dst = $cacheDir . "/gameresource_room_{$roomId}.php";
        $tag = "// ⚛ 房间私有resource副本 room={$roomId} mode={$mode} generated={$now}（编辑不影响模式主文件/其他房间；关闭房间自动删除；本行勿删）\n";
        file_put_contents($dst, $tag . (string)file_get_contents($src));
    }

    private function cleanupRoomResource(int $roomId): void
    {
        $dst = rtrim($this->gameRoot, '/\\') . "/gamedata/cache/gameresource_room_{$roomId}.php";
        if (is_file($dst)) {
            @unlink($dst);
        }
    }

    /**
     * @return array<string, mixed>
     */
    private function loadRuntimeMeta(int $cfg): array
    {
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        $root = rtrim($this->gameRoot, '/\\') . '/';
        $roommodes = [1 => '常规模式', 2 => '快速模式'];
        $startmin = 1;
        $alivelimit = 30;
        if (is_file($root . 'gamedata/system.php')) {
            include $root . 'gamedata/system.php';
        }

        $max_rooms = 15;
        $ip_max_rooms = 2;
        $areaadd = 1;
        $areahour = 20;
        $arealimit = 3;
        $areaesc = 1;
        $gamblingon = 0;
        $winlimit = 50;
        $newslimit = 50;
        $cfgPath = $root . "gamedata/cache/gamecfg_{$cfg}.php";
        if (!is_file($cfgPath)) {
            $cfgPath = $root . 'gamedata/cache/gamecfg_1.php';
        }
        if (is_file($cfgPath)) {
            include $cfgPath;
        }

        $gstate = [];
        $gwin = [];
        $wthinfo = [];
        $typeinfo = [];
        $exdmginf = [];
        $nowep = '拳头';
        $gametitle = 'ACFUN 大 逃 杀';
        $resPath = $root . "gamedata/cache/resources_{$cfg}.php";
        if (!is_file($resPath)) {
            $resPath = $root . 'gamedata/cache/resources_1.php';
        }
        if (is_file($resPath)) {
            include $resPath;
        }

        return [
            'roomModes' => is_array($roommodes) ? $roommodes : [1 => '常规模式', 2 => '快速模式'],
            'gametitle' => $this->stripText((string)$gametitle),
            'startMin' => (int)$startmin,
            'aliveLimit' => (int)$alivelimit,
            'winLimit' => (int)$winlimit,
            'newsLimit' => (int)$newslimit,
            'maxRooms' => (int)$max_rooms,
            'ipMaxRooms' => (int)$ip_max_rooms,
            'areaAdd' => (int)$areaadd,
            'areaHour' => (int)$areahour,
            'areaLimit' => (int)$arealimit,
            'areaEsc' => (int)$areaesc,
            'gamblingon' => (int)$gamblingon,
            'nowep' => (string)$nowep,
            'gstate' => is_array($gstate) ? $gstate : [],
            'gwin' => is_array($gwin) ? $this->stripArray($gwin) : [],
            'wthinfo' => is_array($wthinfo) ? $this->stripArray($wthinfo) : [],
            'typeinfo' => is_array($typeinfo) ? $this->stripArray($typeinfo) : [],
            'exdmginf' => is_array($exdmginf) ? $this->stripArray($exdmginf) : [],
            'chatinfo' => is_array($chatinfo ?? null) ? $this->stripArray($chatinfo) : [0 => '全员', 1 => '队伍', 2 => '剧情', 3 => '遗言', 4 => '公告', 5 => '系统'],
        ];
    }

    /**
     * @param array<int|string, mixed> $arr
     * @return array<int|string, mixed>
     */
    private function stripArray(array $arr): array
    {
        $out = [];
        foreach ($arr as $k => $v) {
            $out[$k] = is_string($v) ? $this->stripText($v) : (is_array($v) ? $this->stripArray($v) : $v);
        }
        return $out;
    }

    private function readNoticeHtml(string $relativePath): string
    {
        $path = rtrim($this->gameRoot, '/\\') . '/' . ltrim($relativePath, '/\\');
        if (!is_file($path)) {
            return '';
        }
        $raw = trim((string)file_get_contents($path));
        if ($raw === '') {
            return '';
        }
        $raw = (string)preg_replace('/<script\b[^>]*>.*?<\/script>/is', '', $raw);
        return $raw;
    }

    /**
     * @return array<int|string, string>
     */
    private function loadClubSkillsNames(int $cfg): array
    {
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        $cskills = [];
        $root = rtrim($this->gameRoot, '/\\') . '/';
        $path = $root . "gamedata/cache/clubskills_{$cfg}.php";
        if (!is_file($path)) {
            $path = $root . 'gamedata/cache/clubskills_1.php';
        }
        if (is_file($path)) {
            include $path;
        }
        $out = [];
        if (is_array($cskills)) {
            foreach ($cskills as $k => $v) {
                if (is_array($v) && isset($v['name'])) {
                    $out[$k] = $this->stripText((string)$v['name']);
                }
            }
        }
        return $out;
    }

    /**
     * Format legacy `newsinfo` rows into structured lines matching `include/news.func.php`.
     *
     * @param array<string, mixed> $row
     * @param array<string, mixed> $meta
     * @param array<int, string> $plsinfo
     * @param array<int|string, string> $titles
     * @param array<int|string, string> $cskills
     * @return array{text: string, tone: string}|null
     */
    private function formatNewsEntry(array $row, array $meta, array $plsinfo, array $titles, array $cskills): ?array
    {
        $ts = (int)($row['time'] ?? 0);
        $clock = date('G时i分s秒', $ts);
        $news = (string)($row['news'] ?? '');
        $a = (string)($row['a'] ?? '');
        $b = (string)($row['b'] ?? '');
        $c = (string)($row['c'] ?? '');
        $d = (string)($row['d'] ?? '');
        $e = (string)($row['e'] ?? '');

        $pls = static fn ($id): string => $plsinfo[(int)$id] ?? ('地点#' . $id);
        $wth = static fn ($id): string => (string)($meta['wthinfo'][(int)$id] ?? (string)$id);
        $typeLabel = static fn ($id): string => (string)($meta['typeinfo'][(int)$id] ?? '');
        $stripNick = function (string $val) use ($titles): array {
            if ($val !== '' && strpos($val, '|') !== false) {
                [$tid, $name] = explode('|', $val, 2);
                $label = isset($titles[$tid]) ? $titles[$tid] : $tid;
                return [$name, trim($label . ' ' . $name)];
            }
            return [$val, $val];
        };

        if ($news === 'itembuy') {
            return null;
        }
        if ($news === 'newgame') {
            return ['text' => "{$clock}，第{$a}回常磐大逃杀开始！（天气：{$wth($b)}）", 'tone' => 'red'];
        }
        if ($news === 'newroomgame') {
            $modeLabel = (string)($meta['roomModes'][(int)$b] ?? '房间模式');
            return ['text' => "{$clock}，{$a}开启了第{$c}回{$modeLabel}！", 'tone' => 'red'];
        }
        if ($news === 'gameover') {
            $winText = (string)($meta['gwin'][(int)$c] ?? (string)$c);
            return ['text' => "{$clock}，第{$a}回游戏结束：{$winText}" . ($b !== '' ? "（胜者：{$b}）" : ''), 'tone' => 'yellow'];
        }
        if ($news === 'roomgameover') {
            $winText = (string)($meta['gwin'][(int)$c] ?? (string)$c);
            return ['text' => "{$clock}，房间内第{$a}回游戏结束：{$winText}" . ($b !== '' ? "（胜者：{$b}）" : ''), 'tone' => 'yellow'];
        }
        if ($news === 'newpc') {
            return ['text' => "{$clock}，{$a}({$b})进入了大逃杀战场", 'tone' => 'yellow'];
        }
        if ($news === 'newgm') {
            return ['text' => "{$clock}，管理员-{$a}({$b})华丽地乱入了战场", 'tone' => 'yellow'];
        }
        if ($news === 'teammake') {
            return ['text' => "{$clock}，{$b}创建了队伍{$a}", 'tone' => 'yellow'];
        }
        if ($news === 'teamjoin') {
            return ['text' => "{$clock}，{$b}加入了队伍{$a}", 'tone' => 'yellow'];
        }
        if ($news === 'teamquit') {
            return ['text' => "{$clock}，{$b}退出了队伍{$a}", 'tone' => 'red'];
        }
        if ($news === 'senditem') {
            return ['text' => "{$clock}，{$a}将 {$c} 赠送给了{$b}", 'tone' => 'lime'];
        }
        if ($news === 'addarea') {
            $names = [];
            foreach (explode('_', $a) as $ar) {
                if ($ar !== '') {
                    $names[] = $pls($ar);
                }
            }
            return ['text' => "{$clock}，增加禁区：" . implode('、', $names) . "【天气：{$wth($b)}】", 'tone' => 'default'];
        }
        if ($news === 'hack') {
            return ['text' => "{$clock}，{$a}启动了hack程序，全部禁区解除！", 'tone' => 'yellow'];
        }
        if ($news === 'hack2') {
            return ['text' => "{$clock}，{$a}启动了救济程序，全部禁区解除！", 'tone' => 'yellow'];
        }
        if ($news === 'combo') {
            return ['text' => "{$clock}，游戏进入连斗阶段！", 'tone' => 'red'];
        }
        if ($news === 'comboupdate') {
            return ['text' => "{$clock}，连斗判断死亡数修正为{$a}人，当前死亡数为{$b}人！", 'tone' => 'yellow'];
        }
        if ($news === 'duel') {
            return ['text' => "{$clock}，游戏进入死斗阶段！", 'tone' => 'red'];
        }
        if (strpos($news, 'end') === 0 && strlen($news) === 4) {
            $endMap = [
                'end0' => ['游戏出现故障，意外结束', 'red'],
                'end1' => ['参与者全部死亡！', 'red'],
                'end2' => ["优胜者——{$a}！", 'yellow'],
                'end3' => ["{$a}解除了精神锁定，游戏紧急中止", 'yellow'],
                'end4' => ['无人参加，游戏自动结束', 'red'],
                'end5' => ["{$a}引爆了核弹，毁坏了虚拟战场", 'red'],
                'end6' => ['本局游戏被GM中止', 'red'],
                'end7' => ["{$a}达成了自己的存在意义，开启了虚拟幻境的下一个篇章。", 'rainbow'],
            ];
            if (isset($endMap[$news])) {
                return ['text' => "{$clock}，" . $endMap[$news][0], 'tone' => $endMap[$news][1]];
            }
        }
        if ($news === 'revival') {
            return ['text' => "{$clock}，{$a}涅槃重生了！", 'tone' => 'lime'];
        }
        if ($news === 'aurora_revival') {
            return ['text' => "{$clock}，{$a}在奥罗拉的作用下原地复活了！", 'tone' => 'lime'];
        }
        if ($news === 'wth18_revival') {
            return ['text' => "{$clock}，{$a}在光玉们的帮助下原地复活了！", 'tone' => 'lime'];
        }
        if (strpos($news, 'death') === 0) {
            [$rawNameA, $dispA] = $stripNick($a);
            [, $dispC] = $stripNick($c);
            $dname = trim(($typeLabel((int)$b) ?: $typeLabel(0)) . ' ' . $rawNameA);
            $lw = $e !== '' ? "【{$dname}：“{$e}”】" : "【{$dname} 什么都没说就死去了】";
            $nowep = (string)($meta['nowep'] ?? '拳头');
            $cause = match ($news) {
                'death11' => "{$dispA}因滞留在禁区【{$pls($c)}】死亡",
                'death12' => "{$dispA}因毒发死亡",
                'death13' => "{$dispA}因意外事故死亡",
                'death14' => "{$dispA}因入侵禁区系统失败死亡",
                'death15' => "{$dispA}被时空特使强行消除",
                'death16' => "{$dispA}被由理直接拉入SSS团",
                'death17' => "{$dispA}被冰雹砸死",
                'death18' => "{$dispA}因烧伤发作死亡",
                'death20' => "{$dispA}被{$dispC}用{$nowep}击飞",
                'death21' => "{$dispA}被{$dispC}使用{$d}殴打致死",
                'death22' => "{$dispA}被{$dispC}使用{$d}斩杀",
                'death23' => "{$dispA}被{$dispC}使用{$d}射杀",
                'death24' => "{$dispA}被{$dispC}投掷{$d}致死",
                'death25' => "{$dispA}被{$dispC}埋设{$d}伏击炸死",
                'death26' => $c !== '' ? "{$dispA}因食用了{$dispC}下毒的{$d}被毒死" : "{$dispA}因食用了有毒的{$d}被毒死",
                'death27' => (trim($c) !== '') ? "{$dispA}因触发了{$dispC}设置的陷阱{$d}被杀死" : "{$dispA}因触发了陷阱{$d}被杀死",
                'death28' => "{$dispA}因{$d}意外身亡",
                'death29' => "{$dispA}被{$dispC}发动{$d}以灵力杀死",
                'death30' => "{$dispA}因误触伪装成核弹按钮的蛋疼机关被炸死",
                'death31' => "{$dispA}因L5发作自己挠破喉咙身亡！",
                'death32' => "躲藏于{$pls($c)}的{$dispA}挂机时间过长，被在外等待的愤怒的玩家们私刑处死！",
                'death33' => "{$dispA}因卷入特殊部队『天使』的实弹演习，被坠落的少女和机体“亲吻”而死",
                'death34' => "{$dispA}因摄入过量突变药剂，身体组织崩解而死！",
                'death35', 'death38' => "{$dispA}因为敌意过剩，被虚拟意识救♀济！",
                'death36' => "{$dispA}因为敌意过剩，被虚拟意识腰★斩！",
                'death37' => "{$dispA}因为敌意过剩，被虚拟意识断★头！",
                'death39' => "{$dispA}在与{$dispC}的战斗中因武器反噬意外身亡",
                'death40' => "{$dispA}被御柱创死了！",
                'death42' => "{$dispA}活用了单人脱出程序机构，提前离开了虚拟幻境！",
                'death44' => "{$dispA}因为提取过于强大的力量而透支了生命",
                'death45' => "{$dispA}在战斗中引爆代码片段而炸死了自己",
                'death50' => "{$dispA}牺牲了自己，在虚拟幻境的天空中炸出了一片红霞！",
                default => "{$dispA}因不明原因死亡",
            };
            return ['text' => "{$clock}，{$cause} {$lw}", 'tone' => $news === 'death50' ? 'rainbow' : 'red'];
        }
        if ($news === 'poison') {
            return ['text' => "{$clock}，{$a}食用了{$b}下毒的{$c}", 'tone' => 'purple'];
        }
        if ($news === 'trap') {
            return ['text' => "{$clock}，{$a}中了{$b}设置的陷阱{$c}", 'tone' => 'red'];
        }
        if ($news === 'trapmiss') {
            return ['text' => "{$clock}，{$a}回避了{$b}设置的陷阱{$c}", 'tone' => 'yellow'];
        }
        if ($news === 'trapdef') {
            return ['text' => "{$clock}，{$a}依靠迎击装备抵御了{$b}设置的陷阱{$c}的伤害", 'tone' => 'yellow'];
        }
        if ($news === 'duelkey') {
            return ['text' => "{$clock}，{$a}使用了{$b}，启动了死斗程序！", 'tone' => 'yellow'];
        }
        if ($news === 'corpseclear') {
            return ['text' => "{$clock}，{$a}使用了凸眼鱼，{$b}具尸体被吸走了！", 'tone' => 'lime'];
        }
        if ($news === 'wthchange') {
            return ['text' => "{$clock}，{$a}使用了{$c}，天气变成了{$wth($b)}！", 'tone' => 'lime'];
        }
        if ($news === 'wthfail') {
            return ['text' => "{$clock}，{$a}使用了{$c}，但是天气并未发生改变！", 'tone' => 'lime'];
        }
        if ($news === 'wth18end') {
            return ['text' => "{$clock}，光玉雨停下了……", 'tone' => 'grey'];
        }
        if ($news === 'itemmix') {
            return ['text' => "{$clock}，{$a}合成了{$b}", 'tone' => 'lime'];
        }
        if ($news === 'syncmix') {
            return ['text' => "{$clock}，{$a}同调合成了{$b}", 'tone' => 'lime'];
        }
        if ($news === 'overmix') {
            return ['text' => "{$clock}，{$a}超量合成了{$b}", 'tone' => 'lime'];
        }
        if ($news === 'mixfail') {
            return ['text' => "{$clock}，{$a}合成游戏王卡牌失败，素材全部消失！真是大快人心啊！", 'tone' => 'red'];
        }
        if ($news === 'song') {
            return ['text' => "{$clock}，{$a}在{$b}歌唱了{$c}。", 'tone' => 'yellow'];
        }
        if ($news === 'damage') {
            return ['text' => "{$clock}，{$a}", 'tone' => 'clan'];
        }
        if ($news === 'addnpc') {
            return ['text' => "{$clock}，{$a}乱入战场！", 'tone' => 'yellow'];
        }
        if ($news === 'addnpcs') {
            return ['text' => "{$clock}，{$b}名{$a}乱入战场！", 'tone' => 'yellow'];
        }
        if ($news === 'evonpc') {
            if ($a === 'Dark Force幼体') {
                $txt = "{$c}击杀了{$a}，却没料到这只是幻影……{$b}的封印已经被破坏了！";
            } elseif ($a === '小莱卡') {
                $txt = "{$c}击杀了{$a}，却发现这只是幻象……真正的{$b}受到惊动，方才加入战场！";
            } else {
                $txt = "{$c}击杀了{$a}，却发现对方展现出了第二形态：{$b}！";
            }
            return ['text' => "{$clock}，{$txt}", 'tone' => 'lime'];
        }
        if ($news === 'emix_success') {
            return ['text' => "{$clock}，{$a}用零散的元素组合出了{$b}！", 'tone' => 'yellow'];
        }
        if ($news === 'emix_failed') {
            return ['text' => "{$clock}，{$a}试图把零散的元素重新组合起来，但是失败了！", 'tone' => 'red'];
        }
        if ($news === 'present') {
            return ['text' => "{$clock}，{$a}打开了{$b}，获得了{$c}！", 'tone' => 'yellow'];
        }
        if (strpos($news, 'ask_') === 0) {
            $ask = substr($news, 4);
            $aname = $cskills[$ask] ?? $ask;
            return ['text' => "{$clock}，{$a}发动了技能「{$aname}」！", 'tone' => 'lime'];
        }
        if (strpos($news, 'bsk_') === 0) {
            $bsk = substr($news, 4);
            $bname = $cskills[$bsk] ?? $bsk;
            return ['text' => "{$clock}，{$a}对{$b}发动了技能「{$bname}」！", 'tone' => 'clan'];
        }
        if (strpos($news, 'c37_') === 0) {
            return ['text' => "{$clock}，{$a}触发了事件 {$news}（{$b}）", 'tone' => 'yellow'];
        }

        $extraMap = [
            'npcmove' => ["{$a}使{$b}的位置移动了！", 'default'],
            'alive' => ["{$a}被神北 小毬许愿复活", 'yellow'],
            'delcp' => ["{$a}的尸体被时空特使别动队销毁了", 'red'],
            'cstick' => ["{$a}把{$b}作为武器抡了起来！", 'red'],
            'editpc' => ["{$a}遭到了黑幕的生化改造！", 'red'],
            'suisidefail' => ["{$a}注射了H173，却由于RP太高进入了发狂状态！！", 'red'],
            'inf' => ["{$a}的攻击致使{$b}" . ((string)($meta['exdmginf'][$c] ?? $c)) . '了', 'red'],
            'secphase' => ["{$a}使用了挑战者之证，让3名幻影执行官加入了战场！", 'lime'],
            'thiphase' => ["{$a}触发了对虚拟现实的救济！虚拟意识已经在■■■■活性化！", 'lime'],
            'dfphase' => ["{$a}使用了黑色碎片，让1名未知存在加入了战场！", 'lime'],
            'dfsecphase' => ["{$a}闯了大祸，打破了Dark Force的封印！", 'lime'],
            'key0' => ["{$a}释放了少量被封印的NPC存在！", 'lime'],
            'key1' => ["{$a}释放了第一批被封印的NPC存在！", 'lime'],
            'key2' => ["{$a}释放了第二批被封印的NPC存在！", 'lime'],
            'key3' => ["{$a}出于未知原因，在战场上部署了更多的种火！", 'lime'],
            'fsmove' => ["{$a}在【{$pls($c)}】移动了全部种火NPC的位置！", 'lime'],
            'keyuu' => ["{$a}在【{$pls($c)}】向红暮和蓝凝发起了挑战！", 'lime'],
            'newwep' => ["{$a}使用了{$b}，改造了{$c}！", 'lime'],
            'newwep2' => ["{$a}使用了{$b}，强化了{$c}！", 'lime'],
            'depot_save' => ["{$a}向安全箱中存入了道具{$b}。", 'grey'],
            'depot_load' => ["{$a}从安全箱中取出了道具{$b}。", 'grey'],
            'loot_depot' => ["{$a}将{$b}生前存放在安全箱里的东西转移到了自己的名下。", 'grey'],
            'cdestroy' => ["{$a}把{$b}的尸体销毁了", 'red'],
            'cesplit' => ["{$a}把{$b}的尸体提炼成了元素", 'red'],
            'ctozombie' => ["{$a}把{$b}的尸体转化成了灵俑...", 'grey'],
            'gpost' => ["{$a}为{$c}赞助了{$e}份{$b}！正送往【{$pls($d)}】", 'sienna'],
            'gpost_success' => ["{$a}向{$c}赞助的{$b}已成功送达！", 'sienna'],
            'gpost_failed' => ["{$a}向场内玩家赞助的{$b}被人半路截走了！", 'sienna'],
        ];
        if (isset($extraMap[$news])) {
            return ['text' => "{$clock}，" . $extraMap[$news][0], 'tone' => $extraMap[$news][1]];
        }

        $parts = array_values(array_filter([$news, $a, $b, $c, $d], static fn (string $v): bool => $v !== ''));
        return ['text' => "{$clock}，" . implode(', ', $parts), 'tone' => 'default'];
    }

    /**
     * @param array<string, mixed> $row
     * @param array<string, mixed> $meta
     * @param array<int|string, string> $titles
     * @return array<string, mixed>
     */
    private function enrichWinnerRow(array $row, array $meta, array $titles): array
    {
        $gid = (int)($row['gid'] ?? 0);
        $gd = ((string)($row['gd'] ?? 'm')) === 'f' ? 'f' : 'm';
        $teamMateRaw = (string)($row['teamMate'] ?? '');
        $teamMembers = array_values(array_filter(explode('+', $teamMateRaw), static fn (string $m): bool => $m !== ''));
        $isTeam = $teamMateRaw !== '';
        $nickKey = (string)($row['nick'] ?? '0');
        $wmode = (int)($row['wmode'] ?? 0);
        $getime = (int)($row['getime'] ?? 0);

        $row['gid'] = $gid;
        $row['wmode'] = $wmode;
        $row['wmodeLabel'] = (string)($meta['gwin'][$wmode] ?? (string)$wmode);
        $row['nickLabel'] = isset($titles[$nickKey]) ? (string)$titles[$nickKey] : $nickKey;
        $row['isTeam'] = $isTeam;
        $row['teamMembers'] = $teamMembers;
        $row['iconImg'] = $isTeam
            ? ('t_' . (int)($row['teamIcon'] ?? 0) . '.gif')
            : ($gd . '_' . (int)($row['icon'] ?? 0) . '.gif');
        $row['date'] = $getime > 0 ? date('Y-m-d', $getime) : '';
        $row['time'] = $getime > 0 ? date('H:i:s', $getime) : '';
        $row['replays'] = $this->findWinnerReplays($gid);

        return $row;
    }

    /**
     * @return array<int, array{label: string, href: string}>
     */
    private function findWinnerReplays(int $gid): array
    {
        if ($gid <= 0) {
            return [];
        }
        $pubDir = rtrim($this->gameRoot, '/\\') . "/public/records/{$gid}";
        if (!is_dir($pubDir)) {
            return [];
        }
        $files = array_merge(
            glob($pubDir . '/*/*.gz') ?: [],
            glob($pubDir . '/*.gz') ?: []
        );
        sort($files, SORT_STRING);
        $replays = [];
        $seen = [];
        foreach ($files as $file) {
            $rel = ltrim(str_replace(['\\', $pubDir], ['/', ''], $file), '/');
            if ($rel === '' || isset($seen[$rel])) {
                continue;
            }
            $seen[$rel] = true;
            $label = preg_replace('/\.gz$/i', '', $rel) ?? $rel;
            $replays[] = [
                'label' => $label,
                'href' => "/records/{$gid}/{$rel}",
            ];
        }
        return $replays;
    }

    private function hasArchivedWinnerNews(int $gid): bool
    {
        $bakDir = rtrim($this->gameRoot, '/\\') . '/gamedata/bak/';
        return is_file($bakDir . "{$gid}_newsinfo.html") || is_file($bakDir . "{$gid}_newsinfo.htm");
    }

    /**
     * @return array<int, array{text: string, tone: string}>
     */
    private function loadArchivedWinnerNews(int $gid): array
    {
        $bakDir = rtrim($this->gameRoot, '/\\') . '/gamedata/bak/';
        $file = is_file($bakDir . "{$gid}_newsinfo.html")
            ? $bakDir . "{$gid}_newsinfo.html"
            : $bakDir . "{$gid}_newsinfo.htm";
        if (!is_file($file)) {
            return [];
        }
        $raw = (string)file_get_contents($file);
        $raw = (string)preg_replace('/<script\b[^>]*>.*?<\/script>/is', '', $raw);
        $chunks = preg_split('/<li\b[^>]*>|<br\s*\/?>|\r?\n/i', $raw) ?: [];
        $lines = [];
        foreach ($chunks as $chunk) {
            $tone = 'default';
            if (preg_match('/class="?(red|yellow|lime|clan|purple|orange|grey|rainbow|minirainbow|sienna)"?/i', $chunk, $m)) {
                $tone = strtolower($m[1]);
            }
            $text = $this->stripText($chunk);
            if ($text !== '') {
                $lines[] = ['text' => $text, 'tone' => $tone];
            }
        }
        return $lines;
    }

    /**
     * @return array<int|string, string>
     */
    private function loadTitlesList(): array
    {
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        $titles_list = [];
        $path = rtrim($this->gameRoot, '/\\') . '/gamedata/cache/titles_1.php';
        if (is_file($path)) {
            include $path;
        }
        return is_array($titles_list) ? $titles_list : [];
    }

    /**
     * Resolve active room map metadata honoring live rotated branches & Quick Mode drawn subsets in `game.mapinfo`.
     *
     * @param array<string, mixed>|null $gameRow
     * @return array{plsinfo: array<int, string>, xyinfo: array<int, string>, branch: array<int, int>, rotationActive: bool}
     */
    private function resolveRoomMapState(?array $gameRow, int $cfg): array
    {
        $static = $this->loadMapMetaJson($cfg);
        $rawMapInfo = $gameRow['mapinfo'] ?? null;
        $mapinfo = [];
        if (is_array($rawMapInfo)) {
            $mapinfo = $rawMapInfo;
        } elseif (is_string($rawMapInfo) && $rawMapInfo !== '') {
            $decoded = json_decode($rawMapInfo, true);
            if (is_array($decoded)) {
                $mapinfo = $decoded;
            }
        }

        if (empty($mapinfo['plsinfo']) || !is_array($mapinfo['plsinfo'])) {
            $plsOut = [];
            foreach ($static['plsinfo'] as $id => $name) {
                $plsOut[(int)$id] = $this->stripText((string)$name);
            }
            $xyOut = [];
            foreach ($static['xyinfo'] as $id => $xy) {
                $xyOut[(int)$id] = (string)$xy;
            }
            return [
                'plsinfo' => $plsOut,
                'xyinfo' => $xyOut,
                'branch' => [],
                'rotationActive' => false,
            ];
        }

        $branchMap = [];
        if (!empty($mapinfo['branch']) && is_array($mapinfo['branch'])) {
            foreach ($mapinfo['branch'] as $id => $bid) {
                $branchMap[(int)$id] = (int)$bid;
            }
        }

        $plsOut = [];
        $xyOut = [];
        $root = rtrim($this->gameRoot, '/\\') . '/';
        foreach ($mapinfo['plsinfo'] as $id => $name) {
            $mid = (int)$id;
            $plsOut[$mid] = $this->stripText((string)$name);
            $xy = isset($mapinfo['xyinfo'][$id]) ? (string)$mapinfo['xyinfo'][$id] : '';
            if ($xy === '' && isset($branchMap[$mid])) {
                $bid = $branchMap[$mid];
                $padded = sprintf('%02d', $mid);
                $mPath = $root . "gamedata/config/maps_{$cfg}/map_{$padded}.json";
                if (!is_file($mPath)) {
                    $mPath = $root . "gamedata/config/maps_1/map_{$padded}.json";
                }
                if (is_file($mPath)) {
                    $mJson = json_decode((string)file_get_contents($mPath), true);
                    if (is_array($mJson['branches'][$bid] ?? null)) {
                        $xy = (string)($mJson['branches'][$bid]['xyinfo'] ?? '');
                    }
                }
            }
            if ($xy === '') {
                $xy = (string)($static['xyinfo'][$mid] ?? '');
            }
            $xyOut[$mid] = $xy;
        }

        return [
            'plsinfo' => $plsOut,
            'xyinfo' => $xyOut,
            'branch' => $branchMap,
            'rotationActive' => $branchMap !== [],
        ];
    }

    /**
     * @return array{plsinfo: array<int, string>, xyinfo: array<int, string>}
     */
    private function loadMapMetaJson(int $cfg): array
    {
        $root = rtrim($this->gameRoot, '/\\') . '/';
        $path = $root . "gamedata/config/map_meta_{$cfg}.json";
        if (!is_file($path)) {
            $path = $root . 'gamedata/config/map_meta_1.json';
        }
        $plsinfo = [];
        $xyinfo = [];
        if (is_file($path)) {
            $data = json_decode((string)file_get_contents($path), true);
            if (is_array($data)) {
                $plsinfo = is_array($data['plsinfo'] ?? null) ? $data['plsinfo'] : [];
                $xyinfo = is_array($data['xyinfo'] ?? null) ? $data['xyinfo'] : [];
                if ($plsinfo === [] && is_array($data['maps'] ?? null)) {
                    foreach ($data['maps'] as $idx => $branches) {
                        if (is_array($branches) && isset($branches[0]) && is_array($branches[0])) {
                            $plsinfo[(int)$idx] = (string)($branches[0]['plsinfo'] ?? '');
                            $xyinfo[(int)$idx] = (string)($branches[0]['xyinfo'] ?? '');
                        }
                    }
                }
            }
        }
        return ['plsinfo' => $plsinfo, 'xyinfo' => $xyinfo];
    }

    private function stripText(string $html): string
    {
        return trim(html_entity_decode(strip_tags($html), ENT_QUOTES | ENT_HTML5, 'UTF-8'));
    }
}
