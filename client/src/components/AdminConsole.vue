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
        <div class="flex flex-wrap gap-2">
          <button type="button" class="dts-classic-btn" @click="loadOverview">刷新数据</button>
          <button type="button" class="dts-classic-btn yellow" @click="openDevStudio('map')">进入开发者工坊 (/dev)</button>
          <button type="button" class="dts-classic-btn evergreen" @click="go('/')">返回大厅</button>
        </div>
      </div>

      <!-- Developer Studio Quick Portal -->
      <table class="dts-table w-full max-w-[880px]">
        <tbody>
          <tr>
            <td class="b1" colspan="2">开发者工坊快捷入口 (Developer Studio · /api/dev/*)</td>
          </tr>
          <tr>
            <td class="b2" style="width: 140px;">可视化编辑模块</td>
            <td class="b3 text-left text-xs space-y-1.5">
              <div class="flex flex-wrap gap-2">
                <button type="button" class="dts-classic-btn evergreen" @click="openDevStudio('map')">🗺 地图建筑与布景编辑器</button>
                <button type="button" class="dts-classic-btn yellow" @click="openDevStudio('loot')">📦 掉落物/箱子配置与价值重分配</button>
                <button type="button" class="dts-classic-btn clan" @click="openDevStudio('npc')">👤 NPC 模板增删改</button>
                <button type="button" class="dts-classic-btn" @click="openDevStudio('item')">🗡 物品图鉴模板增删改</button>
              </div>
              <div class="grey">支持直接编辑保存至 server/data/*.json 并自动执行严格完整性校验与服务热重载（失败自动回滚）。</div>
            </td>
          </tr>
        </tbody>
      </table>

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
                    <option value="demo">练习训练房</option>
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
              <span class="grey ml-1">({{ rm.id }} · {{ rm.mode === 'demo' ? '练习训练房' : '快速模式' }})</span>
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

      <!-- Central Item Catalog Diagnostics & Admin Toolbox -->
      <table class="dts-table w-full max-w-[880px]">
        <tbody>
          <tr>
            <td class="b1" colspan="2">
              <div class="flex flex-wrap items-center justify-between gap-2 px-1">
                <span>中央物品图鉴运维工具（Admin Only · {{ catalogHealth?.templateCount ?? 0 }} 个原型）</span>
                <div class="flex flex-wrap gap-2 font-normal">
                  <button type="button" class="dts-classic-btn" @click="validateCatalog">Dry-Run 校验</button>
                  <button type="button" class="dts-classic-btn yellow" @click="reloadCatalog">安全热重载图鉴</button>
                </div>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2" style="width: 140px;">健康诊断</td>
            <td class="b3 text-left text-xs space-y-1">
              <div v-if="catalogHealth" class="flex flex-wrap gap-2 items-center">
                <span v-for="(cnt, cat) in catalogHealth.categoryCounts" :key="cat" class="px-1.5 py-0.5 bg-[#12161f] border border-[#333] font-mono">
                  {{ cat }}: <b class="evergreen">{{ cnt }}</b>
                </span>
              </div>
              <div v-if="catalogHealth" class="grey">
                悬空引用: <b :class="(catalogHealth.unresolvedRefs?.length ?? 0) > 0 ? 'red' : 'evergreen'">{{ catalogHealth.unresolvedRefs?.length ?? 0 }}</b>
                · 废弃仍在用: <b :class="(catalogHealth.deprecatedStillUsed?.length ?? 0) > 0 ? 'red' : 'evergreen'">{{ catalogHealth.deprecatedStillUsed?.length ?? 0 }}</b>
                · 遗留未定义配方材料: <span class="text-amber-300 font-mono">{{ catalogHealth.unresolvedIngredients?.length ?? 0 }}</span>
                · 孤立未引用: <span class="font-mono">{{ catalogHealth.unusedTemplates?.length ?? 0 }}</span>
              </div>
              <div v-if="catalogStatusMsg" class="evergreen b">{{ catalogStatusMsg }}</div>
            </td>
          </tr>
          <tr>
            <td class="b2">沙盒/房间直发道具</td>
            <td class="b3 text-left text-xs space-y-2">
              <div class="flex flex-wrap items-center gap-2">
                <select v-model="grantRoomId" class="bg-[#0e0e0e] border border-[#333] px-2 py-1 text-xs" @change="loadRoomActors">
                  <option v-for="rm in data?.rooms ?? []" :key="rm.id" :value="rm.id">
                    {{ rm.name }} ({{ rm.id }} · {{ rm.mode }})
                  </option>
                </select>
                <select v-model.number="grantActorId" class="bg-[#0e0e0e] border border-[#333] px-2 py-1 text-xs min-w-[160px]">
                  <option :value="0">默认首位在线玩家</option>
                  <option v-for="act in roomActors" :key="act.actorId" :value="act.actorId">
                    #{{ act.actorId }} {{ act.name }} ({{ act.mapName || `图${act.mapId}` }})
                  </option>
                </select>
                <button type="button" class="dts-classic-btn" @click="loadRoomActors">刷新玩家</button>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <input v-model="grantTemplateId" type="text" placeholder="templateId（可从下方搜索栏点选填入）" class="w-64 font-mono" />
                <input v-model="grantEffectStr" type="number" placeholder="效(可选)" class="w-24 font-mono" />
                <input v-model="grantStackStr" type="number" placeholder="耐/发(可选)" class="w-28 font-mono" />
                <label v-if="selectedGrantRoom?.mode !== 'demo'" class="inline-flex items-center gap-1 text-amber-300 cursor-pointer">
                  <input v-model="grantAllowQuick" type="checkbox" /> 确认注入正式快速房
                </label>
                <button type="button" class="dts-classic-btn evergreen" @click="grantItem">直接发放道具</button>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2">图鉴检索与反查</td>
            <td class="b3 text-left text-xs space-y-2">
              <div class="flex flex-wrap items-center gap-2">
                <input
                  v-model="catQuery"
                  type="text"
                  placeholder="搜索 templateId / 物品名 / kind / behaviorId"
                  class="flex-1 min-w-[220px]"
                  @keyup.enter="searchCatalog(0)"
                />
                <select v-model="catFilter" class="bg-[#0e0e0e] border border-[#333] px-2 py-1 text-xs" @change="searchCatalog(0)">
                  <option value="">全部类别</option>
                  <option value="weapons">武器 (weapons)</option>
                  <option value="armor">防具 (armor)</option>
                  <option value="accessories">饰品/歌卡 (accessories)</option>
                  <option value="consumables">消耗/药剂 (consumables)</option>
                  <option value="ammo_traps">弹药/陷阱 (ammo_traps)</option>
                  <option value="special_materials">特殊/材料 (special_materials)</option>
                </select>
                <button type="button" class="dts-classic-btn" @click="searchCatalog(0)">检索图鉴</button>
                <span class="grey font-mono">共 {{ catTotal }} 条</span>
              </div>

              <div class="max-h-72 overflow-y-auto border border-[#2c3342] bg-[#0b0e14]">
                <table class="w-full text-left border-collapse">
                  <thead class="bg-[#121822] text-slate-300 sticky top-0">
                    <tr>
                      <th class="p-1.5 border-b border-[#2c3342]">templateId</th>
                      <th class="p-1.5 border-b border-[#2c3342]">名称</th>
                      <th class="p-1.5 border-b border-[#2c3342]">类别/行为</th>
                      <th class="p-1.5 border-b border-[#2c3342]">效/耐</th>
                      <th class="p-1.5 border-b border-[#2c3342]">引用</th>
                      <th class="p-1.5 border-b border-[#2c3342]">操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="entry in catItems" :key="entry.template.templateId" class="hover:bg-[#171e2c] border-b border-[#1c2330]">
                      <td class="p-1.5 font-mono text-cyan-300">{{ entry.template.templateId }}</td>
                      <td class="p-1.5 font-bold text-slate-100">{{ entry.template.name }}</td>
                      <td class="p-1.5 font-mono text-amber-200">{{ entry.template.kind }} · {{ entry.template.behaviorId }}</td>
                      <td class="p-1.5 font-mono">{{ entry.template.effect }}/{{ entry.template.stack }}</td>
                      <td class="p-1.5 font-mono grey">{{ entry.whereUsedCount }} 处</td>
                      <td class="p-1.5 space-x-1 whitespace-nowrap">
                        <button type="button" class="dts-classic-btn" @click="inspectEntry = inspectEntry?.template.templateId === entry.template.templateId ? null : entry">详情</button>
                        <button type="button" class="dts-classic-btn evergreen" @click="pickTemplateForGrant(entry.template)">发包</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <div v-if="catTotal > 30" class="flex items-center justify-between text-xs grey">
                <button type="button" class="dts-classic-btn" :disabled="catOffset <= 0" @click="searchCatalog(Math.max(0, catOffset - 30))">上一页</button>
                <span class="font-mono">显示 {{ catOffset + 1 }} ~ {{ Math.min(catTotal, catOffset + catItems.length) }} / {{ catTotal }}</span>
                <button type="button" class="dts-classic-btn" :disabled="catOffset + catItems.length >= catTotal" @click="searchCatalog(catOffset + 30)">下一页</button>
              </div>

              <div v-if="inspectEntry" class="p-2.5 bg-[#0e131b] border border-[#3a4559] space-y-1.5 text-xs">
                <div class="flex items-center justify-between">
                  <b class="text-cyan-300 font-mono">{{ inspectEntry.template.templateId }} — {{ inspectEntry.template.name }}</b>
                  <button type="button" class="dts-classic-btn" @click="inspectEntry = null">收起</button>
                </div>
                <div class="text-slate-300 font-mono break-all">
                  kind={{ inspectEntry.template.kind }} · flags={{ JSON.stringify(inspectEntry.template.flags ?? []) }} · meta={{ JSON.stringify(inspectEntry.template.meta ?? '') }} · params={{ JSON.stringify(inspectEntry.template.params ?? null) }}
                </div>
                <div v-if="inspectEntry.whereUsed?.length" class="space-y-0.5 max-h-28 overflow-y-auto">
                  <div class="text-slate-400">引用溯源 (Where Used · {{ inspectEntry.whereUsedCount }} 处)：</div>
                  <div v-for="(wu, wi) in inspectEntry.whereUsed" :key="wi" class="font-mono text-[11px] text-emerald-300">
                    · {{ wu.source }} <span v-if="wu.detail" class="grey">({{ wu.detail }})</span>
                  </div>
                </div>
                <div v-else class="grey">暂无静态引用（可能为开局/动态生成原型）。</div>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import {
  apiAdminAdvanceRoom,
  apiAdminCatalogHealth,
  apiAdminCatalogItems,
  apiAdminCatalogReload,
  apiAdminCatalogValidate,
  apiAdminDeleteRoom,
  apiAdminOverview,
  apiAdminResetRoom,
  apiAdminRoomActors,
  apiAdminRoomGrantItem,
  apiAdminSetNotice,
  apiAdminSetUserRole,
  apiCreateRoom,
} from '../game/api';
import type { AdminCatalogItemEntry, AdminOverview, AuthUser, CatalogHealthReport, ItemTemplate } from '../game/types';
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

const catalogHealth = ref<CatalogHealthReport | null>(null);
const catalogStatusMsg = ref('');
const catQuery = ref('');
const catFilter = ref('');
const catItems = ref<AdminCatalogItemEntry[]>([]);
const catTotal = ref(0);
const catOffset = ref(0);
const inspectEntry = ref<AdminCatalogItemEntry | null>(null);

const grantRoomId = ref('room-1');
const grantActorId = ref(0);
const grantTemplateId = ref('');
const grantEffectStr = ref('');
const grantStackStr = ref('');
const grantAllowQuick = ref(false);
const roomActors = ref<Array<{ actorId: number; userId: number; name: string; alive: boolean; mapId: number; mapName: string }>>([]);

const selectedGrantRoom = computed(() => (data.value?.rooms ?? []).find((r) => r.id === grantRoomId.value) ?? null);

function go(path: AppRoutePath): void {
  navigateTo(path);
}

function openDevStudio(tab: 'map' | 'loot' | 'npc' | 'item'): void {
  try {
    sessionStorage.setItem('dts2d_dev_tab', tab);
  } catch {
    // ignore storage restriction
  }
  navigateTo('/dev');
}

async function loadOverview(): Promise<void> {
  if (!props.token || props.user?.role !== 'admin') return;
  errorMsg.value = '';
  try {
    const res = await apiAdminOverview(props.token);
    data.value = res;
    noticeText.value = res.adminNotice;
    if (res.rooms.length && !res.rooms.some((r) => r.id === grantRoomId.value)) {
      grantRoomId.value = res.rooms[0].id;
    }
    await Promise.all([loadCatalogHealth(), loadRoomActors()]);
  } catch (e: any) {
    errorMsg.value = e?.message || '读取后台数据失败';
  }
}

async function loadCatalogHealth(): Promise<void> {
  if (!props.token || props.user?.role !== 'admin') return;
  try {
    const res = await apiAdminCatalogHealth(props.token);
    catalogHealth.value = res.health;
  } catch {
    // Silent if unavailable
  }
}

async function searchCatalog(offset = 0): Promise<void> {
  if (!props.token || props.user?.role !== 'admin') return;
  errorMsg.value = '';
  try {
    const res = await apiAdminCatalogItems(props.token, {
      q: catQuery.value.trim(),
      category: catFilter.value,
      limit: 30,
      offset,
    });
    catItems.value = res.items;
    catTotal.value = res.total;
    catOffset.value = res.offset;
  } catch (e: any) {
    errorMsg.value = e?.message || '检索图鉴失败';
  }
}

async function validateCatalog(): Promise<void> {
  errorMsg.value = '';
  catalogStatusMsg.value = '';
  try {
    const res = await apiAdminCatalogValidate(props.token);
    if (res.ok) {
      if (res.health) catalogHealth.value = res.health;
      catalogStatusMsg.value = `Dry-Run 校验通过：共 ${res.health?.templateCount ?? 0} 个原型，0 悬空引用。`;
    } else {
      errorMsg.value = `图鉴校验失败：${res.error || '未知错误'}`;
    }
  } catch (e: any) {
    errorMsg.value = e?.message || '校验请求失败';
  }
}

async function reloadCatalog(): Promise<void> {
  errorMsg.value = '';
  catalogStatusMsg.value = '';
  try {
    const res = await apiAdminCatalogReload(props.token);
    catalogHealth.value = res.health;
    catalogStatusMsg.value = `图鉴已安全热重载（共 ${res.health.templateCount} 个原型），新开或重置房间后立即生效。`;
    await searchCatalog(catOffset.value);
  } catch (e: any) {
    errorMsg.value = e?.message || '热重载失败';
  }
}

async function loadRoomActors(): Promise<void> {
  if (!props.token || props.user?.role !== 'admin' || !grantRoomId.value) return;
  try {
    const res = await apiAdminRoomActors(props.token, grantRoomId.value);
    roomActors.value = res.actors ?? [];
  } catch {
    roomActors.value = [];
  }
}

function pickTemplateForGrant(tmpl: ItemTemplate): void {
  grantTemplateId.value = tmpl.templateId;
  grantEffectStr.value = '';
  grantStackStr.value = '';
}

async function grantItem(): Promise<void> {
  errorMsg.value = '';
  statusMsg.value = '';
  const tid = grantTemplateId.value.trim();
  if (!tid) {
    errorMsg.value = '请填写要发放的 templateId';
    return;
  }
  try {
    const eff = grantEffectStr.value !== '' ? Number(grantEffectStr.value) : undefined;
    const stk = grantStackStr.value !== '' ? Number(grantStackStr.value) : undefined;
    const res = await apiAdminRoomGrantItem(props.token, grantRoomId.value, {
      actorId: grantActorId.value || undefined,
      templateId: tid,
      effect: Number.isFinite(eff as number) ? eff : undefined,
      stack: Number.isFinite(stk as number) ? stk : undefined,
      allowQuick: grantAllowQuick.value,
    });
    statusMsg.value = `已向房间 ${grantRoomId.value} 发放「${res.granted.name}」[${res.granted.templateId ?? tid}] -> ${res.delivery}`;
  } catch (e: any) {
    errorMsg.value = e?.message || '发放道具失败';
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
    statusMsg.value = `新房间已开启（${newRoomMode.value === 'demo' ? '练习训练房' : '快速模式'}）`;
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

onMounted(async () => {
  await loadOverview();
  await searchCatalog(0);
});
</script>
