<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { RouterLink } from 'vue-router';
import type { SystemMetaPayload } from '@contracts';
import GameModals from '@/components/GameModals.vue';
import { assetUrl, legacyUrl } from '@/api/http';
import { useConfigStore } from '@/stores/configStore';
import { useGameStore } from '@/stores/gameStore';

const gameStore = useGameStore();
const configStore = useConfigStore();
const sysMeta = ref<SystemMetaPayload | null>(null);

const activeModal = ref<'terminal' | 'skills' | 'radar' | 'mercs' | null>(null);
const dialogueDismissed = ref(false);

// Sub-panel interactive state
const moveTarget = ref<string>('');
const selectedClub = ref<number>(0);
const mixChecks = ref<number[]>([]);
const mergeA = ref<number>(1);
const mergeB = ref<number>(2);
const buyQty = ref<Record<number, number>>({});
const teamNameInput = ref('');
const teamPassInput = ref('');
const teamModePrompt = ref<'make' | 'join' | null>(null);

// ElementMix state
const emixNums = ref<number[]>([0, 0, 0, 0, 0, 0]);
const emixMaxCap = ref(100);
const emixRatio = ref(55);

// Chat state
const chatMode = ref<'chat' | 'news'>('chat');
const chatType = ref<number>(0);
const chatInput = ref('');
const showEmojis = ref(false);
const sendItemMsg = ref('');
const battleMsg = ref('');
const itembagChecks = ref<number[]>([]);
const traitAddA = ref<number>(0);
const traitAddB = ref<number>(0);
const traitConsumeSlot = ref<number>(0);
const controlInput = ref('');
const renameTarget = ref('');
const renameText = ref('');
const dnName = ref('');
const dnDeath = ref('');
const dnGender = ref<'m' | 'f'>('m');
const dnIcon = ref<number>(0);
const oneOnOneName = ref('');

const renameCandidates = computed(() => {
  if (!actor.value) return [] as Array<{ slot: string; label: string }>;
  const list: Array<{ slot: string; label: string }> = [];
  const eqKeys = ['wep', 'arb', 'arh', 'ara', 'arf', 'art'] as const;
  for (const k of eqKeys) {
    const item = actor.value.equipment[k];
    if (item && item.itms !== 0 && item.itms !== '0' && (k === 'wep' || k === 'arb' ? item.itme > 0 : true)) {
      list.push({ slot: k, label: `${item.itm} (${item.itme}/${item.itms})` });
    }
  }
  for (const bKey of BAG_KEYS) {
    const item = actor.value.bag[bKey];
    if (item && !/^[YZ]/.test(item.itmk)) {
      list.push({ slot: bKey, label: `[${bKey.replace('itm', '')}] ${item.itm} (${item.itme}/${item.itms})` });
    }
  }
  return list;
});

function submitControlInput() {
  const code = controlInput.value;
  controlInput.value = '';
  cmd({ mode: 'control', in_control: code });
}

function submitRenameItem() {
  if (!actions.value?.itemAction || !renameTarget.value) return;
  const kind = actions.value.itemAction.kind;
  const ntitm = actions.value.itemAction.sourceSlot;
  const text = renameText.value;
  const target = renameTarget.value;
  renameText.value = '';
  renameTarget.value = '';
  cmd({ mode: 'item', usemode: kind, ntitm, command: `ren${target}`, rename: text });
}

function submitDeathnote() {
  if (!actions.value?.itemAction) return;
  const item = actions.value.itemAction.sourceSlot;
  cmd({
    mode: 'deathnote',
    item,
    dnname: dnName.value,
    dndeath: dnDeath.value,
    dngender: dnGender.value,
    dnicon: dnIcon.value,
  });
  dnName.value = '';
  dnDeath.value = '';
}

function submitOneOnOne() {
  cmd({ mode: 'oneonone', dnname: oneOnOneName.value });
  oneOnOneName.value = '';
}

function toggleChatMode() {
  chatMode.value = chatMode.value === 'chat' ? 'news' : 'chat';
  if (chatMode.value === 'news') {
    void gameStore.fetchMiniNews();
  }
}

function refreshChatOrNews() {
  if (chatMode.value === 'news') {
    void gameStore.fetchMiniNews();
  } else {
    void gameStore.fetchChat(false);
  }
}

function newsToneClass(tone?: string) {
  switch (tone) {
    case 'red':
      return 'red';
    case 'yellow':
      return 'yellow';
    case 'lime':
      return 'lime';
    case 'clan':
      return 'clan';
    case 'purple':
      return 'purple';
    case 'grey':
      return 'grey';
    case 'rainbow':
      return 'rainbow';
    case 'sienna':
      return 'sienna';
    default:
      return 'linen';
  }
}

function chatToneClass(type: string) {
  switch (String(type)) {
    case '1':
      return 'clan';
    case '2':
      return 'lime';
    case '3':
      return 'red';
    case '4':
    case '5':
      return 'yellow';
    default:
      return 'linen';
  }
}

function parseChatParts(msg: string): Array<{ kind: 'text'; text: string } | { kind: 'emoji'; name: string }> {
  if (!msg) return [];
  const emojiSet = new Set(gameStore.emojis ?? []);
  const parts: Array<{ kind: 'text'; text: string } | { kind: 'emoji'; name: string }> = [];
  const regex = /\[(\w+)\]/g;
  let lastIdx = 0;
  let m: RegExpExecArray | null;
  while ((m = regex.exec(msg)) !== null) {
    if (m.index > lastIdx) {
      parts.push({ kind: 'text', text: msg.slice(lastIdx, m.index) });
    }
    const name = m[1] ?? '';
    if (emojiSet.size === 0 || emojiSet.has(name)) {
      parts.push({ kind: 'emoji', name });
    } else {
      parts.push({ kind: 'text', text: m[0] });
    }
    lastIdx = regex.lastIndex;
  }
  if (lastIdx < msg.length) {
    parts.push({ kind: 'text', text: msg.slice(lastIdx) });
  }
  return parts;
}

function formatClock(ts: number) {
  const d = new Date(ts * 1000);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}

onMounted(async () => {
  await gameStore.initSession();
  const cfg = (gameStore.session?.gamecfg === 2 ? 2 : 1) as 1 | 2;
  sysMeta.value = await configStore.loadSystem(cfg).catch(() => null);
  window.addEventListener('keydown', handleKeydown);
});

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown);
  gameStore.cleanup();
});

const vm = computed(() => gameStore.viewModel);
const actor = computed(() => vm.value?.actor ?? null);
const world = computed(() => vm.value?.world ?? null);
const actions = computed(() => vm.value?.actions ?? null);
const uiHints = computed(() => vm.value?.uiHints ?? null);
const mode = computed(() => actions.value?.mode ?? 'command');
const isCooling = computed(() => gameStore.cooldownLeftMs > 0);

watch(
  () => actions.value?.radar,
  (val) => {
    if (val) activeModal.value = 'radar';
  }
);
watch(
  () => uiHints.value?.dialogue?.id,
  (val) => {
    if (val) dialogueDismissed.value = false;
  }
);
watch(
  () => actions.value?.mode,
  (val) => {
    if (val === 'itemmix') mixChecks.value = [];
  }
);

function cmd(params: Record<string, string | number>) {
  void gameStore.sendCommand(params);
}

function sendBattleCmd(command: string) {
  const payload: Record<string, string | number> = { mode: 'revcombat', command };
  if (battleMsg.value.trim()) {
    payload.message = battleMsg.value.trim();
    battleMsg.value = '';
  }
  cmd(payload);
}

function submitEncase() {
  const payload: Record<string, string | number> = { mode: 'itemmain', command: 'itemencase' };
  for (const idx of itembagChecks.value) {
    payload[`mitm${idx}`] = idx;
  }
  itembagChecks.value = [];
  cmd(payload);
}

function submitMix() {
  let mask = 0;
  for (const idx of mixChecks.value) {
    mask |= 1 << (idx - 1);
  }
  cmd({ mode: 'itemmain', command: 'itemmix', mixmask: mask });
}

function submitElementMix() {
  const activeIdx: number[] = [];
  const activeQty: number[] = [];
  emixNums.value.forEach((n, idx) => {
    if (n > 0) {
      activeIdx.push(idx);
      activeQty.push(n);
    }
  });
  cmd({
    mode: 'itemmain',
    command: 'elementmix',
    emixlist: activeIdx.join(','),
    emixnums: activeQty.join(','),
    change_emax: 1,
    emixitmemax: emixMaxCap.value,
    change_emr: 1,
    emixitmer: emixRatio.value,
  });
}

async function submitChat() {
  if (!chatInput.value.trim()) return;
  const text = chatInput.value;
  chatInput.value = '';
  await gameStore.sendChat(chatType.value, text);
}

function insertEmoji(name: string) {
  chatInput.value += `[${name}]`;
  showEmojis.value = false;
}

function handleKeydown(ev: KeyboardEvent) {
  const tag = (ev.target as HTMLElement | null)?.tagName;
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
  const dialogueOpen = !dialogueDismissed.value && Boolean(uiHints.value?.dialogue || uiHints.value?.openDialog);
  if (dialogueOpen) return;
  if (!vm.value || !actor.value || actor.value.hp <= 0 || gameStore.busy || isCooling.value) return;

  const key = ev.key.toLowerCase();
  if (key === 's') {
    ev.preventDefault();
    activeModal.value = activeModal.value === 'terminal' ? null : 'terminal';
    return;
  }
  if (key === 'v') {
    ev.preventDefault();
    activeModal.value = activeModal.value === 'skills' ? null : 'skills';
    return;
  }

  const enc = actions.value?.encounter;
  if (enc) {
    if (enc.kind === 'enemy') {
      const atk1 = actions.value?.attackTypes?.[0];
      const atk2 = actions.value?.attackTypes?.[1];
      if (key === 'z' && atk1) {
        ev.preventDefault();
        sendBattleCmd(atk1.id);
      } else if (key === 'a' && atk2) {
        ev.preventDefault();
        sendBattleCmd(atk2.id);
      } else if (key === 'c' && enc.canSwapWeapon) {
        ev.preventDefault();
        cmd({ mode: 'revcombat', command: 'changewep' });
      } else if (key === 'x') {
        ev.preventDefault();
        cmd({ mode: 'revcombat', command: 'back' });
      }
      return;
    }
    if (enc.kind === 'result' || enc.kind === 'neut') {
      if (key === 'z') {
        ev.preventDefault();
        cmd({ mode: 'command', command: 'back' });
      }
      return;
    }
    if (enc.kind === 'teammate') {
      if (key === 'z') {
        ev.preventDefault();
        cmd({ mode: 'senditem', command: 'back' });
      }
      return;
    }
    if (enc.kind === 'corpse') {
      if (key === 'z') {
        ev.preventDefault();
        const hasMoney = enc.corpseItems.some((c) => 'amount' in c);
        cmd({ mode: 'corpse', command: hasMoney ? 'money' : 'back' });
      } else if (key === 'x') {
        ev.preventDefault();
        cmd({ mode: 'corpse', command: 'back' });
      }
      return;
    }
  }

  if (actions.value?.hasPendingItem || actor.value.bag.itm0) {
    const prompt = actions.value?.itemPrompt;
    if (prompt === 'itemmerge0') {
      if (key === 'x') {
        ev.preventDefault();
        cmd({ mode: 'itemmain', command: 'itemmerge', merge1: 0, merge2: 'n' });
      }
      return;
    }
    if (prompt === 'itemdrop0') {
      if (key === 'x') {
        ev.preventDefault();
        cmd({ mode: 'itemmain', command: 'dropitm0' });
      }
      return;
    }
    if (key === 'z') {
      ev.preventDefault();
      cmd({ mode: 'itemmain', command: 'itemget' });
    } else if (key === 'a') {
      ev.preventDefault();
      cmd({ mode: 'command', command: 'itm0' });
    } else if (key === 'c' && actor.value.clubId === 20) {
      ev.preventDefault();
      cmd({ mode: 'itemmain', command: 'split_itm0' });
    } else if (key === 'x') {
      ev.preventDefault();
      cmd({ mode: 'itemmain', command: 'dropitm0' });
    }
    return;
  }

  if (mode.value === 'rest') {
    if (key === 'z') {
      ev.preventDefault();
      cmd({ mode: 'rest', command: 'rest' });
    } else if (key === 'x') {
      ev.preventDefault();
      cmd({ mode: 'rest', command: 'back' });
    }
    return;
  }

  if (mode.value === 'command') {
    if (key === 'z') {
      ev.preventDefault();
      cmd({ mode: 'command', command: ev.shiftKey ? 'searchback' : 'search' });
    } else if (key === 'c') {
      ev.preventDefault();
      cmd({ mode: 'itemmain', command: 'changewep' });
    } else if (key === 'q') {
      ev.preventDefault();
      cmd({ mode: 'command', command: 'rest1' });
    } else if (key === 'w') {
      ev.preventDefault();
      cmd({ mode: 'command', command: 'rest2' });
    } else if (key === 'e' && actions.value?.canRestHospital) {
      ev.preventDefault();
      cmd({ mode: 'command', command: 'rest3' });
    } else if (key === 'a' && actions.value?.canShop) {
      ev.preventDefault();
      cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_shop' });
    } else if (['1', '2', '3', '4', '5', '6'].includes(key)) {
      const slot = actor.value.bag[`itm${key}` as 'itm1'];
      if (slot) {
        ev.preventDefault();
        cmd({ mode: 'command', command: `itm${key}` });
      }
    }
  }
}

const hpClipTop = computed(() => {
  if (!actor.value || !actor.value.mhp) return 156;
  const ratio = Math.max(0, Math.min(1, actor.value.hp / actor.value.mhp));
  return 5 + Math.floor(151 * (1 - ratio));
});
const spClipTop = computed(() => {
  if (!actor.value || !actor.value.msp) return 156;
  const ratio = Math.max(0, Math.min(1, actor.value.sp / actor.value.msp));
  return 5 + Math.floor(151 * (1 - ratio));
});
const hpColorClass = computed(() => {
  if (!actor.value) return 'clan';
  if (actor.value.hp <= actor.value.mhp * 0.2) return 'red';
  if (actor.value.hp <= actor.value.mhp * 0.5) return 'yellow';
  return 'clan';
});
const spColorClass = computed(() => {
  if (!actor.value) return 'clan';
  if (actor.value.sp <= actor.value.msp * 0.2) return 'grey';
  if (actor.value.sp <= actor.value.msp * 0.5) return 'yellow';
  return 'clan';
});
const ssColorClass = computed(() => {
  if (!actor.value) return 'red';
  if (actor.value.ss <= actor.value.mss * 0.2) return 'red';
  if (actor.value.ss <= actor.value.mss * 0.5) return 'yellow';
  return 'clan';
});

const BAG_KEYS = ['itm1', 'itm2', 'itm3', 'itm4', 'itm5', 'itm6'] as const;
const EQUIP_ROWS = [
  { key: 'wep', offCmd: 'offwep', emptyLabel: '武器', emptyName: '空手' },
  { key: 'arb', offCmd: 'offarb', emptyLabel: '身体防具', emptyName: '内衣' },
  { key: 'arh', offCmd: 'offarh', emptyLabel: '头部装备', emptyName: '无' },
  { key: 'ara', offCmd: 'offara', emptyLabel: '手臂装备', emptyName: '无' },
  { key: 'arf', offCmd: 'offarf', emptyLabel: '足部装备', emptyName: '无' },
  { key: 'art', offCmd: 'offart', emptyLabel: '饰物', emptyName: '无' },
] as const;

const bgStyle = computed(() => {
  if (!world.value) return {};
  const bgPls = world.value.plsInfo.bgPls ?? world.value.plsInfo.id ?? 0;
  return {
    backgroundImage: `url(${assetUrl(`/img/location/${bgPls}.jpg`)})`,
    backgroundPosition: 'center',
    backgroundSize: 'cover',
    backgroundAttachment: 'fixed',
  };
});
</script>

<template>
  <div class="mx-auto max-w-[1060px] pb-6 relative" :style="bgStyle">
    <!-- Top Right Latency & Transport Status HUD -->
    <div
      style="position: fixed; top: 8px; right: 12px; z-index: 90; padding: 3px 9px; background: rgba(17,17,17,0.82); border: 1px solid #444; font-size: 12px;"
    >
      <span
        class="inline-block w-2 h-2 rounded-full mr-1 align-middle"
        :style="{ backgroundColor: gameStore.wsConnected ? '#0f0' : '#ff0' }"
      ></span>
      <span class="linen">
        {{ gameStore.wsConnected ? 'WS直连' : 'HTTP同步' }} ·
        {{ gameStore.wsLatencyMs !== null ? `${gameStore.wsLatencyMs}ms` : '--' }}
      </span>
      <a :href="legacyUrl('/game.php')" class="grey ml-2 underline">[切传统页]</a>
    </div>

    <div v-if="gameStore.loading" class="yellow py-8">正在连接虚拟战场通道…</div>

    <div v-else-if="!gameStore.session" class="py-8 space-y-3">
      <div class="yellow b">尚未登录或登录会话已过期，无法载入对局战场。</div>
      <div v-if="gameStore.error" class="red text-[12px]">{{ gameStore.error }}</div>
      <div class="flex justify-center gap-3">
        <RouterLink to="/" class="b_button bc_black lime b">返回首页登录</RouterLink>
        <a :href="legacyUrl('/game.php')" class="b_button bc_black grey">访问传统页 (game.php)</a>
      </div>
    </div>

    <div v-else-if="!gameStore.session.inGame" class="py-8 space-y-3">
      <div class="yellow b">当前房间没有存活中的角色，请先入场激活。</div>
      <RouterLink to="/entry" class="b_button bc_black lime b">前往入场登记 (/entry)</RouterLink>
    </div>

    <!-- Death / Round Ended Screen (ending.htm) -->
    <template v-else-if="gameStore.endState && (gameStore.endState.ended || (actor && actor.hp <= 0))">
      <table class="dts-table mx-auto text-left" style="width: 580px; background: rgba(17,17,17,0.92);">
        <tbody>
          <tr><td class="b1" colspan="2">{{ gameStore.endState.title }}</td></tr>
          <tr v-if="gameStore.endState.deadInfo">
            <td class="b3 text-center" style="width: 155px;">
              <img
                :src="assetUrl('/img/' + gameStore.endState.deadInfo.avatar)"
                style="width: 140px; height: 80px; filter: grayscale(100%); margin: 0 auto;"
              />
            </td>
            <td class="b3 space-y-1.5" style="padding: 10px;">
              <div class="red b">{{ gameStore.endState.deadInfo.info }}</div>
              <div>死亡时间：{{ gameStore.endState.deadInfo.time }}</div>
              <div v-if="gameStore.endState.deadInfo.killer">
                凶手：<span class="yellow">{{ gameStore.endState.deadInfo.killer }}</span>
              </div>
              <div class="grey">遗言：{{ gameStore.endState.deadInfo.motto || '无' }}</div>
            </td>
          </tr>
          <tr>
            <td class="b2">战绩统计</td>
            <td class="b3">
              {{ gameStore.endState.flag.number }} 号 · 击杀 <span class="red">{{ gameStore.endState.flag.killNum }}</span> 人 ·
              本局结局：{{ gameStore.endState.flag.winmodeLabel }}
              <span v-if="gameStore.endState.flag.winner" class="yellow ml-1">({{ gameStore.endState.flag.winner }})</span>
            </td>
          </tr>
          <tr>
            <td class="b3 text-center" colspan="2" style="padding: 10px;">
              <div class="flex justify-center gap-3">
                <RouterLink to="/winner" class="b_button bc_black">历史优胜者</RouterLink>
                <RouterLink to="/" class="b_button bc_black yellow">返回游戏首页</RouterLink>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- Classic game.htm 2-Column Layout (720px Main + 300px Right Command Log) -->
    <template v-else-if="vm && world && actor && actions && uiHints">
      <div v-if="gameStore.error" class="red b mb-2 bg-black/80 p-1.5">{{ gameStore.error }}</div>

      <table border="0" cellspacing="8" cellpadding="0" class="mx-auto" style="background: rgba(8, 8, 8, 0.58);">
        <tbody>
          <tr valign="top">
            <!-- LEFT COLUMN: Battle / Encounter OR Classic Profile (720px) -->
            <td style="width: 720px; vertical-align: top;">
              <!-- Encounter / Battle / Corpse Mode -->
              <table v-if="actions.encounter" class="dts-table text-left" style="width: 720px;">
                <tbody>
                  <tr>
                    <td class="b1" colspan="4">
                      <span class="red b text-[15px]">{{ actions.encounter.battleTitle || '遭遇战' }}</span> ·
                      <span class="yellow">{{ actions.encounter.typeLabel }} {{ actions.encounter.name }}</span>
                      (Lv.{{ actions.encounter.lvl }})
                      <span v-if="actions.encounter.battleTurns" class="clan ml-2">回合 {{ actions.encounter.battleTurns }}</span>
                    </td>
                  </tr>
                  <tr>
                    <td rowspan="5" class="b3 text-center" style="width: 155px;">
                      <img
                        v-if="actions.encounter.avatar"
                        :src="assetUrl('/img/' + actions.encounter.avatar)"
                        style="width: 140px; height: 80px; margin: 0 auto;"
                        :style="{ filter: actions.encounter.kind === 'corpse' ? 'grayscale(100%)' : '' }"
                      />
                    </td>
                    <td class="b2" style="width: 90px;">生命状态</td>
                    <td class="b3 red">{{ actions.encounter.hpState }}</td>
                    <td class="b3 grey">怒气：{{ actions.encounter.rageState }}</td>
                  </tr>
                  <tr>
                    <td class="b2">体力 / 受伤</td>
                    <td class="b3">{{ actions.encounter.spState }}</td>
                    <td class="b3">{{ actions.encounter.hurt || '无明显伤势' }}</td>
                  </tr>
                  <tr>
                    <td class="b2">对手装备</td>
                    <td class="b3 yellow" colspan="2">{{ actions.encounter.weapon || '未知' }}</td>
                  </tr>
                  <tr>
                    <td class="b2">姿态 / 策略</td>
                    <td class="b3" colspan="2">
                      <span>{{ actions.encounter.poseLabel || '-' }} / {{ actions.encounter.tacLabel || '-' }}</span>
                      <span v-if="actions.encounter.enemySkills && actions.encounter.enemySkills.length > 0" class="cyan ml-2">
                        [技能: {{ actions.encounter.enemySkills.join('、') }}]
                      </span>
                    </td>
                  </tr>
                  <tr>
                    <td class="b2">行动选择</td>
                    <td class="b3" colspan="2" style="padding: 8px;">
                      <template v-if="actions.encounter.kind === 'enemy'">
                        <div class="mb-2 flex items-center gap-2">
                          <span class="grey">大喊：</span>
                          <input v-model="battleMsg" size="28" maxlength="60" placeholder="向对手喊话（可选）" />
                        </div>
                        <div class="flex flex-wrap gap-2">
                          <button
                            v-for="(atk, aIdx) in actions.attackTypes"
                            :key="atk.id"
                            type="button"
                            class="b_button bc_black red b"
                            :disabled="gameStore.busy"
                            @click="sendBattleCmd(atk.id)"
                          >
                            [{{ aIdx === 0 ? 'Z' : 'A' }}]{{ atk.name }}
                          </button>
                          <button
                            v-if="actions.encounter.canSwapWeapon"
                            type="button"
                            class="dts-classic-btn yellow"
                            :disabled="gameStore.busy"
                            @click="cmd({ mode: 'revcombat', command: 'changewep' })"
                          >
                            [C]切换武器
                          </button>
                          <button
                            type="button"
                            class="dts-classic-btn"
                            :disabled="gameStore.busy"
                            @click="cmd({ mode: 'revcombat', command: 'back' })"
                          >
                            [X]逃跑
                          </button>
                        </div>
                        <div v-if="actions.encounter.battleSkills && actions.encounter.battleSkills.length > 0" class="flex flex-wrap gap-1.5 mt-2 pt-2 border-t border-[#333]">
                          <button
                            v-for="bsk in actions.encounter.battleSkills"
                            :key="bsk.id"
                            type="button"
                            class="dts-classic-btn cyan"
                            :disabled="gameStore.busy || bsk.disabled"
                            :tooltip="bsk.descPlain || undefined"
                            @click="sendBattleCmd(bsk.cmd)"
                          >
                            「{{ bsk.name }}」
                          </button>
                        </div>
                      </template>
                      <template v-else-if="actions.encounter.kind === 'result'">
                        <div class="flex flex-wrap items-center gap-2">
                          <span class="yellow">
                            {{ actions.encounter.isChase ? '敌人试图拉扯战线！点击确定进入下一回合' : '本次战斗交锋已结束' }}
                          </span>
                          <button
                            type="button"
                            class="b_button bc_black lime b"
                            :disabled="gameStore.busy"
                            @click="cmd({ mode: 'command', command: 'back' })"
                          >
                            [Z]确定
                          </button>
                        </div>
                      </template>
                      <template v-else-if="actions.encounter.kind === 'neut'">
                        <div class="flex flex-wrap items-center gap-2">
                          <span class="linen">对方似乎没有敌意。</span>
                          <button
                            type="button"
                            class="b_button bc_black lime"
                            :disabled="gameStore.busy"
                            @click="cmd({ mode: 'command', command: 'back' })"
                          >
                            [Z]返回
                          </button>
                        </div>
                      </template>
                      <template v-else-if="actions.encounter.kind === 'teammate'">
                        <div class="flex flex-wrap items-center gap-2">
                          <input v-model="sendItemMsg" size="20" maxlength="60" placeholder="附带留言…" />
                          <template v-for="bKey in BAG_KEYS" :key="bKey">
                            <button
                              v-if="actor.bag[bKey]"
                              type="button"
                              class="dts-classic-btn"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'senditem', command: bKey, message: sendItemMsg })"
                            >
                              赠予 {{ actor.bag[bKey]?.itm || bKey }}
                            </button>
                          </template>
                          <button type="button" class="dts-classic-btn" :disabled="gameStore.busy" @click="cmd({ mode: 'senditem', command: 'back' })">[Z]离开</button>
                        </div>
                      </template>
                      <template v-else-if="actions.encounter.kind === 'corpse'">
                        <div class="space-y-2">
                          <div class="flex flex-wrap gap-1.5">
                            <template v-for="(cItem, cIdx) in actions.encounter.corpseItems" :key="cIdx">
                              <button
                                v-if="'amount' in cItem"
                                type="button"
                                class="dts-classic-btn gold"
                                :disabled="gameStore.busy"
                                @click="cmd({ mode: 'corpse', command: 'money' })"
                              >
                                [Z]拾取金钱 ({{ cItem.amount }}元)
                              </button>
                              <button
                                v-else
                                type="button"
                                class="dts-classic-btn lime"
                                :disabled="gameStore.busy"
                                @click="cmd({ mode: 'corpse', command: cItem.slot })"
                              >
                                拾取 {{ cItem.displayName || cItem.itm }} ({{ cItem.itme }}/{{ cItem.itms }})
                              </button>
                            </template>
                          </div>
                          <div class="flex flex-wrap gap-1.5 pt-1 border-t border-[#333]">
                            <button
                              v-if="actions.encounter.corpseOptions?.club20Split"
                              type="button"
                              class="dts-classic-btn clan"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'corpse', command: 'element_split' })"
                            >
                              提炼元素
                            </button>
                            <button
                              v-if="actions.encounter.corpseOptions?.club20Zombie"
                              type="button"
                              class="dts-classic-btn purple"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'corpse', command: 'c20_zombie' })"
                            >
                              转化灵俑
                            </button>
                            <button
                              v-if="actions.encounter.corpseOptions?.allowDestroy"
                              type="button"
                              class="dts-classic-btn red"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'corpse', command: 'destory' })"
                            >
                              销毁尸体
                            </button>
                            <button
                              v-if="actions.encounter.corpseOptions?.canCstick"
                              type="button"
                              class="dts-classic-btn yellow"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'corpse', command: 'cstick' })"
                            >
                              抡起尸体
                            </button>
                            <button
                              v-if="actions.encounter.corpseOptions?.canPickpocket"
                              type="button"
                              class="dts-classic-btn"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'corpse', command: 'pickpocket' })"
                            >
                              置入物品
                            </button>
                            <button
                              v-if="actions.encounter.corpseOptions?.canLootDepot"
                              type="button"
                              class="dts-classic-btn clan"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'corpse', command: 'loot_depot' })"
                            >
                              转移安全箱权限
                            </button>
                            <button
                              type="button"
                              class="dts-classic-btn"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'corpse', command: 'back' })"
                            >
                              [X]离开尸体
                            </button>
                          </div>
                        </div>
                      </template>
                    </td>
                  </tr>
                </tbody>
              </table>

              <!-- Authentic profile.htm Player Sheet (7 columns x 10 rows, 720px) -->
              <template v-else>
                <table class="dts-table" style="width: 720px; table-layout: fixed;">
                  <tbody>
                    <tr>
                      <td colspan="3" class="b1" style="width: 214px;">
                        {{ actor.nick ? `${actor.nick} ` : '' }}{{ actor.name }}
                      </td>
                      <td colspan="1" class="b1" style="width: 151px;">{{ actor.sex }}{{ actor.sNo }}号</td>
                      <td colspan="2" class="b1" style="width: 140px;">天气:{{ sysMeta?.weatherinfo?.[String(world.weather)] || world.weather }}</td>
                      <td colspan="1" class="b1" style="width: 215px;">
                        第{{ world.gamenum }}局
                        <span v-if="world.gamestate === 40" class="yellow ml-1">连斗</span>
                        <span v-if="world.gamestate === 50" class="red ml-1">死斗</span>
                      </td>
                    </tr>
                    <tr>
                      <td rowspan="4" colspan="2" class="b3" style="width: 150px; padding: 3px;">
                        <img
                          :src="assetUrl('/img/' + actor.avatar)"
                          style="width: 140px; height: 80px; margin: 0 auto;"
                          :style="{ filter: actor.hp <= 0 ? 'grayscale(100%)' : '' }"
                        />
                      </td>
                      <td class="b2" style="width: 64px;">
                        <span :class="actor.clubId === 20 ? 'rainbow' : ''">{{ actor.clubId === 20 ? '元素阶' : '等级' }}</span>
                      </td>
                      <td class="b3" style="width: 151px;">{{ actor.clubId === 20 ? '∞' : `Lv. ${actor.lvl}` }}</td>
                      <td class="b2" style="width: 55px;" :class="actor.proficiency.wp >= 100 ? '' : 'grey'">殴熟</td>
                      <td class="b3" style="width: 85px;">{{ actor.proficiency.wp }}</td>
                      <td rowspan="9" class="b3" style="width: 215px; padding: 0; vertical-align: middle;">
                        <div
                          style="position: relative; width: 215px; height: 160px; margin: 0 auto;"
                          :tooltip="actor.inf ? `消耗${actor.infSp ?? 50}点体力，点击红色准星图标包扎伤口` : undefined"
                        >
                          <div style="position: relative; width: 215px; height: 160px; overflow: hidden;">
                            <div
                              style="position: absolute; top: 0; left: 0; width: 160px; height: 160px; background-repeat: no-repeat; background-position: right top;"
                              :style="{ backgroundImage: `url(${assetUrl('/img/state1.gif')})` }"
                            >
                              <img
                                :src="assetUrl('/img/yellow2.gif')"
                                alt=""
                                style="position: absolute; top: 0; left: 105px; width: 55px; height: 160px; z-index: 1; pointer-events: none;"
                                :style="{ clipPath: `inset(${spClipTop}px 0px 0px 0px)` }"
                              />
                            </div>
                            <div
                              style="position: absolute; top: 0; left: 160px; width: 55px; height: 160px; background-repeat: no-repeat; background-position: left top; z-index: 1;"
                              :style="{ backgroundImage: `url(${assetUrl('/img/state2.gif')})` }"
                            >
                              <img
                                :src="assetUrl('/img/red2.gif')"
                                alt=""
                                style="position: absolute; top: 0; left: 0; width: 55px; height: 160px; pointer-events: none;"
                                :style="{ clipPath: `inset(${hpClipTop}px 0px 0px 0px)` }"
                              />
                            </div>
                            <div style="position: absolute; top: 0; left: 0; width: 215px; height: 160px; z-index: 10;">
                              <img
                                :src="assetUrl(/[hbaf]/.test(actor.inf) ? '/img/injured.gif' : '/img/injured2.gif')"
                                alt=""
                                style="position: absolute; top: 0px; left: 10px; width: 84px; height: 20px;"
                              />
                              <img
                                :src="assetUrl(actor.inf.includes('p') ? '/img/p.gif' : '/img/p2.gif')"
                                alt=""
                                style="position: absolute; top: 20px; left: 4px; width: 98px; height: 20px;"
                                :class="actor.inf.includes('p') && actor.clubId === 16 && mode === 'command' ? 'cursor-pointer' : ''"
                                @click="actor.inf.includes('p') && actor.clubId === 16 && mode === 'command' && cmd({ mode: 'special', command: 'infp' })"
                              />
                              <img
                                :src="assetUrl(actor.inf.includes('u') ? '/img/u.gif' : '/img/u2.gif')"
                                alt=""
                                style="position: absolute; top: 40px; left: 11px; width: 81px; height: 20px;"
                                :class="actor.inf.includes('u') && actor.clubId === 16 && mode === 'command' ? 'cursor-pointer' : ''"
                                @click="actor.inf.includes('u') && actor.clubId === 16 && mode === 'command' && cmd({ mode: 'special', command: 'infu' })"
                              />
                              <img
                                :src="assetUrl(actor.inf.includes('i') ? '/img/i.gif' : '/img/i2.gif')"
                                alt=""
                                style="position: absolute; top: 60px; left: 13px; width: 77px; height: 20px;"
                                :class="actor.inf.includes('i') && actor.clubId === 16 && mode === 'command' ? 'cursor-pointer' : ''"
                                @click="actor.inf.includes('i') && actor.clubId === 16 && mode === 'command' && cmd({ mode: 'special', command: 'infi' })"
                              />
                              <img
                                :src="assetUrl(actor.inf.includes('e') ? '/img/e.gif' : '/img/e2.gif')"
                                alt=""
                                style="position: absolute; top: 80px; left: 2px; width: 101px; height: 20px;"
                                :class="actor.inf.includes('e') && actor.clubId === 16 && mode === 'command' ? 'cursor-pointer' : ''"
                                @click="actor.inf.includes('e') && actor.clubId === 16 && mode === 'command' && cmd({ mode: 'special', command: 'infe' })"
                              />
                              <img
                                :src="assetUrl(actor.inf.includes('w') ? '/img/w.gif' : '/img/w2.gif')"
                                alt=""
                                style="position: absolute; top: 100px; left: 3px; width: 100px; height: 20px;"
                                :class="actor.inf.includes('w') && actor.clubId === 16 && mode === 'command' ? 'cursor-pointer' : ''"
                                @click="actor.inf.includes('w') && actor.clubId === 16 && mode === 'command' && cmd({ mode: 'special', command: 'infw' })"
                              />
                              <img
                                v-if="actor.inf.includes('h')"
                                :src="assetUrl('/img/hurt.gif')"
                                alt="头部受伤"
                                title="点击包扎头部伤口"
                                style="position: absolute; top: 0px; left: 121px; width: 37px; height: 37px;"
                                :class="mode === 'command' ? 'cursor-pointer' : ''"
                                @click="mode === 'command' && cmd({ mode: 'special', command: 'infh' })"
                              />
                              <img
                                v-if="actor.inf.includes('b')"
                                :src="assetUrl('/img/hurt.gif')"
                                alt="胸部受伤"
                                title="点击包扎胸部伤口"
                                style="position: absolute; top: 43px; left: 121px; width: 37px; height: 37px;"
                                :class="mode === 'command' ? 'cursor-pointer' : ''"
                                @click="mode === 'command' && cmd({ mode: 'special', command: 'infb' })"
                              />
                              <img
                                v-if="actor.inf.includes('a')"
                                :src="assetUrl('/img/hurt.gif')"
                                alt="腕部受伤"
                                title="点击包扎腕部伤口"
                                style="position: absolute; top: 17px; left: 102px; width: 37px; height: 37px;"
                                :class="mode === 'command' ? 'cursor-pointer' : ''"
                                @click="mode === 'command' && cmd({ mode: 'special', command: 'infa' })"
                              />
                              <img
                                v-if="actor.inf.includes('f')"
                                :src="assetUrl('/img/hurt.gif')"
                                alt="足部受伤"
                                title="点击包扎足部伤口"
                                style="position: absolute; top: 111px; left: 121px; width: 37px; height: 37px;"
                                :class="mode === 'command' ? 'cursor-pointer' : ''"
                                @click="mode === 'command' && cmd({ mode: 'special', command: 'inff' })"
                              />
                              <img
                                v-if="actor.hp <= 0"
                                :src="assetUrl('/img/dead.gif')"
                                alt="DEAD"
                                style="position: absolute; top: 120px; left: 6px; width: 94px; height: 40px;"
                              />
                              <img
                                v-else-if="actor.hp <= actor.mhp * 0.2"
                                :src="assetUrl('/img/danger.gif')"
                                alt="DANGER"
                                style="position: absolute; top: 120px; left: 5px; width: 95px; height: 37px;"
                              />
                              <img
                                v-else-if="actor.hp <= actor.mhp * 0.5 || actor.inf !== ''"
                                :src="assetUrl('/img/caution.gif')"
                                alt="CAUTION"
                                style="position: absolute; top: 120px; left: 5px; width: 95px; height: 36px;"
                              />
                              <img
                                v-else
                                :src="assetUrl('/img/fine.gif')"
                                alt="FINE"
                                style="position: absolute; top: 120px; left: 12px; width: 81px; height: 38px;"
                              />
                            </div>
                          </div>
                        </div>
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">
                        <span :class="actor.clubId === 20 ? 'rainbow' : ''">{{ actor.clubId === 20 ? '元素积累' : '经验值' }}</span>
                      </td>
                      <td class="b3">{{ actor.clubId === 20 ? actor.exp : `${actor.exp} / ${actor.upexp}` }}</td>
                      <td class="b2" :class="actor.proficiency.wk >= 100 ? '' : 'grey'">斩熟</td>
                      <td class="b3">{{ actor.proficiency.wk }}</td>
                    </tr>
                    <tr>
                      <td class="b2">队伍</td>
                      <td class="b3">{{ actor.teamId && world.gamestate < 40 ? actor.teamId : '无' }}</td>
                      <td class="b2" :class="actor.proficiency.wg >= 100 ? '' : 'grey'">射熟</td>
                      <td class="b3">{{ actor.proficiency.wg }}</td>
                    </tr>
                    <tr>
                      <td class="b2">内定称号</td>
                      <td class="b3">
                        <template v-if="actor.clubId !== 0">{{ actor.clubName }}</template>
                        <select
                          v-else-if="actor.clubAvailable && actor.clubAvailable.length > 0"
                          v-model.number="selectedClub"
                          :disabled="gameStore.busy || mode !== 'command'"
                          style="max-width: 138px;"
                          @change="
                            if (selectedClub) {
                              const picked = selectedClub;
                              selectedClub = 0;
                              cmd({ mode: 'special', command: `clubsel${picked}` });
                            }
                          "
                        >
                          <option :value="0">暂未选择</option>
                          <optgroup
                            v-if="actor.clubAvailable.some((c) => c.group === 'normal')"
                            label="普通称号"
                          >
                            <option
                              v-for="c in actor.clubAvailable.filter((x) => x.group === 'normal' && x.id !== 0)"
                              :key="`n-${c.id}`"
                              :value="c.id"
                            >
                              {{ c.name }}
                            </option>
                          </optgroup>
                          <optgroup
                            v-if="actor.clubAvailable.some((c) => c.group === 'special')"
                            label="特殊称号"
                          >
                            <option
                              v-for="c in actor.clubAvailable.filter((x) => x.group === 'special' && x.id !== 0)"
                              :key="`s-${c.id}`"
                              :value="c.id"
                            >
                              {{ c.name }}
                            </option>
                          </optgroup>
                          <option
                            v-for="c in actor.clubAvailable.filter((x) => !x.group && x.id !== 0)"
                            :key="`o-${c.id}`"
                            :value="c.id"
                          >
                            {{ c.name }}
                          </option>
                        </select>
                        <span v-else class="grey">无</span>
                      </td>
                      <td class="b2" :class="actor.proficiency.wc >= 100 ? '' : 'grey'">投熟</td>
                      <td class="b3">{{ actor.proficiency.wc }}</td>
                    </tr>
                    <tr>
                      <td class="b2" style="width: 70px;">攻击力</td>
                      <td class="b3" style="width: 80px;" :tooltip="actor.attDetail || undefined">{{ actor.att }}</td>
                      <td class="b2">金钱</td>
                      <td class="b3">{{ actor.money }} 元</td>
                      <td class="b2" :class="actor.proficiency.wd >= 100 ? '' : 'grey'">爆熟</td>
                      <td class="b3">{{ actor.proficiency.wd }}</td>
                    </tr>
                    <tr>
                      <td class="b2">防御力</td>
                      <td class="b3" :tooltip="actor.defDetail || undefined">{{ actor.def }}</td>
                      <td class="b2">受伤状态</td>
                      <td class="b3">
                        <template v-if="actor.infList.length > 0">
                          <span class="red">{{ actor.infList.map((i) => i.label).join(' ') }}</span>
                        </template>
                        <span v-else>无</span>
                      </td>
                      <td class="b2" :class="actor.proficiency.wf >= 100 ? '' : 'grey'">灵熟</td>
                      <td class="b3">{{ actor.proficiency.wf }}</td>
                    </tr>
                    <tr>
                      <td class="b2">基础姿态</td>
                      <td class="b3">
                        <select
                          :value="actor.pose.id"
                          :tooltip="actor.pose.tip || undefined"
                          :disabled="mode !== 'command'"
                          style="max-width: 74px;"
                          @change="cmd({ mode: 'special', command: `pose${($event.target as HTMLSelectElement).value}` })"
                        >
                          <option v-for="pid in actor.pose.options" :key="pid" :value="pid">
                            {{ sysMeta?.poseinfo?.[String(pid)] || `姿态${pid}` }}
                          </option>
                        </select>
                      </td>
                      <td class="b2">体力</td>
                      <td class="b3"><span :class="spColorClass">{{ actor.sp }} / {{ actor.msp }}</span></td>
                      <td class="b2">怒气</td>
                      <td class="b3"><span :class="actor.rage >= 30 ? 'yellow' : ''">{{ actor.rage }}</span></td>
                    </tr>
                    <tr>
                      <td class="b2">应战策略</td>
                      <td class="b3">
                        <select
                          :value="actor.tactic.id"
                          :tooltip="actor.tactic.tip || undefined"
                          :disabled="mode !== 'command'"
                          style="max-width: 74px;"
                          @change="cmd({ mode: 'special', command: `tac${($event.target as HTMLSelectElement).value}` })"
                        >
                          <option v-for="tid in actor.tactic.options" :key="tid" :value="tid">
                            {{ sysMeta?.tacinfo?.[String(tid)] || `策略${tid}` }}
                          </option>
                        </select>
                      </td>
                      <td class="b2">生命</td>
                      <td class="b3">
                        <span :class="hpColorClass">
                          <span v-if="actor.shieldInfo" class="ltazure mr-0.5">{{ actor.shieldInfo }}</span>{{ actor.hp }} / {{ actor.mhp }}
                        </span>
                      </td>
                      <td class="b2">技能点</td>
                      <td class="b3"><span :class="actor.skillPoint > 0 ? 'lime' : ''">{{ actor.skillPoint }}</span></td>
                    </tr>
                    <tr>
                      <td class="b2">战术界面</td>
                      <td class="b3">
                        <select
                          :value="actor.horizon"
                          :disabled="mode !== 'command'"
                          style="max-width: 74px;"
                          @change="cmd({ mode: 'special', command: `hor${($event.target as HTMLSelectElement).value}` })"
                        >
                          <option v-for="(hName, hKey) in sysMeta?.horizoninfo ?? {}" :key="hKey" :value="Number(hKey)">
                            {{ hName }}
                          </option>
                        </select>
                      </td>
                      <td class="b2">歌魂</td>
                      <td class="b3"><span :class="ssColorClass">{{ actor.ss }} / {{ actor.mss }}</span></td>
                      <td class="b2">击杀数</td>
                      <td class="b3">{{ actor.killnum }}</td>
                    </tr>
                  </tbody>
                </table>

                <!-- Club 20 Element Pocket Bar -->
                <table v-if="actor.elements" class="dts-table mt-2" style="width: 720px;">
                  <tbody>
                    <tr>
                      <td class="b1" colspan="6">元素口袋 (上限 {{ actor.elements.max }})</td>
                    </tr>
                    <tr>
                      <td v-for="el in actor.elements.elements" :key="el.index" class="b3">
                        <span class="linen">{{ el.title }}：</span>
                        <span class="yellow b">{{ el.num }}</span>
                      </td>
                    </tr>
                  </tbody>
                </table>

                <!-- Equipped Slots + Bag Slots (5 columns matching profile.htm, middle column shows item properties/affixes) -->
                <div class="grid grid-cols-1 md:grid-cols-2 gap-1.5 mt-2" style="width: 720px;">
                  <table class="dts-table w-full text-center">
                    <thead>
                      <tr>
                        <td class="b1" style="width: 60px;">装备种类</td>
                        <td class="b1">名称</td>
                        <td class="b1" style="width: 72px;">属性</td>
                        <td class="b1" style="width: 40px;">效</td>
                        <td class="b1" style="width: 40px;">耐</td>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="eq in EQUIP_ROWS" :key="eq.key">
                        <td class="b2" style="height: 26px;">
                          <span v-if="actor.equipment[eq.key]">{{ actor.equipment[eq.key]!.typeLabel }}</span>
                          <span v-else class="grey">{{ eq.emptyLabel }}</span>
                        </td>
                        <td
                          class="b3"
                          :tooltip="
                            eq.key === 'wep' && actor.equipment.wep2 && actor.equipment.wep2.itme > 0
                              ? `副武器栏：${actor.equipment.wep2.displayName}`
                              : undefined
                          "
                        >
                          <button
                            v-if="
                              actor.equipment[eq.key]
                              && mode === 'command'
                              && (eq.key === 'wep' || eq.key === 'arb'
                                ? actor.equipment[eq.key]!.itme > 0
                                : actor.equipment[eq.key]!.itms !== 0 && actor.equipment[eq.key]!.itms !== '0')
                            "
                            type="button"
                            class="dts-classic-btn mr-1 text-[11px]"
                            @click="cmd({ mode: 'itemmain', command: eq.offCmd })"
                          >
                            卸下
                          </button>
                          <span :class="actor.equipment[eq.key] ? 'linen' : 'grey'">
                            {{ actor.equipment[eq.key]?.displayName || eq.emptyName }}
                          </span>
                        </td>
                        <td class="b3" :tooltip="actor.equipment[eq.key]?.skTooltip || undefined">
                          <span :class="actor.equipment[eq.key]?.skLabel ? 'cyan' : 'grey'">
                            {{ actor.equipment[eq.key]?.skLabel || '--' }}
                          </span>
                        </td>
                        <td class="b3">{{ actor.equipment[eq.key]?.itme ?? 0 }}</td>
                        <td class="b3">{{ actor.equipment[eq.key]?.itms ?? 0 }}</td>
                      </tr>
                    </tbody>
                  </table>

                  <table class="dts-table w-full text-center">
                    <thead>
                      <tr>
                        <td class="b1" style="width: 60px;">道具用途</td>
                        <td class="b1">名称</td>
                        <td class="b1" style="width: 72px;">属性</td>
                        <td class="b1" style="width: 40px;">效</td>
                        <td class="b1" style="width: 40px;">耐</td>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                        <td class="b2" style="height: 26px;">
                          <span v-if="actor.bag[bKey]">{{ actor.bag[bKey]!.typeLabel }}</span>
                          <span v-else class="grey">包裹{{ idx + 1 }}</span>
                        </td>
                        <td class="b3">
                          <span :class="actor.bag[bKey] ? 'linen' : 'grey'">
                            {{ actor.bag[bKey]?.displayName || '无' }}
                          </span>
                        </td>
                        <td class="b3" :tooltip="actor.bag[bKey]?.skTooltip || undefined">
                          <span :class="actor.bag[bKey]?.skLabel ? 'cyan' : 'grey'">
                            {{ actor.bag[bKey]?.skLabel || '--' }}
                          </span>
                        </td>
                        <td class="b3">{{ actor.bag[bKey]?.itme ?? 0 }}</td>
                        <td class="b3">{{ actor.bag[bKey]?.itms ?? 0 }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </template>
            </td>

            <!-- RIGHT COLUMN: Location + Logs + Commands (300px) -->
            <td style="width: 310px; vertical-align: top;">
              <table class="dts-table w-full text-left" style="width: 310px;">
                <tbody>
                  <tr>
                    <td class="b1 text-center">
                      <span class="yellow">{{ world.plsInfo.name }}</span>
                      <span v-if="world.plsInfo.branch && world.plsInfo.branch > 0" class="clan ml-1">[B{{ world.plsInfo.branch }}]</span>
                      <span class="red ml-1">【剩余：{{ world.alivenum }}人】</span>
                    </td>
                  </tr>
                  <tr v-if="world.noise">
                    <td class="b3 yellow text-center">
                      🔊 {{ world.noise.secAgo }}秒前，{{ world.noise.plsName }}传来了{{ world.noise.modeLabel }}。
                    </td>
                  </tr>
                  <tr>
                    <td class="b3" style="padding: 8px; height: 520px; vertical-align: top;">
                      <!-- Fixed-height Latest Log & Event Box -->
                      <div class="dts-log-panel mb-3 text-left">
                        <div class="flex items-center justify-between gap-2 border-b border-[#254033] pb-1 text-[11px] shrink-0">
                          <span class="evergreen b">最新战报与事件</span>
                          <span
                            v-if="gameStore.latestEvent"
                            class="px-1.5 py-0.5 rounded bg-[#185138]/70 border border-[#3d7a5b] clan"
                          >
                            {{ gameStore.latestEvent.label }}
                          </span>
                          <span v-else class="grey">就绪</span>
                        </div>
                        <div class="space-y-1 text-[12px] leading-snug">
                          <div v-for="(line, li) in gameStore.logLines" :key="li" class="linen">
                            {{ line }}
                          </div>
                          <div v-if="gameStore.logLines.length === 0" class="grey">
                            暂无新事件，请选择下方指令。
                          </div>
                        </div>
                      </div>

                      <!-- Command Controls by Mode (pending itm0 ALWAYS takes priority over command/itemmain fallback!) -->
                      <div v-if="(actions.hasPendingItem || actor.bag.itm0) && !actions.encounter" class="space-y-2">
                        <div class="yellow">
                          手上持有 <span class="b">{{ actor.bag.itm0!.displayName }}</span>
                          ({{ actor.bag.itm0!.typeLabel }} · {{ actor.bag.itm0!.itme }}/{{ actor.bag.itm0!.itms }})
                        </div>

                        <template v-if="actions.itemPrompt === 'itemmerge0'">
                          <div class="linen text-[11px]">是否将 {{ actor.bag.itm0!.itm }} 与以下包裹物品合并？</div>
                          <div class="flex flex-wrap gap-1.5">
                            <button
                              v-for="t in actor.bag.itm0!.mergeTargets ?? []"
                              :key="t"
                              type="button"
                              class="dts-classic-btn lime"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'itemmain', command: 'itemmerge', merge1: 0, merge2: Number(t.replace('itm', '')) })"
                            >
                              合并入 {{ t }} ({{ actor.bag[t as 'itm1']?.itm }})
                            </button>
                            <button
                              type="button"
                              class="dts-classic-btn"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'itemmain', command: 'itemmerge', merge1: 0, merge2: 'n' })"
                            >
                              [X]不合并(放入空位)
                            </button>
                          </div>
                        </template>

                        <template v-else-if="actions.itemPrompt === 'itemdrop0'">
                          <div class="red text-[11px]">包裹已满！选择丢弃手中物品，或替换包内某格物品：</div>
                          <div class="flex flex-wrap gap-1.5">
                            <button
                              type="button"
                              class="dts-classic-btn red"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'itemmain', command: 'dropitm0' })"
                            >
                              [X]丢弃 {{ actor.bag.itm0!.itm }}
                            </button>
                            <button
                              type="button"
                              class="dts-classic-btn yellow"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'command', command: 'itm0' })"
                            >
                              直接使用
                            </button>
                          </div>
                          <div class="flex flex-wrap gap-1 pt-1 border-t border-[#333]">
                            <button
                              v-for="(bKey, idx) in BAG_KEYS"
                              :key="bKey"
                              type="button"
                              class="dts-classic-btn text-[11px]"
                              :disabled="gameStore.busy || !actor.bag[bKey]"
                              @click="cmd({ mode: 'itemmain', command: `swapitm${idx + 1}` })"
                            >
                              换[{{ idx + 1 }}] {{ actor.bag[bKey]?.itm || '空' }}
                            </button>
                          </div>
                        </template>

                        <template v-else>
                          <div class="flex flex-wrap gap-1.5">
                            <button type="button" class="dts-classic-btn lime" :disabled="gameStore.busy" @click="cmd({ mode: 'itemmain', command: 'itemget' })">[Z]拾取</button>
                            <button type="button" class="dts-classic-btn yellow" :disabled="gameStore.busy" @click="cmd({ mode: 'command', command: 'itm0' })">[A]使用</button>
                            <button
                              v-if="actor.clubId === 20"
                              type="button"
                              class="dts-classic-btn clan"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'itemmain', command: 'split_itm0' })"
                            >
                              [C]提炼
                            </button>
                            <button type="button" class="dts-classic-btn red" :disabled="gameStore.busy" @click="cmd({ mode: 'itemmain', command: 'dropitm0' })">[X]丢弃</button>
                          </div>
                          <div v-if="(actor.bag.itm0!.mergeTargets?.length ?? 0) > 0" class="flex flex-wrap gap-1 pt-1">
                            <button
                              v-for="t in actor.bag.itm0!.mergeTargets"
                              :key="t"
                              type="button"
                              class="dts-classic-btn"
                              :disabled="gameStore.busy"
                              @click="cmd({ mode: 'itemmain', command: 'itemmerge', merge1: 0, merge2: Number(t.replace('itm', '')) })"
                            >
                              合并入 {{ t }} ({{ actor.bag[t as 'itm1']?.itm }})
                            </button>
                          </div>
                          <div v-if="actions.bagFull" class="flex flex-wrap gap-1 pt-1 border-t border-[#333]">
                            <span class="grey text-[11px] w-full">包裹已满，可直接替换：</span>
                            <button
                              v-for="(bKey, idx) in BAG_KEYS"
                              :key="bKey"
                              type="button"
                              class="dts-classic-btn text-[11px]"
                              :disabled="gameStore.busy || !actor.bag[bKey]"
                              @click="cmd({ mode: 'itemmain', command: `swapitm${idx + 1}` })"
                            >
                              换[{{ idx + 1 }}] {{ actor.bag[bKey]?.itm || '空' }}
                            </button>
                          </div>
                        </template>
                      </div>

                      <div v-else-if="actions.mixChoices" class="space-y-2">
                        <div class="yellow b">存在多个合成结果，请选择目标：</div>
                        <div class="flex flex-col gap-1">
                          <button
                            v-for="opt in actions.mixChoices.options"
                            :key="opt.index"
                            type="button"
                            class="dts-classic-btn lime text-left"
                            :disabled="gameStore.busy"
                            @click="cmd({ mode: 'itemmain', command: 'itemmix', mixmask: actions.mixChoices!.mixmask, itemselect: opt.index })"
                          >
                            {{ opt.name }}
                          </button>
                        </div>
                        <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'itemmain', command: 'itemmix', mixmask: actions.mixChoices.mixmask, itemselect: 999 })">放弃</button>
                      </div>

                      <div v-else-if="mode === 'rest'" class="space-y-2">
                        <div class="yellow">正在休养中…</div>
                        <button type="button" class="dts-classic-btn lime mr-2" :disabled="gameStore.busy" @click="cmd({ mode: 'rest', command: 'rest' })">[Z]继续休养</button>
                        <button type="button" class="dts-classic-btn" :disabled="gameStore.busy" @click="cmd({ mode: 'rest', command: 'back' })">[X]返回</button>
                      </div>

                      <div v-else-if="mode === 'sp_shop' || actions.shopItems.length > 0" class="space-y-2 max-h-[260px] overflow-y-auto">
                        <div class="flex justify-between items-center">
                          <span class="gold b">常磐商店</span>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'special', command: 'menu' })">离开商店</button>
                        </div>
                        <div class="flex flex-wrap gap-1">
                          <button
                            v-for="cat in actions.shopCategories ?? []"
                            :key="cat.id"
                            type="button"
                            class="dts-classic-btn text-[11px]"
                            @click="cmd({ mode: 'special', command: `shop${cat.id}` })"
                          >
                            {{ cat.label }}
                          </button>
                        </div>
                        <div v-if="actions.shopItems.length > 0" class="space-y-1 border-t border-[#333] pt-1">
                          <div
                            v-for="item in actions.shopItems"
                            :key="item.sid"
                            class="flex items-center justify-between gap-1 text-[11px] border-b border-[#222] pb-1"
                          >
                            <div>
                              <span class="yellow">{{ item.item }}</span>
                              <span class="grey ml-1">({{ item.itme }}/{{ item.itms }} · 余{{ item.num }})</span>
                            </div>
                            <div class="flex items-center gap-1">
                              <input v-model.number="buyQty[item.sid || 0]" type="number" min="1" placeholder="1" style="width: 36px;" />
                              <button
                                type="button"
                                class="dts-classic-btn gold"
                                @click="cmd({ mode: 'shop', command: item.sid || 0, shoptype: item.kind || 1, buynum: buyQty[item.sid || 0] || 1 })"
                              >
                                {{ item.price }}元
                              </button>
                            </div>
                          </div>
                        </div>
                      </div>

                      <div v-else-if="actions.depot" class="space-y-2">
                        <div class="flex justify-between">
                          <span class="clan b">安全箱 ({{ actions.depot.items.length }}/{{ actions.depot.maxNum }})</span>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'depot', command: 'menu' })">离开</button>
                        </div>
                        <div class="text-[11px] yellow">存入物品（{{ actions.depot.saveCost }}元/件）：</div>
                        <div class="flex flex-wrap gap-1">
                          <button
                            v-for="(bKey, idx) in BAG_KEYS"
                            :key="bKey"
                            type="button"
                            class="dts-classic-btn text-[11px]"
                            :disabled="!actor.bag[bKey]"
                            @click="cmd({ mode: 'depot', command: `saveitem_${idx + 1}` })"
                          >
                            {{ idx + 1 }}:{{ actor.bag[bKey]?.itm || '空' }}
                          </button>
                        </div>
                        <div class="text-[11px] lime pt-1">取出物品（{{ actions.depot.loadCost }}元/件）：</div>
                        <div v-for="di in actions.depot.items" :key="di.iid" class="flex justify-between items-center text-[11px]">
                          <span>{{ di.itm }} ({{ di.itme }}/{{ di.itms }})</span>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'depot', command: `loaditem_${di.iid}` })">取出</button>
                        </div>
                      </div>

                      <div v-else-if="mode === 'itemmix'" class="space-y-2">
                        <div class="yellow b">选择参与合成的道具：</div>
                        <div v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                          <label v-if="actor.bag[bKey]" class="cursor-pointer">
                            <input v-model="mixChecks" type="checkbox" :value="idx + 1" class="mr-1" />
                            <span class="linen">{{ actor.bag[bKey]!.itm }} ({{ actor.bag[bKey]!.itme }}/{{ actor.bag[bKey]!.itms }})</span>
                          </label>
                        </div>
                        <div class="flex gap-2 pt-1">
                          <button type="button" class="dts-classic-btn lime" @click="submitMix">[Z]提交合成</button>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'itemmain', command: 'menu' })">[X]放弃</button>
                        </div>
                      </div>

                      <div v-else-if="mode === 'elementmix' && actor.elements" class="space-y-2">
                        <div class="yellow b">元素合成 (口袋上限 {{ actor.elements.max }})</div>
                        <div v-for="el in actor.elements.elements" :key="el.index" class="flex justify-between text-[11px]">
                          <span>{{ el.title }} (持有 {{ el.num }})</span>
                          <input v-model.number="emixNums[el.index]" type="number" min="0" :max="el.num" style="width: 52px;" />
                        </div>
                        <div class="flex gap-2 pt-1">
                          <button type="button" class="dts-classic-btn lime" @click="submitElementMix">合成元素</button>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'menu' })">返回</button>
                        </div>
                      </div>

                      <div v-else-if="mode === 'itemmerge'" class="space-y-2">
                        <div class="yellow b">整理 / 合并包裹</div>
                        <div class="flex items-center gap-1">
                          栏 <input v-model.number="mergeA" type="number" min="1" max="6" style="width: 40px;" /> →
                          栏 <input v-model.number="mergeB" type="number" min="1" max="6" style="width: 40px;" />
                        </div>
                        <div class="flex flex-wrap gap-1.5">
                          <button type="button" class="dts-classic-btn lime" @click="cmd({ mode: 'itemmain', command: 'itemmerge', merge1: mergeA, merge2: mergeB })">合并堆叠</button>
                          <button type="button" class="dts-classic-btn yellow" @click="cmd({ mode: 'itemmain', command: 'itemmove', from: mergeA, to: mergeB })">移位/交换</button>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'menu' })">返回</button>
                        </div>
                      </div>

                      <div v-else-if="mode === 'itemdrop'" class="space-y-2">
                        <div class="red b">丢弃包裹内哪件道具？</div>
                        <div class="flex flex-wrap gap-1">
                          <button
                            v-for="(bKey, idx) in BAG_KEYS"
                            :key="bKey"
                            type="button"
                            class="dts-classic-btn red text-[11px]"
                            :disabled="!actor.bag[bKey]"
                            @click="cmd({ mode: 'itemmain', command: `dropitm${idx + 1}` })"
                          >
                            丢弃[{{ idx + 1 }}] {{ actor.bag[bKey]?.itm || '空' }}
                          </button>
                        </div>
                        <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'menu' })">返回</button>
                      </div>

                      <div v-else-if="mode === 'itemencase'" class="space-y-2">
                        <div class="clan b">存入二次元背包 ({{ actor.itemBag.num }}/{{ actor.itemBag.limit }})：</div>
                        <div v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                          <label v-if="actor.bag[bKey]" class="cursor-pointer">
                            <input v-model="itembagChecks" type="checkbox" :value="idx + 1" class="mr-1" />
                            <span class="linen">{{ actor.bag[bKey]!.itm }} ({{ actor.bag[bKey]!.itme }}/{{ actor.bag[bKey]!.itms }})</span>
                          </label>
                        </div>
                        <div class="flex gap-2 pt-1">
                          <button type="button" class="dts-classic-btn lime" @click="submitEncase">[Z]存入</button>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'itemmain', command: 'menu' })">[X]放弃</button>
                        </div>
                      </div>

                      <div v-else-if="mode === 'itemout'" class="space-y-2 max-h-[260px] overflow-y-auto">
                        <div class="flex justify-between items-center">
                          <span class="clan b">从背包取出 ({{ actor.itemBag.num }}/{{ actor.itemBag.limit }})</span>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'itemmain', command: 'menu' })">放弃</button>
                        </div>
                        <div v-for="(bi, biId) in actor.itemBag.items" :key="biId" class="flex justify-between items-center text-[11px]">
                          <span class="yellow">{{ bi.itm }} ({{ bi.itme }}/{{ bi.itms }})</span>
                          <button type="button" class="dts-classic-btn lime" @click="cmd({ mode: 'itemmain', command: `usebagitm_${biId}` })">取出</button>
                        </div>
                      </div>

                      <div v-else-if="mode === 'sp_poison'" class="space-y-2">
                        <div class="yellow b">选择要检查毒素的补给品：</div>
                        <div class="flex flex-wrap gap-1">
                          <template v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                            <button
                              v-if="actor.bag[bKey] && /^[HP]/.test(actor.bag[bKey]!.itmk)"
                              type="button"
                              class="dts-classic-btn text-[11px]"
                              @click="cmd({ mode: 'special', command: `chkp${idx + 1}` })"
                            >
                              [{{ idx + 1 }}] {{ actor.bag[bKey]!.itm }}
                            </button>
                          </template>
                        </div>
                        <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'special', command: 'menu' })">返回</button>
                      </div>

                      <div v-else-if="mode === 'sp_trapadtsk'" class="space-y-2">
                        <div class="yellow b">你想改造哪个陷阱？</div>
                        <div class="flex flex-wrap gap-1">
                          <template v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                            <button
                              v-if="actor.bag[bKey] && /^T/.test(actor.bag[bKey]!.itmk)"
                              type="button"
                              class="dts-classic-btn text-[11px]"
                              @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_trapadtskselected', choice: idx + 1 })"
                            >
                              [{{ idx + 1 }}] {{ actor.bag[bKey]!.itm }}
                            </button>
                          </template>
                        </div>
                        <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_trapadtskselected', choice: 'menu' })">放弃</button>
                      </div>

                      <div v-else-if="mode === 'sp_pickpocket'" class="space-y-2">
                        <div class="yellow b">想要在尸体中置入哪个物品？</div>
                        <div class="flex flex-wrap gap-1">
                          <template v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                            <button
                              v-if="actor.bag[bKey]"
                              type="button"
                              class="dts-classic-btn text-[11px]"
                              @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_pickpocket_selected', choice: idx + 1 })"
                            >
                              置入 {{ actor.bag[bKey]!.itm }}
                            </button>
                          </template>
                        </div>
                        <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'menu' })">返回</button>
                      </div>

                      <div v-else-if="mode === 'sp_extract_trait'" class="space-y-2 max-h-[260px] overflow-y-auto">
                        <div class="clan b">提取「🥚」要素：</div>
                        <div v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                          <div v-if="actor.bag[bKey] && /^[DW]/.test(actor.bag[bKey]!.itmk)" class="text-[11px] border-b border-[#333] pb-1">
                            <div class="yellow">[{{ idx + 1 }}] {{ actor.bag[bKey]!.itm }}</div>
                            <div class="flex flex-wrap gap-1 mt-1">
                              <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_extract_trait_selected', choice: `itm${idx + 1}` })">名称</button>
                              <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_extract_trait_selected', choice: `itme${idx + 1}` })">效果</button>
                              <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_extract_trait_selected', choice: `itms${idx + 1}` })">耐久</button>
                              <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_extract_trait_selected', choice: `itmsk${idx + 1}` })">属性</button>
                            </div>
                          </div>
                        </div>
                        <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_extract_trait_selected', choice: 'menu' })">返回</button>
                      </div>

                      <div v-else-if="mode === 'sp_add_trait'" class="space-y-2">
                        <div class="clan b">插入代码片段：</div>
                        <div class="space-y-1 text-[11px]">
                          <select v-model.number="traitAddA" class="w-full">
                            <option :value="0">选择代码片段…</option>
                            <template v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                              <option v-if="actor.bag[bKey]" :value="idx + 1">[{{ idx + 1 }}] {{ actor.bag[bKey]!.itm }}</option>
                            </template>
                          </select>
                          <select v-model.number="traitAddB" class="w-full">
                            <option :value="0">选择目标装备/片段…</option>
                            <template v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                              <option v-if="actor.bag[bKey]" :value="idx + 1">[{{ idx + 1 }}] {{ actor.bag[bKey]!.itm }}</option>
                            </template>
                          </select>
                        </div>
                        <div class="flex gap-2">
                          <button type="button" class="dts-classic-btn lime" :disabled="!traitAddA || !traitAddB" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_add_trait_selected', choice: traitAddA, choice2: traitAddB })">提交</button>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_add_trait_selected', choice: 'menu' })">返回</button>
                        </div>
                      </div>

                      <div v-else-if="mode === 'sp_consume_trait'" class="space-y-2">
                        <div class="clan b">消耗代码片段：</div>
                        <select v-model.number="traitConsumeSlot" class="w-full text-[11px]">
                          <option :value="0">选择代码片段…</option>
                          <template v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                            <option v-if="actor.bag[bKey]" :value="idx + 1">[{{ idx + 1 }}] {{ actor.bag[bKey]!.itm }}</option>
                          </template>
                        </select>
                        <div class="flex gap-2">
                          <button type="button" class="dts-classic-btn lime" :disabled="!traitConsumeSlot" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_consume_trait_selected', choice: traitConsumeSlot })">消耗</button>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_consume_trait_selected', choice: 'menu' })">返回</button>
                        </div>
                      </div>

                      <div v-else-if="actions.itemAction" class="space-y-2">
                        <template v-if="actions.itemAction.kind === 'poison'">
                          <div class="yellow b">你想对什么下毒？</div>
                          <div class="flex flex-col gap-1">
                            <template v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                              <button
                                v-if="actor.bag[bKey] && /^[HP]/.test(actor.bag[bKey]!.itmk)"
                                type="button"
                                class="dts-classic-btn lime text-left text-[11px]"
                                :disabled="gameStore.busy"
                                @click="cmd({ mode: 'item', usemode: 'poison', itmp: actions.itemAction!.sourceSlot, command: `itm${idx + 1}` })"
                              >
                                [{{ idx + 1 }}] {{ actor.bag[bKey]!.itm }} ({{ actor.bag[bKey]!.itme }}/{{ actor.bag[bKey]!.itms }})
                              </button>
                            </template>
                          </div>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'item', usemode: 'poison', itmp: actions.itemAction.sourceSlot, command: 'menu' })">放弃</button>
                        </template>

                        <template v-else-if="actions.itemAction.kind === 'nametag' || actions.itemAction.kind === 'supernametag'">
                          <div class="yellow b">
                            {{ actions.itemAction.kind === 'supernametag' ? '你想对哪个道具进行空想改写？' : '你想修改哪个道具的名字？' }}
                          </div>
                          <select v-model="renameTarget" class="w-full text-[11px]">
                            <option value="">选择目标装备/道具…</option>
                            <option v-for="cand in renameCandidates" :key="cand.slot" :value="cand.slot">{{ cand.label }}</option>
                          </select>
                          <input v-model="renameText" type="text" class="w-full text-[12px]" placeholder="输入新名称" />
                          <div class="flex gap-1.5">
                            <button type="button" class="dts-classic-btn lime" :disabled="!renameTarget || !renameText.trim() || gameStore.busy" @click="submitRenameItem">
                              {{ actions.itemAction.kind === 'supernametag' ? '空想改写' : '[Z]改名' }}
                            </button>
                            <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'item', usemode: actions.itemAction.kind, ntitm: actions.itemAction.sourceSlot, command: 'menu' })">返回</button>
                          </div>
                        </template>

                        <template v-else-if="actions.itemAction.kind === 'deathnote'">
                          <div class="red b">■DeathNote■（注意：只能对玩家使用）</div>
                          <div class="space-y-1 text-[11px]">
                            <input v-model="dnName" type="text" maxlength="15" class="w-full" placeholder="写下对方的名字（留空为不使用）" />
                            <input v-model="dnDeath" type="text" maxlength="255" class="w-full" placeholder="死因（255字内，不填为心脏麻痹）" />
                            <div class="flex items-center gap-2">
                              <label><input v-model="dnGender" type="radio" value="m" /> 男</label>
                              <label><input v-model="dnGender" type="radio" value="f" /> 女</label>
                              <span>头像:</span>
                              <input v-model.number="dnIcon" type="number" min="0" max="42" style="width: 48px;" />
                            </div>
                          </div>
                          <div class="flex gap-1.5">
                            <button type="button" class="dts-classic-btn red" :disabled="gameStore.busy" @click="submitDeathnote">[Z]提交</button>
                            <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'deathnote', item: actions.itemAction.sourceSlot, dnname: '' })">合上</button>
                          </div>
                        </template>

                        <template v-else-if="actions.itemAction.kind === 'oneonone'">
                          <div class="yellow b">约战（约战后不可取消！）</div>
                          <input v-model="oneOnOneName" type="text" maxlength="15" class="w-full text-[12px]" placeholder="对方名字（留空取消）" />
                          <div class="flex gap-1.5">
                            <button type="button" class="dts-classic-btn lime" :disabled="gameStore.busy" @click="submitOneOnOne">提交</button>
                            <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'oneonone', dnname: '' })">取消</button>
                          </div>
                        </template>
                      </div>

                      <div v-else-if="mode === 'sp_control'" class="space-y-2">
                        <div class="clan b">虚拟幻境管理系统 · 控制台</div>
                        <div class="grey text-[11px]">权限通过，请输入您想执行的指令：</div>
                        <input
                          v-model="controlInput"
                          type="text"
                          class="w-full text-[12px]"
                          placeholder="输入控制台指令（如 404）"
                          @keyup.enter="submitControlInput"
                        />
                        <div class="flex gap-2">
                          <button type="button" class="dts-classic-btn lime" :disabled="gameStore.busy" @click="submitControlInput">执行</button>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'menu' })">返回</button>
                        </div>
                      </div>

                      <div v-else-if="mode === 'sp_pbomb'" class="space-y-2">
                        <div class="red b">确认按下 BOMB 键？（将大幅提升属性但放弃当前称号）</div>
                        <div class="flex gap-2">
                          <button type="button" class="dts-classic-btn red" @click="cmd({ mode: 'sp_pbomb', command: 'YES' })">YES</button>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'sp_pbomb', command: 'NO' })">取消</button>
                        </div>
                      </div>

                      <!-- Standard Command Panel (command.htm) -->
                      <div v-else class="space-y-2">
                        <div v-if="actor.clubId === 19 || String(actor.nickId) === '69'" class="text-[11px] space-y-0.5">
                          <div v-if="actor.clubId === 19">【<span class="lime">报应点数：{{ actor.rp }}</span>】</div>
                          <div v-if="String(actor.nickId) === '69' && actor.clbparaFlags?.randver">
                            【<span class="lime">梦之数值：{{ actor.clbparaFlags.randver.join('，') }}</span>】
                          </div>
                        </div>
                        <div class="flex flex-wrap gap-1.5">
                          <button
                            type="button"
                            class="dts-classic-btn"
                            :class="(gameStore.busy || isCooling || world.plsInfo.isForbidden) ? 'grey' : 'lime'"
                            :disabled="gameStore.busy || isCooling || world.plsInfo.isForbidden"
                            @click="cmd({ mode: 'command', command: 'search' })"
                          >
                            {{ isCooling ? `[Z]向前搜寻 (${(gameStore.cooldownLeftMs / 1000).toFixed(1)}s)` : '[Z]向前搜寻' }}
                          </button>
                          <button
                            type="button"
                            class="dts-classic-btn"
                            :class="(gameStore.busy || isCooling || world.plsInfo.isForbidden) ? 'grey' : ''"
                            :disabled="gameStore.busy || isCooling || world.plsInfo.isForbidden"
                            @click="cmd({ mode: 'command', command: 'searchback' })"
                          >
                            {{ isCooling ? `[Shift+Z]向后 (${(gameStore.cooldownLeftMs / 1000).toFixed(1)}s)` : '[Shift+Z]向后' }}
                          </button>
                        </div>

                        <div v-if="actor.searchQueue && (actor.searchQueue.forward || actor.searchQueue.backward)" class="text-[11px] grey">
                          <span v-if="actor.searchQueue.forward">前:{{ actor.searchQueue.forward }} </span>
                          <span v-if="actor.searchQueue.backward">后:{{ actor.searchQueue.backward }}</span>
                        </div>

                        <!-- Search Memory Quick Targets (smeo) -->
                        <div v-if="actor.smeo && actor.smeo.length > 0" class="flex flex-wrap gap-1 border-t border-[#333] pt-1">
                          <button
                            v-for="mem in actor.smeo"
                            :key="String(mem.idx)"
                            type="button"
                            class="dts-classic-btn text-[11px] cyan"
                            :disabled="gameStore.busy || isCooling"
                            :tooltip="`探索记忆 · ${mem.plsName || world.plsInfo.name}`"
                            @click="cmd({ mode: 'command', command: `memory${mem.idx}` })"
                          >
                            记忆:{{ mem.name }}
                          </button>
                        </div>

                        <div>
                          移动至：
                          <select
                            v-model="moveTarget"
                            :disabled="gameStore.busy || isCooling"
                            style="max-width: 210px;"
                            @change="moveTarget && (cmd({ mode: 'command', command: 'move', moveto: moveTarget }), (moveTarget = ''))"
                          >
                            <option value="">选择移动目的地…</option>
                            <option v-for="dest in actions.canMoveTo" :key="dest.id" :value="String(dest.id)">
                              {{ dest.name }}{{ dest.xy ? ` (${dest.xy})` : '' }}{{ dest.isNextForbidden ? ' [下禁]' : '' }}
                            </option>
                          </select>
                        </div>

                        <!-- Bag Quick-Use Buttons [1..6] -->
                        <div class="space-y-1 border-t border-[#333] pt-1.5">
                          <template v-for="(bKey, idx) in BAG_KEYS" :key="bKey">
                            <div v-if="actor.bag[bKey]" class="flex items-center gap-1.5 text-[11px]">
                              <button
                                type="button"
                                class="dts-classic-btn"
                                :disabled="gameStore.busy || isCooling"
                                @click="cmd({ mode: 'command', command: bKey })"
                              >
                                [{{ idx + 1 }}]{{ /^[WDA]/.test(actor.bag[bKey]!.itmk) ? '装备' : '使用' }}
                              </button>
                              <span class="yellow truncate">{{ actor.bag[bKey]!.displayName }}</span>
                              <span class="grey">/{{ actor.bag[bKey]!.itme }}/{{ actor.bag[bKey]!.itms }}</span>
                            </div>
                          </template>
                        </div>

                        <!-- Utility / Special Buttons -->
                        <div class="flex flex-wrap gap-1 border-t border-[#333] pt-1.5">
                          <button
                            v-if="actions.canElementMix"
                            type="button"
                            class="dts-classic-btn"
                            @click="cmd({ mode: 'command', command: 'itemmain', itemcmd: 'elementmix' })"
                          >
                            {{ actor.clbparaFlags?.club20PocketLost ? '■■■■' : '元素口袋' }}
                          </button>
                          <button
                            v-else
                            type="button"
                            class="dts-classic-btn"
                            @click="cmd({ mode: 'command', command: 'itemmain', itemcmd: 'itemmix' })"
                          >
                            道具合成
                          </button>
                          <button type="button" class="dts-classic-btn" :disabled="gameStore.busy" @click="cmd({ mode: 'command', command: 'itemmain', itemcmd: 'itemmerge' })">整理包裹</button>
                          <button type="button" class="dts-classic-btn" :disabled="gameStore.busy" @click="cmd({ mode: 'command', command: 'itemmain', itemcmd: 'itemdrop' })">道具丢弃</button>
                          <button type="button" class="dts-classic-btn" :disabled="gameStore.busy || isCooling" @click="cmd({ mode: 'itemmain', command: 'changewep' })">[C]切换武器</button>
                          <button type="button" class="dts-classic-btn" :disabled="gameStore.busy || isCooling" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_weapon' })">武器模式</button>
                          <template v-if="actions.canItemBag">
                            <button type="button" class="dts-classic-btn clan" :disabled="gameStore.busy" @click="cmd({ mode: 'command', command: 'itemmain', itemcmd: 'itemencase' })">存放道具</button>
                            <button type="button" class="dts-classic-btn clan" :disabled="gameStore.busy" @click="cmd({ mode: 'command', command: 'itemmain', itemcmd: 'itemout' })">取出道具</button>
                            <button type="button" class="dts-classic-btn" :disabled="gameStore.busy" @click="cmd({ mode: 'itemmain', command: 'iteminfo' })">背包信息</button>
                          </template>
                          <button
                            v-if="actions.canShop"
                            type="button"
                            class="dts-classic-btn gold"
                            :disabled="gameStore.busy"
                            @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_shop' })"
                          >
                            [A]商店
                          </button>
                          <button
                            type="button"
                            class="dts-classic-btn clan"
                            :disabled="gameStore.busy"
                            @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_control' })"
                          >
                            控制台
                          </button>
                          <button
                            v-if="actions.canDepot"
                            type="button"
                            class="dts-classic-btn clan"
                            :disabled="gameStore.busy"
                            @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_depot' })"
                          >
                            安全箱
                          </button>
                          <button
                            v-if="actions.canSong"
                            type="button"
                            class="dts-classic-btn"
                            :disabled="gameStore.busy || isCooling"
                            @click="cmd({ mode: 'command', command: 'song' })"
                          >
                            歌唱
                          </button>
                          <template v-if="actions.canElectric || actions.canPoison">
                            <button
                              type="button"
                              class="dts-classic-btn"
                              @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_adtsk' })"
                            >
                              {{ actions.canElectric ? '武器带电' : '武器淬毒' }}
                            </button>
                            <button
                              type="button"
                              class="dts-classic-btn"
                              @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_trapadtsk' })"
                            >
                              {{ actions.canElectric ? '陷阱带电' : '陷阱淬毒' }}
                            </button>
                            <button
                              v-if="actions.canPoison"
                              type="button"
                              class="dts-classic-btn"
                              @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_poison' })"
                            >
                              检查毒物
                            </button>
                          </template>
                          <template v-if="actor.clubId === 21">
                            <button type="button" class="dts-classic-btn clan" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_extract_trait' })">提取「🥚」</button>
                            <button type="button" class="dts-classic-btn clan" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_add_trait' })">插入「🥚」</button>
                            <button type="button" class="dts-classic-btn clan" @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_consume_trait' })">消耗「🥚」</button>
                          </template>
                          <button
                            v-if="actor.clubId === 99"
                            type="button"
                            class="dts-classic-btn red"
                            @click="cmd({ mode: 'command', command: 'special', sp_cmd: 'sp_pbomb' })"
                          >
                            X 按钮
                          </button>
                        </div>

                        <!-- Rest & Team -->
                        <div class="flex flex-wrap gap-1 border-t border-[#333] pt-1.5">
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'rest1' })">[Q]睡眠</button>
                          <button type="button" class="dts-classic-btn" @click="cmd({ mode: 'command', command: 'rest2' })">[W]治疗</button>
                          <button v-if="actions.canRestHospital" type="button" class="dts-classic-btn lime" @click="cmd({ mode: 'command', command: 'rest3' })">[E]静养</button>
                          <template v-if="world.gamestate < 40">
                            <button
                              v-if="!actor.teamId"
                              type="button"
                              class="dts-classic-btn"
                              @click="teamModePrompt = 'make'"
                            >
                              组队
                            </button>
                            <button
                              v-if="!actor.teamId"
                              type="button"
                              class="dts-classic-btn"
                              @click="teamModePrompt = 'join'"
                            >
                              入队
                            </button>
                            <button
                              v-if="actor.teamId"
                              type="button"
                              class="dts-classic-btn red"
                              @click="cmd({ mode: 'team', command: 'teamquit' })"
                            >
                              退队
                            </button>
                          </template>
                        </div>

                        <div v-if="teamModePrompt" class="bg-black/80 p-1.5 border border-[#555] space-y-1 text-[11px]">
                          <div>{{ teamModePrompt === 'make' ? '创建队伍：' : '加入队伍：' }}</div>
                          <input v-model="teamNameInput" size="12" placeholder="队名" />
                          <input v-model="teamPassInput" type="password" size="10" placeholder="密码" class="ml-1" />
                          <div class="mt-1 flex gap-1">
                            <button
                              type="button"
                              class="dts-classic-btn lime"
                              @click="
                                cmd({
                                  mode: 'team',
                                  command: teamModePrompt === 'make' ? 'teammake' : 'teamjoin',
                                  nteamID: teamNameInput,
                                  nteamPass: teamPassInput,
                                });
                                teamModePrompt = null;
                              "
                            >
                              确认
                            </button>
                            <button type="button" class="dts-classic-btn" @click="teamModePrompt = null">取消</button>
                          </div>
                        </div>

                        <!-- Bottom Modal Launchers -->
                        <div class="flex flex-wrap gap-1.5 border-t border-[#333] pt-1.5">
                          <button type="button" class="dts-classic-btn yellow" @click="activeModal = 'terminal'">[S]子面板(地图/BGM)</button>
                          <button type="button" class="dts-classic-btn lime" @click="activeModal = 'skills'">[V]技能表</button>
                          <button
                            v-if="actor.mercenaries && actor.mercenaries.length > 0"
                            type="button"
                            class="dts-classic-btn clan"
                            @click="activeModal = 'mercs'"
                          >
                            佣兵管理 ({{ actor.mercenaries.length }})
                          </button>
                        </div>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </td>
          </tr>

          <!-- Bottom Row: Chat & Mini News (chat.htm) -->
          <tr>
            <td colspan="2">
              <table class="dts-table text-left" style="width: 100%;">
                <tbody>
                  <tr>
                    <td class="b1 text-center">{{ chatMode === 'chat' ? '聊天讯息' : '战场提示' }}</td>
                  </tr>
                  <tr>
                    <td class="b3" style="height: 110px; padding: 6px 10px; vertical-align: top;">
                      <div class="overflow-y-auto space-y-0.5 text-[12px]" style="max-height: 98px;">
                        <template v-if="chatMode === 'chat'">
                          <div v-for="c in gameStore.chats" :key="c.cid" :class="chatToneClass(c.type)">
                            <template v-if="c.type === '4' || c.type === '5'">
                              <span>【{{ c.typeLabel || (c.type === '4' ? '公告' : '系统') }}】</span>
                              <template v-for="(part, pi) in parseChatParts(c.msg)" :key="pi">
                                <img
                                  v-if="part.kind === 'emoji'"
                                  :src="assetUrl(`/img/emoticons/${part.name}.png`)"
                                  :alt="part.name"
                                  class="inline-block align-middle mx-0.5"
                                  style="max-height: 20px;"
                                />
                                <span v-else>{{ part.text }}</span>
                              </template>
                            </template>
                            <template v-else-if="c.type === '3'">
                              <span>【{{ c.typeLabel || '遗言' }}】{{ c.send }}</span>
                              <template v-if="c.msg">
                                <span>：</span>
                                <template v-for="(part, pi) in parseChatParts(c.msg)" :key="pi">
                                  <img
                                    v-if="part.kind === 'emoji'"
                                    :src="assetUrl(`/img/emoticons/${part.name}.png`)"
                                    :alt="part.name"
                                    class="inline-block align-middle mx-0.5"
                                    style="max-height: 20px;"
                                  />
                                  <span v-else>{{ part.text }}</span>
                                </template>
                              </template>
                              <span v-else> 什么都没说就死去了</span>
                            </template>
                            <template v-else>
                              <span>【{{ c.typeLabel || (c.type === '1' ? '队伍' : c.type === '2' ? '剧情' : '全员') }}】{{ c.send }}：</span>
                              <template v-for="(part, pi) in parseChatParts(c.msg)" :key="pi">
                                <img
                                  v-if="part.kind === 'emoji'"
                                  :src="assetUrl(`/img/emoticons/${part.name}.png`)"
                                  :alt="part.name"
                                  class="inline-block align-middle mx-0.5"
                                  style="max-height: 20px;"
                                />
                                <span v-else>{{ part.text }}</span>
                              </template>
                            </template>
                            <span class="grey ml-1">({{ c.clock }})</span>
                          </div>
                        </template>
                        <template v-else>
                          <div v-if="gameStore.miniNews.length === 0" class="grey">暂无进行状况记录</div>
                          <div v-for="n in gameStore.miniNews" :key="n.nid">
                            <span class="grey mr-1">[{{ formatClock(n.time) }}]</span>
                            <span :class="newsToneClass(n.tone)">{{ n.text || n.news }}</span>
                          </div>
                        </template>
                      </div>
                    </td>
                  </tr>
                  <tr>
                    <td class="b3" style="padding: 6px;">
                      <div class="flex flex-wrap items-center justify-center gap-2">
                        <select v-model.number="chatType">
                          <option :value="0">公聊</option>
                          <option v-if="actor.teamId" :value="1">队聊</option>
                        </select>
                        <input
                          v-model="chatInput"
                          type="text"
                          size="40"
                          maxlength="80"
                          placeholder="输入聊天内容（回车发送）"
                          @keyup.enter="submitChat"
                        />
                        <button type="button" class="dts-classic-btn lime" @click="submitChat">发送</button>
                        <button type="button" class="dts-classic-btn" @click="refreshChatOrNews">刷新</button>
                        <button type="button" class="dts-classic-btn yellow" @click="toggleChatMode">
                          {{ chatMode === 'chat' ? '切换进行状况' : '切换聊天讯息' }}
                        </button>
                        <button type="button" class="dts-classic-btn" @click="showEmojis = !showEmojis">表情</button>
                        <span v-if="gameStore.chatNotice" class="red">{{ gameStore.chatNotice }}</span>
                      </div>
                      <div v-if="showEmojis && gameStore.emojis.length > 0" class="flex flex-wrap justify-center gap-1 mt-2 p-2 bg-black/75 border border-[#444]">
                        <button
                          v-for="em in gameStore.emojis"
                          :key="em"
                          type="button"
                          class="p-0.5 border border-transparent hover:border-[#98fb98] bg-transparent cursor-pointer"
                          @click="insertEmoji(em)"
                        >
                          <img :src="assetUrl(`/img/emoticons/${em}.png`)" :alt="em" style="height: 22px;" />
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </td>
          </tr>
        </tbody>
      </table>

      <GameModals
        :vm="vm"
        :modal="activeModal"
        :dialogue-dismissed="dialogueDismissed"
        :sys-meta="sysMeta"
        @close="activeModal = null"
        @dismiss-dialogue="dialogueDismissed = true"
        @cmd="cmd"
      />
    </template>

    <div v-else class="py-8 space-y-3">
      <div class="red b">未能载入对局战况面板。</div>
      <div v-if="gameStore.error" class="yellow text-[12px]">{{ gameStore.error }}</div>
      <div class="flex justify-center gap-3">
        <button type="button" class="b_button bc_black lime b" @click="gameStore.initSession()">重试连接</button>
        <RouterLink to="/entry" class="b_button bc_black">前往入场登记</RouterLink>
        <a :href="legacyUrl('/game.php')" class="b_button bc_black yellow">切换传统页 (game.php)</a>
      </div>
    </div>
  </div>
</template>
