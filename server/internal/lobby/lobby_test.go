package lobby_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

func doJSONReq(t *testing.T, handler http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestAuthMultiRoomRBACAndMatchSettlement(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "lobby_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	srv.Auth = lobby.NewAuthService(repo, []byte("test-secret-key-for-unit-tests"))
	h := srv.Routes()

	// 1. Register first user -> automatically becomes admin
	rec1 := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "admin_alpha",
		"password":    "pass1234",
		"displayName": "红暮管理员",
		"avatar":      "f_5.gif",
	})
	if rec1.Code != http.StatusCreated {
		t.Fatalf("register first user expected 201, got %d: %s", rec1.Code, rec1.Body.String())
	}
	var auth1 struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(rec1.Body.Bytes(), &auth1)
	if auth1.User.Role != "admin" || auth1.Token == "" {
		t.Fatalf("expected first user to be admin with token, got %+v", auth1)
	}

	// 2. Register second user -> becomes player; duplicate fails 409
	recDup := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": "admin_alpha",
		"password": "pass1234",
	})
	if recDup.Code != http.StatusConflict {
		t.Fatalf("duplicate username expected 409, got %d", recDup.Code)
	}
	rec2 := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "player_beta",
		"password":    "pass5678",
		"displayName": "林无月",
		"avatar":      "m_2.gif",
	})
	if rec2.Code != http.StatusCreated {
		t.Fatalf("register second user expected 201, got %d", rec2.Code)
	}
	var auth2 struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(rec2.Body.Bytes(), &auth2)
	if auth2.User.Role != "player" {
		t.Fatalf("expected second user role=player, got %q", auth2.User.Role)
	}

	// 3. Login + /api/auth/me + /api/auth/profile
	recLogin := doJSONReq(t, h, http.MethodPost, "/api/auth/login", "", map[string]any{
		"username": "player_beta",
		"password": "pass5678",
	})
	if recLogin.Code != http.StatusOK {
		t.Fatalf("login expected 200, got %d", recLogin.Code)
	}
	if recMe := doJSONReq(t, h, http.MethodGet, "/api/auth/me", auth2.Token, nil); recMe.Code != http.StatusOK {
		t.Fatalf("/api/auth/me expected 200, got %d", recMe.Code)
	}

	// 4. RBAC on /api/admin/*
	if r401 := doJSONReq(t, h, http.MethodGet, "/api/admin/overview", "", nil); r401.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated admin overview expected 401, got %d", r401.Code)
	}
	if r403 := doJSONReq(t, h, http.MethodGet, "/api/admin/overview", auth2.Token, nil); r403.Code != http.StatusForbidden {
		t.Fatalf("player admin overview expected 403, got %d", r403.Code)
	}
	if r200 := doJSONReq(t, h, http.MethodGet, "/api/admin/overview", auth1.Token, nil); r200.Code != http.StatusOK {
		t.Fatalf("admin overview expected 200, got %d", r200.Code)
	}

	// 5. Create room + admin notice + advance 3 stages to trigger SQLite settlement + reset + delete
	recCreate := doJSONReq(t, h, http.MethodPost, "/api/rooms", auth2.Token, map[string]any{
		"name": "二号测试房",
		"mode": "quick",
	})
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("create room expected 201, got %d: %s", recCreate.Code, recCreate.Body.String())
	}
	var createdPayload struct {
		Room engine.RoomSummary `json:"room"`
	}
	_ = json.Unmarshal(recCreate.Body.Bytes(), &createdPayload)
	if len(rooms.ListRooms()) != 2 {
		t.Fatalf("expected 2 active rooms, got %d", len(rooms.ListRooms()))
	}

	recNotice := doJSONReq(t, h, http.MethodPost, "/api/admin/notice", auth1.Token, map[string]any{
		"text": "系统通知：今晚 22:00 开启连斗赛。",
	})
	if recNotice.Code != http.StatusOK || rooms.AdminNotice() != "系统通知：今晚 22:00 开启连斗赛。" {
		t.Fatalf("admin notice failed: %d", recNotice.Code)
	}

	roomID := createdPayload.Room.ID
	for stage := 1; stage <= 3; stage++ {
		recAdv := doJSONReq(t, h, http.MethodPost, "/api/admin/rooms/"+roomID+"/advance", auth1.Token, nil)
		if recAdv.Code != http.StatusOK {
			t.Fatalf("advance room stage %d failed: %d %s", stage, recAdv.Code, recAdv.Body.String())
		}
	}
	rm, ok := rooms.GetRoom(roomID)
	if !ok || rm.Summary().Phase != string(engine.MatchPhaseEnded) {
		t.Fatalf("expected room %s to be ended after 3禁 advance, got %+v", roomID, rm.Summary())
	}
	matches, err := repo.ListRecentMatches(ctx, 10)
	if err != nil || len(matches) != 1 || matches[0].RoomID != roomID || matches[0].EndingType != "end1_all_restricted" {
		t.Fatalf("expected 1 settled match in SQLite for %s, got %+v (err=%v)", roomID, matches, err)
	}

	recReset := doJSONReq(t, h, http.MethodPost, "/api/admin/rooms/"+roomID+"/reset", auth1.Token, nil)
	if recReset.Code != http.StatusOK || rm.Summary().Phase != string(engine.MatchPhaseActive) || rm.Summary().RestrictStage != 0 {
		t.Fatalf("expected room reset to active 0禁, got %d %+v", recReset.Code, rm.Summary())
	}

	recPromote := doJSONReq(t, h, http.MethodPost, "/api/admin/users/2/role", auth1.Token, map[string]any{"role": "admin"})
	if recPromote.Code != http.StatusOK {
		t.Fatalf("promote user failed: %d %s", recPromote.Code, recPromote.Body.String())
	}
	if rPromoted := doJSONReq(t, h, http.MethodGet, "/api/admin/overview", auth2.Token, nil); rPromoted.Code != http.StatusOK {
		t.Fatalf("promoted user should access admin overview, got %d", rPromoted.Code)
	}

	recDel := doJSONReq(t, h, http.MethodDelete, "/api/admin/rooms/"+roomID, auth1.Token, nil)
	if recDel.Code != http.StatusOK || len(rooms.ListRooms()) != 1 {
		t.Fatalf("delete room failed: %d (remaining=%d)", recDel.Code, len(rooms.ListRooms()))
	}
}

func readWelcomeMsg(ctx context.Context, t *testing.T, conn *websocket.Conn) (actorID uint64, sessionToken string, resumed bool) {
	t.Helper()
	for i := 0; i < 8; i++ {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("ws read welcome failed: %v", err)
		}
		var env protocol.EventEnvelope
		if err := json.Unmarshal(data, &env); err != nil || env.Type != "welcome" {
			continue
		}
		var p struct {
			ActorID      uint64 `json:"actorId"`
			SessionToken string `json:"sessionToken"`
			Resumed      bool   `json:"resumed"`
		}
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			t.Fatalf("unmarshal welcome failed: %v", err)
		}
		return p.ActorID, p.SessionToken, p.Resumed
	}
	t.Fatalf("did not receive welcome message")
	return 0, "", false
}

func TestWSReconnectSessionAndPingPong(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	rooms := engine.NewRoomManager(ctx, gd, nil)
	srv := lobby.NewServer(gd, nil, rooms, "", "")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-1&name=wsTester&club=2"
	c1, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial 1 failed: %v", err)
	}
	actor1, tok1, resumed1 := readWelcomeMsg(ctx, t, c1)
	if actor1 == 0 || tok1 == "" || resumed1 {
		t.Fatalf("unexpected initial welcome: actor=%d tok=%q resumed=%v", actor1, tok1, resumed1)
	}

	// Ping / Pong RTT check
	pingEnv, _ := json.Marshal(map[string]any{
		"type":    "ping",
		"payload": map[string]any{"clientTimeMs": 123456},
	})
	if err := c1.Write(ctx, websocket.MessageText, pingEnv); err != nil {
		t.Fatalf("ws write ping failed: %v", err)
	}
	gotPong := false
	for i := 0; i < 20; i++ {
		_, data, err := c1.Read(ctx)
		if err != nil {
			t.Fatalf("ws read waiting pong failed: %v", err)
		}
		var env protocol.EventEnvelope
		if json.Unmarshal(data, &env) == nil && env.Type == "pong" {
			gotPong = true
			break
		}
	}
	if !gotPong {
		t.Fatalf("expected pong response")
	}

	// Simulate unexpected network drop -> reconnect with sessionToken
	_ = c1.CloseNow()
	time.Sleep(80 * time.Millisecond)

	c2, _, err := websocket.Dial(ctx, wsURL+"&sessionToken="+tok1, nil)
	if err != nil {
		t.Fatalf("ws dial 2 failed: %v", err)
	}
	actor2, tok2, resumed2 := readWelcomeMsg(ctx, t, c2)
	if !resumed2 || actor2 != actor1 || tok2 != tok1 {
		t.Fatalf("expected reconnect resume same actor/session (%d/%q), got (%d/%q resumed=%v)", actor1, tok1, actor2, tok2, resumed2)
	}

	// Explicit leave_room cleans up actor and invalidates sessionToken
	leaveEnv, _ := json.Marshal(map[string]any{"type": "leave_room"})
	_ = c2.Write(ctx, websocket.MessageText, leaveEnv)
	_ = c2.Close(websocket.StatusNormalClosure, "bye")
	time.Sleep(80 * time.Millisecond)

	rm, _ := rooms.GetRoom("room-1")
	if rm.Sim.HasActor(actor1) {
		t.Fatalf("expected explicit leave_room to remove actor %d immediately", actor1)
	}
}

func TestLobbyDetachSessionStatusAndForfeit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	rooms := engine.NewRoomManager(ctx, gd, nil)
	srv := lobby.NewServer(gd, nil, rooms, "", "")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-1&name=afkLobby&club=2"
	c1, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial failed: %v", err)
	}
	actor1, tok1, _ := readWelcomeMsg(ctx, t, c1)

	// Send detach_to_lobby (player returns to main portal/lobby while entering AFK mode)
	detachEnv, _ := json.Marshal(map[string]any{"type": "detach_to_lobby"})
	if err := c1.Write(ctx, websocket.MessageText, detachEnv); err != nil {
		t.Fatalf("ws write detach_to_lobby failed: %v", err)
	}
	_ = c1.Close(websocket.StatusNormalClosure, "lobby")
	time.Sleep(80 * time.Millisecond)

	// Verify /api/session/status reports AFK state (~900s) and alive=true
	stRec := doJSONReq(t, srv.Routes(), http.MethodGet, "/api/session/status?roomId=room-1&sessionToken="+tok1, "", nil)
	if stRec.Code != http.StatusOK {
		t.Fatalf("/api/session/status expected 200, got %d", stRec.Code)
	}
	var st engine.SessionStatusInfo
	if err := json.Unmarshal(stRec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode session status failed: %v", err)
	}
	if !st.Active || !st.AwayInLobby || !st.Alive || st.DisconnectLeftSec < 890 {
		t.Fatalf("expected active lobby AFK session (~900s), got %+v", st)
	}

	// Player clicks "回到游戏" and reconnects seamlessly with tok1
	c2, _, err := websocket.Dial(ctx, wsURL+"&sessionToken="+tok1, nil)
	if err != nil {
		t.Fatalf("ws resume dial failed: %v", err)
	}
	actor2, _, resumed2 := readWelcomeMsg(ctx, t, c2)
	if !resumed2 || actor2 != actor1 {
		t.Fatalf("expected resume actor %d, got %d resumed=%v", actor1, actor2, resumed2)
	}
	_ = c2.Write(ctx, websocket.MessageText, detachEnv)
	_ = c2.Close(websocket.StatusNormalClosure, "lobby2")
	time.Sleep(80 * time.Millisecond)

	// Player forfeits from lobby via POST /api/session/leave
	lvRec := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/session/leave", "", map[string]any{
		"roomId":       "room-1",
		"sessionToken": tok1,
	})
	if lvRec.Code != http.StatusOK {
		t.Fatalf("/api/session/leave expected 200, got %d", lvRec.Code)
	}
	rm, _ := rooms.GetRoom("room-1")
	if rm.Sim.HasActor(actor1) {
		t.Fatalf("expected actor %d removed after /api/session/leave", actor1)
	}
}
