<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { RouterLink, useRouter } from 'vue-router';
import type { RankPayload } from '@contracts';
import { apiRequest, assetUrl } from '@/api/http';

const router = useRouter();
const sortMode = ref<'credits' | 'credits2' | 'winrate'>('credits');
const loading = ref(true);
const error = ref<string | null>(null);
const rankData = ref<RankPayload | null>(null);
const searchUser = ref('');

async function loadRank(nextSort: 'credits' | 'credits2' | 'winrate' = sortMode.value) {
  sortMode.value = nextSort;
  loading.value = true;
  error.value = null;
  try {
    rankData.value = await apiRequest<RankPayload>(`/api/v2/lobby/rank?sort=${nextSort}`);
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

function goUser() {
  const name = searchUser.value.trim();
  if (name) {
    router.push(`/user/${encodeURIComponent(name)}`);
  }
}

onMounted(() => void loadRank('credits'));
</script>

<template>
  <div class="mx-auto max-w-[1000px] space-y-3">
    <div class="subtitle">参展者排行榜</div>

    <table class="dts-table w-full max-w-[920px]">
      <tbody>
        <tr>
          <td class="b3" style="padding: 8px;">
            <div class="flex flex-wrap justify-between items-center gap-2">
              <div class="flex gap-2">
                <button
                  type="button"
                  class="dts-classic-btn"
                  :class="sortMode === 'credits' ? 'yellow b' : ''"
                  @click="loadRank('credits')"
                >
                  积分排名 (Credits)
                </button>
                <button
                  type="button"
                  class="dts-classic-btn"
                  :class="sortMode === 'credits2' ? 'yellow b' : ''"
                  @click="loadRank('credits2')"
                >
                  切糕排名 (Credits2)
                </button>
                <button
                  type="button"
                  class="dts-classic-btn"
                  :class="sortMode === 'winrate' ? 'yellow b' : ''"
                  @click="loadRank('winrate')"
                >
                  胜率排名 (WinRate)
                </button>
              </div>
              <div>
                <input
                  v-model="searchUser"
                  type="text"
                  size="16"
                  placeholder="查询玩家档案…"
                  @keyup.enter="goUser"
                />
                <button type="button" class="dts-classic-btn ml-1" @click="goUser">查找</button>
              </div>
            </div>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="loading" class="yellow py-6">统计排行数据中…</div>
    <div v-else-if="error" class="red py-6">加载失败：{{ error }}</div>

    <!-- Classic rankinfo.htm Table -->
    <table v-else class="dts-table w-full max-w-[920px]">
      <thead>
        <tr>
          <td class="b1" style="width: 56px;">名次</td>
          <td class="b1" style="width: 148px;">头像</td>
          <td class="b1" style="width: 170px;">账号 / 头衔</td>
          <td class="b1" style="width: 80px;">总积分</td>
          <td class="b1" style="width: 80px;">切糕数</td>
          <td class="b1" style="width: 110px;">胜场 / 总场 (胜率)</td>
          <td class="b1">口头禅</td>
        </tr>
      </thead>
      <tbody>
        <tr v-for="r in rankData?.ranking ?? []" :key="r.uid">
          <td class="b2" :class="r.rank === 1 ? 'red b' : r.rank <= 3 ? 'yellow b' : ''">
            {{ r.rank }}
          </td>
          <td class="b3" style="padding: 2px;">
            <img :src="assetUrl('/img/' + r.avatar)" :alt="r.username" style="width: 140px; height: 80px; margin: 0 auto;" />
          </td>
          <td class="b3">
            <div class="clan text-[11px]">{{ r.nickLabel }}</div>
            <RouterLink :to="`/user/${encodeURIComponent(r.username)}`" :class="r.rank === 1 ? 'red b' : 'yellow b'">
              {{ r.username }}
            </RouterLink>
          </td>
          <td class="b3 clan">{{ r.credits }}</td>
          <td class="b3 gold">{{ r.credits2 }}</td>
          <td class="b3 lime">{{ r.wingames }} / {{ r.validgames }} ({{ r.winrate }}%)</td>
          <td class="b3 linen text-left">{{ r.motto || '-' }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
