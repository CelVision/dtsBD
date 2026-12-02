<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Controller\Api;

use NMForce\PHPDTS\Engine\Config\ConfigRepository;
use NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec;
use NMForce\PHPDTS\Service\ApiAuthService;
use NMForce\PHPDTS\Service\ApiDatabase;
use Psr\Http\Message\ResponseInterface;
use Psr\Http\Message\ServerRequestInterface;
use Yiisoft\DataResponse\DataResponseFactoryInterface;
use Yiisoft\Http\Status;

/**
 * Stateless REST controller replicating legacy `valid.php` character entry flow (`/api/v2/game/entry`).
 */
final class GameEntryController extends AbstractApiController
{
    private const GAME_FOUNDER = '胶冻';
    private const TEMP_T1_LIST = [6, 10, 11, 12, 13, 19];
    private const FIXED_T2_LIST = [0, 1, 2, 3, 4, 5, 9, 7, 8];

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

    public function show(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $roomId = max(0, (int)($user['roomid'] ?? 0));
        $gameTable = $this->db->table('game');
        $gameRow = $this->db->fetchOne("SELECT * FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        $cfg = $gameRow !== null ? max(1, (int)($gameRow['gamecfg'] ?? 1)) : 1;
        $meta = $this->loadEntryMeta($cfg);

        $gamestate = (int)($gameRow['gamestate'] ?? 0);
        $validnum = (int)($gameRow['validnum'] ?? 0);
        $validlimit = (int)$meta['validlimit'];
        $groupid = (int)($user['groupid'] ?? 0);
        $username = (string)($user['username'] ?? '');

        $playersTable = $this->db->roomTable($roomId, 'players');
        $existingPlayer = null;
        try {
            $existingPlayer = $this->db->fetchOne(
                "SELECT pid FROM `{$playersTable}` WHERE name = ? AND type = 0 LIMIT 1",
                [$username]
            );
        } catch (\Throwable) {
            $existingPlayer = null;
        }

        $sanitized = $this->auth->sanitizeUser($user);
        $ownedNicks = isset($sanitized['nicksrev']['nicks']) && is_array($sanitized['nicksrev']['nicks'])
            ? array_values(array_map('intval', $sanitized['nicksrev']['nicks']))
            : [0];
        if (!in_array(0, $ownedNicks, true)) {
            array_unshift($ownedNicks, 0);
        }

        $nickList = [];
        foreach ($ownedNicks as $nid) {
            $nickList[] = [
                'id' => $nid,
                'title' => $this->stripText((string)($meta['titles_list'][$nid] ?? ('头衔 #' . $nid))),
                'desc' => $this->stripText((string)($meta['title_desc'][$nid]['title'] ?? '')),
            ];
        }

        [$t1List, $t2List] = $this->computeAvailableClubs($user, $roomId, (int)($gameRow['gamenum'] ?? 0));
        $formatClubs = fn (array $ids): array => array_map(
            fn (int $cid): array => [
                'id' => $cid,
                'title' => $this->stripText((string)($meta['clubinfo'][$cid] ?? ('社团 #' . $cid))),
            ],
            $ids
        );

        $blockReason = null;
        if ($existingPlayer !== null) {
            $blockReason = 'already_in_game';
        } elseif ($gamestate < 20) {
            $blockReason = 'no_start';
        } elseif ($gamestate >= 30 && $groupid < 6 && $username !== self::GAME_FOUNDER) {
            $blockReason = 'valid_stop';
        } elseif ($validnum >= $validlimit) {
            $blockReason = 'player_limit';
        }

        return $this->ok([
            'roomId' => $roomId,
            'cfg' => $cfg,
            'gamenum' => (int)($gameRow['gamenum'] ?? 0),
            'gamestate' => $gamestate,
            'validnum' => $validnum,
            'validlimit' => $validlimit,
            'alreadyInGame' => $existingPlayer !== null,
            'canEnter' => $blockReason === null,
            'blockReason' => $blockReason,
            'name' => $username,
            'gender' => ((string)($user['gender'] ?? 'm')) === 'f' ? 'f' : 'm',
            'icon' => (int)($user['icon'] ?? 0),
            'iconlimit' => $meta['iconlimit'],
            'icons' => range(0, max(0, $meta['iconlimit'])),
            'nick' => (int)($user['nick'] ?? 0),
            'nickList' => $nickList,
            'normalGiftList' => $formatClubs($t2List),
            'specialGiftList' => $formatClubs($t1List),
            'motto' => (string)($user['motto'] ?? ''),
            'killMessage' => (string)($user['killmsg'] ?? ''),
            'lastWord' => (string)($user['lastword'] ?? ''),
            'gameUrl' => '/game.php',
        ]);
    }

    public function enter(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $roomId = max(0, (int)($user['roomid'] ?? 0));
        $gameTable = $this->db->table('game');
        $gameRow = $this->db->fetchOne("SELECT * FROM `{$gameTable}` WHERE groomid = ? LIMIT 1", [$roomId]);
        if ($gameRow === null) {
            return $this->error('game_not_found', 'Target game state row was not found.', Status::NOT_FOUND);
        }

        $cfg = max(1, (int)($gameRow['gamecfg'] ?? 1));
        $meta = $this->loadEntryMeta($cfg);
        $gamestate = (int)($gameRow['gamestate'] ?? 0);
        $validnum = (int)($gameRow['validnum'] ?? 0);
        $alivenum = (int)($gameRow['alivenum'] ?? 0);
        $validlimit = (int)$meta['validlimit'];
        $groupid = (int)($user['groupid'] ?? 0);
        $username = (string)($user['username'] ?? '');

        if ($gamestate < 20) {
            return $this->error('no_start', 'Game has not started yet.', Status::CONFLICT);
        }
        if ($gamestate >= 30 && $groupid < 6 && $username !== self::GAME_FOUNDER) {
            return $this->error('valid_stop', 'Game entry is closed.', Status::FORBIDDEN);
        }
        if ($validnum >= $validlimit) {
            return $this->error('player_limit', 'Maximum valid players reached.', Status::CONFLICT);
        }

        $playersTable = $this->db->roomTable($roomId, 'players');
        $existing = $this->db->fetchOne("SELECT pid FROM `{$playersTable}` WHERE name = ? AND type = 0 LIMIT 1", [$username]);
        if ($existing !== null) {
            return $this->error('player_exist', 'Character already exists in the current match.', Status::CONFLICT);
        }

        $body = $this->parseBody($request);
        $gd = ((string)($body['gender'] ?? ($user['gender'] ?? 'm'))) === 'f' ? 'f' : 'm';
        $icon = max(0, min($meta['iconlimit'], (int)($body['icon'] ?? ($user['icon'] ?? 0))));
        if ($icon === 0) {
            $icon = mt_rand(1, max(1, $meta['iconlimit']));
        }

        $sanitized = $this->auth->sanitizeUser($user);
        $ownedNicks = isset($sanitized['nicksrev']['nicks']) && is_array($sanitized['nicksrev']['nicks'])
            ? array_values(array_map('intval', $sanitized['nicksrev']['nicks']))
            : [0];
        if (!in_array(0, $ownedNicks, true)) {
            $ownedNicks[] = 0;
        }
        $nick = (int)($body['nick'] ?? ($user['nick'] ?? 0));
        if (!in_array($nick, $ownedNicks, true)) {
            $nick = in_array(0, $ownedNicks, true) ? 0 : 120;
        }

        $motto = mb_substr(trim((string)($body['motto'] ?? ($user['motto'] ?? ''))), 0, 30, 'UTF-8');
        $killmsg = mb_substr(trim((string)($body['killMessage'] ?? ($body['killmsg'] ?? ($user['killmsg'] ?? '')))), 0, 30, 'UTF-8');
        $lastword = mb_substr(trim((string)($body['lastWord'] ?? ($body['lastword'] ?? ($user['lastword'] ?? '')))), 0, 30, 'UTF-8');

        [$t1List, $t2List] = $this->computeAvailableClubs($user, $roomId, (int)($gameRow['gamenum'] ?? 0));
        $reqClub = (int)($body['club'] ?? 0);
        $clubMode = (string)($body['clubMode'] ?? '');
        if ($reqClub > 0 && !in_array($reqClub, $t1List, true) && !in_array($reqClub, $t2List, true)) {
            $reqClub = 17;
        }

        $usersTable = $this->db->table('users');
        $gamenum = (int)($gameRow['gamenum'] ?? 0);
        $this->db->update($usersTable, [
            'gender' => $gd,
            'nick' => (string)$nick,
            'icon' => $icon,
            'motto' => $motto,
            'killmsg' => $killmsg,
            'lastword' => $lastword,
            'lastgame' => $gamenum,
        ], 'uid = ?', [(int)$user['uid']]);

        $now = time();
        $validnum++;
        $alivenum++;
        $sNo = $validnum;
        $hp = $mhp = $meta['hplimit'];
        $sp = $msp = $meta['splimit'];
        $rand = mt_rand(0, 15);
        $att = 95 + $rand;
        $def = 105 - $rand;
        $areanum = (int)($gameRow['areanum'] ?? 0);
        $exp = ($areanum + ($cfg === 2 ? 2 : 0)) * 20;
        $money = 20;
        $wp = $wk = $wg = $wc = $wd = $wf = 0;

        if ($reqClub === -1 || $clubMode === 'random') {
            $club = $this->rollRandomClub($hp, $mhp, $att, $def, $money, $wp, $wk, $wg, $wc, $wd, $wf);
        } else {
            $club = max(0, $reqClub);
        }

        $clbpara = [
            'valid_bgmbook' => $meta['regularBgm'],
            'bgmbook' => $meta['regularBgm'],
            'noskip_dialogue' => 'opening',
            'randver1' => mt_rand(1, 128),
            'randver2' => mt_rand(1, 256),
            'randver3' => mt_rand(1, 1024),
        ];

        $cfgRepo = new ConfigRepository($cfg, $roomId, rtrim($this->gameRoot, '/\\') . '/');
        $equipTiers = $cfgRepo->getTieredLootPool('randomequip', $cfg)['tiers'] ?? [];
        $foodPool = is_array($equipTiers['food'] ?? null) ? $equipTiers['food'] : [];
        $weapPool = is_array($equipTiers['weaplow'] ?? null) ? $equipTiers['weaplow'] : [];

        $pickedFood = $foodPool !== []
            ? $foodPool[array_rand($foodPool)]
            : ['itm' => '面包', 'itmk' => 'HH', 'itme' => 120, 'itms' => 15, 'itmsk' => ''];
        $pickedWep = $weapPool !== []
            ? $weapPool[array_rand($weapPool)]
            : ['itm' => '木棒', 'itmk' => 'WP', 'itme' => 20, 'itms' => 15, 'itmsk' => ''];

        $canonical = $this->buildDefaultCanonicalPlayer();
        $canonical['name'] = $username;
        $canonical['pass'] = (string)($user['password'] ?? '');
        $canonical['ip'] = (string)($user['ip'] ?? '127.0.0.1');
        $canonical['type'] = 0;
        $canonical['gd'] = $gd;
        $canonical['sNo'] = $sNo;
        $canonical['icon'] = $icon;
        $canonical['club'] = $club;
        $canonical['endtime'] = $now;
        $canonical['validtime'] = $now;
        $canonical['nick'] = (string)$nick;
        $canonical['nicks'] = '';
        $canonical['hp'] = $hp;
        $canonical['mhp'] = $mhp;
        $canonical['sp'] = $sp;
        $canonical['msp'] = $msp;
        $canonical['att'] = $att;
        $canonical['def'] = $def;
        $canonical['pls'] = 0;
        $canonical['exp'] = $exp;
        $canonical['money'] = $money;
        $canonical['pose'] = 3;
        $canonical['tactic'] = 2;
        $canonical['wp'] = $wp;
        $canonical['wk'] = $wk;
        $canonical['wg'] = $wg;
        $canonical['wc'] = $wc;
        $canonical['wd'] = $wd;
        $canonical['wf'] = $wf;
        $canonical['wep'] = (string)($pickedWep['itm'] ?? '');
        $canonical['wepk'] = (string)($pickedWep['itmk'] ?? '');
        $canonical['wepe'] = (int)($pickedWep['itme'] ?? 0);
        $canonical['weps'] = (string)($pickedWep['itms'] ?? '0');
        $canonical['wepsk'] = (string)($pickedWep['itmsk'] ?? '');
        $canonical['wep2'] = '拳头';
        $canonical['wep2k'] = 'WN';
        $canonical['wep2s'] = '∞';
        $canonical['arb'] = $gd === 'm' ? '男生校服' : '女生校服';
        $canonical['arbk'] = 'DB';
        $canonical['arbe'] = 5;
        $canonical['arbs'] = '15';
        $canonical['itm1'] = '面包';
        $canonical['itmk1'] = 'HH';
        $canonical['itme1'] = 120;
        $canonical['itms1'] = '15';
        $canonical['itm2'] = '矿泉水';
        $canonical['itmk2'] = 'HS';
        $canonical['itme2'] = 140;
        $canonical['itms2'] = '15';
        $canonical['itm3'] = (string)($pickedFood['itm'] ?? '');
        $canonical['itmk3'] = (string)($pickedFood['itmk'] ?? '');
        $canonical['itme3'] = (int)($pickedFood['itme'] ?? 0);
        $canonical['itms3'] = (string)($pickedFood['itms'] ?? '0');
        $canonical['itmsk3'] = (string)($pickedFood['itmsk'] ?? '');
        $canonical['itm4'] = '武器补给包';
        $canonical['itmk4'] = 'p1W';
        $canonical['itme4'] = 1;
        $canonical['itms4'] = '1';
        $canonical['itm5'] = '防具补给包';
        $canonical['itmk5'] = 'p1E';
        $canonical['itme5'] = 1;
        $canonical['itms5'] = '3';
        $canonical['itm6'] = '道具补给包';
        $canonical['itmk6'] = 'p1I';
        $canonical['itme6'] = 1;
        $canonical['itms6'] = '1';
        $canonical['clbpara'] = $clbpara;

        if ($club > 0) {
            $this->applyClubBonusesAndSkills($canonical, $meta, $now);
        }

        if (isset($meta['title_valid'][$nick]) && is_array($meta['title_valid'][$nick])) {
            $this->applyTitleValidBonus($canonical, $meta['title_valid'][$nick]);
        }

        $isV4 = $this->isV4PlayersTable($playersTable);
        if ($isV4) {
            $persistRow = PlayerRowCodec::encodeToV4($canonical, true);
        } else {
            $persistRow = $canonical;
            $persistRow['clbpara'] = (string)json_encode($canonical['clbpara'], JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
        }
        unset($persistRow['pid']);

        $this->db->insert($playersTable, $persistRow);

        $newGamestate = ($validnum >= $validlimit && $gamestate === 20) ? 30 : $gamestate;
        $this->db->update($gameTable, [
            'validnum' => $validnum,
            'alivenum' => $alivenum,
            'gamestate' => $newGamestate,
        ], 'groomid = ?', [$roomId]);

        $sexLabel = (string)($meta['sexinfo'][$gd] ?? ($gd === 'f' ? '女生 ' : '男生 '));
        $sub = $sexLabel . $sNo . '号';
        $newsTable = $this->db->roomTable($roomId, 'newsinfo');
        try {
            $this->db->insert($newsTable, [
                'time' => $now,
                'news' => ($groupid >= 6 || $username === self::GAME_FOUNDER) ? 'newgm' : 'newpc',
                'a' => $username,
                'b' => $sub,
                'c' => (string)($user['ip'] ?? ''),
                'd' => (string)$nick,
                'e' => '',
            ]);
        } catch (\Throwable) {
            // Optional in isolated mocks that only assert player insertion
        }

        return $this->ok([
            'page' => 'validOver',
            'roomId' => $roomId,
            'nick' => $this->stripText((string)($meta['titles_list'][$nick] ?? (string)$nick)),
            'nickDesc' => $this->stripText((string)($meta['title_desc'][$nick]['title'] ?? '')),
            'name' => $username,
            'sub' => $sub,
            'avatar' => $gd . '_' . $icon . '.gif',
            'nowHp' => (int)$canonical['hp'],
            'maxHp' => (int)$canonical['mhp'],
            'nowMp' => (int)$canonical['sp'],
            'maxMp' => (int)$canonical['msp'],
            'attack' => (int)$canonical['att'],
            'defense' => (int)$canonical['def'],
            'club' => (int)$canonical['club'],
            'gift' => $this->stripText((string)($meta['clubinfo'][$canonical['club']] ?? ('称号#' . $canonical['club']))),
            'weapon' => (string)$canonical['wep'],
            'randomItem1' => (string)$canonical['itm3'],
            'randomItem2' => (string)$canonical['itm4'],
            'gameUrl' => '/game.php',
        ], Status::CREATED);
    }

    /**
     * @param array<string, mixed> $user
     * @return array{0: array<int, int>, 1: array<int, int>}
     */
    private function computeAvailableClubs(array $user, int $roomId, int $gamenum): array
    {
        $winnersTable = $this->db->table('winners');
        $gidRow = null;
        try {
            $gidRow = $this->db->fetchOne("SELECT gid FROM `{$winnersTable}` ORDER BY gid DESC LIMIT 1");
        } catch (\Throwable) {
            $gidRow = null;
        }
        $uid = (int)($user['uid'] ?? 0) + 1;
        $gid = (int)($gidRow['gid'] ?? 0) + 2;
        $gnum = $gamenum + 3;

        $list = self::TEMP_T1_LIST;
        $count = count($list);
        $k1 = (11131 + $uid + $gid) % $count;
        $k2 = (6397 + $uid + $gnum) % $count;
        while ($k2 === $k1) {
            $k2 = ($k2 + 1) % $count;
        }
        $k3 = (11131 + 6397 + $gid + $gnum) % $count;
        while ($k3 === $k1 || $k3 === $k2) {
            $k3 = ($k3 + 1) % $count;
        }

        return [
            [$list[$k1], $list[$k2], $list[$k3]],
            self::FIXED_T2_LIST,
        ];
    }

    private function rollRandomClub(
        int &$hp,
        int &$mhp,
        int &$att,
        int &$def,
        int &$money,
        int &$wp,
        int &$wk,
        int &$wg,
        int &$wc,
        int &$wd,
        int &$wf,
    ): int {
        $dice = mt_rand(0, 105);
        if ($dice < 10) {
            $wp = 30;
            return 1;
        }
        if ($dice < 20) {
            $wk = 30;
            return 2;
        }
        if ($dice < 30) {
            $wc = 30;
            return 3;
        }
        if ($dice < 40) {
            $wg = 30;
            return 4;
        }
        if ($dice < 50) {
            $wd = 20;
            return 5;
        }
        if ($dice < 55) {
            return 6;
        }
        if ($dice < 60) {
            return 7;
        }
        if ($dice < 65) {
            return 8;
        }
        if ($dice < 75) {
            $wf = 20;
            return 9;
        }
        if ($dice < 80) {
            return 10;
        }
        if ($dice < 85) {
            $money = 500;
            return 11;
        }
        if ($dice < 90) {
            $wp = $wk = $wg = $wc = $wd = $wf = 15;
            return 16;
        }
        if ($dice < 95) {
            $mhp += 200;
            $hp = $mhp;
            return 13;
        }
        if ($dice < 100) {
            $att += 200;
            $def += 200;
            return 14;
        }
        return 18;
    }

    /**
     * @param array<string, mixed> $canonical
     * @param array<string, mixed> $meta
     */
    private function applyClubBonusesAndSkills(array &$canonical, array $meta, int $now): void
    {
        $club = (int)($canonical['club'] ?? 0);
        if ($club === 1 || $club === 13) {
            $canonical['wp'] += 50;
        }
        if ($club === 2) {
            $canonical['wk'] += 50;
        }
        if ($club === 3) {
            $canonical['wc'] += 50;
        }
        if ($club === 4) {
            $canonical['wg'] += 50;
        }
        if ($club === 5) {
            $canonical['wd'] += 50;
        }
        if ($club === 9) {
            $canonical['wf'] += 40;
        }
        if ($club === 11) {
            $canonical['money'] += 680;
        }
        if ($club === 12) {
            foreach (['wp', 'wk', 'wc', 'wg', 'wd', 'wf'] as $pk) {
                $canonical[$pk] += 25;
            }
            $canonical['mhp'] += 250;
            $canonical['hp'] += 250;
            $canonical['att'] += 300;
            $canonical['def'] += 300;
        }

        $clubSkills = $meta['club_skillslist'][$club] ?? [];
        $cskills = $meta['cskills'];
        if (is_array($clubSkills)) {
            $clbpara = is_array($canonical['clbpara'] ?? null) ? $canonical['clbpara'] : [];
            foreach ($clubSkills as $sk) {
                if (!isset($cskills[$sk])) {
                    continue;
                }
                if (empty($clbpara['skill']) || !in_array($sk, $clbpara['skill'], true)) {
                    $clbpara['skill'][] = $sk;
                    if (!empty($cskills[$sk]['svars']) && is_array($cskills[$sk]['svars'])) {
                        foreach ($cskills[$sk]['svars'] as $k => $v) {
                            $clbpara['skillpara'][$sk][$k] = $v;
                        }
                    }
                    if (!empty($cskills[$sk]['slast']) && is_array($cskills[$sk]['slast'])) {
                        foreach ($cskills[$sk]['slast'] as $ltKey => $ltVal) {
                            if ($ltKey !== 'lastturns') {
                                $clbpara['starttimes'][$sk] = $now;
                            }
                            if ($ltKey === 'lasttimes' || $ltKey === 'lastturns') {
                                $clbpara[$ltKey][$sk] = $ltVal;
                            }
                        }
                    }
                }
            }
            $canonical['clbpara'] = $clbpara;
        }
    }

    /**
     * @param array<string, mixed> $canonical
     * @param array<string, mixed> $nickArr
     */
    private function applyTitleValidBonus(array &$canonical, array $nickArr): void
    {
        foreach ($nickArr as $key => $val) {
            if ($key === 'clbpara' && is_array($val)) {
                $canonical['clbpara'] = array_merge((array)($canonical['clbpara'] ?? []), $val);
                continue;
            }
            if (is_string($val) && strpos($val, '[:') !== false && strpos($val, ':]') !== false) {
                $cur = (float)($canonical[$key] ?? 0);
                if (strpos($val, '[:+=:]') !== false) {
                    $cur += (float)str_replace('[:+=:]', '', $val);
                } elseif (strpos($val, '[:-=:]') !== false) {
                    $cur -= (float)str_replace('[:-=:]', '', $val);
                } elseif (strpos($val, '[:*=:]') !== false) {
                    $cur *= (float)str_replace('[:*=:]', '', $val);
                } elseif (strpos($val, '[:/=:]') !== false) {
                    $d = (float)str_replace('[:/=:]', '', $val);
                    if ($d != 0.0) {
                        $cur /= $d;
                    }
                }
                $canonical[$key] = (int)round($cur);
            } else {
                $canonical[$key] = $val;
            }
        }
    }

    private function isV4PlayersTable(string $playersTable): bool
    {
        try {
            $col = $this->db->fetchOne("SHOW COLUMNS FROM `{$playersTable}` LIKE 'slots_json'");
            return $col !== null;
        } catch (\Throwable) {
            return false;
        }
    }

    /**
     * @return array<string, mixed>
     */
    private function buildDefaultCanonicalPlayer(): array
    {
        $row = [
            'pid' => 0, 'type' => 0, 'name' => '', 'pass' => '', 'ip' => '', 'gd' => 'm', 'race' => '0',
            'sNo' => 0, 'icon' => 0, 'club' => 0, 'endtime' => 0, 'validtime' => 0, 'deathtime' => 0,
            'cmdnum' => 0, 'nick' => '0', 'nicks' => '', 'skillpoint' => 0, 'skills' => 0,
            'cdsec' => 0, 'cdmsec' => 0, 'cdtime' => 0, 'horizon' => 0, 'action' => '', 'bid' => 0,
            'hp' => 0, 'mhp' => 0, 'sp' => 0, 'msp' => 0, 'ss' => 0, 'mss' => 0,
            'att' => 0, 'def' => 0, 'pgroup' => 0, 'pls' => 0, 'lvl' => 0, 'exp' => 0,
            'money' => 0, 'rp' => 0, 'inf' => '', 'rage' => 0, 'pose' => 3, 'tactic' => 2,
            'killnum' => 0, 'state' => 0,
            'wp' => 0, 'wk' => 0, 'wg' => 0, 'wc' => 0, 'wd' => 0, 'wf' => 0,
            'teamID' => '', 'teamPass' => '', 'teamIcon' => 0,
            'getitem' => '', 'itembag' => '', 'itmnum' => 0, 'itmnumlimit' => 0,
            'flare' => 0, 'dcloak' => 0, 'auraa' => 0, 'aurab' => 0, 'aurac' => 0, 'aurad' => 0, 'aurae' => 0,
            'souls' => 0, 'debuffa' => 0, 'debuffb' => 0, 'debuffc' => 0, 'vcode' => '',
            'statusa' => 0, 'statusb' => 0, 'statusc' => 0, 'statusd' => 0, 'statuse' => 0,
            'clbpara' => [], 'clbstatusa' => 0, 'clbstatusb' => 0, 'clbstatusc' => 0, 'clbstatusd' => 0, 'clbstatuse' => 0,
            'nikstatusa' => 0, 'nikstatusb' => 0, 'nikstatusc' => 0, 'nikstatusd' => 0, 'nikstatuse' => 0,
            'element0' => 0, 'element1' => 0, 'element2' => 0, 'element3' => 0, 'element4' => 0, 'element5' => 0,
        ];
        foreach (['wep', 'wep2', 'arb', 'arh', 'ara', 'arf', 'art'] as $eq) {
            $row[$eq] = '';
            $row[$eq . 'k'] = '';
            $row[$eq . 'e'] = 0;
            $row[$eq . 's'] = '0';
            $row[$eq . 'sk'] = '';
        }
        for ($i = 0; $i <= 6; $i++) {
            $row['itm' . $i] = '';
            $row['itmk' . $i] = '';
            $row['itme' . $i] = 0;
            $row['itms' . $i] = '0';
            $row['itmsk' . $i] = '';
        }
        return $row;
    }

    /**
     * @return array<string, mixed>
     */
    private function loadEntryMeta(int $cfg): array
    {
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        $root = rtrim($this->gameRoot, '/\\') . '/';
        $iconlimit = 20;
        if (is_file($root . 'gamedata/system.php')) {
            include $root . 'gamedata/system.php';
        }
        $validlimit = 100;
        $hplimit = 400;
        $splimit = 400;
        $cfgPath = $root . "gamedata/cache/gamecfg_{$cfg}.php";
        if (!is_file($cfgPath)) {
            $cfgPath = $root . 'gamedata/cache/gamecfg_1.php';
        }
        if (is_file($cfgPath)) {
            include $cfgPath;
        }
        $clubinfo = [];
        $sexinfo = ['m' => '男生 ', 'f' => '女生 '];
        $resPath = $root . "gamedata/cache/resources_{$cfg}.php";
        if (!is_file($resPath)) {
            $resPath = $root . 'gamedata/cache/resources_1.php';
        }
        if (is_file($resPath)) {
            include $resPath;
        }
        $titles_list = [];
        $title_desc = [];
        $title_valid = [];
        if (is_file($root . 'gamedata/cache/titles_1.php')) {
            include $root . 'gamedata/cache/titles_1.php';
        }
        $club_skillslist = [];
        $cskills = [];
        $skillPath = $root . "gamedata/cache/clubskills_{$cfg}.php";
        if (!is_file($skillPath)) {
            $skillPath = $root . 'gamedata/cache/clubskills_1.php';
        }
        if (is_file($skillPath)) {
            include $skillPath;
        }
        $audioPath = $root . "gamedata/config/audio_{$cfg}.json";
        if (!is_file($audioPath)) {
            $audioPath = $root . 'gamedata/config/audio_1.json';
        }
        $regularBgm = [];
        if (is_file($audioPath)) {
            $audioJson = json_decode((string)file_get_contents($audioPath), true);
            if (is_array($audioJson['regular_bgm'] ?? null)) {
                $regularBgm = $audioJson['regular_bgm'];
            }
        }

        return [
            'iconlimit' => (int)$iconlimit,
            'validlimit' => (int)$validlimit,
            'hplimit' => (int)$hplimit,
            'splimit' => (int)$splimit,
            'clubinfo' => is_array($clubinfo) ? $clubinfo : [],
            'sexinfo' => is_array($sexinfo) ? $sexinfo : ['m' => '男生 ', 'f' => '女生 '],
            'titles_list' => is_array($titles_list) ? $titles_list : [],
            'title_desc' => is_array($title_desc) ? $title_desc : [],
            'title_valid' => is_array($title_valid) ? $title_valid : [],
            'club_skillslist' => is_array($club_skillslist) ? $club_skillslist : [],
            'cskills' => is_array($cskills) ? $cskills : [],
            'regularBgm' => $regularBgm,
        ];
    }

    private function stripText(string $html): string
    {
        return trim(html_entity_decode(strip_tags($html), ENT_QUOTES | ENT_HTML5, 'UTF-8'));
    }
}
