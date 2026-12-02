<?php

declare(strict_types=1);

use NMForce\PHPDTS\Service\ApiAuthService;
use NMForce\PHPDTS\Service\ApiDatabase;

/** @var array $params */

return [
    ApiDatabase::class => [
        '__construct()' => [
            'host' => (string)($params['db']['host'] ?? '127.0.0.1'),
            'databaseName' => (string)($params['db']['databaseName'] ?? 'acdts3'),
            'username' => (string)($params['db']['username'] ?? ''),
            'password' => (string)($params['db']['password'] ?? ''),
            'port' => (int)($params['db']['port'] ?? 3306),
            'charset' => (string)($params['db']['options']['charset'] ?? 'utf8mb4'),
            'tablePrefix' => (string)($params['db']['tablePrefix'] ?? 'acbra3_'),
        ],
    ],
    ApiAuthService::class => [
        '__construct()' => [
            'db' => Yiisoft\Definitions\Reference::to(ApiDatabase::class),
            'authKey' => (string)($params['app']['authKey'] ?? 'bra'),
            'salt' => (string)($params['app']['salt'] ?? ''),
            'cookieDomain' => (string)($params['app']['cookieDomain'] ?? ''),
            'cookiePath' => (string)($params['app']['cookiePath'] ?? '/'),
        ],
    ],
];
