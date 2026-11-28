package lobby

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"dts2d/internal/engine"
	"dts2d/internal/store"
)

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) (*store.User, bool) {
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "需要登录后访问管理员接口"})
		return nil, false
	}
	if user.Role != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "权限不足：仅管理员可执行此操作"})
		return nil, false
	}
	return user, true
}

func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	users, err := s.Store.ListUsers(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "读取用户列表失败"})
		return
	}
	matches, err := s.Store.ListRecentMatches(r.Context(), 20)
	if err != nil {
		matches = nil
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"adminNotice":   s.Rooms.AdminNotice(),
		"rooms":         s.Rooms.ListRooms(),
		"users":         users,
		"recentMatches": matches,
	})
}

func (s *Server) handleAdminNotice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
		return
	}
	notice := s.Rooms.SetAdminNotice(req.Text)
	writeJSON(w, http.StatusOK, map[string]any{"adminNotice": notice})
}

// handleAdminRoomDispatch routes /api/admin/rooms/{id}/advance, /reset, and DELETE /api/admin/rooms/{id}.
func (s *Server) handleAdminRoomDispatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/rooms/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "缺少房间 ID"})
		return
	}
	roomID := parts[0]

	if len(parts) == 1 && r.Method == http.MethodDelete {
		err := s.Rooms.DeleteRoom(roomID)
		switch {
		case errors.Is(err, engine.ErrRoomNotFound):
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "房间不存在"})
		case errors.Is(err, engine.ErrLastRoomGuard):
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "至少保留 1 个运行中的房间"})
		case err != nil:
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		default:
			writeJSON(w, http.StatusOK, map[string]any{"deleted": roomID})
		}
		return
	}

	if len(parts) == 2 && r.Method == http.MethodPost {
		action := parts[1]
		var err error
		switch action {
		case "advance":
			err = s.Rooms.AdvanceRoom(roomID)
		case "reset":
			err = s.Rooms.ResetRoom(roomID)
		default:
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "未知房间操作"})
			return
		}
		if errors.Is(err, engine.ErrRoomNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "房间不存在"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		rm, _ := s.Rooms.GetRoom(roomID)
		writeJSON(w, http.StatusOK, map[string]any{"room": rm.Summary()})
		return
	}

	writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
}

// handleAdminUserDispatch handles POST /api/admin/users/{id}/role.
func (s *Server) handleAdminUserDispatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/users/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) != 2 || parts[1] != "role" || r.Method != http.MethodPost {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "未知用户管理路由"})
		return
	}
	targetID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || targetID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效用户 ID"})
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
		return
	}
	if req.Role != "admin" && req.Role != "player" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "role 必须为 admin 或 player"})
		return
	}

	if req.Role == "player" {
		users, err := s.Store.ListUsers(r.Context())
		if err == nil {
			adminCnt := 0
			targetIsAdmin := false
			for _, u := range users {
				if u.Role == "admin" {
					adminCnt++
					if u.ID == targetID {
						targetIsAdmin = true
					}
				}
			}
			if targetIsAdmin && adminCnt <= 1 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "不能降级最后一位管理员"})
				return
			}
		}
	}

	if err := s.Store.UpdateUserRole(r.Context(), targetID, req.Role); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "更新角色失败"})
		return
	}
	updated, err := s.Store.GetUserByID(r.Context(), targetID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "用户不存在"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": updated})
}
