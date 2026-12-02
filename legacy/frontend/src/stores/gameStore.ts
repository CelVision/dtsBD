import { defineStore } from 'pinia';
import { ref } from 'vue';
import type {
  GameChatMessage,
  GameChatPayload,
  GameEndPayload,
  GameSessionPayload,
  GameViewModelPayload,
  NewsItem,
  NewsPayload,
  PhpdtsV2Envelope,
} from '@contracts';
import { apiRequest, buildApiUrl, legacyUrl } from '@/api/http';

export const useGameStore = defineStore('game', () => {
  const loading = ref(true);
  const busy = ref(false);
  const error = ref<string | null>(null);

  const session = ref<GameSessionPayload | null>(null);
  const viewModel = ref<GameViewModelPayload | null>(null);
  const endState = ref<GameEndPayload | null>(null);
  const logLines = ref<string[]>([]);
  const latestEvent = ref<{ type: string; label: string } | null>(null);

  const chats = ref<GameChatMessage[]>([]);
  const miniNews = ref<NewsItem[]>([]);
  const emojis = ref<string[]>([]);
  const lastCid = ref(0);
  const chatNotice = ref<string | null>(null);

  const cooldownLeftMs = ref(0);
  const wsConnected = ref(false);
  const wsLatencyMs = ref<number | null>(null);

  let ws: WebSocket | null = null;
  let pingTimer: number | null = null;
  let cooldownTimer: number | null = null;
  let chatPollTimer: number | null = null;
  let reqSeq = 0;
  const pendingWsCmds = new Map<string, { resolve: () => void; reject: (e: Error) => void }>();

  const EVENT_LABELS: Record<string, string> = {
    'item.find': '发现道具',
    'item.get': '拾取道具',
    'item.use': '使用道具',
    'item.drop': '丢弃道具',
    'item.mix': '道具合成',
    'combat.info': '战斗动态',
    'combat.hit': '战斗交锋',
    'combat.kill': '击杀判定',
    'combat.dead': '阵亡通告',
    'player.move': '区域移动',
    'player.rest': '休养恢复',
    'player.search': '区域探索',
    'ui.warn': '行动警示',
    'ui.info': '系统讯息',
  };

  function isCooldownLogLine(line: string): boolean {
    const trimmed = line.trim();
    if (!trimmed) return true;
    return (
      /^行动冷却时间[：:]/.test(trimmed) ||
      /^冷却时间尚未结束[！!]?$/.test(trimmed) ||
      /^\d+(?:\.\d+)?秒$/.test(trimmed)
    );
  }

  function formatLatestEvent(events: PhpdtsV2Envelope['events'] | undefined): { type: string; label: string } | null {
    if (!Array.isArray(events) || events.length === 0) return null;
    const meaningful = events.filter((e) => e && e.type && e.type !== 'ui.timer');
    if (meaningful.length === 0) return null;
    const picked = meaningful[meaningful.length - 1]!;
    const mapped = EVENT_LABELS[picked.type] || picked.type;
    const p = picked.payload ?? {};
    const detail =
      typeof p.itm === 'string' && p.itm
        ? `${mapped} · ${p.itm}`
        : typeof p.target === 'string' && p.target
          ? `${mapped} · ${p.target}`
          : typeof p.plsName === 'string' && p.plsName
            ? `${mapped} · ${p.plsName}`
            : mapped;
    return { type: picked.type, label: detail };
  }

  function replaceLatestLogs(lines: string[]) {
    const filtered = (lines ?? []).map((l) => l.trim()).filter((l) => l !== '' && !isCooldownLogLine(l));
    logLines.value = filtered;
  }

  function applyEnvelope(env: PhpdtsV2Envelope) {
    if (env.viewModel) {
      const vm = env.viewModel as unknown as GameViewModelPayload;
      viewModel.value = vm;
      if (Array.isArray(vm.logs)) {
        replaceLatestLogs(vm.logs);
      }
      latestEvent.value = formatLatestEvent(env.events);
      const timerMs = vm.uiHints?.timerMs ?? (typeof env.ui?.timerMs === 'number' ? env.ui.timerMs : null);
      if (typeof timerMs === 'number' && timerMs > 0) {
        startCooldownTimer(timerMs);
      }
      if (vm.uiHints?.redirectUrl === 'end.php' || vm.world.gamestate === 0 || (vm.actor && vm.actor.hp <= 0)) {
        void loadEndSummary();
      }
    }
  }

  function startCooldownTimer(ms: number) {
    cooldownLeftMs.value = Math.max(0, ms);
    if (cooldownTimer !== null) {
      window.clearInterval(cooldownTimer);
      cooldownTimer = null;
    }
    if (cooldownLeftMs.value <= 0) return;
    const deadline = Date.now() + cooldownLeftMs.value;
    cooldownTimer = window.setInterval(() => {
      const rem = deadline - Date.now();
      if (rem <= 0) {
        cooldownLeftMs.value = 0;
        if (cooldownTimer !== null) {
          window.clearInterval(cooldownTimer);
          cooldownTimer = null;
        }
      } else {
        cooldownLeftMs.value = rem;
      }
    }, 100);
  }

  async function loadEndSummary() {
    try {
      endState.value = await apiRequest<GameEndPayload>('/api/v2/game/end');
    } catch {
      // Ignore if player row already cleaned
    }
  }

  function resolveWsUrl(wsToken: string): string {
    const custom = (import.meta.env.VITE_WS_BASE as string | undefined)?.replace(/\/+$/, '');
    if (custom) {
      return `${custom}?token=${encodeURIComponent(wsToken)}&protocol=phpdts.v2&no_html=1`;
    }
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    return `${proto}//${window.location.host}/ws?token=${encodeURIComponent(wsToken)}&protocol=phpdts.v2&no_html=1`;
  }

  function disconnectWs() {
    if (pingTimer !== null) {
      window.clearInterval(pingTimer);
      pingTimer = null;
    }
    if (ws) {
      try {
        ws.close();
      } catch {
        // Ignore close failure
      }
      ws = null;
    }
    wsConnected.value = false;
  }

  function connectWs(wsToken: string) {
    disconnectWs();
    if (!wsToken) return;
    try {
      const socket = new WebSocket(resolveWsUrl(wsToken));
      ws = socket;

      socket.onopen = () => {
        wsConnected.value = true;
        pingTimer = window.setInterval(() => {
          if (socket.readyState === WebSocket.OPEN) {
            socket.send(JSON.stringify({ type: 'ping', ts: Date.now() }));
          }
        }, 12000);
      };

      socket.onmessage = (ev) => {
        try {
          const msg = JSON.parse(String(ev.data));
          if (msg.type === 'pong' && typeof msg.ts === 'number') {
            wsLatencyMs.value = Math.max(0, Date.now() - msg.ts);
          } else if (msg.type === 'cmd_result') {
            const p = msg.reqId ? pendingWsCmds.get(String(msg.reqId)) : null;
            if (msg.reqId) pendingWsCmds.delete(String(msg.reqId));
            if (msg.ok && msg.envelope) {
              applyEnvelope(msg.envelope as PhpdtsV2Envelope);
              p?.resolve();
            } else {
              p?.reject(new Error(String(msg.error || 'WS command rejected')));
            }
          } else if (msg.type === 'pulse' && msg.pulse) {
            if (Array.isArray(msg.pulse.newLogs) && msg.pulse.newLogs.length > 0) {
              replaceLatestLogs(msg.pulse.newLogs);
              latestEvent.value = { type: 'world.pulse', label: '战局即时脉冲' };
            }
            if (msg.pulse.viewModel) {
              viewModel.value = msg.pulse.viewModel as GameViewModelPayload;
            }
            if (msg.pulse.isDead || msg.pulse.gamestate === 0) {
              void loadEndSummary();
            }
          } else if (msg.type === 'chat' && msg.chat) {
            const d = new Date((Number(msg.chat.time) || Math.floor(Date.now() / 1000)) * 1000);
            const pad = (n: number) => String(n).padStart(2, '0');
            const cType = String(msg.chat.type ?? '0');
            const CHAT_LABELS: Record<string, string> = {
              '0': '全员',
              '1': '队伍',
              '2': '剧情',
              '3': '遗言',
              '4': '公告',
              '5': '系统',
            };
            const recvStr = String(msg.chat.recv ?? '');
            const placeLabel =
              cType === '3' && recvStr
                ? viewModel.value?.world?.plsInfo?.places?.[recvStr] || recvStr
                : '';
            chats.value = [
              ...chats.value.slice(-119),
              {
                cid: Date.now(),
                type: cType,
                typeLabel: placeLabel || CHAT_LABELS[cType] || '全员',
                time: Number(msg.chat.time ?? 0),
                clock: `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`,
                send: String(msg.chat.send ?? ''),
                recv: recvStr,
                msg: String(msg.chat.msg ?? ''),
              },
            ];
          }
        } catch {
          // Ignore malformed frame
        }
      };

      socket.onclose = () => {
        wsConnected.value = false;
        if (pingTimer !== null) {
          window.clearInterval(pingTimer);
          pingTimer = null;
        }
      };
    } catch {
      wsConnected.value = false;
    }
  }

  async function initSession() {
    loading.value = true;
    error.value = null;
    endState.value = null;
    logLines.value = [];
    latestEvent.value = null;
    try {
      const sess = await apiRequest<GameSessionPayload>('/api/v2/game/session');
      session.value = sess;
      if (!sess.inGame) {
        loading.value = false;
        return;
      }

      if (sess.gamestate === 0) {
        await loadEndSummary();
        loading.value = false;
        return;
      }

      const initRes = await fetch(legacyUrl('/game.php?format=v2&no_html=1'), {
        credentials: 'include',
        headers: { Accept: 'application/json' },
      });
      if (!initRes.ok) {
        throw new Error(`初始化游戏状态失败 (${initRes.status})`);
      }
      const rawText = await initRes.text();
      let env: PhpdtsV2Envelope & { url?: string };
      try {
        env = JSON.parse(rawText) as PhpdtsV2Envelope & { url?: string };
      } catch {
        throw new Error('初始化游戏状态失败：服务端返回非 JSON 响应，请尝试重新登录或切换传统页。');
      }
      if (env.url === 'end.php') {
        await loadEndSummary();
        loading.value = false;
        return;
      }
      applyEnvelope(env);

      await fetchChat(true);

      if (sess.wsAlive && sess.wsToken) {
        connectWs(sess.wsToken);
      }

      if (chatPollTimer !== null) {
        window.clearInterval(chatPollTimer);
      }
      chatPollTimer = window.setInterval(() => {
        if (!wsConnected.value) {
          void fetchChat(false);
        }
      }, 10000);
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err);
    } finally {
      loading.value = false;
    }
  }

  async function sendCommand(params: Record<string, string | number>) {
    if (busy.value) return;
    busy.value = true;
    error.value = null;
    const stringParams: Record<string, string> = {};
    for (const [k, v] of Object.entries(params)) {
      stringParams[k] = String(v);
    }

    try {
      if (wsConnected.value && ws && ws.readyState === WebSocket.OPEN) {
        const reqId = `req_${++reqSeq}`;
        try {
          await new Promise<void>((resolve, reject) => {
            const timeout = window.setTimeout(() => {
              pendingWsCmds.delete(reqId);
              reject(new Error('WS timeout'));
            }, 5000);
            pendingWsCmds.set(reqId, {
              resolve: () => {
                window.clearTimeout(timeout);
                resolve();
              },
              reject: (e) => {
                window.clearTimeout(timeout);
                reject(e);
              },
            });
            ws!.send(JSON.stringify({ type: 'cmd', reqId, params: stringParams }));
          });
          return;
        } catch {
          // Fall back cleanly to HTTP command.php if WS execution fails or times out
        }
      }

      const form = new URLSearchParams(stringParams);
      const t0 = Date.now();
      const res = await fetch(legacyUrl('/command.php?format=v2&no_html=1'), {
        method: 'POST',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/x-www-form-urlencoded; charset=UTF-8',
          Accept: 'application/json',
        },
        body: form.toString(),
      });
      wsLatencyMs.value = Math.max(1, Date.now() - t0);
      const text = await res.text();
      let parsed: unknown = null;
      try {
        parsed = JSON.parse(text);
      } catch {
        throw new Error('指令响应非 JSON，可能登录态已失效或触发全局拦截。');
      }
      const asAny = parsed as { url?: string } & PhpdtsV2Envelope;
      if (asAny.url === 'end.php') {
        await loadEndSummary();
        return;
      }
      applyEnvelope(asAny);
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err);
    } finally {
      busy.value = false;
    }
  }

  async function fetchChat(reset = false) {
    try {
      const targetLast = reset ? 0 : lastCid.value;
      const res = await apiRequest<GameChatPayload>(buildApiUrl(`/api/v2/game/chat?lastcid=${targetLast}`));
      emojis.value = res.emojis ?? [];
      if (reset) {
        chats.value = res.chats ?? [];
      } else if (res.chats && res.chats.length > 0) {
        const existingIds = new Set(chats.value.map((c) => c.cid));
        const added = res.chats.filter((c) => !existingIds.has(c.cid));
        if (added.length > 0) {
          chats.value = [...chats.value, ...added].slice(-120);
        }
      }
      if (res.lastcid > lastCid.value) {
        lastCid.value = res.lastcid;
      }
      chatNotice.value = res.notice;
    } catch {
      // Ignore transient chat poll errors
    }
  }

  async function fetchMiniNews() {
    try {
      const roomParam = session.value?.roomId !== undefined ? `&roomId=${session.value.roomId}` : '';
      const res = await apiRequest<NewsPayload>(buildApiUrl(`/api/v2/lobby/news?mode=last${roomParam}`));
      miniNews.value = res.items ?? [];
    } catch {
      // Ignore transient mini news poll errors
    }
  }

  async function sendChat(chattype: number, chatmsg: string) {
    const trimmed = chatmsg.trim();
    if (!trimmed) return;
    if (wsConnected.value && ws && ws.readyState === WebSocket.OPEN && !trimmed.startsWith('/')) {
      ws.send(JSON.stringify({ type: 'chat', chattype, chatmsg: trimmed }));
      return;
    }
    const res = await apiRequest<GameChatPayload>('/api/v2/game/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ chattype, chatmsg: trimmed, lastcid: lastCid.value }),
    });
    if (res.chats && res.chats.length > 0) {
      const existingIds = new Set(chats.value.map((c) => c.cid));
      chats.value = [...chats.value, ...res.chats.filter((c) => !existingIds.has(c.cid))].slice(-120);
    }
    if (res.lastcid > lastCid.value) {
      lastCid.value = res.lastcid;
    }
    chatNotice.value = res.notice;
  }

  function cleanup() {
    disconnectWs();
    if (cooldownTimer !== null) {
      window.clearInterval(cooldownTimer);
      cooldownTimer = null;
    }
    if (chatPollTimer !== null) {
      window.clearInterval(chatPollTimer);
      chatPollTimer = null;
    }
  }

  return {
    loading,
    busy,
    error,
    session,
    viewModel,
    endState,
    logLines,
    latestEvent,
    chats,
    miniNews,
    emojis,
    chatNotice,
    cooldownLeftMs,
    wsConnected,
    wsLatencyMs,
    initSession,
    sendCommand,
    fetchChat,
    fetchMiniNews,
    sendChat,
    loadEndSummary,
    cleanup,
  };
});
