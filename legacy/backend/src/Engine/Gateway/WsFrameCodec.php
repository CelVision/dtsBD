<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Gateway;

/**
 * Pure PHP 7.4 RFC 6455 WebSocket handshake parser and frame encoder/decoder.
 */
class WsFrameCodec
{
    public const OPCODE_CONTINUATION = 0x0;
    public const OPCODE_TEXT = 0x1;
    public const OPCODE_BINARY = 0x2;
    public const OPCODE_CLOSE = 0x8;
    public const OPCODE_PING = 0x9;
    public const OPCODE_PONG = 0xA;

    private const GUID = '258EAFA5-E914-47DA-95CA-C5AB0DC85B11';

    /**
     * Parse raw HTTP Upgrade request headers (supports both direct GET /ws and IIS ARR X-Original-URL).
     *
     * @return array{method: string, uri: string, path: string, query: array<string, string>, headers: array<string, string>, secKey: string}|null
     */
    public static function parseHttpUpgradeRequest(string $rawHeader): ?array
    {
        $lines = preg_split("/\r\n|\n|\r/", trim($rawHeader));
        if (!$lines || count($lines) < 2) {
            return null;
        }

        $requestLine = array_shift($lines);
        if (!preg_match('/^(GET)\s+(\S+)\s+HTTP\/\d\.\d$/i', trim($requestLine), $matches)) {
            return null;
        }

        $method = strtoupper($matches[1]);
        $uri = $matches[2];
        $headers = [];
        foreach ($lines as $line) {
            $pos = strpos($line, ':');
            if ($pos === false) {
                continue;
            }
            $name = strtolower(trim(substr($line, 0, $pos)));
            $val = trim(substr($line, $pos + 1));
            $headers[$name] = $val;
        }

        if (empty($headers['sec-websocket-key'])) {
            return null;
        }
        $upgrade = isset($headers['upgrade']) ? strtolower($headers['upgrade']) : '';
        if ($upgrade !== 'websocket') {
            return null;
        }

        $effectiveUri = !empty($headers['x-original-url']) ? $headers['x-original-url'] : $uri;
        $parsed = parse_url($effectiveUri);
        $path = isset($parsed['path']) ? (string)$parsed['path'] : '/';
        $query = [];
        if (!empty($parsed['query'])) {
            parse_str($parsed['query'], $query);
        } elseif (strpos($uri, '?') !== false) {
            $fallbackParsed = parse_url($uri);
            if (!empty($fallbackParsed['query'])) {
                parse_str($fallbackParsed['query'], $query);
            }
        }

        return [
            'method' => $method,
            'uri' => $effectiveUri,
            'path' => $path,
            'query' => $query,
            'headers' => $headers,
            'secKey' => $headers['sec-websocket-key'],
        ];
    }

    /**
     * Build the RFC 6455 HTTP 101 Switching Protocols response for a valid client key.
     */
    public static function buildHandshakeResponse(string $secKey): string
    {
        $accept = base64_encode(sha1(trim($secKey) . self::GUID, true));
        return "HTTP/1.1 101 Switching Protocols\r\n"
            . "Upgrade: websocket\r\n"
            . "Connection: Upgrade\r\n"
            . "Sec-WebSocket-Accept: {$accept}\r\n\r\n";
    }

    /**
     * Encode an unmasked server-to-client WebSocket frame.
     */
    public static function encodeFrame(string $payload, int $opcode = self::OPCODE_TEXT): string
    {
        $finAndOpcode = 0x80 | ($opcode & 0x0F);
        $len = strlen($payload);
        $header = chr($finAndOpcode);

        if ($len < 126) {
            $header .= chr($len);
        } elseif ($len <= 0xFFFF) {
            $header .= chr(126) . pack('n', $len);
        } else {
            $header .= chr(127) . pack('NN', 0, $len);
        }

        return $header . $payload;
    }

    /**
     * Encode a masked client-to-server WebSocket frame (used by test clients).
     */
    public static function encodeMaskedFrame(string $payload, int $opcode = self::OPCODE_TEXT): string
    {
        $finAndOpcode = 0x80 | ($opcode & 0x0F);
        $len = strlen($payload);
        $header = chr($finAndOpcode);

        if ($len < 126) {
            $header .= chr(0x80 | $len);
        } elseif ($len <= 0xFFFF) {
            $header .= chr(0x80 | 126) . pack('n', $len);
        } else {
            $header .= chr(0x80 | 127) . pack('NN', 0, $len);
        }

        $mask = random_bytes(4);
        $masked = '';
        for ($i = 0; $i < $len; $i++) {
            $masked .= $payload[$i] ^ $mask[$i % 4];
        }

        return $header . $mask . $masked;
    }

    /**
     * Decode all complete WebSocket frames present at the head of `$buffer` and strip consumed bytes.
     *
     * @return array<int, array{opcode: int, payload: string, fin: bool}>
     */
    public static function decodeFrames(string &$buffer): array
    {
        $frames = [];

        while (strlen($buffer) >= 2) {
            $b1 = ord($buffer[0]);
            $b2 = ord($buffer[1]);
            $fin = ($b1 & 0x80) !== 0;
            $opcode = $b1 & 0x0F;
            $masked = ($b2 & 0x80) !== 0;
            $payloadLen = $b2 & 0x7F;
            $offset = 2;
            $totalLen = strlen($buffer);

            if ($payloadLen === 126) {
                if ($totalLen < $offset + 2) {
                    break;
                }
                $unpacked = unpack('nlen', substr($buffer, $offset, 2));
                $payloadLen = (int)$unpacked['len'];
                $offset += 2;
            } elseif ($payloadLen === 127) {
                if ($totalLen < $offset + 8) {
                    break;
                }
                $unpacked = unpack('Nhi/Nlo', substr($buffer, $offset, 8));
                $payloadLen = ((int)$unpacked['hi'] << 32) | (int)$unpacked['lo'];
                $offset += 8;
            }

            $maskKey = '';
            if ($masked) {
                if ($totalLen < $offset + 4) {
                    break;
                }
                $maskKey = substr($buffer, $offset, 4);
                $offset += 4;
            }

            if ($totalLen < $offset + $payloadLen) {
                break;
            }

            $payload = substr($buffer, $offset, $payloadLen);
            $offset += $payloadLen;
            $buffer = substr($buffer, $offset);

            if ($masked && $payloadLen > 0) {
                $unmasked = '';
                for ($i = 0; $i < $payloadLen; $i++) {
                    $unmasked .= $payload[$i] ^ $maskKey[$i % 4];
                }
                $payload = $unmasked;
            }

            $frames[] = [
                'opcode' => $opcode,
                'payload' => $payload,
                'fin' => $fin,
            ];
        }

        return $frames;
    }
}
