<template>
  <!-- Full-viewport 2D real-time battlefield -->
  <GameArena
    v-if="currentPath === '/game'"
    :room-id="activeRoomId"
    :room-name="activeRoomName"
    :player-name="activePlayerName"
    :avatar="activeAvatar"
    :club-id="activeClubId"
    :ticket-id="activeTicketId"
    :spawn-map-id="activeSpawnMapId"
    :motto="activeMotto"
    :kill-msg="activeKillMsg"
    :last-word="activeLastWord"
    :token="token"
    @session-ready="onSessionReady"
    @detach-lobby="onDetachToLobby"
    @exit-lobby="onExitLobby"
    @re-entry="onOpenEntry(activeRoomId)"
  />

  <!-- Classic PHPDTS App Shell (Top Title, Navigation Bar, Main Page, Classic Footer) -->
  <AppShell
    v-else
    :path="currentPath"
    :user="user"
    :active-session="activeSession"
    @resume-game="onResumeGame"
  >
    <LobbyView
      v-if="currentPath === '/'"
      :token="token"
      :user="user"
      :player-name="activePlayerName"
      :avatar="activeAvatar"
      :club-id="activeClubId"
      :active-session="activeSession"
      @auth-success="onAuthSuccess"
      @logout="onLogout"
      @select-entry-room="onOpenEntry"
      @resume-game="onResumeGame"
      @forfeit-game="onForfeitGame"
    />

    <EntryView
      v-else-if="currentPath === '/entry'"
      :token="token"
      :user="user"
      :initial-room-id="activeRoomId"
      :initial-name="activePlayerName"
      :initial-avatar="activeAvatar"
      :initial-club-id="activeClubId"
      :active-session="activeSession"
      @enter-room="onEnterRoom"
      @resume-game="onResumeGame"
      @forfeit-game="onForfeitGame"
    />

    <RegisterView
      v-else-if="currentPath === '/register'"
      @auth-success="onAuthSuccess"
    />

    <ProfileView
      v-else-if="currentPath === '/profile'"
      :token="token"
      :user="user"
      @auth-success="onAuthSuccess"
    />

    <AdminConsole
      v-else-if="currentPath === '/admin'"
      :token="token"
      :user="user"
    />

    <DevStudioView
      v-else-if="currentPath === '/dev'"
      :token="token"
      :user="user"
    />

    <StatusPagesView
      v-else-if="currentPath === '/map'"
      mode="map"
    />
    <StatusPagesView
      v-else-if="currentPath === '/news'"
      mode="news"
    />
    <StatusPagesView
      v-else-if="currentPath === '/alive'"
      mode="alive"
    />
    <StatusPagesView
      v-else-if="currentPath === '/winner'"
      mode="winner"
    />
    <StatusPagesView
      v-else-if="currentPath === '/rank'"
      mode="rank"
    />
    <StatusPagesView
      v-else-if="currentPath === '/messages'"
      mode="messages"
    />

    <HelpView
      v-else-if="currentPath === '/help/intro'"
      section="intro"
    />
    <HelpView
      v-else-if="currentPath === '/help/mix'"
      section="mix"
    />
    <HelpView
      v-else-if="currentPath === '/help/map'"
      section="map"
    />
    <HelpView
      v-else-if="currentPath === '/help/npc'"
      section="npc"
    />
    <HelpView
      v-else-if="currentPath === '/help/items'"
      section="items"
    />
    <HelpView
      v-else-if="currentPath === '/help/calculator'"
      section="calculator"
    />

    <ExtraView
      v-else-if="currentPath === '/vnworld'"
      mode="vnworld"
    />
    <ExtraView
      v-else-if="currentPath === '/record'"
      mode="record"
    />
  </AppShell>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import AdminConsole from './components/AdminConsole.vue';
import AppShell from './components/AppShell.vue';
import GameArena from './components/GameArena.vue';
import LobbyView from './components/LobbyView.vue';
import { apiMe } from './game/api';
import {
  activeSession,
  clearActiveSession,
  forfeitActiveSession,
  refreshActiveSession,
  saveActiveSession,
} from './game/session';
import type { AuthUser } from './game/types';
import { currentPath, navigateTo } from './router';
import EntryView from './views/EntryView.vue';
import DevStudioView from './views/DevStudioView.vue';
import ExtraView from './views/ExtraView.vue';
import HelpView from './views/HelpView.vue';
import ProfileView from './views/ProfileView.vue';
import RegisterView from './views/RegisterView.vue';
import StatusPagesView from './views/StatusPagesView.vue';

const TOKEN_STORAGE_KEY = 'dts2d_auth_token';

const token = ref<string>(localStorage.getItem(TOKEN_STORAGE_KEY) || '');
const user = ref<AuthUser | null>(null);

const activeRoomId = ref('room-1');
const activeRoomName = ref('1号快速房 · 无月之影');
const activePlayerName = ref('常磐参战者');
const activeAvatar = ref('f_0.gif');
const activeClubId = ref(2);
const activeTicketId = ref('');
const activeSpawnMapId = ref(0);
const activeMotto = ref('');
const activeKillMsg = ref('');
const activeLastWord = ref('');

let sessionPollTimer: number | null = null;
let sessionTickTimer: number | null = null;

function onAuthSuccess(newToken: string, newUser: AuthUser): void {
  token.value = newToken;
  user.value = newUser;
  activePlayerName.value = newUser.displayName || newUser.username;
  activeAvatar.value = newUser.avatar || 'f_0.gif';
  localStorage.setItem(TOKEN_STORAGE_KEY, newToken);
}

function onLogout(): void {
  token.value = '';
  user.value = null;
  localStorage.removeItem(TOKEN_STORAGE_KEY);
  if (currentPath.value === '/admin' || currentPath.value === '/profile' || currentPath.value === '/messages') {
    navigateTo('/');
  }
}

function onSessionReady(payload: {
  roomId: string;
  roomName: string;
  sessionToken: string;
  playerName: string;
  avatar: string;
  clubId: number;
}): void {
  saveActiveSession({
    ...payload,
    awayInLobby: false,
    alive: true,
    disconnectLeftSec: 900,
  });
}

function onOpenEntry(roomId: string): void {
  if (roomId) {
    activeRoomId.value = roomId;
  }
  activeTicketId.value = '';
  activeSpawnMapId.value = 0;
  navigateTo('/entry');
}

function onEnterRoom(payload: {
  roomId: string;
  roomName: string;
  playerName: string;
  avatar: string;
  clubId: number;
  ticketId?: string;
  spawnMapId?: number;
  motto?: string;
  killMsg?: string;
  lastWord?: string;
}): void {
  if (activeSession.value && activeSession.value.roomId !== payload.roomId) {
    clearActiveSession(activeSession.value.roomId);
  }
  activeRoomId.value = payload.roomId;
  activeRoomName.value = payload.roomName;
  activePlayerName.value = payload.playerName;
  activeAvatar.value = payload.avatar;
  activeClubId.value = payload.clubId;
  activeTicketId.value = payload.ticketId || '';
  activeSpawnMapId.value = payload.spawnMapId || 0;
  activeMotto.value = payload.motto || '';
  activeKillMsg.value = payload.killMsg || '';
  activeLastWord.value = payload.lastWord || '';
  navigateTo('/game');
}

function onResumeGame(): void {
  const s = activeSession.value;
  if (!s) return;
  activeRoomId.value = s.roomId;
  activeRoomName.value = s.roomName;
  activePlayerName.value = s.playerName;
  activeAvatar.value = s.avatar;
  activeClubId.value = s.clubId;
  navigateTo('/game');
}

async function onDetachToLobby(payload?: {
  roomId: string;
  roomName: string;
  sessionToken: string;
  playerName: string;
  avatar: string;
  clubId: number;
  mapName?: string;
}): Promise<void> {
  if (payload?.sessionToken) {
    saveActiveSession({
      roomId: payload.roomId,
      roomName: payload.roomName,
      sessionToken: payload.sessionToken,
      playerName: payload.playerName,
      avatar: payload.avatar,
      clubId: payload.clubId,
      mapName: payload.mapName,
      awayInLobby: true,
      alive: true,
      disconnectLeftSec: 900,
    });
  }
  navigateTo('/');
  await refreshActiveSession();
}

function onExitLobby(): void {
  clearActiveSession();
  navigateTo('/');
}

async function onForfeitGame(): Promise<void> {
  await forfeitActiveSession();
}

watch(
  () => currentPath.value,
  (nextPath) => {
    if (nextPath !== '/game' && activeSession.value) {
      void refreshActiveSession();
    }
  },
);

onMounted(async () => {
  if (activeSession.value) {
    void refreshActiveSession();
  }
  sessionPollTimer = window.setInterval(() => {
    if (currentPath.value !== '/game' && activeSession.value) {
      void refreshActiveSession();
    }
  }, 5000);
  sessionTickTimer = window.setInterval(() => {
    if (currentPath.value !== '/game' && activeSession.value?.awayInLobby && activeSession.value.disconnectLeftSec > 0) {
      activeSession.value.disconnectLeftSec -= 1;
    }
  }, 1000);

  if (!token.value) return;
  try {
    const res = await apiMe(token.value);
    user.value = res.user;
    activePlayerName.value = res.user.displayName || res.user.username;
    activeAvatar.value = res.user.avatar || 'f_0.gif';
  } catch {
    onLogout();
  }
});

onBeforeUnmount(() => {
  if (sessionPollTimer !== null) clearInterval(sessionPollTimer);
  if (sessionTickTimer !== null) clearInterval(sessionTickTimer);
});
</script>
