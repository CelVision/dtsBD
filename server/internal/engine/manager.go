package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/store"
)

const MaxActiveRooms = 12

var (
	ErrRoomNotFound  = errors.New("room not found")
	ErrTooManyRooms  = errors.New("max active rooms reached")
	ErrLastRoomGuard = errors.New("cannot delete the last active room")
)

type managedRoom struct {
	room   *Room
	cancel context.CancelFunc
}

// RoomManager owns isolated concurrent rooms, admin notices, and SQLite match settlement.
type RoomManager struct {
	ctx         context.Context
	gd          *config.GameData
	repo        store.Repository
	mu          sync.RWMutex
	rooms       map[string]*managedRoom
	order       []string
	adminNotice string
	seq         int
}

func NewRoomManager(ctx context.Context, gd *config.GameData, repo store.Repository) *RoomManager {
	if ctx == nil {
		ctx = context.Background()
	}
	mgr := &RoomManager{
		ctx:         ctx,
		gd:          gd,
		repo:        repo,
		rooms:       make(map[string]*managedRoom),
		adminNotice: "欢迎来到常磐大逃杀 2D 实时版（11 图快速模式：初始 2 禁 / 每禁 +3 图 / 3 禁强制结束）。首个注册的账号将自动成为管理员。",
	}
	_, _ = mgr.createRoomInternal("room-1", "1号快速房 · 无月之影", "quick", "系统")
	return mgr
}

func (m *RoomManager) CreateRoom(name, mode, createdBy string) (*Room, error) {
	return m.createRoomInternal("", name, mode, createdBy)
}

// GameData returns the current baseline config snapshot used for newly created rooms.
func (m *RoomManager) GameData() *config.GameData {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.gd
}

// SetGameData updates the baseline config snapshot for subsequent rooms without mutating running matches.
func (m *RoomManager) SetGameData(next *config.GameData) {
	if next == nil {
		return
	}
	m.mu.Lock()
	m.gd = next
	m.mu.Unlock()
}

func (m *RoomManager) createRoomInternal(fixedID, name, mode, createdBy string) (*Room, error) {
	m.mu.Lock()
	if len(m.rooms) >= MaxActiveRooms {
		m.mu.Unlock()
		return nil, ErrTooManyRooms
	}
	m.seq++
	id := fixedID
	if id == "" {
		id = fmt.Sprintf("room-%d", m.seq)
	}
	for _, exists := m.rooms[id]; exists; _, exists = m.rooms[id] {
		m.seq++
		id = fmt.Sprintf("room-%d", m.seq)
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		cleanName = fmt.Sprintf("%d号快速房", m.seq)
	}
	if mode == "" {
		mode = "quick"
	}
	if strings.TrimSpace(createdBy) == "" {
		createdBy = "系统"
	}
	seed := int64(20261128) + int64(m.seq)*7919
	r := NewRoomWithMeta(id, cleanName, mode, createdBy, seed, m.gd)

	var matchDBID int64
	if m.repo != nil {
		if matchRow, err := m.repo.CreateMatch(m.ctx, id, mode); err == nil {
			matchDBID = matchRow.ID
		} else {
			log.Printf("create match record for %s failed: %v", id, err)
		}
	}
	r.SetMatchHook(matchDBID, func(finished *Room) {
		m.settleRoom(finished)
	})

	roomCtx, cancel := context.WithCancel(m.ctx)
	m.rooms[id] = &managedRoom{room: r, cancel: cancel}
	m.order = append(m.order, id)
	m.mu.Unlock()

	go r.Run(roomCtx)
	return r, nil
}

func (m *RoomManager) GetRoom(id string) (*Room, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	mr, ok := m.rooms[id]
	if !ok {
		return nil, false
	}
	return mr.room, true
}

func (m *RoomManager) DefaultRoom() *Room {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, id := range m.order {
		if mr, ok := m.rooms[id]; ok {
			return mr.room
		}
	}
	return nil
}

func (m *RoomManager) ListRooms() []RoomSummary {
	m.mu.RLock()
	rooms := make([]*Room, 0, len(m.order))
	for _, id := range m.order {
		if mr, ok := m.rooms[id]; ok {
			rooms = append(rooms, mr.room)
		}
	}
	m.mu.RUnlock()

	out := make([]RoomSummary, 0, len(rooms))
	for _, r := range rooms {
		out = append(out, r.Summary())
	}
	return out
}

func (m *RoomManager) OnlinePlayerCount() int {
	m.mu.RLock()
	rooms := make([]*Room, 0, len(m.rooms))
	for _, mr := range m.rooms {
		rooms = append(rooms, mr.room)
	}
	m.mu.RUnlock()

	total := 0
	for _, r := range rooms {
		total += r.SubscriberCount()
	}
	return total
}

func (m *RoomManager) DeleteRoom(id string) error {
	m.mu.Lock()
	mr, ok := m.rooms[id]
	if !ok {
		m.mu.Unlock()
		return ErrRoomNotFound
	}
	if len(m.rooms) <= 1 {
		m.mu.Unlock()
		return ErrLastRoomGuard
	}
	delete(m.rooms, id)
	nextOrder := make([]string, 0, len(m.order)-1)
	for _, oid := range m.order {
		if oid != id {
			nextOrder = append(nextOrder, oid)
		}
	}
	m.order = nextOrder
	m.mu.Unlock()

	mr.cancel()
	return nil
}

func (m *RoomManager) AdvanceRoom(id string) error {
	r, ok := m.GetRoom(id)
	if !ok {
		return ErrRoomNotFound
	}
	r.Sim.AdminAdvanceRestriction()
	r.CheckAndSettle()
	return nil
}

func (m *RoomManager) ResetRoom(id string) error {
	r, ok := m.GetRoom(id)
	if !ok {
		return ErrRoomNotFound
	}
	r.SetGameData(m.GameData())
	r.Sim.AdminResetMatch()
	r.ClearEntryTickets()
	var matchDBID int64
	if m.repo != nil {
		if matchRow, err := m.repo.CreateMatch(m.ctx, r.ID, r.Mode); err == nil {
			matchDBID = matchRow.ID
		} else {
			log.Printf("create reset match record for %s failed: %v", r.ID, err)
		}
	}
	r.MarkUnsettled(matchDBID)
	return nil
}

func (m *RoomManager) AdminNotice() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.adminNotice
}

func (m *RoomManager) SetAdminNotice(text string) string {
	clean := strings.TrimSpace(text)
	if clean == "" {
		clean = "暂无管理员公告。"
	}
	m.mu.Lock()
	m.adminNotice = clean
	rooms := make([]*Room, 0, len(m.rooms))
	for _, mr := range m.rooms {
		rooms = append(rooms, mr.room)
	}
	m.mu.Unlock()

	for _, r := range rooms {
		r.Sim.BroadcastAdminNotice(clean)
	}
	return clean
}

func (m *RoomManager) settleRoom(r *Room) {
	if m.repo == nil || r == nil {
		return
	}
	matchID := r.MatchDBID()
	if matchID <= 0 {
		return
	}

	ms := r.Sim.MatchSnapshot()
	parts := r.Sim.ExportParticipants()
	var winnerUserID *int64
	winnerName := ms.WinnerName
	if len(parts) > 0 {
		if winnerName == "" {
			winnerName = parts[0].Name
		}
		if parts[0].UserID > 0 {
			uid := parts[0].UserID
			winnerUserID = &uid
		}
	}

	seenUsers := make(map[int64]bool)
	for i, p := range parts {
		if p.UserID <= 0 || seenUsers[p.UserID] {
			continue
		}
		seenUsers[p.UserID] = true
		_ = m.repo.AddMatchParticipant(context.Background(), store.MatchParticipant{
			MatchID:     matchID,
			UserID:      p.UserID,
			ClubID:      p.ClubID,
			Kills:       p.Kills,
			DamageDealt: p.DamageDealt,
			SurvivalSec: p.SurvivalSec,
			Placement:   i + 1,
			IsWinner:    i == 0 && (p.Alive || p.Kills > 0),
		})
	}

	summaryMap := map[string]any{
		"roomId":          r.ID,
		"roomName":        r.Name,
		"restrictStage":   ms.RestrictStage,
		"restrictedCount": ms.RestrictedCount,
		"endingReason":    ms.EndingReason,
		"winnerName":      winnerName,
		"participantCnt":  len(parts),
		"endedAt":         time.Now().UTC().Format(time.RFC3339),
	}
	summaryBytes, _ := json.Marshal(summaryMap)
	endingType := ms.EndingType
	if endingType == "" {
		endingType = "ended"
	}
	if err := m.repo.FinishMatch(context.Background(), matchID, endingType, winnerUserID, string(summaryBytes)); err != nil {
		log.Printf("finish match %d for room %s failed: %v", matchID, r.ID, err)
	}
}
