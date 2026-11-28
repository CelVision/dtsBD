package config

import (
	"fmt"
	"strings"
	"unicode"
)

// FlagBitTable assigns a deterministic bit index (0..63) to each known ASCII
// item-flag rune from legacy itmsk strings.
var FlagBitTable = func() map[byte]uint64 {
	// Order covers lowercase (a-z: 26), uppercase (A-Z: 26), and symbols (+*-^: 4) = 56 bits (< 64).
	const runes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ+*-^"
	m := make(map[byte]uint64, len(runes))
	for i := 0; i < len(runes); i++ {
		m[runes[i]] = uint64(1) << uint(i)
	}
	return m
}()

// Semantic bitmask helpers for commonly checked item properties.
const (
	FlagRapidity      = uint64(1) << 17 // 'r': 连击/多段
	FlagExplosive     = uint64(1) << 3  // 'd': 爆炸物属性
	FlagCritical      = uint64(1) << 2  // 'c': 暴击
	FlagTransformable = uint64(1) << 9  // 'j': 可通过 wepchange 变换形态
	FlagImmune        = uint64(1) << 51 // 'Z': 免疫/特殊
)

// FlagBit returns the uint64 bit corresponding to a single-ASCII-byte flag token.
func FlagBit(token string) (uint64, bool) {
	if len(token) != 1 {
		return 0, false
	}
	bit, ok := FlagBitTable[token[0]]
	return bit, ok
}

// CompileFlags converts string flag tokens into a packed uint64 bitmask.
// Unknown tokens are ignored silently so future/experimental tags in meta never break loading.
func CompileFlags(tokens []string) (uint64, error) {
	var mask uint64
	for _, tok := range tokens {
		if tok == "" {
			continue
		}
		if len(tok) != 1 {
			return mask, fmt.Errorf("invalid multi-char flag token %q", tok)
		}
		bit, ok := FlagBitTable[tok[0]]
		if !ok {
			return mask, fmt.Errorf("unmapped flag token %q", tok)
		}
		mask |= bit
	}
	return mask, nil
}

// ParseLegacyItmsk splits a raw PHPDTS `itmsk` string into normalized single-rune flags
// plus an optional opaque `meta` string for special markers (pure digits, `tl_*`, or emoji like `🍎`).
func ParseLegacyItmsk(raw string) (flags []string, meta string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, ""
	}
	if strings.HasPrefix(s, "tl_") || isAllASCIIDigits(s) || hasNonASCII(s) {
		return nil, s
	}
	seen := make(map[byte]bool, len(s))
	flags = make([]string, 0, len(s))
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if _, ok := FlagBitTable[ch]; !ok {
			// Fall back to meta if any unexpected ASCII character appears.
			return nil, s
		}
		if !seen[ch] {
			seen[ch] = true
			flags = append(flags, string(ch))
		}
	}
	return flags, ""
}

func isAllASCIIDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

func hasNonASCII(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return true
		}
	}
	return false
}
