<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { RouterLink } from 'vue-router';
import type { AlivePayload } from '@contracts';
import { apiRequest, assetUrl } from '@/api/http';

const mode = ref<'last' | 'all'>('last');
const loading = ref(true);
const error = ref<string | null>(null);
const aliveData = ref<AlivePayload | null>(null);

async function loadAlive(nextMode: 'last' | 'all' = mode.value) {
  mode.value = nextMode;
  loading.value = true;
  error.value = null;
  try {
    aliveData.value = await apiRequest<AlivePayload>(`/api/v2/lobby/alive?mode=${nextMode}`);
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadAlive('last'));
</script>

<template>
  <div class="mx-auto max-w-[1060px] space-y-3">
    <div class="subtitle">当前幸存者一览（共 {{ aliveData?.count ?? 0 }} 名）</div>

    <div class="flex justify-center gap-2">
      <button
        type="button"
        class="dts-classic-btn"
        :class="mode === 'last' ? 'yellow b' : ''"
        @click="loadAlive('last')"
      >
        显示资金前 30 名
      </button>
      <button
        type="button"
        class="dts-classic-btn"
        :class="mode === 'all' ? 'yellow b' : ''"
        @click="loadAlive('all')"
      >
        显示全部幸存者
      </button>
    </div>

    <div v-if="loading" class="yellow py-6">正在统计存活名单…</div>
    <div v-else-if="error" class="red py-6">加载失败：{{ error }}</div>

    <table v-else class="dts-table w-full max-w-[1020px]">
      <thead>
        <tr>
          <td class="b1" style="width: 72px;">学号</td>
          <td class="b1" style="width: 150px;">头像</td>
          <td class="b1">名字 / 头衔</td>
          <td class="b1" style="width: 60px;">等级</td>
          <td class="b1" style="width: 60px;">击杀</td>
          <td class="b1" style="width: 72px;">持有现金</td>
          <td class="b1">队伍</td>
          <td class="b1" style="width: 64px;">APM</td>
          <td class="b1" style="width: 64px;">胜率</td>
          <td class="b1">口头禅</td>
        </tr>
      </thead>
      <tbody>
        <tr v-if="!aliveData || aliveData.players.length === 0">
          <td colspan="10" class="b3 grey py-4">目前战场上没有存活的参展者。</td>
        </tr>
        <tr v-for="p in aliveData?.players ?? []" :key="p.pid">
          <td class="b2">{{ p.gd === 'f' ? '女' : '男' }}{{ p.sNo }}号</td>
          <td class="b3" style="padding: 2px;">
            <img :src="assetUrl('/img/' + p.avatar)" :alt="p.name" style="width: 140px; height: 80px; margin: 0 auto;" />
          </td>
          <td class="b3">
            <div class="clan text-[11px]">{{ p.nickLabel }}</div>
            <RouterLink :to="`/user/${encodeURIComponent(p.name)}`" class="yellow b">
              {{ p.name }}
            </RouterLink>
          </td>
          <td class="b3">Lv.{{ p.lvl }}</td>
          <td class="b3 red">{{ p.killnum }}</td>
          <td class="b3 gold">{{ p.money }}</td>
          <td class="b3">
            <template v-if="p.teamId">
              <img
                v-if="p.teamIconImg"
                :src="assetUrl('/img/' + p.teamIconImg)"
                alt=""
                class="inline-block mr-1 align-middle"
                style="height: 24px;"
              />
              <span class="lime">{{ p.teamId }}</span>
            </template>
            <span v-else class="grey">无</span>
          </td>
          <td class="b3 clan">{{ p.apm }}</td>
          <td class="b3 evergreen">{{ p.winrate }}%</td>
          <td class="b3 linen text-left">{{ p.motto || '-' }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
