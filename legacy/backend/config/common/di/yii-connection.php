<?php

declare(strict_types=1);

use Yiisoft\Db\Connection\ConnectionInterface;
use Yiisoft\Db\Driver\Pdo\PdoConnectionInterface;
use Yiisoft\Db\Driver\Pdo\PdoDriverInterface;
use Yiisoft\Db\Mysql\Connection;
use Yiisoft\Db\Mysql\Driver;
use Yiisoft\Db\Mysql\Dsn;
use Yiisoft\Definitions\DynamicReference;

/** @var array $params */

return [
    ConnectionInterface::class => Connection::class,
    PdoConnectionInterface::class => Connection::class,
    PdoDriverInterface::class => Driver::class,
    Driver::class => [
        '__construct()' => [
            'dsn' => DynamicReference::to(static fn (Dsn $dsn) => $dsn->asString()),
            'username' => $params['db']['username'],
            'password' => $params['db']['password'],
        ],
        'charset()' => [$params['db']['options']['charset'] ?? 'utf8mb4'],
    ],
    Dsn::class => [
        '__construct()' => [
            'driver' => $params['db']['driver'],
            'host' => $params['db']['host'],
            'databaseName' => $params['db']['databaseName'],
            'port' => $params['db']['port'],
            'options' => $params['db']['options'],
        ],
    ],
];
