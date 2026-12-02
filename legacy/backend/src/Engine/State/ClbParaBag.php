<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\State;

/**
 * Semantic facade over player `$pdata['clbpara']` JSON column, organizing 52+ legacy keys into 6 domains.
 *
 * Operates as a zero-copy reference view: mutating sub-domain values writes directly back to `$pdata['clbpara']`,
 * maintaining 100% backwards compatibility with existing procedural scripts and MySQL serialization.
 *
 * Domain Schema Index:
 * - `skills`: `skill` (string[] active/unlocked skill codes), `skillpara` (array per-skill params),
 *   `starttimes` (array<string,int> activation timestamps), `lasttimes` (array<string,int> duration sec),
 *   `lastturns` (array<string,int> duration turns), `achvars` (array counters e.g. `gacha_sr`, `gacha_ssr`),
 *   `noskill` (mixed skill lockout flags)
 * - `dialogue`: `dialogue` (string active dialog ID), `noskip_dialogue` (string forced dialog ID),
 *   `dialogue_log` (array history), `randver` (mixed event RNG salt)
 * - `gacha`: `opened_pack` (string opened pack name), `opened_box` (mixed opened box state),
 *   `fireseedAshUsage` (int total ash counter), `elements` (array elemental charges / recipe progress)
 * - `buffs`: `meds` / `chgclub` / `event_dice` / `temp_buffs` (mixed transient turn/event modifiers)
 * - `club37`: `c37_*` keys (`c37_slots`, `c37_reroll`, `c37_mods`, etc.)
 * - `misc`: `pure_flag`, `sponsor`, `console`, and uncategorized legacy extension flags
 */
class ClbParaBag
{
    /** @var array<string, array<int, string>> */
    private const DOMAIN_KEYS = [
        'skills' => ['skill', 'skillpara', 'starttimes', 'lasttimes', 'lastturns', 'achvars', 'noskill'],
        'dialogue' => ['dialogue', 'noskip_dialogue', 'dialogue_log', 'randver'],
        'gacha' => ['opened_pack', 'opened_box', 'fireseedAshUsage', 'elements'],
        'buffs' => ['meds', 'chgclub', 'event_dice', 'temp_buffs', 'buffs'],
        'club37' => ['c37_slots', 'c37_reroll', 'c37_mods', 'c37_history'],
    ];

    /** @var array<string, mixed> */
    private array $data = [];

    public function __construct(array &$clbpara = [])
    {
        $this->data = &$clbpara;
    }

    public function bindRef(array &$clbpara): void
    {
        $this->data = &$clbpara;
    }

    /**
     * Expose raw associative `$clbpara` array by reference for legacy compatibility.
     *
     * @return array<string, mixed>
     */
    public function &rawRef(): array
    {
        return $this->data;
    }

    public function has(string $key): bool
    {
        return array_key_exists($key, $this->data);
    }

    /**
     * @param mixed $default
     * @return mixed
     */
    public function get(string $key, $default = null)
    {
        return array_key_exists($key, $this->data) ? $this->data[$key] : $default;
    }

    /**
     * @param mixed $value
     */
    public function set(string $key, $value): void
    {
        $this->data[$key] = $value;
    }

    public function remove(string $key): void
    {
        unset($this->data[$key]);
    }

    public function inc(string $key, int $delta = 1): int
    {
        $cur = isset($this->data[$key]) ? (int)$this->data[$key] : 0;
        $next = $cur + $delta;
        $this->data[$key] = $next;
        return $next;
    }

    // ---- Skills domain helpers ----

    /**
     * @return array<int, string>
     */
    public function getSkills(): array
    {
        return isset($this->data['skill']) && is_array($this->data['skill']) ? $this->data['skill'] : [];
    }

    public function hasSkill(string $skillId): bool
    {
        return !empty($this->data['skill']) && is_array($this->data['skill']) && in_array($skillId, $this->data['skill'], true);
    }

    public function addSkill(string $skillId): void
    {
        if (!isset($this->data['skill']) || !is_array($this->data['skill'])) {
            $this->data['skill'] = [];
        }
        if (!in_array($skillId, $this->data['skill'], true)) {
            $this->data['skill'][] = $skillId;
        }
    }

    public function removeSkill(string $skillId): void
    {
        if (!empty($this->data['skill']) && is_array($this->data['skill'])) {
            $this->data['skill'] = array_values(array_diff($this->data['skill'], [$skillId]));
        }
        unset(
            $this->data['skillpara'][$skillId],
            $this->data['starttimes'][$skillId],
            $this->data['lasttimes'][$skillId],
            $this->data['lastturns'][$skillId]
        );
    }

    /**
     * @param mixed $default
     * @return mixed
     */
    public function getSkillPara(string $skillId, $default = null)
    {
        if (isset($this->data['skillpara']) && is_array($this->data['skillpara']) && array_key_exists($skillId, $this->data['skillpara'])) {
            return $this->data['skillpara'][$skillId];
        }
        return $default;
    }

    /**
     * @param mixed $value
     */
    public function setSkillPara(string $skillId, $value): void
    {
        if (!isset($this->data['skillpara']) || !is_array($this->data['skillpara'])) {
            $this->data['skillpara'] = [];
        }
        $this->data['skillpara'][$skillId] = $value;
    }

    public function getAchVar(string $key, int $default = 0): int
    {
        if (isset($this->data['achvars']) && is_array($this->data['achvars']) && isset($this->data['achvars'][$key])) {
            return (int)$this->data['achvars'][$key];
        }
        return $default;
    }

    public function incAchVar(string $key, int $delta = 1): int
    {
        if (!isset($this->data['achvars']) || !is_array($this->data['achvars'])) {
            $this->data['achvars'] = [];
        }
        $next = (isset($this->data['achvars'][$key]) ? (int)$this->data['achvars'][$key] : 0) + $delta;
        $this->data['achvars'][$key] = $next;
        return $next;
    }

    // ---- Dialogue domain helpers ----

    public function getDialogueId(): string
    {
        return isset($this->data['dialogue']) ? (string)$this->data['dialogue'] : '';
    }

    public function getNoSkipDialogue(): string
    {
        return isset($this->data['noskip_dialogue']) ? (string)$this->data['noskip_dialogue'] : '';
    }

    public function setDialogue(string $dialogueId, bool $noSkip = false): void
    {
        $this->data['dialogue'] = $dialogueId;
        if ($noSkip) {
            $this->data['noskip_dialogue'] = $dialogueId;
        }
    }

    public function clearDialogue(): void
    {
        unset($this->data['dialogue'], $this->data['noskip_dialogue']);
    }

    // ---- Gacha domain helpers ----

    public function getOpenedPack(): string
    {
        return isset($this->data['opened_pack']) ? (string)$this->data['opened_pack'] : '';
    }

    public function setOpenedPack(string $packName): void
    {
        $this->data['opened_pack'] = $packName;
    }

    public function addFireseedAshUsage(int $amount): int
    {
        return $this->inc('fireseedAshUsage', $amount);
    }

    /**
     * Classify flat `$clbpara` keys into structured sub-domain groups for inspection/API output.
     *
     * @return array<string, array<string, mixed>>
     */
    public function toGroupedArray(): array
    {
        $grouped = [
            'skills' => [],
            'dialogue' => [],
            'gacha' => [],
            'buffs' => [],
            'club37' => [],
            'misc' => [],
        ];

        $assigned = [];
        foreach (self::DOMAIN_KEYS as $domain => $keys) {
            foreach ($keys as $k) {
                $assigned[$k] = $domain;
            }
        }

        foreach ($this->data as $key => $val) {
            $kStr = (string)$key;
            if (isset($assigned[$kStr])) {
                $grouped[$assigned[$kStr]][$kStr] = $val;
            } elseif (strpos($kStr, 'c37_') === 0) {
                $grouped['club37'][$kStr] = $val;
            } else {
                $grouped['misc'][$kStr] = $val;
            }
        }

        return $grouped;
    }
}
