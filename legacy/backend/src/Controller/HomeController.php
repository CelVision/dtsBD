<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Controller;

use Psr\Http\Message\ResponseInterface;
use Yiisoft\DataResponse\DataResponseFactoryInterface;

/**
 * Stateless JSON API health/metadata controller for the slimmed Yii3 HTTP gateway.
 */
final class HomeController
{
    public function __construct(
        private DataResponseFactoryInterface $responseFactory,
    ) {
    }

    public function index(): ResponseInterface
    {
        return $this->responseFactory->createResponse([
            'service' => 'phpdts-api',
            'protocol' => 'phpdts.v2',
            'status' => 'ok',
            'timestamp' => time(),
            'runtime' => [
                'phpVersion' => PHP_VERSION,
                'mysqliLoaded' => extension_loaded('mysqli'),
                'pdoMysqlLoaded' => extension_loaded('pdo_mysql'),
                'socketsLoaded' => extension_loaded('sockets'),
            ],
        ]);
    }
}
