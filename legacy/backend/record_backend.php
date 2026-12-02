<?php
define('CURSCRIPT', 'record_backend');

require './include/common.inc.php';

if (!$cuser || !$cpass || !$udata || $udata['password'] != $cpass || (int)$udata['groupid'] <= 0) {
    http_response_code(403);
    header('Content-Type: application/json; charset=utf-8');
    echo json_encode(['message' => 'Forbidden']);
    exit;
}

try {
    $jsonData = file_get_contents('php://input');
    if (!is_string($jsonData) || strlen($jsonData) > 2 * 1024 * 1024) {
        http_response_code(413);
        echo json_encode(['message' => 'Payload too large']);
        return;
    }
    $requestData = json_decode($jsonData, true);

    if (!is_array($requestData) || !isset($requestData['lastRecord'])) {
        http_response_code(400);
        echo json_encode(['message' => 'Invalid JSON data']);
        return;
    }

    global $gamenum;
    $safeGamenum = max(0, (int)$gamenum);
    $safeUser = preg_replace('/[^\x{4e00}-\x{9fa5}A-Za-z0-9_-]/u', '_', (string)$cuser);
    if ($safeUser === '' || $safeUser === '.' || $safeUser === '..') {
        $safeUser = 'player';
    }

    $lastRecord = (string)$requestData['lastRecord'];
    $directoryPath = GAME_ROOT . "./public/records/{$safeGamenum}/{$safeUser}";
    $filePath = "{$directoryPath}/record.txt";

    if (!is_dir($directoryPath) && !mkdir($directoryPath, 0775, true)) {
        throw new Exception('Failed to create directory');
    }

    if (file_put_contents($filePath, $lastRecord . "\n", FILE_APPEND | LOCK_EX) === false) {
        throw new Exception('Failed to write data to file');
    }

    echo json_encode([
        'message' => 'Success',
    ]);
} catch (Exception $e) {
    http_response_code(500);
    echo json_encode(['message' => $e->getMessage()]);
}
