<template>
  <div class="space-y-4">
    <!-- Top Filter & Health Bar -->
    <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-4 flex flex-wrap items-center justify-between gap-3 text-xs">
      <div class="flex flex-wrap items-center gap-2.5">
        <input
          v-model="searchQ"
          placeholder="搜索物品名称 / templateId / kind..."
          class="rounded-lg bg-slate-950 border border-slate-700 px-3 py-1.5 text-slate-100 w-64"
          @input="loadCatalog"
        />
        <select
          v-model="categoryFilter"
          class="rounded-lg bg-slate-950 border border-slate-700 px-3 py-1.5 text-slate-100"
          @change="loadCatalog"
        >
          <option value="">全部分域 (Categories)</option>
          <option value="weapons">weapons (武器)</option>
          <option value="armors">armors (防具)</option>
          <option value="consumables">consumables (补给)</option>
          <option value="utilities">utilities (道具)</option>
          <option value="materials">materials (合成/杂物)</option>
          <option value="traps">traps (陷阱)</option>
          <option value="special">special (特殊)</option>
        </select>
        <span v-if="health" class="px-2.5 py-1 rounded bg-slate-950 border border-slate-800 text-slate-300">
          模板总数: <strong class="text-amber-300">{{ health.templateCount }}</strong>
        </span>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          class="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-600/60"
          :disabled="busy"
          @click="validateCatalog"
        >
          校验引用完整性
        </button>
        <button
          class="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-600/60"
          :disabled="busy"
          @click="reloadCatalog"
        >
          手动热重载目录
        </button>
        <button
          class="px-3 py-1.5 rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 font-bold"
          @click="startCreateItem"
        >
          + 新建物品模板
        </button>
      </div>
    </div>

    <div v-if="statusMsg" class="rounded-lg bg-emerald-950/70 border border-emerald-500/50 px-4 py-2 text-xs text-emerald-200">
      {{ statusMsg }}
    </div>
    <div v-if="errorMsg" class="rounded-lg bg-rose-950/70 border border-rose-500/50 px-4 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <!-- Main Split View -->
    <div class="grid grid-cols-1 lg:grid-cols-[1fr_400px] gap-4 items-start">
      <!-- Catalog Table -->
      <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 overflow-x-auto max-h-[620px] overflow-y-auto">
        <table class="w-full text-xs text-left">
          <thead class="bg-slate-950/90 text-slate-400 border-b border-slate-800 sticky top-0">
            <tr>
              <th class="px-3 py-2">物品</th>
              <th class="px-2 py-2">Kind</th>
              <th class="px-2 py-2">Eff / Stk</th>
              <th class="px-2 py-2">Behavior</th>
              <th class="px-2 py-2">引用数</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/70">
            <tr
              v-for="entry in items"
              :key="entry.template.templateId"
              class="cursor-pointer transition"
              :class="!creatingNew && draft.templateId === entry.template.templateId
                ? 'bg-amber-500/15'
                : 'hover:bg-slate-800/40'"
              @click="selectEntry(entry)"
            >
              <td class="px-3 py-2">
                <div class="flex items-center gap-2">
                  <img
                    :src="`/assets/items/${resolveItemIconKey(entry.template)}.png`"
                    class="w-6 h-6 rounded bg-slate-950 object-contain border border-slate-800"
                    alt=""
                  />
                  <div>
                    <div class="font-semibold text-slate-100 flex items-center gap-1.5">
                      <span>{{ entry.template.name }}</span>
                      <span v-if="entry.template.deprecated" class="px-1 py-0.5 rounded bg-rose-900/80 text-rose-200 text-[10px]">废弃</span>
                    </div>
                    <div class="text-[10px] text-slate-500 font-mono">{{ entry.template.templateId }}</div>
                  </div>
                </div>
              </td>
              <td class="px-2 py-2 font-mono text-cyan-300">{{ entry.template.kind }}</td>
              <td class="px-2 py-2 text-slate-200">{{ entry.template.effect }} / {{ entry.template.stack }}</td>
              <td class="px-2 py-2 font-mono text-[11px] text-slate-400">{{ entry.template.behaviorId }}</td>
              <td class="px-2 py-2">
                <span class="px-1.5 py-0.5 rounded bg-slate-800 text-slate-300">{{ entry.whereUsedCount }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Right Template Editor -->
      <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-4 space-y-3 text-xs">
        <div class="flex items-center justify-between border-b border-slate-800 pb-2.5">
          <div class="flex items-center gap-2.5">
            <img
              :src="`/assets/items/${resolveItemIconKey(draft)}.png`"
              class="w-9 h-9 rounded-lg bg-slate-950 object-contain border border-slate-700"
              alt=""
            />
            <div>
              <div class="text-sm font-bold text-slate-100">
                {{ creatingNew ? '新建物品模板' : draft.name }}
              </div>
              <div class="text-[11px] text-slate-400 font-mono">{{ draft.templateId || '(留空自动生成ID)' }}</div>
            </div>
          </div>
          <button
            v-if="!creatingNew"
            class="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700 text-slate-200"
            @click="cloneCurrentItem"
          >
            克隆
          </button>
        </div>

        <label class="space-y-1 block">
          <span class="text-slate-400">Template ID {{ creatingNew ? '(可选，留空自动生成)' : '(主键不可修改)' }}</span>
          <input
            v-model="draft.templateId"
            :disabled="!creatingNew"
            placeholder="例如 wp_custom_blade"
            class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 font-mono text-slate-100 disabled:text-slate-500"
          />
        </label>

        <div class="grid grid-cols-2 gap-2.5">
          <label class="space-y-1 block">
            <span class="text-slate-400">物品名称</span>
            <input v-model="draft.name" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">Kind (如 WP/WG/DB/HH/HM)</span>
            <input v-model="draft.kind" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 font-mono text-slate-100" />
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">Effect (威力/回复量)</span>
            <input v-model.number="draft.effect" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">Stack (耐久/堆叠)</span>
            <input v-model.number="draft.stack" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">Behavior ID</span>
            <input v-model="draft.behaviorId" placeholder="自动识别或手动填写" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 font-mono text-slate-100" />
          </label>
          <label class="space-y-1 block">
            <span class="text-slate-400">WeaponClass (如 shotgun/sniper)</span>
            <input v-model="draft.weaponClass" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 font-mono text-slate-100" />
          </label>
        </div>

        <label class="space-y-1 block">
          <span class="text-slate-400">Flags (逗号分隔，如 r,f,N)</span>
          <input v-model="flagsText" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 font-mono text-slate-100" />
        </label>

        <label class="space-y-1 block">
          <span class="text-slate-400">Tags (逗号分隔)</span>
          <input v-model="tagsText" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
        </label>

        <label class="space-y-1 block">
          <span class="text-slate-400">Meta 说明</span>
          <input v-model="draft.meta" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
        </label>

        <label class="flex items-center gap-2 cursor-pointer pt-1">
          <input v-model="draft.deprecated" type="checkbox" class="accent-rose-500" />
          <span class="text-slate-300">标记为已废弃 (deprecated)</span>
        </label>

        <div class="pt-3 border-t border-slate-800 flex flex-wrap items-center justify-between gap-2">
          <button
            class="px-4 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold"
            :disabled="busy"
            @click="saveItem"
          >
            {{ creatingNew ? '创建并保存' : '保存修改' }}
          </button>

          <div v-if="!creatingNew" class="flex items-center gap-2">
            <span v-if="selectedUsageCount > 0" class="text-[11px] text-amber-300">
              被 {{ selectedUsageCount }} 处引用
            </span>
            <button
              class="px-3 py-2 rounded-lg bg-rose-700/80 hover:bg-rose-600 text-white font-medium"
              :disabled="busy"
              @click="deleteItem"
            >
              {{ selectedUsageCount > 0 ? '强制删除' : '删除模板' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import {
  apiAdminCatalogHealth,
  apiAdminCatalogItems,
  apiAdminCatalogReload,
  apiAdminCatalogValidate,
  apiDevCreateItem,
  apiDevDeleteItem,
  apiDevUpdateItem,
} from '../../game/api';
import { resolveItemIconKey } from '../../game/assets';
import type {
  AdminCatalogItemEntry,
  CatalogHealthReport,
  ItemTemplate,
} from '../../game/types';

const props = defineProps<{ token: string }>();

function emptyTemplate(): ItemTemplate {
  return {
    templateId: '',
    name: '新测试道具',
    kind: 'WP',
    effect: 30,
    stack: 10,
    flags: [],
    meta: '',
    behaviorId: 'weapon_melee',
    tags: [],
    deprecated: false,
    weaponClass: '',
  };
}

const items = ref<AdminCatalogItemEntry[]>([]);
const health = ref<CatalogHealthReport | null>(null);
const searchQ = ref('');
const categoryFilter = ref('');

const creatingNew = ref(false);
const draft = ref<ItemTemplate>(emptyTemplate());
const flagsText = ref('');
const tagsText = ref('');
const selectedUsageCount = ref(0);

const busy = ref(false);
const statusMsg = ref('');
const errorMsg = ref('');

function parseCsv(s: string): string[] {
  return s
    .split(',')
    .map((p) => p.trim())
    .filter(Boolean);
}

async function loadCatalog() {
  try {
    const [cRes, hRes] = await Promise.all([
      apiAdminCatalogItems(props.token, {
        q: searchQ.value.trim(),
        category: categoryFilter.value || undefined,
        limit: 300,
      }),
      apiAdminCatalogHealth(props.token),
    ]);
    items.value = cRes.items;
    health.value = hRes.health;
    if (items.value.length > 0 && !creatingNew.value && !draft.value.templateId) {
      selectEntry(items.value[0]);
    }
  } catch (err: any) {
    errorMsg.value = err?.message || '加载物品目录失败';
  }
}

function selectEntry(entry: AdminCatalogItemEntry) {
  creatingNew.value = false;
  draft.value = JSON.parse(JSON.stringify(entry.template));
  flagsText.value = (draft.value.flags || []).join(', ');
  tagsText.value = (draft.value.tags || []).join(', ');
  selectedUsageCount.value = entry.whereUsedCount || 0;
}

function startCreateItem() {
  creatingNew.value = true;
  draft.value = emptyTemplate();
  flagsText.value = '';
  tagsText.value = '';
  selectedUsageCount.value = 0;
}

function cloneCurrentItem() {
  creatingNew.value = true;
  const cp: ItemTemplate = JSON.parse(JSON.stringify(draft.value));
  cp.templateId = '';
  cp.name = `${cp.name} (副本)`;
  draft.value = cp;
  selectedUsageCount.value = 0;
}

async function saveItem() {
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const payload: ItemTemplate = {
      ...draft.value,
      flags: parseCsv(flagsText.value),
      tags: parseCsv(tagsText.value),
    };
    if (creatingNew.value) {
      const res = await apiDevCreateItem(props.token, payload);
      creatingNew.value = false;
      draft.value = JSON.parse(JSON.stringify(res.template));
      statusMsg.value = `已创建物品模板「${res.template.name}」(${res.template.templateId}) 至 ${res.category}.json。`;
    } else {
      const res = await apiDevUpdateItem(props.token, payload.templateId, payload);
      draft.value = JSON.parse(JSON.stringify(res.template));
      statusMsg.value = `已保存物品模板「${res.template.name}」并热重载。`;
    }
    await loadCatalog();
  } catch (err: any) {
    errorMsg.value = err?.message || '保存物品模板失败';
  } finally {
    busy.value = false;
  }
}

async function deleteItem() {
  if (creatingNew.value || !draft.value.templateId) return;
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const tid = draft.value.templateId;
    await apiDevDeleteItem(props.token, tid, selectedUsageCount.value > 0);
    statusMsg.value = `已删除物品模板 ${tid} 并热重载。`;
    draft.value = emptyTemplate();
    await loadCatalog();
  } catch (err: any) {
    errorMsg.value = err?.message || '删除物品模板失败';
  } finally {
    busy.value = false;
  }
}

async function validateCatalog() {
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const res = await apiAdminCatalogValidate(props.token);
    if (res.ok) {
      statusMsg.value = `目录完整性校验通过（共 ${res.health?.templateCount ?? 0} 条模板）。`;
    } else {
      errorMsg.value = res.error || '目录校验发现问题';
    }
  } catch (err: any) {
    errorMsg.value = err?.message || '校验失败';
  } finally {
    busy.value = false;
  }
}

async function reloadCatalog() {
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const res = await apiAdminCatalogReload(props.token);
    health.value = res.health;
    statusMsg.value = `目录已手动热重载（${res.health.templateCount} 条模板）。`;
    await loadCatalog();
  } catch (err: any) {
    errorMsg.value = err?.message || '热重载失败';
  } finally {
    busy.value = false;
  }
}

onMounted(loadCatalog);
</script>
