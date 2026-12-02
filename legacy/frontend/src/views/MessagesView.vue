<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { RouterLink } from 'vue-router';
import type { MessagesPayload } from '@contracts';
import { apiRequest, assetUrl } from '@/api/http';
import { useAuthStore } from '@/stores/authStore';

const authStore = useAuthStore();
const box = ref<'inbox' | 'trash'>('inbox');
const loading = ref(true);
const error = ref<string | null>(null);
const info = ref<string | null>(null);
const payload = ref<MessagesPayload | null>(null);
const selected = ref<number[]>([]);
const busy = ref(false);

async function loadMessages(nextBox: 'inbox' | 'trash' = box.value) {
  box.value = nextBox;
  selected.value = [];
  loading.value = true;
  error.value = null;
  await authStore.ensureSession();
  if (!authStore.isLoggedIn) {
    loading.value = false;
    return;
  }
  try {
    payload.value = await apiRequest<MessagesPayload>(`/api/v2/messages?box=${nextBox}`);
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadMessages('inbox'));

function toggleSelect(mid: number) {
  if (selected.value.includes(mid)) {
    selected.value = selected.value.filter((x) => x !== mid);
  } else {
    selected.value = [...selected.value, mid];
  }
}

const allSelected = computed(() => {
  const list = payload.value?.messages ?? [];
  return list.length > 0 && selected.value.length === list.length;
});

function toggleAll() {
  const list = payload.value?.messages ?? [];
  selected.value = allSelected.value ? [] : list.map((m) => m.mid);
}

async function claimSelected() {
  if (selected.value.length === 0) return;
  busy.value = true;
  info.value = null;
  error.value = null;
  try {
    const res = await apiRequest<{ claimed: number[]; credits2Gained: number; titlesGained: string[] }>(
      '/api/v2/messages/read',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ mids: selected.value }),
      }
    );
    const notes = [`已查收 ${res.claimed.length} 条站内信`];
    if (res.credits2Gained > 0) notes.push(`获得 ${res.credits2Gained} 切糕`);
    if (res.titlesGained.length > 0) notes.push(`获得头衔: ${res.titlesGained.join('、')}`);
    info.value = notes.join(' · ');
    await loadMessages('inbox');
    await authStore.fetchMe();
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    busy.value = false;
  }
}

async function deleteSelected() {
  if (selected.value.length === 0) return;
  busy.value = true;
  info.value = null;
  error.value = null;
  try {
    const res = await apiRequest<{ deleted: number }>('/api/v2/messages/delete', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mids: selected.value, box: box.value }),
    });
    info.value = box.value === 'trash' ? `已彻底删除 ${res.deleted} 条消息` : `已移动 ${res.deleted} 条消息至回收站`;
    await loadMessages(box.value);
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    busy.value = false;
  }
}

async function recoverSelected() {
  if (selected.value.length === 0) return;
  busy.value = true;
  info.value = null;
  error.value = null;
  try {
    const res = await apiRequest<{ recovered: number; cost: number }>('/api/v2/messages/recover', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mids: selected.value }),
    });
    info.value = `成功恢复 ${res.recovered} 条消息（消耗 ${res.cost} 切糕）`;
    await loadMessages('trash');
    await authStore.fetchMe();
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    busy.value = false;
  }
}

function formatTs(ts: number) {
  const d = new Date(ts * 1000);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}
</script>

<template>
  <div class="mx-auto max-w-[1220px] space-y-3">
    <div class="subtitle">
      {{ box === 'trash' ? '站内信 · 已删除消息回收站' : '站内信 · 收件箱' }}
    </div>

    <div v-if="!authStore.isLoggedIn && !loading" class="py-6">
      <div class="yellow mb-3">请登录后查收站内信与系统奖励附件。</div>
      <RouterLink to="/" class="b_button bc_black">前往首页登录</RouterLink>
    </div>

    <template v-else>
      <div class="flex flex-wrap justify-center items-center gap-2">
        <button
          type="button"
          class="b_button bc_black"
          :class="box === 'inbox' ? 'yellow b' : ''"
          @click="loadMessages('inbox')"
        >
          收件箱 (未读 {{ payload?.unreadCount ?? 0 }})
        </button>
        <button
          type="button"
          class="b_button bc_black"
          :class="box === 'trash' ? 'yellow b' : ''"
          @click="loadMessages('trash')"
        >
          回收站
        </button>
        <span class="gold ml-2">当前切糕：{{ payload?.credits2 ?? authStore.user?.credits2 ?? 0 }}</span>
      </div>

      <!-- Classic Action Bar matching messages.htm -->
      <div class="flex flex-wrap justify-center gap-2 py-1">
        <button type="button" class="b_button bc_black" @click="toggleAll">
          {{ allSelected ? '取消全选' : '全选当前页' }} ({{ selected.length }})
        </button>
        <template v-if="box === 'inbox'">
          <button
            type="button"
            class="b_button bc_black lime"
            :disabled="busy || selected.length === 0"
            @click="claimSelected"
          >
            查收并领取附件
          </button>
          <button
            type="button"
            class="b_button bc_black red"
            :disabled="busy || selected.length === 0"
            @click="deleteSelected"
          >
            移入回收站
          </button>
        </template>
        <template v-else>
          <button
            type="button"
            class="b_button bc_black yellow"
            :disabled="busy || selected.length === 0"
            @click="recoverSelected"
          >
            恢复邮件 ({{ (payload?.recoverCostPerItem ?? 100) * selected.length }} 切糕)
          </button>
          <button
            type="button"
            class="b_button bc_black red"
            :disabled="busy || selected.length === 0"
            @click="deleteSelected"
          >
            彻底删除
          </button>
        </template>
      </div>

      <div v-if="info" class="lime b">{{ info }}</div>
      <div v-if="error" class="red b">{{ error }}</div>

      <div v-if="loading" class="yellow py-6">加载信件列表中…</div>
      <div v-else-if="!payload || payload.messages.length === 0" class="grey py-6">
        {{ box === 'trash' ? '回收站空空如也。' : '收件箱中没有任何信件。' }}
      </div>

      <!-- Authentic 290px Message Boxes (style_messages.20180221.css) -->
      <div v-else class="message_line">
        <div
          v-for="msg in payload.messages"
          :key="msg.mid"
          class="message_box"
          :class="selected.includes(msg.mid) ? 'is-selected' : ''"
          @click="toggleSelect(msg.mid)"
        >
          <img
            v-if="selected.includes(msg.mid)"
            :src="assetUrl('/img/message_sl_sign.png')"
            alt="选中"
            style="position: absolute; top: 4px; right: 4px; width: 22px; height: 22px;"
          />
          <div class="message_title_bar">
            <span class="evergreen">{{ msg.title || '系统通知' }}</span>
            <span class="text-[11px]" :class="msg.read ? 'grey' : 'yellow'">
              {{ msg.read ? '已读' : '未读' }}
            </span>
          </div>
          <div class="grey text-[11px]">
            发件人：{{ msg.sender }} · {{ formatTs(msg.timestamp) }}
          </div>
          <hr class="message_hr" />
          <div class="message_cont whitespace-pre-line">{{ msg.content }}</div>
          <div v-if="msg.enclosure" class="message_encl">
            附件：{{ msg.enclosure }}
            <span class="ml-1" :class="msg.checked ? 'lime' : 'red'">
              {{ msg.checked ? '[已领取]' : '[未领取]' }}
            </span>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
