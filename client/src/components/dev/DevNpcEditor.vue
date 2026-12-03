<template>
  <div class="space-y-4">
    <div v-if="statusMsg" class="rounded-lg bg-emerald-950/70 border border-emerald-500/50 px-4 py-2 text-xs text-emerald-200">
      {{ statusMsg }}
    </div>
    <div v-if="errorMsg" class="rounded-lg bg-rose-950/70 border border-rose-500/50 px-4 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-[320px_1fr] gap-4 items-start">
      <!-- Left NPC Roster -->
      <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-3 space-y-3">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-bold text-slate-100">NPC 模板目录 ({{ npcs.length }})</h3>
          <button
            class="px-2.5 py-1 rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 text-xs font-bold"
            @click="startCreateNpc"
          >
            + 新建 NPC
          </button>
        </div>

        <div class="flex gap-2 text-xs">
          <input
            v-model="searchQ"
            placeholder="搜索名称 / ID..."
            class="flex-1 rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100"
            @input="loadNpcs"
          />
          <select
            v-model="filterTier"
            class="rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100"
            @change="loadNpcs"
          >
            <option value="">全部阶层</option>
            <option value="boss">boss</option>
            <option value="artisan">artisan</option>
            <option value="hologram">hologram</option>
            <option value="minion">minion</option>
            <option value="special">special</option>
          </select>
        </div>

        <div class="max-h-[520px] overflow-y-auto space-y-1.5 pr-1">
          <button
            v-for="n in npcs"
            :key="n.id"
            class="w-full text-left rounded-lg border px-2.5 py-2 flex items-center gap-2.5 transition"
            :class="!creatingNew && draft.id === n.id
              ? 'bg-amber-500/15 border-amber-400 text-slate-100'
              : 'bg-slate-950/70 border-slate-800 text-slate-300 hover:border-slate-600'"
            @click="selectNpc(n)"
          >
            <img :src="`/img/n_${n.avatar}.gif`" class="w-9 h-9 rounded object-cover border border-slate-700 bg-slate-900 shrink-0" alt="" />
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-1">
                <span class="font-semibold text-xs truncate">#{{ n.id }} {{ n.name }}</span>
                <span class="px-1.5 py-0.5 rounded text-[10px] bg-slate-800 text-cyan-300 uppercase">{{ n.aiProfile.tier }}</span>
              </div>
              <div class="text-[11px] text-slate-400">
                Lv.{{ n.stats.level }} · HP {{ n.stats.maxHp }} · ATT {{ n.stats.att }}
              </div>
            </div>
          </button>
        </div>
      </div>

      <!-- Right NPC Editor Form -->
      <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-4 space-y-4 text-xs">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 pb-3">
          <div class="flex items-center gap-3">
            <img :src="`/img/n_${draft.avatar || 0}.gif`" class="w-11 h-11 rounded-lg object-cover border border-slate-700 bg-slate-950" alt="" />
            <div>
              <div class="text-sm font-bold text-slate-100">
                {{ creatingNew ? '新建 NPC 模板' : `编辑 NPC #${draft.id} · ${draft.name}` }}
              </div>
              <div class="text-[11px] text-slate-400">修改保存后立即写入 server/data/npcs.json 并热重载。</div>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <button
              v-if="!creatingNew"
              class="px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 font-medium"
              @click="cloneCurrentNpc"
            >
              克隆为新模板
            </button>
            <button
              class="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold"
              :disabled="busy"
              @click="saveNpc"
            >
              {{ creatingNew ? '创建并保存' : '保存 NPC' }}
            </button>
            <button
              v-if="!creatingNew"
              class="px-2.5 py-1.5 rounded-lg bg-rose-700/80 hover:bg-rose-600 text-white font-medium"
              :disabled="busy"
              @click="deleteNpc"
            >
              删除
            </button>
          </div>
        </div>

        <!-- Identity & AI Profile -->
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
          <label class="space-y-1 block col-span-2 sm:col-span-1">
            <span class="text-slate-400">名称</span>
            <input v-model="draft.name" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">AI Tier</span>
            <select v-model="draft.aiProfile.tier" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100">
              <option value="boss">boss</option>
              <option value="artisan">artisan</option>
              <option value="hologram">hologram</option>
              <option value="minion">minion</option>
              <option value="special">special</option>
            </select>
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">TypeID</span>
            <input v-model.number="draft.typeId" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">头像编号 (n_X.gif)</span>
            <input v-model.number="draft.avatar" type="number" min="0" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">性别</span>
            <select v-model="draft.gender" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100">
              <option value="m">m (男)</option>
              <option value="f">f (女)</option>
              <option value="n">n (中性)</option>
            </select>
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">社团 (Club)</span>
            <input v-model.number="draft.club" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">AI Pose / Tactic / Mode</span>
            <div class="grid grid-cols-3 gap-1">
              <input v-model.number="draft.aiProfile.pose" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-1.5 py-1 text-slate-100" title="pose" />
              <input v-model.number="draft.aiProfile.tactic" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-1.5 py-1 text-slate-100" title="tactic" />
              <input v-model.number="draft.aiProfile.mode" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-1.5 py-1 text-slate-100" title="mode" />
            </div>
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">AI 备注描述</span>
            <input v-model="draft.aiProfile.description" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>
        </div>

        <!-- Core Stats & Proficiencies -->
        <div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5 pt-2 border-t border-slate-800">
          <label class="space-y-1 block"><span class="text-slate-400">HP / MaxHP</span>
            <input v-model.number="draft.stats.maxHp" type="number" min="1" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" @change="draft.stats.hp = draft.stats.maxHp" />
          </label>
          <label class="space-y-1 block"><span class="text-slate-400">MaxSP</span>
            <input v-model.number="draft.stats.maxSp" type="number" min="1" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
          </label>
          <label class="space-y-1 block"><span class="text-slate-400">ATT</span>
            <input v-model.number="draft.stats.att" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
          </label>
          <label class="space-y-1 block"><span class="text-slate-400">DEF</span>
            <input v-model.number="draft.stats.def" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
          </label>
          <label class="space-y-1 block"><span class="text-slate-400">Level</span>
            <input v-model.number="draft.stats.level" type="number" min="1" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
          </label>
          <label class="space-y-1 block"><span class="text-slate-400">Skill 技巧</span>
            <input v-model.number="draft.stats.skill" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
          </label>
          <label class="space-y-1 block"><span class="text-slate-400">Money 掉落</span>
            <input v-model.number="draft.stats.money" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
          </label>
          <label class="space-y-1 block"><span class="text-slate-400">Rage</span>
            <input v-model.number="draft.stats.rage" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
          </label>
          <label class="space-y-1 block"><span class="text-slate-400">Horizon 视野</span>
            <input v-model.number="draft.stats.horizon" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
          </label>
          <label class="space-y-1 block"><span class="text-slate-400">Evolution / Prob</span>
            <div class="grid grid-cols-2 gap-1">
              <input v-model="draft.evolveTo" placeholder="evolveTo" class="w-full rounded bg-slate-950 border border-slate-700 px-1.5 py-1 text-slate-100" />
              <input v-model.number="draft.probability" type="number" step="0.05" placeholder="prob" class="w-full rounded bg-slate-950 border border-slate-700 px-1.5 py-1 text-slate-100" />
            </div>
          </label>
        </div>

        <!-- Weapon Proficiencies -->
        <div class="grid grid-cols-6 gap-2 pt-2 border-t border-slate-800">
          <label v-for="k in profKeys" :key="k" class="space-y-1 block">
            <span class="text-slate-400 uppercase">{{ k }}</span>
            <input v-model.number="draft.proficiencies[k]" type="number" min="0" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
          </label>
        </div>

        <!-- Equipment Slots + Catalog Picker -->
        <div class="pt-2 border-t border-slate-800 space-y-2.5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="font-bold text-slate-200">装备槽配置 (点击下拉筛选目录物品填充)</span>
            <input
              v-model="itemPickerQ"
              placeholder="筛选目录物品用于填入装备或背包..."
              class="rounded bg-slate-950 border border-slate-700 px-2.5 py-1 text-slate-100 w-64"
            />
          </div>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-2.5">
            <div v-for="slot in equipSlots" :key="slot.key" class="rounded-lg border border-slate-800 bg-slate-950/70 p-2.5 space-y-1.5">
              <div class="flex items-center justify-between">
                <span class="font-semibold text-amber-300">{{ slot.label }}</span>
                <button
                  v-if="draft.equipment[slot.key]"
                  class="text-[11px] text-rose-400 hover:text-rose-300"
                  @click="draft.equipment[slot.key] = undefined"
                >
                  清空
                </button>
              </div>
              <select
                class="w-full rounded bg-slate-900 border border-slate-700 px-2 py-1 text-slate-100"
                :value="draft.equipment[slot.key]?.templateId || ''"
                @change="setEquipSlotFromCatalog(slot.key, ($event.target as HTMLSelectElement).value)"
              >
                <option value="">(无装备 / 自定义)</option>
                <option v-for="it in pickerCatalog" :key="it.template.templateId" :value="it.template.templateId">
                  {{ it.template.name }} [{{ it.template.kind }} · E{{ it.template.effect }}]
                </option>
              </select>
              <div v-if="draft.equipment[slot.key]" class="grid grid-cols-4 gap-1.5">
                <input v-model="draft.equipment[slot.key]!.name" class="col-span-2 rounded bg-slate-900 border border-slate-800 px-1.5 py-1 text-slate-200" placeholder="名称" />
                <input v-model.number="draft.equipment[slot.key]!.effect" type="number" class="rounded bg-slate-900 border border-slate-800 px-1.5 py-1 text-slate-200" placeholder="Eff" />
                <input v-model.number="draft.equipment[slot.key]!.stack" type="number" class="rounded bg-slate-900 border border-slate-800 px-1.5 py-1 text-slate-200" placeholder="Stk" />
              </div>
            </div>
          </div>
        </div>

        <!-- Inventory Items -->
        <div class="pt-2 border-t border-slate-800 space-y-2">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="font-bold text-slate-200">随身背包 / 击杀掉落物品 ({{ draft.inventory?.length || 0 }})</span>
            <div class="flex items-center gap-2">
              <select v-model="selectedInvTemplateId" class="rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100 max-w-xs">
                <option v-for="it in pickerCatalog" :key="it.template.templateId" :value="it.template.templateId">
                  {{ it.template.name }} [{{ it.template.kind }}]
                </option>
              </select>
              <button class="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700 text-slate-100" @click="addInvItem">
                + 添加到背包
              </button>
            </div>
          </div>
          <div v-if="draft.inventory && draft.inventory.length > 0" class="flex flex-wrap gap-2">
            <div
              v-for="(inv, idx) in draft.inventory"
              :key="idx"
              class="rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1 flex items-center gap-2"
            >
              <span>{{ inv.name }} [{{ inv.kind }}·E{{ inv.effect }}×{{ inv.stack }}]</span>
              <button class="text-rose-400 hover:text-rose-300" @click="draft.inventory!.splice(idx, 1)">×</button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Per-Map NPC Spawns Editor Card -->
    <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-4 space-y-3 text-xs">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h3 class="text-sm font-bold text-slate-100">分图 NPC 刷新分布编辑 (NPCSpawns)</h3>
          <p class="text-[11px] text-slate-400">选择地图并配置该图刷新的 NPC ID 与数量（保存时保留该图的现有物品掉落表）。</p>
        </div>
        <div class="flex items-center gap-2">
          <select
            v-model.number="spawnMapId"
            class="rounded-lg bg-slate-950 border border-slate-700 px-3 py-1.5 text-slate-100"
            @change="loadMapNpcSpawns"
          >
            <option v-for="m in selectableMaps" :key="m.id" :value="m.id">
              {{ String(m.id).padStart(2, '0') }} · {{ m.name }} ({{ m.npcSpawnCount }}种NPC)
            </option>
          </select>
          <button
            class="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold"
            :disabled="busy || !spawnMapDetail"
            @click="saveMapNpcSpawns"
          >
            保存本图 NPC 刷新
          </button>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <select v-model.number="addNpcSpawnId" class="rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100">
          <option v-for="n in npcs" :key="n.id" :value="n.id">#{{ n.id }} {{ n.name }} ({{ n.aiProfile.tier }})</option>
        </select>
        <input v-model.number="addNpcSpawnCount" type="number" min="1" class="w-20 rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100" />
        <button class="px-3 py-1.5 rounded bg-amber-500 hover:bg-amber-400 text-slate-950 font-bold" @click="addOrUpdateMapNpcRow">
          添加 / 更新本图刷新
        </button>
      </div>

      <div class="flex flex-wrap gap-2">
        <div
          v-for="(cnt, nidStr) in mapNpcSpawns"
          :key="nidStr"
          class="rounded-lg border border-slate-800 bg-slate-950 px-3 py-1.5 flex items-center gap-2"
        >
          <span class="font-semibold text-amber-300">#{{ nidStr }} {{ npcNameById(Number(nidStr)) }}</span>
          <input
            type="number"
            min="1"
            :value="cnt"
            class="w-16 rounded bg-slate-900 border border-slate-700 px-1.5 py-0.5 text-slate-100"
            @input="mapNpcSpawns[String(nidStr)] = Math.max(1, Number(($event.target as HTMLInputElement).value) || 1)"
          />
          <button class="text-rose-400 hover:text-rose-300" @click="delete mapNpcSpawns[String(nidStr)]">移除</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import {
  apiAdminCatalogItems,
  apiDevCreateNpc,
  apiDevDeleteNpc,
  apiDevGetMap,
  apiDevListMaps,
  apiDevListNpcs,
  apiDevSaveMapSpawns,
  apiDevUpdateNpc,
} from '../../game/api';
import type {
  AdminCatalogItemEntry,
  DevMapDetail,
  DevMapSummary,
  DevNpcDef,
} from '../../game/types';

const props = defineProps<{ token: string }>();

const profKeys = ['wp', 'wk', 'wc', 'wg', 'wd', 'wf'] as const;
const equipSlots: Array<{ key: keyof DevNpcDef['equipment']; label: string }> = [
  { key: 'weapon', label: '武器 (Weapon)' },
  { key: 'body', label: '身体 (Body)' },
  { key: 'head', label: '头部 (Head)' },
  { key: 'arm', label: '手腕 (Arm)' },
  { key: 'foot', label: '足部 (Foot)' },
  { key: 'accessory', label: '饰品 (Accessory)' },
];

function emptyNpc(): DevNpcDef {
  return {
    id: 0,
    typeId: 11,
    name: '新 NPC',
    gender: 'm',
    avatar: 0,
    club: 0,
    stats: {
      hp: 300,
      maxHp: 300,
      maxSp: 200,
      att: 60,
      def: 40,
      level: 5,
      skill: 40,
      money: 150,
      rage: 0,
      rp: 0,
      horizon: 12,
    },
    proficiencies: { wp: 20, wk: 20, wc: 20, wg: 20, wd: 20, wf: 20 },
    aiProfile: { tier: 'minion', pose: 0, tactic: 0, mode: 0, description: '' },
    equipment: {},
    inventory: [],
  };
}

function cloneNpc(n: DevNpcDef): DevNpcDef {
  return JSON.parse(JSON.stringify(n));
}

const npcs = ref<DevNpcDef[]>([]);
const catalog = ref<AdminCatalogItemEntry[]>([]);
const maps = ref<DevMapSummary[]>([]);
const searchQ = ref('');
const filterTier = ref('');
const creatingNew = ref(false);
const draft = ref<DevNpcDef>(emptyNpc());

const itemPickerQ = ref('');
const selectedInvTemplateId = ref('');

const spawnMapId = ref(0);
const spawnMapDetail = ref<DevMapDetail | null>(null);
const mapNpcSpawns = ref<Record<string, number>>({});
const addNpcSpawnId = ref(1);
const addNpcSpawnCount = ref(1);

const busy = ref(false);
const statusMsg = ref('');
const errorMsg = ref('');

const selectableMaps = computed(() => maps.value.filter((m) => m.id !== 99));

const pickerCatalog = computed(() => {
  const q = itemPickerQ.value.trim().toLowerCase();
  const list = q
    ? catalog.value.filter(
        (e) =>
          e.template.name.toLowerCase().includes(q) ||
          e.template.templateId.toLowerCase().includes(q) ||
          e.template.kind.toLowerCase().includes(q),
      )
    : catalog.value;
  return list.slice(0, 150);
});

function npcNameById(id: number): string {
  return npcs.value.find((n) => n.id === id)?.name || '未知NPC';
}

async function loadNpcs() {
  try {
    const res = await apiDevListNpcs(props.token, { q: searchQ.value.trim(), tier: filterTier.value });
    npcs.value = res.npcs;
    if (npcs.value.length > 0 && !creatingNew.value && draft.value.id === 0) {
      selectNpc(npcs.value[0]);
      addNpcSpawnId.value = npcs.value[0].id;
    }
  } catch (err: any) {
    errorMsg.value = err?.message || '加载 NPC 列表失败';
  }
}

function selectNpc(n: DevNpcDef) {
  creatingNew.value = false;
  draft.value = cloneNpc(n);
}

function startCreateNpc() {
  creatingNew.value = true;
  draft.value = emptyNpc();
}

function cloneCurrentNpc() {
  creatingNew.value = true;
  const cp = cloneNpc(draft.value);
  cp.id = 0;
  cp.name = `${cp.name} (副本)`;
  draft.value = cp;
}

function setEquipSlotFromCatalog(slot: keyof DevNpcDef['equipment'], templateId: string) {
  if (!templateId) {
    draft.value.equipment[slot] = undefined;
    return;
  }
  const found = catalog.value.find((e) => e.template.templateId === templateId);
  if (!found) return;
  const t = found.template;
  draft.value.equipment[slot] = {
    templateId: t.templateId,
    name: t.name,
    kind: t.kind,
    effect: t.effect,
    stack: t.stack,
    flags: t.flags ? [...t.flags] : [],
    meta: t.meta,
  };
}

function addInvItem() {
  const found = catalog.value.find((e) => e.template.templateId === selectedInvTemplateId.value);
  if (!found) return;
  const t = found.template;
  draft.value.inventory = draft.value.inventory || [];
  draft.value.inventory.push({
    templateId: t.templateId,
    name: t.name,
    kind: t.kind,
    effect: t.effect,
    stack: t.stack,
    flags: t.flags ? [...t.flags] : [],
    meta: t.meta,
  });
}

async function saveNpc() {
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    if (creatingNew.value) {
      const res = await apiDevCreateNpc(props.token, { ...draft.value, id: undefined });
      creatingNew.value = false;
      draft.value = cloneNpc(res.npc);
      statusMsg.value = `已创建 NPC #${res.npc.id}「${res.npc.name}」并热重载。`;
    } else {
      const res = await apiDevUpdateNpc(props.token, draft.value.id, draft.value);
      draft.value = cloneNpc(res.npc);
      statusMsg.value = `已更新 NPC #${res.npc.id}「${res.npc.name}」并热重载。`;
    }
    await loadNpcs();
  } catch (err: any) {
    errorMsg.value = err?.message || '保存 NPC 失败';
  } finally {
    busy.value = false;
  }
}

async function deleteNpc() {
  if (creatingNew.value || draft.value.id <= 0) return;
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const id = draft.value.id;
    await apiDevDeleteNpc(props.token, id);
    statusMsg.value = `已删除 NPC #${id} 并热重载。`;
    creatingNew.value = false;
    draft.value = emptyNpc();
    await loadNpcs();
  } catch (err: any) {
    errorMsg.value = err?.message || '删除 NPC 失败';
  } finally {
    busy.value = false;
  }
}

async function loadMapNpcSpawns() {
  try {
    const res = await apiDevGetMap(props.token, spawnMapId.value, 0);
    spawnMapDetail.value = res;
    const raw = res.map.branches[0]?.npcSpawns || {};
    mapNpcSpawns.value = { ...raw };
  } catch (err: any) {
    errorMsg.value = err?.message || '加载地图 NPC 刷新配置失败';
  }
}

function addOrUpdateMapNpcRow() {
  if (addNpcSpawnId.value <= 0) return;
  mapNpcSpawns.value[String(addNpcSpawnId.value)] = Math.max(1, addNpcSpawnCount.value || 1);
}

async function saveMapNpcSpawns() {
  if (!spawnMapDetail.value) return;
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const existingItemSpawns = (spawnMapDetail.value.resolvedSpawns || [])
      .filter((s) => Boolean(s.item.templateId))
      .map((s) => ({
        areaStage: s.areaStage,
        count: s.count,
        spawnTier: s.spawnTier || 'ground',
        templateId: s.item.templateId as string,
        flags: s.item.flags,
        effect: s.item.effect,
        stack: s.item.stack,
      }));
    const npcPayload: Record<number, number> = {};
    for (const [k, v] of Object.entries(mapNpcSpawns.value)) {
      const idNum = Number(k);
      if (idNum > 0 && v > 0) npcPayload[idNum] = v;
    }
    await apiDevSaveMapSpawns(props.token, spawnMapId.value, {
      branchIdx: 0,
      itemSpawns: existingItemSpawns,
      npcSpawns: npcPayload,
    });
    statusMsg.value = `地图 ${String(spawnMapId.value).padStart(2, '0')} NPC 刷新数量已保存并热重载。`;
    await loadMapNpcSpawns();
  } catch (err: any) {
    errorMsg.value = err?.message || '保存地图 NPC 刷新失败';
  } finally {
    busy.value = false;
  }
}

onMounted(async () => {
  const [, cRes, mRes] = await Promise.all([
    loadNpcs(),
    apiAdminCatalogItems(props.token, { limit: 1500 }),
    apiDevListMaps(props.token),
  ]);
  catalog.value = cRes.items;
  maps.value = mRes.maps;
  if (catalog.value.length > 0) {
    selectedInvTemplateId.value = catalog.value[0].template.templateId;
  }
  await loadMapNpcSpawns();
});
</script>
