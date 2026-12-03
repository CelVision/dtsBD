package lobby

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/store"
)

type Server struct {
	dataMu   sync.RWMutex
	devMu    sync.Mutex
	GameData *config.GameData
	Store    store.Repository
	Rooms    *engine.RoomManager
	Auth     *AuthService
	WS       WSConfig
	ImgDir   string
	WebDir   string
}

func (s *Server) currentGameData() *config.GameData {
	s.dataMu.RLock()
	defer s.dataMu.RUnlock()
	return s.GameData
}

func (s *Server) swapGameData(next *config.GameData) {
	if next == nil {
		return
	}
	s.dataMu.Lock()
	s.GameData = next
	s.dataMu.Unlock()
}

func NewServer(gd *config.GameData, repo store.Repository, rooms *engine.RoomManager, imgDir, webDir string) *Server {
	return &Server{
		GameData: gd,
		Store:    repo,
		Rooms:    rooms,
		Auth:     NewAuthService(repo, nil),
		WS:       LoadWSConfigFromEnv(),
		ImgDir:   imgDir,
		WebDir:   webDir,
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/config/summary", s.handleConfigSummary)
	mux.HandleFunc("/api/config/recipes", s.handleRecipes)
	mux.HandleFunc("/api/config/special-craft", s.handleSpecialCraft)
	mux.HandleFunc("/api/config/shops", s.handleShops)
	mux.HandleFunc("/api/config/clubs", s.handleClubs)
	mux.HandleFunc("/api/config/audio", s.handleAudio)

	mux.HandleFunc("/api/auth/register", s.handleRegister)
	mux.HandleFunc("/api/auth/login", s.handleLogin)
	mux.HandleFunc("/api/auth/me", s.handleMe)
	mux.HandleFunc("/api/auth/profile", s.handleUpdateProfile)

	mux.HandleFunc("/api/lobby/overview", s.handleLobbyOverview)
	mux.HandleFunc("/api/rooms", s.handleRooms)
	mux.HandleFunc("/api/rooms/", s.handleRoomAction)
	mux.HandleFunc("/api/session/status", s.handleSessionStatus)
	mux.HandleFunc("/api/session/leave", s.handleSessionLeave)

	mux.HandleFunc("/api/admin/overview", s.handleAdminOverview)
	mux.HandleFunc("/api/admin/notice", s.handleAdminNotice)
	mux.HandleFunc("/api/admin/rooms/", s.handleAdminRoomDispatch)
	mux.HandleFunc("/api/admin/users/", s.handleAdminUserDispatch)
	mux.HandleFunc("/api/admin/catalog/", s.handleAdminCatalogDispatch)

	mux.HandleFunc("/api/dev/maps", s.handleDevMaps)
	mux.HandleFunc("/api/dev/maps/", s.handleDevMapDispatch)
	mux.HandleFunc("/api/dev/npcs", s.handleDevNpcs)
	mux.HandleFunc("/api/dev/npcs/", s.handleDevNpcDispatch)
	mux.HandleFunc("/api/dev/items", s.handleDevItems)
	mux.HandleFunc("/api/dev/items/", s.handleDevItemDispatch)

	mux.HandleFunc("/ws", s.handleWS)

	if s.ImgDir != "" {
		if info, err := os.Stat(s.ImgDir); err == nil && info.IsDir() {
			mux.Handle("/img/", withCacheControl(
				http.StripPrefix("/img/", http.FileServer(http.Dir(s.ImgDir))),
				"public, max-age=604800",
			))
		}
	}

	if s.WebDir != "" {
		if info, err := os.Stat(s.WebDir); err == nil && info.IsDir() {
			mux.HandleFunc("/", s.handleSPA)
		}
	}

	return withGzip(mux)
}

func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/img/") || r.URL.Path == "/ws" {
		http.NotFound(w, r)
		return
	}
	cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
	if cleanPath == "." || cleanPath == "" {
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filepath.Join(s.WebDir, "index.html"))
		return
	}
	full := filepath.Join(s.WebDir, cleanPath)
	if info, err := os.Stat(full); err == nil && !info.IsDir() {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			w.Header().Set("Cache-Control", cacheControlForWebPath(cleanPath))
		}
		http.ServeFile(w, r, full)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, filepath.Join(s.WebDir, "index.html"))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	var tick uint64
	roomCount := 0
	if s.Rooms != nil {
		rooms := s.Rooms.ListRooms()
		roomCount = len(rooms)
		if def := s.Rooms.DefaultRoom(); def != nil {
			tick = def.TickCount()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"tickRate":  engine.TickRate,
		"tick":      tick,
		"mapSize":   engine.MapSize,
		"roomCount": roomCount,
	})
}

func (s *Server) handleLobbyOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var recent []store.Match
	if s.Store != nil {
		if list, err := s.Store.ListRecentMatches(r.Context(), 12); err == nil {
			recent = list
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version":       "PHPDTS-2D v0.2.0-beta.4",
		"adminNotice":   s.Rooms.AdminNotice(),
		"rooms":         s.Rooms.ListRooms(),
		"recentMatches": recent,
		"onlinePlayers": s.Rooms.OnlinePlayerCount(),
	})
}

func (s *Server) handleRooms(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{
			"rooms": s.Rooms.ListRooms(),
		})
	case http.MethodPost:
		user, err := s.Auth.ExtractUser(r)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "请先登录账号后再新建房间"})
			return
		}
		var req struct {
			Name string `json:"name"`
			Mode string `json:"mode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
			return
		}
		mode := strings.TrimSpace(req.Mode)
		if mode != "demo" || user.Role != "admin" {
			mode = "quick"
		}
		room, err := s.Rooms.CreateRoom(req.Name, mode, user.DisplayName)
		if errors.Is(err, engine.ErrTooManyRooms) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "已达到最大同时开启房间数上限"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "创建房间失败"})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"room": room.Summary(),
		})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (s *Server) handleConfigSummary(w http.ResponseWriter, r *http.Request) {
	gd := s.currentGameData()
	writeJSON(w, http.StatusOK, map[string]any{
		"mapCount":       len(gd.Maps),
		"npcCount":       len(gd.NPCs.NPCs),
		"recipeCount":    len(gd.Recipes.Recipes),
		"shopItemCount":  len(gd.Shops.Items),
		"shopCategories": len(gd.Shops.Categories),
		"clubCount":      len(gd.Clubs.Clubs),
		"weaponProfiles": len(gd.Weapons.Profiles),
		"templateCount":  len(gd.Templates),
		"mapSizeMeters":  gd.Clubs.MapSizeMeters,
		"baseSpeedMps":   gd.Clubs.BaseMoveSpeedMps,
	})
}

func (s *Server) handleRecipes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.currentGameData().Recipes)
}

func (s *Server) handleSpecialCraft(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.currentGameData().SpecialCraft)
}

func (s *Server) handleShops(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.currentGameData().Shops)
}

func (s *Server) handleClubs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.currentGameData().Clubs)
}

func (s *Server) handleAudio(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.currentGameData().Audio)
}

func (s *Server) handleRoomAction(w http.ResponseWriter, r *http.Request) {
	if s.Rooms == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "room manager unavailable"})
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/rooms/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) != 2 || parts[1] != "entry-prepare" {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "未知房间接口"})
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	room, ok := s.Rooms.GetRoom(parts[0])
	if !ok || room == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "房间不存在"})
		return
	}

	var userID int64
	if s.Auth != nil {
		if user, err := s.Auth.ExtractUser(r); err == nil && user != nil {
			userID = user.ID
		}
	}
	var req struct {
		TicketID string  `json:"ticketId"`
		Gender   string  `json:"gender"`
		Motto    *string `json:"motto"`
		KillMsg  *string `json:"killMsg"`
		LastWord *string `json:"lastWord"`
	}
	if r.Method == http.MethodPost {
		_ = json.NewDecoder(r.Body).Decode(&req)
	} else {
		q := r.URL.Query()
		req.TicketID = strings.TrimSpace(q.Get("ticketId"))
		req.Gender = strings.TrimSpace(q.Get("gender"))
	}
	preview := room.PrepareEntry(userID, strings.TrimSpace(req.TicketID), strings.TrimSpace(req.Gender))
	if req.Motto != nil || req.KillMsg != nil || req.LastWord != nil {
		if updated, ok := room.SetEntryDeclarations(userID, preview.Ticket.TicketID, req.Motto, req.KillMsg, req.LastWord); ok {
			preview.Ticket = updated
		}
	}
	writeJSON(w, http.StatusOK, preview)
}

func (s *Server) handleSessionStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if s.Rooms == nil {
		writeJSON(w, http.StatusOK, engine.SessionStatusInfo{Active: false})
		return
	}
	q := r.URL.Query()
	roomID := strings.TrimSpace(q.Get("roomId"))
	sessionToken := strings.TrimSpace(q.Get("sessionToken"))
	if roomID == "" || sessionToken == "" {
		writeJSON(w, http.StatusOK, engine.SessionStatusInfo{Active: false})
		return
	}
	room, ok := s.Rooms.GetRoom(roomID)
	if !ok || room == nil {
		writeJSON(w, http.StatusOK, engine.SessionStatusInfo{Active: false})
		return
	}
	writeJSON(w, http.StatusOK, room.SessionStatus(sessionToken))
}

func (s *Server) handleSessionLeave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		RoomID       string `json:"roomId"`
		SessionToken string `json:"sessionToken"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
		return
	}
	if s.Rooms == nil {
		writeJSON(w, http.StatusOK, map[string]any{"left": false})
		return
	}
	room, ok := s.Rooms.GetRoom(strings.TrimSpace(req.RoomID))
	if !ok || room == nil {
		writeJSON(w, http.StatusOK, map[string]any{"left": false})
		return
	}
	left := room.LeaveByToken(strings.TrimSpace(req.SessionToken))
	writeJSON(w, http.StatusOK, map[string]any{"left": left})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
