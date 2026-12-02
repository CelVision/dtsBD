<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Event;

use NMForce\PHPDTS\Engine\Kernel\GameKernel;

/**
 * Dual-channel logger outputting structured `DomainEvent` records alongside legacy `$GLOBALS['log']` HTML.
 *
 * Replaces ad-hoc `$log .= ...` string concatenation + inline `<script>` injection in gradual M4.5 passes,
 * while remaining 100% compatible with existing templates expecting `$GLOBALS['log']`.
 */
class GameLogger
{
    public function info(string $html, string $eventType = 'ui.info', array $payload = [], ?int $actorPid = null): void
    {
        $this->record('info', $html, $eventType, $payload, $actorPid);
    }

    public function warn(string $html, string $eventType = 'ui.warn', array $payload = [], ?int $actorPid = null): void
    {
        $this->record('warn', $html, $eventType, $payload, $actorPid);
    }

    public function combat(string $html, string $eventType = 'combat.info', array $payload = [], ?int $actorPid = null): void
    {
        $this->record('combat', $html, $eventType, $payload, $actorPid);
    }

    public function item(string $html, string $eventType = 'item.info', array $payload = [], ?int $actorPid = null): void
    {
        $this->record('item', $html, $eventType, $payload, $actorPid);
    }

    /**
     * Append pure HTML without emitting a domain event (for cosmetic line breaks or legacy formatting).
     */
    public function appendRaw(string $html): void
    {
        if (!isset($GLOBALS['log'])) {
            $GLOBALS['log'] = '';
        }
        $GLOBALS['log'] .= $html;
    }

    /**
     * Emit a structured cooldown/status timer via `$gamedata['timer']` + `ui.timer` event instead of inline `<script>`.
     */
    public function appendCooldownTimer(int $timerMs, string $prefixHtml = '', string $eventType = 'ui.timer'): void
    {
        $safeMs = max(0, $timerMs);
        if (!isset($GLOBALS['gamedata']) || !is_array($GLOBALS['gamedata'])) {
            $GLOBALS['gamedata'] = [];
        }
        $GLOBALS['gamedata']['timer'] = $safeMs;

        $secStr = number_format($safeMs / 1000, 1, '.', '');
        $html = $prefixHtml . '<span id="timer" class="yellow">' . $secStr . '</span>秒<br>';
        $this->record('timer', $html, $eventType, [
            'timerMs' => $safeMs,
        ], null);
    }

    public function getHtml(): string
    {
        return isset($GLOBALS['log']) ? (string)$GLOBALS['log'] : '';
    }

    public function clearHtml(): void
    {
        $GLOBALS['log'] = '';
    }

    /**
     * @param array<string, mixed> $payload
     */
    private function record(string $channel, string $html, string $eventType, array $payload, ?int $actorPid): void
    {
        if ($html !== '') {
            if (!isset($GLOBALS['log'])) {
                $GLOBALS['log'] = '';
            }
            $GLOBALS['log'] .= $html;
        }

        $pid = $actorPid;
        if ($pid === null && isset($GLOBALS['pid'])) {
            $pid = (int)$GLOBALS['pid'];
        }

        $category = strpos($eventType, '.') !== false ? substr($eventType, 0, (int)strpos($eventType, '.')) : $channel;
        $eventPayload = $payload;
        if (!isset($eventPayload['channel'])) {
            $eventPayload['channel'] = $channel;
        }
        if ($html !== '' && !isset($eventPayload['html'])) {
            $eventPayload['html'] = $html;
        }

        GameKernel::instance()->events()->emitEvent(
            $eventType,
            $category !== '' ? $category : 'ui',
            $eventPayload,
            $pid
        );
    }
}
