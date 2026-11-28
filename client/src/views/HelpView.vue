<template>
  <div class="mx-auto max-w-[940px] space-y-4">
    <!-- Classic Top Help Sub-Navigation (.menutbl) matching help_intro.htm & frontend Help Views -->
    <table class="dts-table menutbl w-full">
      <tbody>
        <tr>
          <td class="b2">
            <a href="/help/intro" :class="{ 'is-active': section === 'intro' }" @click.prevent="go('/help/intro')">
              &gt;&gt; 玩法介绍与社团
            </a>
          </td>
          <td class="b2">
            <a href="/help/mix" :class="{ 'is-active': section === 'mix' }" @click.prevent="go('/help/mix')">
              &gt;&gt; 合成表一览
            </a>
          </td>
          <td class="b2">
            <a href="/help/map" :class="{ 'is-active': section === 'map' }" @click.prevent="go('/help/map')">
              &gt;&gt; 地图百科与刷新
            </a>
          </td>
          <td class="b2">
            <a href="/help/npc" :class="{ 'is-active': section === 'npc' }" @click.prevent="go('/help/npc')">
              &gt;&gt; NPC 图鉴
            </a>
          </td>
          <td class="b2">
            <a href="/help/items" :class="{ 'is-active': section === 'items' }" @click.prevent="go('/help/items')">
              &gt;&gt; 道具商店图鉴
            </a>
          </td>
          <td class="b2">
            <a href="/help/calculator" :class="{ 'is-active': section === 'calculator' }" @click.prevent="go('/help/calculator')">
              &gt;&gt; 伤害计算器
            </a>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Scoped Classic Help Body -->
    <div class="dts-help-intro space-y-4">
      <!-- 1. 玩法介绍 (/help/intro) -->
      <template v-if="section === 'intro'">
        <div class="subtitle2 border-b border-[#2e5946] pb-1">一、游戏基础介绍与 2D 实时操纵指南</div>
        <p class="text-[13px]">
          常磐大逃杀 2D 实时版保留原版多区探索、补给合成、禁区推进、社团专精与 NPC 首领对抗机制，并将战斗升级为 30Hz 实时 60m×60m 环形拓扑微操战场。
        </p>

        <table class="dts-table w-full text-center">
          <tbody>
            <tr>
              <td class="b1" colspan="4">核心按键与实时交互总览</td>
            </tr>
            <tr>
              <td class="b2">移动与位移</td>
              <td class="b3">WASD / 方向键移动；Space / Shift 触发社团身法位移</td>
              <td class="b2">攻击与主动技</td>
              <td class="b3">鼠标左键 / J 普攻（投系长按引导）；右键 / K 社团主动技</td>
            </tr>
            <tr>
              <td class="b2">换弹与起爆</td>
              <td class="b3">R 手动换弹；E 同步引爆已就绪遥控爆炸物</td>
              <td class="b2">探索与姿态</td>
              <td class="b3">Q 切换四种战术姿态；F 开箱 / 拾取 / 摸尸；2~7 快捷使用</td>
            </tr>
          </tbody>
        </table>

        <div class="subtitle2 border-b border-[#2e5946] pb-1 pt-2">二、六系社团专精与武器匹配规则（框架）</div>
        <table class="dts-table w-full text-center">
          <tbody>
            <tr>
              <td class="b1" colspan="5">基础六系社团对应表（后续补充完整技能系数说明）</td>
            </tr>
            <tr>
              <td class="b2">武器系</td>
              <td class="b2">代表社团</td>
              <td class="b2">身法位移</td>
              <td class="b2">特殊主动</td>
              <td class="b2">武器匹配说明</td>
            </tr>
            <tr>
              <td class="b3 yellow b">WP / WK / WC / WG / WD / WF</td>
              <td class="b3">拳 / 剑 / 投 / 射 / 爆 / 灵 六大社团</td>
              <td class="b3">冲刺 / 突进 / 疾跑 / 翻滚 / 潜行 / 相位</td>
              <td class="b3">震晕 / 偏折 / 三连抛 / 狙击 / 烟幕 / 灵波</td>
              <td class="b3 text-left">装备与本社团不匹配系别武器时，仍可使用基础攻击与基础地雷，但所有社团主动与被动将暂时禁用。</td>
            </tr>
          </tbody>
        </table>

        <div class="subtitle2 border-b border-[#2e5946] pb-1 pt-2">三、禁区机制与常见问题 FAQ（框架预留）</div>
        <div class="grey text-xs space-y-1">
          <div>• 快速模式共 11 张开放区域，初始封闭 2 区，每次禁区更新新增 +3 禁区，第 3 禁全部封闭后触发强制结束。</div>
          <div>• 后续将补充：合成进阶教学、天气与受伤异常详表、隐藏结局解锁条件与新手 FAQ。</div>
        </div>
      </template>

      <!-- 2. 合成表一览 (/help/mix) -->
      <template v-else-if="section === 'mix'">
        <div class="subtitle2 border-b border-[#2e5946] pb-1">道具与装备合成公式一览（页面框架）</div>
        <div class="flex flex-wrap items-center gap-2 text-xs">
          <span>分类筛选:</span>
          <button
            v-for="cat in mixCats"
            :key="cat"
            type="button"
            class="dts-classic-btn"
            :class="{ '!border-[#98fb98] !text-[#98fb98]': mixCat === cat }"
            @click="mixCat = cat"
          >{{ cat }}</button>
          <input v-model="searchQuery" type="text" placeholder="搜索公式名称/材料..." class="ml-auto w-56" />
        </div>
        <table class="dts-table w-full">
          <thead>
            <tr>
              <td class="b1" colspan="4">合 成 公 式 清 单（后续接入 /api/config/recipes）</td>
            </tr>
            <tr>
              <td class="b2">合成产物</td>
              <td class="b2">类别</td>
              <td class="b2">所需素材列表</td>
              <td class="b2">效果 / 耐久 / 特殊属性</td>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td class="b3 grey py-6" colspan="4">合成表结构与检索栏已就绪，待填充全量配方数据。</td>
            </tr>
          </tbody>
        </table>
      </template>

      <!-- 3. 地图百科 (/help/map) -->
      <template v-else-if="section === 'map'">
        <div class="subtitle2 border-b border-[#2e5946] pb-1">常磐市地图百科与资源刷新一览（页面框架）</div>
        <div class="flex flex-wrap items-center gap-2 text-xs">
          <span>规则视野:</span>
          <button
            type="button"
            class="dts-classic-btn"
            :class="{ '!border-[#98fb98] !text-[#98fb98]': mapMode === 'quick' }"
            @click="mapMode = 'quick'"
          >11 区快速模式 (Quick)</button>
          <button
            type="button"
            class="dts-classic-btn"
            :class="{ '!border-[#98fb98] !text-[#98fb98]': mapMode === 'normal' }"
            @click="mapMode = 'normal'"
          >35 区常规全图 (Normal)</button>
        </div>
        <table class="dts-table w-full">
          <thead>
            <tr>
              <td class="b1" colspan="5">区域资源与危险度百科 [{{ mapMode === 'quick' ? '快速 11 区' : '常规 35 区' }}]</td>
            </tr>
            <tr>
              <td class="b2">ID</td>
              <td class="b2">区域名称</td>
              <td class="b2">生态分类</td>
              <td class="b2">核心掉落与商店</td>
              <td class="b2">常驻/禁区刷新 NPC</td>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td class="b3 grey py-6" colspan="5">地图百科栏目框架已搭建，后续可填入 35 张地图地形图、宝箱与掉落清单。</td>
            </tr>
          </tbody>
        </table>
      </template>

      <!-- 4. NPC 图鉴 (/help/npc) -->
      <template v-else-if="section === 'npc'">
        <div class="subtitle2 border-b border-[#2e5946] pb-1">NPC 势力与多阶段头目图鉴（页面框架）</div>
        <div class="flex flex-wrap gap-2 text-xs">
          <button
            v-for="st in npcStages"
            :key="st"
            type="button"
            class="dts-classic-btn"
            :class="{ '!border-[#98fb98] !text-[#98fb98]': npcStage === st }"
            @click="npcStage = st"
          >{{ st }}</button>
        </div>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-3 pt-1">
          <div class="p-3 bg-[#101318] border border-[#333] flex gap-3 items-start">
            <div class="icon flex items-center justify-center grey text-xs">头像预留 (.icon)</div>
            <div class="flex-1 text-xs space-y-1">
              <div class="yellow b">当前筛选：{{ npcStage }}</div>
              <div class="evergreen">属性 / 武器 / 刷新阶段 / 击杀掉落</div>
              <div class="grey">后续在此填充 0 禁小兵、1 禁全息/真职人、2 禁杏仁豆腐/黑幕、数据碎片三女主与红暮等 Boss 档案。</div>
            </div>
          </div>
        </div>
      </template>

      <!-- 5. 道具商店图鉴 (/help/items) -->
      <template v-else-if="section === 'items'">
        <div class="subtitle2 border-b border-[#2e5946] pb-1">武器防具、补给与商店物品图鉴（页面框架）</div>
        <div class="flex flex-wrap gap-2 text-xs">
          <button
            v-for="tab in itemCats"
            :key="tab"
            type="button"
            class="dts-classic-btn"
            :class="{ '!border-[#98fb98] !text-[#98fb98]': itemCat === tab }"
            @click="itemCat = tab"
          >{{ tab }}</button>
        </div>
        <table class="dts-table w-full">
          <thead>
            <tr>
              <td class="b1" colspan="5">{{ itemCat }} 目录框架（后续接入 /api/config/shops 与掉落池）</td>
            </tr>
            <tr>
              <td class="b2">名称</td>
              <td class="b2">代码</td>
              <td class="b2">效果 / 耐久</td>
              <td class="b2">价格 / 获取途径</td>
              <td class="b2">附带属性</td>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td class="b3 grey py-6" colspan="5">道具商店图鉴列表框体已搭建完毕，待写入具体条目。</td>
            </tr>
          </tbody>
        </table>
      </template>

      <!-- 6. 伤害计算器 (/help/calculator) -->
      <template v-else-if="section === 'calculator'">
        <div class="subtitle2 border-b border-[#2e5946] pb-1">PHPDTS-2D 战斗伤害预估计算器（页面框架）</div>
        <table class="dts-table w-full max-w-[700px]">
          <tbody>
            <tr><td class="b1" colspan="4">攻防参数输入面板</td></tr>
            <tr>
              <td class="b2">进攻方攻击力</td>
              <td class="b3"><input type="number" value="120" class="w-24" disabled /></td>
              <td class="b2">武器系别</td>
              <td class="b3">
                <select disabled>
                  <option>WK 斩系</option>
                  <option>WP 殴系</option>
                  <option>WC 投系</option>
                  <option>WG 射系</option>
                  <option>WD 爆系</option>
                  <option>WF 灵系</option>
                </select>
              </td>
            </tr>
            <tr>
              <td class="b2">对应熟练度</td>
              <td class="b3"><input type="number" value="50" class="w-24" disabled /></td>
              <td class="b2">受击方防御力</td>
              <td class="b3"><input type="number" value="80" class="w-24" disabled /></td>
            </tr>
            <tr>
              <td class="b1" colspan="4">预期单次命中伤害预估： <span class="yellow">-- ~ -- 点</span>（后续接入精确伤害公式）</td>
            </tr>
          </tbody>
        </table>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { navigateTo, type AppRoutePath } from '../router';

defineProps<{
  section: 'intro' | 'mix' | 'map' | 'npc' | 'items' | 'calculator';
}>();

const mixCats = ['全部公式', '兵器合成', '防具合成', '补给合成', '同调超限'];
const mixCat = ref(mixCats[0]);
const searchQuery = ref('');

const mapMode = ref<'quick' | 'normal'>('quick');

const npcStages = ['全部 NPC', '0禁 · 普通杂兵', '1禁 · 全息与真职人', '2禁 · 杏仁豆腐与黑幕', '数据碎片三女主 / Boss'];
const npcStage = ref(npcStages[0]);

const itemCats = ['商店目录', '六系武器', '防具饰品', '恢复补给', '陷阱与特殊物'];
const itemCat = ref(itemCats[0]);

function go(path: AppRoutePath): void {
  navigateTo(path);
}
</script>
