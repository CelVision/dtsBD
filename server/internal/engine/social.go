package engine

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"dts2d/internal/protocol"
)

const (
	MaxTeamSize      = 5
	TeamCreateSPCost = 50
	TeamJoinSPCost   = 20
	MaxChatRunes     = 120
)

func areTeammates(a, b *Actor) bool {
	return a != nil && b != nil && !a.IsBot && !b.IsBot && a.TeamID != "" && a.TeamID == b.TeamID
}

// SendChat delivers a public ("public") or team-only ("team") chat message to human players.
func (w *SimWorld) SendChat(id uint64, scope, rawText string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	text := strings.TrimSpace(rawText)
	if text == "" {
		return
	}
	runes := []rune(text)
	if len(runes) > MaxChatRunes {
		text = string(runes[:MaxChatRunes])
	}

	if scope == "team" {
		if a.TeamID == "" {
			w.pushLog(id, "system", "你尚未加入任何队伍，无法发送队内消息。")
			return
		}
		ev := protocol.LogEventPayload{
			Channel: "chat_team",
			Sender:  a.Name,
			TeamID:  a.TeamID,
			Text:    text,
		}
		for _, other := range w.actors {
			if !other.IsBot && other.TeamID == a.TeamID {
				w.logs[other.ID] = append(w.logs[other.ID], ev)
			}
		}
		return
	}

	ev := protocol.LogEventPayload{
		Channel: "chat_public",
		Sender:  a.Name,
		TeamID:  a.TeamID,
		Text:    text,
	}
	for _, other := range w.actors {
		if !other.IsBot {
			w.logs[other.ID] = append(w.logs[other.ID], ev)
		}
	}
}

// CreateTeam creates a password-protected squad (blocked once 2禁+ combo phase begins).
func (w *SimWorld) CreateTeam(id uint64, rawName, rawPass string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	if w.Match.IsEnded() || w.Match.Phase == MatchPhaseCombo {
		w.pushLog(id, "system", "连斗阶段（2禁+）禁止新建队伍。")
		return
	}
	if a.TeamID != "" {
		w.pushLog(id, "system", fmt.Sprintf("你已经加入了队伍「%s」，请先退出后再建队。", a.TeamID))
		return
	}
	name := strings.TrimSpace(rawName)
	pass := strings.TrimSpace(rawPass)
	if name == "" || pass == "" {
		w.pushLog(id, "system", "队伍名和密码不能为空。")
		return
	}
	if utf8.RuneCountInString(name) > 20 || utf8.RuneCountInString(pass) > 20 {
		w.pushLog(id, "system", "队伍名或密码长度不能超过 20 字符。")
		return
	}
	if a.SP < TeamCreateSPCost {
		w.pushLog(id, "system", fmt.Sprintf("体力不足 %d，无法创建队伍。", TeamCreateSPCost))
		return
	}
	if w.Match.Teams == nil {
		w.Match.Teams = make(map[string]string)
	}
	if _, exists := w.Match.Teams[name]; exists {
		w.pushLog(id, "system", fmt.Sprintf("队伍「%s」已存在，请更换队伍名或选择加入。", name))
		return
	}

	a.SP -= TeamCreateSPCost
	a.TeamID = name
	w.Match.Teams[name] = pass
	w.pushLog(id, "system", fmt.Sprintf("消耗 %d 体力创建了队伍「%s」。", TeamCreateSPCost, name))
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【组队】%s 创建了队伍「%s」。", a.Name, name))
}

// JoinTeam joins an existing squad using matching password.
func (w *SimWorld) JoinTeam(id uint64, rawName, rawPass string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	if w.Match.IsEnded() || w.Match.Phase == MatchPhaseCombo {
		w.pushLog(id, "system", "连斗阶段（2禁+）禁止加入队伍。")
		return
	}
	if a.TeamID != "" {
		w.pushLog(id, "system", fmt.Sprintf("你已经加入了队伍「%s」，请先退出。", a.TeamID))
		return
	}
	name := strings.TrimSpace(rawName)
	pass := strings.TrimSpace(rawPass)
	if name == "" || pass == "" {
		w.pushLog(id, "system", "队伍名和密码不能为空。")
		return
	}
	if a.SP < TeamJoinSPCost {
		w.pushLog(id, "system", fmt.Sprintf("体力不足 %d，无法加入队伍。", TeamJoinSPCost))
		return
	}
	expectedPass, exists := w.Match.Teams[name]
	if !exists {
		w.pushLog(id, "system", fmt.Sprintf("队伍「%s」不存在。", name))
		return
	}
	if pass != expectedPass {
		w.pushLog(id, "system", fmt.Sprintf("密码错误，无法加入队伍「%s」。", name))
		return
	}
	members := 0
	for _, other := range w.actors {
		if !other.IsBot && other.TeamID == name {
			members++
		}
	}
	if members >= MaxTeamSize {
		w.pushLog(id, "system", fmt.Sprintf("队伍「%s」成员已满（上限 %d 人）。", name, MaxTeamSize))
		return
	}

	a.SP -= TeamJoinSPCost
	a.TeamID = name
	w.pushLog(id, "system", fmt.Sprintf("消耗 %d 体力加入了队伍「%s」。", TeamJoinSPCost, name))
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【组队】%s 加入了队伍「%s」。", a.Name, name))
}

// LeaveTeam leaves the player's current squad and disbands it if no members remain.
func (w *SimWorld) LeaveTeam(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	if a.TeamID == "" {
		w.pushLog(id, "system", "你当前不在任何队伍中。")
		return
	}
	oldTeam := a.TeamID
	a.TeamID = ""
	w.cleanupEmptyTeamLocked(oldTeam)
	w.pushLog(id, "system", fmt.Sprintf("已退出队伍「%s」。", oldTeam))
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【组队】%s 退出了队伍「%s」。", a.Name, oldTeam))
}

func (w *SimWorld) cleanupEmptyTeamLocked(teamID string) {
	if teamID == "" || w.Match.Teams == nil {
		return
	}
	for _, a := range w.actors {
		if !a.IsBot && a.TeamID == teamID {
			return
		}
	}
	delete(w.Match.Teams, teamID)
}
