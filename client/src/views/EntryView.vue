<template>
  <div class="mx-auto max-w-[860px] space-y-4">
    <div class="subtitle">入场整备（选择战场房间、头像与社团专精）</div>

    <div
      v-if="activeSession"
      class="p-3 bg-[#102219] border border-[#98fb98]/80 flex flex-wrap items-center justify-between gap-3 text-left"
    >
      <div class="text-xs leading-relaxed">
        <span class="lime font-bold">当前你在「{{ activeSession.roomName }}」仍有活跃挂机角色</span>
        <span class="slate-300 ml-2">
          ({{ activeSession.playerName }} · {{ activeSession.mapName || '战场内' }} · 挂机斩杀倒计时
          <b class="text-amber-300 font-mono">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</b>)
        </span>
      </div>
      <div class="flex items-center gap-2">
        <button type="button" class="dts-classic-btn !border-[#98fb98] !text-[#98fb98] font-bold" @click="$emit('resume-game')">
          &gt;&gt; 回到游戏
        </button>
        <button type="button" class="dts-classic-btn red" @click="$emit('forfeit-game')">
          放弃该角色
        </button>
      </div>
    </div>

    <table class="dts-table w-full">
      <tbody>
        <tr>
          <td class="b1" colspan="2">参与者出战设置</td>
        </tr>
        <tr>
          <td class="b2" style="width: 150px;">目标战场房间</td>
          <td class="b3 text-left">
            <div class="flex flex-wrap items-center gap-2">
              <select v-model="selectedRoomId" class="min-w-[260px]">
                <option v-for="rm in rooms" :key="rm.id" :value="rm.id">
                  [{{ rm.id }}] {{ rm.name }} ({{ rm.restrictStage }}/{{ rm.maxRestrictStages }}禁 · {{ rm.alivePlayers }}/{{ rm.validPlayers }}存活)
                </option>
              </select>
              <button type="button" class="dts-classic-btn" @click="loadRooms">刷新房间</button>
            </div>
          </td>
        </tr>
        <tr>
          <td class="b2">参战显示昵称</td>
          <td class="b3 text-left">
            <input v-model="playerNameInput" type="text" maxlength="20" class="w-60" placeholder="林无月" />
          </td>
        </tr>
        <tr>
          <td class="b2">参战立绘头像</td>
          <td class="b3 text-left space-y-2">
            <div class="flex items-center gap-3">
              <img :src="`/img/${selectedAvatar}`" alt="selected" class="w-12 h-12 object-cover border border-[#98fb98]" />
              <span class="evergreen b">{{ selectedAvatar }}</span>
            </div>
            <div class="grid grid-cols-8 sm:grid-cols-16 gap-1 max-h-36 overflow-y-auto p-1.5 bg-[#0e0e0e] border border-[#333]">
              <button
                v-for="av in avatarPool"
                :key="av"
                type="button"
                @click="selectedAvatar = av"
                class="p-0.5 border cursor-pointer bg-[#111]"
                :class="selectedAvatar === av ? 'border-[#98fb98] ring-1 ring-[#98fb98]' : 'border-[#333] opacity-75 hover:opacity-100'"
              >
                <img :src="`/img/${av}`" :alt="av" class="w-full aspect-square object-cover" />
              </button>
            </div>
          </td>
        </tr>
        <tr>
          <td class="b2">初始六系社团</td>
          <td class="b3 text-left">
            <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-2 py-1">
              <button
                v-for="c in clubs"
                :key="c.id"
                type="button"
                @click="selectedClubId = c.id"
                class="dts-classic-btn text-left p-2"
                :class="selectedClubId === c.id ? '!border-[#98fb98] !text-[#98fb98]' : ''"
              >
                <div class="font-bold">{{ c.primaryWeaponKey }} · {{ c.name }}</div>
                <div class="text-[11px] grey mt-0.5">位移: {{ c.mobility.name }} / 主动: {{ c.active.name }}</div>
              </button>
            </div>
          </td>
        </tr>
        <tr>
          <td class="b3 text-center" colspan="2" style="padding: 12px;">
            <div class="flex justify-center gap-3">
              <button type="button" class="b_button bc_black lime b" @click="confirmEnter">
                &gt;&gt; 确认整备并进入 2D 实时战场
              </button>
              <button type="button" class="dts-classic-btn" @click="go('/')">返回大厅首页</button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { apiClubs, apiLobbyOverview } from '../game/api';
import { formatAfkCountdown, type ActiveBattleSession } from '../game/session';
import type { AuthUser, ClubInfoSummary, RoomSummary } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

const props = defineProps<{
  user: AuthUser | null;
  initialRoomId: string;
  initialName: string;
  initialAvatar: string;
  initialClubId: number;
  activeSession?: ActiveBattleSession | null;
}>();

const emit = defineEmits<{
  (e: 'enter-room', payload: { roomId: string; roomName: string; playerName: string; avatar: string; clubId: number }): void;
  (e: 'resume-game'): void;
  (e: 'forfeit-game'): void;
}>();

const fallbackClubs: ClubInfoSummary[] = [
  { id: 1, name: '拳法社 (WP)', primaryWeaponKey: 'WP', countersTarget: 'WG', mobility: { id: 'm1', name: '冲刺', type: 'dash' }, passive: { id: 'p1', name: '近战增伤', description: '' }, active: { id: 'a1', name: '瞬步重击', description: '' } },
  { id: 2, name: '剑道部 (WK)', primaryWeaponKey: 'WK', countersTarget: 'WC', mobility: { id: 'm2', name: '突进', type: 'charge' }, passive: { id: 'p2', name: '刀剑专精', description: '' }, active: { id: 'a2', name: '拔刀横扫', description: '' } },
  { id: 3, name: '投掷社 (WC)', primaryWeaponKey: 'WC', countersTarget: 'WF', mobility: { id: 'm3', name: '疾跑', type: 'sprint' }, passive: { id: 'p3', name: '飞刃专精', description: '' }, active: { id: 'a3', name: '扇形齐射', description: '' } },
  { id: 4, name: '射击部 (WG)', primaryWeaponKey: 'WG', countersTarget: 'WP', mobility: { id: 'm4', name: '战术翻滚', type: 'roll' }, passive: { id: 'p4', name: '精准射手', description: '' }, active: { id: 'a4', name: '高速三连', description: '' } },
  { id: 5, name: '爆破研 (WD)', primaryWeaponKey: 'WD', countersTarget: 'WK', mobility: { id: 'm5', name: '烟雾潜行', type: 'stealth' }, passive: { id: 'p5', name: '扩容量雷', description: '' }, active: { id: 'a5', name: '集束引爆', description: '' } },
  { id: 6, name: '超能社 (WF)', primaryWeaponKey: 'WF', countersTarget: 'WD', mobility: { id: 'm6', name: '相位闪烁', type: 'phase' }, passive: { id: 'p6', name: '灵能共鸣', description: '' }, active: { id: 'a6', name: '冲击波', description: '' } },
];

const avatarPool: string[] = [
  ...Array.from({ length: 16 }, (_, i) => `f_${i}.gif`),
  ...Array.from({ length: 16 }, (_, i) => `m_${i}.gif`),
];

const rooms = ref<RoomSummary[]>([
  { id: 'room-1', name: '1号快速房 · 无月之影', mode: 'quick', phase: 'active', restrictStage: 0, maxRestrictStages: 3, nextRestrictSec: 240, weatherName: '晴天', restrictedCount: 2, totalMaps: 11, alivePlayers: 0, validPlayers: 0, deadPlayers: 0, onlineSubscribers: 0, createdBy: '系统', createdAt: '' },
]);
const clubs = ref<ClubInfoSummary[]>(fallbackClubs);

const selectedRoomId = ref(props.initialRoomId || 'room-1');
const playerNameInput = ref(props.user?.displayName || props.initialName || '无月测试者');
const selectedAvatar = ref(props.user?.avatar || props.initialAvatar || 'f_0.gif');
const selectedClubId = ref(props.initialClubId || 2);

function go(path: AppRoutePath): void {
  navigateTo(path);
}

async function loadRooms(): Promise<void> {
  try {
    const ov = await apiLobbyOverview();
    if (ov.rooms.length) {
      rooms.value = ov.rooms;
      if (!rooms.value.some((r) => r.id === selectedRoomId.value)) {
        selectedRoomId.value = rooms.value[0].id;
      }
    }
  } catch {
    // fallback room stays
  }
}

function confirmEnter(): void {
  const rm = rooms.value.find((r) => r.id === selectedRoomId.value) ?? rooms.value[0];
  emit('enter-room', {
    roomId: rm.id,
    roomName: rm.name,
    playerName: playerNameInput.value.trim() || props.user?.displayName || '无月测试者',
    avatar: selectedAvatar.value,
    clubId: selectedClubId.value,
  });
}

onMounted(async () => {
  await loadRooms();
  try {
    const res = await apiClubs();
    if (res?.clubs?.length) clubs.value = res.clubs;
  } catch {
    // fallbackClubs
  }
});
</script>
