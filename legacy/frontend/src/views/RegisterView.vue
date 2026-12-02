<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { assetUrl } from '@/api/http';
import { useAuthStore } from '@/stores/authStore';
import { useConfigStore } from '@/stores/configStore';

const authStore = useAuthStore();
const configStore = useConfigStore();
const router = useRouter();

const iconLimit = ref(20);
const submitting = ref(false);
const errorMsg = ref<string | null>(null);
const infoMsg = ref<string | null>(null);

const form = reactive({
  username: '',
  password: '',
  confirmPassword: '',
  gender: 'm' as 'm' | 'f',
  icon: 0,
  motto: '',
  killmsg: '',
  lastword: '',
});

onMounted(async () => {
  try {
    const sys = await configStore.loadSystem(1);
    if (sys.iconlimit && sys.iconlimit > 0) {
      iconLimit.value = sys.iconlimit;
    }
  } catch {
    // Fallback to default 20
  }
});

async function submitRegister() {
  errorMsg.value = null;
  infoMsg.value = null;
  if (!form.username.trim()) {
    errorMsg.value = '请输入用户名';
    return;
  }
  if (!form.password || form.password !== form.confirmPassword) {
    errorMsg.value = '两次输入的密码不一致';
    return;
  }

  submitting.value = true;
  try {
    await authStore.register({
      username: form.username.trim(),
      password: form.password,
      confirmPassword: form.confirmPassword,
      gender: form.gender,
      icon: form.icon,
      motto: form.motto,
      killmsg: form.killmsg,
      lastword: form.lastword,
    });
    infoMsg.value = '注册成功并已自动登录！';
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="mx-auto max-w-[920px] space-y-4">
    <div class="subtitle">账号注册</div>

    <div class="linen leading-relaxed">
      <div v-if="errorMsg" class="red b my-1">{{ errorMsg }}</div>
      <div v-if="infoMsg" class="lime b my-2">
        {{ infoMsg }}
        <div class="mt-2 flex justify-center gap-2">
          <button type="button" class="b_button bc_black lime" @click="router.push('/entry')">立即进入游戏</button>
          <button type="button" class="dts-classic-btn" @click="router.push('/')">返回游戏首页</button>
        </div>
      </div>
    </div>

    <div v-if="!infoMsg" class="space-y-4">
      <div class="flex flex-wrap justify-center items-start gap-6">
        <!-- Basic Data Table (userbasicdata.htm) -->
        <div>
          <div class="yellow b mb-1">基础资料</div>
          <table class="dts-table text-left">
            <tbody>
              <tr>
                <td class="b2">用户名</td>
                <td class="b3"><input v-model="form.username" type="text" size="15" maxlength="15" /></td>
                <td class="b3 grey">最长15个字符，不能有空格或特殊符号</td>
              </tr>
              <tr>
                <td class="b2">新密码</td>
                <td class="b3"><input v-model="form.password" type="password" size="15" maxlength="24" /></td>
                <td class="b3 grey">最长24个字符</td>
              </tr>
              <tr>
                <td class="b2">确认新密码</td>
                <td class="b3"><input v-model="form.confirmPassword" type="password" size="15" maxlength="24" /></td>
                <td class="b3 grey">请再次输入密码</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Advanced Data Table (usergdicon.htm + userwords.htm) -->
        <div>
          <div class="yellow b mb-1">高级资料</div>
          <table class="dts-table text-left">
            <tbody>
              <tr>
                <td class="b2">性别与头像</td>
                <td class="b3">
                  <div class="flex items-center gap-3">
                    <div>
                      <label class="mr-2 cursor-pointer">
                        <input v-model="form.gender" type="radio" value="m" class="mr-1" />男生
                      </label>
                      <label class="cursor-pointer">
                        <input v-model="form.gender" type="radio" value="f" class="mr-1" />女生
                      </label>
                      <div class="mt-2">
                        头像号：
                        <select v-model.number="form.icon">
                          <option v-for="i in iconLimit + 1" :key="i - 1" :value="i - 1">
                            {{ i - 1 === 0 ? '随机 (0)' : `头像 ${i - 1}` }}
                          </option>
                        </select>
                      </div>
                    </div>
                    <img
                      :src="assetUrl(`/img/${form.gender}_${form.icon}.gif`)"
                      alt="头像预览"
                      style="width: 140px; height: 80px; border: 1px solid #444;"
                    />
                  </div>
                </td>
              </tr>
              <tr>
                <td class="b2">口头禅</td>
                <td class="b3"><input v-model="form.motto" type="text" size="30" maxlength="30" placeholder="遇敌或存活展示" /></td>
              </tr>
              <tr>
                <td class="b2">杀人宣言</td>
                <td class="b3"><input v-model="form.killmsg" type="text" size="30" maxlength="30" placeholder="击杀对手时展示" /></td>
              </tr>
              <tr>
                <td class="b2">遗言</td>
                <td class="b3"><input v-model="form.lastword" type="text" size="30" maxlength="30" placeholder="阵亡时留下的消息" /></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="flex justify-center gap-3">
        <button type="button" class="b_button bc_black yellow" :disabled="submitting" @click="submitRegister">
          {{ submitting ? '提交中…' : '提交注册' }}
        </button>
        <button type="button" class="dts-classic-btn" @click="router.push('/')">返回首页</button>
      </div>
    </div>
  </div>
</template>
