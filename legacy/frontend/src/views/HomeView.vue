<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { RouterLink, useRouter } from 'vue-router';
import type { LobbyStatePayload } from '@contracts';
import { apiRequest, legacyUrl } from '@/api/http';
import { useAuthStore } from '@/stores/authStore';

const authStore = useAuthStore();
const router = useRouter();

const loading = ref(true);
const state = ref<LobbyStatePayload | null>(null);
const actionError = ref<string | null>(null);
const actionInfo = ref<string | null>(null);

const loginUser = ref('');
const loginPass = ref('');
const loginBusy = ref(false);

const newRoomMode = ref<number>(1);
const roomBusy = ref(false);

const localOffsetSec = ref(0);
const nowTick = ref(Math.floor(Date.now() / 1000));
let timerHandle: number | null = null;

async function fetchLobbyState() {
  try {
    const res = await apiRequest<LobbyStatePayload>('/api/v2/lobby/state');
    state.value = res;
    localOffsetSec.value = res.serverTime - Math.floor(Date.now() / 1000);
    const modeKeys = Object.keys(res.roomModes || {});
    if (modeKeys.length > 0 && !res.roomModes[String(newRoomMode.value)]) {
      newRoomMode.value = Number(modeKeys[0]);
    }
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  await authStore.ensureSession();
  await fetchLobbyState();
  timerHandle = window.setInterval(() => {
    nowTick.value = Math.floor(Date.now() / 1000) + localOffsetSec.value;
  }, 1000);
});

onUnmounted(() => {
  if (timerHandle !== null) {
    window.clearInterval(timerHandle);
  }
});

const serverClockStr = computed(() => {
  const d = new Date(nowTick.value * 1000);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
});

const countdownStr = computed(() => {
  if (!state.value) return '';
  let target = 0;
  if (state.value.gamestate === 0 && state.value.starttime > 0) {
    target = state.value.starttime;
  } else if (state.value.gamestate > 0 && (state.value.areatime ?? 0) > 0) {
    target = state.value.areatime ?? 0;
  }
  const diff = target - nowTick.value;
  if (diff <= 0) return '即将触发 / 已就绪';
  const m = Math.floor(diff / 60);
  const s = diff % 60;
  return `${m}分${String(s).padStart(2, '0')}秒`;
});

async function handleLogin() {
  actionError.value = null;
  actionInfo.value = null;
  if (!loginUser.value.trim() || !loginPass.value) {
    actionError.value = '请输入用户名和密码';
    return;
  }
  loginBusy.value = true;
  try {
    await authStore.login(loginUser.value.trim(), loginPass.value);
    loginPass.value = '';
    actionInfo.value = '登录成功！';
    await fetchLobbyState();
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : String(err);
  } finally {
    loginBusy.value = false;
  }
}

async function handleLogout() {
  await authStore.logout();
  actionInfo.value = '已退出当前账号';
  await fetchLobbyState();
}

async function createRoom() {
  roomBusy.value = true;
  actionError.value = null;
  actionInfo.value = null;
  try {
    const res = await apiRequest<{ roomId: number; modeLabel: string }>('/api/v2/rooms', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mode: newRoomMode.value }),
    });
    actionInfo.value = `成功创建 #${res.roomId} 号房间 (${res.modeLabel})`;
    await authStore.fetchMe();
    await fetchLobbyState();
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : String(err);
  } finally {
    roomBusy.value = false;
  }
}

async function roomAction(roomId: number, op: 'join' | 'leave' | 'close') {
  roomBusy.value = true;
  actionError.value = null;
  actionInfo.value = null;
  try {
    await apiRequest(`/api/v2/rooms/${roomId}/${op}`, { method: 'POST' });
    actionInfo.value =
      op === 'join' ? `已加入 #${roomId} 号房间` : op === 'leave' ? `已离开 #${roomId} 号房间` : `已关闭 #${roomId} 号房间`;
    await authStore.fetchMe();
    await fetchLobbyState();
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : String(err);
  } finally {
    roomBusy.value = false;
  }
}
</script>

<template>
  <div class="mx-auto max-w-[980px] space-y-4">
    <div v-if="loading" class="yellow py-6">正在读取战场大厅状态…</div>

    <template v-else-if="state">
      <!-- Authentic index.htm 2-Column Top Grid -->
      <div class="flex flex-wrap justify-center items-start gap-4">
        <!-- Left Game World Summary Table -->
        <table class="dts-table text-left" style="width: 470px;">
          <tbody>
            <tr>
              <td class="b1" colspan="2">
                第 <span class="yellow">{{ state.gamenum }}</span> 回合 ·
                <span class="clan">{{ state.roomModeLabel || '标准战场' }}</span>
                <span v-if="state.currentRoomId > 0" class="lime ml-1">[#{{ state.currentRoomId }}号房间]</span>
              </td>
            </tr>
            <tr>
              <td class="b2" style="width: 135px;">服务器时间</td>
              <td class="b3 clan">{{ serverClockStr }}</td>
            </tr>
            <tr>
              <td class="b2">游戏当前状态</td>
              <td class="b3">
                <span class="yellow b">{{ state.stateLabel }}</span>
                <span v-if="state.gamestate === 0" class="grey ml-2">(距离开始: {{ countdownStr }})</span>
                <span v-else-if="(state.areatime ?? 0) > 0" class="grey ml-2">(下回禁区: {{ countdownStr }})</span>
              </td>
            </tr>
            <tr>
              <td class="b2">禁区进度</td>
              <td class="b3">
                已禁 <span class="red">{{ state.areanum ?? 0 }}</span> 区 /
                每次增加 <span class="yellow">{{ state.areaadd ?? 1 }}</span> 区
                <span v-if="state.hack" class="lime ml-2">[禁区已解除]</span>
              </td>
            </tr>
            <tr>
              <td class="b2">参加 / 生存 / 死亡</td>
              <td class="b3">
                激活 <span class="yellow">{{ state.validnum }}</span> 人 ·
                生存 <span class="lime">{{ state.alivenum }}</span> 人 ·
                死亡 <span class="red">{{ state.deathnum }}</span> 人
              </td>
            </tr>
            <tr>
              <td class="b2">本局最高伤害者</td>
              <td class="b3">
                <template v-if="state.hplayer">
                  <RouterLink :to="`/user/${encodeURIComponent(state.hplayer)}`" class="yellow">
                    {{ state.hplayer }}
                  </RouterLink>
                  <span class="grey ml-1">({{ state.hdamage ?? 0 }})</span>
                </template>
                <span v-else class="grey">暂无记录</span>
              </td>
            </tr>
            <tr>
              <td class="b2">上局结局 / 优胜者</td>
              <td class="b3">
                <span class="linen">{{ state.winmodeLabel || '-' }}</span>
                <span v-if="state.winner" class="yellow ml-2">优胜: {{ state.winner }}</span>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Right Account Login / Control Box -->
        <table class="dts-table text-left" style="width: 360px;">
          <tbody>
            <tr>
              <td class="b1" colspan="2">
                {{ authStore.isLoggedIn ? `参展者控制台 (${authStore.user?.username})` : '参展者登录' }}
              </td>
            </tr>

            <template v-if="!authStore.isLoggedIn">
              <tr>
                <td class="b2" style="width: 90px;">账号名</td>
                <td class="b3">
                  <input
                    v-model="loginUser"
                    type="text"
                    size="20"
                    maxlength="15"
                    @keyup.enter="handleLogin"
                  />
                </td>
              </tr>
              <tr>
                <td class="b2">密码</td>
                <td class="b3">
                  <input
                    v-model="loginPass"
                    type="password"
                    size="20"
                    maxlength="24"
                    @keyup.enter="handleLogin"
                  />
                </td>
              </tr>
              <tr>
                <td class="b3 text-center" colspan="2" style="padding: 8px;">
                  <button type="button" class="dts-classic-btn mr-2" :disabled="loginBusy" @click="handleLogin">
                    {{ loginBusy ? '登录中…' : '登录游戏' }}
                  </button>
                  <button type="button" class="dts-classic-btn" @click="router.push('/register')">
                    账号注册
                  </button>
                </td>
              </tr>
            </template>

            <template v-else>
              <tr>
                <td class="b2" style="width: 100px;">账号状态</td>
                <td class="b3">
                  积分 <span class="clan">{{ authStore.user?.credits }}</span> ·
                  切糕 <span class="gold">{{ authStore.user?.credits2 }}</span> ·
                  胜率 <span class="lime">{{ authStore.user?.winrate }}%</span>
                </td>
              </tr>
              <tr>
                <td class="b2">当前所在</td>
                <td class="b3">
                  <span v-if="state.currentRoomId > 0" class="yellow">#{{ state.currentRoomId }} 号房间</span>
                  <span v-else class="evergreen">公共大厅</span>
                  <span v-if="state.inActiveGame" class="lime ml-2">[角色已激活]</span>
                </td>
              </tr>
              <tr>
                <td class="b3 text-center" colspan="2" style="padding: 8px;">
                  <div class="flex flex-wrap justify-center gap-2">
                    <template v-if="state.inActiveGame">
                      <RouterLink to="/game" class="b_button bc_black yellow b">
                        &gt;&gt; 进入游戏 (现代端)
                      </RouterLink>
                      <a :href="legacyUrl('/game.php')" class="dts-classic-btn grey">
                        传统页
                      </a>
                    </template>
                    <button v-else type="button" class="b_button bc_black lime b" @click="router.push('/entry')">
                      &gt;&gt; 参加游戏 (入场)
                    </button>
                    <button type="button" class="dts-classic-btn" @click="router.push('/profile')">账号资料</button>
                    <button type="button" class="dts-classic-btn" @click="router.push('/messages')">
                      站内信
                      <span v-if="(state.unreadMessages ?? 0) > 0" class="yellow">({{ state.unreadMessages }})</span>
                    </button>
                    <button type="button" class="dts-classic-btn" @click="handleLogout">退出登录</button>
                  </div>
                </td>
              </tr>
            </template>

            <tr v-if="actionError || actionInfo">
              <td class="b3 text-center" colspan="2">
                <div v-if="actionError" class="red">{{ actionError }}</div>
                <div v-if="actionInfo" class="lime">{{ actionInfo }}</div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Admin / System Notices matching index.htm -->
      <table v-if="state.adminmsg || state.systemmsg" class="dts-table w-full max-w-[846px] text-left">
        <tbody>
          <tr><td class="b1 text-left">站长公告 &amp; 系统信息</td></tr>
          <tr>
            <td class="b3 leading-relaxed" style="padding: 8px 12px;">
              <!-- eslint-disable-next-line vue/no-v-html -->
              <div v-if="state.adminmsg" class="mb-2" v-html="state.adminmsg"></div>
              <!-- eslint-disable-next-line vue/no-v-html -->
              <div v-if="state.systemmsg" class="yellow" v-html="state.systemmsg"></div>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Authentic roomlist.htm Room Management Panel -->
      <table class="dts-table w-full max-w-[846px]">
        <thead>
          <tr>
            <td class="b1" colspan="6">
              <div class="flex flex-wrap items-center justify-between gap-2 px-1">
                <span>游戏房间列表（当前开放 {{ state.rooms.length }} / {{ state.maxRooms }} 个房间）</span>
                <div v-if="authStore.isLoggedIn && state.currentRoomId === 0" class="flex items-center gap-2 font-normal">
                  <select v-model.number="newRoomMode">
                    <option v-for="(label, modeId) in state.roomModes" :key="modeId" :value="Number(modeId)">
                      {{ label }}
                    </option>
                  </select>
                  <button
                    type="button"
                    class="dts-classic-btn"
                    :disabled="roomBusy || !state.canCreateRoom"
                    @click="createRoom"
                  >
                    + 创建新房间
                  </button>
                </div>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2" style="width: 70px;">房间号</td>
            <td class="b2">房主</td>
            <td class="b2" style="width: 110px;">房间模式</td>
            <td class="b2" style="width: 100px;">当前状态</td>
            <td class="b2" style="width: 140px;">人数 (存活/激活/房内)</td>
            <td class="b2" style="width: 180px;">操作</td>
          </tr>
        </thead>
        <tbody>
          <tr v-if="state.rooms.length === 0">
            <td class="b3 grey py-4" colspan="6">暂无开启的自建房间，您当前正处于主大厅视野。</td>
          </tr>
          <tr v-for="room in state.rooms" :key="room.id">
            <td class="b3 yellow b">#{{ room.id }}</td>
            <td class="b3">{{ room.owner || '无' }}</td>
            <td class="b3 clan">{{ room.modeLabel }}</td>
            <td class="b3">{{ room.stateLabel }}</td>
            <td class="b3">{{ room.alivenum }} / {{ room.validnum }} / {{ room.nums }}</td>
            <td class="b3">
              <div class="flex justify-center gap-1">
                <button
                  v-if="room.canJoin"
                  type="button"
                  class="dts-classic-btn"
                  :disabled="roomBusy"
                  @click="roomAction(room.id, 'join')"
                >
                  加入房间
                </button>
                <button
                  v-if="room.canLeave"
                  type="button"
                  class="dts-classic-btn"
                  :disabled="roomBusy"
                  @click="roomAction(room.id, 'leave')"
                >
                  离开房间
                </button>
                <button
                  v-if="room.canClose"
                  type="button"
                  class="dts-classic-btn"
                  :disabled="roomBusy"
                  @click="roomAction(room.id, 'close')"
                >
                  解散房间
                </button>
                <span v-if="!room.canJoin && !room.canLeave && !room.canClose" class="grey">-</span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>
