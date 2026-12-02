<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import type { ClubSkillsPayload, HelpIntroPayload, SystemMetaPayload, TitlesPayload } from '@contracts';
import { assetUrl } from '@/api/http';
import { useConfigStore } from '@/stores/configStore';

const router = useRouter();
const store = useConfigStore();
const loading = ref(true);
const error = ref<string | null>(null);
const tab = ref<'intro' | 'clubs' | 'titles'>('intro');

const sys = ref<SystemMetaPayload | null>(null);
const clubsData = ref<ClubSkillsPayload | null>(null);
const titlesData = ref<TitlesPayload | null>(null);
const helpIntro = ref<HelpIntroPayload | null>(null);
const introRootRef = ref<HTMLElement | null>(null);
const activeSkillDialogCid = ref<string | null>(null);

async function loadData() {
  loading.value = true;
  error.value = null;
  try {
    const [s, cs, ti, hi] = await Promise.all([
      store.loadSystem(store.cfg),
      store.loadClubSkills(store.cfg),
      store.loadTitles(),
      store.loadHelpIntro(store.cfg),
    ]);
    sys.value = s;
    clubsData.value = cs;
    titlesData.value = ti;
    helpIntro.value = hi;
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadData());
watch(() => store.cfg, () => void loadData());

const normalizedIntroHtml = computed(() => {
  const html = helpIntro.value?.bodyHtml ?? '';
  if (!html) return '';
  return html
    .replace(/src=(["'])(?:\.\/)?(img\/[^"']+)\1/gi, (_m, q: string, path: string) => {
      return `src=${q}${assetUrl('/' + path)}${q}`;
    })
    .replace(/<a\b([^>]*href=(["'])https?:\/\/[^"']+\2[^>]*)>/gi, '<a$1 target="_blank" rel="noopener noreferrer">');
});

function scrollToSection(id: string) {
  const root = introRootRef.value;
  if (!root || !id) return;
  const decoded = (() => {
    try {
      return decodeURIComponent(id);
    } catch {
      return id;
    }
  })();
  const anchors = root.querySelectorAll('a[name]');
  for (const el of anchors) {
    if (el.getAttribute('name') === decoded) {
      el.scrollIntoView({ behavior: 'smooth', block: 'start' });
      return;
    }
  }
}

function handleIntroClick(ev: MouseEvent) {
  const target = ev.target as HTMLElement | null;
  if (!target) return;

  const skillTrigger = target.closest<HTMLElement>('[data-skill-dialog]');
  if (skillTrigger) {
    ev.preventDefault();
    const rawId = skillTrigger.getAttribute('data-skill-dialog') ?? '';
    const match = rawId.match(/skillhelp-c(\d+)/i);
    if (match?.[1]) {
      activeSkillDialogCid.value = match[1];
    }
    return;
  }

  const navEl = target.closest<HTMLElement>('[data-nav]');
  if (navEl) {
    const dest = navEl.getAttribute('data-nav');
    if (dest) {
      ev.preventDefault();
      void router.push(dest);
      return;
    }
  }

  const anchor = target.closest<HTMLAnchorElement>('a[href^="#"]');
  if (anchor) {
    const href = anchor.getAttribute('href') ?? '';
    if (href.startsWith('#/') || href === '#') {
      return;
    }
    ev.preventDefault();
    scrollToSection(href.slice(1));
  }
}

const activeDialogClub = computed(() => {
  const cid = activeSkillDialogCid.value;
  if (!cid || !clubsData.value) return null;
  return {
    cid,
    label: clubsData.value.clubs[cid] || `称号 #${cid}`,
    skillIds: clubsData.value.clubSkills[cid] ?? [],
  };
});

const clubEntries = computed(() => {
  if (!clubsData.value) return [];
  return Object.entries(clubsData.value.clubs)
    .filter(([, label]) => Boolean(label))
    .map(([cid, label]) => ({
      cid,
      label,
      skillIds: clubsData.value?.clubSkills[cid] ?? [],
    }));
});
</script>

<template>
  <div class="mx-auto max-w-[1040px] space-y-4 pb-8 px-2">
    <div class="subtitle">玩法介绍 · 游戏帮助百科</div>

    <div class="flex flex-wrap justify-center gap-2 items-center">
      <button
        type="button"
        class="dts-classic-btn"
        :class="tab === 'intro' ? 'yellow b' : ''"
        @click="tab = 'intro'"
      >
        完整玩法介绍
      </button>
      <button
        type="button"
        class="dts-classic-btn"
        :class="tab === 'clubs' ? 'yellow b' : ''"
        @click="tab = 'clubs'"
      >
        内定称号与社团技能 ({{ clubEntries.length }})
      </button>
      <button
        type="button"
        class="dts-classic-btn"
        :class="tab === 'titles' ? 'yellow b' : ''"
        @click="tab = 'titles'"
      >
        玩家头衔档案 ({{ titlesData?.count ?? 0 }})
      </button>
      <span class="grey text-[11px] ml-2">
        当前规则：{{ store.cfg === 2 ? '快速模式 (cfg=2)' : '常规模式 (cfg=1)' }}
      </span>
    </div>

    <div v-if="loading" class="yellow py-8">载入完整游戏百科中…</div>
    <div v-else-if="error" class="red py-8">加载失败：{{ error }}</div>

    <!-- Full help_intro.htm Document -->
    <template v-else-if="tab === 'intro'">
      <div v-if="helpIntro && helpIntro.toc.length > 0" class="bg-black/60 border border-[#2a4d3d] p-2.5 text-left">
        <div class="evergreen b text-[11px] mb-1.5">快速章节跳转 ({{ helpIntro.toc.length }})：</div>
        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="item in helpIntro.toc"
            :key="item.id"
            type="button"
            class="dts-classic-btn text-[11px]"
            @click="scrollToSection(item.id)"
          >
            {{ item.title }}
          </button>
        </div>
      </div>

      <div
        v-if="normalizedIntroHtml"
        ref="introRootRef"
        class="dts-help-intro"
        @click="handleIntroClick"
        v-html="normalizedIntroHtml"
      ></div>
      <div v-else class="grey py-8">暂未获取到玩法介绍内容。</div>
    </template>

    <!-- Clubs & ClubSkills -->
    <template v-else-if="tab === 'clubs'">
      <div class="space-y-3">
        <table v-for="club in clubEntries" :key="club.cid" class="dts-table w-full text-left">
          <tbody>
            <tr>
              <td class="b1 text-left" colspan="2">
                <span class="yellow">[称号 #{{ club.cid }}]</span>
                <span class="white ml-1">{{ club.label }}</span>
              </td>
            </tr>
            <tr v-if="club.skillIds.length === 0">
              <td class="b3 grey" colspan="2">无专属预设技能或动态学习称号（如随机应变/代码战士）。</td>
            </tr>
            <tr v-for="skId in club.skillIds" :key="skId">
              <td class="b2" style="width: 190px;">
                <div class="lime">{{ clubsData?.skills[skId]?.name || skId }}</div>
                <div class="grey text-[11px]">{{ skId }}</div>
              </td>
              <td class="b3">
                <div class="linen">{{ clubsData?.skills[skId]?.desc || '无描述' }}</div>
                <div v-if="clubsData?.skills[skId]?.bdesc" class="yellow mt-1">
                  {{ clubsData?.skills[skId]?.bdesc }}
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Player Titles -->
    <template v-else>
      <table class="dts-table w-full text-left">
        <thead>
          <tr>
            <td class="b1" style="width: 60px;">ID</td>
            <td class="b1" style="width: 160px;">头衔名称</td>
            <td class="b1">获得说明与效果</td>
            <td class="b1" style="width: 240px;">入场加成字段</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in titlesData?.titles ?? []" :key="String(t.id)">
            <td class="b2">{{ t.id }}</td>
            <td class="b3"><span :class="t.className || 'yellow'">{{ t.name }}</span></td>
            <td class="b3">{{ t.desc || '-' }}</td>
            <td class="b3 clan text-[11px]">
              {{ t.valid ? JSON.stringify(t.valid) : '无额外入场修改' }}
            </td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- Inline Skillhelp Modal (replaces showModalDialog($('skillhelp-c*'))) -->
    <div
      v-if="activeDialogClub"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4"
      @click.self="activeSkillDialogCid = null"
    >
      <table
        class="dts-table text-left"
        style="width: 620px; max-width: 96vw; max-height: 82vh; display: block; overflow-y: auto; background: rgba(17, 17, 17, 0.96);"
      >
        <tbody>
          <tr>
            <td class="b1" colspan="2">
              <div class="flex justify-between items-center px-1">
                <span>「{{ activeDialogClub.label }}」称号技能列表</span>
                <button type="button" class="dts-classic-btn" @click="activeSkillDialogCid = null">关闭</button>
              </div>
            </td>
          </tr>
          <tr v-if="activeDialogClub.skillIds.length === 0">
            <td class="b3 grey text-center py-6" colspan="2">该称号暂无预设技能。</td>
          </tr>
          <tr v-for="skId in activeDialogClub.skillIds" :key="skId">
            <td class="b2" style="width: 160px;">
              <div class="lime">{{ clubsData?.skills[skId]?.name || skId }}</div>
              <div class="grey text-[11px]">{{ skId }}</div>
            </td>
            <td class="b3">
              <div class="linen">{{ clubsData?.skills[skId]?.desc || '无描述' }}</div>
              <div v-if="clubsData?.skills[skId]?.bdesc" class="yellow mt-1">
                {{ clubsData?.skills[skId]?.bdesc }}
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
