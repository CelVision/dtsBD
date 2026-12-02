<template>
  <div class="mx-auto max-w-[780px] space-y-4">
    <div class="subtitle">账号资料与档案</div>

    <table v-if="!user" class="dts-table w-full max-w-[520px]">
      <tbody>
        <tr><td class="b1">未登录通行证</td></tr>
        <tr>
          <td class="b3 py-6 space-y-3">
            <div class="grey">请先在首页登录或注册账号后查看个人资料。</div>
            <div class="flex justify-center gap-2">
              <button type="button" class="dts-classic-btn" @click="go('/')">返回登录</button>
              <button type="button" class="dts-classic-btn evergreen" @click="go('/register')">注册账号</button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>

    <template v-else>
      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="2">基本资料设置 ({{ user.username }})</td>
          </tr>
          <tr>
            <td class="b2" style="width: 140px;">账号角色</td>
            <td class="b3 text-left">
              <span :class="user.role === 'admin' ? 'yellow b' : 'evergreen b'">
                {{ user.role === 'admin' ? '管理员' : '参战者' }}
              </span>
              <span class="grey ml-3 text-xs">通行编号 #{{ user.id }}</span>
            </td>
          </tr>
          <tr>
            <td class="b2">参战显示昵称</td>
            <td class="b3 text-left">
              <input v-model="displayName" type="text" maxlength="20" class="w-56" />
            </td>
          </tr>
          <tr>
            <td class="b2">立绘头像</td>
            <td class="b3 text-left space-y-2">
              <div class="flex items-center gap-2">
                <img :src="`/img/${avatar}`" alt="avatar" class="w-12 h-12 object-cover border border-[#98fb98]" />
                <span class="evergreen">{{ avatar }}</span>
              </div>
              <div class="grid grid-cols-8 sm:grid-cols-16 gap-1 max-h-32 overflow-y-auto p-1 bg-[#0e0e0e] border border-[#333]">
                <button
                  v-for="av in avatarPool"
                  :key="av"
                  type="button"
                  @click="avatar = av"
                  class="p-0.5 border cursor-pointer bg-[#111]"
                  :class="avatar === av ? 'border-[#98fb98]' : 'border-[#333] opacity-75 hover:opacity-100'"
                >
                  <img :src="`/img/${av}`" :alt="av" class="w-full aspect-square object-cover" />
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="msg || err">
            <td class="b3" colspan="2">
              <span v-if="msg" class="lime">{{ msg }}</span>
              <span v-if="err" class="red">{{ err }}</span>
            </td>
          </tr>
          <tr>
            <td class="b3 text-center" colspan="2" style="padding: 10px;">
              <div class="flex justify-center gap-2">
                <button type="button" class="dts-classic-btn evergreen b" :disabled="busy" @click="saveProfile">
                  {{ busy ? '保存中…' : '保存个人资料' }}
                </button>
                <button type="button" class="dts-classic-btn" @click="go('/entry')">前往整备入场</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Placeholder Section Framework for Achievements & Career Stats -->
      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="4">生涯战绩与成就图鉴（框架预留 · 后续接入统计明细）</td>
          </tr>
          <tr>
            <td class="b2">累计出战</td>
            <td class="b3 grey">- 局</td>
            <td class="b2">历史优胜</td>
            <td class="b3 grey">- 次</td>
          </tr>
          <tr>
            <td class="b2">已解锁成就</td>
            <td class="b3 grey" colspan="3">成就展示模块即将开放</td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- UI Style Preference Switch -->
    <table class="dts-table w-full">
      <tbody>
        <tr>
          <td class="b1" colspan="2">界面偏好设置（本地浏览器生效）</td>
        </tr>
        <tr>
          <td class="b2" style="width: 140px;">界面视觉风格</td>
          <td class="b3 text-left space-y-2">
            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ '!border-[#98fb98] !text-[#98fb98] b': uiTheme === 'classic' }"
                @click="setUiTheme('classic')"
              >
                {{ uiTheme === 'classic' ? '✓ ' : '' }}经典旧版界面（默认）
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ '!border-[#98fb98] !text-[#98fb98] b': uiTheme === 'neo' }"
                @click="setUiTheme('neo')"
              >
                {{ uiTheme === 'neo' ? '✓ ' : '' }}新版战术终端界面（实验性）
              </button>
            </div>
            <div class="grey text-xs leading-relaxed">
              默认推荐使用经典旧版界面；新版战术终端目前处于实验性调整期（Edge 等宽屏下战场排版仍在进行专项调优），可在此随时自由切换。
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { apiUpdateProfile } from '../game/api';
import { setUiTheme, uiTheme } from '../game/uiTheme';
import type { AuthUser } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

const props = defineProps<{
  token: string;
  user: AuthUser | null;
}>();

const emit = defineEmits<{
  (e: 'auth-success', token: string, user: AuthUser): void;
}>();

const avatarPool: string[] = [
  ...Array.from({ length: 16 }, (_, i) => `f_${i}.gif`),
  ...Array.from({ length: 16 }, (_, i) => `m_${i}.gif`),
];

const displayName = ref(props.user?.displayName || '');
const avatar = ref(props.user?.avatar || 'f_0.gif');
const busy = ref(false);
const msg = ref('');
const err = ref('');

watch(
  () => props.user,
  (u) => {
    if (u) {
      displayName.value = u.displayName;
      avatar.value = u.avatar;
    }
  },
);

function go(path: AppRoutePath): void {
  navigateTo(path);
}

async function saveProfile(): Promise<void> {
  if (!props.token) return;
  msg.value = '';
  err.value = '';
  busy.value = true;
  try {
    const res = await apiUpdateProfile(props.token, {
      displayName: displayName.value.trim(),
      avatar: avatar.value,
    });
    emit('auth-success', props.token, res.user);
    msg.value = '资料更新成功';
  } catch (e: any) {
    err.value = e?.message || '更新失败';
  } finally {
    busy.value = false;
  }
}
</script>
