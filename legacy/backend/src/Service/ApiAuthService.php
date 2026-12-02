<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Service;

use NMForce\PHPDTS\Engine\Gateway\TokenAuth;
use Psr\Http\Message\ServerRequestInterface;

/**
 * Dual-mode authentication & account validation service supporting stateless Bearer tokens
 * alongside legacy Discuz-style login cookies (`{$tablepre}user` / `{$tablepre}pass`).
 */
final class ApiAuthService
{
    private string $gameRoot;
    private string $banRegex = '';
    private string $ipBanRegex = '';

    public function __construct(
        private ApiDatabase $db,
        private string $authKey = 'bra',
        private string $salt = '',
        private string $cookieDomain = '',
        private string $cookiePath = '/',
        ?string $gameRoot = null,
    ) {
        $this->gameRoot = $gameRoot ?? dirname(__DIR__, 2);
        $banPath = $this->gameRoot . '/gamedata/banlist.list';
        if (is_file($banPath)) {
            $nmlimit = '';
            $iplimit = '';
            include $banPath;
            $this->banRegex = is_string($nmlimit) ? $nmlimit : '';
            $this->ipBanRegex = is_string($iplimit) ? $iplimit : '';
        }
    }

    public function getSigningSecret(): string
    {
        if ($this->salt !== '') {
            return $this->salt;
        }
        return $this->authKey !== '' ? $this->authKey : 'phpdts_api_secret';
    }

    public function validateUsername(string $username): string
    {
        if ($username === '') {
            return 'name_not_set';
        }
        if (mb_strlen($username, 'UTF-8') > 15) {
            return 'name_too_long';
        }
        if (preg_match('/[,|<|>|&|;|#|"|\s|\p{C}]+/u', $username)) {
            return 'name_invalid';
        }
        if ($this->banRegex !== '' && @preg_match($this->banRegex, $username)) {
            return 'name_banned';
        }
        return 'name_ok';
    }

    public function validatePassword(string $password, string $confirm): string
    {
        if ($password === '' || $confirm === '') {
            return 'pass_not_set';
        }
        if ($password !== $confirm) {
            return 'pass_not_match';
        }
        if (strlen($password) > 24) {
            return 'pass_too_long';
        }
        return 'pass_ok';
    }

    public function isIpBanned(string $ip): bool
    {
        if ($this->ipBanRegex === '' || $ip === '') {
            return false;
        }
        return (bool)@preg_match($this->ipBanRegex, $ip);
    }

    /**
     * @param array<string, mixed> $user
     */
    public function issueTokenForUser(array $user, int $ttl = 604800, ?int $now = null): string
    {
        return TokenAuth::issueAccessToken(
            (int)($user['uid'] ?? 0),
            (string)($user['username'] ?? ''),
            (int)($user['groupid'] ?? 1),
            $this->getSigningSecret(),
            $ttl,
            $now
        );
    }

    /**
     * Resolve an authenticated user row from Bearer/X-Auth-Token header or legacy cookies.
     *
     * @return array<string, mixed>|null
     */
    public function authenticateRequest(ServerRequestInterface $request): ?array
    {
        $usersTable = $this->db->table('users');

        $token = $this->extractToken($request);
        if ($token !== null) {
            $claims = TokenAuth::verifyAccessToken($token, $this->getSigningSecret());
            if ($claims === null) {
                return null;
            }
            $user = $this->db->fetchOne("SELECT * FROM `{$usersTable}` WHERE username = ? LIMIT 1", [$claims['user']]);
            if ($user === null || (int)($user['groupid'] ?? 0) <= 0) {
                return null;
            }
            return $user;
        }

        $cookies = $request->getCookieParams();
        $prefix = $this->db->getTablePrefix();
        $cookieUser = isset($cookies[$prefix . 'user']) ? (string)$cookies[$prefix . 'user'] : '';
        $cookiePass = isset($cookies[$prefix . 'pass']) ? (string)$cookies[$prefix . 'pass'] : '';
        if ($cookieUser === '' || $cookiePass === '') {
            return null;
        }

        $user = $this->db->fetchOne("SELECT * FROM `{$usersTable}` WHERE username = ? LIMIT 1", [$cookieUser]);
        if ($user === null) {
            return null;
        }
        if (!hash_equals((string)($user['password'] ?? ''), $cookiePass) || (int)($user['groupid'] ?? 0) <= 0) {
            return null;
        }

        return $user;
    }

    /**
     * @param array<string, mixed> $user
     * @return array<string, mixed>
     */
    public function sanitizeUser(array $user): array
    {
        $nicksrev = $user['nicksrev'] ?? '';
        if (is_string($nicksrev) && $nicksrev !== '') {
            $decoded = json_decode($nicksrev, true);
            $nicksrev = is_array($decoded) ? $decoded : ['nicks' => [0]];
        } elseif (!is_array($nicksrev)) {
            $nicksrev = ['nicks' => [0]];
        }

        $achrev = $user['achrev'] ?? '';
        if (is_string($achrev) && $achrev !== '') {
            $decoded = json_decode($achrev, true);
            $achrev = is_array($decoded) ? $decoded : [];
        } elseif (!is_array($achrev)) {
            $achrev = [];
        }

        $validGames = (int)($user['validgames'] ?? 0);
        $winGames = (int)($user['wingames'] ?? 0);
        $winRate = $validGames > 0 ? round(($winGames / $validGames) * 100, 1) : 0.0;

        return [
            'uid' => (int)($user['uid'] ?? 0),
            'username' => (string)($user['username'] ?? ''),
            'groupid' => (int)($user['groupid'] ?? 0),
            'roomid' => (int)($user['roomid'] ?? 0),
            'lastgame' => (int)($user['lastgame'] ?? 0),
            'credits' => (int)($user['credits'] ?? 0),
            'credits2' => (int)($user['credits2'] ?? 0),
            'validgames' => $validGames,
            'wingames' => $winGames,
            'winrate' => $winRate,
            'gender' => (string)($user['gender'] ?? 'm'),
            'icon' => (int)($user['icon'] ?? 0),
            'club' => (int)($user['club'] ?? 0),
            'nick' => (string)($user['nick'] ?? '0'),
            'nicksrev' => $nicksrev,
            'achrev' => $achrev,
            'motto' => (string)($user['motto'] ?? ''),
            'killmsg' => (string)($user['killmsg'] ?? ''),
            'lastword' => (string)($user['lastword'] ?? ''),
            'u_templateid' => (int)($user['u_templateid'] ?? 0),
        ];
    }

    /**
     * @return array<int, string>
     */
    public function buildLegacyCookieHeaders(string $username, string $passwordHash, bool $clear = false): array
    {
        $prefix = $this->db->getTablePrefix();
        $expires = $clear ? gmdate('D, d M Y H:i:s \G\M\T', time() - 3600) : gmdate('D, d M Y H:i:s \G\M\T', time() + 86400 * 30);
        $path = $this->cookiePath !== '' ? $this->cookiePath : '/';
        $domainPart = $this->cookieDomain !== '' ? '; Domain=' . $this->cookieDomain : '';

        return [
            sprintf('%suser=%s; Expires=%s; Path=%s%s; HttpOnly; SameSite=Lax', $prefix, rawurlencode($username), $expires, $path, $domainPart),
            sprintf('%spass=%s; Expires=%s; Path=%s%s; HttpOnly; SameSite=Lax', $prefix, rawurlencode($passwordHash), $expires, $path, $domainPart),
        ];
    }

    private function extractToken(ServerRequestInterface $request): ?string
    {
        $authHeader = trim($request->getHeaderLine('Authorization'));
        if (stripos($authHeader, 'Bearer ') === 0) {
            $token = trim(substr($authHeader, 7));
            if ($token !== '') {
                return $token;
            }
        }

        $altHeader = trim($request->getHeaderLine('X-Auth-Token'));
        if ($altHeader !== '') {
            return $altHeader;
        }

        $queryToken = trim((string)($request->getQueryParams()['token'] ?? ''));
        return $queryToken !== '' ? $queryToken : null;
    }
}
