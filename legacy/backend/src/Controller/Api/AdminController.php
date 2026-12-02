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
 * Admin-only REST status & configuration audit endpoints (`/api/v2/admin/*`, requires `groupid >= 9`).
 */
final class AdminController extends AbstractApiController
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

    public function status(ServerRequestInterface $request): ResponseInterface
    {
        $user = $this->auth->authenticateRequest($request);
        if ($user === null) {
            return $this->error('no_login', 'Authentication required.', Status::UNAUTHORIZED);
        }
        if ((int)($user['groupid'] ?? 0) < 9) {
            return $this->error('forbidden', 'Administrator privilege (groupid >= 9) required.', Status::FORBIDDEN);
        }

        $gameTable = $this->db->table('game');
        $usersTable = $this->db->table('users');
        $rooms = $this->db->fetchAll("SELECT groomid, gamecfg, gamenum, gamestate, groomnums, groomownid, validnum, alivenum, starttime FROM `{$gameTable}` ORDER BY groomid ASC");
        $userCount = (int)($this->db->fetchScalar("SELECT COUNT(*) FROM `{$usersTable}`") ?? 0);

        $configDir = rtrim($this->gameRoot, '/\\') . '/gamedata/config';
        $jsonConfigs = [];
        foreach (glob($configDir . '/*.json') ?: [] as $file) {
            $jsonConfigs[] = [
                'file' => basename($file),
                'bytes' => filesize($file),
                'mtime' => filemtime($file),
            ];
        }

        return $this->ok([
            'admin' => (string)$user['username'],
            'dbDriver' => $this->db->getActiveDriverName(),
            'userCount' => $userCount,
            'rooms' => $rooms,
            'configFiles' => $jsonConfigs,
        ]);
    }
}
