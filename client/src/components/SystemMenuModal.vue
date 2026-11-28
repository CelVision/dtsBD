<template>
  <div
    v-if="open"
    data-ui-panel="true"
    class="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4"
    @mousedown.stop
  >
    <div
      data-ui-panel="true"
      class="dts-panel w-full max-w-[460px] p-5 space-y-4 border-[#6b768f] bg-[#10141d]/98 shadow-2xl"
    >
      <div class="flex items-center justify-between border-b border-[#3b4252] pb-2.5">
        <div>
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
      <div class="space-y-2.5">
        <button
          class="dts-btn active w-full py-2.5 text-base font-bold"
          @click="$emit('close')"
        >
          继续游戏 [Esc]
        </button>

        <button
          class="dts-btn w-full py-2.5 text-sm font-bold text-cyan-200 border-cyan-500/60 hover:border-cyan-300"
          @click="$emit('detach-lobby')"
        >
          返回主界面大厅（进入挂机状态 · 15分钟内可随时回到游戏）
        </button>
      </div>

      <!-- Quick Utility Actions -->
      <div class="p-3 bg-[#0b0e15] border border-[#2c3342] space-y-2">
        <div class="text-xs font-bold text-[#cceafa]">快捷功能与键位</div>
        <div class="grid grid-cols-2 gap-2 text-xs">
          <button class="dts-btn py-1.5" @click="$emit('open-tactical')">
            打开战术终端 [M]
          </button>
          <button class="dts-btn py-1.5" :class="{ active: showRings }" @click="$emit('toggle-rings')">
            视野/探测圈: {{ showRings ? '开' : '关' }}
          </button>
          <button class="dts-btn py-1.5" @click="$emit('reset-zoom')">
            重置镜头缩放 ({{ zoomPct }}%)
          </button>
          <button class="dts-btn py-1.5" @click="showControls = !showControls">
            {{ showControls ? '收起键位说明' : '查看操作键位' }}
          </button>
        </div>
        <div v-if="showControls" class="pt-2 border-t border-[#232938] text-[11px] text-slate-300 space-y-1 leading-relaxed">
          <div><b class="text-[#98fb98]">WASD</b> 移动 · <b class="text-[#98fb98]">鼠标左键</b> 攻击/投掷 · <b class="text-[#98fb98]">R</b> 换弹</div>
          <div><b class="text-[#98fb98]">F</b> 交互/附近战利品 · <b class="text-[#98fb98]">2~7</b> 使用/装弹 · <b class="text-[#98fb98]">Q</b> 切姿态</div>
          <div><b class="text-[#98fb98]">左侧拖动条 ⋮⋮</b> 可拖入指定背包槽替换，或直接拖到地图空白处丢弃</div>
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

const props = defineProps<{
  open: boolean;
  roomName: string;
  playerName: string;
  showRings: boolean;
  zoomPct: number;
}>();

defineEmits<{
  (e: 'close'): void;
  (e: 'detach-lobby'): void;
  (e: 'leave-room'): void;
  (e: 'open-tactical'): void;
  (e: 'toggle-rings'): void;
  (e: 'reset-zoom'): void;
}>();

const confirmLeave = ref(false);
const showControls = ref(false);

watch(
  () => props.open,
  (val) => {
    if (!val) confirmLeave.value = false;
  },
);
</script>
