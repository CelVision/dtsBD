package config

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	mixReplacer        = strings.NewReplacer("锋利的", "", "电气", "", "毒性", "", "-改", "", "钉棍棒", "棍棒")
	petPlusSuffixRegex = regexp.MustCompile(`\[\+\d+\]`)
	starInNameRegex    = regexp.MustCompile(`★(\d+)`)
)

// ItemHasFlag reports whether it carries the given single-char flag token.
func ItemHasFlag(it ItemSpec, tok string) bool {
	for _, f := range it.Flags {
		if f == tok {
			return true
		}
	}
	return false
}

// ExtractStar parses the decimal digits embedded in an item's Kind code
// (PHP itemmix_get_star parity: WC05 -> 5, WK10 -> 10, WC -> 0).
func ExtractStar(kind string) int {
	star := 0
	for i := 0; i < len(kind); i++ {
		c := kind[i]
		if c >= '0' && c <= '9' {
			star = star*10 + int(c-'0')
		}
	}
	return star
}

// ProcessMixName strips prefix/suffix weapon modifiers before matching recipe ingredients
// (PHP itemmix_name_proc parity).
func ProcessMixName(name string) string {
	n := mixReplacer.Replace(strings.TrimSpace(name))
	if strings.Contains(n, "小黄的") {
		n = petPlusSuffixRegex.ReplaceAllString(n, "")
	}
	return strings.TrimSpace(n)
}

// IsValidOverlayMaterial implements PHP check_valid_overlay_material:
// an item qualifies as an XYZ material of rank star iff star > 0 and either it carries flag 'J' (超量素材)
// or its name contains ★<star> and does not contain "-仮".
func IsValidOverlayMaterial(it ItemSpec, star int) bool {
	if star <= 0 || it.Stack == 0 || strings.TrimSpace(it.Name) == "" {
		return false
	}
	if ItemHasFlag(it, "J") {
		return true
	}
	if strings.Contains(it.Name, "-仮") {
		return false
	}
	m := starInNameRegex.FindStringSubmatch(it.Name)
	if len(m) < 2 {
		return false
	}
	parsed, err := strconv.Atoi(m[1])
	return err == nil && parsed == star
}

// MixCandidate represents one valid crafting outcome produced by evaluating a set of bag items
// across normal recipes, YGO Synchro formulas, and YGO Overlay (XYZ) formulas.
type MixCandidate struct {
	Type      string   `json:"type"` // "normal" | "synchro" | "overlay"
	RecipeIdx int      `json:"recipeIdx"`
	Class     string   `json:"class,omitempty"`
	Stuff     []string `json:"stuff,omitempty"`
	Result    ItemSpec `json:"result"`
}

// EvaluateMix computes all matching crafting outcomes (normal, synchro, overlay) for the given bag items,
// preserving original PHPDTS multi-result semantics (PHP itemmix_get_result parity).
func EvaluateMix(gd *GameData, items []ItemSpec) []MixCandidate {
	if gd == nil || len(items) < 2 {
		return nil
	}
	rawNames := make([]string, len(items))
	procNames := make([]string, len(items))
	for i, it := range items {
		if strings.TrimSpace(it.Name) == "" || it.Stack == 0 {
			return nil
		}
		rawNames[i] = strings.TrimSpace(it.Name)
		procNames[i] = ProcessMixName(it.Name)
	}

	var out []MixCandidate

	// 1. Normal recipes (itemmix_recipe_check)
	haveSorted := append([]string(nil), procNames...)
	sort.Strings(haveSorted)
	for idx, rec := range gd.Recipes.Recipes {
		if len(rec.Stuff) != len(haveSorted) {
			continue
		}
		wantSorted := make([]string, len(rec.Stuff))
		for i, s := range rec.Stuff {
			wantSorted[i] = strings.TrimSpace(s)
		}
		sort.Strings(wantSorted)
		equal := true
		for i := range wantSorted {
			if wantSorted[i] != haveSorted[i] {
				equal = false
				break
			}
		}
		if equal {
			out = append(out, MixCandidate{
				Type:      "normal",
				RecipeIdx: idx,
				Class:     rec.Class,
				Stuff:     append([]string(nil), rec.Stuff...),
				Result:    rec.Result.Clone(),
			})
		}
	}

	// 2. YGO Synchro crafting (itemmix_sync_check):
	// All items must carry a star > 0, and exactly one item must carry flag 's' (调整 / Tuner).
	totalStar := 0
	tunerIdx := -1
	tunerCount := 0
	synValid := true
	for i, it := range items {
		st := ExtractStar(it.Kind)
		if st <= 0 {
			synValid = false
			break
		}
		totalStar += st
		if ItemHasFlag(it, "s") {
			tunerCount++
			tunerIdx = i
		}
	}
	if synValid && totalStar > 0 && tunerCount == 1 {
		for idx, rec := range gd.SpecialCraft.Synchro {
			if rec.Star != totalStar {
				continue
			}
			if !synchroRequirementsMet(items, procNames, tunerIdx, rec.ReqTuner, rec.ReqMaterials) {
				continue
			}
			out = append(out, MixCandidate{
				Type:      "synchro",
				RecipeIdx: idx,
				Class:     "ocg",
				Stuff:     append([]string(nil), rawNames...),
				Result:    rec.Result.Clone(),
			})
		}
	}

	// 3. YGO Overlay / XYZ crafting (itemmix_overlay_check):
	// All items must share the exact same star rank > 0 and satisfy IsValidOverlayMaterial.
	ovlStar := 0
	ovlValid := true
	for _, it := range items {
		st := ExtractStar(it.Kind)
		if st <= 0 || !IsValidOverlayMaterial(it, st) {
			ovlValid = false
			break
		}
		if ovlStar == 0 {
			ovlStar = st
		} else if ovlStar != st {
			ovlValid = false
			break
		}
	}
	if ovlValid && ovlStar > 0 {
		for idx, rec := range gd.SpecialCraft.Overlay {
			if rec.Star == ovlStar && rec.MaterialCount == len(items) {
				out = append(out, MixCandidate{
					Type:      "overlay",
					RecipeIdx: idx,
					Class:     "ocg",
					Stuff:     append([]string(nil), rawNames...),
					Result:    rec.Result.Clone(),
				})
			}
		}
	}

	return out
}

func synchroRequirementsMet(items []ItemSpec, procNames []string, tunerIdx int, reqTuner string, reqMaterials []string) bool {
	checkToken := func(tok string) bool {
		tok = strings.TrimSpace(tok)
		if tok == "" || tok == "-1" {
			return true
		}
		if tok == "st" {
			return tunerIdx >= 0 && ItemHasFlag(items[tunerIdx], "s")
		}
		if strings.HasPrefix(tok, "sm") {
			smNum, err := strconv.Atoi(strings.TrimPrefix(tok, "sm"))
			if err != nil {
				return false
			}
			if len(items) <= smNum {
				return false
			}
			for i, it := range items {
				if i == tunerIdx {
					continue
				}
				if !ItemHasFlag(it, "s") {
					return false
				}
			}
			return true
		}
		for _, nm := range procNames {
			if nm == tok {
				return true
			}
		}
		return false
	}

	if req := strings.TrimSpace(reqTuner); req != "" && req != "-1" {
		for _, part := range strings.Split(req, "+") {
			if !checkToken(part) {
				return false
			}
		}
	}
	for _, mat := range reqMaterials {
		if !checkToken(mat) {
			return false
		}
	}
	return true
}

// MixModeLabel returns the human-readable Chinese verb prefix for a mix type.
func MixModeLabel(mixType string) string {
	switch mixType {
	case "synchro":
		return "同调"
	case "overlay":
		return "超量"
	default:
		return fmt.Sprintf("通常")
	}
}
