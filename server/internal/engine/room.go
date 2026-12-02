package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	mrand "math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

const (
	TickRate     = 30
	TickInterval = 33333 * time.Microsecond
)

type Subscriber struct {
	ActorID      uint64
	SessionToken string
	Out          chan protocol.WorldSnapshot
	Logs         chan protocol.LogEventPayload
	Closed       chan struct{}
	closeOnce    sync.Once
}

func (s *Subscriber) closeSignal() {
	if s == nil {
		return
	}
	s.closeOnce.Do(func() {
		close(s.Closed)
	})
}

// RoomSummary exposes safe read-only room metadata for lobby & admin views.
type RoomSummary struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Mode              string    `json:"mode"`
	Phase             string    `json:"phase"`
	RestrictStage     int       `json:"restrictStage"`
	MaxRestrictStages int       `json:"maxRestrictStages"`
	NextRestrictSec   float64   `json:"nextRestrictSec"`
	WeatherName       string    `json:"weatherName"`
	RestrictedCount   int       `json:"restrictedCount"`
	TotalMaps         int       `json:"totalMaps"`
	AlivePlayers      int       `json:"alivePlayers"`
	ValidPlayers      int       `json:"validPlayers"`
	DeadPlayers       int       `json:"deadPlayers"`
	OnlineSubscribers int       `json:"onlineSubscribers"`
	EndingType        string    `json:"endingType,omitempty"`
	EndingReason      string    `json:"endingReason,omitempty"`
	CreatedBy         string    `json:"createdBy"`
	CreatedAt         time.Time `json:"createdAt"`
}

// Room manages a single game room's authoritative 30Hz simulation loop and AOI broadcast.
type Room struct {
	ID        string
	Name      string
	Mode      string
	CreatedBy string
	CreatedAt time.Time
	GameData  *config.GameData
	Sim       *SimWorld
	tick      atomic.Uint64

	metaMu       sync.RWMutex
	matchDBID    int64
	settled      bool
	onMatchEnded func(*Room)

	subMu        sync.RWMutex
	subs         map[uint64]*Subscriber
	sessions     map[string]uint64
	actorSession map[uint64]string
	sessionSeq   atomic.Uint64

	entryMu      sync.Mutex
	entryTickets map[string]EntryRollTicket
	userTickets  map[int64]string
}

func NewRoom(id string, gd *config.GameData) *Room {
	return NewRoomWithMeta(id, id, "demo", "system", 20261128, gd)
}

func NewRoomWithMeta(id, name, mode, createdBy string, seed int64, gd *config.GameData) *Room {
	if name == "" {
		name = id
	}
	if mode != "quick" && mode != "demo" {
		mode = "quick"
	}
	if createdBy == "" {
		createdBy = "系统"
	}
	return &Room{
		ID:           id,
		Name:         name,
		Mode:         mode,
		CreatedBy:    createdBy,
		CreatedAt:    time.Now().UTC(),
		GameData:     gd,
		Sim:          NewSimWorldWithMode(gd, seed, mode),
		subs:         make(map[uint64]*Subscriber),
		sessions:     make(map[string]uint64),
		actorSession: make(map[uint64]string),
		entryTickets: make(map[string]EntryRollTicket),
		userTickets:  make(map[int64]string),
	}
}

func (r *Room) TickCount() uint64 {
	return r.tick.Load()
}

func (r *Room) SetGameData(gd *config.GameData) {
	if gd == nil {
		return
	}
	r.metaMu.Lock()
	r.GameData = gd
	r.metaMu.Unlock()
	if r.Sim != nil {
		r.Sim.AdminSetGameData(gd)
	}
}

func (r *Room) SubscriberCount() int {
	r.subMu.RLock()
	defer r.subMu.RUnlock()
	return len(r.subs)
}

func (r *Room) SetMatchHook(matchDBID int64, onEnded func(*Room)) {
	r.metaMu.Lock()
	r.matchDBID = matchDBID
	r.settled = false
	r.onMatchEnded = onEnded
	r.metaMu.Unlock()
}

func (r *Room) MarkUnsettled(matchDBID int64) {
	r.metaMu.Lock()
	r.matchDBID = matchDBID
	r.settled = false
	r.metaMu.Unlock()
}

func (r *Room) MatchDBID() int64 {
	r.metaMu.RLock()
	defer r.metaMu.RUnlock()
	return r.matchDBID
}

func (r *Room) CheckAndSettle() {
	ms := r.Sim.MatchSnapshot()
	if !ms.IsEnded() {
		return
	}
	r.metaMu.Lock()
	if r.settled {
		r.metaMu.Unlock()
		return
	}
	r.settled = true
	hook := r.onMatchEnded
	r.metaMu.Unlock()
	if hook != nil {
		hook(r)
	}
}

func (r *Room) Summary() RoomSummary {
	ms := r.Sim.MatchSnapshot()
	return RoomSummary{
		ID:                r.ID,
		Name:              r.Name,
		Mode:              r.Mode,
		Phase:             string(ms.Phase),
		RestrictStage:     ms.RestrictStage,
		MaxRestrictStages: ms.Rules.MaxRestrictStages,
		NextRestrictSec:   ms.RestrictSec,
		WeatherName:       WeatherName(ms.WeatherID),
		RestrictedCount:   ms.RestrictedCount,
		TotalMaps:         len(ms.AreaOrder),
		AlivePlayers:      ms.AlivePlayers,
		ValidPlayers:      ms.ValidPlayers,
		DeadPlayers:       ms.DeadPlayers,
		OnlineSubscribers: r.SubscriberCount(),
		EndingType:        ms.EndingType,
		EndingReason:      ms.EndingReason,
		CreatedBy:         r.CreatedBy,
		CreatedAt:         r.CreatedAt,
	}
}

func (r *Room) newSessionToken() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err == nil {
		return hex.EncodeToString(b)
	}
	n := r.sessionSeq.Add(1)
	return fmt.Sprintf("sess-%d-%d", time.Now().UnixNano(), n)
}

func (r *Room) Join(name, avatar string, clubID int) *Subscriber {
	sub, _ := r.JoinOrResume("", 0, name, avatar, clubID)
	return sub
}

func (r *Room) JoinWithUser(userID int64, name, avatar string, clubID int) *Subscriber {
	sub, _ := r.JoinOrResume("", userID, name, avatar, clubID)
	return sub
}

// PrepareEntry issues (or reuses an active unconsumed) server-rolled starter loadout ticket
// together with live map restriction state and club choices for the valid registration page.
func (r *Room) PrepareEntry(userID int64, ticketHint, gender string) EntryRoomPreviewDTO {
	if gender != "m" && gender != "f" {
		gender = "f"
	}
	nowUnix := time.Now().Unix()
	ms := r.Sim.MatchSnapshot()

	r.entryMu.Lock()
	var ticket EntryRollTicket
	var found bool
	if userID > 0 {
		if tid, ok := r.userTickets[userID]; ok {
			if existing, exists := r.entryTickets[tid]; exists && existing.ExpiresAt > nowUnix {
				ticket = existing
				found = true
			}
		}
	}
	if !found && ticketHint != "" {
		if existing, exists := r.entryTickets[ticketHint]; exists && existing.ExpiresAt > nowUnix {
			if existing.UserID == 0 || existing.UserID == userID {
				ticket = existing
				found = true
			}
		}
	}
	if found {
		if ticket.Gender != gender {
			ticket.Gender = gender
			if gender == "m" {
				ticket.Body.Name = "男生校服"
			} else {
				ticket.Body.Name = "女生校服"
			}
			_ = ticket.Body.Compile()
			r.entryTickets[ticket.TicketID] = ticket
		}
	} else {
		rng := mrand.New(mrand.NewSource(time.Now().UnixNano() ^ userID*104729))
		ticket = RollEntryStarterLoadout(r.GameData, rng, r.ID, userID, gender, ms.RestrictStage, ms.Rules.AreaAdd)
		r.entryTickets[ticket.TicketID] = ticket
		if userID > 0 {
			r.userTickets[userID] = ticket.TicketID
		}
	}
	r.entryMu.Unlock()

	return EntryRoomPreviewDTO{
		Room:       r.Summary(),
		Ticket:     ticket,
		Maps:       r.Sim.MapsStatusSnapshot(),
		Clubs:      r.GameData.Clubs.Clubs,
		StoryLines: r.Sim.StoryOpeningLines(),
	}
}

func clampEntryDeclText(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if s == "" || maxRunes <= 0 {
		return ""
	}
	rs := []rune(s)
	if len(rs) > maxRunes {
		return string(rs[:maxRunes])
	}
	return s
}

// SetEntryDeclarations stores/updates the player's motto, kill message, and last word on an active entry ticket.
func (r *Room) SetEntryDeclarations(userID int64, ticketID string, motto, killMsg, lastWord *string) (EntryRollTicket, bool) {
	if ticketID == "" {
		return EntryRollTicket{}, false
	}
	r.entryMu.Lock()
	defer r.entryMu.Unlock()
	tkt, ok := r.entryTickets[ticketID]
	if !ok {
		return EntryRollTicket{}, false
	}
	if tkt.UserID > 0 && userID > 0 && tkt.UserID != userID {
		return EntryRollTicket{}, false
	}
	if motto != nil {
		tkt.Motto = clampEntryDeclText(*motto, 80)
	}
	if killMsg != nil {
		tkt.KillMsg = clampEntryDeclText(*killMsg, 80)
	}
	if lastWord != nil {
		tkt.LastWord = clampEntryDeclText(*lastWord, 80)
	}
	r.entryTickets[ticketID] = tkt
	return tkt, true
}

// ClearEntryTickets removes unconsumed pre-roll tickets (e.g. on match reset).
func (r *Room) ClearEntryTickets() {
	r.entryMu.Lock()
	r.entryTickets = make(map[string]EntryRollTicket)
	r.userTickets = make(map[int64]string)
	r.entryMu.Unlock()
}

// JoinOrResume resumes a disconnected actor when sessionToken matches an active session in this room,
// or creates a fresh player actor and assigns a new sessionToken.
func (r *Room) JoinOrResume(sessionToken string, userID int64, name, avatar string, clubID int) (*Subscriber, bool) {
	return r.JoinOrResumeWithEntry(sessionToken, userID, name, avatar, clubID, "", 0)
}

// JoinOrResumeWithEntry validates & consumes an optional EntryRollTicket + chosen open spawn map
// on initial player entry, or resumes an active disconnected/AFK session seamlessly.
func (r *Room) JoinOrResumeWithEntry(sessionToken string, userID int64, name, avatar string, clubID int, ticketID string, spawnMapID int) (*Subscriber, bool) {
	if sessionToken != "" {
		r.subMu.Lock()
		actorID, exists := r.sessions[sessionToken]
		var prevSub *Subscriber
		if exists && r.Sim.HasActor(actorID) {
			prevSub = r.subs[actorID]
			sub := &Subscriber{
				ActorID:      actorID,
				SessionToken: sessionToken,
				Out:          make(chan protocol.WorldSnapshot, 4),
				Logs:         make(chan protocol.LogEventPayload, 16),
				Closed:       make(chan struct{}),
			}
			r.subs[actorID] = sub
			r.subMu.Unlock()

			if prevSub != nil {
				prevSub.closeSignal()
			}
			r.Sim.MarkPlayerReconnected(actorID)
			return sub, true
		}
		if exists {
			delete(r.sessions, sessionToken)
			delete(r.actorSession, actorID)
		}
		r.subMu.Unlock()
	}

	var ticketPtr *EntryRollTicket
	if ticketID != "" || userID > 0 {
		r.entryMu.Lock()
		lookupID := ticketID
		if lookupID == "" && userID > 0 {
			lookupID = r.userTickets[userID]
		}
		if lookupID != "" {
			if tkt, ok := r.entryTickets[lookupID]; ok && tkt.ExpiresAt > time.Now().Unix() {
				if tkt.UserID == 0 || userID == 0 || tkt.UserID == userID {
					cp := tkt
					ticketPtr = &cp
					delete(r.entryTickets, lookupID)
					if tkt.UserID > 0 {
						delete(r.userTickets, tkt.UserID)
					}
				}
			}
		}
		r.entryMu.Unlock()
	}

	actorID := r.Sim.AddPlayerWithEntrySpec(userID, name, avatar, clubID, ticketPtr, spawnMapID)
	tok := r.newSessionToken()
	r.Sim.SetPlayerSessionToken(actorID, tok)
	sub := &Subscriber{
		ActorID:      actorID,
		SessionToken: tok,
		Out:          make(chan protocol.WorldSnapshot, 4),
		Logs:         make(chan protocol.LogEventPayload, 16),
		Closed:       make(chan struct{}),
	}
	r.subMu.Lock()
	r.subs[actorID] = sub
	r.sessions[tok] = actorID
	r.actorSession[actorID] = tok
	r.subMu.Unlock()
	return sub, false
}

// Disconnect detaches a dropped WebSocket client while keeping its actor alive for DisconnectGraceSec.
func (r *Room) Disconnect(sub *Subscriber) {
	if sub == nil {
		return
	}
	r.subMu.Lock()
	cur, ok := r.subs[sub.ActorID]
	if !ok || cur != sub {
		// Superseded by a newer reconnected subscriber; do not mark disconnected.
		r.subMu.Unlock()
		return
	}
	delete(r.subs, sub.ActorID)
	r.subMu.Unlock()
	sub.closeSignal()
	r.Sim.MarkPlayerDisconnected(sub.ActorID)
}

// DetachToLobby moves a connected player into AFK state in the lobby with a 15-minute execution timer.
func (r *Room) DetachToLobby(sub *Subscriber) {
	if sub == nil {
		return
	}
	r.subMu.Lock()
	cur, ok := r.subs[sub.ActorID]
	if !ok || cur != sub {
		r.subMu.Unlock()
		return
	}
	delete(r.subs, sub.ActorID)
	r.subMu.Unlock()
	sub.closeSignal()
	r.Sim.MarkPlayerAwayInLobby(sub.ActorID)
}

// SessionStatus returns the live actor & match status for a session token in this room.
func (r *Room) SessionStatus(sessionToken string) SessionStatusInfo {
	if sessionToken == "" {
		return SessionStatusInfo{Active: false}
	}
	r.subMu.RLock()
	actorID, ok := r.sessions[sessionToken]
	r.subMu.RUnlock()
	if !ok {
		return SessionStatusInfo{Active: false}
	}
	st, found := r.Sim.GetPlayerSessionStatus(actorID)
	if !found {
		return SessionStatusInfo{Active: false}
	}
	st.RoomID = r.ID
	st.RoomName = r.Name
	return st
}

// LeaveByToken removes a player associated with sessionToken directly (e.g. forfeiting from the lobby).
func (r *Room) LeaveByToken(sessionToken string) bool {
	if sessionToken == "" {
		return false
	}
	r.subMu.Lock()
	actorID, ok := r.sessions[sessionToken]
	if !ok {
		r.subMu.Unlock()
		return false
	}
	sub := r.subs[actorID]
	delete(r.subs, actorID)
	delete(r.sessions, sessionToken)
	delete(r.actorSession, actorID)
	r.subMu.Unlock()
	if sub != nil {
		sub.closeSignal()
	}
	has := r.Sim.HasActor(actorID)
	r.Sim.RemovePlayer(actorID)
	return has
}

// Leave explicitly removes a player and invalidates their reconnect session token.
func (r *Room) Leave(sub *Subscriber) {
	if sub == nil {
		return
	}
	r.subMu.Lock()
	if cur, ok := r.subs[sub.ActorID]; ok && cur == sub {
		delete(r.subs, sub.ActorID)
	}
	if tok, ok := r.actorSession[sub.ActorID]; ok {
		delete(r.sessions, tok)
		delete(r.actorSession, sub.ActorID)
	}
	r.subMu.Unlock()
	sub.closeSignal()
	r.Sim.RemovePlayer(sub.ActorID)
}

// Run executes the 30Hz simulation loop until ctx is cancelled.
func (r *Room) Run(ctx context.Context) {
	ticker := time.NewTicker(TickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.Step()
		}
	}
}

// Step advances simulation state by one tick (1/30s) and fan-outs per-viewer AOI snapshots.
func (r *Room) Step() {
	tickNum := r.tick.Add(1)
	r.Sim.Step(tickNum)
	r.CheckAndSettle()

	if expired := r.Sim.DrainExpiredActors(); len(expired) > 0 {
		r.subMu.Lock()
		for _, aid := range expired {
			if tok, ok := r.actorSession[aid]; ok {
				delete(r.sessions, tok)
				delete(r.actorSession, aid)
			}
			delete(r.subs, aid)
		}
		r.subMu.Unlock()
	}

	r.subMu.RLock()
	subs := make([]*Subscriber, 0, len(r.subs))
	for _, s := range r.subs {
		subs = append(subs, s)
	}
	r.subMu.RUnlock()

	for _, sub := range subs {
		snap, logs, ok := r.Sim.BuildSnapshotFor(tickNum, sub.ActorID)
		if !ok {
			continue
		}
		for _, lg := range logs {
			select {
			case sub.Logs <- lg:
			default:
			}
		}
		// Drop oldest unread snapshot if client temporarily stalls so 30Hz loop never blocks.
		select {
		case sub.Out <- snap:
		default:
			select {
			case <-sub.Out:
			default:
			}
			select {
			case sub.Out <- snap:
			default:
			}
		}
	}
}
