<template>
  <div class="mx-auto max-w-[920px] space-y-4">
    <div class="subtitle">入场登记仪式（VALID · 身份宣言登记 → 全身装备查验与社团/落点选择）</div>

    <!-- Step Progress Indicator -->
    <div class="grid grid-cols-2 gap-2 text-xs">
      <button
        type="button"
        @click="step = 1"
        class="p-2.5 border text-left transition-colors cursor-pointer"
        :class="step === 1 ? 'border-[#98fb98] bg-[#102418] text-[#98fb98] font-bold' : 'border-[#333] bg-[#0e1118] text-slate-300 hover:border-slate-500'"
      >
        <div class="flex items-center justify-between">
          <span>第一步 · 参战资料与个人宣言</span>
          <span v-if="step === 1" class="text-[10px] px-1.5 py-0.2 bg-emerald-950 border border-emerald-400">当前步骤</span>
          <span v-else class="text-[10px] text-emerald-300">已完成 ✓</span>
        </div>
        <div class="text-[11px] font-normal text-slate-400 mt-0.5 truncate">
          {{ playerNameInput || '未命名' }} · {{ selectedAvatar }} · {{ currentGender === 'm' ? '男生' : '女生' }}
        </div>
      </button>

      <button
        type="button"
        :disabled="!preview?.ticket?.ticketId"
        @click="goStep2FromHeader"
        class="p-2.5 border text-left transition-colors"
        :class="step === 2
          ? 'border-[#98fb98] bg-[#102418] text-[#98fb98] font-bold cursor-pointer'
          : preview?.ticket?.ticketId
            ? 'border-[#333] bg-[#0e1118] text-slate-300 hover:border-slate-500 cursor-pointer'
            : 'border-[#252525] bg-[#0a0c10] text-slate-500 cursor-not-allowed'"
      >
        <div class="flex items-center justify-between">
          <span>第二步 · 全身装备查验与预选社团</span>
          <span v-if="step === 2" class="text-[10px] px-1.5 py-0.2 bg-emerald-950 border border-emerald-400">当前步骤</span>
        </div>
        <div class="text-[11px] font-normal text-slate-400 mt-0.5 truncate">
          {{ preview?.ticket?.weapon?.name ? `武器：${preview.ticket.weapon.name}` : '提交第一步后领取初期配给并查验全身装备' }}
        </div>
      </button>
    </div>

    <!-- Active AFK Session Notice -->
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

    <!-- STEP 1: Identity, Avatar, Declarations & Room -->
    <template v-if="step === 1">
      <!-- Story Opening Dialogue -->
      <table class="dts-table w-full text-left">
        <tbody>
          <tr>
            <td class="b1 flex items-center justify-between px-3">
              <span>战前剧情提要 · 常磐大逃杀</span>
              <button
                type="button"
                class="text-xs text-[#98fb98] underline cursor-pointer"
                @click="showStory = !showStory"
              >
                {{ showStory ? '收起剧情 ▲' : '展开剧情 ▼' }}
              </button>
            </td>
          </tr>
          <tr v-if="showStory">
            <td class="b3 p-3">
              <div class="flex flex-col sm:flex-row gap-3 items-start">
                <img
                  :src="storyImageUrl"
                  alt="story"
                  class="w-32 h-24 object-cover border border-[#3c4558] bg-[#0b0d12] shrink-0"
                />
                <div class="text-xs leading-relaxed text-[#e5e7eb] space-y-1.5">
                  <p v-for="(ln, idx) in storyLines" :key="idx" :class="idx === storyLines.length - 1 ? 'text-[#98fb98] b' : ''">
                    {{ ln }}
                  </p>
                </div>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Identity, Avatar & Declarations Form -->
      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="2">一、参战房间与角色身份设定</td>
          </tr>
          <tr>
            <td class="b2" style="width: 155px;">目标战场房间</td>
            <td class="b3 text-left">
              <div class="flex flex-wrap items-center gap-2">
                <select v-model="selectedRoomId" class="min-w-[300px]" @change="onRoomChanged">
                  <option v-for="rm in rooms" :key="rm.id" :value="rm.id">
                    [{{ rm.id }}] {{ rm.name }} [{{ rm.mode === 'demo' ? '沙盒Demo' : '正式10分禁' }}] ({{ rm.restrictStage }}/{{ rm.maxRestrictStages }}禁 · {{ rm.alivePlayers }}存活)
                  </option>
                </select>
                <button type="button" class="dts-classic-btn" @click="refreshRoomsOnly">刷新房间</button>
                <span v-if="selectedRoom?.phase === 'ended'" class="red b text-xs">当前房间已终局，请更换房间或联系房管重开</span>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2">玩家参战昵称</td>
            <td class="b3 text-left">
              <div class="flex flex-wrap items-center gap-2">
                <input
                  v-model="playerNameInput"
                  type="text"
                  maxlength="20"
                  class="w-64"
                  placeholder="请输入战场中显示的昵称"
                />
                <span class="text-xs grey">最多 20 字，将在战局地图、广播与排行榜显示</span>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2">性别与头像立绘</td>
            <td class="b3 text-left space-y-2.5">
              <div class="flex flex-wrap items-center gap-3">
                <img :src="`/img/${selectedAvatar}`" alt="selected" class="w-14 h-14 object-cover border border-[#98fb98] bg-[#0b0d12]" />
                <div class="space-y-1">
                  <div class="flex items-center gap-2">
                    <span class="evergreen b text-sm">{{ selectedAvatar }}</span>
                    <span class="text-xs text-amber-200">
                      ({{ currentGender === 'm' ? '男性 → 配发【男生校服】' : '女性 → 配发【女生校服】' }})
                    </span>
                  </div>
                  <div class="flex items-center gap-2">
                    <button
                      type="button"
                      class="dts-classic-btn text-xs"
                      :class="currentGender === 'f' ? '!border-[#98fb98] !text-[#98fb98] font-bold' : ''"
                      @click="switchGender('f')"
                    >
                      女生立绘 (f_*)
                    </button>
                    <button
                      type="button"
                      class="dts-classic-btn text-xs"
                      :class="currentGender === 'm' ? '!border-[#98fb98] !text-[#98fb98] font-bold' : ''"
                      @click="switchGender('m')"
                    >
                      男生立绘 (m_*)
                    </button>
                  </div>
                </div>
              </div>
              <div class="grid grid-cols-8 sm:grid-cols-16 gap-1 max-h-40 overflow-y-auto p-1.5 bg-[#0e0e0e] border border-[#333]">
                <button
                  v-for="av in filteredAvatarPool"
                  :key="av"
                  type="button"
                  @click="selectAvatar(av)"
                  class="p-0.5 border cursor-pointer bg-[#111]"
                  :class="selectedAvatar === av ? 'border-[#98fb98] ring-1 ring-[#98fb98]' : 'border-[#333] opacity-75 hover:opacity-100'"
                >
                  <img :src="`/img/${av}`" :alt="av" class="w-full aspect-square object-cover" />
                </button>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b1" colspan="2">二、个人参战宣言设定（在战斗广播或阵亡时展示，可留空）</td>
          </tr>
          <tr>
            <td class="b2">个人口头禅 (Motto)</td>
            <td class="b3 text-left">
              <input
                v-model="mottoInput"
                type="text"
                maxlength="80"
                class="w-full max-w-[560px]"
                placeholder="例如：这一局就当出门散步好了。"
              />
            </td>
          </tr>
          <tr>
            <td class="b2">击杀宣言 (Kill Msg)</td>
            <td class="b3 text-left">
              <input
                v-model="killMsgInput"
                type="text"
                maxlength="80"
                class="w-full max-w-[560px]"
                placeholder="击败对手时向全战场播报的话语，例如：抱歉，背包我先收下了！"
              />
            </td>
          </tr>
          <tr>
            <td class="b2">临终遗言 (Last Word)</td>
            <td class="b3 text-left">
              <input
                v-model="lastWordInput"
                type="text"
                maxlength="80"
                class="w-full max-w-[560px]"
                placeholder="不幸倒下时留在战场的最后一句话，例如：怎么会……在这里停下……"
              />
            </td>
          </tr>
          <tr v-if="previewError">
            <td class="b3 text-center red py-2" colspan="2">{{ previewError }}</td>
          </tr>
          <tr>
            <td class="b3 text-center" colspan="2" style="padding: 12px;">
              <div class="flex flex-wrap justify-center gap-3">
                <button
                  type="button"
                  class="b_button bc_black lime b"
                  :disabled="loadingPreview || !selectedRoomId"
                  @click="proceedToStep2"
                >
                  {{ loadingPreview ? '正在核验身份与抽取初始装备...' : '>> 下一步：领取配给并查验全身装备' }}
                </button>
                <button type="button" class="dts-classic-btn" @click="go('/')">返回大厅首页</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- STEP 2: Full Equipment Inspection, Club Selection & Open Map Selection -->
    <template v-else>
      <!-- Player Registration Summary Card -->
      <div class="p-3 bg-[#10151d] border border-[#3d4759] flex flex-wrap items-center justify-between gap-3 text-left">
        <div class="flex items-center gap-3 min-w-0">
          <img :src="`/img/${selectedAvatar}`" alt="avatar" class="w-14 h-14 object-cover border border-[#98fb98] bg-[#0b0d12] shrink-0" />
          <div class="text-xs space-y-1 min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-sm b text-[#cceafa]">{{ displayPlayerName }}</span>
              <span class="px-1.5 py-0.2 bg-[#16271d] border border-[#4a6354] text-[#98fb98]">
                {{ currentGender === 'm' ? '男性' : '女性' }}
              </span>
              <span class="grey">目标房间：{{ selectedRoom?.name || preview?.room.name || selectedRoomId }}</span>
            </div>
            <div class="text-[11px] text-slate-300 flex flex-wrap gap-x-4 gap-y-0.5">
              <span v-if="mottoInput.trim()">口头禅：「{{ mottoInput.trim() }}」</span>
              <span v-if="killMsgInput.trim()">杀人宣言：「{{ killMsgInput.trim() }}」</span>
              <span v-if="lastWordInput.trim()">遗言：「{{ lastWordInput.trim() }}」</span>
              <span v-if="!mottoInput.trim() && !killMsgInput.trim() && !lastWordInput.trim()" class="grey">尚未填写个性宣言</span>
            </div>
          </div>
        </div>
        <button type="button" class="dts-classic-btn shrink-0" @click="step = 1">
          &lt;&lt; 返回修改昵称 / 头像 / 宣言
        </button>
      </div>

      <!-- Rolled Stats + Full 6-Slot Equipment Table + Starting Bag -->
      <table class="dts-table w-full text-left">
        <tbody>
          <tr>
            <td class="b1" colspan="6">三、初期能力值与全身装备清单核验（依据手中武器择定社团）</td>
          </tr>
          <tr v-if="loadingPreview">
            <td class="b3 py-4 text-center grey" colspan="6">正在读取并核验初期装备清单...</td>
          </tr>
          <tr v-else-if="previewError">
            <td class="b3 py-3 text-center red" colspan="6">{{ previewError }}</td>
          </tr>
          <template v-else-if="preview">
            <tr>
              <td class="b2" style="width: 110px;">初始基础面板</td>
              <td class="b3 text-xs space-x-4" colspan="5">
                <span>生命 / 体力：<b class="lime">{{ preview.ticket.maxHp }} / {{ preview.ticket.maxSp }}</b></span>
                <span>基础攻击：<b class="yellow">{{ preview.ticket.baseAtt }}</b></span>
                <span>基础防御：<b class="clan">{{ preview.ticket.baseDef }}</b></span>
                <span>初期资金：<b class="text-amber-300">￥{{ preview.ticket.money }}</b></span>
                <span>追赶经验：<b class="evergreen">{{ preview.ticket.exp }} (Lv.0)</b></span>
              </td>
            </tr>
            <!-- Full Equipment Slots Table Header -->
            <tr class="text-xs text-slate-300">
              <td class="b2" style="width: 110px;">装备部位</td>
              <td class="b2" style="width: 110px;">类别</td>
              <td class="b2">名称</td>
              <td class="b2" style="width: 75px;">效果</td>
              <td class="b2" style="width: 75px;">耐久</td>
              <td class="b2">属性词条 / 契合提示</td>
            </tr>
            <tr v-for="slotRow in fullEquipSlots" :key="slotRow.slotKey" class="text-xs">
              <td class="b2 font-bold" :class="slotRow.item ? 'text-[#98fb98]' : 'text-slate-400'">
                {{ slotRow.slotLabel }}
              </td>
              <td class="b3">
                <span
                  v-if="slotRow.item"
                  class="px-1.5 py-0.2 bg-[#16271d] border border-[#4a6354] text-[#98fb98]"
                >
                  {{ itemKindLabel(slotRow.item.kind) }} ({{ slotRow.item.kind }})
                </span>
                <span v-else class="grey">—</span>
              </td>
              <td class="b3">
                <span v-if="slotRow.item" class="b text-white">{{ slotRow.item.name }}</span>
                <span v-else class="grey">无装备（待战局内搜刮）</span>
              </td>
              <td class="b3 font-mono text-amber-200">
                {{ slotRow.item ? slotRow.item.effect : '-' }}
              </td>
              <td class="b3 font-mono text-amber-200">
                {{ slotRow.item ? formatDurability(slotRow.item.stack) : '-' }}
              </td>
              <td class="b3">
                <div v-if="slotRow.item" class="flex flex-wrap items-center gap-1">
                  <span
                    v-for="fl in formatItemFlags(slotRow.item.flags)"
                    :key="fl.code"
                    class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                  >{{ fl.label }}</span>
                  <span v-if="slotRow.slotKey === 'weapon' && recommendedClub" class="text-[11px] text-[#98fb98]">
                    推荐社团：<b class="underline">{{ recommendedClub.primaryWeaponKey }} · {{ recommendedClub.name }}</b>
                  </span>
                  <span v-else-if="slotRow.slotKey === 'weapon'" class="text-[11px] text-slate-400">
                    可通过包裹补给包切换主手
                  </span>
                  <span v-else-if="!slotRow.item.flags?.length" class="grey">—</span>
                </div>
                <span v-else class="grey">—</span>
              </td>
            </tr>
            <!-- Starter Bag -->
            <tr>
              <td class="b2">随身包裹 (2~7)</td>
              <td class="b3" colspan="5">
                <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-1.5 text-xs py-1">
                  <div
                    v-for="(it, i) in preview.ticket.bag"
                    :key="i"
                    class="px-2 py-1.5 bg-[#0e1118] border border-[#333] flex items-center justify-between gap-2"
                  >
                    <div class="truncate">
                      <span class="grey font-mono">[{{ i + 2 }}]</span>
                      <span class="b text-slate-100 ml-1">{{ it.name }}</span>
                    </div>
                    <span class="text-[11px] font-mono text-amber-200 shrink-0">
                      {{ it.kind }} · 效{{ it.effect }} ×{{ formatDurability(it.stack) }}
                    </span>
                  </div>
                </div>
              </td>
            </tr>
          </template>
        </tbody>
      </table>

      <!-- Choose Club -->
      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="2">四、预选社团（请参考上方初期武器选择最契合的社团，正式进场后不可更改）</td>
          </tr>
          <tr>
            <td class="b3 text-left p-2" colspan="2">
              <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-2">
                <button
                  v-for="c in clubs"
                  :key="c.id"
                  type="button"
                  @click="selectedClubId = c.id"
                  class="dts-classic-btn text-left p-2 relative"
                  :class="selectedClubId === c.id ? '!border-[#98fb98] !text-[#98fb98] bg-[#102418]' : ''"
                >
                  <div class="flex items-center justify-between gap-1">
                    <span class="font-bold">{{ c.primaryWeaponKey }} · {{ c.name }}</span>
                    <span
                      v-if="recommendedClub && recommendedClub.id === c.id"
                      class="px-1 py-0.2 text-[10px] bg-emerald-900/80 border border-emerald-400 text-emerald-200"
                    >武器契合</span>
                  </div>
                  <div class="text-[11px] grey mt-1">
                    位移: {{ c.mobility.name }} / 主动: {{ c.active.name }}
                  </div>
                  <div class="text-[10px] text-slate-400 mt-0.5">
                    被动: {{ c.passive.name }} (克制 {{ c.countersTarget }})
                  </div>
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Choose Open Spawn Map -->
      <table class="dts-table w-full text-left">
        <tbody>
          <tr>
            <td class="b1 flex items-center justify-between px-3">
              <span>五、选择开放降落区（无月之影为终局 Boss 禁区，必须挑选非禁区入场）</span>
              <button type="button" class="text-xs text-amber-300 underline cursor-pointer" @click="pickRandomOpenMap">
                🎲 随机安全开放区域
              </button>
            </td>
          </tr>
          <tr>
            <td class="b3 p-2">
              <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-2">
                <button
                  v-for="mp in preview?.maps ?? []"
                  :key="mp.id"
                  type="button"
                  :disabled="mp.restricted || mp.id === 0"
                  @click="selectedMapId = mp.id"
                  class="p-2 border text-left transition-colors"
                  :class="mp.restricted || mp.id === 0
                    ? 'border-rose-900/70 bg-[#1a0d10]/70 opacity-60 cursor-not-allowed'
                    : selectedMapId === mp.id
                      ? 'border-[#98fb98] bg-[#102619] text-[#98fb98] cursor-pointer'
                      : 'border-[#333] bg-[#0e1118] hover:border-slate-400 cursor-pointer'"
                >
                  <div class="flex items-center justify-between gap-1 text-xs font-bold">
                    <span>[{{ mp.id }}] {{ mp.name }}</span>
                    <span v-if="mp.id === 0" class="text-[10px] px-1 bg-rose-950 border border-rose-500/60 text-rose-300">终局禁区·PC解锁</span>
                    <span v-else-if="mp.restricted" class="text-[10px] px-1 bg-rose-950 border border-rose-500/60 text-rose-300">已禁区</span>
                    <span v-else-if="mp.isShop" class="text-[10px] px-1 bg-amber-950 border border-amber-400/60 text-amber-300">开放商店</span>
                    <span v-else-if="mp.nextRestricted" class="text-[10px] px-1 bg-amber-950 border border-amber-500/60 text-amber-200">下轮收禁</span>
                    <span v-else class="text-[10px] px-1 bg-emerald-950 border border-emerald-500/50 text-emerald-300">开放中</span>
                  </div>
                  <div class="text-[11px] text-slate-400 mt-1 line-clamp-1">
                    {{ mp.tag ? `标签: ${mp.tag} · ` : '' }}玩家 {{ mp.playerCount }} / NPC {{ mp.npcCount }}
                  </div>
                </button>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b3 text-center" style="padding: 12px;">
              <div class="flex flex-wrap justify-center gap-3">
                <button
                  type="button"
                  class="dts-classic-btn"
                  @click="step = 1"
                >
                  &lt;&lt; 返回上一步修改资料
                </button>
                <button
                  type="button"
                  class="b_button bc_black lime b"
                  :disabled="!canEnter"
                  @click="confirmEnter"
                >
                  &gt;&gt; 确认全身装备并降落战场
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { apiClubs, apiLobbyOverview, apiPrepareEntry } from '../game/api';
import { formatDurability, formatItemFlags, itemKindLabel } from '../game/itemMeta';
import { formatAfkCountdown, type ActiveBattleSession } from '../game/session';
import type { AuthUser, ClubInfoSummary, EntryRoomPreviewResponse, ItemSpec, RoomSummary } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

const DRAFT_STORAGE_KEY = 'dts2d_entry_profile_draft_v1';

const props = defineProps<{
  token?: string;
  user: AuthUser | null;
  initialRoomId: string;
  initialName: string;
  initialAvatar: string;
  initialClubId: number;
  activeSession?: ActiveBattleSession | null;
}>();

const emit = defineEmits<{
  (e: 'enter-room', payload: {
    roomId: string;
    roomName: string;
    playerName: string;
    avatar: string;
    clubId: number;
    ticketId: string;
    spawnMapId: number;
    motto: string;
    killMsg: string;
    lastWord: string;
  }): void;
  (e: 'resume-game'): void;
  (e: 'forfeit-game'): void;
}>();

const femaleAvatars = Array.from({ length: 16 }, (_, i) => `f_${i}.gif`);
const maleAvatars = Array.from({ length: 16 }, (_, i) => `m_${i}.gif`);

function loadDraft(): {
  playerName?: string;
  avatar?: string;
  motto?: string;
  killMsg?: string;
  lastWord?: string;
} {
  try {
    const raw = localStorage.getItem(DRAFT_STORAGE_KEY);
    if (!raw) return {};
    return JSON.parse(raw) || {};
  } catch {
    return {};
  }
}

function saveDraft(): void {
  try {
    localStorage.setItem(DRAFT_STORAGE_KEY, JSON.stringify({
      playerName: playerNameInput.value,
      avatar: selectedAvatar.value,
      motto: mottoInput.value,
      killMsg: killMsgInput.value,
      lastWord: lastWordInput.value,
    }));
  } catch {
    // ignore
  }
}

const draft = loadDraft();

const step = ref<1 | 2>(1);
const rooms = ref<RoomSummary[]>([]);
const clubs = ref<ClubInfoSummary[]>([]);
const preview = ref<EntryRoomPreviewResponse | null>(null);
const loadingPreview = ref(false);
const previewError = ref('');
const showStory = ref(true);

const selectedRoomId = ref(props.initialRoomId || 'room-1');
const playerNameInput = ref(draft.playerName || props.user?.displayName || props.initialName || '常磐参战者');
const selectedAvatar = ref(draft.avatar || props.user?.avatar || props.initialAvatar || 'f_0.gif');
const mottoInput = ref(draft.motto || '');
const killMsgInput = ref(draft.killMsg || '');
const lastWordInput = ref(draft.lastWord || '');
const selectedClubId = ref(props.initialClubId || 2);
const selectedMapId = ref(0);

const storyImageUrl = '/img/story_0.gif';

const currentGender = computed<'m' | 'f'>(() => (selectedAvatar.value.startsWith('m_') ? 'm' : 'f'));

const filteredAvatarPool = computed(() =>
  currentGender.value === 'm' ? [...maleAvatars, ...femaleAvatars] : [...femaleAvatars, ...maleAvatars],
);

const selectedRoom = computed(() =>
  rooms.value.find((r) => r.id === selectedRoomId.value) ?? preview.value?.room ?? null,
);

const displayPlayerName = computed(() =>
  playerNameInput.value.trim() || props.user?.displayName || '常磐参战者',
);

const storyLines = computed(() => preview.value?.storyLines ?? [
  '「欢迎来到常磐大逃杀 · 二维战术演化试验场（快速模式）。」',
  '「无月之影在开局即为永久禁区与终局首领试炼点，请先完成参战资料与个人宣言登记，随后领取配给并择定社团与开放降落区。」',
]);

function clubKeyForWeapon(kind: string): string {
  if (kind.startsWith('WK')) return 'WK';
  if (kind.startsWith('WP') || kind.startsWith('WN')) return 'WP';
  if (kind.startsWith('WC') || kind.startsWith('WB')) return 'WC';
  if (kind.startsWith('WG') || kind.startsWith('WJ')) return 'WG';
  if (kind.startsWith('WD')) return 'WD';
  if (kind.startsWith('WF')) return 'WF';
  return '';
}

const recommendedClub = computed(() => {
  const wk = preview.value?.ticket?.weapon?.kind ?? '';
  const key = clubKeyForWeapon(wk);
  return clubs.value.find((c) => c.primaryWeaponKey === key) ?? null;
});

const fullEquipSlots = computed(() => {
  const tkt = preview.value?.ticket;
  const rows: Array<{ slotKey: string; slotLabel: string; item: ItemSpec | null }> = [
    { slotKey: 'weapon', slotLabel: '主手武器 [WEP]', item: tkt?.weapon ?? null },
    { slotKey: 'body', slotLabel: '身体防具 [ARB]', item: tkt?.body ?? null },
    { slotKey: 'head', slotLabel: '头部防具 [ARH]', item: null },
    { slotKey: 'arm', slotLabel: '手臂防具 [ARA]', item: null },
    { slotKey: 'foot', slotLabel: '腿部防具 [ARF]', item: null },
    { slotKey: 'accessory', slotLabel: '饰品装备 [ART]', item: null },
  ];
  return rows;
});

const openMaps = computed(() =>
  (preview.value?.maps ?? []).filter((m) => !m.restricted && m.id !== 0),
);

const canEnter = computed(() => {
  if (!preview.value?.ticket?.ticketId) return false;
  if (preview.value.room.phase === 'ended') return false;
  return openMaps.value.some((m) => m.id === selectedMapId.value);
});

function ticketCacheKey(roomId: string): string {
  return `dts2d_entry_ticket_${roomId}`;
}

function go(path: AppRoutePath): void {
  navigateTo(path);
}

function pickRandomOpenMap(): void {
  const list = openMaps.value;
  if (!list.length) {
    selectedMapId.value = 0;
    return;
  }
  const idx = Math.floor(Math.random() * list.length);
  selectedMapId.value = list[idx].id;
}

async function fetchEntryPreview(allowRoomFallback = true): Promise<boolean> {
  if (!selectedRoomId.value) return false;
  loadingPreview.value = true;
  previewError.value = '';
  try {
    const savedTicket = sessionStorage.getItem(ticketCacheKey(selectedRoomId.value)) || '';
    const res = await apiPrepareEntry(
      selectedRoomId.value,
      {
        ticketId: savedTicket,
        gender: currentGender.value,
        motto: mottoInput.value.trim(),
        killMsg: killMsgInput.value.trim(),
        lastWord: lastWordInput.value.trim(),
      },
      props.token,
    );
    preview.value = res;
    if (res.ticket?.ticketId) {
      sessionStorage.setItem(ticketCacheKey(selectedRoomId.value), res.ticket.ticketId);
    }
    if (res.clubs?.length) {
      clubs.value = res.clubs;
    }
    const rec = clubs.value.find((c) => c.primaryWeaponKey === clubKeyForWeapon(res.ticket?.weapon?.kind ?? ''));
    if (rec) {
      selectedClubId.value = rec.id;
    }
    if (!openMaps.value.some((m) => m.id === selectedMapId.value)) {
      pickRandomOpenMap();
    }
    return true;
  } catch (e: any) {
    const msg = String(e?.message || '');
    if (allowRoomFallback && (msg.includes('404') || msg.includes('房间不存在'))) {
      await loadRooms();
      if (rooms.value.length && rooms.value[0].id !== selectedRoomId.value) {
        selectedRoomId.value = rooms.value[0].id;
        return fetchEntryPreview(false);
      }
    }
    previewError.value = msg || '读取房间入场配置失败';
    return false;
  } finally {
    loadingPreview.value = false;
  }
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
    // ignore
  }
}

async function refreshRoomsOnly(): Promise<void> {
  await loadRooms();
}

async function onRoomChanged(): Promise<void> {
  selectedMapId.value = 0;
  preview.value = null;
}

function switchGender(g: 'm' | 'f'): void {
  const numMatch = selectedAvatar.value.match(/^[fm]_(\d+\.gif)$/);
  const suffix = numMatch ? numMatch[1] : '0.gif';
  selectedAvatar.value = `${g}_${suffix}`;
  saveDraft();
}

function selectAvatar(av: string): void {
  selectedAvatar.value = av;
  saveDraft();
}

async function proceedToStep2(): Promise<void> {
  saveDraft();
  const ok = await fetchEntryPreview(true);
  if (ok && preview.value?.ticket?.ticketId) {
    step.value = 2;
  }
}

async function goStep2FromHeader(): Promise<void> {
  if (!preview.value?.ticket?.ticketId) return;
  saveDraft();
  await fetchEntryPreview(true);
  step.value = 2;
}

function confirmEnter(): void {
  if (!preview.value || !canEnter.value) return;
  saveDraft();
  const rm = rooms.value.find((r) => r.id === selectedRoomId.value) ?? preview.value.room;
  const ticketId = preview.value.ticket.ticketId;
  sessionStorage.removeItem(ticketCacheKey(rm.id));
  emit('enter-room', {
    roomId: rm.id,
    roomName: rm.name,
    playerName: displayPlayerName.value,
    avatar: selectedAvatar.value,
    clubId: selectedClubId.value,
    ticketId,
    spawnMapId: selectedMapId.value,
    motto: mottoInput.value.trim(),
    killMsg: killMsgInput.value.trim(),
    lastWord: lastWordInput.value.trim(),
  });
}

onMounted(async () => {
  await loadRooms();
  try {
    const cRes = await apiClubs();
    if (cRes?.clubs?.length) clubs.value = cRes.clubs;
  } catch {
    // ignore
  }
});
</script>
