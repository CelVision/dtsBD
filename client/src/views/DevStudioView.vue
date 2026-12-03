<template>
  <div class="space-y-4">
    <div v-if="!token || user?.role !== 'admin'" class="max-w-xl mx-auto mt-12 rounded-2xl border border-rose-500/40 bg-slate-900/85 p-6 text-center space-y-4">
      <div class="text-lg font-bold text-rose-300">仅限管理员访问</div>
      <p class="text-sm text-slate-300">当前账号未登录或不是管理员（admin），无法打开开发者编辑器。</p>
      <button
        class="px-4 py-2 rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 font-bold text-sm"
        @click="navigateTo('/')"
      >
        返回游戏大厅
      </button>
    </div>

    <div v-else class="space-y-4">
      <!-- Studio Header -->
      <div class="rounded-2xl border border-slate-700/60 bg-slate-900/80 p-4 flex flex-wrap items-center justify-between gap-3">
        <div>
          <div class="flex items-center gap-2.5">
            <h1 class="text-xl font-extrabold text-amber-300 tracking-tight">开发者工作台 (Dev Studio)</h1>
            <span class="px-2 py-0.5 rounded-full text-[11px] bg-emerald-500/15 text-emerald-300 border border-emerald-500/35">
              热重载已就绪
            </span>
          </div>
          <p class="text-xs text-slate-400 mt-1">
            直连服务端配置持久化接口：实时编辑地图建筑与布景、分层掉落/宝箱价值重分配、NPC 模板及物品目录。
          </p>
        </div>

        <div class="flex items-center gap-2 text-xs">
          <button
            class="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-600/60"
            @click="navigateTo('/admin')"
          >
            管理后台 (/admin)
          </button>
          <button
            class="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-600/60"
            @click="navigateTo('/')"
          >
            返回大厅
          </button>
        </div>
      </div>

      <!-- Studio Tabs -->
      <div class="flex flex-wrap gap-2">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          class="px-4 py-2 rounded-xl text-xs font-bold border transition"
          :class="activeTab === tab.id
            ? 'bg-amber-500 text-slate-950 border-amber-400 shadow'
            : 'bg-slate-900/80 text-slate-300 border-slate-700/70 hover:border-slate-500'"
          @click="selectTab(tab.id)"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Tab Content -->
      <DevMapEditor v-if="activeTab === 'maps'" :token="token" />
      <DevLootEditor v-else-if="activeTab === 'loot'" :token="token" />
      <DevNpcEditor v-else-if="activeTab === 'npcs'" :token="token" />
      <DevItemEditor v-else-if="activeTab === 'items'" :token="token" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import DevItemEditor from '../components/dev/DevItemEditor.vue';
import DevLootEditor from '../components/dev/DevLootEditor.vue';
import DevMapEditor from '../components/dev/DevMapEditor.vue';
import DevNpcEditor from '../components/dev/DevNpcEditor.vue';
import type { AuthUser } from '../game/types';
import { navigateTo } from '../router';

defineProps<{
  token: string;
  user: AuthUser | null;
}>();

type DevTab = 'maps' | 'loot' | 'npcs' | 'items';

const tabs: Array<{ id: DevTab; label: string }> = [
  { id: 'maps', label: '地图建筑与布景编辑器' },
  { id: 'loot', label: '掉落物与价值重分配' },
  { id: 'npcs', label: 'NPC 模板与分图刷新' },
  { id: 'items', label: '物品模板目录编辑器' },
];

const activeTab = ref<DevTab>('maps');

function selectTab(id: DevTab) {
  activeTab.value = id;
  try {
    sessionStorage.setItem('dts2d_dev_tab', id);
  } catch {
    // ignore storage errors
  }
}

onMounted(() => {
  try {
    const saved = sessionStorage.getItem('dts2d_dev_tab');
    if (saved === 'maps' || saved === 'loot' || saved === 'npcs' || saved === 'items') {
      activeTab.value = saved;
    }
  } catch {
    // ignore
  }
});
</script>
