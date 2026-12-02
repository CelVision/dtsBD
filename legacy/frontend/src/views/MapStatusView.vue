<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import type { LiveMapPlace, LiveMapStatusPayload } from '@contracts';
import { apiRequest, assetUrl } from '@/api/http';

const loading = ref(true);
const error = ref<string | null>(null);
const mapStatus = ref<LiveMapStatusPayload | null>(null);

onMounted(async () => {
  try {
    mapStatus.value = await apiRequest<LiveMapStatusPayload>('/api/v2/lobby/map');
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
});

const cellLookup = computed(() => {
  const m = new Map<string, LiveMapPlace>();
  for (const p of mapStatus.value?.places ?? []) {
    if (p.xy) {
      m.set(p.xy.trim().toUpperCase(), p);
    }
  }
  return m;
});

function placeClass(status: LiveMapPlace['status']) {
  if (status === 'forbidden') return 'mapspanred';
  if (status === 'next_forbidden') return 'mapspanyellow';
  return 'mapspanlime';
}
</script>

<template>
  <div class="mx-auto max-w-[900px] space-y-3">
    <div class="subtitle">
      地图状态（{{ mapStatus?.hack ? '禁区已解除' : `当前第 ${mapStatus?.areanum ?? 0} 禁` }}）
    </div>

    <div class="text-[12px] space-y-1">
      <div>
        <span class="mapspanlime mr-3">绿色 = 安全区</span>
        <span class="mapspanyellow mr-3">黄色 = 下回即将成为禁区</span>
        <span class="mapspanred">红色 = 禁区</span>
      </div>
      <div v-if="mapStatus" class="grey">
        当前有效活跃地区：<span class="clan">{{ mapStatus.activeMapCount ?? mapStatus.places.length }}</span> 张
        <span v-if="mapStatus.rotationActive" class="evergreen ml-2">[已应用本局分支轮换快照]</span>
      </div>
    </div>

    <div v-if="loading" class="yellow py-6">正在获取实时禁区分布…</div>
    <div v-else-if="error" class="red py-6">加载失败：{{ error }}</div>

    <!-- Authentic map.php 10x10 table over map/neomap.jpg -->
    <div v-else-if="mapStatus" class="overflow-x-auto pb-2">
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
            <td class="map"><div class="nttx">坐标</div></td>
            <td v-for="col in mapStatus.cols" :key="col" class="map">
              <div class="nttx">{{ col }}</div>
            </td>
          </tr>
          <tr v-for="rowChar in mapStatus.rows" :key="rowChar" align="center">
            <td class="map"><div class="nttx">{{ rowChar }}</div></td>
            <td v-for="col in mapStatus.cols" :key="`${rowChar}-${col}`" class="map2">
              <span
                v-if="cellLookup.get(`${rowChar}-${col}`)"
                :class="placeClass(cellLookup.get(`${rowChar}-${col}`)!.status)"
                :tooltip="cellLookup.get(`${rowChar}-${col}`)?.branch ? `当前轮换分支 #${cellLookup.get(`${rowChar}-${col}`)?.branch}` : undefined"
              >
                {{ cellLookup.get(`${rowChar}-${col}`)?.name }}
              </span>
              <img v-else :src="assetUrl('/map/blank.gif')" width="48" height="48" alt="" />
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
