<template>
  <div class="mx-auto max-w-[820px] space-y-4">
    <template v-if="mode === 'vnworld'">
      <div class="subtitle">虚拟幻境 · 空想梦境剧情大厅</div>
      <table class="dts-table w-full">
        <tbody>
          <tr><td class="b1" colspan="2">空想梦境剧本节点（页面框架）</td></tr>
          <tr>
            <td class="b2" style="width: 160px;">章节目录</td>
            <td class="b3 text-left leading-relaxed py-4">
              <div class="yellow b mb-1">剧情演出与对话模块预留</div>
              <div class="grey text-xs">用于承载红暮、林无月、数据碎片三女主及常磐世界观分支剧情互动，后续在此填入剧本文本与立绘演出控制。</div>
            </td>
          </tr>
          <tr>
            <td class="b3" colspan="2" style="padding: 10px;">
              <button type="button" class="dts-classic-btn" @click="go('/')">返回大厅首页</button>
            </td>
          </tr>
        </tbody>
      </table>
    </template>

    <template v-else>
      <div class="subtitle">战局录像回放档案馆</div>
      <table class="dts-table w-full">
        <tbody>
          <tr><td class="b1" colspan="4">历史战斗录像索引（页面框架）</td></tr>
          <tr>
            <td class="b2">录像编号</td>
            <td class="b2">房间 / 模式</td>
            <td class="b2">对局时长 / 参战数</td>
            <td class="b2">播放操作</td>
          </tr>
          <tr>
            <td class="b3 grey py-6" colspan="4">录像录制与回放播放器框架预留，后续支持 30Hz 快照流回放。</td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>

<script setup lang="ts">
import { navigateTo, type AppRoutePath } from '../router';

defineProps<{
  mode: 'vnworld' | 'record';
}>();

function go(path: AppRoutePath): void {
  navigateTo(path);
}
</script>
