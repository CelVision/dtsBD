<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue';
import { RouterLink, useRoute } from 'vue-router';
import type { TitlesPayload, UserProfilePayload } from '@contracts';
import { apiRequest, assetUrl } from '@/api/http';
import { useAuthStore } from '@/stores/authStore';
import { useConfigStore } from '@/stores/configStore';

const route = useRoute();
const authStore = useAuthStore();
const configStore = useConfigStore();

const loading = ref(true);
const error = ref<string | null>(null);
const data = ref<UserProfilePayload | null>(null);
const titlesMap = ref<Record<string, string>>({});

const achTab = ref<'normal' | 'diary'>('normal');
const showEdit = ref(false);
const saving = ref(false);
const editNotice = ref<string | null>(null);
const dailyBusy = ref(false);

const editForm = reactive({
  gender: 'm' as 'm' | 'f',
  icon: 0,
  nick: '0',
  motto: '',
  killmsg: '',
  lastword: '',
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
});

async function loadProfile() {
  loading.value = true;
  error.value = null;
  editNotice.value = null;
  await authStore.ensureSession();

  const targetUser = route.params.username ? String(route.params.username) : '';
  if (!targetUser && !authStore.isLoggedIn) {
    loading.value = false;
    data.value = null;
    return;
  }

  try {
    const url = targetUser
      ? `/api/v2/user/profile?username=${encodeURIComponent(targetUser)}`
      : '/api/v2/user/profile';
    const [res, titlesRes]: [UserProfilePayload, TitlesPayload | null] = await Promise.all([
      apiRequest<UserProfilePayload>(url),
      configStore.loadTitles().catch(() => null),
    ]);
    if (titlesRes) {
      const m: Record<string, string> = {};
      for (const t of titlesRes.titles) {
        m[String(t.id)] = t.name;
      }
      titlesMap.value = m;
    }
    data.value = res;
    editForm.gender = res.profile.gender === 'f' ? 'f' : 'm';
    editForm.icon = res.profile.icon;
    editForm.nick = String(res.profile.nick ?? '0');
    editForm.motto = res.profile.motto;
    editForm.killmsg = res.profile.killmsg;
    editForm.lastword = res.profile.lastword;
    editForm.oldPassword = '';
    editForm.newPassword = '';
    editForm.confirmPassword = '';
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

async function saveProfile() {
  saving.value = true;
  editNotice.value = null;
  try {
    const res = await apiRequest<{ passwordChanged: boolean; profile: UserProfilePayload['profile'] }>(
      '/api/v2/user/profile',
      {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          gender: editForm.gender,
          icon: editForm.icon,
          nick: editForm.nick,
          motto: editForm.motto,
          killmsg: editForm.killmsg,
          lastword: editForm.lastword,
          oldPassword: editForm.oldPassword || undefined,
          newPassword: editForm.newPassword || undefined,
          confirmPassword: editForm.confirmPassword || undefined,
        }),
      }
    );
    editNotice.value = res.passwordChanged ? '资料与密码更新成功！' : '个人资料保存成功！';
    await authStore.fetchMe();
    await loadProfile();
  } catch (err) {
    editNotice.value = `更新失败：${err instanceof Error ? err.message : String(err)}`;
  } finally {
    saving.value = false;
  }
}

async function refreshDaily() {
  dailyBusy.value = true;
  try {
    const res = await apiRequest<{ achievements: UserProfilePayload['achievements'] }>('/api/v2/user/daily/refresh', {
      method: 'POST',
    });
    if (data.value && res.achievements) {
      data.value.achievements = res.achievements;
    }
  } catch (err) {
    editNotice.value = err instanceof Error ? err.message : String(err);
  } finally {
    dailyBusy.value = false;
  }
}

function formatResetTime(ts: number) {
  const d = new Date(ts * 1000);
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${String(d.getHours()).padStart(2, '0')}时${String(d.getMinutes()).padStart(2, '0')}分`;
}

function chunkTriples<T>(items: T[]): T[][] {
  const rows: T[][] = [];
  for (let i = 0; i < items.length; i += 3) {
    rows.push(items.slice(i, i + 3));
  }
  return rows;
}

onMounted(() => void loadProfile());
watch(() => route.params.username, () => void loadProfile());
</script>

<template>
  <div class="mx-auto max-w-[1140px] space-y-4">
    <div class="subtitle">玩家档案 · 成就与累计记录</div>

    <div v-if="loading" class="yellow py-6">载入玩家资料中…</div>
    <div v-else-if="!data && !error" class="py-6">
      <div class="yellow mb-3">请先登录后查看您的个人资料与成就进度。</div>
      <RouterLink to="/" class="b_button bc_black">前往首页登录</RouterLink>
    </div>
    <div v-else-if="error" class="red py-6">加载失败：{{ error }}</div>

    <template v-else-if="data">
      <!-- Basic Profile Summary Card (user_profile.htm) -->
      <table class="dts-table mx-auto text-left" style="width: 780px;">
        <tbody>
          <tr>
            <td class="b1" colspan="4">
              <div class="flex items-center justify-between px-1">
                <span>
                  <span class="clan">[{{ data.profile.nickLabel || data.profile.nick }}]</span>
                  <span class="yellow ml-1">{{ data.profile.username }}</span>
                  <span class="grey ml-2">(UID: {{ data.profile.uid }})</span>
                </span>
                <button
                  v-if="data.isSelf"
                  type="button"
                  class="dts-classic-btn"
                  @click="showEdit = !showEdit"
                >
                  {{ showEdit ? '收起资料修改' : '修改密码 / 头像 / 宣言' }}
                </button>
              </div>
            </td>
          </tr>
          <tr>
            <td rowspan="5" class="b3 text-center" style="width: 156px;">
              <img
                :src="assetUrl(`/img/${data.profile.gender === 'f' ? 'f' : 'm'}_${data.profile.icon}.gif`)"
                :alt="data.profile.username"
                style="width: 140px; height: 80px; margin: 0 auto;"
              />
            </td>
            <td class="b2" style="width: 96px;">总积分 / 切糕</td>
            <td class="b3">
              <span class="clan b">{{ data.profile.credits }}</span> 积分 ·
              <span class="gold b">{{ data.profile.credits2 }}</span> 切糕
            </td>
            <td class="b3">
              胜场 <span class="lime">{{ data.profile.wingames }}</span> / {{ data.profile.validgames }}
              ({{ data.profile.winrate }}%)
            </td>
          </tr>
          <tr>
            <td class="b2">性别</td>
            <td class="b3" colspan="2">{{ data.profile.gender === 'f' ? '女生 (f)' : '男生 (m)' }}</td>
          </tr>
          <tr>
            <td class="b2">口头禅</td>
            <td class="b3 linen" colspan="2">{{ data.profile.motto || '暂无设定' }}</td>
          </tr>
          <tr>
            <td class="b2">杀人宣言</td>
            <td class="b3 yellow" colspan="2">{{ data.profile.killmsg || '暂无设定' }}</td>
          </tr>
          <tr>
            <td class="b2">遗言</td>
            <td class="b3 grey" colspan="2">{{ data.profile.lastword || '暂无设定' }}</td>
          </tr>
        </tbody>
      </table>

      <div v-if="editNotice" class="yellow b">{{ editNotice }}</div>

      <!-- Self Account Edit Panel matching user.htm -->
      <table v-if="showEdit && data.isSelf" class="dts-table mx-auto text-left" style="width: 780px;">
        <tbody>
          <tr><td class="b1" colspan="2">编辑个人账户设置</td></tr>
          <tr>
            <td class="b2" style="width: 130px;">性别与头像</td>
            <td class="b3">
              <label class="mr-3"><input v-model="editForm.gender" type="radio" value="m" class="mr-1" />男生</label>
              <label class="mr-4"><input v-model="editForm.gender" type="radio" value="f" class="mr-1" />女生</label>
              头像编号：
              <select v-model.number="editForm.icon">
                <option v-for="i in 21" :key="i - 1" :value="i - 1">{{ i - 1 }}</option>
              </select>
              <img
                :src="assetUrl(`/img/${editForm.gender}_${editForm.icon}.gif`)"
                alt=""
                class="inline-block ml-3 align-middle"
                style="width: 70px; height: 40px; border: 1px solid #444;"
              />
            </td>
          </tr>
          <tr>
            <td class="b2">当前佩戴头衔</td>
            <td class="b3">
              <select v-model="editForm.nick">
                <option v-for="nid in data.profile.nicksrev?.nicks ?? [0]" :key="String(nid)" :value="String(nid)">
                  {{ titlesMap[String(nid)] ? `${titlesMap[String(nid)]} (#${nid})` : `头衔 ID #${nid}` }}
                </option>
              </select>
            </td>
          </tr>
          <tr>
            <td class="b2">口头禅 / 宣言</td>
            <td class="b3 space-y-1">
              <div>口头禅：<input v-model="editForm.motto" size="30" maxlength="30" /></div>
              <div>杀人宣言：<input v-model="editForm.killmsg" size="30" maxlength="30" /></div>
              <div>遗言：<input v-model="editForm.lastword" size="30" maxlength="30" /></div>
            </td>
          </tr>
          <tr>
            <td class="b2">修改密码 (留空不改)</td>
            <td class="b3 space-y-1">
              <div>原密码：<input v-model="editForm.oldPassword" type="password" size="20" /></div>
              <div>新密码：<input v-model="editForm.newPassword" type="password" size="20" /></div>
              <div>确认密码：<input v-model="editForm.confirmPassword" type="password" size="20" /></div>
            </td>
          </tr>
          <tr>
            <td class="b3 text-center" colspan="2" style="padding: 8px;">
              <button type="button" class="b_button bc_black lime" :disabled="saving" @click="saveProfile">
                {{ saving ? '保存中…' : '保存修改' }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Classic Achievements Switcher matching user_profile.htm -->
      <div v-if="data.achievements" class="space-y-4">
        <div>
          <button
            type="button"
            class="b_button bc_black yellow b"
            @click="achTab = achTab === 'normal' ? 'diary' : 'normal'"
          >
            {{ achTab === 'normal' ? '查看累计游戏记录 (合成日记)' : '查看成就完成情况' }}
          </button>
        </div>

        <div
          v-for="cat in (achTab === 'normal' ? data.achievements.normal : data.achievements.diary)"
          :key="cat.id"
          class="space-y-2"
        >
          <div class="subtitle2">{{ cat.name }}</div>
          <div class="grey text-[12px] max-w-[820px] mx-auto whitespace-pre-line">{{ cat.desc }}</div>

          <div v-if="cat.id === 'daily' && data.isSelf" class="my-1">
            <span v-if="data.achievements.dailyResetAt > 0" class="yellow">
              下次可刷新每日挑战时间：{{ formatResetTime(data.achievements.dailyResetAt) }}
            </span>
            <button
              v-else-if="data.achievements.dailyCanRefresh"
              type="button"
              class="b_button bc_black lime"
              :disabled="dailyBusy"
              @click="refreshDaily"
            >
              {{ dailyBusy ? '抽取中…' : '抽取 / 刷新今日每日挑战 (3项)' }}
            </button>
          </div>

          <div v-if="cat.items.length === 0" class="grey py-2">暂无可展示条目。</div>

          <!-- 3-Column .ach_box Grid matching user_profile.htm -->
          <table v-else class="mx-auto border-separate" style="border-spacing: 6px;">
            <tbody>
              <tr v-for="(triple, rIdx) in chunkTriples(cat.items)" :key="rIdx">
                <td v-for="ach in triple" :key="ach.id" class="ach_box">
                  <div class="flex items-start gap-2">
                    <img
                      :src="assetUrl('/img/' + ach.iconImg)"
                      alt=""
                      style="width: 48px; height: 48px; flex-shrink: 0; border: 1px solid #333;"
                    />
                    <div class="ach_cont flex-1">
                      <div>
                        <span class="ach_title b">{{ ach.title }}</span>
                        <span
                          class="ml-1"
                          :class="
                            ach.status === 'done'
                              ? 'lime'
                              : ach.status === 'in_progress'
                                ? 'clan'
                                : 'red'
                          "
                        >
                          {{ ach.statusLabel }}
                        </span>
                      </div>
                      <div class="yellow text-[11px]">{{ ach.progressText }}</div>
                      <div class="evergreen text-[11px]">奖励：{{ ach.rewardText }}</div>
                      <div class="linen text-[11px] mt-0.5 whitespace-pre-line">{{ ach.description }}</div>
                    </div>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>
