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
 * Stateless JSON authentication controller (`login`, `register`, `logout`, `me`)
 * supporting both Bearer access tokens and legacy browser login cookies.
 */
final class AuthController extends AbstractApiController
{
    public function __construct(
        DataResponseFactoryInterface $responseFactory,
        private ApiDatabase $db,
        private ApiAuthService $auth,
    ) {
        parent::__construct($responseFactory);
    }

    public function login(ServerRequestInterface $request): ResponseInterface
    {
        $body = $this->parseBody($request);
        $username = trim((string)($body['username'] ?? ''));
        $password = (string)($body['password'] ?? '');

        $nameCheck = $this->auth->validateUsername($username);
        if ($nameCheck !== 'name_ok') {
            return $this->error($nameCheck, 'Invalid username format or restricted name.', Status::UNPROCESSABLE_ENTITY);
        }
        $passCheck = $this->auth->validatePassword($password, $password);
        if ($passCheck !== 'pass_ok') {
            return $this->error($passCheck, 'Invalid password format.', Status::UNPROCESSABLE_ENTITY);
        }

        $ip = $this->resolveClientIp($request);
        if ($this->auth->isIpBanned($ip)) {
            return $this->error('ip_banned', 'Client IP is banned.', Status::FORBIDDEN);
        }

        $usersTable = $this->db->table('users');
        $user = $this->db->fetchOne("SELECT * FROM `{$usersTable}` WHERE username = ? LIMIT 1", [$username]);
        if ($user === null) {
            return $this->error('user_not_exists', 'Account does not exist.', Status::UNAUTHORIZED);
        }
        if ((int)($user['groupid'] ?? 0) <= 0) {
            return $this->error('user_ban', 'Account is disabled.', Status::FORBIDDEN);
        }

        $passwordHash = md5($password);
        if (!hash_equals((string)($user['password'] ?? ''), $passwordHash)) {
            return $this->error('wrong_pw', 'Incorrect password.', Status::UNAUTHORIZED);
        }

        if ($ip !== '' && $ip !== (string)($user['ip'] ?? '')) {
            $this->db->update($usersTable, ['ip' => $ip], 'uid = ?', [(int)$user['uid']]);
            $user['ip'] = $ip;
        }

        $ttl = 604800;
        $token = $this->auth->issueTokenForUser($user, $ttl);
        $response = $this->ok([
            'token' => $token,
            'tokenType' => 'Bearer',
            'expiresIn' => $ttl,
            'user' => $this->auth->sanitizeUser($user),
        ]);

        if (($body['setCookie'] ?? true) !== false) {
            foreach ($this->auth->buildLegacyCookieHeaders($username, $passwordHash) as $cookieHeader) {
                $response = $response->withAddedHeader('Set-Cookie', $cookieHeader);
            }
        }

        return $response;
    }

    public function register(ServerRequestInterface $request): ResponseInterface
    {
        $body = $this->parseBody($request);
        $username = trim((string)($body['username'] ?? ''));
        $password = (string)($body['password'] ?? '');
        $confirm = (string)($body['confirmPassword'] ?? $password);

        $nameCheck = $this->auth->validateUsername($username);
        if ($nameCheck !== 'name_ok') {
            return $this->error($nameCheck, 'Invalid username format or restricted name.', Status::UNPROCESSABLE_ENTITY);
        }
        $passCheck = $this->auth->validatePassword($password, $confirm);
        if ($passCheck !== 'pass_ok') {
            return $this->error($passCheck, 'Password validation failed.', Status::UNPROCESSABLE_ENTITY);
        }

        $ip = $this->resolveClientIp($request);
        if ($this->auth->isIpBanned($ip)) {
            return $this->error('ip_banned', 'Client IP is banned.', Status::FORBIDDEN);
        }

        $usersTable = $this->db->table('users');
        $existing = $this->db->fetchOne("SELECT uid FROM `{$usersTable}` WHERE username = ? LIMIT 1", [$username]);
        if ($existing !== null) {
            return $this->error('name_exists', 'Username already exists.', Status::CONFLICT);
        }

        $passwordHash = md5($password);
        $gender = ((string)($body['gender'] ?? 'm')) === 'f' ? 'f' : 'm';
        $icon = max(0, (int)($body['icon'] ?? 0));
        $motto = mb_substr(trim((string)($body['motto'] ?? '')), 0, 30, 'UTF-8');
        $killmsg = mb_substr(trim((string)($body['killmsg'] ?? '')), 0, 30, 'UTF-8');
        $lastword = mb_substr(trim((string)($body['lastword'] ?? '')), 0, 30, 'UTF-8');
        $nicksrev = (string)json_encode(['nicks' => [0]], JSON_UNESCAPED_UNICODE);

        $this->db->insert($usersTable, [
            'username' => $username,
            'password' => $passwordHash,
            'groupid' => 1,
            'ip' => $ip,
            'credits' => 0,
            'gender' => $gender,
            'icon' => $icon,
            'motto' => $motto,
            'killmsg' => $killmsg,
            'lastword' => $lastword,
            'nick' => '0',
            'nicksrev' => $nicksrev,
        ]);

        $created = $this->db->fetchOne("SELECT * FROM `{$usersTable}` WHERE username = ? LIMIT 1", [$username]);
        if ($created === null) {
            return $this->error('db_failure', 'Account registration failed.', Status::INTERNAL_SERVER_ERROR);
        }

        $ttl = 604800;
        $token = $this->auth->issueTokenForUser($created, $ttl);
        $response = $this->ok([
            'token' => $token,
            'tokenType' => 'Bearer',
            'expiresIn' => $ttl,
            'user' => $this->auth->sanitizeUser($created),
        ], Status::CREATED);

        if (($body['setCookie'] ?? true) !== false) {
            foreach ($this->auth->buildLegacyCookieHeaders($username, $passwordHash) as $cookieHeader) {
                $response = $response->withAddedHeader('Set-Cookie', $cookieHeader);
            }
        }

        return $response;
    }

    public function logout(): ResponseInterface
    {
        $response = $this->ok(['status' => 'ok']);
        foreach ($this->auth->buildLegacyCookieHeaders('', '', true) as $cookieHeader) {
            $response = $response->withAddedHeader('Set-Cookie', $cookieHeader);
        }
        return $response;
    }

    public function me(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }
        return $this->ok([
            'user' => $this->auth->sanitizeUser($user),
        ]);
    }

    private function resolveClientIp(ServerRequestInterface $request): string
    {
        $server = $request->getServerParams();
        return trim((string)($server['REMOTE_ADDR'] ?? '127.0.0.1'));
    }
}
