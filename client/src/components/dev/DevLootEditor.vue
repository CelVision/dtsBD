<template>
  <div class="space-y-4">
    <!-- Top Map & Branch Selector -->
    <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-4 flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-3">
        <label class="text-xs text-slate-300 flex items-center gap-2">
          <span class="font-semibold text-amber-300">掉落表目标地图</span>
          <select
            v-model.number="selectedMapId"
            class="rounded-lg bg-slate-950 border border-slate-700 px-3 py-1.5 text-sm text-slate-100"
            @change="onSelectMap"
          >
            <option v-for="m in maps" :key="m.id" :value="m.id">
              {{ String(m.id).padStart(2, '0') }} · {{ m.name }}{{ m.id === 99 ? ' (全局随机池)' : '' }} ({{ m.itemSpawnCount }}条)
            </option>
          </select>
        </label>

        <label v-if="detail && detail.map.branches.length > 1" class="text-xs text-slate-300 flex items-center gap-2">
          <span>分支</span>
          <select
            v-model.number="selectedBranchIdx"
            class="rounded-lg bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-xs text-slate-100"
            @change="loadMapDetail"
          >
            <option v-for="(br, idx) in detail.map.branches" :key="idx" :value="idx">
              #{{ idx }} {{ br.name }}
            </option>
          </select>
        </label>

        <button
          class="px-3 py-1.5 rounded-lg bg-indigo-600/80 hover:bg-indigo-500 text-white text-xs font-semibold"
          @click="showRebalance = !showRebalance"
        >
          {{ showRebalance ? '收起价值重分配' : '价值重分配 / 宝箱分级工具' }}
        </button>
      </div>

      <div class="flex items-center gap-2">
        <button
          class="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold shadow"
          :disabled="busy || !detail"
          @click="saveSpawns"
        >
          保存掉落配置并热重载
        </button>
      </div>
    </div>

    <div v-if="statusMsg" class="rounded-lg bg-emerald-950/70 border border-emerald-500/50 px-4 py-2 text-xs text-emerald-200">
      {{ statusMsg }}
    </div>
    <div v-if="errorMsg" class="rounded-lg bg-rose-950/70 border border-rose-500/50 px-4 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <!-- Live Summary Stats Bar -->
    <div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
      <div class="rounded-lg border border-slate-800 bg-slate-900/70 p-2.5">
        <div class="text-[11px] text-slate-400">总配置条目 / 数量</div>
        <div class="text-base font-bold text-slate-100">{{ spawns.length }} 条 · {{ localStats.totalCount }} 件</div>
      </div>
      <div class="rounded-lg border border-amber-500/30 bg-amber-950/20 p-2.5">
        <div class="text-[11px] text-amber-300">大宝箱 (large_chest)</div>
        <div class="text-base font-bold text-amber-200">{{ localStats.largeChestCount }} 件</div>
      </div>
      <div class="rounded-lg border border-cyan-500/30 bg-cyan-950/20 p-2.5">
        <div class="text-[11px] text-cyan-300">小补给箱 (small/ground)</div>
        <div class="text-base font-bold text-cyan-200">{{ localStats.smallChestCount }} 件</div>
      </div>
      <div class="rounded-lg border border-emerald-500/30 bg-emerald-950/20 p-2.5">
        <div class="text-[11px] text-emerald-300">地面强制散落</div>
        <div class="text-base font-bold text-emerald-200">{{ localStats.groundForcedCount }} 件</div>
      </div>
      <div class="rounded-lg border border-slate-800 bg-slate-900/70 p-2.5">
        <div class="text-[11px] text-slate-400">加权平均效果值</div>
        <div class="text-base font-bold text-slate-100">{{ localStats.avgEffect.toFixed(1) }}</div>
      </div>
    </div>

    <!-- Value Rebalance Panel -->
    <div v-if="showRebalance" class="rounded-xl border border-indigo-500/40 bg-indigo-950/25 p-4 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h3 class="text-sm font-bold text-indigo-200">一键价值重分配 (Tier &amp; Count Rebalance)</h3>
          <p class="text-[11px] text-slate-400">
            按物品 Effect / 稀有Flag 自动重新划分「大宝箱」「小补给箱」「地面强制刷新」，并按比例缩放数量。
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button
            class="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-xs text-slate-100 border border-slate-600"
            :disabled="busy"
            @click="runRebalance(true)"
          >
            预览重分配 (Dry Run)
          </button>
          <button
            class="px-3 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-xs font-semibold text-white"
            :disabled="busy"
            @click="runRebalance(false)"
          >
            应用重分配并写入 JSON
          </button>
        </div>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
        <label class="space-y-1 block">
          <span class="text-slate-300">大宝箱最低 Effect 阈值</span>
          <input v-model.number="rebalanceCfg.rareEffectMin" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
        </label>
        <label class="space-y-1 block">
          <span class="text-slate-300">小箱子最低 Effect 阈值</span>
          <input v-model.number="rebalanceCfg.smallChestEffectMin" type="number" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
        </label>
        <label class="space-y-1 block">
          <span class="text-slate-300">稀有物单条最大 Count</span>
          <input v-model.number="rebalanceCfg.rareMaxCount" type="number" min="1" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
        </label>
        <label class="space-y-1 block">
          <span class="text-slate-300">总投放数量倍率</span>
          <input v-model.number="rebalanceCfg.countScale" type="number" step="0.1" min="0.2" max="5" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
        </label>
      </div>

      <div v-if="rebalanceResult" class="rounded-lg border border-slate-700/70 bg-slate-950/75 p-3 text-xs grid grid-cols-1 sm:grid-cols-2 gap-3">
        <div>
          <div class="font-semibold text-slate-400 mb-1">调整前</div>
          <div>总计 {{ rebalanceResult.beforeStats.totalCount }} 件 · 大箱 {{ rebalanceResult.beforeStats.largeChestCount }} · 小箱 {{ rebalanceResult.beforeStats.smallChestCount }} · 地面 {{ rebalanceResult.beforeStats.groundForcedCount }} · 均值 {{ rebalanceResult.beforeStats.avgEffect }}</div>
        </div>
        <div>
          <div class="font-semibold text-emerald-300 mb-1">调整后 {{ rebalanceResult.saved ? '(已保存)' : '(预览)' }}</div>
          <div>总计 {{ rebalanceResult.afterStats.totalCount }} 件 · 大箱 {{ rebalanceResult.afterStats.largeChestCount }} · 小箱 {{ rebalanceResult.afterStats.smallChestCount }} · 地面 {{ rebalanceResult.afterStats.groundForcedCount }} · 均值 {{ rebalanceResult.afterStats.avgEffect }}</div>
        </div>
      </div>
    </div>

    <!-- Add New Item Spawn Bar -->
    <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-3 flex flex-wrap items-center gap-2.5 text-xs">
      <span class="font-semibold text-amber-300">+ 新增掉落条目：</span>
      <input
        v-model="pickerQuery"
        placeholder="搜索物品名称 / templateId / kind..."
        class="rounded-lg bg-slate-950 border border-slate-700 px-3 py-1.5 text-slate-100 w-60"
      />
      <select
        v-model="selectedNewTemplateId"
        class="rounded-lg bg-slate-950 border border-slate-700 px-3 py-1.5 text-slate-100 max-w-xs"
      >
        <option v-for="entry in filteredCatalog" :key="entry.template.templateId" :value="entry.template.templateId">
          {{ entry.template.name }} [{{ entry.template.kind }} · E{{ entry.template.effect }}] ({{ entry.template.templateId }})
        </option>
      </select>
      <label class="flex items-center gap-1 text-slate-300">
        <span>阶段</span>
        <input v-model.number="newAreaStage" type="number" min="0" class="w-14 rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
      </label>
      <label class="flex items-center gap-1 text-slate-300">
        <span>数量</span>
        <input v-model.number="newCount" type="number" min="1" class="w-16 rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
      </label>
      <select v-model="newTier" class="rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100">
        <option value="auto">智能分级 → {{ tierLabel(newItemSmartTier) }}</option>
        <option value="large_chest">大宝箱 (large_chest)</option>
        <option value="small_chest">小补给箱 (small_chest)</option>
        <option value="ground_forced">地面强制散落 (ground_forced)</option>
      </select>
      <button
        class="px-3 py-1.5 rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 font-bold"
        :disabled="!selectedNewTemplateId"
        @click="addSpawnRow"
      >
        添加到列表
      </button>
    </div>

    <!-- ItemSpawns Table -->
    <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 overflow-x-auto">
      <table class="w-full text-xs text-left">
        <thead class="bg-slate-950/80 text-slate-400 border-b border-slate-800">
          <tr>
            <th class="px-3 py-2.5">物品模板</th>
            <th class="px-2 py-2.5">Kind</th>
            <th class="px-2 py-2.5">Effect</th>
            <th class="px-2 py-2.5">Stack</th>
            <th class="px-2 py-2.5">禁区阶段</th>
            <th class="px-2 py-2.5">投放数 (Count)</th>
            <th class="px-2 py-2.5">容器分级 (SpawnTier)</th>
            <th class="px-2 py-2.5">智能分级提示</th>
            <th class="px-3 py-2.5 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/70">
          <tr v-for="(sp, idx) in spawns" :key="`${sp.item.templateId || sp.item.name}_${idx}`" class="hover:bg-slate-800/35">
            <td class="px-3 py-2">
              <div class="flex items-center gap-2">
                <img
                  :src="`/assets/items/${resolveItemIconKey(sp.item)}.png`"
                  class="w-6 h-6 rounded bg-slate-950 object-contain border border-slate-800"
                  alt=""
                />
                <div>
                  <div class="font-semibold text-slate-100">{{ sp.item.name }}</div>
                  <div class="text-[10px] text-slate-500 font-mono">{{ sp.item.templateId || '(按名称匹配)' }}</div>
                </div>
              </div>
            </td>
            <td class="px-2 py-2 font-mono text-cyan-300">{{ sp.item.kind }}</td>
            <td class="px-2 py-2">
              <input v-model.number="sp.item.effect" type="number" class="w-20 rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
            </td>
            <td class="px-2 py-2">
              <input v-model.number="sp.item.stack" type="number" class="w-16 rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
            </td>
            <td class="px-2 py-2">
              <input v-model.number="sp.areaStage" type="number" min="0" class="w-14 rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
            </td>
            <td class="px-2 py-2">
              <input v-model.number="sp.count" type="number" min="0" class="w-16 rounded bg-slate-950 border border-slate-700 px-2 py-1 text-slate-100" />
            </td>
            <td class="px-2 py-2">
              <span
                v-if="(sp.item.kind || '').startsWith('TO')"
                class="inline-block px-2 py-1 rounded bg-rose-950/70 border border-rose-500/40 text-rose-200 text-[11px] font-medium"
              >
                自然陷阱 (TO)
              </span>
              <select
                v-else
                v-model="sp.spawnTier"
                class="rounded bg-slate-950 border px-2 py-1 text-xs font-medium"
                :class="tierSelectClass(sp.spawnTier)"
              >
                <option value="large_chest">大宝箱 (large_chest)</option>
                <option value="small_chest">小补给箱 (small_chest)</option>
                <option value="ground_forced">地面强制散落 (ground_forced)</option>
                <option value="ground">自动智能分级 (跟随游戏规则)</option>
              </select>
            </td>
            <td class="px-2 py-2 text-[11px] text-slate-300">
              {{ tierLabel(computeInGameTier(sp.item, Number(sp.count) || 0)) }}
            </td>
            <td class="px-3 py-2 text-right">
              <button
                class="px-2 py-1 rounded bg-rose-900/70 hover:bg-rose-700 text-rose-100 text-[11px]"
                @click="removeSpawnRow(idx)"
              >
                移除
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import {
  apiAdminCatalogItems,
  apiDevGetMap,
  apiDevListMaps,
  apiDevRebalanceMapLoot,
  apiDevSaveMapSpawns,
} from '../../game/api';
import { resolveItemIconKey } from '../../game/assets';
import type {
  AdminCatalogItemEntry,
  DevLootRebalanceResult,
  DevMapDetail,
  DevMapItemSpawn,
  DevMapSummary,
} from '../../game/types';

const props = defineProps<{ token: string }>();

const maps = ref<DevMapSummary[]>([]);
const selectedMapId = ref(0);
const selectedBranchIdx = ref(0);
const detail = ref<DevMapDetail | null>(null);
const spawns = ref<DevMapItemSpawn[]>([]);
const catalog = ref<AdminCatalogItemEntry[]>([]);

const pickerQuery = ref('');
const selectedNewTemplateId = ref('');
const newAreaStage = ref(0);
const newCount = ref(1);
const newTier = ref<'auto' | 'large_chest' | 'small_chest' | 'ground_forced'>('auto');

function computeInGameTier(
  item: { kind?: string; effect?: number } | undefined,
  count: number,
): 'trap' | 'large_chest' | 'small_chest' {
  const kind = item?.kind || '';
  if (kind.startsWith('TO')) return 'trap';
  if (kind.startsWith('W') || kind.startsWith('D')) {
    if (count <= 2 || (Number(item?.effect) || 0) >= 120) {
      return 'large_chest';
    }
  }
  return 'small_chest';
}

function normalizeDisplayTier(
  rawTier: string | undefined,
  item: { kind?: string; effect?: number } | undefined,
  count: number,
  computedTier?: string,
): 'trap' | 'large_chest' | 'small_chest' | 'ground_forced' {
  if ((item?.kind || '').startsWith('TO')) return 'trap';
  if (rawTier === 'large_chest' || rawTier === 'chest') return 'large_chest';
  if (rawTier === 'small_chest') return 'small_chest';
  if (rawTier === 'ground_forced') return 'ground_forced';
  if (computedTier === 'large_chest' || computedTier === 'small_chest' || computedTier === 'ground_forced') {
    return computedTier;
  }
  return computeInGameTier(item, count);
}

function tierLabel(tier: string | undefined): string {
  switch (tier) {
    case 'large_chest':
    case 'chest':
      return '大宝箱';
    case 'small_chest':
      return '小补给箱';
    case 'ground_forced':
      return '地面强制散落';
    case 'trap':
      return '自然陷阱';
    default:
      return '自动智能分级';
  }
}

function tierSelectClass(tier: string | undefined): string {
  switch (tier) {
    case 'large_chest':
    case 'chest':
      return 'border-amber-500/50 text-amber-200';
    case 'small_chest':
      return 'border-cyan-500/50 text-cyan-200';
    case 'ground_forced':
      return 'border-emerald-500/50 text-emerald-200';
    default:
      return 'border-slate-700 text-slate-300';
  }
}

function hydrateResolvedSpawns(list: DevMapItemSpawn[] | undefined): DevMapItemSpawn[] {
  return (list || []).map((s) => {
    const cnt = Number(s.count) || 0;
    const item = { ...s.item };
    const effective = normalizeDisplayTier(s.spawnTier, item, cnt, s.computedTier);
    return {
      ...s,
      spawnTier: effective,
      computedTier: computeInGameTier(item, cnt),
      item,
    };
  });
}

const showRebalance = ref(false);
const rebalanceCfg = ref({
  rareEffectMin: 150,
  smallChestEffectMin: 55,
  rareMaxCount: 2,
  countScale: 1.0,
});
const rebalanceResult = ref<DevLootRebalanceResult | null>(null);

const busy = ref(false);
const statusMsg = ref('');
const errorMsg = ref('');

const filteredCatalog = computed(() => {
  const q = pickerQuery.value.trim().toLowerCase();
  const list = q
    ? catalog.value.filter(
        (e) =>
          e.template.name.toLowerCase().includes(q) ||
          e.template.templateId.toLowerCase().includes(q) ||
          e.template.kind.toLowerCase().includes(q),
      )
    : catalog.value;
  return list.slice(0, 120);
});

const selectedNewTemplate = computed(() =>
  catalog.value.find((e) => e.template.templateId === selectedNewTemplateId.value)?.template,
);

const newItemSmartTier = computed(() =>
  computeInGameTier(selectedNewTemplate.value, Math.max(1, Number(newCount.value) || 1)),
);

const localStats = computed(() => {
  let totalCount = 0;
  let largeChestCount = 0;
  let smallChestCount = 0;
  let groundForcedCount = 0;
  let effSum = 0;
  for (const sp of spawns.value) {
    const cnt = Math.max(0, Number(sp.count) || 0);
    if (cnt === 0 || (sp.item.kind || '').startsWith('TO')) continue;
    totalCount += cnt;
    effSum += (Number(sp.item.effect) || 0) * cnt;
    const tier =
      sp.spawnTier === 'ground' || !sp.spawnTier
        ? computeInGameTier(sp.item, cnt)
        : sp.spawnTier;
    if (tier === 'large_chest' || tier === 'chest') largeChestCount += cnt;
    else if (tier === 'ground_forced') groundForcedCount += cnt;
    else smallChestCount += cnt;
  }
  return {
    totalCount,
    largeChestCount,
    smallChestCount,
    groundForcedCount,
    avgEffect: totalCount > 0 ? effSum / totalCount : 0,
  };
});

async function loadInitial() {
  busy.value = true;
  errorMsg.value = '';
  try {
    const [mRes, cRes] = await Promise.all([
      apiDevListMaps(props.token),
      apiAdminCatalogItems(props.token, { limit: 1500 }),
    ]);
    maps.value = mRes.maps;
    catalog.value = cRes.items;
    if (catalog.value.length > 0 && !selectedNewTemplateId.value) {
      selectedNewTemplateId.value = catalog.value[0].template.templateId;
    }
    await loadMapDetail();
  } catch (err: any) {
    errorMsg.value = err?.message || '初始化掉落编辑器失败';
  } finally {
    busy.value = false;
  }
}

async function loadMapDetail() {
  busy.value = true;
  errorMsg.value = '';
  rebalanceResult.value = null;
  try {
    const res = await apiDevGetMap(props.token, selectedMapId.value, selectedBranchIdx.value);
    detail.value = res;
    spawns.value = hydrateResolvedSpawns(res.resolvedSpawns);
  } catch (err: any) {
    errorMsg.value = err?.message || '加载地图掉落表失败';
  } finally {
    busy.value = false;
  }
}

function onSelectMap() {
  selectedBranchIdx.value = 0;
  loadMapDetail();
}

function addSpawnRow() {
  const found = catalog.value.find((e) => e.template.templateId === selectedNewTemplateId.value);
  if (!found) return;
  const t = found.template;
  const cnt = Math.max(1, newCount.value || 1);
  const smartTier = computeInGameTier(t, cnt);
  const resolvedTier = (t.kind || '').startsWith('TO')
    ? 'trap'
    : newTier.value === 'auto'
      ? smartTier
      : newTier.value;
  spawns.value.unshift({
    areaStage: Math.max(0, newAreaStage.value || 0),
    count: cnt,
    spawnTier: resolvedTier,
    computedTier: smartTier,
    item: {
      templateId: t.templateId,
      name: t.name,
      kind: t.kind,
      effect: t.effect,
      stack: t.stack,
      flags: t.flags ? [...t.flags] : [],
      meta: t.meta,
    },
  });
}

function removeSpawnRow(idx: number) {
  spawns.value.splice(idx, 1);
}

async function saveSpawns() {
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const payloadSpawns = spawns.value.map((sp) => {
      let tid = sp.item.templateId || '';
      if (!tid) {
        const match = catalog.value.find(
          (e) => e.template.name === sp.item.name && e.template.kind === sp.item.kind,
        );
        if (match) tid = match.template.templateId;
      }
      if (!tid) {
        throw new Error(`物品「${sp.item.name}」缺少有效 templateId，请删除后从目录重新添加`);
      }
      const cnt = Math.max(0, Number(sp.count) || 0);
      const isTrap = (sp.item.kind || '').startsWith('TO');
      const saveTier = isTrap
        ? 'ground'
        : sp.spawnTier || computeInGameTier(sp.item, cnt);
      return {
        areaStage: Math.max(0, Number(sp.areaStage) || 0),
        count: cnt,
        spawnTier: saveTier,
        templateId: tid,
        flags: sp.item.flags,
        effect: Number(sp.item.effect),
        stack: Number(sp.item.stack),
      };
    });
    const res = await apiDevSaveMapSpawns(props.token, selectedMapId.value, {
      branchIdx: selectedBranchIdx.value,
      itemSpawns: payloadSpawns,
    });
    spawns.value = hydrateResolvedSpawns(res.resolvedSpawns);
    statusMsg.value = `地图 ${String(selectedMapId.value).padStart(2, '0')} 掉落表已保存并热重载（共 ${spawns.value.length} 条）。`;
    const mRes = await apiDevListMaps(props.token);
    maps.value = mRes.maps;
  } catch (err: any) {
    errorMsg.value = err?.message || '保存掉落配置失败';
  } finally {
    busy.value = false;
  }
}

async function runRebalance(dryRun: boolean) {
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const res = await apiDevRebalanceMapLoot(props.token, selectedMapId.value, {
      branchIdx: selectedBranchIdx.value,
      rareEffectMin: rebalanceCfg.value.rareEffectMin,
      smallChestEffectMin: rebalanceCfg.value.smallChestEffectMin,
      rareMaxCount: rebalanceCfg.value.rareMaxCount,
      countScale: rebalanceCfg.value.countScale,
      dryRun,
    });
    rebalanceResult.value = res;
    if (!dryRun && res.saved) {
      spawns.value = hydrateResolvedSpawns(res.previewSpawns);
      statusMsg.value = '价值重分配已应用，掉落配置已写入 JSON 并热重载。';
      const mRes = await apiDevListMaps(props.token);
      maps.value = mRes.maps;
    }
  } catch (err: any) {
    errorMsg.value = err?.message || '价值重分配执行失败';
  } finally {
    busy.value = false;
  }
}

onMounted(loadInitial);
</script>
