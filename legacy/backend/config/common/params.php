<?php

declare(strict_types=1);

$rootDir = dirname(__DIR__, 2);

$legacyCfg = (static function () use ($rootDir): array {
    $cfgPath = $rootDir . '/config.inc.php';
    $sysPath = $rootDir . '/gamedata/system.php';
    $data = [];
    if (is_file($cfgPath)) {
        include $cfgPath;
        $data = [
            'host' => $dbhost ?? null,
            'databaseName' => $dbname ?? null,
            'username' => $dbuser ?? null,
            'password' => $dbpw ?? null,
            'charset' => $dbcharset ?? null,
            'tablePrefix' => $tablepre ?? 'acbra3_',
            'authKey' => $authkey ?? 'bra',
            'salt' => $salt ?? '',
            'cookieDomain' => $cookiedomain ?? '',
            'cookiePath' => $cookiepath ?? '/',
            'gameFounder' => $gamefounder ?? '',
            'onlineHold' => $onlinehold ?? 900,
            'moveUt' => $moveut ?? 8,
            'moveUtMin' => $moveutmin ?? 0,
        ];
    }
    if (is_file($sysPath)) {
        include $sysPath;
        $data['roomModes'] = isset($roommodes) && is_array($roommodes) ? $roommodes : [1 => '常规模式', 2 => '快速模式'];
        $data['startMin'] = $startmin ?? 1;
        $data['iconLimit'] = $iconlimit ?? 20;
        $data['gameVersion'] = $gameversion ?? '';
    }
    return $data;
})();

return [
    'app' => [
        'charset' => 'UTF-8',
        'locale' => 'zh',
        'name' => 'phpdts',
        'gameRoot' => $rootDir,
        'authKey' => $_ENV['APP_AUTH_KEY'] ?? ($legacyCfg['authKey'] ?? 'bra'),
        'salt' => $_ENV['APP_SALT'] ?? ($legacyCfg['salt'] ?? ''),
        'cookieDomain' => $legacyCfg['cookieDomain'] ?? '',
        'cookiePath' => $legacyCfg['cookiePath'] ?? '/',
        'gameFounder' => $legacyCfg['gameFounder'] ?? '',
        'onlineHold' => (int)($legacyCfg['onlineHold'] ?? 900),
        'moveUt' => (int)($legacyCfg['moveUt'] ?? 8),
        'moveUtMin' => (int)($legacyCfg['moveUtMin'] ?? 0),
        'startMin' => (int)($legacyCfg['startMin'] ?? 1),
        'iconLimit' => (int)($legacyCfg['iconLimit'] ?? 20),
        'gameVersion' => (string)($legacyCfg['gameVersion'] ?? ''),
        'roomModes' => $legacyCfg['roomModes'] ?? [1 => '常规模式', 2 => '快速模式'],
    ],
    'locale' => [
        'locales' => ['en' => 'en-US', 'zh' => 'zh-CN'],
    ],
    'yiisoft/aliases' => [
        'aliases' => [
            '@root' => $rootDir,
            '@runtime' => '@root/runtime',
            '@vendor' => '@root/vendor',
        ],
    ],
    'db' => [
        'driver' => 'mysql',
        'host' => $_ENV['DB_HOST'] ?? ($legacyCfg['host'] ?? '127.0.0.1'),
        'databaseName' => $_ENV['DB_NAME'] ?? ($legacyCfg['databaseName'] ?? 'acdts3'),
        'port' => $_ENV['DB_PORT'] ?? '3306',
        'options' => ['charset' => $_ENV['DB_CHARSET'] ?? ($legacyCfg['charset'] ?? 'utf8mb4')],
        'username' => $_ENV['DB_USER'] ?? ($legacyCfg['username'] ?? ''),
        'password' => $_ENV['DB_PASSWORD'] ?? ($legacyCfg['password'] ?? ''),
        'tablePrefix' => $_ENV['DB_TABLE_PREFIX'] ?? ($legacyCfg['tablePrefix'] ?? 'acbra3_'),
    ],
];
