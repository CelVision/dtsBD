package lobby

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"

	"dts2d/internal/engine"
	"dts2d/internal/protocol"
)

const defaultWSWriteTimeout = 5 * time.Second

type WSConfig struct {
	CompressionMode    websocket.CompressionMode
	CompressionName    string
	InsecureSkipVerify bool
	OriginPatterns     []string
	WriteTimeout       time.Duration
}

func LoadWSConfigFromEnv() WSConfig {
	cfg := WSConfig{
		CompressionMode:    websocket.CompressionContextTakeover,
		CompressionName:    "context",
		InsecureSkipVerify: true,
		WriteTimeout:       defaultWSWriteTimeout,
	}

	switch strings.ToLower(strings.TrimSpace(os.Getenv("DTS2D_WS_COMPRESSION"))) {
	case "", "context":
		cfg.CompressionMode = websocket.CompressionContextTakeover
		cfg.CompressionName = "context"
	case "nocontext":
		cfg.CompressionMode = websocket.CompressionNoContextTakeover
		cfg.CompressionName = "nocontext"
	case "off", "none", "disabled":
		cfg.CompressionMode = websocket.CompressionDisabled
		cfg.CompressionName = "off"
	}

	originsRaw := strings.TrimSpace(os.Getenv("DTS2D_WS_ORIGINS"))
	if originsRaw != "" {
		lower := strings.ToLower(originsRaw)
		if lower == "same-origin" || lower == "strict" {
			cfg.InsecureSkipVerify = false
			cfg.OriginPatterns = nil
		} else {
			var patterns []string
			for _, part := range strings.Split(originsRaw, ",") {
				p := strings.TrimSpace(part)
				p = strings.TrimPrefix(p, "https://")
				p = strings.TrimPrefix(p, "http://")
				p = strings.TrimSuffix(p, "/")
				if p != "" {
					patterns = append(patterns, p)
				}
			}
			if len(patterns) > 0 {
				cfg.InsecureSkipVerify = false
				cfg.OriginPatterns = patterns
			}
		}
	}

	if msRaw := strings.TrimSpace(os.Getenv("DTS2D_WS_WRITE_TIMEOUT_MS")); msRaw != "" {
		if ms, err := strconv.Atoi(msRaw); err == nil && ms >= 1000 && ms <= 30000 {
			cfg.WriteTimeout = time.Duration(ms) * time.Millisecond
		}
	}

	return cfg
}

func (s *Server) effectiveWSConfig() WSConfig {
	cfg := s.WS
	if cfg.WriteTimeout <= 0 {
		cfg.WriteTimeout = defaultWSWriteTimeout
	}
	if cfg.CompressionName == "" {
		switch cfg.CompressionMode {
		case websocket.CompressionDisabled:
			if !cfg.InsecureSkipVerify || len(cfg.OriginPatterns) > 0 {
				cfg.CompressionName = "off"
			} else {
				cfg.CompressionMode = websocket.CompressionContextTakeover
				cfg.CompressionName = "context"
				cfg.InsecureSkipVerify = true
			}
		case websocket.CompressionNoContextTakeover:
			cfg.CompressionName = "nocontext"
		default:
			cfg.CompressionMode = websocket.CompressionContextTakeover
			cfg.CompressionName = "context"
		}
	}
	return cfg
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	if s.Rooms == nil {
		http.Error(w, "room manager not initialized", http.StatusServiceUnavailable)
		return
	}

	q := r.URL.Query()
	roomID := strings.TrimSpace(q.Get("roomId"))
	var room *engine.Room
	if roomID == "" {
		room = s.Rooms.DefaultRoom()
	} else {
		var ok bool
		room, ok = s.Rooms.GetRoom(roomID)
		if !ok {
			http.Error(w, "room not found", http.StatusNotFound)
			return
		}
	}
	if room == nil {
		http.Error(w, "no active room available", http.StatusServiceUnavailable)
		return
	}

	var userID int64
	wsIsAdmin := false
	name := strings.TrimSpace(q.Get("name"))
	avatar := strings.TrimSpace(q.Get("avatar"))
	if s.Auth != nil {
		if user, err := s.Auth.ExtractUser(r); err == nil && user != nil {
			userID = user.ID
			wsIsAdmin = user.Role == "admin"
			if name == "" {
				name = user.DisplayName
			}
			if avatar == "" {
				avatar = user.Avatar
			}
		}
	}
	if name == "" {
		name = "常磐测试者"
	}
	if avatar == "" {
		avatar = "f_0.gif"
	}
	clubID := 2
	if c, err := strconv.Atoi(q.Get("club")); err == nil {
		clubID = c
	}
	sessionToken := strings.TrimSpace(q.Get("sessionToken"))
	ticketID := strings.TrimSpace(q.Get("ticketId"))
	motto := strings.TrimSpace(q.Get("motto"))
	killMsg := strings.TrimSpace(q.Get("killMsg"))
	lastWord := strings.TrimSpace(q.Get("lastWord"))
	spawnMapID := 0
	if sm, err := strconv.Atoi(q.Get("spawnMapId")); err == nil {
		spawnMapID = sm
	}

	wsCfg := s.effectiveWSConfig()
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify:   wsCfg.InsecureSkipVerify,
		OriginPatterns:       wsCfg.OriginPatterns,
		CompressionMode:      wsCfg.CompressionMode,
		CompressionThreshold: 256,
	})
	if err != nil {
		log.Printf("ws accept error: %v", err)
		return
	}
	defer conn.CloseNow()

	sub, resumed := room.JoinOrResumeWithEntry(sessionToken, userID, name, avatar, clubID, ticketID, spawnMapID)
	if !resumed && (motto != "" || killMsg != "" || lastWord != "") {
		room.Sim.SetPlayerDeclarations(sub.ActorID, motto, killMsg, lastWord)
	}
	explicitLeave := false
	detachedToLobby := false
	defer func() {
		if explicitLeave {
			room.Leave(sub)
		} else if detachedToLobby {
			room.DetachToLobby(sub)
		} else {
			room.Disconnect(sub)
		}
	}()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// Send initial welcome payload containing club definitions, room metadata, sessionToken, and assigned actor ID.
	gd := s.currentGameData()
	welcomeBytes, _ := json.Marshal(map[string]any{
		"actorId":      sub.ActorID,
		"roomId":       room.ID,
		"roomName":     room.Name,
		"roomMode":     room.Mode,
		"sessionToken": sub.SessionToken,
		"resumed":      resumed,
		"clubs":        gd.Clubs,
		"audio":        gd.Audio,
	})
	if err := writeEnvelope(ctx, conn, wsCfg.WriteTimeout, protocol.EventEnvelope{
		Type:    "welcome",
		Payload: welcomeBytes,
	}); err != nil {
		return
	}

	pongCh := make(chan []byte, 4)

	// Writer goroutine pushes 30Hz AOI snapshots, discrete log events, and RTT pong frames.
	errCh := make(chan error, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-sub.Closed:
				return
			case pb := <-pongCh:
				if err := writeEnvelope(ctx, conn, wsCfg.WriteTimeout, protocol.EventEnvelope{Type: "pong", Payload: pb}); err != nil {
					errCh <- err
					return
				}
			case lg := <-sub.Logs:
				b, _ := json.Marshal(lg)
				if err := writeEnvelope(ctx, conn, wsCfg.WriteTimeout, protocol.EventEnvelope{Type: "log", Payload: b}); err != nil {
					errCh <- err
					return
				}
			case snap := <-sub.Out:
				b, _ := json.Marshal(snap)
				if err := writeEnvelope(ctx, conn, wsCfg.WriteTimeout, protocol.EventEnvelope{Type: "snapshot", Seq: snap.Tick, Payload: b}); err != nil {
					errCh <- err
					return
				}
			}
		}
	}()

	// Reader loop handles 30Hz InputFrame and discrete gameplay commands.
	for {
		select {
		case <-errCh:
			return
		case <-sub.Closed:
			return
		default:
		}
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var env protocol.EventEnvelope
		if err := json.Unmarshal(data, &env); err != nil {
			continue
		}
		switch env.Type {
		case "leave_room":
			explicitLeave = true
			return
		case "detach_to_lobby":
			detachedToLobby = true
			return
		case "ping":
			var p struct {
				ClientTimeMs int64 `json:"clientTimeMs"`
			}
			_ = json.Unmarshal(env.Payload, &p)
			pb, _ := json.Marshal(map[string]any{
				"clientTimeMs": p.ClientTimeMs,
				"serverTick":   room.TickCount(),
				"serverTimeMs": time.Now().UnixMilli(),
			})
			select {
			case pongCh <- pb:
			default:
			}
		case "input":
			var frame protocol.InputFrame
			if err := json.Unmarshal(env.Payload, &frame); err == nil {
				room.Sim.SetInput(sub.ActorID, frame)
			}
		case "switch_club":
			if room.Mode != "demo" {
				continue
			}
			var p struct {
				ClubID int `json:"clubId"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.SwitchClub(sub.ActorID, p.ClubID)
			}
		case "stance_cycle":
			room.Sim.CycleStance(sub.ActorID)
		case "toggle_talent":
			if room.Mode != "demo" {
				continue
			}
			room.Sim.ToggleUnbrokenTalent(sub.ActorID)
		case "interact":
			room.Sim.Interact(sub.ActorID)
		case "detonate":
			room.Sim.DetonateMines(sub.ActorID)
		case "use_slot":
			var p struct {
				Slot       int    `json:"slot"`
				TargetSlot int    `json:"targetSlot"`
				TextArg    string `json:"textArg"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.UseBagSlotWithTarget(sub.ActorID, p.Slot, p.TargetSlot, p.TextArg)
			}
		case "equip_slot":
			var p struct {
				Slot int `json:"slot"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.EquipFromBag(sub.ActorID, p.Slot)
			}
		case "unequip_slot":
			var p struct {
				Slot string `json:"slot"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.UnequipSlot(sub.ActorID, p.Slot)
			}
		case "weapon_swap":
			var p struct {
				Slot int `json:"slot"`
			}
			_ = json.Unmarshal(env.Payload, &p)
			room.Sim.SwapWeaponMode(sub.ActorID, p.Slot)
		case "sing":
			room.Sim.Sing(sub.ActorID)
		case "heal_injury":
			room.Sim.HealInjury(sub.ActorID)
		case "heal_ailment":
			room.Sim.HealAilment(sub.ActorID)
		case "craft":
			var p struct {
				RecipeIdx int `json:"recipeIdx"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.CraftRecipe(sub.ActorID, p.RecipeIdx)
			}
		case "craft_mix":
			var p struct {
				BagSlots         []int  `json:"bagSlots"`
				MixType          string `json:"mixType,omitempty"`
				ResultTemplateID string `json:"resultTemplateId,omitempty"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.CraftMix(sub.ActorID, p.BagSlots, p.MixType, p.ResultTemplateID)
			}
		case "upgrade_skill":
			var p struct {
				SkillID string `json:"skillId"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.UpgradeSkill(sub.ActorID, p.SkillID)
			}
		case "use_skill":
			var p struct {
				SkillID string `json:"skillId"`
				Choice  string `json:"choice,omitempty"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.UseSkill(sub.ActorID, p.SkillID, p.Choice)
			}
		case "buy_item":
			var p struct {
				ItemIdx int `json:"itemIdx"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.BuyShopItem(sub.ActorID, p.ItemIdx)
			}
		case "teleport":
			var p struct {
				MapID int `json:"mapId"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.StartTeleport(sub.ActorID, p.MapID)
			}
		case "demo_inflict":
			if room.Mode == "demo" {
				room.Sim.ApplyDemoStatus(sub.ActorID)
			}
		case "respawn_bots":
			if room.Mode == "demo" {
				room.Sim.RespawnBots(sub.ActorID)
			}
		case "advance_restrict":
			if room.Mode == "demo" {
				room.Sim.AdvanceRestrictionStage(sub.ActorID)
			}
		case "admin_spawn_item":
			if room.Mode == "demo" || wsIsAdmin {
				var p struct {
					TemplateID string   `json:"templateId"`
					Effect     *int     `json:"effect,omitempty"`
					Stack      *int     `json:"stack,omitempty"`
					Flags      []string `json:"flags,omitempty"`
				}
				if err := json.Unmarshal(env.Payload, &p); err == nil && p.TemplateID != "" {
					_, _, _ = room.Sim.AdminGrantItem(sub.ActorID, p.TemplateID, p.Effect, p.Stack, p.Flags)
				}
			}
		case "admin_inspect_item":
			if room.Mode == "demo" || wsIsAdmin {
				var p struct {
					Slot int `json:"slot"`
				}
				if err := json.Unmarshal(env.Payload, &p); err == nil {
					room.Sim.AdminInspectSlot(sub.ActorID, p.Slot)
				}
			}
		case "reload":
			room.Sim.ManualReload(sub.ActorID)
		case "loot_corpse":
			var p struct {
				CorpseID   uint64 `json:"corpseId"`
				ItemIdx    int    `json:"itemIdx"`
				TargetSlot int    `json:"targetSlot"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.StartLootCorpse(sub.ActorID, p.CorpseID, p.ItemIdx, p.TargetSlot)
			}
		case "loot_chest":
			var p struct {
				ChestID    uint64 `json:"chestId"`
				ItemIdx    int    `json:"itemIdx"`
				TargetSlot int    `json:"targetSlot"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.LootChestItem(sub.ActorID, p.ChestID, p.ItemIdx, p.TargetSlot)
			}
		case "pickup_item":
			var p struct {
				ItemID     uint64 `json:"itemId"`
				TargetSlot int    `json:"targetSlot"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.PickupGroundItem(sub.ActorID, p.ItemID, p.TargetSlot)
			}
		case "swap_bag_slots":
			var p struct {
				FromSlot int `json:"fromSlot"`
				ToSlot   int `json:"toSlot"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.SwapBagSlots(sub.ActorID, p.FromSlot, p.ToSlot)
			}
		case "drop_slot":
			var p struct {
				Slot int `json:"slot"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.DropBagSlot(sub.ActorID, p.Slot)
			}
		case "cancel_channel":
			room.Sim.CancelChannel(sub.ActorID)
		case "chat":
			var p struct {
				Scope string `json:"scope"`
				Text  string `json:"text"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.SendChat(sub.ActorID, p.Scope, p.Text)
			}
		case "team_create":
			var p struct {
				Name     string `json:"name"`
				Password string `json:"password"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.CreateTeam(sub.ActorID, p.Name, p.Password)
			}
		case "team_join":
			var p struct {
				Name     string `json:"name"`
				Password string `json:"password"`
			}
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				room.Sim.JoinTeam(sub.ActorID, p.Name, p.Password)
			}
		case "team_leave":
			room.Sim.LeaveTeam(sub.ActorID)
		}
	}
}

func writeEnvelope(ctx context.Context, conn *websocket.Conn, timeout time.Duration, env protocol.EventEnvelope) error {
	if timeout <= 0 {
		timeout = defaultWSWriteTimeout
	}
	wCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	data, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return conn.Write(wCtx, websocket.MessageText, data)
}
