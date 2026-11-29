<template>
  <div class="mx-auto max-w-[980px] space-y-4">
    <!-- Classic index.htm 2-Column Top Grid -->
    <div class="flex flex-wrap justify-center items-start gap-4">
      <!-- Left Game World Summary Table -->
      <table class="dts-table text-left" style="width: 470px; max-width: 100%;">
        <tbody>
          <tr>
            <td class="b1" colspan="2">
              <span class="clan">{{ overview?.version || 'PHPDTS-2D v0.2.0-beta.2' }}</span> ·
              <span class="yellow">11区 2D 实时战术模式</span>
              <span v-if="primaryRoom" class="evergreen ml-1">[{{ primaryRoom.id }}]</span>
            </td>
          </tr>
          <tr>
            <td class="b2" style="width: 135px;">服务器时间</td>
            <td class="b3 clan">{{ serverClockStr }}</td>
          </tr>
          <tr>
            <td class="b2">默认房间状态</td>
            <td class="b3">
              <template v-if="primaryRoom">
                <span class="yellow b">{{ phaseLabel(primaryRoom) }}</span>
                <span class="grey ml-2">({{ primaryRoom.weatherName }} · 下一禁 {{ Math.max(0, Math.ceil(primaryRoom.nextRestrictSec)) }}s)</span>
              </template>
              <span v-else class="grey">读取中…</span>
            </td>
          </tr>
          <tr>
            <td class="b2">禁区与地图</td>
            <td class="b3">
              初始 <span class="yellow">2</span> 禁 / 每禁 <span class="yellow">+3</span> 区 / 3禁强封 ·
              当前已禁 <span class="red">{{ primaryRoom?.restrictedCount ?? 2 }}</span> / {{ primaryRoom?.totalMaps ?? 11 }} 区
            </td>
          </tr>
          <tr>
            <td class="b2">参加 / 生存 / 死亡</td>
            <td class="b3">
              活跃房间 <span class="yellow">{{ overview?.rooms.length ?? 0 }}</span> 间 ·
              默认房存活 <span class="lime">{{ primaryRoom?.alivePlayers ?? 0 }}</span> 人 ·
              全服在线 <span class="clan">{{ overview?.onlinePlayers ?? 0 }}</span> 人
            </td>
          </tr>
          <tr>
            <td class="b2">近期结算档案</td>
            <td class="b3">
              <template v-if="latestMatch">
                <span class="linen">{{ latestMatchSummary.roomName || latestMatch.roomId }}</span>
                <span class="yellow ml-2">{{ latestMatchSummary.winnerName ? `胜者: ${latestMatchSummary.winnerName}` : latestMatch.endingType }}</span>
              </template>
              <span v-else class="grey">尚无已结算战局记录</span>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Right Account Login / Control Box -->
      <table class="dts-table text-left" style="width: 360px; max-width: 100%;">
        <tbody>
          <tr>
            <td class="b1" colspan="2">
              {{ user ? `参展者控制台 (${user.displayName})` : '参展者登录' }}
            </td>
          </tr>

          <template v-if="!user">
            <tr>
              <td class="b2" style="width: 90px;">账号名</td>
              <td class="b3">
                <input
                  v-model="usernameInput"
                  type="text"
                  size="20"
                  maxlength="24"
                  placeholder="username"
                  @keyup.enter="submitLogin"
                />
              </td>
            </tr>
            <tr>
              <td class="b2">密码</td>
              <td class="b3">
                <input
                  v-model="passwordInput"
                  type="password"
                  size="20"
                  maxlength="32"
                  placeholder="••••••"
                  @keyup.enter="submitLogin"
                />
              </td>
            </tr>
            <tr>
              <td class="b3 text-center" colspan="2" style="padding: 8px;">
                <div class="flex justify-center gap-2">
                  <button type="button" class="dts-classic-btn" :disabled="authBusy" @click="submitLogin">
                    {{ authBusy ? '登录中…' : '登录游戏' }}
                  </button>
                  <button type="button" class="dts-classic-btn" @click="go('/register')">
                    账号注册
                  </button>
                  <button type="button" class="dts-classic-btn evergreen" @click="go('/entry')">
                    游客入场
                  </button>
                </div>
              </td>
            </tr>
          </template>

          <template v-else>
            <tr>
              <td class="b2" style="width: 100px;">身份 / 头像</td>
              <td class="b3">
                <div class="flex items-center justify-center gap-2">
                  <img :src="`/img/${user.avatar}`" alt="avatar" class="w-8 h-8 object-cover border border-[#555]" />
                  <span>{{ user.displayName }}</span>
                  <span :class="user.role === 'admin' ? 'yellow b' : 'evergreen'">
                    [{{ user.role === 'admin' ? '管理员' : '参展者' }}]
                  </span>
                </div>
              </td>
            </tr>
            <tr>
              <td class="b2">账号名</td>
              <td class="b3 clan">{{ user.username }}</td>
            </tr>
            <tr>
              <td class="b3 text-center" colspan="2" style="padding: 8px;">
                <div class="flex flex-wrap justify-center gap-2">
                  <button
                    v-if="activeSession"
                    type="button"
                    class="b_button bc_black lime b"
                    @click="$emit('resume-game')"
                  >
                    &gt;&gt; 回到游戏 [{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}]
                  </button>
                  <button v-else type="button" class="b_button bc_black lime b" @click="go('/entry')">
                    &gt;&gt; 参加游戏 (整备入场)
                  </button>
                  <button type="button" class="dts-classic-btn" @click="go('/profile')">账号资料</button>
                  <button v-if="user.role === 'admin'" type="button" class="dts-classic-btn yellow" @click="go('/admin')">
                    管理后台
                  </button>
                  <button type="button" class="dts-classic-btn red" @click="$emit('logout')">退出登录</button>
                </div>
              </td>
            </tr>
          </template>

          <tr v-if="authError">
            <td class="b3 text-center red" colspan="2">{{ authError }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Active Battle Resume Card (when AFK in lobby) -->
    <table v-if="activeSession" class="dts-table w-full max-w-[846px] text-left">
      <tbody>
        <tr>
          <td class="b1 text-left">
            <span class="lime b">正在进行的战局（大厅挂机中）</span>
            <span class="yellow ml-2">15 分钟未返回将触发挂机离线斩杀</span>
          </td>
        </tr>
        <tr>
          <td class="b3 text-left" style="padding: 8px 12px;">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="text-xs leading-relaxed">
                房间：<b class="evergreen">{{ activeSession.roomName }}</b>
                <span class="mx-2 text-slate-500">|</span>
                角色：<b class="clan">{{ activeSession.playerName }}</b>
                <span class="mx-2 text-slate-500">|</span>
                位置：<b class="text-slate-200">{{ activeSession.mapName || '战场中' }}</b>
                <span class="mx-2 text-slate-500">|</span>
                挂机剩余：<b class="yellow font-mono">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</b>
              </div>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="dts-classic-btn !border-[#98fb98] !text-[#98fb98] b"
                  @click="$emit('resume-game')"
                >
                  &gt;&gt; 回到游戏
                </button>
                <button type="button" class="dts-classic-btn red" @click="$emit('forfeit-game')">
                  放弃本局
                </button>
              </div>
            </div>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Admin Notice Box -->
    <table class="dts-table w-full max-w-[846px] text-left">
      <tbody>
        <tr>
          <td class="b1 text-left">站长公告 &amp; 系统信息</td>
        </tr>
        <tr>
          <td class="b3 text-left leading-relaxed" style="padding: 8px 12px;">
            <span class="yellow">[公告]</span>
            <span class="evergreen ml-1.5">{{ overview?.adminNotice || '加载公告中...' }}</span>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Room Management Table -->
    <table class="dts-table w-full max-w-[846px]">
      <thead>
        <tr>
          <td class="b1" colspan="6">
            <div class="flex flex-wrap items-center justify-between gap-2 px-1">
              <span>游戏房间列表（当前开放 {{ overview?.rooms.length ?? 0 }} 个独立房间）</span>
              <div class="flex flex-wrap items-center gap-2 font-normal">
                <input
                  v-if="user"
                  v-model="newRoomName"
                  type="text"
                  maxlength="32"
                  placeholder="新房间名称"
                  class="w-40"
                />
                <button
                  v-if="user"
                  type="button"
                  class="dts-classic-btn"
                  :disabled="createBusy"
                  @click="createNewRoom"
                >
                  {{ createBusy ? '创建中…' : '+ 创建新房间' }}
                </button>
                <button type="button" class="dts-classic-btn" @click="refreshLobby">刷新列表</button>
              </div>
            </div>
          </td>
        </tr>
        <tr>
          <td class="b2" style="width: 100px;">房间编号</td>
          <td class="b2">房间名称 / 房主</td>
          <td class="b2" style="width: 140px;">阶段 / 天气</td>
          <td class="b2" style="width: 90px;">禁区进度</td>
          <td class="b2" style="width: 110px;">存活 / 在线</td>
          <td class="b2" style="width: 130px;">操作</td>
        </tr>
      </thead>
      <tbody>
        <tr v-if="!(overview?.rooms?.length)">
          <td class="b3 grey py-4" colspan="6">正在等待房管模块同步房间列表…</td>
        </tr>
          <tr v-for="rm in overview?.rooms ?? []" :key="rm.id">
          <td class="b3 yellow b">{{ rm.id }}</td>
          <td class="b3 text-left">
            <span class="evergreen b">{{ rm.name }}</span>
            <span
              class="ml-1 px-1 py-0.2 text-[10px] border"
              :class="rm.mode === 'demo' ? 'border-amber-500/70 text-amber-300' : 'border-emerald-500/60 text-[#98fb98]'"
            >{{ rm.mode === 'demo' ? '沙盒Demo' : '正式10分禁' }}</span>
            <span class="grey text-[11px] ml-1">(房主: {{ rm.createdBy }})</span>
          </td>
          <td class="b3">
            <span :class="rm.phase === 'ended' ? 'red b' : (rm.phase === 'combo' ? 'yellow b' : 'clan b')">
              {{ phaseLabel(rm) }}
            </span>
            <div class="grey text-[11px]">{{ rm.weatherName }} · {{ Math.max(0, Math.ceil(rm.nextRestrictSec)) }}s</div>
          </td>
          <td class="b3 font-mono">{{ rm.restrictedCount }}/{{ rm.totalMaps }}</td>
          <td class="b3 font-mono">
            <span class="lime">{{ rm.alivePlayers }}</span>/{{ rm.validPlayers }}
            <span class="grey">({{ rm.onlineSubscribers }}在线)</span>
          </td>
          <td class="b3">
            <button
              v-if="activeSession && activeSession.roomId === rm.id"
              type="button"
              class="dts-classic-btn !border-[#98fb98] !text-[#98fb98] b"
              @click="$emit('resume-game')"
            >
              &gt;&gt; 回到游戏
            </button>
            <button v-else type="button" class="dts-classic-btn evergreen b" @click="selectEntryRoom(rm)">
              {{ rm.phase === 'ended' ? '等待重开/入场' : '&gt;&gt; 整备入场' }}
            </button>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="roomError" class="red text-xs">{{ roomError }}</div>

    <!-- Classic Newcomer Hint Line -->
    <div class="pt-1">
      <span class="evergreen text-[15px] b">
        新手玩家或初次游玩玩家，建议先阅读
        <a href="/help/intro" class="yellow underline" @click.prevent="go('/help/intro')">游戏帮助 &amp; 2D 操作指南</a>
        ！
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { apiCreateRoom, apiLobbyOverview, apiLogin } from '../game/api';
import { formatAfkCountdown, type ActiveBattleSession } from '../game/session';
import type { AuthUser, LobbyOverview, RoomSummary } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

const props = defineProps<{
  token: string;
  user: AuthUser | null;
  playerName: string;
  avatar: string;
  clubId: number;
  activeSession?: ActiveBattleSession | null;
}>();

const emit = defineEmits<{
  (e: 'auth-success', token: string, user: AuthUser): void;
  (e: 'logout'): void;
  (e: 'select-entry-room', roomId: string): void;
  (e: 'resume-game'): void;
  (e: 'forfeit-game'): void;
}>();

const overview = ref<LobbyOverview | null>(null);
const usernameInput = ref('');
const passwordInput = ref('');
const authBusy = ref(false);
const authError = ref('');

const newRoomName = ref('');
const createBusy = ref(false);
const roomError = ref('');

const nowTs = ref(Date.now());
let pollTimer: number | null = null;
let clockTimer: number | null = null;

const primaryRoom = computed(() => overview.value?.rooms?.[0] ?? null);
const latestMatch = computed(() => overview.value?.recentMatches?.[0] ?? null);
const latestMatchSummary = computed(() => {
  if (!latestMatch.value?.summaryJson) return {};
  try {
    return JSON.parse(latestMatch.value.summaryJson);
  } catch {
    return {};
  }
});

const serverClockStr = computed(() => {
  const d = new Date(nowTs.value);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
});

function go(target: AppRoutePath): void {
  navigateTo(target);
}

function phaseLabel(rm: RoomSummary): string {
  if (rm.phase === 'ended') return '已结束';
  if (rm.phase === 'combo') return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 连斗`;
  return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 正常`;
}

async function refreshLobby(): Promise<void> {
  try {
    overview.value = await apiLobbyOverview();
  } catch {
    // Keep existing overview snapshot if temporary fetch fails
  }
}

async function submitLogin(): Promise<void> {
  authError.value = '';
  if (!usernameInput.value.trim() || !passwordInput.value) {
    authError.value = '请输入用户名和密码';
    return;
  }
  authBusy.value = true;
  try {
    const res = await apiLogin({
      username: usernameInput.value.trim(),
      password: passwordInput.value,
    });
    passwordInput.value = '';
    emit('auth-success', res.token, res.user);
  } catch (e: any) {
    authError.value = e?.message || '登录失败';
  } finally {
    authBusy.value = false;
  }
}

async function createNewRoom(): Promise<void> {
  if (!props.token) return;
  roomError.value = '';
  createBusy.value = true;
  try {
    await apiCreateRoom(props.token, { name: newRoomName.value.trim(), mode: 'quick' });
    newRoomName.value = '';
    await refreshLobby();
  } catch (e: any) {
    roomError.value = e?.message || '新建房间失败';
  } finally {
    createBusy.value = false;
  }
}

function selectEntryRoom(rm: RoomSummary): void {
  emit('select-entry-room', rm.id);
}

onMounted(() => {
  void refreshLobby();
  pollTimer = window.setInterval(refreshLobby, 5000);
  clockTimer = window.setInterval(() => {
    nowTs.value = Date.now();
  }, 1000);
});

onBeforeUnmount(() => {
  if (pollTimer !== null) clearInterval(pollTimer);
  if (clockTimer !== null) clearInterval(clockTimer);
});
</script>
