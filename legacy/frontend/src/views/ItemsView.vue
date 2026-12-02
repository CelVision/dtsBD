<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import type { AggregatedMapsPayload, ShopCatalogPayload, SystemMetaPayload } from '@contracts';
import { useConfigStore } from '@/stores/configStore';
import { formatItemCategory, formatItemProps } from '@/utils/itemFormat';

const store = useConfigStore();
const loading = ref(true);
const error = ref<string | null>(null);
const tab = ref<'shop' | 'spawns'>('shop');
const query = ref('');
const shopKind = ref<string>('ALL');

const sys = ref<SystemMetaPayload | null>(null);
const shopData = ref<ShopCatalogPayload | null>(null);
const mapsData = ref<AggregatedMapsPayload | null>(null);

const SHOP_KIND_NAMES: Record<number, string> = {
  1: '回复 / 补给',
  2: '锐器 / 刃物',
  3: '钝器 / 殴打',
  4: '远程兵器',
  5: '投掷兵器',
  6: '重型爆裂',
  7: '灵力武装',
  8: '防具装备',
  9: '杂物 / 弹药',
  10: '书籍 / 熟练',
  11: '特殊工具',
  12: '电子 / 探测',
  13: '陷阱 / 地雷',
  14: '合成素材',
  15: '属性强化',
  16: '合成配方/其他',
};

async function loadData() {
  loading.value = true;
  error.value = null;
  try {
    const [s, sc, mp] = await Promise.all([
      store.loadSystem(store.cfg),
      store.loadShopCatalog(store.cfg),
      store.loadMaps(store.cfg),
    ]);
    sys.value = s;
    shopData.value = sc;
    mapsData.value = mp;
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadData());
watch(() => store.cfg, () => void loadData());

const shopKinds = computed(() => {
  const kinds = new Set<number>();
  for (const item of shopData.value?.items ?? []) {
    kinds.add(item.kind);
  }
  return Array.from(kinds).sort((a, b) => a - b);
});

const filteredShopItems = computed(() => {
  const q = query.value.trim().toLowerCase();
  return (shopData.value?.items ?? []).filter((item) => {
    if (shopKind.value !== 'ALL' && String(item.kind) !== shopKind.value) return false;
    if (!q) return true;
    return item.itm.toLowerCase().includes(q) || formatItemCategory(item.itmk, sys.value).toLowerCase().includes(q);
  });
});

const flattenedSpawns = computed(() => {
  if (!mapsData.value) return [];
  const q = query.value.trim().toLowerCase();
  const rows: Array<{
    plsName: string;
    mid: number;
    area: string;
    itm: string;
    itmk: string;
    itme: string | number;
    itms: string | number;
    itmsk: string;
    num: string | number;
  }> = [];

  for (const m of Object.values(mapsData.value.maps)) {
    for (const b of m.branches) {
      for (const tup of b.item ?? []) {
        const itm = String(tup[2] ?? '');
        if (q && !itm.toLowerCase().includes(q) && !(b.plsinfo ?? '').toLowerCase().includes(q)) {
          continue;
        }
        rows.push({
          plsName: b.plsinfo ?? `区#${m.mid}`,
          mid: m.mid,
          area: String(tup[0]) === '99' ? '每禁' : `${tup[0]}禁`,
          itm,
          itmk: String(tup[3] ?? ''),
          itme: tup[4],
          itms: tup[5],
          itmsk: String(tup[6] ?? ''),
          num: tup[1],
        });
      }
    }
  }
  return rows.slice(0, 400);
});
</script>

<template>
  <div class="mx-auto max-w-[1060px] space-y-4">
    <div class="subtitle">道具帮助与商店清单（{{ store.cfg === 1 ? '常规模式' : '快速模式' }}）</div>

    <table class="dts-table w-full max-w-[980px]">
      <tbody>
        <tr>
          <td class="b3" style="padding: 8px;">
            <div class="flex flex-wrap justify-center gap-2 mb-2">
              <button
                type="button"
                class="dts-classic-btn"
                :class="tab === 'shop' ? 'yellow b' : ''"
                @click="tab = 'shop'"
              >
                商店可购物品 ({{ shopData?.items.length ?? 0 }})
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="tab === 'spawns' ? 'yellow b' : ''"
                @click="tab = 'spawns'"
              >
                全图刷新道具查询
              </button>
            </div>
            <div>
              <span class="linen mr-2">关键字检索：</span>
              <input v-model="query" type="text" size="28" placeholder="道具名 / 类别 / 地点…" />
              <select v-if="tab === 'shop'" v-model="shopKind" class="ml-2">
                <option value="ALL">全部货架</option>
                <option v-for="k in shopKinds" :key="k" :value="String(k)">
                  {{ SHOP_KIND_NAMES[k] || `货架#${k}` }}
                </option>
              </select>
            </div>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="loading" class="yellow py-6">载入道具词典中…</div>
    <div v-else-if="error" class="red py-6">加载失败：{{ error }}</div>

    <!-- Shop Table -->
    <template v-else-if="tab === 'shop'">
      <table class="dts-table w-full max-w-[980px]">
        <thead>
          <tr>
            <td class="b1">货架分类</td>
            <td class="b1">道具名称</td>
            <td class="b1">类别</td>
            <td class="b1">效 / 耐</td>
            <td class="b1">属性</td>
            <td class="b1">解锁禁数</td>
            <td class="b1">库存</td>
            <td class="b1">单价</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, idx) in filteredShopItems" :key="idx">
            <td class="b2">{{ SHOP_KIND_NAMES[item.kind] || `#${item.kind}` }}</td>
            <td class="b3 yellow b">{{ item.itm }}</td>
            <td class="b3 grey">{{ formatItemCategory(item.itmk, sys) }}</td>
            <td class="b3 clan">{{ item.itme }} / {{ item.itms }}</td>
            <td class="b3 evergreen">
              {{ formatItemProps(item.itmsk, sys).map((p) => p.label).join('、') || '-' }}
            </td>
            <td class="b3">{{ item.area }}禁</td>
            <td class="b3">{{ item.num }}</td>
            <td class="b3 gold">{{ item.price }} 元</td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- All map spawns -->
    <template v-else>
      <div class="grey">共匹配 {{ flattenedSpawns.length }} 条刷新记录（最多展示前 400 条）</div>
      <table class="dts-table w-full max-w-[980px]">
        <thead>
          <tr>
            <td class="b1">地点</td>
            <td class="b1">禁数</td>
            <td class="b1">道具名称</td>
            <td class="b1">类别</td>
            <td class="b1">效 / 耐</td>
            <td class="b1">属性</td>
            <td class="b1">数量</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(r, idx) in flattenedSpawns" :key="idx">
            <td class="b2">{{ r.plsName }}</td>
            <td class="b3">{{ r.area }}</td>
            <td class="b3 yellow b">{{ r.itm }}</td>
            <td class="b3 grey">{{ formatItemCategory(r.itmk, sys) }}</td>
            <td class="b3 clan">{{ r.itme }} / {{ r.itms }}</td>
            <td class="b3 evergreen">{{ formatItemProps(r.itmsk, sys).map((p) => p.label).join('、') || '-' }}</td>
            <td class="b3">{{ r.num }}</td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>
