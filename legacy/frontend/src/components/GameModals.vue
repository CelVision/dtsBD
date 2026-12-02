<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type { GameViewModelPayload, LiveMapStatusPayload, SystemMetaPayload } from '@contracts';
import { apiRequest, assetUrl } from '@/api/http';

const props = defineProps<{
  vm: GameViewModelPayload;
  modal: 'terminal' | 'skills' | 'radar' | 'mercs' | null;
  dialogueDismissed: boolean;
  sysMeta?: SystemMetaPayload | null;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'dismissDialogue'): void;
  (e: 'cmd', params: Record<string, string | number>): void;
}>();

// BGM state
const bgmIdx = ref(0);
const volume = ref(20);
const playing = ref(false);
let audioEl: HTMLAudioElement | null = null;

// Terminal map state
const liveMap = ref<LiveMapStatusPayload | null>(null);
watch(
  () => props.modal,
  async (val) => {
    if (val === 'terminal') {
      try {
        liveMap.value = await apiRequest<LiveMapStatusPayload>(`/api/v2/lobby/map?roomId=${props.vm.world.roomId}`);
      } catch {
        // Fallback smoothly
      }
    }
  }
);

const bgmTracks = computed(() => props.vm.world.bgm ?? []);
const currentTrack = computed(() => bgmTracks.value[bgmIdx.value] ?? null);

function resolveAudioUrl(rawUrl: string): string {
  if (!rawUrl) return '';
  if (/^https?:\/\//i.test(rawUrl)) return rawUrl;
  return assetUrl(rawUrl.startsWith('/') ? rawUrl : `/${rawUrl}`);
}

function togglePlay() {
  if (!currentTrack.value?.url) return;
  if (!audioEl) {
    audioEl = new Audio(resolveAudioUrl(String(currentTrack.value.url)));
    audioEl.loop = true;
    audioEl.volume = volume.value / 100;
  }
  if (playing.value) {
    audioEl.pause();
    playing.value = false;
  } else {
    void audioEl.play().then(() => {
      playing.value = true;
    }).catch(() => undefined);
  }
}

function stepTrack(delta: number) {
  if (bgmTracks.value.length === 0) return;
  bgmIdx.value = (bgmIdx.value + delta + bgmTracks.value.length) % bgmTracks.value.length;
  if (audioEl) {
    audioEl.pause();
    audioEl = new Audio(resolveAudioUrl(String(currentTrack.value?.url || '')));
    audioEl.loop = true;
    audioEl.volume = volume.value / 100;
    if (playing.value) {
      void audioEl.play().catch(() => undefined);
    }
  }
}

function adjustVolume(delta: number) {
  volume.value = Math.max(0, Math.min(100, volume.value + delta));
  if (audioEl) {
    audioEl.volume = volume.value / 100;
  }
}

onBeforeUnmount(() => {
  if (audioEl) {
    audioEl.pause();
    audioEl = null;
  }
});

// Skill & Console & Mercenary input refs
const numInputs = ref<Record<string, number>>({});
const choiceInputs = ref<Record<string, string>>({});
const showConsoleSearch = ref(false);
const csearchKind = ref<'csearch2' | 'csearch0' | 'csearch1'>('csearch2');
const csearchType = ref<number>(1);
const csearchName = ref('');
const mercMoveto = ref<Record<string | number, number>>({});

function submitConsoleSearch() {
  if (!csearchName.value.trim()) return;
  emit('cmd', {
    mode: 'command',
    command: 'consle_search',
    csc: csearchKind.value,
    cstype: csearchType.value,
    csnm: csearchName.value.trim(),
  });
  csearchName.value = '';
  showConsoleSearch.value = false;
  emit('close');
}

// Dialogue pagination & /div slide helpers
const dialoguePage = ref(0);
watch(
  () => props.vm.uiHints.dialogue?.id,
  () => {
    dialoguePage.value = 0;
  }
);

const dialoguePages = computed(() => props.vm.uiHints.dialogue?.pages ?? []);
const currentDialoguePage = computed(() => dialoguePages.value[dialoguePage.value] ?? null);
const showDialogue = computed(() => !props.dialogueDismissed && Boolean(props.vm.uiHints.dialogue || props.vm.uiHints.openDialog));

function resolveStoryImgStyle(rawStyle?: string) {
  const out: Record<string, string> = { maxWidth: '100%' };
  if (!rawStyle) return out;
  const w = rawStyle.match(/width\s*:\s*(\d+px)/i);
  const h = rawStyle.match(/height\s*:\s*(\d+px)/i);
  if (w?.[1]) out.width = w[1];
  if (h?.[1]) out.height = h[1];
  return out;
}

function handleDialogueKey(ev: KeyboardEvent) {
  if (!showDialogue.value) return;
  const tag = (ev.target as HTMLElement | null)?.tagName;
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
  const key = ev.key.toLowerCase();
  if (key === 'i' && dialoguePage.value > 0) {
    ev.preventDefault();
    dialoguePage.value--;
  } else if (key === 'p' && dialoguePage.value < dialoguePages.value.length - 1) {
    ev.preventDefault();
    dialoguePage.value++;
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleDialogueKey);
});

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleDialogueKey);
});

const cellLookup = computed(() => {
  const m = new Map<string, NonNullable<LiveMapStatusPayload['places']>[number]>();
  for (const p of liveMap.value?.places ?? []) {
    if (p.xy) m.set(p.xy.trim().toUpperCase(), p);
  }
  return m;
});
</script>

<template>
  <!-- Dialogue / Opening /div Storyboard Modal -->
  <div
    v-if="showDialogue"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4"
  >
    <div class="dts-story-dialog">
      <div class="b1 flex items-center justify-between px-4 py-2 text-[13px]">
        <span>
          {{
            vm.uiHints.openDialog === 'opening'
              ? '故事序幕 · 欢迎来到常磐虚拟幻境'
              : `事件对白 (${vm.uiHints.dialogue?.id || 'dialogue'})`
          }}
        </span>
        <div class="flex items-center gap-3 text-[11px] font-normal">
          <span v-if="dialoguePages.length > 1" class="linen">
            第 {{ dialoguePage + 1 }} / {{ dialoguePages.length }} 幕
          </span>
          <button
            v-if="dialoguePages.length > 1 && dialoguePage < dialoguePages.length - 1"
            type="button"
            class="grey hover:text-[#98fb98] bg-transparent border-0 cursor-pointer underline"
            @click="emit('cmd', { mode: 'command', command: 'end_dialogue' }); emit('dismissDialogue')"
          >
            跳过
          </button>
        </div>
      </div>

      <div class="p-4">
        <div
          class="dts-story-stage"
          :style="{
            backgroundImage: `linear-gradient(rgba(12,15,14,0.82), rgba(12,15,14,0.88)), url(${assetUrl('/img/profile.gif')})`,
            backgroundPosition: 'center',
            backgroundSize: 'cover',
          }"
        >
          <template v-if="currentDialoguePage">
            <!-- Dialogue with portrait icon (dialogue.htm) -->
            <div v-if="currentDialoguePage.icon" class="flex items-start gap-4 text-left">
              <img
                :src="assetUrl('/' + currentDialoguePage.icon)"
                alt=""
                style="width: 140px; height: 80px; flex-shrink: 0; border: 1px solid #555;"
              />
              <div class="space-y-1.5 leading-relaxed linen flex-1">
                <template v-if="currentDialoguePage.blocks && currentDialoguePage.blocks.length > 0">
                  <template v-for="(blk, bi) in currentDialoguePage.blocks" :key="bi">
                    <div v-if="blk.kind === 'spacer'" class="h-2.5"></div>
                    <img
                      v-else-if="blk.kind === 'image' && blk.src"
                      :src="assetUrl('/' + blk.src)"
                      alt=""
                      class="my-2 border border-[#555]"
                      :style="resolveStoryImgStyle(blk.style)"
                    />
                    <p v-else class="m-0 leading-relaxed">
                      <template v-for="(run, ri) in blk.runs ?? []" :key="ri">
                        <ruby v-if="run.ruby" :class="[run.className, run.bold ? 'b' : '']">
                          {{ run.text }}<rt style="font-size: 9px;">{{ run.ruby }}</rt>
                        </ruby>
                        <span
                          v-else-if="run.heroTitle"
                          class="red b inline-block my-1"
                          style="font-size: 20pt; line-height: 24pt; letter-spacing: 3px;"
                        >
                          {{ run.text }}
                        </span>
                        <span v-else :class="[run.className, run.bold ? 'b' : '']">{{ run.text }}</span>
                      </template>
                    </p>
                  </template>
                </template>
                <p v-else v-for="(line, i) in currentDialoguePage.lines" :key="i" class="m-0">{{ line }}</p>
              </div>
            </div>

            <!-- Centered storyboard slide (/div#op_sht_* opening_story.htm) -->
            <div v-else class="space-y-1.5 text-center leading-relaxed linen">
              <template v-if="currentDialoguePage.blocks && currentDialoguePage.blocks.length > 0">
                <template v-for="(blk, bi) in currentDialoguePage.blocks" :key="bi">
                  <div v-if="blk.kind === 'spacer'" class="h-3"></div>
                  <img
                    v-else-if="blk.kind === 'image' && blk.src"
                    :src="assetUrl('/' + blk.src)"
                    alt=""
                    class="mx-auto my-2 border border-[#444] shadow-md"
                    :style="resolveStoryImgStyle(blk.style)"
                  />
                  <p v-else class="m-0 leading-relaxed">
                    <template v-for="(run, ri) in blk.runs ?? []" :key="ri">
                      <ruby v-if="run.ruby" :class="[run.className, run.bold ? 'b' : '']">
                        {{ run.text }}<rt style="font-size: 9px;">{{ run.ruby }}</rt>
                      </ruby>
                      <span
                        v-else-if="run.heroTitle"
                        class="red b inline-block my-1"
                        style="font-size: 20pt; line-height: 24pt; letter-spacing: 4px;"
                      >
                        {{ run.text }}
                      </span>
                      <span v-else :class="[run.className, run.bold ? 'b' : '']">{{ run.text }}</span>
                    </template>
                  </p>
                </template>
              </template>
              <p v-else v-for="(line, i) in currentDialoguePage.lines" :key="i" class="m-0">{{ line }}</p>
            </div>
          </template>
          <div v-else class="linen leading-relaxed text-center py-8">
            欢迎进入 <span class="yellow">{{ vm.world.plsInfo.name }}</span>！在这场虚拟生存试炼中收集装备、提防禁区，努力活到最后！
          </div>
        </div>
      </div>

      <div class="b3 flex justify-center items-center gap-3 px-4 py-2.5 border-t border-[#2d4a3d]">
        <button
          v-if="dialoguePages.length > 1 && dialoguePage > 0"
          type="button"
          class="dts-classic-btn"
          @click="dialoguePage--"
        >
          [I]上一页
        </button>
        <button
          v-if="dialoguePages.length > 1 && dialoguePage < dialoguePages.length - 1"
          type="button"
          class="b_button bc_black yellow b"
          @click="dialoguePage++"
        >
          [P]下一页
        </button>
        <button
          v-if="dialoguePages.length <= 1 || dialoguePage >= dialoguePages.length - 1"
          type="button"
          class="b_button bc_black lime b"
          @click="emit('cmd', { mode: 'command', command: 'end_dialogue' }); emit('dismissDialogue')"
        >
          {{ vm.uiHints.openDialog === 'opening' ? '进入战场' : '结束对白' }}
        </button>
      </div>
    </div>
  </div>

  <!-- [S] Terminal Modal (Map + BGM + Console) -->
  <div
    v-if="modal === 'terminal'"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
    @click.self="emit('close')"
  >
    <table class="dts-table text-left" style="width: 680px; max-width: 96vw; background: rgba(15, 15, 15, 0.96);">
      <tbody>
        <tr>
          <td class="b1" colspan="2">
            <div class="flex justify-between items-center px-1">
              <span>[S] 子面板 · 战场地图与音响控制</span>
              <button type="button" class="dts-classic-btn" @click="emit('close')">关闭</button>
            </div>
          </td>
        </tr>
        <tr>
          <td class="b3" style="padding: 8px; vertical-align: top;">
            <div v-if="!liveMap" class="yellow text-center py-6">载入实时地图中…</div>
            <div v-else class="overflow-x-auto">
              <table
                class="mx-auto"
                border="1"
                cellspacing="0"
                cellpadding="0"
                :style="{
                  backgroundImage: `url(${assetUrl('/map/neomap.jpg')})`,
                  backgroundRepeat: 'no-repeat',
                  backgroundPosition: 'right bottom',
                  borderCollapse: 'collapse',
                }"
              >
                <tbody>
                  <tr align="center">
                    <td class="map" style="width: 42px; height: 34px;"><div class="nttx">图</div></td>
                    <td v-for="c in liveMap.cols" :key="c" class="map" style="width: 42px; height: 34px;">
                      <div class="nttx">{{ c }}</div>
                    </td>
                  </tr>
                  <tr v-for="r in liveMap.rows" :key="r" align="center">
                    <td class="map" style="width: 42px; height: 34px;"><div class="nttx">{{ r }}</div></td>
                    <td v-for="c in liveMap.cols" :key="`${r}-${c}`" class="map2" style="width: 42px; height: 34px; font-size: 10px;">
                      <span
                        v-if="cellLookup.get(`${r}-${c}`)"
                        :class="[
                          cellLookup.get(`${r}-${c}`)!.status === 'forbidden'
                            ? 'mapspanred'
                            : cellLookup.get(`${r}-${c}`)!.status === 'next_forbidden'
                              ? 'mapspanyellow'
                              : 'mapspanlime',
                          cellLookup.get(`${r}-${c}`)!.id === vm.world.plsInfo.id ? 'underline yellow' : '',
                        ]"
                      >
                        {{ cellLookup.get(`${r}-${c}`)?.name }}
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </td>
          <td class="b3 text-center" style="width: 170px; padding: 8px; vertical-align: top;">
            <div class="b1 py-1 mb-2">BGM 控制</div>
            <div class="grey text-[11px] mb-2">{{ currentTrack?.name || '默认曲目' }}</div>
            <div class="flex justify-center gap-1 mb-3">
              <button type="button" class="dts-classic-btn" @click="stepTrack(-1)">⏮</button>
              <button type="button" class="dts-classic-btn lime" @click="togglePlay">{{ playing ? '⏸' : '▶' }}</button>
              <button type="button" class="dts-classic-btn" @click="stepTrack(1)">⏭</button>
            </div>
            <div class="b1 py-1 mb-1">音量 {{ volume }}%</div>
            <div class="flex justify-center gap-1 mb-3">
              <button type="button" class="dts-classic-btn" @click="adjustVolume(-10)">-10%</button>
              <button type="button" class="dts-classic-btn" @click="adjustVolume(10)">+10%</button>
            </div>
            <div v-if="vm.actions.consolePanel" class="space-y-2 border-t border-[#333] pt-2 text-[11px]">
              <div class="b1 py-1">
                可用信道：
                <span :class="vm.actions.consolePanel.api === 0 ? 'red' : 'lime'">
                  {{ vm.actions.consolePanel.api }} / {{ vm.actions.consolePanel.apis }}
                </span>
              </div>
              <div>
                <div class="grey mb-1">天气控制</div>
                <select
                  :value="vm.actions.consolePanel.weather"
                  class="w-full"
                  @change="
                    emit('cmd', {
                      mode: 'command',
                      command: 'consle_wthchange',
                      cwth: Number(($event.target as HTMLSelectElement).value),
                    });
                    emit('close');
                  "
                >
                  <template v-for="(wName, wId) in sysMeta?.weatherinfo ?? {}" :key="wId">
                    <option v-if="String(wId) !== '18'" :value="Number(wId)">{{ wName }}</option>
                  </template>
                </select>
              </div>
              <div class="flex flex-col gap-1">
                <button
                  v-if="vm.actions.consolePanel.canSearch"
                  type="button"
                  class="dts-classic-btn w-full"
                  @click="showConsoleSearch = !showConsoleSearch"
                >
                  数据检索
                </button>
                <button
                  type="button"
                  class="dts-classic-btn lime w-full"
                  @click="emit('cmd', { mode: 'command', command: 'consle_radar' }); emit('close')"
                >
                  生命探测
                </button>
                <button
                  v-if="!vm.actions.consolePanel.noButton"
                  type="button"
                  class="dts-classic-btn red w-full"
                  @click="emit('cmd', { mode: 'command', command: 'consle_dbutton' }); emit('close')"
                >
                  DON'T PUSH · 危险勿触
                </button>
              </div>
              <div v-if="showConsoleSearch" class="space-y-1 bg-black/80 p-1.5 border border-[#444] text-left">
                <select v-model="csearchKind" class="w-full">
                  <option value="csearch2">查找角色/NPC位置</option>
                  <option value="csearch0">查找物品数量及位置</option>
                  <option value="csearch1">查找陷阱数量及位置</option>
                </select>
                <select v-if="csearchKind === 'csearch2'" v-model.number="csearchType" class="w-full">
                  <template v-for="(tName, tId) in sysMeta?.typeinfo ?? {}" :key="tId">
                    <option v-if="tName" :value="Number(tId)">{{ tName }}</option>
                  </template>
                </select>
                <input v-model="csearchName" type="text" maxlength="20" class="w-full" placeholder="完整名称" @keyup.enter="submitConsoleSearch" />
                <button type="button" class="dts-classic-btn lime w-full" :disabled="!csearchName.trim()" @click="submitConsoleSearch">
                  开始检索
                </button>
              </div>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>

  <!-- [V] Skills Modal -->
  <div
    v-if="modal === 'skills'"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
    @click.self="emit('close')"
  >
    <table class="dts-table text-left" style="width: 680px; max-width: 96vw; max-height: 85vh; display: block; overflow-y: auto; background: rgba(15, 15, 15, 0.96);">
      <tbody>
        <tr>
          <td class="b1" colspan="3">
            <div class="flex justify-between items-center px-1">
              <span>
                [V] 技能表 · 当前剩余技能点：<span class="lime">{{ vm.actor?.skillPoint ?? 0 }}</span>
              </span>
              <button type="button" class="dts-classic-btn" @click="emit('close')">关闭</button>
            </div>
          </td>
        </tr>
        <tr v-if="!vm.actor || vm.actor.skills.length === 0">
          <td class="b3 yellow text-center py-6" colspan="3">暂无习得任何技能，请先选择内定称号。</td>
        </tr>
        <tr v-for="sk in vm.actor?.skills ?? []" :key="sk.id">
          <td class="b2" style="width: 110px;">
            <div class="yellow b">{{ sk.name }}</div>
            <div v-if="sk.maxlvl" class="clan text-[11px]">Lv.{{ sk.lvl ?? 0 }} / {{ sk.maxlvl }}</div>
          </td>
          <td class="b3">
            <div class="linen">{{ sk.descPlain }}</div>
            <div v-if="!sk.unlocked && sk.unlockDesc" class="red text-[11px] mt-1">未解锁：{{ sk.unlockDesc }}</div>
          </td>
          <td class="b3 text-center" style="width: 145px;">
            <div class="flex flex-col items-center gap-1">
              <input
                v-if="sk.numInput"
                v-model.number="numInputs[sk.id]"
                type="number"
                min="1"
                placeholder="1"
                style="width: 56px;"
              />
              <button
                v-if="sk.unlockAction"
                type="button"
                class="dts-classic-btn yellow"
                @click="emit('cmd', { mode: 'revskpts', command: sk.unlockAction })"
              >
                解锁
              </button>
              <button
                v-if="sk.action && !(sk.maxlvl && (sk.lvl ?? 0) >= sk.maxlvl)"
                type="button"
                class="dts-classic-btn lime"
                :disabled="sk.isC37 && !sk.unlocked"
                @click="
                  emit('cmd', {
                    mode: 'revskpts',
                    command: `upgskill_${sk.id}`,
                    ...(sk.numInput ? { [`upgskill_${sk.id}_nums`]: numInputs[sk.id] || 1 } : {}),
                  })
                "
              >
                {{ sk.action }}
              </button>
              <template v-if="sk.choiceOptions && sk.choiceOptions.length > 0">
                <div v-if="sk.currentChoice !== null && sk.currentChoice !== undefined" class="grey text-[10px]">
                  当前：{{ sk.choiceOptions.find((o) => o.value === sk.currentChoice)?.label || sk.currentChoice }}
                </div>
                <select
                  :value="choiceInputs[sk.id] ?? sk.currentChoice ?? String(sk.choiceOptions[0]?.value ?? '')"
                  class="w-32 text-[11px]"
                  @change="choiceInputs[sk.id] = ($event.target as HTMLSelectElement).value"
                >
                  <option v-for="opt in sk.choiceOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
                </select>
                <button
                  type="button"
                  class="dts-classic-btn"
                  @click="
                    emit('cmd', {
                      mode: 'revskpts',
                      command: `swtskill_${sk.id}`,
                      [`${sk.id}upgpara`]: choiceInputs[sk.id] ?? sk.currentChoice ?? String(sk.choiceOptions[0]?.value ?? ''),
                    })
                  "
                >
                  切换
                </button>
              </template>
              <template v-else-if="sk.choice && sk.choice.length > 0">
                <select v-model="choiceInputs[sk.id]" class="w-28 text-[11px]">
                  <option v-for="ch in sk.choice" :key="String(ch)" :value="String(ch)">{{ ch }}</option>
                </select>
                <button
                  type="button"
                  class="dts-classic-btn"
                  @click="
                    emit('cmd', {
                      mode: 'revskpts',
                      command: `swtskill_${sk.id}`,
                      [`${sk.id}upgpara`]: choiceInputs[sk.id] ?? String(sk.choice[0]),
                    })
                  "
                >
                  切换
                </button>
              </template>
              <template v-if="sk.isC37">
                <button
                  v-if="sk.isEmptySlot"
                  type="button"
                  class="dts-classic-btn yellow"
                  @click="emit('cmd', { mode: 'revskpts', command: `drawsk_${sk.id}` })"
                >
                  编译抽取
                </button>
                <button
                  v-else
                  type="button"
                  class="dts-classic-btn clan"
                  @click="emit('cmd', { mode: 'revskpts', command: `recmpsk_${sk.id}` })"
                >
                  重构
                </button>
              </template>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>

  <!-- Radar Results Modal -->
  <div
    v-if="modal === 'radar' && vm.actions.radar"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
    @click.self="emit('close')"
  >
    <table class="dts-table text-center" style="width: 720px; max-width: 96vw; max-height: 82vh; display: block; overflow-y: auto; background: rgba(15, 15, 15, 0.96);">
      <thead>
        <tr>
          <td class="b1" :colspan="Math.max(1, vm.actions.radar.headers.length)">
            <div class="flex justify-between items-center px-2">
              <span>探测器扫描结果</span>
              <button type="button" class="dts-classic-btn" @click="emit('close')">关闭</button>
            </div>
          </td>
        </tr>
        <tr>
          <td v-for="(h, hi) in vm.actions.radar.headers" :key="hi" class="b2">{{ h || '地点' }}</td>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(row, ri) in vm.actions.radar.rows" :key="ri">
          <td v-for="(cell, ci) in row" :key="ci" :class="ci === 0 ? 'b2' : 'b3'">{{ cell }}</td>
        </tr>
      </tbody>
    </table>
  </div>

  <!-- Mercenaries Management Modal (skill_mercpage.htm) -->
  <div
    v-if="modal === 'mercs'"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
    @click.self="emit('close')"
  >
    <table class="dts-table text-left" style="width: 720px; max-width: 96vw; max-height: 85vh; display: block; overflow-y: auto; background: rgba(15, 15, 15, 0.96);">
      <tbody>
        <tr>
          <td class="b1" colspan="2">
            <div class="flex justify-between items-center px-1">
              <span>佣兵管理 · 已雇佣 {{ vm.actor?.mercenaries?.length ?? 0 }} 名</span>
              <button type="button" class="dts-classic-btn" @click="emit('close')">关闭</button>
            </div>
          </td>
        </tr>
        <tr v-if="!vm.actor?.mercenaries || vm.actor.mercenaries.length === 0">
          <td class="b3 grey text-center py-6" colspan="2">你目前没有雇佣佣兵。</td>
        </tr>
        <tr v-for="m in vm.actor?.mercenaries ?? []" :key="String(m.mkey)">
          <td class="b3 text-center" style="width: 155px; vertical-align: middle;">
            <img
              :src="assetUrl('/img/' + m.icon)"
              alt=""
              style="width: 140px; height: 80px; margin: 0 auto;"
              :style="{ filter: m.hp <= 0 ? 'grayscale(100%)' : '' }"
            />
            <div class="yellow b mt-1">{{ m.name }} <span class="clan">{{ m.friendship }}</span></div>
            <div class="text-[11px]">{{ m.hpState }}</div>
          </td>
          <td class="b3 space-y-1.5" style="padding: 8px; vertical-align: top;">
            <div>
              位置：<span class="yellow">{{ m.plsName }}</span>
              <span v-if="m.canCover" class="lime ml-1">(可协战)</span>
            </div>
            <div>
              工资：<span class="yellow">{{ m.paid }} 元</span>
              <span class="grey ml-1">（{{ m.nextPaid }} 次行动后结算）</span>
            </div>
            <div class="flex flex-wrap items-center gap-2 pt-1 border-t border-[#333]">
              <button
                v-if="m.canChase"
                type="button"
                class="dts-classic-btn red"
                :disabled="m.hp <= 0"
                @click="emit('cmd', { mode: 'revskpts', command: 'actskill_c11_merc', c11_mercmkey: m.mkey, c11_mercchase: m.mkey })"
              >
                追击 ({{ m.atkPaid }}元)
              </button>
              <div class="flex items-center gap-1">
                <select
                  :value="mercMoveto[m.mkey] ?? m.pls"
                  class="text-[11px]"
                  @change="mercMoveto[m.mkey] = Number(($event.target as HTMLSelectElement).value)"
                >
                  <option v-for="dest in vm.actions.canMoveTo" :key="dest.id" :value="dest.id">{{ dest.name }}</option>
                </select>
                <button
                  type="button"
                  class="dts-classic-btn lime"
                  :disabled="m.hp <= 0"
                  @click="
                    emit('cmd', {
                      mode: 'revskpts',
                      command: 'actskill_c11_merc',
                      c11_mercmkey: m.mkey,
                      [`c11_merc${m.mkey}moveto`]: mercMoveto[m.mkey] ?? m.pls,
                    })
                  "
                >
                  移动 ({{ m.movePaid }}元)
                </button>
              </div>
              <button
                type="button"
                class="dts-classic-btn"
                @click="emit('cmd', { mode: 'revskpts', command: 'actskill_c11_merc', c11_mercmkey: m.mkey, c11_mercfire: m.mkey })"
              >
                解雇 ({{ m.leaveDesc }})
              </button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
