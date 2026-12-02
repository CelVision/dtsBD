<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { RouterLink } from 'vue-router';
import type { GameEntryEnterPayload, GameEntryShowPayload } from '@contracts';
import { apiRequest, assetUrl, legacyUrl } from '@/api/http';
import { useAuthStore } from '@/stores/authStore';

const authStore = useAuthStore();
const loading = ref(true);
const submitting = ref(false);
const errorMsg = ref<string | null>(null);
const entryState = ref<GameEntryShowPayload | null>(null);
const enteredResult = ref<GameEntryEnterPayload | null>(null);

const form = reactive({
  gender: 'm' as 'm' | 'f',
  icon: 0,
  nick: 0,
  club: 0,
  motto: '',
  killMessage: '',
  lastWord: '',
});

const BLOCK_MESSAGES: Record<string, string> = {
  no_start: '当前回合尚未开始，请等待倒计时结束后再入场！',
  valid_stop: '本局已经停止激活，请等待下一回合！',
  player_limit: '本局激活玩家人数已达上限！',
};

const selectedNickDesc = computed(() => {
  const list = entryState.value?.nickList ?? [];
  const found = list.find((n) => n.id === form.nick);
  return found?.desc || '选择一个有趣的头衔，部分头衔存在特殊的入场效果。';
});

const normalClubOptions = computed(() => (entryState.value?.normalGiftList ?? []).filter((c) => c.id !== 0));

function stepIcon(delta: number) {
  const list = entryState.value?.icons ?? [];
  if (list.length === 0) return;
  const idx = list.indexOf(form.icon);
  const nextIdx = (idx === -1 ? 0 : idx + delta + list.length) % list.length;
  form.icon = list[nextIdx] ?? 0;
}

function resetFormDefaults() {
  if (!entryState.value) return;
  form.gender = entryState.value.gender;
  form.icon = entryState.value.icon;
  form.nick = entryState.value.nick;
  form.club = 0;
  form.motto = entryState.value.motto;
  form.killMessage = entryState.value.killMessage;
  form.lastWord = entryState.value.lastWord;
}

async function loadEntryForm() {
  loading.value = true;
  errorMsg.value = null;
  await authStore.ensureSession();
  if (!authStore.isLoggedIn) {
    loading.value = false;
    return;
  }
  try {
    const data = await apiRequest<GameEntryShowPayload>('/api/v2/game/entry');
    entryState.value = data;
    resetFormDefaults();
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadEntryForm());

async function submitEntry() {
  submitting.value = true;
  errorMsg.value = null;
  try {
    const res = await apiRequest<GameEntryEnterPayload>('/api/v2/game/entry', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(form),
    });
    enteredResult.value = res;
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="mx-auto max-w-[920px] space-y-4 pb-8 px-2">
    <div class="subtitle">入场手续 · 参展者身份登记</div>

    <div v-if="loading" class="yellow py-8">正在校验入场资格…</div>

    <div v-else-if="!authStore.isLoggedIn" class="py-8 space-y-3">
      <div class="yellow b">请先在首页登录或注册账号后再进入战场。</div>
      <RouterLink to="/" class="b_button bc_black lime">返回首页登录</RouterLink>
    </div>

    <div v-else-if="errorMsg && !entryState" class="red py-8">{{ errorMsg }}</div>

    <!-- ValidOver Summary Card (validover.htm) -->
    <template v-else-if="enteredResult">
      <div class="subtitle2">入场完毕！正在接入虚拟幻境……</div>

      <div class="max-w-[740px] mx-auto bg-black/55 border border-[#2a4d3d] p-4 flex flex-col sm:flex-row items-center gap-4 text-left">
        <img
          :src="assetUrl('/img/story_0.gif')"
          alt="staff"
          class="border border-[#444] shrink-0"
          style="width: 190px; height: auto;"
        />
        <div class="linen leading-relaxed space-y-1">
          <div>
            “<span class="yellow b">{{ enteredResult.name }}</span>，对吧？正在为您创建虚拟身份……”
          </div>
          <div>“创建完成！您可以凭这个身份参加我们的特别活动了。”</div>
          <div class="evergreen">“会场入口就在前面。动漫祭的开幕仪式就要开始了，请您尽快入场。”</div>
        </div>
      </div>

      <table class="dts-table mx-auto text-left" style="width: 100%; max-width: 740px;">
        <tbody>
          <tr>
            <td class="b1 text-left" colspan="5">
              <span class="yellow">{{ enteredResult.nick }}</span>
              <span class="white ml-1.5">{{ enteredResult.name }}</span>
              <span class="linen ml-2">({{ enteredResult.sub }})</span>
            </td>
          </tr>
          <tr>
            <td rowspan="5" class="b3 text-center" style="width: 165px;">
              <img
                :src="assetUrl('/img/' + enteredResult.avatar)"
                alt="avatar"
                class="mx-auto border border-[#444]"
                style="width: 140px; height: 80px;"
              />
            </td>
            <td class="b2" style="width: 90px;">内定称号</td>
            <td class="b3 yellow b" colspan="3">
              {{ enteredResult.club === 0 ? '无（已保留至游戏内选择）' : enteredResult.gift }}
            </td>
          </tr>
          <tr>
            <td class="b2">生命力</td>
            <td class="b3 clan">{{ enteredResult.nowHp }} / {{ enteredResult.maxHp }}</td>
            <td class="b2" style="width: 90px;">体力</td>
            <td class="b3 clan">{{ enteredResult.nowMp }} / {{ enteredResult.maxMp }}</td>
          </tr>
          <tr>
            <td class="b2">攻击力</td>
            <td class="b3 yellow">{{ enteredResult.attack }}</td>
            <td class="b2">防御力</td>
            <td class="b3 yellow">{{ enteredResult.defense }}</td>
          </tr>
          <tr>
            <td class="b2">初始武器</td>
            <td class="b3 lime" colspan="3">{{ enteredResult.weapon || '拳头' }}</td>
          </tr>
          <tr>
            <td class="b2">初始补给</td>
            <td class="b3 linen" colspan="3">
              {{ enteredResult.randomItem1 }}、{{ enteredResult.randomItem2 }}
            </td>
          </tr>
        </tbody>
      </table>

      <div class="py-3 flex flex-wrap justify-center gap-3 items-center">
        <RouterLink to="/game" class="b_button bc_black lime b" style="font-size: 14px; padding: 8px 26px;">
          &gt;&gt; 立即进入战场
        </RouterLink>
        <a :href="legacyUrl(enteredResult.gameUrl)" class="dts-classic-btn grey">
          切换传统页 (game.php)
        </a>
      </div>
    </template>

    <!-- Balanced Entry Form (valid.htm = usergdicon + userwords side-by-side) -->
    <template v-else-if="entryState">
      <div v-if="entryState.alreadyInGame" class="py-6 space-y-3 bg-black/55 border border-[#2a4d3d] max-w-[600px] mx-auto">
        <div class="lime b text-[14px]">您已经在本局游戏中激活了角色！</div>
        <div class="flex justify-center gap-3 items-center">
          <RouterLink to="/game" class="b_button bc_black yellow b" style="padding: 8px 22px;">
            &gt;&gt; 继续当前战场
          </RouterLink>
          <a :href="legacyUrl(entryState.gameUrl)" class="dts-classic-btn grey">
            传统页 (game.php)
          </a>
        </div>
      </div>

      <div v-else-if="!entryState.canEnter" class="py-6 space-y-3 bg-black/55 border border-[#552222] max-w-[600px] mx-auto">
        <div class="red b">
          {{ BLOCK_MESSAGES[entryState.blockReason || ''] || `暂无法入场：${entryState.blockReason}` }}
        </div>
        <RouterLink to="/" class="dts-classic-btn">返回大厅查看状态</RouterLink>
      </div>

      <template v-else>
        <!-- Briefing Banner -->
        <div class="bg-black/60 border border-[#2a4d3d] p-4 flex flex-col md:flex-row items-center gap-5 text-left">
          <img
            :src="assetUrl('/img/story_0.gif')"
            alt="story_0"
            class="border border-[#444] shrink-0"
            style="width: 240px; height: auto;"
          />
          <div class="flex-1 space-y-2 leading-relaxed">
            <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[#2b4d3e] pb-1.5">
              <span class="evergreen b text-[13px]">工作人员「亮亮」 · 接入引导</span>
              <span class="clan text-[12px]">
                第 {{ entryState.gamenum }} 回合 · 参展名额 {{ entryState.validnum }} / {{ entryState.validlimit }}
              </span>
            </div>
            <div class="linen text-[12px] space-y-1">
              <div>“欢迎参加本次ACFUN动漫祭。我是工作人员「亮亮」。”</div>
              <div>“本次活动将采用全息神经接入系统进行，请参展者如实填写身份资料以便领取神经接入装置。”</div>
            </div>
          </div>
        </div>

        <!-- Two-Column Registration Form Grid -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4 items-stretch text-left">
          <!-- Left Column: Identity & Avatar (usergdicon.htm) -->
          <table class="dts-table w-full text-left m-0">
            <tbody>
              <tr>
                <td class="b1" colspan="2">一、参展者形象与头衔</td>
              </tr>
              <tr>
                <td class="b2" style="width: 96px;">帐号名称</td>
                <td class="b3 yellow b">{{ entryState.name }}</td>
              </tr>
              <tr>
                <td class="b2">性别设定</td>
                <td class="b3">
                  <div class="flex items-center gap-4">
                    <label class="cursor-pointer inline-flex items-center gap-1.5">
                      <input v-model="form.gender" type="radio" value="m" />
                      <span :class="form.gender === 'm' ? 'clan b' : 'linen'">男生</span>
                    </label>
                    <label class="cursor-pointer inline-flex items-center gap-1.5">
                      <input v-model="form.gender" type="radio" value="f" />
                      <span :class="form.gender === 'f' ? 'lightpink b' : 'linen'">女生</span>
                    </label>
                  </div>
                </td>
              </tr>
              <tr>
                <td class="b2">头像编号</td>
                <td class="b3">
                  <div class="flex flex-col sm:flex-row items-center gap-3 py-1">
                    <div class="border border-[#555] p-1 bg-black/60 shrink-0 text-center">
                      <img
                        :src="assetUrl(`/img/${form.gender}_${form.icon}.gif`)"
                        alt="avatar"
                        style="width: 140px; height: 80px;"
                      />
                      <div class="grey text-[11px] mt-1">
                        {{ form.icon === 0 ? '0 · 入场随机分配' : `编号 #${form.icon}` }}
                      </div>
                    </div>
                    <div class="flex-1 w-full space-y-2">
                      <select v-model.number="form.icon" class="w-full">
                        <option v-for="i in entryState.icons" :key="i" :value="i">
                          {{ i === 0 ? '0 - 随机分配头像' : `头像 #${i}` }}
                        </option>
                      </select>
                      <div class="flex gap-1.5">
                        <button type="button" class="dts-classic-btn flex-1" @click="stepIcon(-1)">◀ 上一个</button>
                        <button type="button" class="dts-classic-btn flex-1" @click="stepIcon(1)">下一个 ▶</button>
                      </div>
                    </div>
                  </div>
                </td>
              </tr>
              <tr>
                <td class="b2">佩戴头衔</td>
                <td class="b3 space-y-1.5">
                  <select v-model.number="form.nick" class="w-full">
                    <option v-for="n in entryState.nickList" :key="n.id" :value="n.id">
                      {{ n.title }}
                    </option>
                  </select>
                  <div class="text-[11px] evergreen bg-black/45 border border-[#2a4538] p-2 leading-relaxed">
                    {{ selectedNickDesc }}
                  </div>
                </td>
              </tr>
            </tbody>
          </table>

          <!-- Right Column: Club & Battle Words (userwords.htm) -->
          <table class="dts-table w-full text-left m-0">
            <tbody>
              <tr>
                <td class="b1" colspan="2">二、社团称号与战场宣言</td>
              </tr>
              <tr>
                <td class="b2" style="width: 96px;">内定称号</td>
                <td class="b3 space-y-1.5">
                  <select v-model.number="form.club" class="w-full">
                    <option :value="0">暂时先不选（无 · 进游戏后再选）</option>
                    <option :value="-1">随机内定称号（入场时随机抽取）</option>
                    <optgroup label="普通称号">
                      <option v-for="c in normalClubOptions" :key="c.id" :value="c.id">
                        {{ c.title }}
                      </option>
                    </optgroup>
                    <optgroup label="特殊称号 (本期可用)">
                      <option v-for="c in entryState.specialGiftList" :key="c.id" :value="c.id">
                        {{ c.title }}
                      </option>
                    </optgroup>
                  </select>
                  <div class="text-[11px] leading-snug" :class="form.club === 0 ? 'evergreen' : 'grey'">
                    <template v-if="form.club === 0">
                      进入游戏后仍可在主面板「内定称号」下拉框选择本期可选称号，或通过 <span class="lime">称号卡</span> 变更。
                    </template>
                    <template v-else-if="form.club === -1">
                      提交入场时将随机为你抽取一个内定称号，并立即应用对应的初始属性与技能。
                    </template>
                    <template v-else>
                      已直接选定内定称号；若想入场后再斟酌，可切回「暂时先不选」。
                    </template>
                  </div>
                </td>
              </tr>
              <tr>
                <td class="b2">口头禅</td>
                <td class="b3 space-y-1">
                  <input v-model="form.motto" type="text" class="w-full" maxlength="30" placeholder="遭遇战或行动时的开场白…" />
                  <div class="text-[11px] grey">战斗遭遇时对对手展示，最多 30 字</div>
                </td>
              </tr>
              <tr>
                <td class="b2">杀人宣言</td>
                <td class="b3 space-y-1">
                  <input v-model="form.killMessage" type="text" class="w-full" maxlength="30" placeholder="击杀其他参赛者时的宣告…" />
                  <div class="text-[11px] grey">击败对手并广播全服进行状况时显示，最多 30 字</div>
                </td>
              </tr>
              <tr>
                <td class="b2">遗言</td>
                <td class="b3 space-y-1">
                  <input v-model="form.lastWord" type="text" class="w-full" maxlength="30" placeholder="临终前的最后一句话…" />
                  <div class="text-[11px] grey">阵亡时留于进行状况与墓碑档案，最多 30 字</div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="errorMsg" class="red b bg-black/75 border border-[#662222] p-2">
          {{ errorMsg }}
        </div>

        <!-- Centered Submission Footer -->
        <div class="flex flex-wrap justify-center items-center gap-3 pt-1">
          <button
            type="button"
            class="b_button bc_black lime b"
            style="font-size: 14px; padding: 8px 30px;"
            :disabled="submitting"
            @click="submitEntry"
          >
            {{ submitting ? '神经接入中…' : '>> 提交并进入游戏' }}
          </button>
          <button type="button" class="dts-classic-btn" :disabled="submitting" @click="resetFormDefaults">
            重置默认设置
          </button>
        </div>
      </template>
    </template>
  </div>
</template>
