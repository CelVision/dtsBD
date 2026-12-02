<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { RouterLink } from 'vue-router';
import type { WinnerRecord, WinnersPayload } from '@contracts';
import { apiRequest, assetUrl } from '@/api/http';

const loading = ref(true);
const error = ref<string | null>(null);
const start = ref(0);
const limit = 50;
const data = ref<WinnersPayload | null>(null);

const selectedWinner = ref<WinnerRecord | null>(null);
const detailLoading = ref(false);
const archiveNews = ref<Array<{ text: string; tone: string }> | null>(null);
const archiveGid = ref<number | null>(null);

async function loadWinners(nextStart = 0) {
  loading.value = true;
  error.value = null;
  start.value = Math.max(0, nextStart);
  try {
    data.value = await apiRequest<WinnersPayload>(`/api/v2/lobby/winners?limit=${limit}&start=${start.value}`);
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

async function openDetail(gid: number) {
  detailLoading.value = true;
  archiveNews.value = null;
  try {
    const res = await apiRequest<WinnersPayload>(`/api/v2/lobby/winners?id=${gid}`);
    selectedWinner.value = res.winner ?? null;
  } catch {
    selectedWinner.value = null;
  } finally {
    detailLoading.value = false;
  }
}

async function openArchiveNews(gid: number) {
  detailLoading.value = true;
  selectedWinner.value = null;
  archiveGid.value = gid;
  try {
    const res = await apiRequest<WinnersPayload>(`/api/v2/lobby/winners?id=${gid}&mode=news`);
    archiveNews.value = res.lines ?? [];
  } catch {
    archiveNews.value = [];
  } finally {
    detailLoading.value = false;
  }
}

onMounted(() => void loadWinners(0));
</script>

<template>
  <div class="mx-auto max-w-[1080px] space-y-4">
    <div class="subtitle">历史优胜者名录（共 {{ data?.total ?? data?.count ?? 0 }} 场记录）</div>

    <!-- WinnerInfo Modal/Panel (winnerinfo.htm) -->
    <table v-if="selectedWinner" class="dts-table mx-auto text-left" style="width: 680px;">
      <tbody>
        <tr>
          <td class="b1" colspan="3">
            <div class="flex items-center justify-between px-1">
              <span class="yellow">第 {{ selectedWinner.gid }} 回生存游戏 · 战果详情</span>
              <button type="button" class="dts-classic-btn" @click="selectedWinner = null">返回列表</button>
            </div>
          </td>
        </tr>
        <tr>
          <td rowspan="7" class="b3 text-center" style="width: 160px;">
            <img
              :src="assetUrl('/img/' + (selectedWinner.iconImg || 'm_0.gif'))"
              style="width: 140px; height: 80px; margin: 0 auto;"
            />
            <div class="yellow b mt-2">{{ selectedWinner.nickLabel }}</div>
            <div class="white">{{ selectedWinner.name }}</div>
          </td>
          <td class="b2" style="width: 140px;">胜利方式</td>
          <td class="b3 yellow">{{ selectedWinner.wmodeLabel }}</td>
        </tr>
        <tr>
          <td class="b2">参加人数</td>
          <td class="b3 clan">{{ selectedWinner.vnum ?? 0 }} 人</td>
        </tr>
        <tr>
          <td class="b2">游戏进行时间</td>
          <td class="b3 linen">{{ selectedWinner.durationLabel || '-' }}</td>
        </tr>
        <tr>
          <td class="b2">开始时间</td>
          <td class="b3 grey">{{ selectedWinner.startDate || '-' }}</td>
        </tr>
        <tr>
          <td class="b2">结束时间</td>
          <td class="b3 grey">{{ selectedWinner.endDate || selectedWinner.date }}</td>
        </tr>
        <tr>
          <td class="b2">最高伤害者</td>
          <td class="b3">
            <span class="yellow">{{ selectedWinner.hdp || '无' }}</span> ({{ selectedWinner.hdmg }})
          </td>
        </tr>
        <tr>
          <td class="b2">最多击杀者</td>
          <td class="b3">
            <span class="red">{{ selectedWinner.hkp || '无' }}</span> ({{ selectedWinner.hkill }})
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Archived Historical News Modal/Panel -->
    <table v-if="archiveNews !== null" class="dts-table mx-auto text-left w-full max-w-[920px]">
      <tbody>
        <tr>
          <td class="b1">
            <div class="flex items-center justify-between px-1">
              <span class="yellow">第 {{ archiveGid }} 回战场档案录像文本</span>
              <button type="button" class="dts-classic-btn" @click="archiveNews = null">返回列表</button>
            </div>
          </td>
        </tr>
        <tr>
          <td class="b3" style="padding: 10px 14px; max-height: 440px; overflow-y: auto;">
            <div v-if="archiveNews.length === 0" class="grey text-center py-4">无历史进行状况存档或文件未保存。</div>
            <ul v-else class="list-disc pl-5 space-y-1 m-0">
              <li v-for="(line, idx) in archiveNews" :key="idx" :class="line.tone || 'linen'">
                {{ line.text }}
              </li>
            </ul>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="loading || detailLoading" class="yellow py-4">正在读取胜者档案…</div>
    <div v-else-if="error" class="red py-4">加载失败：{{ error }}</div>

    <!-- Classic winnerlist.htm Table -->
    <template v-else>
      <table class="dts-table w-full">
        <thead>
          <tr>
            <td class="b1" style="width: 56px;">回数</td>
            <td class="b1" style="width: 148px;">头像</td>
            <td class="b1">优胜者 / 队伍</td>
            <td class="b1" style="width: 110px;">获胜时间</td>
            <td class="b1" style="width: 120px;">胜利方式</td>
            <td class="b1">使用武器</td>
            <td class="b1">最高伤害者</td>
            <td class="b1">最多杀人者</td>
            <td class="b1" style="width: 170px;">档案 / 回放下载</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="w in data?.winners ?? []" :key="w.gid">
            <td class="b2 yellow b">{{ w.gid }}</td>
            <td class="b3" style="padding: 2px;">
              <img
                :src="assetUrl('/img/' + (w.iconImg || 'm_0.gif'))"
                :alt="w.name"
                style="width: 140px; height: 80px; margin: 0 auto;"
              />
            </td>
            <td class="b3">
              <template v-if="w.isTeam">
                <div class="lime b">队伍: {{ w.teamID }}</div>
                <div class="text-[11px]">
                  <RouterLink
                    v-for="(mName, mIdx) in w.teamMembers ?? []"
                    :key="mName"
                    :to="`/user/${encodeURIComponent(mName)}`"
                    class="yellow mr-1"
                  >
                    {{ mName }}<span v-if="mIdx < (w.teamMembers?.length ?? 0) - 1" class="grey">,</span>
                  </RouterLink>
                </div>
              </template>
              <template v-else>
                <div class="clan text-[11px]">{{ w.nickLabel }}</div>
                <RouterLink :to="`/user/${encodeURIComponent(w.name)}`" class="yellow b">
                  {{ w.name }}
                </RouterLink>
                <div v-if="w.motto" class="grey text-[11px] mt-0.5">{{ w.motto }}</div>
              </template>
            </td>
            <td class="b3 text-[11px]">
              <div>{{ w.date }}</div>
              <div class="grey">{{ w.time }}</div>
            </td>
            <td class="b3 lime">{{ w.wmodeLabel }}</td>
            <td class="b3 linen">{{ w.wep || '-' }}</td>
            <td class="b3 text-[11px]">
              <RouterLink v-if="w.hdp" :to="`/user/${encodeURIComponent(w.hdp)}`" class="yellow">
                {{ w.hdp }}
              </RouterLink>
              <span v-else class="grey">无</span>
              <div class="grey">({{ w.hdmg }})</div>
            </td>
            <td class="b3 text-[11px]">
              <RouterLink v-if="w.hkp" :to="`/user/${encodeURIComponent(w.hkp)}`" class="red">
                {{ w.hkp }}
              </RouterLink>
              <span v-else class="grey">无</span>
              <div class="grey">({{ w.hkill }})</div>
            </td>
            <td class="b3">
              <div class="flex flex-wrap justify-center gap-1">
                <button type="button" class="dts-classic-btn" @click="openDetail(w.gid)">详情</button>
                <button type="button" class="dts-classic-btn" @click="openArchiveNews(w.gid)">战况</button>
                <a
                  v-for="rp in w.replays ?? []"
                  :key="rp.href"
                  :href="assetUrl(rp.href)"
                  class="dts-classic-btn clan"
                  download
                >
                  {{ rp.label }}.gz
                </a>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <div class="flex justify-center gap-3 pt-2">
        <button
          type="button"
          class="dts-classic-btn"
          :disabled="start <= 0"
          @click="loadWinners(Math.max(0, start - limit))"
        >
          &lt;&lt; 上一页
        </button>
        <span class="linen self-center">当前起始：{{ start + 1 }} ~ {{ start + (data?.winners?.length ?? 0) }}</span>
        <button
          type="button"
          class="dts-classic-btn"
          :disabled="(data?.winners?.length ?? 0) < limit"
          @click="loadWinners(start + limit)"
        >
          下一页 &gt;&gt;
        </button>
      </div>
    </template>
  </div>
</template>
