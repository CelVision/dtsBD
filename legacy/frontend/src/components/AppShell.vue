<script setup lang="ts">
import { onMounted, ref, watch } from 'vue';
import { RouterLink, useRoute } from 'vue-router';
import type { LobbyStatePayload, SystemMetaPayload } from '@contracts';
import { apiRequest, assetUrl, legacyUrl } from '@/api/http';
import { useAuthStore } from '@/stores/authStore';
import { useConfigStore } from '@/stores/configStore';

const route = useRoute();
const authStore = useAuthStore();
const configStore = useConfigStore();

const systemMeta = ref<SystemMetaPayload | null>(null);
const lobbyMeta = ref<LobbyStatePayload | null>(null);

async function refreshShellMeta() {
  await authStore.ensureSession();
  try {
    const [sys, lobby] = await Promise.all([
      configStore.loadSystem(configStore.cfg),
      apiRequest<LobbyStatePayload>('/api/v2/lobby/state').catch(() => null),
    ]);
    systemMeta.value = sys;
    lobbyMeta.value = lobby;
  } catch {
    // Keep shell interactive even if backend stats call fails transiently
  }
}

function toggleMode(mode: 1 | 2) {
  configStore.setCfg(mode);
  configStore.loadSystem(mode).then((s) => {
    systemMeta.value = s;
  }).catch(() => undefined);
}

onMounted(() => {
  void refreshShellMeta();
});

watch([() => authStore.user?.uid, () => route.path], () => {
  apiRequest<LobbyStatePayload>('/api/v2/lobby/state')
    .then((lobby) => {
      lobbyMeta.value = lobby;
    })
    .catch(() => undefined);
});
</script>

<template>
  <div
    class="min-h-screen flex flex-col justify-between pb-6"
    :style="{
      backgroundImage: `url(${assetUrl('/img/PB.gif')})`,
      backgroundPosition: '50% 50%',
      backgroundAttachment: 'fixed',
      backgroundRepeat: 'no-repeat',
    }"
  >
    <div>
      <!-- Classic header.htm Title -->
      <header id="header">
        <div class="title">
          {{ systemMeta?.gametitle || 'ACFUN 大 逃 杀' }}
        </div>

        <!-- Classic headlink.htm Navigation Bar -->
        <nav class="headerlink" aria-label="主导航">
          <RouterLink to="/">&gt;&gt;首页</RouterLink>

          <RouterLink
            v-if="authStore.isLoggedIn && lobbyMeta?.inActiveGame"
            to="/game"
          >&gt;&gt;进入游戏</RouterLink>
          <RouterLink v-else to="/entry">&gt;&gt;进入游戏</RouterLink>

          <RouterLink v-if="!authStore.isLoggedIn" to="/register">&gt;&gt;账号注册</RouterLink>
          <RouterLink v-if="authStore.isLoggedIn" to="/profile">&gt;&gt;账号资料</RouterLink>

          <RouterLink to="/map">&gt;&gt;地图状态</RouterLink>
          <RouterLink to="/news">&gt;&gt;进行状况</RouterLink>
          <RouterLink to="/alive">&gt;&gt;当前幸存</RouterLink>
          <RouterLink to="/winner">&gt;&gt;历史优胜者</RouterLink>
          <RouterLink to="/rank">&gt;&gt;排行榜</RouterLink>

          <a :href="legacyUrl('/record.php')" target="_blank" rel="noopener">&gt;&gt;回放录像</a>

          <RouterLink v-if="authStore.isLoggedIn" to="/messages">
            &gt;&gt;站内信
            <span v-if="(lobbyMeta?.unreadMessages ?? 0) > 0" class="yellow b">
              (NEW! {{ lobbyMeta?.unreadMessages }})
            </span>
          </RouterLink>

          <div class="drop">
            <RouterLink to="/help/intro">&gt;&gt;游戏帮助</RouterLink>
            <div class="dropdown-menu">
              <RouterLink to="/help/intro">游戏帮助 / 社团头衔</RouterLink>
              <RouterLink to="/help/npc">NPC 一览</RouterLink>
              <RouterLink to="/help/map">地图与刷新</RouterLink>
              <RouterLink to="/help/mix">合成公式与套装</RouterLink>
              <RouterLink to="/help/items">道具商店图鉴</RouterLink>
              <RouterLink to="/help/calculator">伤害计算器</RouterLink>
              <hr style="border: 0; border-top: 1px solid #6b3b8c; margin: 4px 0;">
              <button type="button" @click="toggleMode(configStore.cfg === 1 ? 2 : 1)">
                图鉴模式: {{ configStore.cfg === 1 ? '常规 (cfg=1)' : '快速 (cfg=2)' }} [切换]
              </button>
            </div>
          </div>

          <div class="drop">
            <a :href="legacyUrl('/vnworld.php')">&gt;&gt;虚拟幻境</a>
            <div class="dropdown-menu">
              <a :href="legacyUrl('/vnworld.php')">进入虚拟幻境(传统页)</a>
              <a :href="legacyUrl('/index.php')">切换经典 HTML 版</a>
            </div>
          </div>

          <a :href="legacyUrl('/admin.php')">&gt;&gt;游戏管理</a>
          <a href="https://bbs.brdts.online/" target="_blank" rel="noopener" title="官方论坛">&gt;&gt;官方讨论区</a>
          <a href="https://bbs.brdts.online/?thread-2.htm" target="_blank" rel="noopener">&gt;&gt;鸣谢名单</a>
        </nav>
      </header>

      <!-- Main View Content -->
      <main class="px-2 md:px-4 mt-1">
        <slot />
      </main>
    </div>

    <!-- Classic footer.htm -->
    <footer class="mt-8 pt-3 text-center text-[12px] text-[#bbb]">
      <hr class="mx-auto mb-3 border-0 border-t border-[#444]" style="width: 82%; max-width: 960px;">
      <div class="flex flex-col items-center gap-1 leading-relaxed">
        <div>
          <a href="https://creativecommons.org/licenses/by-sa/4.0/" target="_blank" rel="noopener">
            <img
              :src="assetUrl('/img/cc-by-sa.png')"
              alt="CC BY-SA 4.0"
              class="inline-block align-middle mr-2"
              style="height: 20px;"
            >
          </a>
          <span>
            Powered by DTS {{ systemMeta?.gameVersion || 'GE1302' }} |
            Developed by <span class="yellow">无名机关</span> |
            Based on <span class="red">BRA V3.0.2</span> &amp; <span class="red">BRU V0.22</span>
          </span>
        </div>
        <div class="grey">
          头像素材来源：JewelSaviorFREE | 当前前端形态：Vue 3 SPA + PHPDTS REST v2
        </div>
      </div>
    </footer>
  </div>
</template>
