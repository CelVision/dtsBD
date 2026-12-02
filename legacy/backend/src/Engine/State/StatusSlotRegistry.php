<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\State;

/**
 * Semantic registry and accessor facade for opaque numeric status columns on `players`.
 *
 * Schema Classification Index:
 * - Active Semantic Mapped Columns (5):
 *   - `statusa`    -> `revcombat` / rage / charge state (8 legacy refs)
 *   - `clbstatusa` -> Club passive bitmask / counter state (3 legacy refs)
 *   - `nikstatusa` -> Title/nick primary progression state (7 legacy refs)
 *   - `nikstatuse` -> Title/nick auxiliary trigger state (4 legacy refs)
 *   - `flare`      -> Flare / overheat resource stack (4 legacy refs)
 * - Duplicated Element Columns (6, mirrored to `clbpara['elements']`):
 *   - `element0`..`element5` -> Element slot caches synced in `init`/`elementmix`
 * - @deprecated Zero-Reference Dead Columns (22, scheduled for removal in M4.5.5 v4 schema):
 *   `dcloak`, `auraa`, `aurab`, `aurac`, `aurad`, `aurae`, `souls`,
 *   `debuffa`, `debuffb`, `debuffc`, `vcode`,
 *   `statusb`, `statusc`, `statusd`, `statuse`,
 *   `clbstatusb`, `clbstatusc`, `clbstatusd`, `clbstatuse`,
 *   `nikstatusb`, `nikstatusc`, `nikstatusd`
 */
class StatusSlotRegistry
{
    /** @var array<string, string> Active opaque columns -> readable semantic names */
    public const ACTIVE_SLOTS = [
        'statusa' => 'combat_status_a',
        'clbstatusa' => 'club_status_a',
        'nikstatusa' => 'nick_status_a',
        'nikstatuse' => 'nick_status_e',
        'flare' => 'flare_stack',
    ];

    /** @var array<int, string> Element columns duplicated with `clbpara['elements']` */
    public const ELEMENT_COLUMNS = ['element0', 'element1', 'element2', 'element3', 'element4', 'element5'];

    /** @deprecated Zero-reference columns from legacy v3 schema removed in v4 */
    public const DEPRECATED_ZERO_REF_COLUMNS = [
        'dcloak',
        'auraa', 'aurab', 'aurac', 'aurad', 'aurae',
        'souls',
        'debuffa', 'debuffb', 'debuffc',
        'vcode',
        'statusb', 'statusc', 'statusd', 'statuse',
        'clbstatusb', 'clbstatusc', 'clbstatusd', 'clbstatuse',
        'nikstatusb', 'nikstatusc', 'nikstatusd',
    ];

    /** @var array<string, mixed> */
    private array $actorData;

    public function __construct(array &$actorData)
    {
        $this->actorData = &$actorData;
    }

    public function getCombatStatusA(): int
    {
        return isset($this->actorData['statusa']) ? (int)$this->actorData['statusa'] : 0;
    }

    public function setCombatStatusA(int $val): void
    {
        $this->actorData['statusa'] = $val;
    }

    public function getClubStatusA(): int
    {
        return isset($this->actorData['clbstatusa']) ? (int)$this->actorData['clbstatusa'] : 0;
    }

    public function setClubStatusA(int $val): void
    {
        $this->actorData['clbstatusa'] = $val;
    }

    public function getNickStatusA(): int
    {
        return isset($this->actorData['nikstatusa']) ? (int)$this->actorData['nikstatusa'] : 0;
    }

    public function setNickStatusA(int $val): void
    {
        $this->actorData['nikstatusa'] = $val;
    }

    public function getNickStatusE(): int
    {
        return isset($this->actorData['nikstatuse']) ? (int)$this->actorData['nikstatuse'] : 0;
    }

    public function setNickStatusE(int $val): void
    {
        $this->actorData['nikstatuse'] = $val;
    }

    public function getFlareStack(): int
    {
        return isset($this->actorData['flare']) ? (int)$this->actorData['flare'] : 0;
    }

    public function setFlareStack(int $val): void
    {
        $this->actorData['flare'] = $val;
    }

    /**
     * Read all active semantic status values into a readable associative map.
     *
     * @return array<string, int>
     */
    public function toSemanticMap(): array
    {
        return [
            'combat_status_a' => $this->getCombatStatusA(),
            'club_status_a' => $this->getClubStatusA(),
            'nick_status_a' => $this->getNickStatusA(),
            'nick_status_e' => $this->getNickStatusE(),
            'flare_stack' => $this->getFlareStack(),
        ];
    }
}
