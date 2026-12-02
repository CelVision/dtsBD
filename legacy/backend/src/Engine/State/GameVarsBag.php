<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\State;

/**
 * Semantic lifecycle facade over room `$gamevars` (18+ dynamic match flags stored in `game.gamevars` JSON).
 *
 * Lifecycle Schema Index:
 * - `world` (Match-scoped environment overrides):
 *   `nocoal` (bool: moonless coal canisters disabled after Poetry of Ruin),
 *   `sim_full_pls` (array: full-map simulation pool for Quick Mode drop/NPC balancing),
 *   `apis`, `sanma`
 * - `boss_events` (Boss / NPC spawn & defeat triggers):
 *   `bossdown`, `rdown`, `bdown`, `ldown`, `kdown`, `npc_*` flags
 * - `counters` (Match telemetry & progression counters):
 *   `sanmadead`, `areawarn`, match event counters
 * - `misc`: Any custom event keys not yet registered above
 */
class GameVarsBag
{
    /** @var array<string, string> */
    private const KEY_LIFECYCLE = [
        'nocoal' => 'world',
        'sim_full_pls' => 'world',
        'apis' => 'world',
        'sanma' => 'world',
        'bossdown' => 'boss_events',
        'rdown' => 'boss_events',
        'bdown' => 'boss_events',
        'ldown' => 'boss_events',
        'kdown' => 'boss_events',
        'sanmadead' => 'counters',
        'areawarn' => 'counters',
    ];

    /** @var array<string, mixed> */
    private array $vars = [];

    public function __construct(array &$gamevars = [])
    {
        $this->vars = &$gamevars;
    }

    public function bindRef(array &$gamevars): void
    {
        $this->vars = &$gamevars;
    }

    /**
     * @return array<string, mixed>
     */
    public function &rawRef(): array
    {
        return $this->vars;
    }

    public function has(string $key): bool
    {
        return array_key_exists($key, $this->vars);
    }

    /**
     * @param mixed $default
     * @return mixed
     */
    public function get(string $key, $default = null)
    {
        return array_key_exists($key, $this->vars) ? $this->vars[$key] : $default;
    }

    /**
     * @param mixed $value
     */
    public function set(string $key, $value): void
    {
        $this->vars[$key] = $value;
    }

    public function getFlag(string $key): bool
    {
        return !empty($this->vars[$key]);
    }

    public function setFlag(string $key, bool $enabled = true): void
    {
        if ($enabled) {
            $this->vars[$key] = 1;
        } else {
            unset($this->vars[$key]);
        }
    }

    public function incCounter(string $key, int $delta = 1): int
    {
        $cur = isset($this->vars[$key]) ? (int)$this->vars[$key] : 0;
        $next = $cur + $delta;
        $this->vars[$key] = $next;
        return $next;
    }

    /**
     * Return variables grouped by semantic lifecycle (`world`, `boss_events`, `counters`, `misc`).
     *
     * @return array<string, array<string, mixed>>
     */
    public function toGroupedArray(): array
    {
        $grouped = [
            'world' => [],
            'boss_events' => [],
            'counters' => [],
            'misc' => [],
        ];

        foreach ($this->vars as $k => $v) {
            $kStr = (string)$k;
            if (isset(self::KEY_LIFECYCLE[$kStr])) {
                $grouped[self::KEY_LIFECYCLE[$kStr]][$kStr] = $v;
            } elseif (strpos($kStr, 'npc_') === 0 || substr($kStr, -4) === 'down') {
                $grouped['boss_events'][$kStr] = $v;
            } else {
                $grouped['misc'][$kStr] = $v;
            }
        }

        return $grouped;
    }
}
