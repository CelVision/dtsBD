<?php

declare(strict_types=1);

/**
 * Unified Monorepo Front Controller (`backend/public/index.php`).
 *
 * Routes:
 * - Static files under `backend/public/` (under `php -S` CLI dev server)
 * - `/api/v2/*` and `/health` -> Slimmed Yii3 HTTP JSON API Gateway (requires PHP >= 8.1)
 * - Allowlisted legacy procedural entrypoints inside `backend/` (supports PHP 7.4+ and 8.1+)
 * - All other paths (e.g. direct probes for `config.inc.php`, `gamedata/`, `include/`, `src/`) -> HTTP 404 JSON
 */

$publicDir = __DIR__;
$backendRoot = dirname(__DIR__);
$rawUri = isset($_SERVER['REQUEST_URI']) ? (string)$_SERVER['REQUEST_URI'] : '/';
$uriPath = (string)parse_url($rawUri, PHP_URL_PATH);
if ($uriPath === '') {
    $uriPath = '/';
}

// Block raw replay .txt files from direct web access under public/records/
if (preg_match('#^/records/.*\.txt$#i', $uriPath)) {
    http_response_code(403);
    header('Content-Type: application/json; charset=UTF-8');
    echo '{"error":{"code":"forbidden","message":"Direct access to raw replay logs is forbidden."}}';
    return;
}

// PHP built-in server static asset passthrough (non-PHP files only under backend/public)
if (PHP_SAPI === 'cli-server') {
    $realPublic = realpath($publicDir);
    $candidate = realpath($publicDir . $uriPath);
    if (
        $realPublic !== false
        && $candidate !== false
        && strpos($candidate, $realPublic) === 0
        && is_file($candidate)
        && strtolower(pathinfo($candidate, PATHINFO_EXTENSION)) !== 'php'
    ) {
        return false;
    }
}

// SPA History fallback under /app/ (helps php -S and fallback routing serve built Vue 3 assets)
if ($uriPath === '/app' || strpos($uriPath, '/app/') === 0) {
    $appHtml = $publicDir . '/app/index.html';
    if (!preg_match('/\.[a-z0-9]{1,8}$/i', $uriPath) && is_file($appHtml)) {
        header('Content-Type: text/html; charset=UTF-8');
        readfile($appHtml);
        return;
    }
    http_response_code(404);
    header('Content-Type: application/json; charset=UTF-8');
    echo '{"error":{"code":"not_found","message":"SPA asset not found."}}';
    return;
}

// Explicit API v2 & health gateway routes -> Yii3 HttpApplicationRunner (PHP >= 8.1)
if ($uriPath === '/health' || $uriPath === '/api/v2' || strpos($uriPath, '/api/v2/') === 0) {
    if (PHP_VERSION_ID < 80100) {
        http_response_code(503);
        header('Content-Type: application/json; charset=UTF-8');
        echo json_encode([
            'error' => [
                'code' => 'php_version_required',
                'message' => '/api/v2/* requires PHP >= 8.1; current runtime is ' . PHP_VERSION,
            ],
        ]);
        return;
    }

    $_SERVER['SCRIPT_NAME'] = '/index.php';
    require_once $backendRoot . '/autoload.php';

    $runner = new \Yiisoft\Yii\Runner\Http\HttpApplicationRunner(
        $backendRoot,
        (bool)($_ENV['YII_DEBUG'] ?? false),
        (bool)($_ENV['YII_DEBUG'] ?? false),
        !empty($_ENV['YII_ENV']) ? (string)$_ENV['YII_ENV'] : null
    );
    $runner->run();
    return;
}

// Allowlisted legacy procedural web entrypoints inside backend/
$trimmed = ltrim($uriPath, '/');
if ($trimmed === '') {
    $trimmed = 'index.php';
}

$allowedLegacyScripts = [
    'admin.php' => true,
    'alive.php' => true,
    'announce.php' => true,
    'chat.php' => true,
    'command.php' => true,
    'end.php' => true,
    'errorpage.php' => true,
    'gambling.php' => true,
    'game.php' => true,
    'help.php' => true,
    'helpintro.php' => true,
    'helpmix.php' => true,
    'helpnpc.php' => true,
    'index.php' => true,
    'install.php' => true,
    'itemhelp.php' => true,
    'login.php' => true,
    'map.php' => true,
    'maphelp.php' => true,
    'messages.php' => true,
    'news.php' => true,
    'rank.php' => true,
    'record.php' => true,
    'record_backend.php' => true,
    'register.php' => true,
    'user.php' => true,
    'user_profile.php' => true,
    'valid.php' => true,
    'vn_postitem.php' => true,
    'vnworld.php' => true,
    'winner.php' => true,
];

if (isset($allowedLegacyScripts[$trimmed]) && is_file($backendRoot . '/' . $trimmed)) {
    chdir($backendRoot);
    $_SERVER['SCRIPT_FILENAME'] = $backendRoot . '/' . $trimmed;
    $_SERVER['SCRIPT_NAME'] = '/' . $trimmed;
    $_SERVER['PHP_SELF'] = '/' . $trimmed;
    require $backendRoot . '/' . $trimmed;
    return;
}

http_response_code(404);
header('Content-Type: application/json; charset=UTF-8');
echo '{"error":{"code":"not_found","message":"Endpoint not found."}}';
