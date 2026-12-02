<?php
/**
 * Phase 2 Step 2B Monorepo Physical Isolation, Front Controller Security & Routing Test.
 */
define('IN_GAME', true);
define('GAME_ROOT', dirname(__DIR__) . '/');
error_reporting(E_ALL ^ E_NOTICE);

require GAME_ROOT . './include/global.func.php';
require_once GAME_ROOT . './include/template.func.php';

$fail = 0;
function check($name, $cond) {
    global $fail;
    echo ($cond ? 'OK' : 'FAIL') . ": $name\n";
    if (!$cond) {
        $fail++;
    }
}

$monoRoot = dirname(GAME_ROOT) . '/';

// 1. Verify backend/ and backend/public/ physical structure & clean Monorepo root
$requiredBackend = [
    'backend/public/index.php',
    'backend/public/web.config',
    'backend/public/assets/js/common.js',
    'backend/public/assets/js/game20130526.js',
    'backend/public/assets/js/jquery.min.js',
    'backend/public/assets/css/style_20190718.css',
    'backend/public/tools/damage_calculator.html',
    'backend/public/tools/damage_calc.js',
    'backend/public/img/PB.gif',
    'backend/public/map/neomap.jpg',
    'backend/public/favicon.ico',
    'backend/bin/devtools.php',
    'backend/bin/ws_server.php',
    'backend/bot/botservice.php',
    'backend/include/common.inc.php',
    'backend/gamedata/system.php',
    'backend/gamedata/sql/all.sql',
    'docs/pastlogs/changelog2014.txt',
];
foreach ($requiredBackend as $rel) {
    check("P2B:存在 {$rel}", is_file($monoRoot . $rel));
}

$shouldNotExistAtRoot = [
    'index.php',
    'game.php',
    'command.php',
    'config.inc.php',
    'devtools.php',
    'botservice.php',
    'damage_calculator.html',
    'include',
    'gamedata',
    'templates',
    'src',
    'config',
    'img',
    'map',
    'records',
    'pastlogs',
    'public',
    'tests',
];
foreach ($shouldNotExistAtRoot as $rel) {
    check("P2B:仓库根已清理 {$rel}", !file_exists($monoRoot . $rel));
}

// 2. CSS & Template paths match backend/public/ DocumentRoot
$css = (string)file_get_contents($monoRoot . 'backend/public/assets/css/style_20190718.css');
check(
    'P2B:style_20190718.css 背景路径指向 ../../img/',
    strpos($css, 'url("../../img/') !== false && strpos($css, 'url("../../../img/') === false
);

parse_template('header', 1, './templates/default/');
$hdrTpl = (string)file_get_contents(GAME_ROOT . 'gamedata/templates/1_header.tpl.php');
check(
    'P2B:编译后 header.htm 引用 assets/{css,js}/ 路径',
    strpos($hdrTpl, 'assets/css/style_20190718.css') !== false
    && strpos($hdrTpl, 'assets/js/game20130526.js') !== false
    && strpos($hdrTpl, 'public/assets/') === false
);

// 3. Live HTTP Front Controller End-to-End Test via PHP built-in server on backend/public
$port = 18923 + (PHP_VERSION_ID >= 80100 ? 1 : 0);
$docRoot = GAME_ROOT . 'public';
$router = $docRoot . '/index.php';
$phpBin = PHP_BINARY;
$cmd = [$phpBin, '-S', "127.0.0.1:{$port}", '-t', $docRoot, $router];
$descriptors = [0 => ['pipe', 'r'], 1 => ['pipe', 'w'], 2 => ['pipe', 'w']];
$proc = @proc_open($cmd, $descriptors, $pipes, $docRoot);
check('P2B:启动 backend/public 独立 Front Controller 测试服务', is_resource($proc));

if (is_resource($proc)) {
    try {
        $ready = false;
        for ($i = 0; $i < 25; $i++) {
            usleep(100000);
            $fp = @fsockopen('127.0.0.1', $port, $errno, $errstr, 0.2);
            if (is_resource($fp)) {
                fclose($fp);
                $ready = true;
                break;
            }
        }
        check('P2B:Front Controller HTTP 端口监听就绪', $ready);

        if ($ready) {
            $httpGet = static function (string $path) use ($port): array {
                $ctx = stream_context_create(['http' => ['ignore_errors' => true, 'timeout' => 5]]);
                $body = (string)@file_get_contents("http://127.0.0.1:{$port}{$path}", false, $ctx);
                $statusLine = $http_response_header[0] ?? '';
                $code = 0;
                if (preg_match('#HTTP/\S+\s+(\d+)#', $statusLine, $m)) {
                    $code = (int)$m[1];
                }
                return [$code, $body];
            };

            // Static assets
            [$cCss, $bCss] = $httpGet('/assets/css/style_20190718.css');
            [$cTool, $bTool] = $httpGet('/tools/damage_calculator.html');
            check('P2B:HTTP 静态资产 /assets/css/ 与 /tools/ 正常返回 200', $cCss === 200 && strpos($bCss, '../../img/') !== false && $cTool === 200);

            // Legacy web entrypoint via Front Controller allowlist
            [$cRoot, $bRoot] = $httpGet('/');
            [$cIdx, $bIdx] = $httpGet('/index.php');
            check(
                'P2B:HTTP 老入口 / 与 /index.php 经 Front Controller 返回 200 且含 assets/js/',
                $cRoot === 200 && strpos($bRoot, 'assets/js/game20130526.js') !== false
                && $cIdx === 200 && strpos($bIdx, 'assets/js/game20130526.js') !== false
            );

            // Security isolation blocks
            [$cCfg, ] = $httpGet('/config.inc.php');
            [$cSql, ] = $httpGet('/gamedata/sql/all.sql');
            [$cRec, ] = $httpGet('/records/1/test/record.txt');
            [$cDev, ] = $httpGet('/bin/devtools.php');
            check(
                'P2B:HTTP 安全隔离拦截敏感路径 (config.inc/gamedata/bin=>404, raw records/*.txt=>403)',
                $cCfg === 404 && $cSql === 404 && $cDev === 404 && $cRec === 403
            );

            // SPA /app/ History fallback when frontend build exists in backend/public/app/
            if (is_file($docRoot . '/app/index.html')) {
                [$cSpaRoot, $bSpaRoot] = $httpGet('/app/items');
                [$cSpaMiss, ] = $httpGet('/app/assets/nonexistent.js');
                check(
                    'P3.0:HTTP Front Controller 支持 /app/* SPA History 回退且拦截缺失静态资产 404',
                    $cSpaRoot === 200 && strpos($bSpaRoot, '<div id="app">') !== false && $cSpaMiss === 404
                );
            }

            // API v2 gateway route behavior matches PHP version
            [$cApi, $bApi] = $httpGet('/api/v2/health');
            $apiJson = json_decode($bApi, true);
            if (PHP_VERSION_ID >= 80100) {
                [$cCfgSys, $bCfgSys] = $httpGet('/api/v2/config/system');
                check(
                    'P2B:HTTP PHP>=8.1 /api/v2/health 与 /api/v2/config/system 返回 200 JSON',
                    $cApi === 200 && ($apiJson['status'] ?? '') === 'ok' && $cCfgSys === 200
                );
            } else {
                check(
                    'P2B:HTTP PHP<8.1 访问 /api/v2/health 清晰返回 503 版本提示 JSON',
                    $cApi === 503 && ($apiJson['error']['code'] ?? '') === 'php_version_required'
                );
            }
        }
    } finally {
        foreach ($pipes as $p) {
            if (is_resource($p)) {
                @fclose($p);
            }
        }
        $status = proc_get_status($proc);
        if (!empty($status['running'])) {
            if (stripos(PHP_OS, 'WIN') === 0) {
                @pclose(@popen('taskkill /F /T /PID ' . (int)$status['pid'] . ' >NUL 2>&1', 'r'));
            } else {
                @proc_terminate($proc);
            }
        }
        @proc_close($proc);
    }
}

echo $fail ? "\n*** {$fail} FAILURES ***\n" : "\nALL PASSED\n";
exit($fail ? 1 : 0);
