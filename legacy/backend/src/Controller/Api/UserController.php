<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Controller\Api;

use NMForce\PHPDTS\Service\ApiAuthService;
use NMForce\PHPDTS\Service\ApiDatabase;
use Psr\Http\Message\ResponseInterface;
use Psr\Http\Message\ServerRequestInterface;
use Yiisoft\DataResponse\DataResponseFactoryInterface;
use Yiisoft\Http\Status;

/**
 * Account profile and private messages REST controller (`/api/v2/user/*`, `/api/v2/messages*`).
 */
final class UserController extends AbstractApiController
{
    private const MESSAGE_RECOVER_COST = 100;
    private const DUPLICATE_TITLE_QIEGAO = 50;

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

    public function profile(ServerRequestInterface $request): ResponseInterface
    {
        $query = $request->getQueryParams();
        $targetUsername = trim((string)($query['username'] ?? ''));
        $viewer = $this->auth->authenticateRequest($request);

        $usersTable = $this->db->table('users');
        if ($targetUsername === '') {
            if ($viewer === null) {
                return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
            }
            $targetUser = $viewer;
            $isSelf = true;
        } else {
            $targetUser = $this->db->fetchOne("SELECT * FROM `{$usersTable}` WHERE username = ? LIMIT 1", [$targetUsername]);
            if ($targetUser === null) {
                return $this->error('user_not_exists', 'Requested user does not exist.', Status::NOT_FOUND);
            }
            $isSelf = $viewer !== null && ($viewer['username'] ?? '') === $targetUsername;
        }

        $sanitized = $this->auth->sanitizeUser($targetUser);
        $titles = $this->loadTitlesDictionary();
        $nickKey = $sanitized['nick'];
        $sanitized['nickLabel'] = isset($titles['list'][$nickKey])
            ? (string)$titles['list'][$nickKey]
            : (string)$nickKey;

        return $this->ok([
            'isSelf' => $isSelf,
            'profile' => $sanitized,
            'achievements' => $this->buildAchievementsSummary($targetUser, $sanitized, $isSelf),
        ]);
    }

    public function refreshDaily(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $achConfig = $this->loadAchievementsConfig();
        $dailyPool = is_array($achConfig['achType']['daily']['ach'] ?? null)
            ? array_values(array_map('intval', $achConfig['achType']['daily']['ach']))
            : [];
        if (count($dailyPool) < 3) {
            return $this->error('daily_pool_insufficient', 'Not enough daily challenges configured.', Status::INTERNAL_SERVER_ERROR);
        }

        $now = time();
        $cooldown = $achConfig['resetDailyCd'];
        $existingDaily = json_decode((string)($user['daily'] ?? ''), true);
        if (is_array($existingDaily) && isset($existingDaily['st']) && ($now < ((int)$existingDaily['st'] + $cooldown))) {
            return $this->error('daily_cooldown', 'Daily challenges refresh is still on cooldown.', Status::TOO_MANY_REQUESTS);
        }

        $achrev = json_decode((string)($user['achrev'] ?? ''), true);
        if (!is_array($achrev)) {
            $achrev = [];
        }
        if (is_array($existingDaily['ach'] ?? null)) {
            foreach ($existingDaily['ach'] as $oldAid) {
                unset($achrev[(string)$oldAid], $achrev[(int)$oldAid]);
            }
        }

        $keys = array_rand($dailyPool, 3);
        $picked = [
            $dailyPool[$keys[0]],
            $dailyPool[$keys[1]],
            $dailyPool[$keys[2]],
        ];
        $newDaily = ['st' => $now, 'ach' => $picked];
        $usersTable = $this->db->table('users');

        $this->db->update($usersTable, [
            'daily' => (string)json_encode($newDaily, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES),
            'achrev' => (string)json_encode($achrev, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES),
        ], 'uid = ?', [(int)$user['uid']]);

        $fresh = $this->db->fetchOne("SELECT * FROM `{$usersTable}` WHERE uid = ? LIMIT 1", [(int)$user['uid']]);
        if ($fresh !== null) {
            $user = $fresh;
        }
        $sanitized = $this->auth->sanitizeUser($user);

        return $this->ok([
            'refreshed' => true,
            'achievements' => $this->buildAchievementsSummary($user, $sanitized, true),
        ]);
    }

    public function updateProfile(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $body = $this->parseBody($request);
        $updates = [];

        if (isset($body['gender'])) {
            $updates['gender'] = ((string)$body['gender']) === 'f' ? 'f' : 'm';
        }
        if (isset($body['icon'])) {
            $icon = max(0, (int)$body['icon']);
            $updates['icon'] = min(20, $icon);
        }
        foreach (['motto', 'killmsg', 'lastword'] as $textField) {
            if (array_key_exists($textField, $body)) {
                $updates[$textField] = mb_substr(trim((string)$body[$textField]), 0, 30, 'UTF-8');
            }
        }
        if (isset($body['nick'])) {
            $nickChoice = (string)$body['nick'];
            $sanitized = $this->auth->sanitizeUser($user);
            $ownedNicks = isset($sanitized['nicksrev']['nicks']) && is_array($sanitized['nicksrev']['nicks'])
                ? array_map('strval', $sanitized['nicksrev']['nicks'])
                : ['0'];
            if (in_array($nickChoice, $ownedNicks, true)) {
                $updates['nick'] = $nickChoice;
            }
        }

        $passwordChanged = false;
        if (!empty($body['oldPassword']) && !empty($body['newPassword'])) {
            $oldHash = md5((string)$body['oldPassword']);
            if (!hash_equals((string)($user['password'] ?? ''), $oldHash)) {
                return $this->error('wrong_pw', 'Current password is incorrect.', Status::UNPROCESSABLE_ENTITY);
            }
            $newPassword = (string)$body['newPassword'];
            $confirm = (string)($body['confirmPassword'] ?? $newPassword);
            $passCheck = $this->auth->validatePassword($newPassword, $confirm);
            if ($passCheck !== 'pass_ok') {
                return $this->error($passCheck, 'New password validation failed.', Status::UNPROCESSABLE_ENTITY);
            }
            $updates['password'] = md5($newPassword);
            $passwordChanged = true;
        }

        $usersTable = $this->db->table('users');
        if ($updates !== []) {
            $this->db->update($usersTable, $updates, 'uid = ?', [(int)$user['uid']]);
            $fresh = $this->db->fetchOne("SELECT * FROM `{$usersTable}` WHERE uid = ? LIMIT 1", [(int)$user['uid']]);
            if ($fresh !== null) {
                $user = $fresh;
            }
        }

        $response = $this->ok([
            'passwordChanged' => $passwordChanged,
            'profile' => $this->auth->sanitizeUser($user),
        ]);

        if ($passwordChanged && ($body['setCookie'] ?? true) !== false) {
            foreach ($this->auth->buildLegacyCookieHeaders((string)$user['username'], (string)$user['password']) as $header) {
                $response = $response->withAddedHeader('Set-Cookie', $header);
            }
        }

        return $response;
    }

    public function messages(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $box = (string)($request->getQueryParams()['box'] ?? 'inbox');
        $isTrash = $box === 'trash';
        $table = $this->db->table($isTrash ? 'del_messages' : 'messages');
        $orderCol = $isTrash ? 'dtimestamp DESC, mid DESC' : 'timestamp DESC, mid DESC';

        $rows = $this->db->fetchAll(
            "SELECT * FROM `{$table}` WHERE receiver = ? ORDER BY {$orderCol} LIMIT 200",
            [(string)$user['username']]
        );

        $unreadCount = 0;
        $items = [];
        foreach ($rows as $row) {
            $isRead = (bool)($row['rd'] ?? 0);
            if (!$isTrash && !$isRead) {
                $unreadCount++;
            }
            $items[] = [
                'mid' => (int)($row['mid'] ?? 0),
                'timestamp' => (int)($row['timestamp'] ?? 0),
                'deletedAt' => isset($row['dtimestamp']) ? (int)$row['dtimestamp'] : null,
                'read' => $isRead,
                'checked' => (bool)($row['checked'] ?? 0),
                'sender' => (string)($row['sender'] ?? ''),
                'title' => (string)($row['title'] ?? ''),
                'content' => (string)($row['content'] ?? ''),
                'enclosure' => (string)($row['enclosure'] ?? ''),
            ];
        }

        return $this->ok([
            'box' => $isTrash ? 'trash' : 'inbox',
            'unreadCount' => $unreadCount,
            'credits2' => (int)($user['credits2'] ?? 0),
            'recoverCostPerItem' => self::MESSAGE_RECOVER_COST,
            'messages' => $items,
        ]);
    }

    public function readMessages(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $body = $this->parseBody($request);
        $ids = $this->extractPositiveIds($body['mids'] ?? []);
        if ($ids === []) {
            return $this->error('invalid_mids', 'At least one message ID is required.', Status::BAD_REQUEST);
        }

        $username = (string)$user['username'];
        $msgTable = $this->db->table('messages');
        $placeholders = implode(', ', array_fill(0, count($ids), '?'));
        $rows = $this->db->fetchAll(
            "SELECT * FROM `{$msgTable}` WHERE receiver = ? AND mid IN ({$placeholders})",
            array_merge([$username], $ids)
        );

        if ($rows === []) {
            return $this->ok(['claimed' => [], 'credits2Gained' => 0, 'titlesGained' => []]);
        }

        $titlesDict = $this->loadTitlesDictionary();
        $nicksrev = json_decode((string)($user['nicksrev'] ?? ''), true);
        if (!is_array($nicksrev) || !isset($nicksrev['nicks']) || !is_array($nicksrev['nicks'])) {
            $nicksrev = ['nicks' => [0]];
        }

        $qiegaoGain = 0;
        $titlesGain = [];
        $claimedIds = [];

        foreach ($rows as $row) {
            $mid = (int)$row['mid'];
            $claimedIds[] = $mid;
            if ((int)($row['checked'] ?? 0) === 1 || empty($row['enclosure'])) {
                continue;
            }
            $encl = (string)$row['enclosure'];
            if (preg_match('/getqiegao_(\d+)/s', $encl, $m)) {
                $qiegaoGain += (int)$m[1];
            }
            if (preg_match('/gettitle_(\d+)/s', $encl, $m)) {
                $tkey = (int)$m[1];
                if (isset($titlesDict['list'][$tkey])) {
                    if (!in_array($tkey, $nicksrev['nicks'], true)) {
                        $nicksrev['nicks'][] = $tkey;
                        $titlesGain[] = ['id' => $tkey, 'name' => (string)$titlesDict['list'][$tkey]];
                    } else {
                        $qiegaoGain += self::DUPLICATE_TITLE_QIEGAO;
                    }
                }
            }
        }

        $markPlaceholders = implode(', ', array_fill(0, count($claimedIds), '?'));
        $this->db->execute(
            "UPDATE `{$msgTable}` SET rd = 1, checked = 1 WHERE receiver = ? AND mid IN ({$markPlaceholders})",
            array_merge([$username], $claimedIds)
        );

        if ($qiegaoGain > 0 || $titlesGain !== []) {
            $usersTable = $this->db->table('users');
            $this->db->update(
                $usersTable,
                [
                    'credits2' => (int)($user['credits2'] ?? 0) + $qiegaoGain,
                    'nicksrev' => (string)json_encode($nicksrev, JSON_UNESCAPED_UNICODE),
                ],
                'uid = ?',
                [(int)$user['uid']]
            );
        }

        return $this->ok([
            'claimed' => $claimedIds,
            'credits2Gained' => $qiegaoGain,
            'titlesGained' => $titlesGain,
        ]);
    }

    public function deleteMessages(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $body = $this->parseBody($request);
        $ids = $this->extractPositiveIds($body['mids'] ?? []);
        $permanent = !empty($body['permanent']);
        if ($ids === []) {
            return $this->error('invalid_mids', 'At least one message ID is required.', Status::BAD_REQUEST);
        }

        $username = (string)$user['username'];
        $msgTable = $this->db->table('messages');
        $delTable = $this->db->table('del_messages');
        $placeholders = implode(', ', array_fill(0, count($ids), '?'));

        if ($permanent) {
            $deleted = $this->db->execute(
                "DELETE FROM `{$delTable}` WHERE receiver = ? AND mid IN ({$placeholders})",
                array_merge([$username], $ids)
            );
            return $this->ok(['deleted' => $deleted, 'permanent' => true]);
        }

        $rows = $this->db->fetchAll(
            "SELECT * FROM `{$msgTable}` WHERE receiver = ? AND mid IN ({$placeholders})",
            array_merge([$username], $ids)
        );
        $now = time();
        foreach ($rows as $row) {
            $this->db->insert($delTable, [
                'timestamp' => (int)($row['timestamp'] ?? 0),
                'dtimestamp' => $now,
                'rd' => (int)($row['rd'] ?? 0),
                'checked' => (int)($row['checked'] ?? 0),
                'receiver' => (string)($row['receiver'] ?? ''),
                'sender' => (string)($row['sender'] ?? ''),
                'title' => (string)($row['title'] ?? ''),
                'content' => (string)($row['content'] ?? ''),
                'enclosure' => (string)($row['enclosure'] ?? ''),
            ]);
        }

        $deleted = $this->db->execute(
            "DELETE FROM `{$msgTable}` WHERE receiver = ? AND mid IN ({$placeholders})",
            array_merge([$username], $ids)
        );

        return $this->ok(['deleted' => $deleted, 'permanent' => false]);
    }

    public function recoverMessages(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }

        $body = $this->parseBody($request);
        $ids = $this->extractPositiveIds($body['mids'] ?? []);
        if ($ids === []) {
            return $this->error('invalid_mids', 'At least one message ID is required.', Status::BAD_REQUEST);
        }

        $username = (string)$user['username'];
        $msgTable = $this->db->table('messages');
        $delTable = $this->db->table('del_messages');
        $placeholders = implode(', ', array_fill(0, count($ids), '?'));

        $rows = $this->db->fetchAll(
            "SELECT * FROM `{$delTable}` WHERE receiver = ? AND mid IN ({$placeholders})",
            array_merge([$username], $ids)
        );
        if ($rows === []) {
            return $this->ok(['recovered' => 0, 'cost' => 0]);
        }

        $cost = self::MESSAGE_RECOVER_COST * count($rows);
        $credits2 = (int)($user['credits2'] ?? 0);
        if ($credits2 < $cost) {
            return $this->error('insufficient_credits2', 'Insufficient credits2 to recover messages.', Status::UNPROCESSABLE_ENTITY);
        }

        $usersTable = $this->db->table('users');
        $this->db->update($usersTable, ['credits2' => $credits2 - $cost], 'uid = ?', [(int)$user['uid']]);

        $recoveredIds = [];
        foreach ($rows as $row) {
            $recoveredIds[] = (int)$row['mid'];
            $this->db->insert($msgTable, [
                'timestamp' => (int)($row['timestamp'] ?? 0),
                'rd' => (int)($row['rd'] ?? 0),
                'checked' => (int)($row['checked'] ?? 0),
                'receiver' => (string)($row['receiver'] ?? ''),
                'sender' => (string)($row['sender'] ?? ''),
                'title' => (string)($row['title'] ?? ''),
                'content' => (string)($row['content'] ?? ''),
                'enclosure' => (string)($row['enclosure'] ?? ''),
            ]);
        }

        $recPlaceholders = implode(', ', array_fill(0, count($recoveredIds), '?'));
        $recovered = $this->db->execute(
            "DELETE FROM `{$delTable}` WHERE receiver = ? AND mid IN ({$recPlaceholders})",
            array_merge([$username], $recoveredIds)
        );

        return $this->ok([
            'recovered' => $recovered,
            'cost' => $cost,
            'remainingCredits2' => $credits2 - $cost,
        ]);
    }

    /**
     * @param mixed $rawIds
     * @return array<int, int>
     */
    private function extractPositiveIds($rawIds): array
    {
        if (!is_array($rawIds)) {
            return [];
        }
        $ids = [];
        foreach ($rawIds as $v) {
            $id = (int)$v;
            if ($id > 0) {
                $ids[$id] = $id;
            }
        }
        return array_values($ids);
    }

    /**
     * @return array{list: array<int|string, string>, desc: array<int|string, mixed>}
     */
    private function loadTitlesDictionary(): array
    {
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        $titles_list = [];
        $title_desc = [];
        $path = rtrim($this->gameRoot, '/\\') . '/gamedata/cache/titles_1.php';
        if (is_file($path)) {
            include $path;
        }
        return [
            'list' => is_array($titles_list) ? $titles_list : [],
            'desc' => is_array($title_desc) ? $title_desc : [],
        ];
    }

    /**
     * @return array{achType: array<string, mixed>, diaryType: array<string, mixed>, hiddenType: array<int, string>, achList: array<int, mixed>, resetDailyCd: int}
     */
    private function loadAchievementsConfig(): array
    {
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        $root = rtrim($this->gameRoot, '/\\') . '/';
        $reset_daily_cd = 21600;
        if (is_file($root . 'gamedata/cache/gamecfg_1.php')) {
            include $root . 'gamedata/cache/gamecfg_1.php';
        }
        $ach_type = [];
        $diary_type = [];
        $hidden_ach_type = [];
        $ach_list = [];
        if (is_file($root . 'gamedata/cache/achievement_1.php')) {
            include $root . 'gamedata/cache/achievement_1.php';
        }
        return [
            'achType' => is_array($ach_type) ? $ach_type : [],
            'diaryType' => is_array($diary_type) ? $diary_type : [],
            'hiddenType' => is_array($hidden_ach_type) ? $hidden_ach_type : [],
            'achList' => is_array($ach_list) ? $ach_list : [],
            'resetDailyCd' => (int)$reset_daily_cd,
        ];
    }

    /**
     * @param array<string, mixed> $rawUser
     * @param array<string, mixed> $sanitized
     * @return array<string, mixed>
     */
    private function buildAchievementsSummary(array $rawUser, array $sanitized, bool $isSelf): array
    {
        $cfg = $this->loadAchievementsConfig();
        $achType = $cfg['achType'];
        $diaryType = $cfg['diaryType'];
        $hiddenType = $cfg['hiddenType'];
        $achList = $cfg['achList'];
        $achrev = is_array($sanitized['achrev'] ?? null) ? $sanitized['achrev'] : [];
        $imgAchDir = rtrim($this->gameRoot, '/\\') . '/public/img/ach/';

        $now = time();
        $dailyRaw = json_decode((string)($rawUser['daily'] ?? ''), true);
        $dailyIds = [];
        $dailyResetAt = 0;
        if (is_array($dailyRaw) && is_array($dailyRaw['ach'] ?? null)) {
            $dailyIds = array_values(array_map('intval', $dailyRaw['ach']));
            $st = (int)($dailyRaw['st'] ?? 0);
            if ($st > 0 && $now < ($st + $cfg['resetDailyCd'])) {
                $dailyResetAt = $st + $cfg['resetDailyCd'];
            }
        }
        if (isset($achType['daily'])) {
            $achType['daily']['ach'] = $dailyIds;
        }

        // Unhide completed secret achievements into their category matching user_profile.php#L117-L119
        foreach ($hiddenType as $hid => $targetCat) {
            $rawLevel = (int)($achrev[$hid]['l'] ?? $achrev[(string)$hid]['l'] ?? 0);
            $maxLvl = (int)($achList[$hid]['lvl'] ?? 1);
            if (($rawLevel >= $maxLvl || $rawLevel === 999) && isset($achType[$targetCat])) {
                $achType[$targetCat]['ach'][] = (int)$hid;
            }
        }

        $formatCategories = function (array $categories) use ($achList, $achrev, $imgAchDir): array {
            $out = [];
            foreach ($categories as $tid => $cat) {
                if (!is_array($cat)) {
                    continue;
                }
                $items = [];
                foreach ((array)($cat['ach'] ?? []) as $aidRaw) {
                    $aid = (int)$aidRaw;
                    if (!isset($achList[$aid]) || !is_array($achList[$aid])) {
                        continue;
                    }
                    $meta = $achList[$aid];
                    $maxLvl = max(1, (int)($meta['lvl'] ?? 1));
                    $rawL = (int)($achrev[$aid]['l'] ?? $achrev[(string)$aid]['l'] ?? 0);
                    $prc = (int)($achrev[$aid]['v'] ?? $achrev[(string)$aid]['v'] ?? 0);

                    $alvl = ($rawL === 999 || $rawL >= $maxLvl) ? $maxLvl : max(0, $rawL);
                    $rlvl = ($rawL === 999 || $rawL >= $maxLvl) ? max(0, $maxLvl - 1) : $alvl;
                    $completed = $alvl >= $maxLvl;

                    $names = (array)($meta['name'] ?? []);
                    $title = (string)($names[$alvl] ?? ($names[$rlvl] ?? ('成就 #' . $aid)));

                    if ($completed) {
                        $status = 'done';
                        $statusLabel = '[完成]';
                    } elseif ($alvl > 0) {
                        $status = 'in_progress';
                        $statusLabel = '[进行中]';
                    } else {
                        $status = 'pending';
                        $statusLabel = '[未完成]';
                    }

                    $req = $meta['request'] ?? null;
                    if (is_string($req) && $req !== '') {
                        $progressText = str_replace('[:request:]', (string)$prc, $req);
                    } elseif (is_array($req) && isset($req[$alvl])) {
                        $progressText = str_replace('[:request:]', (string)$prc, (string)$req[$alvl]);
                    } elseif (is_array($req) && isset($req[$rlvl])) {
                        $progressText = str_replace('[:request:]', (string)$prc, (string)$req[$rlvl]);
                    } elseif ($completed) {
                        $progressText = "达成次数：{$prc}次";
                    } else {
                        $progressText = "目前进度：{$prc}次";
                    }

                    $c1 = (int)($meta['c1'][$rlvl] ?? 0);
                    $c2 = (int)($meta['c2'][$rlvl] ?? 0);
                    $rewardTitle = (string)($meta['title'][$rlvl] ?? '');
                    $rewardParts = [];
                    if ($c1 > 0) {
                        $rewardParts[] = "积分{$c1}";
                    }
                    if ($c2 > 0) {
                        $rewardParts[] = "切糕{$c2}";
                    }
                    if ($rewardTitle !== '') {
                        $rewardParts[] = "称号 {$rewardTitle}";
                    }

                    $iconFile = 'N.gif';
                    if (is_file($imgAchDir . "{$aid}_{$alvl}.png")) {
                        $iconFile = "{$aid}_{$alvl}.png";
                    } elseif (is_file($imgAchDir . "{$aid}_{$rlvl}.png")) {
                        $iconFile = "{$aid}_{$rlvl}.png";
                    } elseif ($alvl > 0 && is_file($imgAchDir . "{$aid}.gif")) {
                        $iconFile = "{$aid}.gif";
                    } elseif ($alvl > 0) {
                        $iconFile = is_file($imgAchDir . "{$tid}_D.png") ? "{$tid}_D.png" : 'D.gif';
                    } elseif (is_file($imgAchDir . "{$tid}_N.png")) {
                        $iconFile = "{$tid}_N.png";
                    }

                    $descHtml = (string)($meta['desc'][$rlvl] ?? ($meta['desc'][0] ?? ''));
                    $items[] = [
                        'id' => $aid,
                        'title' => $this->stripAchText($title),
                        'level' => $alvl,
                        'maxLevel' => $maxLvl,
                        'progress' => $prc,
                        'status' => $status,
                        'statusLabel' => $statusLabel,
                        'progressText' => $this->stripAchText($progressText),
                        'rewardText' => $rewardParts !== [] ? implode(' ', $rewardParts) : '无',
                        'rewardTitle' => $rewardTitle,
                        'description' => $this->stripAchText($descHtml),
                        'iconImg' => "ach/{$iconFile}",
                    ];
                }

                $out[] = [
                    'id' => (string)$tid,
                    'name' => (string)($cat['name'] ?? (string)$tid),
                    'desc' => $this->stripAchText((string)($cat['desc'] ?? '')),
                    'items' => $items,
                ];
            }
            return $out;
        };

        return [
            'dailyCanRefresh' => $isSelf && $dailyResetAt === 0 && !empty($achType['daily']),
            'dailyResetAt' => $dailyResetAt,
            'dailyIds' => $dailyIds,
            'normal' => $formatCategories($achType),
            'diary' => $formatCategories($diaryType),
        ];
    }

    private function stripAchText(string $html): string
    {
        $text = preg_replace('/<br\s*\/?>/i', "\n", $html);
        $plain = html_entity_decode(strip_tags((string)$text), ENT_QUOTES | ENT_HTML5, 'UTF-8');
        $lines = array_map(static fn (string $line): string => trim($line), explode("\n", $plain));
        return trim(implode("\n", array_filter($lines, static fn (string $l): bool => $l !== '')));
    }
}
