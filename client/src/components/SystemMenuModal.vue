<template>
  <div
    v-if="open"
    data-ui-panel="true"
    class="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4"
    @mousedown.stop
  >
    <div
      data-ui-panel="true"
      class="dts-panel w-full max-w-[500px] max-h-[92vh] overflow-y-auto p-5 space-y-3.5 border-[#6b768f] bg-[#10141d]/98 shadow-2xl"
      :class="isNeoUi ? 'neo-hud-frame neo-modal' : ''"
    >
      <div class="flex items-center justify-between border-b border-[#3b4252] pb-2.5">
        <div>
          <div v-if="isNeoUi" class="neo-eyebrow text-teal-300/80 mb-0.5">SYSTEM // CONSOLE</div>
          <div class="text-lg font-bold text-[#cceafa]">系统菜单</div>
          <div class="text-xs text-slate-400">{{ roomName }} · {{ playerName }}</div>
        </div>
        <button class="dts-btn text-xs" @click="$emit('close')">[Esc] 返回</button>
      </div>

      <!-- Real-time multiplayer non-pause reminder -->
      <div class="p-2.5 bg-amber-950/55 border border-amber-500/60 text-xs text-amber-200 leading-relaxed">
        <b>联机实时提醒：</b>战场不会因为打开菜单或返回大厅而暂停。暂离回大厅期间角色仍留在原地（可受毒圈与敌人攻击），并启动 <b>15 分钟挂机离线斩杀</b>倒计时。
      </div>

      <!-- Primary Navigation Actions -->
      <div class="space-y-2">
        <button
          class="dts-btn active w-full py-2.5 text-base font-bold"
          @click="$emit('close')"
        >
          继续游戏 [Esc]
        </button>

        <button
          class="dts-btn w-full py-2 text-sm font-bold text-cyan-200 border-cyan-500/60 hover:border-cyan-300"
          @click="$emit('detach-lobby')"
        >
          返回主界面大厅（进入挂机状态 · 15分钟内可随时回到游戏）
        </button>
      </div>

      <!-- UI Style / Preset Switcher (Instant live switch without disconnect) -->
      <div class="p-3 bg-[#0b0e15] border border-[#2c3342] space-y-2">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-bold text-[#cceafa]">界面风格与布局方案</span>
          <span class="text-[11px] text-slate-400">实时切换 · 不断线</span>
        </div>
        <div class="grid grid-cols-2 gap-2 text-xs">
          <button
            type="button"
            class="dts-btn p-2 text-left space-y-0.5"
            :class="{ active: uiTheme === 'neo' }"
            @click="setUiTheme('neo')"
          >
            <div class="font-bold flex items-center justify-between">
              <span>✦ 新版战术终端 UI</span>
              <span v-if="uiTheme === 'neo'" class="text-[10px] text-[#98fb98]">当前</span>
            </div>
            <div class="text-[10px] text-slate-400 font-normal">实验性布局 · 底部横排 1~7 槽位</div>
          </button>
          <button
            type="button"
            class="dts-btn p-2 text-left space-y-0.5"
            :class="{ active: uiTheme === 'classic' }"
            @click="setUiTheme('classic')"
          >
            <div class="font-bold flex items-center justify-between">
              <span>▤ 经典旧版 UI（默认）</span>
              <span v-if="uiTheme === 'classic'" class="text-[10px] text-[#98fb98]">当前</span>
            </div>
            <div class="text-[10px] text-slate-400 font-normal">经典稳定布局 · 左侧竖排 1~7 槽位</div>
          </button>
        </div>
      </div>

      <!-- Audio & Dynamic Event BGM Controls -->
      <div class="p-3 bg-[#0b0e15] border border-[#2c3342] space-y-2.5">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-bold text-[#cceafa]">背景音乐与事件音轨</span>
          <span class="px-1.5 py-0.5 text-[11px] bg-[#142030] border border-cyan-500/40 text-cyan-200 truncate max-w-[230px]">
            {{ audioState.bookReason || '常态探索' }}
          </span>
        </div>

        <div class="px-2.5 py-1.5 bg-[#070a10] border border-[#222938] flex items-center justify-between gap-2 text-xs">
          <div class="min-w-0 flex-1">
            <div class="truncate font-bold" :class="audioState.playing ? 'text-[#98fb98]' : 'text-slate-300'">
              ♪ {{ audioState.currentTrackName || '等待加载曲目' }}
            </div>
            <div class="text-[11px] text-slate-400">
              <span v-if="audioState.autoplayBlocked" class="text-amber-300">点击播放按钮或画面即可解锁浏览器音频</span>
              <span v-else-if="audioState.loadError" class="text-rose-300">音频资源加载受限，可尝试切换曲目</span>
              <span v-else-if="audioState.playing">正在播放 · 队列 {{ audioState.currentTrackIndex + 1 }}/{{ Math.max(1, audioState.playlistLength) }}</span>
              <span v-else>已暂停 · 队列 {{ audioState.currentTrackIndex + 1 }}/{{ Math.max(1, audioState.playlistLength) }}</span>
            </div>
          </div>
          <div class="flex items-center gap-1 shrink-0">
            <button class="dts-btn !py-1 !px-2 text-xs" title="上一首" @click="$emit('audio-prev')">⏮</button>
            <button
              class="dts-btn !py-1 !px-2.5 text-xs"
              :class="{ active: audioState.playing }"
              @click="$emit('audio-toggle-play')"
            >
              {{ audioState.playing ? '⏸ 暂停' : '▶ 播放' }}
            </button>
            <button class="dts-btn !py-1 !px-2 text-xs" title="下一首" @click="$emit('audio-next')">⏭</button>
          </div>
        </div>

        <div class="flex items-center gap-2 text-xs">
          <button
            class="dts-btn !py-1 !px-2 text-xs shrink-0"
            :class="{ active: audioState.muted }"
            @click="$emit('audio-mute')"
          >
            {{ audioState.muted ? '🔇 静音' : '🔊 音量' }}
          </button>
          <button class="dts-btn !py-1 !px-1.5 text-xs shrink-0" @click="$emit('audio-volume', audioState.volumePct - 5)">-5%</button>
          <input
            type="range"
            min="0"
            max="100"
            step="1"
            :value="audioState.volumePct"
            class="flex-1 accent-[#98fb98] cursor-pointer"
            @input="onVolumeInput"
          />
          <button class="dts-btn !py-1 !px-1.5 text-xs shrink-0" @click="$emit('audio-volume', audioState.volumePct + 5)">+5%</button>
          <span class="font-mono text-amber-200 w-10 text-right shrink-0">
            {{ audioState.muted ? '0%' : `${audioState.volumePct}%` }}
          </span>
        </div>

        <div class="flex items-center justify-between gap-2 text-[11px] pt-1 border-t border-[#1d2330]">
          <span class="text-slate-400">按原版地图（无月/雏菊）、红暮/Boss 战斗与光玉雨自动切歌</span>
          <button
            class="dts-btn !py-0.5 !px-2 text-[11px] shrink-0"
            :class="{ active: audioState.autoEvent }"
            @click="$emit('audio-toggle-auto')"
          >
            事件切歌: {{ audioState.autoEvent ? '开' : '关' }}
          </button>
        </div>
      </div>

      <!-- Quick Utility Actions & Keybind Reference -->
      <div class="p-3 bg-[#0b0e15] border border-[#2c3342] space-y-2">
        <div class="text-xs font-bold text-[#cceafa]">快捷功能与键位说明</div>
        <div class="grid grid-cols-2 gap-2 text-xs">
          <button class="dts-btn py-1.5" @click="$emit('open-tactical')">
            打开战术终端 [Tab / M]
          </button>
          <button class="dts-btn py-1.5" :class="{ active: showRings }" @click="$emit('toggle-rings')">
            范围探测圈 ({{ (trapDetectRadiusM ?? 1.3).toFixed(1) }}m雷): {{ showRings ? '开' : '关' }}
          </button>
          <button class="dts-btn py-1.5" @click="$emit('reset-zoom')">
            重置镜头缩放 ({{ zoomPct }}%)
          </button>
          <button class="dts-btn py-1.5" :class="{ active: showControls }" @click="showControls = !showControls">
            {{ showControls ? '收起操作键位' : '查看操作键位' }}
          </button>
        </div>
        <div v-if="showControls" class="pt-2 border-t border-[#232938] text-[11px] text-slate-300 space-y-1 leading-relaxed">
          <div><b class="text-[#98fb98]">WASD / 方向键</b> 移动 · <b class="text-[#98fb98]">左键 / J</b> 攻击与投掷 · <b class="text-[#98fb98]">R</b> 换弹</div>
          <div><b class="text-[#98fb98]">Shift / Space</b> 社团位移 · <b class="text-[#98fb98]">右键 / K</b> 社团主动 · <b class="text-[#98fb98]">Z / X / C</b> 怒气技</div>
          <div><b class="text-[#98fb98]">Ctrl</b> 切换姿态 · <b class="text-[#98fb98]">F</b> 开箱/拾取/附近 · <b class="text-[#98fb98]">E</b> 手动引爆地雷</div>
          <div><b class="text-[#98fb98]">Tab / M</b> 战术背包/商店/合成 · <b class="text-[#98fb98]">2~7</b> 使用/装弹 · <b class="text-[#98fb98]">- / +</b> 镜头缩放</div>
          <div><b class="text-[#98fb98]">槽位拖动条 ⋮⋮</b> 可拖入指定 `[2~7]` 槽位合并/替换，或直接拖到地图空白处丢弃</div>
        </div>
      </div>

      <!-- Dangerous Forfeit Match -->
      <div class="pt-1 border-t border-[#2c3342]">
        <button
          v-if="!confirmLeave"
          class="dts-btn w-full py-2 text-xs text-rose-300 border-rose-700/60 hover:border-rose-400"
          @click="confirmLeave = true"
        >
          退出本局并返回大厅（彻底放弃当前角色）
        </button>
        <div v-else class="flex items-center gap-2">
          <button
            class="dts-btn flex-1 py-2 text-xs font-bold bg-rose-950/90 text-rose-200 border-rose-400"
            @click="$emit('leave-room')"
          >
            确认放弃角色并退出本局
          </button>
          <button
            class="dts-btn px-3 py-2 text-xs"
            @click="confirmLeave = false"
          >
            取消
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import type { AudioStateView } from '../game/audio';
import { isNeoUi, setUiTheme, uiTheme } from '../game/uiTheme';

const props = defineProps<{
  open: boolean;
  roomName: string;
  playerName: string;
  showRings: boolean;
  trapDetectRadiusM?: number;
  zoomPct: number;
  audioState: AudioStateView;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'detach-lobby'): void;
  (e: 'leave-room'): void;
  (e: 'open-tactical'): void;
  (e: 'toggle-rings'): void;
  (e: 'reset-zoom'): void;
  (e: 'audio-toggle-play'): void;
  (e: 'audio-prev'): void;
  (e: 'audio-next'): void;
  (e: 'audio-volume', pct: number): void;
  (e: 'audio-mute'): void;
  (e: 'audio-toggle-auto'): void;
}>();

const confirmLeave = ref(false);
const showControls = ref(false);

function onVolumeInput(ev: Event): void {
  const el = ev.target as HTMLInputElement | null;
  if (!el) return;
  emit('audio-volume', Number(el.value));
}

watch(
  () => props.open,
  (val) => {
    if (!val) confirmLeave.value = false;
  },
);
</script>
