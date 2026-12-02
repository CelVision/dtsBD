<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import type {
  ElementMixPayload,
  MixItemPayload,
  SetItemsPayload,
  SpecialCraftPayload,
  SystemMetaPayload,
  VnMixPayload,
} from '@contracts';
import { useConfigStore } from '@/stores/configStore';
import { formatItemCategory, formatItemProps } from '@/utils/itemFormat';

const store = useConfigStore();
const loading = ref(true);
const error = ref<string | null>(null);
const activeTab = ref<'normal' | 'special' | 'vnmix' | 'sets' | 'element'>('normal');
const mixClass = ref<string>('ALL');
const query = ref('');

const sys = ref<SystemMetaPayload | null>(null);
const mixData = ref<MixItemPayload | null>(null);
const specialData = ref<SpecialCraftPayload | null>(null);
const vnMixData = ref<VnMixPayload | null>(null);
const setItemsData = ref<SetItemsPayload | null>(null);
const elementMixData = ref<ElementMixPayload | null>(null);

const MIX_CLASS_LABELS: Record<string, string> = {
  wp: '殴系武器',
  wk: '斩系武器',
  wg: '射系武器',
  wc: '投系武器',
  wd: '爆系武器',
  wf: '灵系武器',
  DB: '防具合成',
  A: '饰物合成',
  H: '补给品',
  P: '毒物/陷阱',
  Y: '特殊道具',
  card: '卡片/同调',
};

async function loadData() {
  loading.value = true;
  error.value = null;
  try {
    const [s, mi, sp, vn, st, el] = await Promise.all([
      store.loadSystem(store.cfg),
      store.loadMixItem(store.cfg),
      store.loadSpecialCraft(store.cfg),
      store.loadVnMix(store.cfg),
      store.loadSetItems(store.cfg),
      store.loadElementMix(store.cfg),
    ]);
    sys.value = s;
    mixData.value = mi;
    specialData.value = sp;
    vnMixData.value = vn;
    setItemsData.value = st;
    elementMixData.value = el;
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadData());
watch(() => store.cfg, () => void loadData());

const availableMixClasses = computed(() => {
  const set = new Set<string>();
  for (const r of mixData.value?.recipes ?? []) {
    if (r.class && r.class !== 'hidden') set.add(r.class);
  }
  return Array.from(set);
});

const filteredNormalMix = computed(() => {
  const q = query.value.trim().toLowerCase();
  return (mixData.value?.recipes ?? []).filter((r) => {
    if (r.class === 'hidden') return false;
    if (mixClass.value !== 'ALL' && r.class !== mixClass.value) return false;
    if (!q) return true;
    return r.result.itm.toLowerCase().includes(q) || r.stuff.some((s) => s.toLowerCase().includes(q));
  });
});

const setList = computed(() => {
  if (!setItemsData.value) return [];
  const q = query.value.trim().toLowerCase();
  const info = setItemsData.value.set_items_info ?? {};
  const map = setItemsData.value.set_items ?? {};
  return Object.entries(info)
    .map(([id, meta]) => ({
      id,
      name: meta.name,
      active: meta.active,
      pieces: Object.entries(map[id] ?? {}),
    }))
    .filter(
      (s) =>
        !q ||
        s.name.toLowerCase().includes(q) ||
        s.pieces.some(([item]) => item.toLowerCase().includes(q))
    );
});
</script>

<template>
  <div class="mx-auto max-w-[1060px] space-y-4">
    <div class="subtitle">道具合成公式与套装一览</div>

    <table class="dts-table w-full max-w-[980px]">
      <tbody>
        <tr>
          <td class="b3" style="padding: 8px;">
            <div class="flex flex-wrap justify-center gap-1.5 mb-2">
              <button
                type="button"
                class="dts-classic-btn"
                :class="activeTab === 'normal' ? 'yellow b' : ''"
                @click="activeTab = 'normal'"
              >
                通常合成 ({{ mixData?.recipes.filter((r) => r.class !== 'hidden').length ?? 0 }})
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="activeTab === 'special' ? 'yellow b' : ''"
                @click="activeTab = 'special'"
              >
                同调 / 超量 / 改造
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="activeTab === 'vnmix' ? 'yellow b' : ''"
                @click="activeTab = 'vnmix'"
              >
                幻境配方 ({{ vnMixData?.count ?? 0 }})
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="activeTab === 'sets' ? 'yellow b' : ''"
                @click="activeTab = 'sets'"
              >
                套装系统 ({{ Object.keys(setItemsData?.set_items_info ?? {}).length }})
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="activeTab === 'element' ? 'yellow b' : ''"
                @click="activeTab = 'element'"
              >
                元素规则
              </button>
            </div>
            <div>
              <span class="linen mr-2">搜索配方 / 素材 / 产物：</span>
              <input v-model="query" type="text" size="30" placeholder="输入道具名过滤…" />
            </div>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="loading" class="yellow py-6">加载合成辞典中…</div>
    <div v-else-if="error" class="red py-6">加载失败：{{ error }}</div>

    <!-- Normal Mix -->
    <template v-else-if="activeTab === 'normal'">
      <div class="flex flex-wrap justify-center gap-1.5 max-w-[980px] mx-auto">
        <button
          type="button"
          class="dts-classic-btn"
          :class="mixClass === 'ALL' ? 'lime b' : ''"
          @click="mixClass = 'ALL'"
        >
          全部类别
        </button>
        <button
          v-for="cls in availableMixClasses"
          :key="cls"
          type="button"
          class="dts-classic-btn"
          :class="mixClass === cls ? 'lime b' : ''"
          @click="mixClass = cls"
        >
          {{ MIX_CLASS_LABELS[cls] || cls }}
        </button>
      </div>

      <table class="dts-table w-full max-w-[980px]">
        <thead>
          <tr>
            <td class="b1" style="width: 72px;">分类</td>
            <td class="b1">所需合成素材</td>
            <td class="b1">合成产物</td>
            <td class="b1">类别</td>
            <td class="b1" style="width: 90px;">效 / 耐</td>
            <td class="b1">属性</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(r, idx) in filteredNormalMix" :key="idx">
            <td class="b2">{{ MIX_CLASS_LABELS[r.class] || r.class }}</td>
            <td class="b3 text-left">
              <span v-for="(st, sIdx) in r.stuff" :key="sIdx">
                <span class="linen">{{ st }}</span>
                <span v-if="sIdx < r.stuff.length - 1" class="grey mx-1">+</span>
              </span>
            </td>
            <td class="b3 yellow b">{{ r.result.itm }}</td>
            <td class="b3 grey">{{ formatItemCategory(r.result.itmk, sys) }}</td>
            <td class="b3 clan">{{ r.result.itme }} / {{ r.result.itms }}</td>
            <td class="b3 evergreen">
              {{ formatItemProps(r.result.itmsk, sys).map((p) => p.label).join('、') || '-' }}
            </td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- Synchro / Overlay / Weapon Change -->
    <template v-else-if="activeTab === 'special'">
      <div class="space-y-4 max-w-[980px] mx-auto">
        <table class="dts-table w-full">
          <thead>
            <tr>
              <td colspan="5" class="b1">同调合成 (Synchro)</td>
            </tr>
            <tr>
              <td class="b2">星级</td>
              <td class="b2">调整素材</td>
              <td class="b2">非调整素材</td>
              <td class="b2">产物</td>
              <td class="b2">效/耐/属性</td>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(syn, idx) in specialData?.synitem ?? []" :key="`syn-${idx}`">
              <td class="b3 yellow">★{{ syn.star }}</td>
              <td class="b3 clan">{{ syn.req_tuner }}</td>
              <td class="b3 linen">{{ syn.req_materials.join(' + ') }}</td>
              <td class="b3 lime b">{{ syn.result.itm }}</td>
              <td class="b3 grey">
                {{ formatItemCategory(syn.result.itmk, sys) }} {{ syn.result.itme }}/{{ syn.result.itms }}
                {{ formatItemProps(syn.result.itmsk, sys).map((p) => p.label).join('/') }}
              </td>
            </tr>
          </tbody>
        </table>

        <table class="dts-table w-full">
          <thead>
            <tr>
              <td colspan="4" class="b1">超量合成 (XYZ)</td>
            </tr>
            <tr>
              <td class="b2">阶级</td>
              <td class="b2">同星素材数</td>
              <td class="b2">产物</td>
              <td class="b2">效/耐/属性</td>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(ov, idx) in specialData?.overlay ?? []" :key="`ov-${idx}`">
              <td class="b3 yellow">Rank {{ ov.star }}</td>
              <td class="b3 linen">{{ ov.material_count }} 只 Lv.{{ ov.star }}</td>
              <td class="b3 lime b">{{ ov.result.itm }}</td>
              <td class="b3 grey">
                {{ formatItemCategory(ov.result.itmk, sys) }} {{ ov.result.itme }}/{{ ov.result.itms }}
                {{ formatItemProps(ov.result.itmsk, sys).map((p) => p.label).join('/') }}
              </td>
            </tr>
          </tbody>
        </table>

        <table class="dts-table w-full">
          <thead>
            <tr>
              <td colspan="4" class="b1">武器改造 / 升级</td>
            </tr>
            <tr>
              <td class="b2">原武器</td>
              <td class="b2">改造后</td>
              <td class="b2">类别</td>
              <td class="b2">效/耐/属性</td>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(wc, idx) in specialData?.wepchange ?? []" :key="`wc-${idx}`">
              <td class="b3 linen">{{ wc.from }}</td>
              <td class="b3 yellow b">{{ wc.to }}</td>
              <td class="b3 grey">{{ formatItemCategory(wc.itmk, sys) }}</td>
              <td class="b3 clan">
                {{ wc.itme }}/{{ wc.itms }} {{ formatItemProps(wc.itmsk, sys).map((p) => p.label).join('/') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- VnMix -->
    <template v-else-if="activeTab === 'vnmix'">
      <table class="dts-table w-full max-w-[980px]">
        <thead>
          <tr>
            <td class="b1">分类</td>
            <td class="b1">所需素材</td>
            <td class="b1">合成产物</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(vr, idx) in vnMixData?.recipes ?? []" :key="idx">
            <td class="b2">{{ vr.class }}</td>
            <td class="b3 text-left">{{ vr.stuff.join(' + ') }}</td>
            <td class="b3 yellow">{{ vr.result.slice(0, 4).join(' / ') }}</td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- Sets -->
    <template v-else-if="activeTab === 'sets'">
      <table class="dts-table w-full max-w-[980px] text-left">
        <thead>
          <tr>
            <td class="b1" style="width: 180px;">套装名称</td>
            <td class="b1" style="width: 110px;">激活件数要求</td>
            <td class="b1">套装组件列表</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in setList" :key="s.id">
            <td class="b2 yellow">{{ s.name }}</td>
            <td class="b3 text-center clan">{{ s.active?.[0] ?? 2 }}~{{ s.active?.[1] ?? s.pieces.length }} 件</td>
            <td class="b3">
              <span v-for="([pName, pSlot], idx) in s.pieces" :key="pName" class="mr-3 inline-block">
                <span class="lime">{{ pName }}</span>
                <span class="grey">({{ pSlot }})</span>
                <span v-if="idx < s.pieces.length - 1" class="grey"> · </span>
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- Element mix -->
    <template v-else>
      <table class="dts-table w-full max-w-[980px] text-left">
        <tbody>
          <tr><td class="b1" colspan="2">元素大师提炼限制说明</td></tr>
          <tr>
            <td class="b2" style="width: 180px;">禁止提炼 NPC 类型</td>
            <td class="b3">{{ (elementMixData?.no_type_to_e_list ?? []).join(', ') || '无' }}</td>
          </tr>
          <tr>
            <td class="b2">禁止提炼物品类别</td>
            <td class="b3">{{ (elementMixData?.no_itmk_to_e_list ?? []).join(', ') || '无' }}</td>
          </tr>
          <tr>
            <td class="b2">禁止提炼属性代码</td>
            <td class="b3">{{ (elementMixData?.no_itmsk_to_e_list ?? []).join(', ') || '无' }}</td>
          </tr>
          <tr>
            <td class="b2">黑名单道具</td>
            <td class="b3">{{ (elementMixData?.no_itm_to_e_list ?? []).join('、') || '无' }}</td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>
