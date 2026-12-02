<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import type { NpcHelpPayload } from '@contracts';
import { assetUrl } from '@/api/http';
import { useConfigStore } from '@/stores/configStore';

const store = useConfigStore();
const loading = ref(true);
const error = ref<string | null>(null);
const npcHelp = ref<NpcHelpPayload | null>(null);
const selectedGroupKey = ref<string>('ALL');
const query = ref('');

async function loadData() {
  loading.value = true;
  error.value = null;
  try {
    npcHelp.value = await store.loadNpcHelp(store.cfg);
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadData());
watch(() => store.cfg, () => void loadData());

const filteredGroups = computed(() => {
  if (!npcHelp.value) return [];
  const q = query.value.trim().toLowerCase();
  return npcHelp.value.groups
    .filter((g) => selectedGroupKey.value === 'ALL' || g.key === selectedGroupKey.value)
    .map((g) => ({
      ...g,
      types: g.types
        .map((t) => ({
          ...t,
          npcs: q
            ? t.npcs.filter((n) =>
                [n.name, n.typeLabel, n.clubLabel, n.plsLabel, n.description, n.equipment.wep?.name]
                  .filter(Boolean)
                  .some((s) => String(s).toLowerCase().includes(q))
              )
            : t.npcs,
        }))
        .filter((t) => t.npcs.length > 0),
    }))
    .filter((g) => g.types.length > 0);
});

const EQUIP_LABELS: Array<{ key: 'wep' | 'arb' | 'arh' | 'ara' | 'arf' | 'art'; label: string }> = [
  { key: 'wep', label: '武器' },
  { key: 'arb', label: '身体' },
  { key: 'arh', label: '头部' },
  { key: 'ara', label: '手臂' },
  { key: 'arf', label: '足部' },
  { key: 'art', label: '饰物' },
];
</script>

<template>
  <div class="mx-auto max-w-[1060px] space-y-4">
    <div class="subtitle">NPC 一览（共 {{ npcHelp?.count ?? 0 }} 名 · {{ store.cfg === 1 ? '常规模式' : '快速模式' }}）</div>

    <!-- Classic npchelp.htm Navigation & Filter Bar -->
    <table class="dts-table w-full max-w-[980px]">
      <tbody>
        <tr>
          <td class="b1" colspan="2">快速跳转与检索</td>
        </tr>
        <tr>
          <td class="b3 text-left" style="padding: 8px;">
            <div class="flex flex-wrap gap-1.5 items-center justify-center">
              <button
                type="button"
                class="dts-classic-btn"
                :class="selectedGroupKey === 'ALL' ? 'yellow b' : ''"
                @click="selectedGroupKey = 'ALL'"
              >
                全部分组
              </button>
              <button
                v-for="g in npcHelp?.groups ?? []"
                :key="g.key"
                type="button"
                class="dts-classic-btn"
                :class="selectedGroupKey === g.key ? 'yellow b' : ''"
                @click="selectedGroupKey = g.key"
              >
                {{ g.title }}
              </button>
            </div>
          </td>
        </tr>
        <tr>
          <td class="b3 text-center" style="padding: 6px;">
            <span class="linen mr-2">筛选 NPC / 武器 / 地点 / 称号：</span>
            <input v-model="query" type="text" size="32" placeholder="例如：红暮 / SCP / 无月 / 燃素..." />
            <button v-if="query" type="button" class="dts-classic-btn ml-2" @click="query = ''">清空</button>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="loading" class="yellow py-6">正在加载 NPC 情报档案…</div>
    <div v-else-if="error" class="red py-6">加载失败：{{ error }}</div>

    <template v-else>
      <div v-if="filteredGroups.length === 0" class="yellow py-6">没有符合筛选条件的 NPC。</div>

      <section v-for="group in filteredGroups" :key="group.key" class="space-y-4">
        <div class="subtitle2 border-b border-[#3a6b54] pb-1 max-w-[980px] mx-auto text-left">
          ◆ {{ group.title }}
        </div>

        <div v-for="bucket in group.types" :key="`${group.key}-${bucket.typeId}-${bucket.source}`" class="space-y-4">
          <div
            v-for="npc in bucket.npcs"
            :key="`${bucket.typeId}-${bucket.source}-${npc.name}`"
            class="max-w-[920px] mx-auto"
          >
            <!-- Classic npcinfohelp.htm card table -->
            <table class="dts-table w-full text-left">
              <tbody>
                <tr>
                  <td colspan="4" class="b1 text-left">
                    <span class="yellow">[{{ npc.typeLabel }}]</span>
                    <span class="white ml-1">{{ npc.name }}</span>
                    <span class="linen ml-2">(存在总数：{{ npc.num }})</span>
                  </td>
                  <td colspan="2" class="b1">
                    {{ npc.gdLabel }} · Lv.{{ npc.lvl }} · <span class="evergreen">{{ npc.clubLabel }}</span>
                  </td>
                </tr>
                <tr>
                  <td rowspan="4" class="b3 text-center" style="width: 156px;">
                    <div class="icon" :tooltip="npc.aiconImg ? '鼠标悬停可预览二形态/差分立绘' : undefined">
                      <img :src="assetUrl('/img/' + npc.iconImg)" :alt="npc.name" />
                      <img
                        v-if="npc.aiconImg"
                        :src="assetUrl('/img/' + npc.aiconImg)"
                        :alt="`${npc.name} 差分`"
                        class="icona"
                      />
                    </div>
                  </td>
                  <td class="b2" style="width: 72px;">生命</td>
                  <td class="b3" style="width: 130px;"><span class="clan">{{ npc.mhp }}</span></td>
                  <td class="b2" style="width: 72px;">体力</td>
                  <td class="b3" style="width: 130px;"><span class="clan">{{ npc.msp }}</span></td>
                  <td class="b3" rowspan="4" style="vertical-align: top;">
                    <div class="space-y-1">
                      <div>
                        <span class="grey">武器熟练：</span>
                        <span class="yellow">{{ npc.skillLabel }}</span>
                      </div>
                      <div>
                        <span class="grey">基础金钱：</span>
                        <span class="gold">{{ npc.money }} 元</span>
                      </div>
                      <div>
                        <span class="grey">出没地点：</span>
                        <span class="lime">{{ npc.plsLabel }}</span>
                      </div>
                      <div>
                        <span class="grey">作战姿态：</span>
                        <span :tooltip="npc.poseTip || undefined" class="linen">{{ npc.poseLabel }}</span>
                        <span class="grey mx-1">/</span>
                        <span class="grey">应战策略：</span>
                        <span :tooltip="npc.tacticTip || undefined" class="linen">{{ npc.tacticLabel }}</span>
                      </div>
                    </div>
                  </td>
                </tr>
                <tr>
                  <td class="b2">攻击力</td>
                  <td class="b3"><span class="yellow">{{ npc.att }}</span></td>
                  <td class="b2">防御力</td>
                  <td class="b3"><span class="yellow">{{ npc.def }}</span></td>
                </tr>
                <tr>
                  <td class="b2">主武器</td>
                  <td class="b3" colspan="3">
                    <template v-if="npc.equipment.wep">
                      <span
                        class="yellow"
                        :tooltip="npc.equipment.wep.skLabel ? `属性：${npc.equipment.wep.skLabel}` : undefined"
                      >{{ npc.equipment.wep.name }}</span>
                      <span class="grey ml-1">
                        ({{ npc.equipment.wep.kindLabel }} / 效:{{ npc.equipment.wep.e }} / 耐:{{ npc.equipment.wep.s }}
                        <template v-if="npc.equipment.wep.sk"> / {{ npc.equipment.wep.skLabel || npc.equipment.wep.sk }}</template>)
                      </span>
                    </template>
                    <span v-else class="grey">空手 / 无</span>
                  </td>
                </tr>
                <tr>
                  <td class="b2">说明</td>
                  <td class="b3" colspan="3">
                    <span class="evergreen">{{ npc.description || '暂无补充说明' }}</span>
                  </td>
                </tr>
                <tr>
                  <td class="b2">防具 / 饰品</td>
                  <td class="b3" colspan="5">
                    <div class="flex flex-wrap gap-x-4 gap-y-1">
                      <template v-for="eq in EQUIP_LABELS.slice(1)" :key="eq.key">
                        <div v-if="npc.equipment[eq.key]" class="text-[12px]">
                          <span class="grey">{{ eq.label }}：</span>
                          <span
                            class="linen"
                            :tooltip="npc.equipment[eq.key]?.skLabel ? `属性：${npc.equipment[eq.key]?.skLabel}` : undefined"
                          >{{ npc.equipment[eq.key]?.name }}</span>
                          <span class="grey">
                            ({{ npc.equipment[eq.key]?.e }}/{{ npc.equipment[eq.key]?.s }}
                            <template v-if="npc.equipment[eq.key]?.sk"> {{ npc.equipment[eq.key]?.sk }}</template>)
                          </span>
                        </div>
                      </template>
                      <span
                        v-if="!npc.equipment.arb && !npc.equipment.arh && !npc.equipment.ara && !npc.equipment.arf && !npc.equipment.art"
                        class="grey"
                      >无防具</span>
                    </div>
                  </td>
                </tr>
                <tr v-if="npc.bag.length > 0">
                  <td class="b2">背包 / 掉落</td>
                  <td class="b3" colspan="5">
                    <div class="flex flex-wrap gap-x-4 gap-y-1">
                      <span
                        v-for="(item, idx) in npc.bag"
                        :key="`${item.slot}-${idx}`"
                        :tooltip="item.skLabel ? `属性：${item.skLabel}` : undefined"
                      >
                        <span class="lime">{{ item.name }}</span>
                        <span class="grey">({{ item.kindLabel }} {{ item.e }}/{{ item.s }})</span>
                      </span>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
