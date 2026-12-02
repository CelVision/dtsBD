<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\State;

/**
 * Virtual structured view over flat 5-column item slots (`wep*`, `wep2*`, `arb*`, `arh*`, `ara*`, `arf*`, `art*`, `itm0..6`).
 *
 * Schema Index:
 * - Equip slots (`wep`, `wep2`, `arb`, `arh`, `ara`, `arf`, `art`): keys `{slot}`, `{slot}k`, `{slot}e`, `{slot}s`, `{slot}sk`
 * - Bag slots (`itm0`..`itm6` or integer `0`..`6`): keys `itm{n}`, `itmk{n}`, `itme{n}`, `itms{n}`, `itmsk{n}`
 * - Mutating fields writes zero-copy directly into the actor's flat `$pdata` columns.
 */
class ItemSlotView
{
    /** @var array<string, mixed> */
    private array $actorData;

    private string $slotId;
    private string $nameKey;
    private string $kindKey;
    private string $effKey;
    private string $staKey;
    private string $skKey;

    /**
     * @param array<string, mixed> $actorData
     * @param string|int           $slot Slot identifier ('wep', 'arb', 'itm0', or 0..6)
     */
    public function __construct(array &$actorData, $slot)
    {
        $this->actorData = &$actorData;
        if (is_int($slot) || ctype_digit((string)$slot)) {
            $idx = (int)$slot;
            $this->slotId = 'itm' . $idx;
            $this->nameKey = 'itm' . $idx;
            $this->kindKey = 'itmk' . $idx;
            $this->effKey = 'itme' . $idx;
            $this->staKey = 'itms' . $idx;
            $this->skKey = 'itmsk' . $idx;
        } elseif (strpos((string)$slot, 'itm') === 0 && strlen((string)$slot) > 3 && ctype_digit(substr((string)$slot, 3))) {
            $idx = substr((string)$slot, 3);
            $this->slotId = 'itm' . $idx;
            $this->nameKey = 'itm' . $idx;
            $this->kindKey = 'itmk' . $idx;
            $this->effKey = 'itme' . $idx;
            $this->staKey = 'itms' . $idx;
            $this->skKey = 'itmsk' . $idx;
        } else {
            $prefix = (string)$slot;
            $this->slotId = $prefix;
            $this->nameKey = $prefix;
            $this->kindKey = $prefix . 'k';
            $this->effKey = $prefix . 'e';
            $this->staKey = $prefix . 's';
            $this->skKey = $prefix . 'sk';
        }
    }

    public function getSlotId(): string
    {
        return $this->slotId;
    }

    public function getName(): string
    {
        return isset($this->actorData[$this->nameKey]) ? (string)$this->actorData[$this->nameKey] : '';
    }

    public function setName(string $name): void
    {
        $this->actorData[$this->nameKey] = $name;
    }

    public function getKind(): string
    {
        return isset($this->actorData[$this->kindKey]) ? (string)$this->actorData[$this->kindKey] : '';
    }

    public function setKind(string $kind): void
    {
        $this->actorData[$this->kindKey] = $kind;
    }

    public function getEff(): int
    {
        return isset($this->actorData[$this->effKey]) ? (int)$this->actorData[$this->effKey] : 0;
    }

    public function setEff(int $eff): void
    {
        $this->actorData[$this->effKey] = $eff;
    }

    /**
     * @return int|string
     */
    public function getSta()
    {
        return $this->actorData[$this->staKey] ?? 0;
    }

    /**
     * @param int|string $sta
     */
    public function setSta($sta): void
    {
        $this->actorData[$this->staKey] = $sta;
    }

    public function getSk(): string
    {
        return isset($this->actorData[$this->skKey]) ? (string)$this->actorData[$this->skKey] : '';
    }

    public function setSk(string $sk): void
    {
        $this->actorData[$this->skKey] = $sk;
    }

    public function isInfiniteSta(): bool
    {
        $sta = $this->getSta();
        return $sta === '∞' || $sta === 'INF';
    }

    public function isEmpty(): bool
    {
        $sta = $this->getSta();
        if ($this->isInfiniteSta()) {
            return $this->getName() === '';
        }
        return ((int)$sta <= 0) || $this->getName() === '';
    }

    /**
     * Consume `$amount` stack/durability; clears the slot automatically when depleted.
     */
    public function consume(int $amount = 1): bool
    {
        if ($this->isEmpty()) {
            return false;
        }
        if ($this->isInfiniteSta()) {
            return true;
        }
        $remaining = (int)$this->getSta() - $amount;
        if ($remaining <= 0) {
            $this->clear();
        } else {
            $this->actorData[$this->staKey] = $remaining;
        }
        return true;
    }

    public function clear(): void
    {
        $this->actorData[$this->nameKey] = '';
        $this->actorData[$this->kindKey] = '';
        $this->actorData[$this->effKey] = 0;
        $this->actorData[$this->staKey] = 0;
        $this->actorData[$this->skKey] = '';
    }

    /**
     * Populate slot from normalized ItemTuple or numeric 5-element array.
     *
     * @param array<int|string, mixed> $tuple
     */
    public function fill(array $tuple): void
    {
        $this->actorData[$this->nameKey] = (string)($tuple['itm'] ?? ($tuple[0] ?? ''));
        $this->actorData[$this->kindKey] = (string)($tuple['itmk'] ?? ($tuple[1] ?? ''));
        $this->actorData[$this->effKey] = (int)($tuple['itme'] ?? ($tuple[2] ?? 0));
        $this->actorData[$this->staKey] = $tuple['itms'] ?? ($tuple[3] ?? 0);
        $this->actorData[$this->skKey] = (string)($tuple['itmsk'] ?? ($tuple[4] ?? ''));
    }

    /**
     * @return array{itm: string, itmk: string, itme: int, itms: int|string, itmsk: string}
     */
    public function toArray(): array
    {
        return [
            'itm' => $this->getName(),
            'itmk' => $this->getKind(),
            'itme' => $this->getEff(),
            'itms' => $this->getSta(),
            'itmsk' => $this->getSk(),
        ];
    }
}
