<?php

/**
 * PHPDTS Stage 3 WebSocket Gateway & 1Hz Active RoomTimer Daemon.
 *
 * Usage:
 *   C:\soft\7.4\php.exe bin/ws_server.php [--host=127.0.0.1] [--port=2346] [--max-ticks=0]
 */
if (PHP_SAPI !== 'cli') {
    exit('CLI only.');
}

define('CURSCRIPT', 'ws_server');
$_SERVER['HTTP_HOST'] = '127.0.0.1';
$_SERVER['REQUEST_URI'] = '/ws_server';

require dirname(__DIR__) . '/include/common.inc.php';
require_once GAME_ROOT . './include/game.func.php';

if (ob_get_level() > 0) {
    ob_end_clean();
}

error_reporting(E_ALL ^ E_NOTICE);

$host = '127.0.0.1';
$port = 2346;
$maxTicks = 0;

foreach ($argv as $arg) {
    if (strpos($arg, '--host=') === 0) {
        $host = substr($arg, 7);
    } elseif (strpos($arg, '--port=') === 0) {
        $port = (int)substr($arg, 7);
    } elseif (strpos($arg, '--max-ticks=') === 0) {
        $maxTicks = (int)substr($arg, 12);
    }
}

$secret = !empty($salt) ? (string)$salt : (!empty($authkey) ? (string)$authkey : 'phpdts_ws_secret');
$server = new \NMForce\PHPDTS\Engine\Gateway\WsServer($host, $port, $secret, true);
$server->start();

if (function_exists('pcntl_signal')) {
    pcntl_signal(SIGINT, static function () use ($server) {
        $server->stop();
    });
}
register_shutdown_function(static function () use ($server) {
    $server->stop();
});

echo "[PHPDTS WS] Listening on ws://{$host}:{$server->getBoundPort()} (RoomTimer 1Hz enabled)\n";
$server->run($maxTicks);
$server->stop();
