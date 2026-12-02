package config

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// ItemParams holds structured behavioral metadata extracted from legacy ItemSpec.Meta
// and name-based special item rules so runtime logic can avoid string matching.
type ItemParams struct {
	WeatherID      *int   `json:"weatherId,omitempty"`
	ScanWide       bool   `json:"scanWide,omitempty"`
	LearnSkillID   string `json:"learnSkillId,omitempty"`
	SongKey        string `json:"songKey,omitempty"`
	IsFruit        bool   `json:"isFruit,omitempty"`
	PresetPoisonID string `json:"presetPoisonId,omitempty"`
	TrapLevel      string `json:"trapLevel,omitempty"`
	DynamicOnly    bool   `json:"dynamicOnly,omitempty"`
	StarterOnly    bool   `json:"starterOnly,omitempty"`
	NeedsTarget    bool   `json:"needsTarget,omitempty"`
	TargetKind     string `json:"targetKind,omitempty"`
	LegacyMeta     string `json:"legacyMeta,omitempty"`
}

// Clone returns an isolated deep copy of ItemParams.
func (p *ItemParams) Clone() *ItemParams {
	if p == nil {
		return nil
	}
	cp := *p
	if p.WeatherID != nil {
		w := *p.WeatherID
		cp.WeatherID = &w
	}
	return &cp
}

// ItemTemplate represents the single source of truth prototype for an item in server/data/items/*.json.
type ItemTemplate struct {
	TemplateID  string      `json:"templateId"`
	Name        string      `json:"name"`
	Kind        string      `json:"kind"`
	Effect      int         `json:"effect"`
	Stack       int         `json:"stack"`
	Flags       []string    `json:"flags,omitempty"`
	Meta        string      `json:"meta,omitempty"`
	BehaviorID  string      `json:"behaviorId"`
	Params      *ItemParams `json:"params,omitempty"`
	Tags        []string    `json:"tags,omitempty"`
	Deprecated  bool        `json:"deprecated,omitempty"`
	WeaponClass string       `json:"weaponClass,omitempty"`
	Barrage     *BarrageSpec `json:"barrage,omitempty"`
	FlagsMask   uint64      `json:"-"`
}

// ItemsCatalogFile represents one domain JSON file under server/data/items/.
type ItemsCatalogFile struct {
	Version  string         `json:"version"`
	Category string         `json:"category"`
	Items    []ItemTemplate `json:"items"`
}

// ItemUsageRef records where a TemplateID is referenced across loaded game data (for Phase 5 Admin diagnostics).
type ItemUsageRef struct {
	Source string `json:"source"`
	Detail string `json:"detail,omitempty"`
}

// CatalogHealthReport summarizes integrity, deprecation, and ingredient resolution status across GameData.
type CatalogHealthReport struct {
	TemplateCount         int            `json:"templateCount"`
	CategoryCounts        map[string]int `json:"categoryCounts"`
	DeprecatedTemplates   []string       `json:"deprecatedTemplates,omitempty"`
	DeprecatedStillUsed   []string       `json:"deprecatedStillUsed,omitempty"`
	UnusedTemplates       []string       `json:"unusedTemplates,omitempty"`
	UnresolvedIngredients []string       `json:"unresolvedIngredients,omitempty"`
	UnresolvedRefs        []string       `json:"unresolvedRefs,omitempty"`
}

// Compile validates and precomputes derived bitmasks and fallback BehaviorID for an ItemTemplate.
func (t *ItemTemplate) Compile() error {
	if strings.TrimSpace(t.TemplateID) == "" {
		return fmt.Errorf("item template %q (%s) missing templateId", t.Name, t.Kind)
	}
	spec := ItemSpec{
		TemplateID: t.TemplateID,
		ItemID:     t.TemplateID,
		Name:       t.Name,
		Kind:       t.Kind,
		Effect:     t.Effect,
		Stack:      t.Stack,
		Flags:      t.Flags,
		Meta:       t.Meta,
	}
	meta := ResolveItemBehavior(&spec)
	if t.BehaviorID == "" {
		t.BehaviorID = meta.BehaviorID
	}
	t.Params = MergeDerivedItemParams(t.Params, DeriveItemParams(t.Name, t.Kind, t.Meta, t.Flags, meta))
	if len(t.Flags) == 0 {
		t.FlagsMask = 0
		return nil
	}
	mask, err := CompileFlags(t.Flags)
	t.FlagsMask = mask
	return err
}

// NewInstance creates an isolated runtime ItemSpec copy safe from shared Flags slice mutation.
func (t *ItemTemplate) NewInstance() ItemSpec {
	var flags []string
	if len(t.Flags) > 0 {
		flags = append([]string(nil), t.Flags...)
	}
	return ItemSpec{
		TemplateID: t.TemplateID,
		OriginName: t.Name,
		ItemID:     t.TemplateID,
		Name:       t.Name,
		Kind:       t.Kind,
		Effect:     t.Effect,
		Stack:      t.Stack,
		Flags:      flags,
		Meta:       t.Meta,
		FlagsMask:  t.FlagsMask,
		BehaviorID: t.BehaviorID,
		Params:      t.Params.Clone(),
		WeaponClass: t.WeaponClass,
		Barrage:     t.Barrage.Clone(),
	}
}

// CatalogDomainForKind maps an item's Kind code to its catalog file domain and ID prefix.
func CatalogDomainForKind(kind string) (category, prefix string) {
	k := strings.TrimSpace(kind)
	switch {
	case strings.HasPrefix(k, "W"):
		return "weapons", "wep"
	case strings.HasPrefix(k, "D"):
		return "armor", "arm"
	case strings.HasPrefix(k, "A") || strings.HasPrefix(k, "ss"):
		return "accessories", "acc"
	case strings.HasPrefix(k, "HH") || strings.HasPrefix(k, "HS") || strings.HasPrefix(k, "HB") ||
		strings.HasPrefix(k, "HR") || strings.HasPrefix(k, "HM") || strings.HasPrefix(k, "HT") ||
		strings.HasPrefix(k, "PH") || strings.HasPrefix(k, "PS") || strings.HasPrefix(k, "PB") ||
		strings.HasPrefix(k, "PR") || k == "P" || strings.HasPrefix(k, "C") || strings.HasPrefix(k, "M"):
		return "consumables", "con"
	case strings.HasPrefix(k, "G"):
		return "ammo_traps", "amm"
	case strings.HasPrefix(k, "T"):
		return "ammo_traps", "trp"
	default:
		return "special_materials", "itm"
	}
}

// CanonicalSpecKey produces a deterministic collision-free identity key for (name, kind, effect, sortedFlags, meta).
// Stack differences are intentionally excluded so supply-stack overrides can share a single prototype.
func CanonicalSpecKey(name, kind string, effect int, flags []string, meta string) string {
	sorted := SortedFlagsCopy(flags)
	return fmt.Sprintf("%s\x00%s\x00%d\x00%s\x00%s",
		strings.TrimSpace(name),
		strings.TrimSpace(kind),
		effect,
		strings.Join(sorted, ","),
		strings.TrimSpace(meta),
	)
}

// SortedFlagsCopy returns a new sorted copy of flag tokens (without mutating the input slice).
func SortedFlagsCopy(flags []string) []string {
	if len(flags) == 0 {
		return nil
	}
	cp := make([]string, 0, len(flags))
	for _, f := range flags {
		if f != "" {
			cp = append(cp, f)
		}
	}
	sort.Strings(cp)
	return cp
}

// GenerateTemplateID computes a deterministic, URL-safe, human-friendly TemplateID.
func GenerateTemplateID(name, kind string, effect int, flags []string, meta string) string {
	_, prefix := CatalogDomainForKind(kind)
	kindSlug := sanitizeKindSlug(kind)
	asciiSlug := extractASCIISlug(name, 18)
	key := CanonicalSpecKey(name, kind, effect, flags, meta)
	sum := sha256.Sum256([]byte(key))
	shortHex := hex.EncodeToString(sum[:4])
	if asciiSlug != "" {
		return fmt.Sprintf("%s_%s_%s_%s", prefix, kindSlug, asciiSlug, shortHex)
	}
	return fmt.Sprintf("%s_%s_%s", prefix, kindSlug, shortHex)
}

func sanitizeKindSlug(kind string) string {
	k := strings.TrimSpace(kind)
	if strings.HasPrefix(k, "🎆") {
		k = "fw" + strings.TrimPrefix(k, "🎆")
	}
	var b strings.Builder
	for i := 0; i < len(k); i++ {
		c := k[i]
		if c >= 'A' && c <= 'Z' {
			b.WriteByte(c + ('a' - 'A'))
		} else if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteByte(c)
		}
	}
	if b.Len() == 0 {
		return "misc"
	}
	return b.String()
}

func extractASCIISlug(name string, maxLen int) string {
	var b strings.Builder
	lastUnderscore := true
	for _, r := range name {
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r + ('a' - 'A'))
			lastUnderscore = false
		} else if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastUnderscore = false
		} else if !lastUnderscore && b.Len() > 0 {
			b.WriteByte('_')
			lastUnderscore = true
		}
		if b.Len() >= maxLen {
			break
		}
	}
	s := strings.Trim(b.String(), "_")
	return s
}

func MergeDerivedItemParams(existing, derived *ItemParams) *ItemParams {
	if existing == nil && derived == nil {
		return nil
	}
	if existing == nil {
		return derived
	}
	if derived == nil {
		return existing
	}
	out := existing.Clone()
	if out.WeatherID == nil && derived.WeatherID != nil {
		w := *derived.WeatherID
		out.WeatherID = &w
	}
	if !out.ScanWide {
		out.ScanWide = derived.ScanWide
	}
	if out.LearnSkillID == "" {
		out.LearnSkillID = derived.LearnSkillID
	}
	if out.SongKey == "" {
		out.SongKey = derived.SongKey
	}
	if !out.IsFruit {
		out.IsFruit = derived.IsFruit
	}
	if out.PresetPoisonID == "" {
		out.PresetPoisonID = derived.PresetPoisonID
	}
	if out.TrapLevel == "" {
		out.TrapLevel = derived.TrapLevel
	}
	if !out.NeedsTarget {
		out.NeedsTarget = derived.NeedsTarget
		if out.TargetKind == "" {
			out.TargetKind = derived.TargetKind
		}
	}
	if out.LegacyMeta == "" {
		out.LegacyMeta = derived.LegacyMeta
	}
	return out
}
