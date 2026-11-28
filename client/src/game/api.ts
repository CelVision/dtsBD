import type {
  AdminOverview,
  AuthUser,
  ClubInfoSummary,
  EntryRoomPreviewResponse,
  LobbyOverview,
  RoomSummary,
  SessionStatusResponse,
} from './types';

async function requestJSON<T>(url: string, opts: RequestInit = {}, token?: string): Promise<T> {
  const headers = new Headers(opts.headers);
  if (opts.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }
  const resp = await fetch(url, { ...opts, headers });
  const text = await resp.text();
  let parsed: any = {};
  if (text) {
    try {
      parsed = JSON.parse(text);
    } catch {
      parsed = {};
    }
  }
  if (!resp.ok) {
    throw new Error(parsed?.error || `HTTP ${resp.status}`);
  }
  return parsed as T;
}

export function apiRegister(body: {
  username: string;
  password: string;
  displayName?: string;
  avatar?: string;
}): Promise<{ token: string; user: AuthUser }> {
  return requestJSON('/api/auth/register', { method: 'POST', body: JSON.stringify(body) });
}

export function apiLogin(body: {
  username: string;
  password: string;
}): Promise<{ token: string; user: AuthUser }> {
  return requestJSON('/api/auth/login', { method: 'POST', body: JSON.stringify(body) });
}

export function apiMe(token: string): Promise<{ user: AuthUser }> {
  return requestJSON('/api/auth/me', {}, token);
}

export function apiUpdateProfile(
  token: string,
  body: { displayName: string; avatar: string },
): Promise<{ user: AuthUser }> {
  return requestJSON('/api/auth/profile', { method: 'POST', body: JSON.stringify(body) }, token);
}

export function apiLobbyOverview(): Promise<LobbyOverview> {
  return requestJSON('/api/lobby/overview');
}

export function apiClubs(): Promise<{ clubs: ClubInfoSummary[] }> {
  return requestJSON('/api/config/clubs');
}

export function apiCreateRoom(
  token: string,
  body: { name: string; mode?: string },
): Promise<{ room: RoomSummary }> {
  return requestJSON('/api/rooms', { method: 'POST', body: JSON.stringify(body) }, token);
}

export function apiPrepareEntry(
  roomId: string,
  body: {
    ticketId?: string;
    gender?: string;
    motto?: string;
    killMsg?: string;
    lastWord?: string;
  },
  token?: string,
): Promise<EntryRoomPreviewResponse> {
  return requestJSON(
    `/api/rooms/${encodeURIComponent(roomId)}/entry-prepare`,
    { method: 'POST', body: JSON.stringify(body) },
    token,
  );
}

export function apiAdminOverview(token: string): Promise<AdminOverview> {
  return requestJSON('/api/admin/overview', {}, token);
}

export function apiAdminSetNotice(token: string, text: string): Promise<{ adminNotice: string }> {
  return requestJSON('/api/admin/notice', { method: 'POST', body: JSON.stringify({ text }) }, token);
}

export function apiAdminAdvanceRoom(token: string, roomId: string): Promise<{ room: RoomSummary }> {
  return requestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}/advance`, { method: 'POST' }, token);
}

export function apiAdminResetRoom(token: string, roomId: string): Promise<{ room: RoomSummary }> {
  return requestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}/reset`, { method: 'POST' }, token);
}

export function apiAdminDeleteRoom(token: string, roomId: string): Promise<{ deleted: string }> {
  return requestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}`, { method: 'DELETE' }, token);
}

export function apiAdminSetUserRole(
  token: string,
  userId: number,
  role: 'admin' | 'player',
): Promise<{ user: AuthUser }> {
  return requestJSON(`/api/admin/users/${userId}/role`, {
    method: 'POST',
    body: JSON.stringify({ role }),
  }, token);
}

export function apiSessionStatus(roomId: string, sessionToken: string): Promise<SessionStatusResponse> {
  const qs = new URLSearchParams({ roomId, sessionToken });
  return requestJSON(`/api/session/status?${qs.toString()}`);
}

export function apiSessionLeave(roomId: string, sessionToken: string): Promise<{ left: boolean }> {
  return requestJSON('/api/session/leave', {
    method: 'POST',
    body: JSON.stringify({ roomId, sessionToken }),
  });
}
