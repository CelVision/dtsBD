<template>
  <!-- ====================================================================
       NEO MODE: Sticky Frosted Tactical Topbar + Tokiwa Noir Shell
       ==================================================================== -->
  <div
    v-if="isNeoUi"
    class="w-full h-full overflow-y-auto neo-shell-bg flex flex-col justify-between pb-6"
    :style="{ backgroundImage: `url('${pbBgUrl}')` }"
  >
    <div>
      <header class="neo-topbar">
        <div class="max-w-[1280px] mx-auto px-3 md:px-5 py-2.5 flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
          <!-- Brand Emblem -->
          <a
            href="/"
            class="flex items-center gap-2.5 group shrink-0"
            @click.prevent="go('/')"
          >
            <div class="w-8 h-8 rounded-xs border border-teal-300/60 bg-teal-950/60 flex items-center justify-center shadow-[0_0_12px_rgba(94,234,212,0.2)] group-hover:border-teal-200 transition-colors">
              <span class="text-teal-300 font-black text-sm tracking-tighter">常</span>
            </div>
            <div class="leading-tight">
              <div class="text-[15px] font-extrabold tracking-wide text-slate-100 group-hover:text-teal-200 transition-colors">
                常磐大逃杀 <span class="text-teal-300 font-mono text-xs">2D</span>
              </div>
              <div class="neo-eyebrow text-[9px] text-teal-300/75">TOKIWA // TACTICAL ARENA</div>
            </div>
          </a>

          <!-- Navigation Links -->
          <nav class="flex flex-wrap items-center gap-1 text-[12px]" aria-label="主导航">
            <a
              href="/"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/')"
            >首页</a>

            <a
              href="/entry"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/entry' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/entry')"
            >进入游戏</a>

            <a
              v-if="!user"
              href="/register"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/register' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/register')"
            >注册</a>
            <a
              v-else
              href="/profile"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/profile' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/profile')"
            >账号资料</a>

            <a
              href="/map"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/map' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/map')"
            >地图状态</a>

            <a
              href="/news"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/news' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/news')"
            >进行状况</a>

            <a
              href="/alive"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/alive' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/alive')"
            >幸存者</a>

            <a
              href="/winner"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/winner' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/winner')"
            >历史优胜</a>

            <a
              href="/rank"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/rank' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/rank')"
            >排行榜</a>

            <a
              v-if="user"
              href="/messages"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/messages' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/messages')"
            >站内信</a>

            <div class="drop">
              <a
                href="/help/intro"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xs font-medium transition-colors"
                :class="path.startsWith('/help/') ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
                @click.prevent="go('/help/intro')"
              >游戏帮助 <span class="text-[10px] opacity-70">▾</span></a>
              <div class="dropdown-menu">
                <a href="/help/intro" @click.prevent="go('/help/intro')">玩法介绍 / 社团操作</a>
                <a href="/help/mix" @click.prevent="go('/help/mix')">合成表一览</a>
                <a href="/help/map" @click.prevent="go('/help/map')">地图百科与刷新</a>
                <a href="/help/npc" @click.prevent="go('/help/npc')">NPC 图鉴</a>
                <a href="/help/items" @click.prevent="go('/help/items')">道具商店图鉴</a>
                <a href="/help/calculator" @click.prevent="go('/help/calculator')">伤害计算器</a>
              </div>
            </div>

            <div class="drop">
              <a
                href="/vnworld"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xs font-medium transition-colors"
                :class="path === '/vnworld' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
                @click.prevent="go('/vnworld')"
              >虚拟幻境 <span class="text-[10px] opacity-70">▾</span></a>
              <div class="dropdown-menu">
                <a href="/vnworld" @click.prevent="go('/vnworld')">空想梦境</a>
                <span class="block px-2.5 py-1.5 text-[11px] text-slate-400">更多剧本敬请期待</span>
              </div>
            </div>

            <a
              href="/record"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/record' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/record')"
            >录像</a>

            <a
              href="/admin"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/admin' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/admin')"
            >管理</a>

            <a
              v-if="user?.role === 'admin'"
              href="/dev"
              class="px-2.5 py-1 rounded-xs font-medium transition-colors"
              :class="path === '/dev' ? 'bg-amber-500/20 text-amber-200 border border-amber-400/50' : 'text-amber-300/90 hover:text-amber-200 hover:bg-white/5'"
              @click.prevent="go('/dev')"
            >开发工坊</a>

            <div class="drop">
              <a
                href="https://bbs.brdts.online/"
                target="_blank"
                rel="noopener"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xs font-medium text-slate-400 hover:text-teal-200 hover:bg-white/5 transition-colors"
              >社区 <span class="text-[10px] opacity-70">▾</span></a>
              <div class="dropdown-menu">
                <a href="https://bbs.brdts.online/" target="_blank" rel="noopener">官方讨论区 ↗</a>
                <a href="https://bbs.brdts.online/?thread-2.htm" target="_blank" rel="noopener">鸣谢名单 ↗</a>
              </div>
            </div>
          </nav>

          <!-- Right Controls: AFK Resume Pill + UI Theme Switcher -->
          <div class="flex items-center gap-2 shrink-0">
            <button
              v-if="activeSession"
              type="button"
              class="px-2.5 py-1 rounded-xs border border-emerald-400/75 bg-emerald-950/75 text-[#98fb98] text-xs font-bold flex items-center gap-1.5 hover:bg-emerald-900/70 transition-colors cursor-pointer"
              @click="$emit('resume-game')"
            >
              <span class="w-2 h-2 rounded-full bg-[#98fb98] animate-pulse"></span>
              <span>回到游戏</span>
              <span class="font-mono text-amber-200">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</span>
            </button>

            <div
              class="inline-flex items-center p-0.5 rounded-xs border border-teal-400/30 bg-[#070b13]/90 text-[11px]"
              title="切换界面风格（可随时切回旧版经典布局）"
            >
              <button
                type="button"
                class="px-2 py-0.5 rounded-xs font-bold transition-colors cursor-pointer bg-teal-500/25 text-teal-200 border border-teal-400/45"
                @click="setUiTheme('neo')"
              >新版UI</button>
              <button
                type="button"
                class="px-2 py-0.5 rounded-xs text-slate-400 hover:text-slate-100 transition-colors cursor-pointer"
                @click="setUiTheme('classic')"
              >经典</button>
            </div>
          </div>
        </div>
      </header>

      <main class="w-full max-w-[1200px] mx-auto px-3 md:px-5 pt-5 pb-4">
        <slot />
      </main>
    </div>

    <footer class="mt-8 pt-4 text-center text-[12px] text-slate-400 border-t border-teal-500/15 max-w-[1140px] w-full mx-auto px-4">
      <div class="flex flex-col items-center gap-1.5 leading-relaxed">
        <div>
          <a href="https://creativecommons.org/licenses/by-sa/4.0/" target="_blank" rel="noopener">
            <img
              :src="ccBadgeUrl"
              alt="CC BY-SA 4.0"
              class="inline-block align-middle mr-2 opacity-90"
              style="height: 20px;"
            />
          </a>
          <span>
            Powered by DTS · PHPDTS-2D |
            Developed by <span class="text-amber-300 font-medium">无名机关</span> |
            Based on <span class="text-rose-300">BRA V3.0.2</span> &amp; <span class="text-rose-300">BRU V0.22</span>
          </span>
        </div>
        <div class="text-slate-500 text-[11px]">
          部分图像资源采用了 JewelSaviorFREE 素材 | 当前前端：Vue 3 + PixiJS 2D 实时版 · 常磐战术终端 UI
        </div>
      </div>
    </footer>
  </div>

  <!-- ====================================================================
       CLASSIC MODE: Preserved Original PHPDTS Portal Layout & Nav Bar
       ==================================================================== -->
  <div
    v-else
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

          <a
            v-if="user?.role === 'admin'"
            href="/dev"
            class="text-amber-300"
            :class="{ 'is-active': path === '/dev' }"
            @click.prevent="go('/dev')"
          >
            &gt;&gt;开发工坊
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
import { isNeoUi, setUiTheme } from '../game/uiTheme';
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
