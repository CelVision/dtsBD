<script setup lang="ts">
import { onMounted, ref } from 'vue';
import type { NewsPayload } from '@contracts';
import { apiRequest, assetUrl } from '@/api/http';

const mode = ref<'last' | 'all' | 'chat'>('last');
const loading = ref(true);
const error = ref<string | null>(null);
const newsData = ref<NewsPayload | null>(null);

async function loadNews(nextMode: 'last' | 'all' | 'chat' = mode.value) {
  mode.value = nextMode;
  loading.value = true;
  error.value = null;
  try {
    newsData.value = await apiRequest<NewsPayload>(`/api/v2/lobby/news?mode=${nextMode}`);
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadNews('last'));

function toneClass(tone?: string) {
  switch (tone) {
    case 'red': return 'red';
    case 'yellow': return 'yellow';
    case 'lime': return 'lime';
    case 'clan': return 'clan';
    case 'purple': return 'purple';
    case 'grey': return 'grey';
    case 'rainbow': return 'rainbow';
    case 'sienna': return 'sienna';
    default: return 'linen';
  }
}

function chatToneClass(type: string) {
  switch (String(type)) {
    case '1':
      return 'clan';
    case '2':
      return 'lime';
    case '3':
      return 'red';
    case '4':
    case '5':
      return 'yellow';
    default:
      return 'linen';
  }
}

function formatClock(ts: number) {
  const d = new Date(ts * 1000);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}
</script>

<template>
  <div class="mx-auto max-w-[900px] space-y-3">
    <div>
      <img :src="assetUrl('/img/Crimzonnews.gif')" alt="战况消息" class="mx-auto" />
    </div>
    <div class="subtitle">进行状况与实时消息</div>

    <div v-if="newsData?.game" class="text-[12px] leading-relaxed">
      <span class="linen mr-3">当前天气：<span class="yellow">{{ newsData.game.weatherLabel }}</span></span>
      <span class="linen mr-3">状态：<span class="lime">{{ newsData.game.stateLabel }}</span></span>
      <span v-if="newsData.game.hack" class="lime b">全部禁区已解除！</span>
      <span v-else-if="newsData.game.nextAreas.length > 0" class="linen">
        下一批禁区：<span class="red">{{ newsData.game.nextAreas.join('、') }}</span>
      </span>
    </div>

    <div class="flex flex-wrap justify-center gap-2">
      <button
        type="button"
        class="dts-classic-btn"
        :class="mode === 'last' ? 'yellow b' : ''"
        @click="loadNews('last')"
      >
        最新进行状况
      </button>
      <button
        type="button"
        class="dts-classic-btn"
        :class="mode === 'all' ? 'yellow b' : ''"
        @click="loadNews('all')"
      >
        全部进行状况
      </button>
      <button
        type="button"
        class="dts-classic-btn"
        :class="mode === 'chat' ? 'yellow b' : ''"
        @click="loadNews('chat')"
      >
        查看聊天记录
      </button>
    </div>

    <table class="dts-table w-full text-left">
      <tbody>
        <tr>
          <td class="b1">{{ mode === 'chat' ? '战场公频聊天记录' : '战场动态档案' }}</td>
        </tr>
        <tr>
          <td class="b3" style="padding: 10px 14px;">
            <div v-if="loading" class="yellow text-center py-4">读取消息中…</div>
            <div v-else-if="error" class="red text-center py-4">读取失败：{{ error }}</div>

            <template v-else-if="mode === 'chat'">
              <div v-if="!newsData?.chats || newsData.chats.length === 0" class="grey text-center py-3">
                暂无聊天记录。
              </div>
              <ul v-else class="list-disc pl-5 space-y-1 m-0">
                <li v-for="c in newsData.chats" :key="c.cid" :class="chatToneClass(c.type)">
                  <span class="grey">[{{ formatClock(c.time) }}]</span>
                  <template v-if="c.type === '4' || c.type === '5'">
                    <span class="ml-1">【{{ c.typeLabel || (c.type === '4' ? '公告' : '系统') }}】{{ c.msg }}</span>
                  </template>
                  <template v-else-if="c.type === '3'">
                    <span class="ml-1">
                      【{{ c.typeLabel || '遗言' }}】{{ c.send }}{{ c.msg ? `：${c.msg}` : ' 什么都没说就死去了' }}
                    </span>
                  </template>
                  <template v-else>
                    <span class="ml-1">【{{ c.typeLabel || (c.type === '1' ? '队伍' : c.type === '2' ? '剧情' : '全员') }}】{{ c.send }}：{{ c.msg }}</span>
                  </template>
                </li>
              </ul>
            </template>

            <template v-else>
              <div v-if="!newsData?.items || newsData.items.length === 0" class="grey text-center py-3">
                暂无战斗动态记录。
              </div>
              <ul v-else class="list-disc pl-5 space-y-1 m-0">
                <li v-for="item in newsData.items" :key="item.nid" :class="toneClass(item.tone)">
                  {{ item.text || `${item.news} (${item.args.filter(Boolean).join(', ')})` }}
                </li>
              </ul>
            </template>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
