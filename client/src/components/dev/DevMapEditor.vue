<template>
  <div class="space-y-4">
    <!-- Top Control Bar -->
    <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-4 flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-3">
        <label class="text-xs text-slate-300 flex items-center gap-2">
          <span class="font-semibold text-amber-300">选择地图</span>
          <select
            v-model.number="selectedMapId"
            class="rounded-lg bg-slate-950 border border-slate-700 px-3 py-1.5 text-sm text-slate-100"
            @change="onSelectMap"
          >
            <option v-for="m in selectableMaps" :key="m.id" :value="m.id">
              {{ String(m.id).padStart(2, '0') }} · {{ m.name }} [{{ m.biome }}]{{ m.hasCustomSpatial ? ' ★自定义' : '' }}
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

        <span
          v-if="detail"
          class="px-2.5 py-1 rounded-full text-[11px] font-semibold uppercase tracking-wider border"
          :class="detail.hasCustomSpatial
            ? 'bg-amber-500/15 text-amber-300 border-amber-500/40'
            : 'bg-cyan-500/15 text-cyan-300 border-cyan-500/40'"
        >
          {{ detail.biome }} · {{ detail.hasCustomSpatial ? '已保存自定义布局' : '内置生态预设' }}
        </span>

        <label class="text-xs text-slate-300 flex items-center gap-1.5 cursor-pointer select-none">
          <input v-model="snapGrid" type="checkbox" class="accent-amber-400" />
          <span>1m 网格吸附</span>
        </label>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          class="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-medium border border-slate-600/60"
          :disabled="busy || !detail"
          @click="applyPreset(false)"
        >
          恢复生态默认布景
        </button>
        <button
          class="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-300 text-xs font-medium border border-slate-700"
          :disabled="busy || !detail"
          @click="applyPreset(true)"
        >
          清空自定义回退预设
        </button>
        <button
          class="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold shadow"
          :disabled="busy || !detail"
          @click="saveSpatial"
        >
          保存并热重载
        </button>
        <button
          class="px-3 py-1.5 rounded-lg bg-amber-600 hover:bg-amber-500 text-slate-950 text-xs font-bold shadow"
          :disabled="busy"
          @click="resetMainRoom"
        >
          重置默认房生效
        </button>
      </div>
    </div>

    <!-- Status / Error -->
    <div v-if="statusMsg" class="rounded-lg bg-emerald-950/70 border border-emerald-500/50 px-4 py-2 text-xs text-emerald-200">
      {{ statusMsg }}
    </div>
    <div v-if="errorMsg" class="rounded-lg bg-rose-950/70 border border-rose-500/50 px-4 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <!-- Main 3-Column Editor -->
    <div v-if="detail" class="grid grid-cols-1 xl:grid-cols-[220px_560px_1fr] gap-4 items-start">
      <!-- Left Tool Palette -->
      <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-3 space-y-3">
        <div class="text-xs font-bold text-slate-300 uppercase tracking-wider">绘制工具</div>
        <div class="grid grid-cols-1 gap-1.5">
          <button
            v-for="t in toolList"
            :key="t.id"
            class="text-left px-3 py-2 rounded-lg text-xs font-medium border transition"
            :class="activeTool === t.id
              ? 'bg-amber-500/20 border-amber-400 text-amber-200'
              : 'bg-slate-950/70 border-slate-800 text-slate-300 hover:border-slate-600'"
            @click="activeTool = t.id"
          >
            {{ t.label }}
          </button>
        </div>

        <div class="pt-2 border-t border-slate-800 space-y-2">
          <div class="text-[11px] font-semibold text-slate-400">快捷建筑模板</div>
          <button
            class="w-full px-3 py-2 rounded-lg bg-indigo-600/80 hover:bg-indigo-500 text-white text-xs font-semibold"
            @click="addBuildingRoom"
          >
            + 添加带门建筑房间
          </button>
          <p class="text-[11px] text-slate-400 leading-relaxed">
            提示：点选元素可拖动位移；中心虚线框 [35..55, 35..55] 为玩家出生与传送安全区，建议保持无障碍物遮挡。
          </p>
        </div>

        <div class="pt-2 border-t border-slate-800 text-[11px] text-slate-400 space-y-1">
          <div>布景 (Scenery)：<span class="text-slate-200 font-semibold">{{ spatial.scenery?.length ?? 0 }}</span></div>
          <div>障碍 (Obstacles)：<span class="text-slate-200 font-semibold">{{ spatial.obstacles?.length ?? 0 }}</span></div>
          <div>草丛 (Bushes)：<span class="text-slate-200 font-semibold">{{ spatial.bushes?.length ?? 0 }}</span></div>
          <div>宝箱锚点 (Chests)：<span class="text-slate-200 font-semibold">{{ spatial.chestPoints?.length ?? 0 }}</span></div>
        </div>
      </div>

      <!-- Center 540x540 Interactive Map Canvas (90m * 6px/m) -->
      <div class="rounded-xl border border-slate-700/60 bg-slate-950 p-2.5 flex flex-col items-center">
        <div class="w-full flex items-center justify-between text-[11px] text-slate-400 mb-2 px-1">
          <span>90m × 90m 俯视空间画布 (1m = 6px)</span>
          <span v-if="hoverCoord">光标: ({{ hoverCoord.x.toFixed(1) }}m, {{ hoverCoord.y.toFixed(1) }}m)</span>
        </div>
        <canvas
          ref="canvasRef"
          width="540"
          height="540"
          class="rounded-lg border border-slate-800 cursor-crosshair bg-slate-950 block"
          @mousedown="onCanvasMouseDown"
          @mousemove="onCanvasMouseMove"
          @mouseup="onCanvasMouseUp"
          @mouseleave="onCanvasMouseUp"
        />
      </div>

      <!-- Right Property Inspector -->
      <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-4 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-bold text-slate-100">属性检查器</h3>
          <div v-if="selectedItem" class="flex items-center gap-2">
            <button
              class="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700 text-xs text-slate-200"
              @click="duplicateSelected"
            >
              复制
            </button>
            <button
              class="px-2.5 py-1 rounded bg-rose-700/80 hover:bg-rose-600 text-xs text-white"
              @click="deleteSelected"
            >
              删除
            </button>
          </div>
        </div>

        <div v-if="!selectedRef" class="text-xs text-slate-400 py-8 text-center border border-dashed border-slate-800 rounded-lg">
          在画布上点击已有元素进行编辑，或选择左侧工具在画布上点击添加。
        </div>

        <!-- Scenery / Obstacle / Bush Inspector -->
        <div v-else-if="selectedBox" class="space-y-3 text-xs">
          <div class="px-2.5 py-1 rounded bg-slate-950 border border-slate-800 text-amber-300 font-semibold">
            类别：{{ selectedCategoryLabel }}
          </div>
          <label class="block space-y-1">
            <span class="text-slate-400">ID</span>
            <input v-model="selectedBox.id" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>
          <div class="grid grid-cols-2 gap-2">
            <label class="block space-y-1">
              <span class="text-slate-400">Kind</span>
              <select
                v-if="selectedRef.bucket === 'scenery'"
                v-model="selectedBox.kind"
                class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100"
              >
                <option value="floor">floor (地板)</option>
                <option value="road">road (道路)</option>
                <option value="plaza">plaza (广场)</option>
                <option value="pond">pond (水池)</option>
                <option value="torii">torii (鸟居)</option>
                <option value="helipad">helipad (停机坪)</option>
                <option value="runic_circle">runic_circle (符阵)</option>
              </select>
              <select
                v-else-if="selectedRef.bucket === 'obstacles'"
                v-model="selectedBox.kind"
                class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100"
              >
                <option value="wall">wall (墙体)</option>
                <option value="cover">cover (掩体)</option>
                <option value="pillar">pillar (立柱)</option>
                <option value="tree">tree (树木)</option>
                <option value="fountain">fountain (喷泉/祭坛)</option>
              </select>
              <input
                v-else
                v-model="selectedBox.kind"
                disabled
                class="w-full rounded bg-slate-950 border border-slate-800 px-2 py-1.5 text-slate-500"
              />
            </label>
            <label class="block space-y-1">
              <span class="text-slate-400">Style 主题材质</span>
              <select v-model="selectedBox.style" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100">
                <option value="">(跟随生态默认)</option>
                <option value="school">school</option>
                <option value="forest">forest</option>
                <option value="shrine">shrine</option>
                <option value="scifi">scifi</option>
                <option value="snow">snow</option>
                <option value="wasteland">wasteland</option>
                <option value="urban">urban</option>
                <option value="glass">glass</option>
                <option value="concrete">concrete</option>
              </select>
            </label>
          </div>

          <label v-if="selectedRef.bucket === 'scenery'" class="block space-y-1">
            <span class="text-slate-400">标注文字 (Label)</span>
            <input v-model="(selectedBox as SceneryView).label" class="w-full rounded bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" />
          </label>

          <div class="grid grid-cols-2 gap-2">
            <label class="block space-y-1">
              <span class="text-slate-400">X (m)</span>
              <input v-model.number="selectedBox.x" type="number" step="0.5" min="0" max="89" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100" />
            </label>
            <label class="block space-y-1">
              <span class="text-slate-400">Y (m)</span>
              <input v-model.number="selectedBox.y" type="number" step="0.5" min="0" max="89" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100" />
            </label>
            <label class="block space-y-1">
              <span class="text-slate-400">宽 W (m)</span>
              <input v-model.number="selectedBox.w" type="number" step="0.5" min="0.5" max="90" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100" />
            </label>
            <label class="block space-y-1">
              <span class="text-slate-400">高 H (m)</span>
              <input v-model.number="selectedBox.h" type="number" step="0.5" min="0.5" max="90" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100" />
            </label>
          </div>
        </div>

        <!-- ChestPoint Inspector -->
        <div v-else-if="selectedChest" class="space-y-3 text-xs">
          <div class="px-2.5 py-1 rounded bg-slate-950 border border-slate-800 text-amber-300 font-semibold">
            类别：大宝箱刷新锚点 (ChestPoint)
          </div>
          <div class="grid grid-cols-2 gap-2">
            <label class="block space-y-1">
              <span class="text-slate-400">X (m)</span>
              <input v-model.number="selectedChest.x" type="number" step="0.5" min="1" max="89" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100" />
            </label>
            <label class="block space-y-1">
              <span class="text-slate-400">Y (m)</span>
              <input v-model.number="selectedChest.y" type="number" step="0.5" min="1" max="89" class="w-full rounded bg-slate-950 border border-slate-700 px-2 py-1.5 text-slate-100" />
            </label>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import {
  apiAdminResetRoom,
  apiDevApplyMapPreset,
  apiDevGetMap,
  apiDevListMaps,
  apiDevSaveMapSpatial,
  apiLobbyOverview,
} from '../../game/api';
import type {
  DevMapDetail,
  DevMapSpatial,
  DevMapSummary,
  ObstacleView,
  SceneryView,
} from '../../game/types';

const props = defineProps<{ token: string }>();

const SCALE = 6; // 90m * 6 = 540px

type ToolId =
  | 'select'
  | 'scenery_floor'
  | 'scenery_road'
  | 'scenery_pond'
  | 'obs_wall'
  | 'obs_cover'
  | 'obs_pillar'
  | 'obs_tree'
  | 'obs_fountain'
  | 'bush'
  | 'chest';

const toolList: Array<{ id: ToolId; label: string }> = [
  { id: 'select', label: '选择 / 拖动元素' },
  { id: 'obs_wall', label: '+ 墙体 (Wall)' },
  { id: 'obs_cover', label: '+ 掩体 (Cover)' },
  { id: 'obs_pillar', label: '+ 立柱 (Pillar)' },
  { id: 'obs_tree', label: '+ 树木 (Tree)' },
  { id: 'obs_fountain', label: '+ 喷泉 / 祭坛' },
  { id: 'bush', label: '+ 隐蔽草丛 (Bush)' },
  { id: 'scenery_floor', label: '+ 建筑地板 (Floor)' },
  { id: 'scenery_road', label: '+ 道路 (Road)' },
  { id: 'scenery_pond', label: '+ 水池 / 广场 (Pond)' },
  { id: 'chest', label: '+ 大宝箱锚点 (Chest)' },
];

const maps = ref<DevMapSummary[]>([]);
const selectedMapId = ref(0);
const selectedBranchIdx = ref(0);
const detail = ref<DevMapDetail | null>(null);
const spatial = ref<DevMapSpatial>({
  width: 90,
  height: 90,
  obstacles: [],
  bushes: [],
  scenery: [],
  chestPoints: [],
});

const snapGrid = ref(true);
const activeTool = ref<ToolId>('select');
const busy = ref(false);
const statusMsg = ref('');
const errorMsg = ref('');
const canvasRef = ref<HTMLCanvasElement | null>(null);
const hoverCoord = ref<{ x: number; y: number } | null>(null);

interface SelectedRef {
  bucket: 'scenery' | 'obstacles' | 'bushes' | 'chestPoints';
  index: number;
}
const selectedRef = ref<SelectedRef | null>(null);
const dragging = ref(false);
const dragOffset = ref({ dx: 0, dy: 0 });

const selectableMaps = computed(() => maps.value.filter((m) => m.id !== 99));

const selectedBox = computed<ObstacleView | SceneryView | null>(() => {
  if (!selectedRef.value || selectedRef.value.bucket === 'chestPoints') return null;
  const list = spatial.value[selectedRef.value.bucket] as Array<ObstacleView | SceneryView> | undefined;
  return list?.[selectedRef.value.index] ?? null;
});

const selectedChest = computed<{ x: number; y: number } | null>(() => {
  if (!selectedRef.value || selectedRef.value.bucket !== 'chestPoints') return null;
  return spatial.value.chestPoints?.[selectedRef.value.index] ?? null;
});

const selectedItem = computed(() => selectedBox.value || selectedChest.value);

const selectedCategoryLabel = computed(() => {
  if (!selectedRef.value) return '';
  if (selectedRef.value.bucket === 'scenery') return '非碰撞地面布景 (Scenery)';
  if (selectedRef.value.bucket === 'obstacles') return '碰撞障碍物 (Obstacle)';
  if (selectedRef.value.bucket === 'bushes') return '视野隐蔽草丛 (Bush)';
  return '宝箱锚点';
});

function cloneSpatial(src: DevMapSpatial): DevMapSpatial {
  return {
    width: src.width || 90,
    height: src.height || 90,
    landmarks: src.landmarks ? src.landmarks.map((l) => ({ ...l })) : [],
    chestPoints: src.chestPoints ? src.chestPoints.map((c) => ({ ...c })) : [],
    obstacles: src.obstacles ? src.obstacles.map((o) => ({ ...o })) : [],
    bushes: src.bushes ? src.bushes.map((b) => ({ ...b })) : [],
    scenery: src.scenery ? src.scenery.map((s) => ({ ...s })) : [],
  };
}

async function loadMapList() {
  try {
    const res = await apiDevListMaps(props.token);
    maps.value = res.maps;
    if (selectableMaps.value.length > 0 && !selectableMaps.value.some((m) => m.id === selectedMapId.value)) {
      selectedMapId.value = selectableMaps.value[0].id;
    }
  } catch (err: any) {
    errorMsg.value = err?.message || '加载地图列表失败';
  }
}

async function loadMapDetail() {
  busy.value = true;
  errorMsg.value = '';
  try {
    const res = await apiDevGetMap(props.token, selectedMapId.value, selectedBranchIdx.value);
    detail.value = res;
    spatial.value = cloneSpatial(res.effectiveSpatial);
    selectedRef.value = null;
    await nextTick();
    drawCanvas();
  } catch (err: any) {
    errorMsg.value = err?.message || '加载地图详情失败';
  } finally {
    busy.value = false;
  }
}

function onSelectMap() {
  selectedBranchIdx.value = 0;
  loadMapDetail();
}

async function saveSpatial() {
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const res = await apiDevSaveMapSpatial(props.token, selectedMapId.value, selectedBranchIdx.value, spatial.value);
    spatial.value = cloneSpatial(res.effectiveSpatial);
    if (detail.value) {
      detail.value.hasCustomSpatial = res.hasCustomSpatial;
    }
    statusMsg.value = `地图 ${String(selectedMapId.value).padStart(2, '0')} 空间布局已写入 JSON 并热重载生效。`;
    await loadMapList();
    drawCanvas();
  } catch (err: any) {
    errorMsg.value = err?.message || '保存布局失败';
  } finally {
    busy.value = false;
  }
}

async function applyPreset(clear: boolean) {
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const res = await apiDevApplyMapPreset(props.token, selectedMapId.value, selectedBranchIdx.value, clear);
    spatial.value = cloneSpatial(res.effectiveSpatial);
    if (detail.value) {
      detail.value.hasCustomSpatial = res.hasCustomSpatial;
    }
    selectedRef.value = null;
    statusMsg.value = clear ? '已清空自定义覆盖并回退默认预设。' : '已显式写入当前生态默认建筑与布景预设。';
    await loadMapList();
    drawCanvas();
  } catch (err: any) {
    errorMsg.value = err?.message || '应用预设失败';
  } finally {
    busy.value = false;
  }
}

async function resetMainRoom() {
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const overview = await apiLobbyOverview();
    const targetRoom = overview.rooms.find((r) => r.mode === 'standard') || overview.rooms[0];
    if (!targetRoom) {
      throw new Error('未找到可重置的房间');
    }
    await apiAdminResetRoom(props.token, targetRoom.id);
    statusMsg.value = `已重置房间「${targetRoom.name}」，新地图与掉落配置已上线。`;
  } catch (err: any) {
    errorMsg.value = err?.message || '重置房间失败';
  } finally {
    busy.value = false;
  }
}

function snap(v: number): number {
  return snapGrid.value ? Math.round(v) : Math.round(v * 2) / 2;
}

function addBuildingRoom() {
  const rx = 18;
  const ry = 18;
  const rw = 14;
  const rh = 12;
  const thick = 1.2;
  const doorGap = 3.6;
  const doorStart = rx + (rw - doorGap) / 2;
  const style = detail.value?.biome || 'urban';
  const uid = Date.now().toString(36).slice(-4);

  spatial.value.scenery = spatial.value.scenery || [];
  spatial.value.obstacles = spatial.value.obstacles || [];

  spatial.value.scenery.push({
    id: `room_floor_${uid}`,
    kind: 'floor',
    style,
    label: '建筑室',
    x: rx,
    y: ry,
    w: rw,
    h: rh,
  });
  spatial.value.obstacles.push(
    { id: `room_n_${uid}`, kind: 'wall', style, x: rx, y: ry, w: rw, h: thick },
    { id: `room_w_${uid}`, kind: 'wall', style, x: rx, y: ry, w: thick, h: rh },
    { id: `room_e_${uid}`, kind: 'wall', style, x: rx + rw - thick, y: ry, w: thick, h: rh },
    { id: `room_sl_${uid}`, kind: 'wall', style, x: rx, y: ry + rh - thick, w: doorStart - rx, h: thick },
    {
      id: `room_sr_${uid}`,
      kind: 'wall',
      style,
      x: doorStart + doorGap,
      y: ry + rh - thick,
      w: rx + rw - (doorStart + doorGap),
      h: thick,
    },
  );
  selectedRef.value = { bucket: 'scenery', index: spatial.value.scenery.length - 1 };
  drawCanvas();
}

function duplicateSelected() {
  if (!selectedRef.value) return;
  const uid = Date.now().toString(36).slice(-4);
  if (selectedRef.value.bucket === 'chestPoints' && selectedChest.value) {
    spatial.value.chestPoints = spatial.value.chestPoints || [];
    spatial.value.chestPoints.push({
      x: Math.min(88, selectedChest.value.x + 2),
      y: Math.min(88, selectedChest.value.y + 2),
    });
    selectedRef.value = { bucket: 'chestPoints', index: spatial.value.chestPoints.length - 1 };
  } else if (selectedBox.value) {
    const bucket = selectedRef.value.bucket;
    const list = (spatial.value[bucket] || []) as Array<ObstacleView | SceneryView>;
    const copy = {
      ...selectedBox.value,
      id: `${selectedBox.value.id}_${uid}`,
      x: Math.min(85, selectedBox.value.x + 2),
      y: Math.min(85, selectedBox.value.y + 2),
    };
    list.push(copy);
    selectedRef.value = { bucket, index: list.length - 1 };
  }
  drawCanvas();
}

function deleteSelected() {
  if (!selectedRef.value) return;
  const list = spatial.value[selectedRef.value.bucket] as Array<unknown> | undefined;
  if (list) {
    list.splice(selectedRef.value.index, 1);
  }
  selectedRef.value = null;
  drawCanvas();
}

function canvasPointToMeters(ev: MouseEvent): { x: number; y: number } {
  const el = canvasRef.value;
  if (!el) return { x: 0, y: 0 };
  const rect = el.getBoundingClientRect();
  return {
    x: Math.max(0, Math.min(90, (ev.clientX - rect.left) / SCALE)),
    y: Math.max(0, Math.min(90, (ev.clientY - rect.top) / SCALE)),
  };
}

function hitTest(mx: number, my: number): SelectedRef | null {
  const chests = spatial.value.chestPoints || [];
  for (let i = chests.length - 1; i >= 0; i--) {
    if (Math.hypot(chests[i].x - mx, chests[i].y - my) <= 1.6) {
      return { bucket: 'chestPoints', index: i };
    }
  }
  const obs = spatial.value.obstacles || [];
  for (let i = obs.length - 1; i >= 0; i--) {
    const o = obs[i];
    if (mx >= o.x && mx <= o.x + o.w && my >= o.y && my <= o.y + o.h) {
      return { bucket: 'obstacles', index: i };
    }
  }
  const bushes = spatial.value.bushes || [];
  for (let i = bushes.length - 1; i >= 0; i--) {
    const b = bushes[i];
    if (mx >= b.x && mx <= b.x + b.w && my >= b.y && my <= b.y + b.h) {
      return { bucket: 'bushes', index: i };
    }
  }
  const scenery = spatial.value.scenery || [];
  for (let i = scenery.length - 1; i >= 0; i--) {
    const s = scenery[i];
    if (mx >= s.x && mx <= s.x + s.w && my >= s.y && my <= s.y + s.h) {
      return { bucket: 'scenery', index: i };
    }
  }
  return null;
}

function createAtPoint(mx: number, my: number) {
  const sx = snap(mx);
  const sy = snap(my);
  const uid = Date.now().toString(36).slice(-4);
  const style = detail.value?.biome || '';

  if (activeTool.value === 'chest') {
    spatial.value.chestPoints = spatial.value.chestPoints || [];
    spatial.value.chestPoints.push({ x: Math.max(2, Math.min(88, sx)), y: Math.max(2, Math.min(88, sy)) });
    selectedRef.value = { bucket: 'chestPoints', index: spatial.value.chestPoints.length - 1 };
    activeTool.value = 'select';
    drawCanvas();
    return;
  }

  if (activeTool.value === 'bush') {
    spatial.value.bushes = spatial.value.bushes || [];
    spatial.value.bushes.push({ id: `bush_${uid}`, kind: 'bush', style, x: sx, y: sy, w: 6, h: 4.5 });
    selectedRef.value = { bucket: 'bushes', index: spatial.value.bushes.length - 1 };
    activeTool.value = 'select';
    drawCanvas();
    return;
  }

  if (activeTool.value.startsWith('scenery_')) {
    const kind = activeTool.value.replace('scenery_', '');
    spatial.value.scenery = spatial.value.scenery || [];
    spatial.value.scenery.push({
      id: `sc_${kind}_${uid}`,
      kind,
      style,
      label: kind === 'floor' ? '房间' : kind === 'pond' ? '水池' : '',
      x: sx,
      y: sy,
      w: kind === 'road' ? 16 : 10,
      h: kind === 'road' ? 4 : 8,
    });
    selectedRef.value = { bucket: 'scenery', index: spatial.value.scenery.length - 1 };
    activeTool.value = 'select';
    drawCanvas();
    return;
  }

  if (activeTool.value.startsWith('obs_')) {
    const kind = activeTool.value.replace('obs_', '');
    spatial.value.obstacles = spatial.value.obstacles || [];
    const defaultSize: Record<string, [number, number]> = {
      wall: [10, 1.4],
      cover: [4, 2],
      pillar: [2.2, 2.2],
      tree: [2.6, 2.6],
      fountain: [4.5, 4.5],
    };
    const [w, h] = defaultSize[kind] || [4, 2.5];
    spatial.value.obstacles.push({
      id: `obs_${kind}_${uid}`,
      kind,
      style,
      x: sx,
      y: sy,
      w,
      h,
    });
    selectedRef.value = { bucket: 'obstacles', index: spatial.value.obstacles.length - 1 };
    activeTool.value = 'select';
    drawCanvas();
  }
}

function onCanvasMouseDown(ev: MouseEvent) {
  const pt = canvasPointToMeters(ev);
  if (activeTool.value !== 'select') {
    createAtPoint(pt.x, pt.y);
    return;
  }
  const hit = hitTest(pt.x, pt.y);
  selectedRef.value = hit;
  if (hit) {
    dragging.value = true;
    if (hit.bucket === 'chestPoints' && selectedChest.value) {
      dragOffset.value = { dx: pt.x - selectedChest.value.x, dy: pt.y - selectedChest.value.y };
    } else if (selectedBox.value) {
      dragOffset.value = { dx: pt.x - selectedBox.value.x, dy: pt.y - selectedBox.value.y };
    }
  }
  drawCanvas();
}

function onCanvasMouseMove(ev: MouseEvent) {
  const pt = canvasPointToMeters(ev);
  hoverCoord.value = pt;
  if (!dragging.value || !selectedRef.value) return;

  if (selectedRef.value.bucket === 'chestPoints' && selectedChest.value) {
    selectedChest.value.x = Math.max(1, Math.min(89, snap(pt.x - dragOffset.value.dx)));
    selectedChest.value.y = Math.max(1, Math.min(89, snap(pt.y - dragOffset.value.dy)));
  } else if (selectedBox.value) {
    selectedBox.value.x = Math.max(0, Math.min(90 - selectedBox.value.w, snap(pt.x - dragOffset.value.dx)));
    selectedBox.value.y = Math.max(0, Math.min(90 - selectedBox.value.h, snap(pt.y - dragOffset.value.dy)));
  }
  drawCanvas();
}

function onCanvasMouseUp() {
  dragging.value = false;
}

function drawCanvas() {
  const canvas = canvasRef.value;
  if (!canvas) return;
  const ctx = canvas.getContext('2d');
  if (!ctx) return;

  ctx.clearRect(0, 0, 540, 540);
  ctx.fillStyle = '#090e1a';
  ctx.fillRect(0, 0, 540, 540);

  // 10m grid
  ctx.strokeStyle = 'rgba(148, 163, 184, 0.14)';
  ctx.lineWidth = 1;
  for (let m = 10; m < 90; m += 10) {
    const p = m * SCALE;
    ctx.beginPath();
    ctx.moveTo(p, 0);
    ctx.lineTo(p, 540);
    ctx.stroke();
    ctx.beginPath();
    ctx.moveTo(0, p);
    ctx.lineTo(540, p);
    ctx.stroke();
  }

  // Center safe-zone [35..55, 35..55]
  ctx.save();
  ctx.setLineDash([5, 4]);
  ctx.strokeStyle = 'rgba(56, 189, 248, 0.45)';
  ctx.strokeRect(35 * SCALE, 35 * SCALE, 20 * SCALE, 20 * SCALE);
  ctx.fillStyle = 'rgba(56, 189, 248, 0.06)';
  ctx.fillRect(35 * SCALE, 35 * SCALE, 20 * SCALE, 20 * SCALE);
  ctx.restore();

  // Scenery
  (spatial.value.scenery || []).forEach((s, idx) => {
    const isSel = selectedRef.value?.bucket === 'scenery' && selectedRef.value.index === idx;
    const fillMap: Record<string, string> = {
      floor: 'rgba(148, 163, 184, 0.22)',
      road: 'rgba(71, 85, 105, 0.45)',
      plaza: 'rgba(203, 213, 225, 0.18)',
      pond: 'rgba(14, 165, 233, 0.28)',
      torii: 'rgba(239, 68, 68, 0.28)',
      helipad: 'rgba(234, 179, 8, 0.22)',
      runic_circle: 'rgba(168, 85, 247, 0.24)',
    };
    ctx.fillStyle = fillMap[s.kind] || 'rgba(100, 116, 139, 0.2)';
    ctx.fillRect(s.x * SCALE, s.y * SCALE, s.w * SCALE, s.h * SCALE);
    if (isSel) {
      ctx.strokeStyle = '#fbbf24';
      ctx.lineWidth = 2;
      ctx.strokeRect(s.x * SCALE, s.y * SCALE, s.w * SCALE, s.h * SCALE);
    }
    if (s.label) {
      ctx.fillStyle = 'rgba(226, 232, 240, 0.65)';
      ctx.font = '10px sans-serif';
      ctx.fillText(s.label, s.x * SCALE + 3, s.y * SCALE + 12);
    }
  });

  // Bushes
  (spatial.value.bushes || []).forEach((b, idx) => {
    const isSel = selectedRef.value?.bucket === 'bushes' && selectedRef.value.index === idx;
    ctx.fillStyle = 'rgba(34, 197, 94, 0.28)';
    ctx.fillRect(b.x * SCALE, b.y * SCALE, b.w * SCALE, b.h * SCALE);
    ctx.strokeStyle = isSel ? '#fbbf24' : 'rgba(74, 222, 128, 0.7)';
    ctx.lineWidth = isSel ? 2 : 1;
    ctx.strokeRect(b.x * SCALE, b.y * SCALE, b.w * SCALE, b.h * SCALE);
  });

  // Obstacles
  (spatial.value.obstacles || []).forEach((o, idx) => {
    const isSel = selectedRef.value?.bucket === 'obstacles' && selectedRef.value.index === idx;
    const colorMap: Record<string, string> = {
      wall: '#94a3b8',
      cover: '#d97706',
      pillar: '#64748b',
      tree: '#15803d',
      fountain: '#0284c7',
    };
    ctx.fillStyle = colorMap[o.kind || 'cover'] || '#b45309';
    ctx.fillRect(o.x * SCALE, o.y * SCALE, o.w * SCALE, o.h * SCALE);
    ctx.strokeStyle = isSel ? '#fef08a' : 'rgba(15, 23, 42, 0.9)';
    ctx.lineWidth = isSel ? 2.5 : 1;
    ctx.strokeRect(o.x * SCALE, o.y * SCALE, o.w * SCALE, o.h * SCALE);
  });

  // ChestPoints
  (spatial.value.chestPoints || []).forEach((c, idx) => {
    const isSel = selectedRef.value?.bucket === 'chestPoints' && selectedRef.value.index === idx;
    ctx.beginPath();
    ctx.arc(c.x * SCALE, c.y * SCALE, isSel ? 7 : 5, 0, Math.PI * 2);
    ctx.fillStyle = '#facc15';
    ctx.fill();
    ctx.strokeStyle = isSel ? '#ffffff' : '#78350f';
    ctx.lineWidth = 2;
    ctx.stroke();
  });
}

watch(spatial, () => drawCanvas(), { deep: true });

onMounted(async () => {
  await loadMapList();
  await loadMapDetail();
});
</script>
