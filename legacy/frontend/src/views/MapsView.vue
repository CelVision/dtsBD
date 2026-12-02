<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import type { AggregatedMapsPayload, SystemMetaPayload } from '@contracts';
import { assetUrl } from '@/api/http';
import { useConfigStore } from '@/stores/configStore';
import { formatItemCategory, formatItemProps, parseGridCoord } from '@/utils/itemFormat';

const store = useConfigStore();
const loading = ref(true);
const error = ref<string | null>(null);
const mapsData = ref<AggregatedMapsPayload | null>(null);
const sysMeta = ref<SystemMetaPayload | null>(null);

const selectedMid = ref<number>(0);
const branchIdx = ref<number>(0);
const search = ref('');

async function loadData() {
  loading.value = true;
  error.value = null;
  try {
    const [m, s] = await Promise.all([store.loadMaps(store.cfg), store.loadSystem(store.cfg)]);
    mapsData.value = m;
    sysMeta.value = s;
    if (!m.maps[String(selectedMid.value)]) {
      const firstKey = Object.keys(m.maps)[0];
      if (firstKey) selectedMid.value = Number(firstKey);
    }
    branchIdx.value = 0;
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadData());
watch(() => store.cfg, () => void loadData());

const mapList = computed(() => {
  if (!mapsData.value) return [];
  return Object.values(mapsData.value.maps).sort((a, b) => a.mid - b.mid);
});

const selectedMap = computed(() => mapsData.value?.maps[String(selectedMid.value)] ?? null);
const branches = computed(() => selectedMap.value?.branches ?? []);
const activeBranches = computed(() => branches.value.filter((b) => Boolean(b.plsinfo && b.plsinfo.trim() !== '')));
const hasLockBranch = computed(() => Boolean(branches.value[0]?.flags?.includes('lockbranch')));
const currentBranch = computed(() => branches.value[branchIdx.value] ?? activeBranches.value[0] ?? branches.value[0] ?? null);

const gridCells = computed(() => {
  const byCell = new Map<string, { mid: number; name: string; xy: string }>();
  for (const m of mapList.value) {
    const b0 = m.branches[0];
    const parsed = parseGridCoord(b0?.xyinfo);
    if (parsed) {
      byCell.set(`${parsed.col}-${parsed.row}`, {
        mid: m.mid,
        name: b0?.plsinfo ?? `地图#${m.mid}`,
        xy: b0?.xyinfo ?? '',
      });
    }
  }
  return byCell;
});

const ROWS = ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J'];
const COLS = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10];

const searchMatches = computed(() => {
  const q = search.value.trim().toLowerCase();
  if (!q || !mapsData.value) return [];
  const results: Array<{ mid: number; branch: number; plsName: string; item: string; area: string; count: string }> = [];
  for (const m of mapList.value) {
    m.branches.forEach((b, bIdx) => {
      for (const tup of b.item ?? []) {
        const name = String(tup[2] ?? '');
        if (name.toLowerCase().includes(q)) {
          results.push({
            mid: m.mid,
            branch: bIdx,
            plsName: b.plsinfo ?? `地点${m.mid}`,
            item: name,
            area: String(tup[0]) === '99' ? '每禁' : `${tup[0]}禁`,
            count: String(tup[1]),
          });
        }
      }
    });
  }
  return results.slice(0, 80);
});

function selectMap(mid: number, bIdx = 0) {
  selectedMid.value = mid;
  branchIdx.value = bIdx;
}
</script>

<template>
  <div class="mx-auto max-w-[1060px] space-y-4">
    <div class="subtitle">
      地图与掉落一览（{{ store.cfg === 1 ? '常规模式 35+1 地点' : '快速模式规则' }}）
    </div>

    <div v-if="loading" class="yellow py-6">正在载入全图刷新配置…</div>
    <div v-else-if="error" class="red py-6">加载失败：{{ error }}</div>

    <template v-else>
      <!-- Search Bar + Compact Grid Selector -->
      <table class="dts-table w-full max-w-[980px]">
        <tbody>
          <tr>
            <td class="b1" colspan="2">按坐标选择地图 / 反查物品刷新点</td>
          </tr>
          <tr>
            <td class="b3" style="padding: 6px;">
              <span class="linen mr-2">物品反查：</span>
              <input v-model="search" type="text" size="28" placeholder="输入道具名查找刷新地图…" />
              <button v-if="search" type="button" class="dts-classic-btn ml-2" @click="search = ''">清空</button>
              <span class="grey ml-3">或直接下拉选图：</span>
              <select v-model.number="selectedMid" @change="branchIdx = 0">
                <option v-for="m in mapList" :key="m.mid" :value="m.mid">
                  [{{ m.mid }}] {{ m.branches[0]?.plsinfo || `地图${m.mid}` }} ({{ m.branches[0]?.xyinfo || '-' }})
                </option>
              </select>
            </td>
          </tr>
          <tr v-if="searchMatches.length > 0">
            <td class="b3 text-left" style="padding: 6px;">
              <div class="yellow mb-1">匹配到 {{ searchMatches.length }} 条刷新记录（点击跳转）：</div>
              <div class="flex flex-wrap gap-2">
                <button
                  v-for="(hit, idx) in searchMatches"
                  :key="idx"
                  type="button"
                  class="dts-classic-btn"
                  @click="selectMap(hit.mid, hit.branch); search = ''"
                >
                  {{ hit.item }} · <span class="lime">{{ hit.plsName }}</span> ({{ hit.area }}×{{ hit.count }})
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Compact 10x10 Grid Overview -->
      <div class="overflow-x-auto">
        <table class="dts-table" style="min-width: 700px;">
          <tbody>
            <tr>
              <td class="b1" style="width: 42px;">坐标</td>
              <td v-for="c in COLS" :key="c" class="b1" style="width: 66px;">{{ c }}</td>
            </tr>
            <tr v-for="(rowChar, rIdx) in ROWS" :key="rowChar">
              <td class="b1">{{ rowChar }}</td>
              <td
                v-for="(c, cIdx) in COLS"
                :key="`${rowChar}-${c}`"
                class="b3"
                style="padding: 2px; height: 34px; font-size: 11px;"
              >
                <button
                  v-if="gridCells.get(`${rIdx}-${cIdx}`)"
                  type="button"
                  class="w-full h-full px-1 py-0.5 cursor-pointer border-0"
                  :class="
                    gridCells.get(`${rIdx}-${cIdx}`)?.mid === selectedMid
                      ? 'bg-[#185138] yellow b'
                      : 'bg-transparent text-[#98fb98] hover:bg-[#1f3b2e]'
                  "
                  @click="selectMap(gridCells.get(`${rIdx}-${cIdx}`)!.mid)"
                >
                  {{ gridCells.get(`${rIdx}-${cIdx}`)?.name }}
                </button>
                <span v-else class="grey">-</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Authentic maphelp.htm Dual Column Map + Spawn Table -->
      <table v-if="currentBranch" class="dts-table w-full max-w-[980px] text-left">
        <tbody>
          <tr>
            <td colspan="2" class="b1 text-left">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <span class="yellow">[{{ selectedMid }}号地区]</span>
                  <span class="white ml-1">{{ currentBranch.plsinfo || '(尚未实装备用分支)' }}</span>
                  <span class="clan ml-2">({{ currentBranch.xyinfo || '特殊/随机' }})</span>
                  <span v-if="hasLockBranch" class="grey ml-2">[固定锁定]</span>
                  <span v-else-if="activeBranches.length > 1" class="evergreen ml-2">
                    [已上线轮换池×{{ activeBranches.length }}]
                  </span>
                  <span v-if="mapsData?.shops.includes(selectedMid)" class="gold ml-2">[商店]</span>
                  <span v-if="mapsData?.hospitals.includes(selectedMid)" class="lime ml-2">[医院]</span>
                  <span v-if="mapsData?.depots.includes(selectedMid)" class="evergreen ml-2">[安全箱]</span>
                </div>
                <div v-if="branches.length > 1" class="flex flex-wrap gap-1">
                  <button
                    v-for="(b, idx) in branches"
                    :key="idx"
                    type="button"
                    class="dts-classic-btn"
                    :class="[branchIdx === idx ? 'yellow b' : '', !b.plsinfo ? 'grey' : '']"
                    @click="branchIdx = idx"
                  >
                    分支{{ idx }}: {{ b.plsinfo || '待扩展(回退分支0)' }}
                  </button>
                </div>
              </div>
            </td>
          </tr>
          <tr>
            <!-- Left Visual Card + Description -->
            <td class="b3" style="width: 300px; vertical-align: top; padding: 8px;">
              <img
                :src="assetUrl('/' + (currentBranch.bg ? (currentBranch.bg.startsWith('map/') ? currentBranch.bg : 'map/' + currentBranch.bg) : 'map/neomap.jpg'))"
                :alt="currentBranch.plsinfo"
                class="w-full border border-[#333] mb-2"
                style="max-height: 190px; object-fit: cover;"
              />
              <div class="space-y-1 text-[12px]">
                <div><span class="grey">坐标：</span>{{ currentBranch.xyinfo || '无' }}</div>
                <div>
                  <span class="grey">环境：</span>
                  {{ currentBranch.isindoor === '1' ? '室内区域（受部分天气影响较低）' : '室外区域' }}
                </div>
                <div v-if="currentBranch.tag">
                  <span class="grey">快速模式标签：</span><span class="lime">{{ currentBranch.tag }}</span>
                </div>
                <div class="pt-1 text-[#ccc] leading-relaxed">
                  {{ currentBranch.areainfo || '暂无地理说明。' }}
                </div>
              </div>
            </td>

            <!-- Right Spawn Item List (maphelp.htm) -->
            <td class="b3" style="vertical-align: top; padding: 0;">
              <table class="dts-table w-full text-center">
                <thead>
                  <tr>
                    <td class="b2">刷新时机</td>
                    <td class="b2">道具名称</td>
                    <td class="b2">类别</td>
                    <td class="b2">效</td>
                    <td class="b2">耐</td>
                    <td class="b2">属性</td>
                    <td class="b2">数量</td>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="!currentBranch.item || currentBranch.item.length === 0">
                    <td colspan="7" class="b3 grey py-4">此分支地图无固定刷新道具。</td>
                  </tr>
                  <tr v-for="(tup, idx) in currentBranch.item ?? []" :key="idx">
                    <td class="b3">
                      <span :class="String(tup[0]) === '0' ? 'lime' : 'yellow'">
                        {{ String(tup[0]) === '99' ? '每禁' : `${tup[0]}禁` }}
                      </span>
                    </td>
                    <td class="b3 white">{{ tup[2] }}</td>
                    <td class="b3 grey">{{ formatItemCategory(String(tup[3]), sysMeta) }}</td>
                    <td class="b3 clan">{{ tup[4] }}</td>
                    <td class="b3 clan">{{ tup[5] }}</td>
                    <td class="b3 linen">
                      <span v-if="formatItemProps(String(tup[6]), sysMeta).length === 0" class="grey">-</span>
                      <span
                        v-else
                        :tooltip="formatItemProps(String(tup[6]), sysMeta).map((p) => p.label).join('、')"
                      >
                        {{ formatItemProps(String(tup[6]), sysMeta).map((p) => p.label).join('/') }}
                      </span>
                    </td>
                    <td class="b3 yellow">{{ tup[1] }}</td>
                  </tr>
                </tbody>
              </table>
            </td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>
