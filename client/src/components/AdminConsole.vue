<template>
  <div class="mx-auto max-w-[920px] space-y-4">
    <div class="subtitle">PHPDTS-2D 管理员控制台</div>

    <table v-if="!token || user?.role !== 'admin'" class="dts-table w-full max-w-[540px]">
      <tbody>
        <tr>
          <td class="b1">权限校验未通过</td>
        </tr>
        <tr>
          <td class="b3 py-6 space-y-3">
            <div class="red b">仅拥有管理员 (admin) 权限的账号可访问游戏管理控制台。</div>
            <div class="grey text-xs">提示：全服首个注册的账号会自动获得管理员权限，请返回首页或注册页登录。</div>
            <div>
              <button type="button" class="dts-classic-btn" @click="go('/')">&gt;&gt; 返回首页</button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>

    <template v-else>
      <div class="flex flex-wrap items-center justify-between gap-2 max-w-[880px] mx-auto">
        <div class="text-xs grey">
          当前管理员: <span class="yellow b">{{ user.displayName }}</span> ({{ user.username }})
        </div>
        <div class="flex gap-2">
          <button type="button" class="dts-classic-btn" @click="loadOverview">刷新数据</button>
          <button type="button" class="dts-classic-btn evergreen" @click="go('/')">返回大厅</button>
        </div>
      </div>

      <div v-if="statusMsg" class="evergreen b text-xs">{{ statusMsg }}</div>
      <div v-if="errorMsg" class="red b text-xs">{{ errorMsg }}</div>

      <!-- Global Notice -->
      <table class="dts-table w-full max-w-[880px]">
        <tbody>
          <tr>
            <td class="b1" colspan="2">全服站长公告与房间广播</td>
          </tr>
          <tr>
            <td class="b2" style="width: 140px;">公告内容</td>
            <td class="b3 text-left">
              <div class="flex flex-wrap gap-2">
                <input v-model="noticeText" type="text" maxlength="200" class="flex-1 min-w-[260px]" />
                <button type="button" class="dts-classic-btn evergreen" @click="saveNotice">保存并广播</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Rooms Management -->
      <table class="dts-table w-full max-w-[880px]">
        <thead>
          <tr>
            <td class="b1" colspan="5">
              <div class="flex flex-wrap items-center justify-between gap-2 px-1">
                <span>活跃房间管理与禁区调度</span>
                <div class="flex items-center gap-2 font-normal">
                  <input v-model="newRoomName" type="text" maxlength="32" placeholder="新房间名称" class="w-40" />
                  <select v-model="newRoomMode" class="bg-[#0e0e0e] border border-[#333] px-2 py-1 text-xs">
                    <option value="quick">正式快速 (10分禁·无调试)</option>
                    <option value="demo">开发者沙盒 (Demo模式)</option>
                  </select>
                  <button type="button" class="dts-classic-btn" @click="createRoom">+ 创建房间</button>
                </div>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2">房间编号 / 名称</td>
            <td class="b2">阶段 / 天气</td>
            <td class="b2">禁区</td>
            <td class="b2">存活 / 在线</td>
            <td class="b2">控制指令</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="rm in data?.rooms ?? []" :key="rm.id">
            <td class="b3 text-left">
              <span class="yellow b">{{ rm.name }}</span>
              <span class="grey ml-1">({{ rm.id }} · {{ rm.mode === 'demo' ? '沙盒Demo' : '正式快速' }})</span>
            </td>
            <td class="b3">
              <span :class="rm.phase === 'ended' ? 'red b' : 'clan'">{{ rm.restrictStage }}/{{ rm.maxRestrictStages }}禁 ({{ rm.phase }})</span>
              · {{ rm.weatherName }}
            </td>
            <td class="b3 font-mono">{{ rm.restrictedCount }}/{{ rm.totalMaps }}</td>
            <td class="b3 font-mono">{{ rm.alivePlayers }}/{{ rm.validPlayers }} ({{ rm.onlineSubscribers }}在线)</td>
            <td class="b3 space-x-1">
              <button type="button" class="dts-classic-btn yellow" :disabled="rm.phase === 'ended'" @click="advanceRoom(rm.id)">推进禁区</button>
              <button type="button" class="dts-classic-btn" @click="resetRoom(rm.id)">重置 0禁</button>
              <button type="button" class="dts-classic-btn red" :disabled="(data?.rooms.length ?? 0) <= 1" @click="deleteRoom(rm.id)">销毁</button>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Registered Users -->
      <table class="dts-table w-full max-w-[880px]">
        <thead>
          <tr>
            <td class="b1" colspan="5">注册账号权限管理 ({{ data?.users.length ?? 0 }})</td>
          </tr>
          <tr>
            <td class="b2">UID</td>
            <td class="b2">账号名</td>
            <td class="b2">显示昵称</td>
            <td class="b2">当前角色</td>
            <td class="b2">权限操作</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in data?.users ?? []" :key="u.id">
            <td class="b3 font-mono grey">#{{ u.id }}</td>
            <td class="b3 clan b">{{ u.username }}</td>
            <td class="b3">{{ u.displayName }}</td>
            <td class="b3">
              <span :class="u.role === 'admin' ? 'yellow b' : 'evergreen'">{{ u.role }}</span>
            </td>
            <td class="b3">
              <button v-if="u.role !== 'admin'" type="button" class="dts-classic-btn yellow" @click="setRole(u.id, 'admin')">设为管理员</button>
              <button v-else type="button" class="dts-classic-btn" @click="setRole(u.id, 'player')">降为玩家</button>
            </td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import {
  apiAdminAdvanceRoom,
  apiAdminDeleteRoom,
  apiAdminOverview,
  apiAdminResetRoom,
  apiAdminSetNotice,
  apiAdminSetUserRole,
  apiCreateRoom,
} from '../game/api';
import type { AdminOverview, AuthUser } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

const props = defineProps<{
  token: string;
  user: AuthUser | null;
}>();

const data = ref<AdminOverview | null>(null);
const noticeText = ref('');
const newRoomName = ref('');
const newRoomMode = ref<'quick' | 'demo'>('quick');
const statusMsg = ref('');
const errorMsg = ref('');

function go(path: AppRoutePath): void {
  navigateTo(path);
}

async function loadOverview(): Promise<void> {
  if (!props.token || props.user?.role !== 'admin') return;
  errorMsg.value = '';
  try {
    const res = await apiAdminOverview(props.token);
    data.value = res;
    noticeText.value = res.adminNotice;
  } catch (e: any) {
    errorMsg.value = e?.message || '读取后台数据失败';
  }
}

async function saveNotice(): Promise<void> {
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const res = await apiAdminSetNotice(props.token, noticeText.value);
    statusMsg.value = `公告已更新并全服广播：${res.adminNotice}`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '更新公告失败';
  }
}

async function createRoom(): Promise<void> {
  errorMsg.value = '';
  try {
    await apiCreateRoom(props.token, { name: newRoomName.value.trim(), mode: newRoomMode.value });
    newRoomName.value = '';
    statusMsg.value = `新房间已开启（${newRoomMode.value === 'demo' ? '开发者沙盒' : '正式快速'}）`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '创建房间失败';
  }
}

async function advanceRoom(id: string): Promise<void> {
  errorMsg.value = '';
  try {
    await apiAdminAdvanceRoom(props.token, id);
    statusMsg.value = `房间 ${id} 已强制推进禁区`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '推进失败';
  }
}

async function resetRoom(id: string): Promise<void> {
  errorMsg.value = '';
  try {
    await apiAdminResetRoom(props.token, id);
    statusMsg.value = `房间 ${id} 已重置回 0禁`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '重置失败';
  }
}

async function deleteRoom(id: string): Promise<void> {
  errorMsg.value = '';
  try {
    await apiAdminDeleteRoom(props.token, id);
    statusMsg.value = `房间 ${id} 已销毁`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '销毁失败';
  }
}

async function setRole(uid: number, role: 'admin' | 'player'): Promise<void> {
  errorMsg.value = '';
  try {
    await apiAdminSetUserRole(props.token, uid, role);
    statusMsg.value = `已调整用户 #${uid} 权限为 ${role}`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '调整角色失败';
  }
}

onMounted(() => {
  void loadOverview();
});
</script>
