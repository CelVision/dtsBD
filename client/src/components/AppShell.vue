<template>
  <div
    class="w-full h-full overflow-y-auto dts-shell-bg flex flex-col justify-between pb-6"
    :style="{ backgroundImage: `url('${pbBgUrl}')` }"
  >
    <div>
      <!-- Classic header.htm Title + headlink.htm Navigation Bar -->
      <header id="header">
        <div class="title">
          常 磐 大 逃 杀 · 2D
        </div>

        <nav class="headerlink" aria-label="主导航">
          <a href="/" :class="{ 'is-active': path === '/' }" @click.prevent="go('/')">
            &gt;&gt;首页
          </a>

          <a href="/entry" :class="{ 'is-active': path === '/entry' }" @click.prevent="go('/entry')">
            &gt;&gt;进入游戏
          </a>

          <a
            v-if="activeSession"
            href="/game"
            class="!text-[#98fb98] !font-bold !border !border-[#98fb98]/70 !bg-[#12261c] px-1.5"
            @click.prevent="$emit('resume-game')"
          >
            &gt;&gt;回到游戏 [{{ activeSession.roomName }} · 挂机 {{ formatAfkCountdown(activeSession.disconnectLeftSec) }}]
          </a>

          <a
            v-if="!user"
            href="/register"
            :class="{ 'is-active': path === '/register' }"
            @click.prevent="go('/register')"
          >
            &gt;&gt;账号注册
          </a>
          <a
            v-else
            href="/profile"
            :class="{ 'is-active': path === '/profile' }"
            @click.prevent="go('/profile')"
          >
            &gt;&gt;账号资料
          </a>

          <a href="/map" :class="{ 'is-active': path === '/map' }" @click.prevent="go('/map')">
            &gt;&gt;地图状态
          </a>
          <a href="/news" :class="{ 'is-active': path === '/news' }" @click.prevent="go('/news')">
            &gt;&gt;进行状况
          </a>
          <a href="/alive" :class="{ 'is-active': path === '/alive' }" @click.prevent="go('/alive')">
            &gt;&gt;当前幸存
          </a>
          <a href="/winner" :class="{ 'is-active': path === '/winner' }" @click.prevent="go('/winner')">
            &gt;&gt;历史优胜者
          </a>
          <a href="/rank" :class="{ 'is-active': path === '/rank' }" @click.prevent="go('/rank')">
            &gt;&gt;排行榜
          </a>

          <a
            v-if="user"
            href="/messages"
            :class="{ 'is-active': path === '/messages' }"
            @click.prevent="go('/messages')"
          >
            &gt;&gt;站内信
          </a>

          <div class="drop">
            <a
              href="/help/intro"
              :class="{ 'is-active': path.startsWith('/help/') }"
              @click.prevent="go('/help/intro')"
            >
              &gt;&gt;游戏帮助
            </a>
            <div class="dropdown-menu">
              <a href="/help/intro" @click.prevent="go('/help/intro')">&gt;&gt;玩法介绍 / 社团操作</a>
              <a href="/help/mix" @click.prevent="go('/help/mix')">&gt;&gt;合成表一览</a>
              <a href="/help/map" @click.prevent="go('/help/map')">&gt;&gt;地图百科与刷新</a>
              <a href="/help/npc" @click.prevent="go('/help/npc')">&gt;&gt;NPC 图鉴</a>
              <a href="/help/items" @click.prevent="go('/help/items')">&gt;&gt;道具商店图鉴</a>
              <a href="/help/calculator" @click.prevent="go('/help/calculator')">&gt;&gt;伤害计算器</a>
            </div>
          </div>

          <div class="drop">
            <a
              href="/vnworld"
              :class="{ 'is-active': path === '/vnworld' }"
              @click.prevent="go('/vnworld')"
            >
              &gt;&gt;虚拟幻境
            </a>
            <div class="dropdown-menu">
              <a href="/vnworld" @click.prevent="go('/vnworld')">&gt;&gt;空想梦境</a>
              <span class="block px-2.5 py-1 text-[11px] text-slate-400">&gt;&gt;更多剧本敬请期待</span>
            </div>
          </div>

          <a href="/record" :class="{ 'is-active': path === '/record' }" @click.prevent="go('/record')">
            &gt;&gt;回放录像
          </a>

          <a href="/admin" :class="{ 'is-active': path === '/admin' }" @click.prevent="go('/admin')">
            &gt;&gt;游戏管理
          </a>

          <a href="https://bbs.brdts.online/" target="_blank" rel="noopener">&gt;&gt;官方讨论区</a>
          <a href="https://bbs.brdts.online/?thread-2.htm" target="_blank" rel="noopener">&gt;&gt;鸣谢名单</a>
        </nav>
      </header>

      <!-- Main Route View Slot -->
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
              :src="ccBadgeUrl"
              alt="CC BY-SA 4.0"
              class="inline-block align-middle mr-2"
              style="height: 20px;"
            />
          </a>
          <span>
            Powered by DTS · PHPDTS-2D |
            Developed by <span class="yellow">无名机关</span> |
            Based on <span class="red">BRA V3.0.2</span> &amp; <span class="red">BRU V0.22</span>
          </span>
        </div>
        <div class="grey">
          部分图像资源采用了 JewelSaviorFREE 素材 | 当前前端形态：Vue 3 + PixiJS 2D 实时版
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { navigateTo, type AppRoutePath } from '../router';
import { formatAfkCountdown, type ActiveBattleSession } from '../game/session';
import type { AuthUser } from '../game/types';

const pbBgUrl = '/img/PB.gif';
const ccBadgeUrl = '/img/cc-by-sa.png';

defineProps<{
  path: AppRoutePath;
  user: AuthUser | null;
  activeSession?: ActiveBattleSession | null;
}>();

defineEmits<{
  (e: 'resume-game'): void;
}>();

function go(target: AppRoutePath): void {
  navigateTo(target);
}
</script>
