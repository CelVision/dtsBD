package config_test

import (
	"path/filepath"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestLoadMigratedGameData(t *testing.T) {
	dataDir := filepath.Join("..", "..", "data")
	gd, err := config.LoadAll(dataDir)
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	if got := len(gd.Maps); got != 36 {
		t.Fatalf("expected 36 maps, got %d", got)
	}
	for _, m := range gd.Maps {
		for _, br := range m.Branches {
			if br.Spatial.Width != 90 || br.Spatial.Height != 90 {
				t.Fatalf("map %d branch %d spatial = %vx%v, want 90x90", m.ID, br.BranchID, br.Spatial.Width, br.Spatial.Height)
			}
			if strings.Contains(br.Description, "<span") || strings.Contains(br.Description, "<br") {
				t.Fatalf("map %d description still contains HTML tags: %q", m.ID, br.Description)
			}
		}
	}

	if got := len(gd.NPCs.NPCs); got != 126 {
		t.Fatalf("expected 126 NPCs, got %d", got)
	}
	for _, n := range gd.NPCs.NPCs {
		if n.Name == "" {
			t.Fatalf("npc %d has empty name", n.ID)
		}
		if strings.Contains(n.AIProfile.Description, "<span") || strings.Contains(n.AIProfile.Description, "<br") {
			t.Fatalf("npc %d (%s) description still contains HTML: %q", n.ID, n.Name, n.AIProfile.Description)
		}
	}

	if got := len(gd.Recipes.Recipes); got != 351 {
		t.Fatalf("expected 351 recipes, got %d", got)
	}
	if len(gd.Shops.Categories) == 0 || len(gd.Shops.Items) == 0 {
		t.Fatalf("expected non-empty shop categories and items")
	}
	for _, it := range gd.Shops.Items {
		if it.Kind == 0 {
			t.Fatalf("found legacy kind=0 header leaked into shops.Items: %q", it.Item.Name)
		}
	}

	// Verify infinite stack ("∞") normalized to -1 on special craft / maps.
	foundInf := false
	for _, s := range gd.SpecialCraft.Overlay {
		if s.Result.Stack == -1 {
			foundInf = true
			if s.Result.FlagsMask == 0 {
				t.Fatalf("expected non-zero FlagsMask for %q", s.Result.Name)
			}
			break
		}
	}
	if !foundInf {
		t.Fatalf("expected at least one overlay item with stack == -1 (converted from ∞)")
	}

	// Verify clubs_base6 exact numerical specs from agreed design.
	if gd.Clubs.MapSizeMeters != 90.0 || gd.Clubs.BaseMoveSpeedMps != 3.0 {
		t.Fatalf("unexpected world constants: mapSize=%v baseSpeed=%v", gd.Clubs.MapSizeMeters, gd.Clubs.BaseMoveSpeedMps)
	}
	if gd.ClubsByID[2].Mobility.DistanceM != 2.5 {
		t.Fatalf("WK dash distance = %v, want 2.5", gd.ClubsByID[2].Mobility.DistanceM)
	}
	wpMob := gd.ClubsByID[1].Mobility
	if wpMob.AccelSec != 0.3 || wpMob.SpeedMps != 4.4 || wpMob.DurationSec != 2.0 || wpMob.StaggerSec != 0.2 {
		t.Fatalf("WP charge spec mismatch: %+v", wpMob)
	}
	wfMob := gd.ClubsByID[9].Mobility
	if wfMob.SpeedMps != 3.7 || wfMob.DurationSec != 3.0 {
		t.Fatalf("WF phase float spec mismatch: %+v", wfMob)
	}
	wcMob := gd.ClubsByID[3].Mobility
	if wcMob.AccelSec != 0.5 || wcMob.SpeedMps != 4.2 || !wcMob.HoldToSustain || !wcMob.InterruptedByAction {
		t.Fatalf("WC sprint spec mismatch: %+v", wcMob)
	}
	wgMob := gd.ClubsByID[4].Mobility
	if wgMob.DurationSec != 0.5 || wgMob.DistanceM != 2.2 {
		t.Fatalf("WG roll spec mismatch: %+v", wgMob)
	}
	wdMob := gd.ClubsByID[5].Mobility
	if wdMob.SpeedMps != 0.8 || wdMob.DetectRadiusM != 2.5 {
		t.Fatalf("WD stealth spec mismatch: %+v", wdMob)
	}

	// Verify central item catalog strict integrity, unique TemplateIDs, and deep-clone isolation.
	if !gd.CatalogLoaded || len(gd.Templates) < 2400 {
		t.Fatalf("expected loaded central catalog with >=2400 templates, loaded=%v count=%d", gd.CatalogLoaded, len(gd.Templates))
	}
	if err := gd.ValidateCatalogStrict(); err != nil {
		t.Fatalf("ValidateCatalogStrict failed: %v", err)
	}
	// Verify Clone() isolates Flags slice mutations from catalog templates.
	for _, tmpl := range gd.Templates {
		if len(tmpl.Flags) > 0 {
			inst := tmpl.NewInstance()
			inst2 := inst.Clone()
			inst2.Flags[0] = "MUTATED"
			if inst.Flags[0] == "MUTATED" || tmpl.Flags[0] == "MUTATED" {
				t.Fatalf("Flags slice mutation leaked through Clone()/NewInstance() on %s", tmpl.TemplateID)
			}
			break
		}
	}
}
