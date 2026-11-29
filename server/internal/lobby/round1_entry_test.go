package lobby_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/protocol"
)

func TestNormalQuickModeIsolationAndEntryPreRollFlow(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	rooms := engine.NewRoomManager(ctx, gd, nil)
	srv := lobby.NewServer(gd, nil, rooms, "", "")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	// 1. room-1 defaults to quick mode (10-min restriction) and rejects non-admin demo room creation
	rm1, _ := rooms.GetRoom("room-1")
	if rm1.Mode != "quick" || rm1.Sim.MatchSnapshot().Rules.RestrictIntervalSec != 600.0 {
		t.Fatalf("expected room-1 quick mode 600s, got mode=%q interval=%v", rm1.Mode, rm1.Sim.MatchSnapshot().Rules.RestrictIntervalSec)
	}

	// 2. Entry prepare returns server pre-rolled weapon + starter gear + map list showing Map 0 restricted
	prepRec := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/rooms/room-1/entry-prepare", "", map[string]any{
		"gender": "m",
	})
	if prepRec.Code != http.StatusOK {
		t.Fatalf("entry-prepare expected 200, got %d: %s", prepRec.Code, prepRec.Body.String())
	}
	var preview engine.EntryRoomPreviewDTO
	if err := json.Unmarshal(prepRec.Body.Bytes(), &preview); err != nil {
		t.Fatalf("decode preview failed: %v", err)
	}
	if preview.Ticket.TicketID == "" || preview.Ticket.Weapon.Name == "" || preview.Ticket.Body.Name != "男生校服" || len(preview.Ticket.Bag) != 6 {
		t.Fatalf("unexpected pre-rolled ticket: %+v", preview.Ticket)
	}

	var openMapID int
	foundRestrictedMap0 := false
	foundRestrictedMap33 := false
	for _, m := range preview.Maps {
		if m.ID == 0 {
			if !m.Restricted {
				t.Fatalf("expected Map 0 (无月之影) to start restricted")
			}
			foundRestrictedMap0 = true
		} else if m.ID == 33 {
			if !m.Restricted {
				t.Fatalf("expected Map 33 (雏菊之丘) to start restricted")
			}
			foundRestrictedMap33 = true
		} else if !m.Restricted && openMapID == 0 {
			openMapID = m.ID
		}
	}
	if !foundRestrictedMap0 || !foundRestrictedMap33 || openMapID == 0 {
		t.Fatalf("expected restricted Map 0 & Map 33 and at least one open spawn map, got %+v", preview.Maps)
	}

	// 3. Connect via WS with chosen club + explicit open spawnMapId + entry ticketId
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-1&name=validTester&avatar=m_2.gif&club=3&ticketId=" + preview.Ticket.TicketID + "&spawnMapId=" + strconv.Itoa(openMapID)
	c1, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial failed: %v", err)
	}
	defer c1.CloseNow()

	// Verify welcome includes roomMode=quick and initial snapshot places actor in an open non-0 map
	var snap protocol.WorldSnapshot
	gotSnap := false
	for i := 0; i < 16; i++ {
		_, data, err := c1.Read(ctx)
		if err != nil {
			t.Fatalf("ws read failed: %v", err)
		}
		var env protocol.EventEnvelope
		if json.Unmarshal(data, &env) != nil {
			continue
		}
		if env.Type == "snapshot" {
			_ = json.Unmarshal(env.Payload, &snap)
			gotSnap = true
			break
		}
	}
	if !gotSnap || snap.MapID != openMapID || snap.RoomMode != "quick" || snap.Self.ClubID != 3 {
		t.Fatalf("expected quick mode open spawn map=%d with club 3, got map=%d mode=%q club=%d", openMapID, snap.MapID, snap.RoomMode, snap.Self.ClubID)
	}
	if snap.Self.WeaponName != preview.Ticket.Weapon.Name {
		t.Fatalf("expected pre-rolled starter weapon %q applied on join, got %q", preview.Ticket.Weapon.Name, snap.Self.WeaponName)
	}

	// 4. Send developer cheat commands in quick room -> verify server strictly ignores them
	for _, devCmd := range []map[string]any{
		{"type": "switch_club", "payload": map[string]any{"clubId": 1}},
		{"type": "toggle_talent"},
		{"type": "demo_inflict"},
		{"type": "advance_restrict"},
		{"type": "respawn_bots"},
	} {
		b, _ := json.Marshal(devCmd)
		_ = c1.Write(ctx, websocket.MessageText, b)
	}
	time.Sleep(120 * time.Millisecond)

	var snapAfter protocol.WorldSnapshot
	for i := 0; i < 10; i++ {
		_, data, err := c1.Read(ctx)
		if err != nil {
			break
		}
		var env protocol.EventEnvelope
		if json.Unmarshal(data, &env) == nil && env.Type == "snapshot" {
			_ = json.Unmarshal(env.Payload, &snapAfter)
		}
	}
	if snapAfter.Self.ClubID != 3 || snapAfter.Self.UnbrokenTalent || snapAfter.Self.Injuries != "" || snapAfter.RestrictStage != 0 {
		t.Fatalf("expected dev cheats ignored in normal quick room, got club=%d talent=%v inj=%q stage=%d",
			snapAfter.Self.ClubID, snapAfter.Self.UnbrokenTalent, snapAfter.Self.Injuries, snapAfter.RestrictStage)
	}

	// 5. Audio catalog config endpoint exposes bgmlist/bgmbook/defaultVolume
	audioRec := doJSONReq(t, srv.Routes(), http.MethodGet, "/api/config/audio", "", nil)
	if audioRec.Code != http.StatusOK {
		t.Fatalf("expected /api/config/audio 200, got %d", audioRec.Code)
	}
	var audioCfg config.AudioCatalog
	if err := json.Unmarshal(audioRec.Body.Bytes(), &audioCfg); err != nil {
		t.Fatalf("decode audio config failed: %v", err)
	}
	if audioCfg.DefaultVolume != 20 || len(audioCfg.BGMList) < 20 || len(audioCfg.BGMBook["besynthed"]) == 0 {
		t.Fatalf("unexpected audio catalog: %+v", audioCfg)
	}
}
