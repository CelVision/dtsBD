<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\State;

/**
 * Wraps an actor (player `type === 0` or NPC `type > 0`) attribute map.
 *
 * Implements ArrayAccess (returning references on offsetGet), IteratorAggregate, and Countable
 * so legacy functions expecting `$pdata` / `$pa` / `$pd` arrays interoperate alongside typed accessors.
 */
class ActorState implements \ArrayAccess, \IteratorAggregate, \Countable
{
    /** @var array<string, mixed> */
    private array $data = [];

    private ?ClbParaBag $clbBag = null;
    private ?StatusSlotRegistry $statusRegistry = null;

    public function __construct(array &$data = [])
    {
        $this->data = &$data;
    }

    /**
     * Rebind internal data storage by reference to an external array (e.g. $pdata).
     */
    public function bindDataRef(array &$data): void
    {
        $this->data = &$data;
        if ($this->clbBag !== null && isset($this->data['clbpara']) && is_array($this->data['clbpara'])) {
            $this->clbBag->bindRef($this->data['clbpara']);
        } else {
            $this->clbBag = null;
        }
        $this->statusRegistry = null;
    }

    /**
     * Expose the underlying associative array by reference.
     *
     * @return array<string, mixed>
     */
    public function &rawRef(): array
    {
        return $this->data;
    }

    /**
     * Return a value copy of the actor's attribute map.
     *
     * @return array<string, mixed>
     */
    public function toArray(): array
    {
        return $this->data;
    }

    public function offsetExists($offset): bool
    {
        return array_key_exists($offset, $this->data);
    }

    #[\ReturnTypeWillChange]
    public function &offsetGet($offset)
    {
        return $this->data[$offset];
    }

    public function offsetSet($offset, $value): void
    {
        if ($offset === null) {
            $this->data[] = $value;
        } else {
            $this->data[$offset] = $value;
        }
    }

    public function offsetUnset($offset): void
    {
        unset($this->data[$offset]);
    }

    public function getIterator(): \Traversable
    {
        return new \ArrayIterator($this->data);
    }

    public function count(): int
    {
        return count($this->data);
    }

    public function getPid(): int
    {
        return (int)($this->data['pid'] ?? 0);
    }

    public function getName(): string
    {
        return (string)($this->data['name'] ?? '');
    }

    public function getType(): int
    {
        return (int)($this->data['type'] ?? 0);
    }

    public function isPlayer(): bool
    {
        return $this->getType() === 0;
    }

    public function isAlive(): bool
    {
        return $this->getHp() > 0;
    }

    public function getHp(): int
    {
        return (int)($this->data['hp'] ?? 0);
    }

    public function setHp(int $hp): void
    {
        $this->data['hp'] = $hp;
    }

    public function getMaxHp(): int
    {
        return (int)($this->data['mhp'] ?? 0);
    }

    public function setMaxHp(int $mhp): void
    {
        $this->data['mhp'] = $mhp;
    }

    public function getSp(): int
    {
        return (int)($this->data['sp'] ?? 0);
    }

    public function setSp(int $sp): void
    {
        $this->data['sp'] = $sp;
    }

    public function getMaxSp(): int
    {
        return (int)($this->data['msp'] ?? 0);
    }

    public function setMaxSp(int $msp): void
    {
        $this->data['msp'] = $msp;
    }

    public function getPlace(): int
    {
        return (int)($this->data['pls'] ?? 0);
    }

    public function setPlace(int $pls): void
    {
        $this->data['pls'] = $pls;
    }

    public function getClub(): int
    {
        return (int)($this->data['club'] ?? 0);
    }

    public function setClub(int $club): void
    {
        $this->data['club'] = $club;
    }

    public function getGroup(): int
    {
        return (int)($this->data['groupid'] ?? 0);
    }

    public function getPlaceGroup(): int
    {
        return (int)($this->data['pgroup'] ?? 0);
    }

    public function setPlaceGroup(int $pgroup): void
    {
        $this->data['pgroup'] = $pgroup;
    }

    public function getAction(): string
    {
        return (string)($this->data['action'] ?? '');
    }

    public function setAction(string $action): void
    {
        $this->data['action'] = $action;
    }

    public function getBid(): int
    {
        return (int)($this->data['bid'] ?? 0);
    }

    public function setBid(int $bid): void
    {
        $this->data['bid'] = $bid;
    }

    public function getState(): int
    {
        return (int)($this->data['state'] ?? 0);
    }

    public function setState(int $state): void
    {
        $this->data['state'] = $state;
    }

    public function getPose(): int
    {
        return (int)($this->data['pose'] ?? 0);
    }

    public function setPose(int $pose): void
    {
        $this->data['pose'] = $pose;
    }

    public function getTactic(): int
    {
        return (int)($this->data['tactic'] ?? 0);
    }

    public function setTactic(int $tactic): void
    {
        $this->data['tactic'] = $tactic;
    }

    /**
     * @return array<string, mixed>
     */
    public function getClbPara(): array
    {
        $raw = $this->data['clbpara'] ?? [];
        if (is_array($raw)) {
            return $raw;
        }
        if (function_exists('get_clbpara')) {
            $decoded = \get_clbpara($raw);
            $this->data['clbpara'] = $decoded;
            return $decoded;
        }
        if (is_string($raw) && $raw !== '') {
            $decoded = json_decode($raw, true);
            $this->data['clbpara'] = is_array($decoded) ? $decoded : [];
            return $this->data['clbpara'];
        }
        $this->data['clbpara'] = [];
        return [];
    }

    public function setClbPara(array $clbpara): void
    {
        $this->data['clbpara'] = $clbpara;
    }

    /**
     * Read equipment slot tuple (`wep`, `wep2`, `arb`, `arh`, `ara`, `arf`, `art`).
     *
     * @return array<string, mixed>
     */
    public function getEquip(string $slot): array
    {
        return [
            'itm' => $this->data[$slot] ?? '',
            'itmk' => $this->data[$slot . 'k'] ?? '',
            'itme' => (int)($this->data[$slot . 'e'] ?? 0),
            'itms' => $this->data[$slot . 's'] ?? 0,
            'itmsk' => $this->data[$slot . 'sk'] ?? '',
            'itmpara' => $this->data[$slot . 'para'] ?? '',
        ];
    }

    /**
     * Read inventory slot tuple (`0`..`6`).
     *
     * @return array<string, mixed>
     */
    public function getBagItem(int $slot): array
    {
        return [
            'itm' => $this->data['itm' . $slot] ?? '',
            'itmk' => $this->data['itmk' . $slot] ?? '',
            'itme' => (int)($this->data['itme' . $slot] ?? 0),
            'itms' => $this->data['itms' . $slot] ?? 0,
            'itmsk' => $this->data['itmsk' . $slot] ?? '',
            'itmpara' => $this->data['itmpara' . $slot] ?? '',
        ];
    }

    /**
     * Structured zero-copy facade over `$pdata['clbpara']` organized into 6 semantic domains.
     */
    public function clb(): ClbParaBag
    {
        if (!isset($this->data['clbpara']) || !is_array($this->data['clbpara'])) {
            $this->getClbPara();
        }
        if ($this->clbBag === null) {
            $this->clbBag = new ClbParaBag($this->data['clbpara']);
        } else {
            $this->clbBag->bindRef($this->data['clbpara']);
        }
        return $this->clbBag;
    }

    /**
     * Virtual zero-copy view over an equipment slot (`wep`, `wep2`, `arb`, `arh`, `ara`, `arf`, `art`).
     */
    public function equipSlot(string $slot): ItemSlotView
    {
        return new ItemSlotView($this->data, $slot);
    }

    /**
     * Virtual zero-copy view over inventory slot `0`..`6`.
     */
    public function bagSlot(int $slot): ItemSlotView
    {
        return new ItemSlotView($this->data, $slot);
    }

    /**
     * Semantic accessor facade for opaque `statusa`/`clbstatusa`/`nikstatusa`/`nikstatuse`/`flare` columns.
     */
    public function statusFlags(): StatusSlotRegistry
    {
        if ($this->statusRegistry === null) {
            $this->statusRegistry = new StatusSlotRegistry($this->data);
        }
        return $this->statusRegistry;
    }
}
