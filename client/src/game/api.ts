import type {
  AdminCatalogItemEntry,
  AdminOverview,
  AuthUser,
  CatalogHealthReport,
  ClubInfoSummary,
  DevLootRebalanceRequest,
  DevLootRebalanceResult,
  DevMapDetail,
  DevMapItemSpawn,
  DevMapSpatial,
  DevMapSummary,
  DevNpcDef,
  EntryRoomPreviewResponse,
  ItemSpec,
  ItemTemplate,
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

export function apiAdminCatalogHealth(token: string): Promise<{ health: CatalogHealthReport }> {
  return requestJSON('/api/admin/catalog/health', {}, token);
}

export function apiAdminCatalogItems(
  token: string,
  params: { q?: string; category?: string; behavior?: string; deprecatedOnly?: boolean; limit?: number; offset?: number } = {},
): Promise<{ total: number; offset: number; limit: number; items: AdminCatalogItemEntry[] }> {
  const qs = new URLSearchParams();
  if (params.q) qs.set('q', params.q);
  if (params.category) qs.set('category', params.category);
  if (params.behavior) qs.set('behavior', params.behavior);
  if (params.deprecatedOnly) qs.set('deprecatedOnly', '1');
  if (params.limit !== undefined) qs.set('limit', String(params.limit));
  if (params.offset !== undefined) qs.set('offset', String(params.offset));
  return requestJSON(`/api/admin/catalog/items?${qs.toString()}`, {}, token);
}

export function apiAdminCatalogValidate(
  token: string,
): Promise<{ ok: boolean; health?: CatalogHealthReport; error?: string }> {
  return requestJSON('/api/admin/catalog/validate', { method: 'POST' }, token);
}

export function apiAdminCatalogReload(
  token: string,
): Promise<{ reloaded: boolean; health: CatalogHealthReport }> {
  return requestJSON('/api/admin/catalog/reload', { method: 'POST' }, token);
}

export function apiAdminRoomActors(
  token: string,
  roomId: string,
): Promise<{
  roomId: string;
  mode: string;
  actors: Array<{
    actorId: number;
    userId: number;
    name: string;
    alive: boolean;
    mapId: number;
    mapName: string;
    clubId: number;
    weaponName: string;
    weaponTemplateId?: string;
  }>;
}> {
  return requestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}/actors`, {}, token);
}

export function apiAdminRoomGrantItem(
  token: string,
  roomId: string,
  body: {
    actorId?: number;
    templateId: string;
    effect?: number;
    stack?: number;
    flags?: string[];
    allowQuick?: boolean;
  },
): Promise<{ granted: ItemSpec; delivery: string }> {
  return requestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}/grant-item`, {
    method: 'POST',
    body: JSON.stringify(body),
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

// --- Developer Studio APIs (/api/dev/*) ---

export function apiDevListMaps(token: string): Promise<{ maps: DevMapSummary[] }> {
  return requestJSON('/api/dev/maps', {}, token);
}

export function apiDevGetMap(token: string, mapId: number, branchIdx = 0): Promise<DevMapDetail> {
  return requestJSON(`/api/dev/maps/${mapId}?branch=${branchIdx}`, {}, token);
}

export function apiDevSaveMapSpatial(
  token: string,
  mapId: number,
  branchIdx: number,
  spatial: DevMapSpatial,
): Promise<{ saved: boolean; hasCustomSpatial: boolean; effectiveSpatial: DevMapSpatial }> {
  return requestJSON(`/api/dev/maps/${mapId}/spatial`, {
    method: 'PUT',
    body: JSON.stringify({ branchIdx, spatial }),
  }, token);
}

export function apiDevApplyMapPreset(
  token: string,
  mapId: number,
  branchIdx: number,
  clear = false,
): Promise<{ saved: boolean; hasCustomSpatial: boolean; effectiveSpatial: DevMapSpatial }> {
  return requestJSON(`/api/dev/maps/${mapId}/spatial/apply-preset`, {
    method: 'POST',
    body: JSON.stringify({ branchIdx, clear }),
  }, token);
}

export function apiDevSaveMapSpawns(
  token: string,
  mapId: number,
  payload: {
    branchIdx: number;
    itemSpawns: Array<{
      areaStage: number;
      count: number;
      spawnTier: string;
      templateId: string;
      flags?: string[];
      effect?: number;
      stack?: number;
    }>;
    npcSpawns?: Record<number, number>;
  },
): Promise<{ saved: boolean; resolvedSpawns: DevMapItemSpawn[]; npcSpawns: Record<string, number> }> {
  return requestJSON(`/api/dev/maps/${mapId}/spawns`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  }, token);
}

export function apiDevRebalanceMapLoot(
  token: string,
  mapId: number,
  payload: DevLootRebalanceRequest,
): Promise<DevLootRebalanceResult> {
  return requestJSON(`/api/dev/maps/${mapId}/rebalance-loot`, {
    method: 'POST',
    body: JSON.stringify(payload),
  }, token);
}

export function apiDevListNpcs(
  token: string,
  params: { q?: string; tier?: string } = {},
): Promise<{ npcs: DevNpcDef[]; total: number }> {
  const qs = new URLSearchParams();
  if (params.q) qs.set('q', params.q);
  if (params.tier) qs.set('tier', params.tier);
  const qStr = qs.toString();
  return requestJSON(`/api/dev/npcs${qStr ? `?${qStr}` : ''}`, {}, token);
}

export function apiDevCreateNpc(
  token: string,
  npc: Omit<DevNpcDef, 'id'> & { id?: number },
): Promise<{ npc: DevNpcDef; saved: boolean }> {
  return requestJSON('/api/dev/npcs', {
    method: 'POST',
    body: JSON.stringify(npc),
  }, token);
}

export function apiDevUpdateNpc(
  token: string,
  npcId: number,
  npc: DevNpcDef,
): Promise<{ npc: DevNpcDef; saved: boolean }> {
  return requestJSON(`/api/dev/npcs/${npcId}`, {
    method: 'PUT',
    body: JSON.stringify(npc),
  }, token);
}

export function apiDevDeleteNpc(token: string, npcId: number): Promise<{ deleted: number }> {
  return requestJSON(`/api/dev/npcs/${npcId}`, { method: 'DELETE' }, token);
}

export function apiDevCreateItem(
  token: string,
  tmpl: Partial<ItemTemplate> & { name: string; kind: string; effect: number; stack: number },
): Promise<{ template: ItemTemplate; category: string; saved: boolean }> {
  return requestJSON('/api/dev/items', {
    method: 'POST',
    body: JSON.stringify(tmpl),
  }, token);
}

export function apiDevUpdateItem(
  token: string,
  templateId: string,
  tmpl: ItemTemplate,
): Promise<{ template: ItemTemplate; category: string; saved: boolean }> {
  return requestJSON(`/api/dev/items/${encodeURIComponent(templateId)}`, {
    method: 'PUT',
    body: JSON.stringify(tmpl),
  }, token);
}

export function apiDevDeleteItem(
  token: string,
  templateId: string,
  force = false,
): Promise<{ deleted: string }> {
  return requestJSON(
    `/api/dev/items/${encodeURIComponent(templateId)}${force ? '?force=true' : ''}`,
    { method: 'DELETE' },
    token,
  );
}
