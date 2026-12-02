<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Gateway;

/**
 * Stateless HMAC-SHA256 short-lived authentication tokens for WebSocket connections.
 */
class TokenAuth
{
    /**
     * Issue a signed WebSocket token bound to user, roomId, and pid.
     */
    public static function issue(
        string $username,
        int $roomId,
        int $pid,
        string $secret,
        int $ttl = 86400,
        ?int $now = null
    ): string {
        $issuedAt = $now !== null ? $now : time();
        $payload = [
            'user' => $username,
            'roomId' => $roomId,
            'pid' => $pid,
            'iat' => $issuedAt,
            'exp' => $issuedAt + $ttl,
        ];

        $b64Payload = self::base64UrlEncode((string)json_encode($payload, JSON_UNESCAPED_UNICODE));
        $sig = hash_hmac('sha256', $b64Payload, $secret, true);
        return $b64Payload . '.' . self::base64UrlEncode($sig);
    }

    /**
     * Verify token signature and expiration, returning decoded claims or null if invalid.
     *
     * @return array{user: string, roomId: int, pid: int, iat: int, exp: int}|null
     */
    public static function verify(string $token, string $secret, ?int $now = null): ?array
    {
        if ($token === '' || $secret === '') {
            return null;
        }

        $parts = explode('.', $token);
        if (count($parts) !== 2) {
            return null;
        }

        [$b64Payload, $b64Sig] = $parts;
        if ($b64Payload === '' || $b64Sig === '') {
            return null;
        }

        $expectedSig = self::base64UrlEncode(hash_hmac('sha256', $b64Payload, $secret, true));
        if (!hash_equals($expectedSig, $b64Sig)) {
            return null;
        }

        $decoded = self::base64UrlDecode($b64Payload);
        if ($decoded === null) {
            return null;
        }

        $claims = json_decode($decoded, true);
        if (!is_array($claims) || empty($claims['user']) || !isset($claims['exp'])) {
            return null;
        }

        $currentTime = $now !== null ? $now : time();
        if ((int)$claims['exp'] < $currentTime) {
            return null;
        }

        return [
            'user' => (string)$claims['user'],
            'roomId' => isset($claims['roomId']) ? (int)$claims['roomId'] : 0,
            'pid' => isset($claims['pid']) ? (int)$claims['pid'] : 0,
            'iat' => isset($claims['iat']) ? (int)$claims['iat'] : 0,
            'exp' => (int)$claims['exp'],
        ];
    }

    /**
     * Issue a signed stateless HTTP API access token bound to a user account.
     */
    public static function issueAccessToken(
        int $uid,
        string $username,
        int $groupid,
        string $secret,
        int $ttl = 604800,
        ?int $now = null
    ): string {
        $issuedAt = $now !== null ? $now : time();
        $payload = [
            'scope' => 'api',
            'uid' => $uid,
            'user' => $username,
            'groupid' => $groupid,
            'iat' => $issuedAt,
            'exp' => $issuedAt + $ttl,
        ];

        $b64Payload = self::base64UrlEncode((string)json_encode($payload, JSON_UNESCAPED_UNICODE));
        $sig = hash_hmac('sha256', $b64Payload, $secret, true);
        return $b64Payload . '.' . self::base64UrlEncode($sig);
    }

    /**
     * Verify a stateless HTTP API access token and return decoded claims or null if invalid.
     *
     * @return array{scope: string, uid: int, user: string, groupid: int, iat: int, exp: int}|null
     */
    public static function verifyAccessToken(string $token, string $secret, ?int $now = null): ?array
    {
        if ($token === '' || $secret === '') {
            return null;
        }

        $parts = explode('.', $token);
        if (count($parts) !== 2) {
            return null;
        }

        [$b64Payload, $b64Sig] = $parts;
        if ($b64Payload === '' || $b64Sig === '') {
            return null;
        }

        $expectedSig = self::base64UrlEncode(hash_hmac('sha256', $b64Payload, $secret, true));
        if (!hash_equals($expectedSig, $b64Sig)) {
            return null;
        }

        $decoded = self::base64UrlDecode($b64Payload);
        if ($decoded === null) {
            return null;
        }

        $claims = json_decode($decoded, true);
        if (!is_array($claims) || ($claims['scope'] ?? '') !== 'api' || empty($claims['user']) || !isset($claims['exp'])) {
            return null;
        }

        $currentTime = $now !== null ? $now : time();
        if ((int)$claims['exp'] < $currentTime) {
            return null;
        }

        return [
            'scope' => 'api',
            'uid' => isset($claims['uid']) ? (int)$claims['uid'] : 0,
            'user' => (string)$claims['user'],
            'groupid' => isset($claims['groupid']) ? (int)$claims['groupid'] : 1,
            'iat' => isset($claims['iat']) ? (int)$claims['iat'] : 0,
            'exp' => (int)$claims['exp'],
        ];
    }

    private static function base64UrlEncode(string $data): string
    {
        return rtrim(strtr(base64_encode($data), '+/', '-_'), '=');
    }

    private static function base64UrlDecode(string $data): ?string
    {
        $pad = strlen($data) % 4;
        if ($pad > 0) {
            $data .= str_repeat('=', 4 - $pad);
        }
        $decoded = base64_decode(strtr($data, '-_', '+/'), true);
        return $decoded === false ? null : $decoded;
    }
}
