import { ref } from 'vue';
import { apiSessionLeave, apiSessionStatus } from './api';

export interface ActiveBattleSession {
  roomId: string;
  roomName: string;
  sessionToken: string;
  playerName: string;
  avatar: string;
  clubId: number;
  awayInLobby: boolean;
  alive: boolean;
  mapName?: string;
  matchPhase?: string;
  disconnectLeftSec: number;
}

const ACTIVE_SESSION_KEY = 'dts2d_active_battle_session';

function loadStoredSession(): ActiveBattleSession | null {
  try {
    const raw = sessionStorage.getItem(ACTIVE_SESSION_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as ActiveBattleSession;
    if (!parsed?.roomId || !parsed?.sessionToken) return null;
    return parsed;
  } catch {
    return null;
  }
}

export const activeSession = ref<ActiveBattleSession | null>(loadStoredSession());

export function saveActiveSession(next: ActiveBattleSession): void {
  activeSession.value = { ...next };
  try {
    sessionStorage.setItem(ACTIVE_SESSION_KEY, JSON.stringify(activeSession.value));
    if (next.roomId && next.sessionToken) {
      sessionStorage.setItem(`dts2d_sess_${next.roomId}`, next.sessionToken);
    }
  } catch {
    // Ignore storage quota errors
  }
}

export function clearActiveSession(roomId?: string): void {
  const rid = roomId || activeSession.value?.roomId;
  activeSession.value = null;
  try {
    sessionStorage.removeItem(ACTIVE_SESSION_KEY);
    if (rid) {
      sessionStorage.removeItem(`dts2d_sess_${rid}`);
    }
  } catch {
    // Ignore storage quota errors
  }
}

export async function refreshActiveSession(): Promise<ActiveBattleSession | null> {
  const cur = activeSession.value || loadStoredSession();
  if (!cur) return null;
  try {
    const st = await apiSessionStatus(cur.roomId, cur.sessionToken);
    if (!st.active || !st.alive || st.matchPhase === 'ended') {
      clearActiveSession(cur.roomId);
      return null;
    }
    const updated: ActiveBattleSession = {
      ...cur,
      roomName: st.roomName || cur.roomName,
      playerName: st.actorName || cur.playerName,
      awayInLobby: st.awayInLobby,
      alive: st.alive,
      mapName: st.mapName || cur.mapName,
      matchPhase: st.matchPhase || cur.matchPhase,
      disconnectLeftSec: Math.max(0, Math.round(st.disconnectLeftSec || 0)),
    };
    saveActiveSession(updated);
    return updated;
  } catch {
    return activeSession.value;
  }
}

export async function forfeitActiveSession(): Promise<void> {
  const cur = activeSession.value || loadStoredSession();
  if (cur) {
    try {
      await apiSessionLeave(cur.roomId, cur.sessionToken);
    } catch {
      // Ignore network errors while clearing local session
    }
  }
  clearActiveSession(cur?.roomId);
}

export function formatAfkCountdown(sec: number): string {
  const s = Math.max(0, Math.floor(sec || 0));
  const mm = String(Math.floor(s / 60)).padStart(2, '0');
  const ss = String(s % 60).padStart(2, '0');
  return `${mm}:${ss}`;
}
