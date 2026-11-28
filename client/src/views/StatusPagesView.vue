<template>
  <div class="mx-auto max-w-[920px] space-y-4">
    <!-- /map: 地图状态 -->
    <template v-if="mode === 'map'">
      <div class="subtitle">常磐市 · 实时地图封禁与分布状态</div>
      <div class="flex flex-wrap justify-center items-center gap-2 text-xs">
        <span class="grey">选择观测房间:</span>
        <select v-model="selectedRoomId">
          <option v-for="rm in rooms" :key="rm.id" :value="rm.id">{{ rm.name }} ({{ rm.id }})</option>
        </select>
        <button type="button" class="dts-classic-btn" @click="loadOverview">刷新状态</button>
      </div>

      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="6">
              房间概况: <span class="yellow">{{ selectedRoom?.name || selectedRoomId }}</span>
              <span class="clan ml-2">{{ selectedRoom ? `${selectedRoom.restrictStage}/${selectedRoom.maxRestrictStages}禁 · ${selectedRoom.weatherName}` : '' }}</span>
              <span class="grey ml-2">({{ selectedRoom ? `${selectedRoom.restrictedCount}/${selectedRoom.totalMaps} 区封闭` : '-' }})</span>
            </td>
          </tr>
          <tr>
            <td class="b2">区域编号</td>
            <td class="b2">区域名称</td>
            <td class="b2">地图标签</td>
            <td class="b2">封禁状态</td>
            <td class="b2">存活玩家</td>
            <td class="b2">NPC 数量</td>
          </tr>
          <tr v-for="slot in 11" :key="slot">
            <td class="b3 font-mono grey">#{{ slot - 1 }}</td>
            <td class="b3 evergreen">11 区快速模式区域槽位 #{{ slot }}</td>
            <td class="b3 grey">growth / equip / shop</td>
            <td class="b3 grey">待接入实时房间分区域快照</td>
            <td class="b3 font-mono grey">-</td>
            <td class="b3 font-mono grey">-</td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- /news: 进行状况 -->
    <template v-else-if="mode === 'news'">
      <div class="subtitle">进行状况 · 战局事件与禁区速报</div>
      <div class="flex flex-wrap justify-center gap-2">
        <button
          v-for="tab in newsTabs"
          :key="tab"
          type="button"
          class="dts-classic-btn"
          :class="{ '!border-[#98fb98] !text-[#98fb98]': newsTab === tab }"
          @click="newsTab = tab"
        >
          {{ tab }}
        </button>
      </div>
      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="3">最近战况时间线 [{{ newsTab }}]</td>
          </tr>
          <tr>
            <td class="b2" style="width: 140px;">时间戳</td>
            <td class="b2" style="width: 110px;">频道分类</td>
            <td class="b2">事件内容</td>
          </tr>
          <tr>
            <td class="b3 font-mono grey">--:--:--</td>
            <td class="b3 yellow">框架预留</td>
            <td class="b3 text-left grey">后续将对接房间内禁区推进、击杀播报、BOSS 降临与合战事件流。</td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- /alive: 当前幸存 -->
    <template v-else-if="mode === 'alive'">
      <div class="subtitle">当前幸存者名单</div>
      <div class="flex flex-wrap justify-center items-center gap-2 text-xs">
        <span class="grey">目标房间:</span>
        <select v-model="selectedRoomId">
          <option v-for="rm in rooms" :key="rm.id" :value="rm.id">{{ rm.name }} ({{ rm.alivePlayers }}/{{ rm.validPlayers }})</option>
        </select>
        <button type="button" class="dts-classic-btn" @click="loadOverview">刷新人数</button>
      </div>
      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="6">
              房间 <span class="yellow">{{ selectedRoom?.name || selectedRoomId }}</span> · 当前存活
              <span class="lime mx-1">{{ selectedRoom?.alivePlayers ?? 0 }}</span> 人 / 已激活
              <span class="clan mx-1">{{ selectedRoom?.validPlayers ?? 0 }}</span> 人 / 死亡
              <span class="red mx-1">{{ selectedRoom?.deadPlayers ?? 0 }}</span> 人
            </td>
          </tr>
          <tr>
            <td class="b2" style="width: 60px;">头像</td>
            <td class="b2">参展者昵称</td>
            <td class="b2">所属社团 / 队伍</td>
            <td class="b2">所在状态</td>
            <td class="b2">击杀数</td>
            <td class="b2">简介留言</td>
          </tr>
          <tr>
            <td class="b3 grey py-6" colspan="6">
              幸存者公开情报卡片与排名表框架已就绪，后续版本接入 `/api/rooms/{id}/alive` 实时列表。
            </td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- /winner: 历史优胜者 -->
    <template v-else-if="mode === 'winner'">
      <div class="subtitle">历史优胜者与终局档案</div>
      <table class="dts-table w-full">
        <thead>
          <tr>
            <td class="b1" colspan="5">
              <div class="flex items-center justify-between px-1">
                <span>历届已结算对局记录</span>
                <button type="button" class="dts-classic-btn font-normal" @click="loadOverview">刷新记录</button>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2" style="width: 70px;">局号</td>
            <td class="b2">房间 / 模式</td>
            <td class="b2" style="width: 140px;">结局类型</td>
            <td class="b2">优胜者与终局摘要</td>
            <td class="b2" style="width: 155px;">结束时间</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in recentMatches" :key="m.id">
            <td class="b3 font-mono grey">#{{ m.id }}</td>
            <td class="b3 text-left">
              <span class="evergreen b">{{ parseSummary(m.summaryJson).roomName || m.roomId }}</span>
              <span class="grey text-[11px] ml-1">({{ m.mode }})</span>
            </td>
            <td class="b3 yellow">{{ m.endingType || '-' }}</td>
            <td class="b3 text-left">
              <span v-if="parseSummary(m.summaryJson).winnerName" class="lime b mr-2">
                [胜者: {{ parseSummary(m.summaryJson).winnerName }}]
              </span>
              <span class="linen">{{ parseSummary(m.summaryJson).endingReason || m.endingType }}</span>
            </td>
            <td class="b3 font-mono grey">{{ formatTime(m.endedAt) }}</td>
          </tr>
          <tr v-if="!recentMatches.length">
            <td class="b3 grey py-6" colspan="5">暂无历史终局结算记录（当房间达到 3 禁强制结束或分出胜负时将自动入库）。</td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- /rank: 排行榜 -->
    <template v-else-if="mode === 'rank'">
      <div class="subtitle">全服参展者排行榜</div>
      <div class="flex flex-wrap justify-center gap-2">
        <button
          v-for="tab in rankTabs"
          :key="tab"
          type="button"
          class="dts-classic-btn"
          :class="{ '!border-[#98fb98] !text-[#98fb98]': rankTab === tab }"
          @click="rankTab = tab"
        >
          {{ tab }}
        </button>
      </div>
      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="6">{{ rankTab }} · 榜单架构预留</td>
          </tr>
          <tr>
            <td class="b2" style="width: 65px;">名次</td>
            <td class="b2">参展者</td>
            <td class="b2">常用社团</td>
            <td class="b2">胜率 / 胜场</td>
            <td class="b2">总击杀</td>
            <td class="b2">最高单局伤害</td>
          </tr>
          <tr>
            <td class="b3 grey py-6" colspan="6">排行榜视图框架已就绪，后续接入 SQLite `match_participants` 聚合查询接口。</td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- /messages: 站内信 -->
    <template v-else-if="mode === 'messages'">
      <div class="subtitle">站内信箱 · 系统邮件与私信</div>
      <div class="flex flex-wrap justify-center gap-2 mb-3">
        <button
          type="button"
          class="dts-classic-btn"
          :class="{ '!border-[#98fb98] !text-[#98fb98]': mailTab === 'inbox' }"
          @click="mailTab = 'inbox'"
        >收件箱 (0)</button>
        <button
          type="button"
          class="dts-classic-btn"
          :class="{ '!border-[#98fb98] !text-[#98fb98]': mailTab === 'compose' }"
          @click="mailTab = 'compose'"
        >撰写新信件</button>
      </div>

      <div v-if="mailTab === 'inbox'" class="message_line">
        <div class="message_box">
          <div class="flex justify-between items-center font-bold">
            <span class="yellow">系统欢迎信</span>
            <span class="grey text-[11px]">系统</span>
          </div>
          <hr class="message_hr" />
          <div class="text-xs leading-relaxed">
            欢迎使用新版常磐大逃杀 2D 站内信模块。当前为框架占位，后续将对接用户私信与结算奖励附件领取功能。
          </div>
        </div>
      </div>

      <table v-else class="dts-table w-full max-w-[600px]">
        <tbody>
          <tr><td class="b1" colspan="2">发送站内信（框架预留）</td></tr>
          <tr>
            <td class="b2" style="width: 110px;">收件人用户名</td>
            <td class="b3 text-left"><input type="text" class="w-56" placeholder="target_user" disabled /></td>
          </tr>
          <tr>
            <td class="b2">信件标题</td>
            <td class="b3 text-left"><input type="text" class="w-80" placeholder="标题" disabled /></td>
          </tr>
          <tr>
            <td class="b2">信件正文</td>
            <td class="b3 text-left"><textarea rows="4" class="w-full" placeholder="正文内容..." disabled></textarea></td>
          </tr>
          <tr>
            <td class="b3" colspan="2"><button type="button" class="dts-classic-btn" disabled>发送信件（敬请期待）</button></td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { apiLobbyOverview } from '../game/api';
import type { MatchRecord, RoomSummary } from '../game/types';

defineProps<{
  mode: 'map' | 'news' | 'alive' | 'winner' | 'rank' | 'messages';
}>();

const rooms = ref<RoomSummary[]>([]);
const recentMatches = ref<MatchRecord[]>([]);
const selectedRoomId = ref('room-1');

const newsTabs = ['全部战报', '禁区广播', '击杀速报', '系统事件'];
const newsTab = ref(newsTabs[0]);
const rankTabs = ['综合积分榜', '历史胜率榜', '击杀狂人榜', '最高伤害榜'];
const rankTab = ref(rankTabs[0]);
const mailTab = ref<'inbox' | 'compose'>('inbox');

const selectedRoom = computed(() => rooms.value.find((r) => r.id === selectedRoomId.value) ?? rooms.value[0] ?? null);

async function loadOverview(): Promise<void> {
  try {
    const ov = await apiLobbyOverview();
    rooms.value = ov.rooms ?? [];
    recentMatches.value = ov.recentMatches ?? [];
    if (rooms.value.length && !rooms.value.some((r) => r.id === selectedRoomId.value)) {
      selectedRoomId.value = rooms.value[0].id;
    }
  } catch {
    // ignore transient error
  }
}

function parseSummary(raw: string): any {
  try {
    return JSON.parse(raw || '{}');
  } catch {
    return {};
  }
}

function formatTime(iso?: string): string {
  if (!iso) return '-';
  return iso.replace('T', ' ').slice(0, 19);
}

onMounted(() => {
  void loadOverview();
});
</script>
