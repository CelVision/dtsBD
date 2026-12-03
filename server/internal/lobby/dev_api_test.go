package lobby_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/store"
)

func copyDataDirForTest(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
	if err != nil {
		t.Fatalf("copyDataDirForTest failed: %v", err)
	}
}

func TestDevStudioAPIRBACPersistenceAndRollback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	tmpData := filepath.Join(t.TempDir(), "data")
	copyDataDirForTest(t, filepath.Join("..", "..", "data"), tmpData)

	gd, err := config.LoadAll(tmpData)
	if err != nil {
		t.Fatalf("LoadAll(tmpData) failed: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "dev_api_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	srv.Auth = lobby.NewAuthService(repo, []byte("test-secret-key-for-dev-studio"))
	h := srv.Routes()

	// 1. Register admin (first user) and regular player (second user)
	recAdmin := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": "dev_admin",
		"password": "password123",
	})
	if recAdmin.Code != http.StatusCreated {
		t.Fatalf("register admin expected 201, got %d: %s", recAdmin.Code, recAdmin.Body.String())
	}
	var adminAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(recAdmin.Body.Bytes(), &adminAuth)

	recPlayer := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": "normal_player",
		"password": "password123",
	})
	if recPlayer.Code != http.StatusCreated {
		t.Fatalf("register player expected 201, got %d: %s", recPlayer.Code, recPlayer.Body.String())
	}
	var playerAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(recPlayer.Body.Bytes(), &playerAuth)

	// Non-admin must be rejected with 403
	if recForbidden := doJSONReq(t, h, http.MethodGet, "/api/dev/maps", playerAuth.Token, nil); recForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin on /api/dev/maps, got %d", recForbidden.Code)
	}

	// 2. Map listing, detail, custom spatial save & reload verification
	if recList := doJSONReq(t, h, http.MethodGet, "/api/dev/maps", adminAuth.Token, nil); recList.Code != http.StatusOK {
		t.Fatalf("GET /api/dev/maps expected 200, got %d: %s", recList.Code, recList.Body.String())
	}
	recMap0 := doJSONReq(t, h, http.MethodGet, "/api/dev/maps/0?branch=0", adminAuth.Token, nil)
	if recMap0.Code != http.StatusOK {
		t.Fatalf("GET /api/dev/maps/0 expected 200, got %d: %s", recMap0.Code, recMap0.Body.String())
	}
	var map0Detail struct {
		Biome            string            `json:"biome"`
		HasCustomSpatial bool              `json:"hasCustomSpatial"`
		EffectiveSpatial config.MapSpatial `json:"effectiveSpatial"`
	}
	_ = json.Unmarshal(recMap0.Body.Bytes(), &map0Detail)
	if map0Detail.Biome == "" || len(map0Detail.EffectiveSpatial.Obstacles) == 0 {
		t.Fatalf("expected biome and effectiveSpatial obstacles on map 0, got %+v", map0Detail)
	}

	customSpatial := map0Detail.EffectiveSpatial
	customSpatial.Obstacles = append(customSpatial.Obstacles, config.RectObstacle{
		ID:    "dev_test_wall",
		Kind:  "wall",
		Style: "urban",
		X:     8,
		Y:     8,
		W:     4,
		H:     1.2,
	})
	recPutSpatial := doJSONReq(t, h, http.MethodPut, "/api/dev/maps/0/spatial", adminAuth.Token, map[string]any{
		"branchIdx": 0,
		"spatial":   customSpatial,
	})
	if recPutSpatial.Code != http.StatusOK {
		t.Fatalf("PUT /api/dev/maps/0/spatial expected 200, got %d: %s", recPutSpatial.Code, recPutSpatial.Body.String())
	}
	// Reload from disk into fresh GameData to verify JSON persistence on temp dir
	reloadedGD, err := config.LoadAll(tmpData)
	if err != nil {
		t.Fatalf("LoadAll after spatial PUT failed: %v", err)
	}
	foundWall := false
	for _, o := range reloadedGD.MapsByID[0].Branches[0].Spatial.Obstacles {
		if o.ID == "dev_test_wall" {
			foundWall = true
		}
	}
	if !foundWall {
		t.Fatalf("expected dev_test_wall persisted in temp map_00.json")
	}

	// 3. Rebalance loot (dryRun & apply)
	recRebDry := doJSONReq(t, h, http.MethodPost, "/api/dev/maps/0/rebalance-loot", adminAuth.Token, map[string]any{
		"branchIdx":           0,
		"rareEffectMin":       150,
		"smallChestEffectMin": 55,
		"rareMaxCount":        2,
		"countScale":          1.0,
		"dryRun":              true,
	})
	if recRebDry.Code != http.StatusOK {
		t.Fatalf("rebalance-loot dryRun expected 200, got %d: %s", recRebDry.Code, recRebDry.Body.String())
	}
	recRebApply := doJSONReq(t, h, http.MethodPost, "/api/dev/maps/0/rebalance-loot", adminAuth.Token, map[string]any{
		"branchIdx":           0,
		"rareEffectMin":       150,
		"smallChestEffectMin": 55,
		"rareMaxCount":        2,
		"countScale":          1.0,
		"dryRun":              false,
	})
	if recRebApply.Code != http.StatusOK {
		t.Fatalf("rebalance-loot apply expected 200, got %d: %s", recRebApply.Code, recRebApply.Body.String())
	}

	// 4. NPC Create -> Update -> Delete CRUD
	recCreateNpc := doJSONReq(t, h, http.MethodPost, "/api/dev/npcs", adminAuth.Token, map[string]any{
		"typeId":        11,
		"name":          "测试巡逻兵",
		"gender":        "m",
		"avatar":        1,
		"club":          0,
		"stats":         map[string]any{"hp": 250, "maxHp": 250, "maxSp": 120, "att": 45, "def": 30, "level": 3, "skill": 25, "money": 100},
		"proficiencies": map[string]any{"wp": 20, "wk": 20, "wc": 10, "wg": 10, "wd": 10, "wf": 10},
		"aiProfile":     map[string]any{"tier": "minion", "pose": 0, "tactic": 0, "mode": 0},
		"equipment":     map[string]any{},
	})
	if recCreateNpc.Code != http.StatusCreated {
		t.Fatalf("POST /api/dev/npcs expected 201, got %d: %s", recCreateNpc.Code, recCreateNpc.Body.String())
	}
	var createdNpcResp struct {
		NPC config.NpcDef `json:"npc"`
	}
	_ = json.Unmarshal(recCreateNpc.Body.Bytes(), &createdNpcResp)
	if createdNpcResp.NPC.ID <= 0 {
		t.Fatalf("expected assigned positive NPC ID, got %+v", createdNpcResp)
	}
	npcPath := fmt.Sprintf("/api/dev/npcs/%d", createdNpcResp.NPC.ID)
	createdNpcResp.NPC.Name = "测试巡逻兵_修改"
	if recUpdNpc := doJSONReq(t, h, http.MethodPut, npcPath, adminAuth.Token, createdNpcResp.NPC); recUpdNpc.Code != http.StatusOK {
		t.Fatalf("PUT %s expected 200, got %d: %s", npcPath, recUpdNpc.Code, recUpdNpc.Body.String())
	}
	if recDelNpc := doJSONReq(t, h, http.MethodDelete, npcPath, adminAuth.Token, nil); recDelNpc.Code != http.StatusOK {
		t.Fatalf("DELETE %s expected 200, got %d: %s", npcPath, recDelNpc.Code, recDelNpc.Body.String())
	}

	// 5. Item Template Create -> Update -> Delete + Validation Guard
	recBadItem := doJSONReq(t, h, http.MethodPost, "/api/dev/items", adminAuth.Token, map[string]any{
		"name": "",
		"kind": "WP",
	})
	if recBadItem.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty item name, got %d", recBadItem.Code)
	}

	recCreateItem := doJSONReq(t, h, http.MethodPost, "/api/dev/items", adminAuth.Token, map[string]any{
		"templateId": "wp_dev_test_baton",
		"name":       "开发测试短棍",
		"kind":       "WP",
		"effect":     42,
		"stack":      -1,
		"behaviorId": "weapon_melee",
	})
	if recCreateItem.Code != http.StatusCreated {
		t.Fatalf("POST /api/dev/items expected 201, got %d: %s", recCreateItem.Code, recCreateItem.Body.String())
	}
	if recUpdItem := doJSONReq(t, h, http.MethodPut, "/api/dev/items/wp_dev_test_baton", adminAuth.Token, map[string]any{
		"templateId": "wp_dev_test_baton",
		"name":       "开发测试短棍II",
		"kind":       "WP",
		"effect":     55,
		"stack":      -1,
		"behaviorId": "weapon_melee",
	}); recUpdItem.Code != http.StatusOK {
		t.Fatalf("PUT /api/dev/items expected 200, got %d: %s", recUpdItem.Code, recUpdItem.Body.String())
	}
	if recDelItem := doJSONReq(t, h, http.MethodDelete, "/api/dev/items/wp_dev_test_baton", adminAuth.Token, nil); recDelItem.Code != http.StatusOK {
		t.Fatalf("DELETE /api/dev/items expected 200, got %d: %s", recDelItem.Code, recDelItem.Body.String())
	}
}
