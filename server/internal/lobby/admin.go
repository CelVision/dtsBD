package lobby

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"dts2d/internal/config"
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

	if len(parts) == 2 && r.Method == http.MethodGet && parts[1] == "actors" {
		rm, ok := s.Rooms.GetRoom(roomID)
		if !ok || rm == nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "房间不存在"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"roomId": roomID,
			"mode":   rm.Mode,
			"actors": rm.Sim.ListPlayerActors(),
		})
		return
	}

	if len(parts) == 2 && r.Method == http.MethodPost {
		action := parts[1]
		if action == "grant-item" {
			rm, ok := s.Rooms.GetRoom(roomID)
			if !ok || rm == nil {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "房间不存在"})
				return
			}
			var req struct {
				ActorID    uint64   `json:"actorId"`
				TemplateID string   `json:"templateId"`
				Effect     *int     `json:"effect"`
				Stack      *int     `json:"stack"`
				Flags      []string `json:"flags"`
				AllowQuick bool     `json:"allowQuick"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
				return
			}
			if rm.Mode != "demo" && !req.AllowQuick {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "安全保护：非 Demo 沙盒房间发放物品需明确确认 allowQuick=true"})
				return
			}
			granted, delivery, err := rm.Sim.AdminGrantItem(req.ActorID, req.TemplateID, req.Effect, req.Stack, req.Flags)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"granted":  granted,
				"delivery": delivery,
			})
			return
		}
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

type adminCatalogItemEntry struct {
	Template       *config.ItemTemplate  `json:"template"`
	WhereUsedCount int                   `json:"whereUsedCount"`
	WhereUsed      []config.ItemUsageRef `json:"whereUsed,omitempty"`
}

// handleAdminCatalogDispatch handles /api/admin/catalog/{items,health,validate,reload}.
func (s *Server) handleAdminCatalogDispatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	action := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/admin/catalog/"), "/")
	gd := s.currentGameData()

	switch action {
	case "health":
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"health": gd.Health})

	case "items":
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		qp := r.URL.Query()
		q := strings.ToLower(strings.TrimSpace(qp.Get("q")))
		cat := strings.TrimSpace(qp.Get("category"))
		beh := strings.TrimSpace(qp.Get("behavior"))
		depOnly := qp.Get("deprecatedOnly") == "true" || qp.Get("deprecatedOnly") == "1"
		limit := 50
		if lv, err := strconv.Atoi(qp.Get("limit")); err == nil && lv > 0 {
			if lv > 200 {
				lv = 200
			}
			limit = lv
		}
		offset := 0
		if ov, err := strconv.Atoi(qp.Get("offset")); err == nil && ov >= 0 {
			offset = ov
		}

		var matched []*config.ItemTemplate
		if exact, ok := gd.TemplatesByID[strings.TrimSpace(qp.Get("q"))]; ok && exact != nil {
			matched = []*config.ItemTemplate{exact}
		} else {
			for _, tmpl := range gd.Templates {
				if cat != "" {
					dom, _ := config.CatalogDomainForKind(tmpl.Kind)
					if dom != cat {
						continue
					}
				}
				if beh != "" && tmpl.BehaviorID != beh {
					continue
				}
				if depOnly && !tmpl.Deprecated {
					continue
				}
				if q != "" {
					if !strings.Contains(strings.ToLower(tmpl.TemplateID), q) &&
						!strings.Contains(strings.ToLower(tmpl.Name), q) &&
						!strings.Contains(strings.ToLower(tmpl.Kind), q) &&
						!strings.Contains(strings.ToLower(tmpl.BehaviorID), q) {
						continue
					}
				}
				matched = append(matched, tmpl)
			}
			sort.Slice(matched, func(i, j int) bool {
				return matched[i].TemplateID < matched[j].TemplateID
			})
		}

		total := len(matched)
		if offset > total {
			offset = total
		}
		end := offset + limit
		if end > total {
			end = total
		}
		slice := matched[offset:end]
		entries := make([]adminCatalogItemEntry, len(slice))
		for i, t := range slice {
			refs := gd.WhereUsed[t.TemplateID]
			shownRefs := refs
			if len(shownRefs) > 40 && len(slice) > 1 {
				shownRefs = refs[:40]
			}
			entries[i] = adminCatalogItemEntry{
				Template:       t,
				WhereUsedCount: len(refs),
				WhereUsed:      shownRefs,
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"total":  total,
			"offset": offset,
			"limit":  limit,
			"items":  entries,
		})

	case "validate":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if gd == nil || gd.DataDir == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "服务端未配置 DataDir 路径"})
			return
		}
		cand, err := config.LoadAll(gd.DataDir)
		if err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if err := cand.ValidateCatalogStrict(); err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"ok": false, "health": cand.Health, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "health": cand.Health})

	case "reload":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if gd == nil || gd.DataDir == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "服务端未配置 DataDir 路径"})
			return
		}
		next, err := config.LoadAll(gd.DataDir)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "重载失败: " + err.Error()})
			return
		}
		if err := next.ValidateCatalogStrict(); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "严格完整性校验未通过: " + err.Error(), "health": next.Health})
			return
		}
		s.swapGameData(next)
		if s.Rooms != nil {
			s.Rooms.SetGameData(next)
		}
		writeJSON(w, http.StatusOK, map[string]any{"reloaded": true, "health": next.Health})

	default:
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "未知图鉴管理接口"})
	}
}
