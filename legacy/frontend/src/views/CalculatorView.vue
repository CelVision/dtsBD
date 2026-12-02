<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import type { CombatCfgPayload, NpcDictPayload, NpcTemplate, SystemMetaPayload } from '@contracts';
import { useConfigStore } from '@/stores/configStore';
import {
  applyNpcTemplateToCombatant,
  calculateDamage,
  createDefaultAttacker,
  createDefaultDefender,
  PA_SKILL_DEFS,
  PD_SKILL_DEFS,
  type CalcOptions,
  type CombatantInput,
} from '@/utils/damageEngine';

const store = useConfigStore();
const loading = ref(true);
const sys = ref<SystemMetaPayload | null>(null);
const combatCfg = ref<CombatCfgPayload | null>(null);
const npcDict = ref<NpcDictPayload | null>(null);

const pa = reactive<CombatantInput>(createDefaultAttacker());
const pd = reactive<CombatantInput>(createDefaultDefender());
const opts = reactive<CalcOptions>({
  weather: 0,
  pls: 0,
  isCounter: false,
  flucMode: 'avg',
  pdefMode: 'always',
  edefMode: 'always',
  combo: 0,
});

const selectedPaPreset = ref('');
const selectedPdPreset = ref('');

onMounted(async () => {
  try {
    const [s, cc, nd] = await Promise.all([store.loadSystem(), store.loadCombatCfg(), store.loadNpcDict()]);
    sys.value = s;
    combatCfg.value = cc;
    npcDict.value = nd;
  } finally {
    loading.value = false;
  }
});

const npcPresetList = computed(() => {
  if (!npcDict.value) return [];
  const out: Array<{ key: string; label: string; npc: NpcTemplate }> = [];
  for (const [typeId, grp] of Object.entries(npcDict.value.npcdict)) {
    const typeLabel = sys.value?.typeinfo?.[typeId] || `Type ${typeId}`;
    for (const [name, npc] of Object.entries(grp)) {
      out.push({ key: `${typeId}::${name}`, label: `[${typeLabel}] ${name}`, npc });
    }
  }
  return out;
});

function loadPreset(side: 'pa' | 'pd', key: string) {
  const found = npcPresetList.value.find((x) => x.key === key);
  if (!found) return;
  const target = side === 'pa' ? pa : pd;
  Object.assign(target, applyNpcTemplateToCombatant(found.npc, target));
}

const calcResult = computed(() => {
  if (!combatCfg.value) return null;
  return calculateDamage(pa, pd, opts, combatCfg.value, sys.value);
});
</script>

<template>
  <div class="mx-auto max-w-[1060px] space-y-4">
    <div class="subtitle">PHPDTS 战斗伤害计算器（实时读取服务端 combatcfg 与 NPC 模板）</div>

    <table class="dts-table w-full max-w-[980px]">
      <tbody>
        <tr>
          <td class="b1" colspan="2">快速载入官方 NPC 模板作为攻防预设</td>
        </tr>
        <tr>
          <td class="b3" style="width: 50%;">
            <span class="yellow mr-2">攻击方预设：</span>
            <select v-model="selectedPaPreset" class="w-64" @change="loadPreset('pa', selectedPaPreset)">
              <option value="">自定义玩家 / 角色</option>
              <option v-for="p in npcPresetList" :key="`pa-${p.key}`" :value="p.key">{{ p.label }}</option>
            </select>
          </td>
          <td class="b3" style="width: 50%;">
            <span class="clan mr-2">防守方预设：</span>
            <select v-model="selectedPdPreset" class="w-64" @change="loadPreset('pd', selectedPdPreset)">
              <option value="">自定义防守目标</option>
              <option v-for="p in npcPresetList" :key="`pd-${p.key}`" :value="p.key">{{ p.label }}</option>
            </select>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="loading" class="yellow py-6">加载战斗参数矩阵中…</div>

    <template v-else>
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-3 max-w-[980px] mx-auto">
        <!-- Attacker -->
        <table class="dts-table w-full text-left">
          <tbody>
            <tr><td class="b1" colspan="4">攻击方 ({{ pa.name }})</td></tr>
            <tr>
              <td class="b2">名称</td>
              <td class="b3"><input v-model="pa.name" size="12" /></td>
              <td class="b2">攻击 att</td>
              <td class="b3"><input v-model.number="pa.att" type="number" class="w-20" /></td>
            </tr>
            <tr>
              <td class="b2">HP / 上限</td>
              <td class="b3">
                <input v-model.number="pa.hp" type="number" class="w-16" /> /
                <input v-model.number="pa.mhp" type="number" class="w-16" />
              </td>
              <td class="b2">等级 lvl</td>
              <td class="b3"><input v-model.number="pa.lvl" type="number" class="w-20" /></td>
            </tr>
            <tr>
              <td class="b2">武器类 wepk</td>
              <td class="b3"><input v-model="pa.wepk" size="8" /></td>
              <td class="b2">武器效 wepe</td>
              <td class="b3"><input v-model.number="pa.wepe" type="number" class="w-20" /></td>
            </tr>
            <tr>
              <td class="b2">属性 wepsk</td>
              <td class="b3" colspan="3"><input v-model="pa.wepsk" size="24" /></td>
            </tr>
            <tr>
              <td class="b2">殴/斩/射</td>
              <td class="b3" colspan="3">
                wp <input v-model.number="pa.wp" type="number" class="w-14" />
                wk <input v-model.number="pa.wk" type="number" class="w-14" />
                wg <input v-model.number="pa.wg" type="number" class="w-14" />
              </td>
            </tr>
            <tr>
              <td class="b2">投/爆/灵</td>
              <td class="b3" colspan="3">
                wc <input v-model.number="pa.wc" type="number" class="w-14" />
                wd <input v-model.number="pa.wd" type="number" class="w-14" />
                wf <input v-model.number="pa.wf" type="number" class="w-14" />
              </td>
            </tr>
            <tr>
              <td class="b2">姿态 / 策略</td>
              <td class="b3" colspan="3">
                <select v-model.number="pa.pose">
                  <option v-for="(lbl, k) in sys?.poseinfo ?? {}" :key="k" :value="Number(k)">{{ lbl }}</option>
                </select>
                <select v-model.number="pa.tactic" class="ml-2">
                  <option v-for="(lbl, k) in sys?.tacinfo ?? {}" :key="k" :value="Number(k)">{{ lbl }}</option>
                </select>
              </td>
            </tr>
            <tr>
              <td class="b2">攻击技能</td>
              <td class="b3" colspan="3">
                <div class="flex flex-wrap gap-x-3 gap-y-1 text-[11px]">
                  <label v-for="sk in PA_SKILL_DEFS" :key="sk.id" class="cursor-pointer">
                    <input v-model="pa.skills[sk.id]" type="checkbox" class="mr-1" />{{ sk.label }}
                  </label>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Defender -->
        <table class="dts-table w-full text-left">
          <tbody>
            <tr><td class="b1" colspan="4">防守方 ({{ pd.name }})</td></tr>
            <tr>
              <td class="b2">名称</td>
              <td class="b3"><input v-model="pd.name" size="12" /></td>
              <td class="b2">防御 def</td>
              <td class="b3"><input v-model.number="pd.def" type="number" class="w-20" /></td>
            </tr>
            <tr>
              <td class="b2">HP / 上限</td>
              <td class="b3">
                <input v-model.number="pd.hp" type="number" class="w-16" /> /
                <input v-model.number="pd.mhp" type="number" class="w-16" />
              </td>
              <td class="b2">等级 lvl</td>
              <td class="b3"><input v-model.number="pd.lvl" type="number" class="w-20" /></td>
            </tr>
            <tr>
              <td class="b2">防具总值</td>
              <td class="b3" colspan="3">
                体 <input v-model.number="pd.arbe" type="number" class="w-14" />
                头 <input v-model.number="pd.arhe" type="number" class="w-14" />
                臂 <input v-model.number="pd.arae" type="number" class="w-14" />
                足 <input v-model.number="pd.arfe" type="number" class="w-14" />
              </td>
            </tr>
            <tr>
              <td class="b2">体/头属性</td>
              <td class="b3" colspan="3">
                <input v-model="pd.arbsk" size="10" placeholder="arbsk" />
                <input v-model="pd.arhsk" size="10" class="ml-2" placeholder="arhsk" />
              </td>
            </tr>
            <tr>
              <td class="b2">臂/足/饰属性</td>
              <td class="b3" colspan="3">
                <input v-model="pd.arask" size="8" placeholder="arask" />
                <input v-model="pd.arfsk" size="8" class="ml-1" placeholder="arfsk" />
                <input v-model="pd.artsk" size="8" class="ml-1" placeholder="artsk" />
              </td>
            </tr>
            <tr>
              <td class="b2">姿态 / 策略</td>
              <td class="b3" colspan="3">
                <select v-model.number="pd.pose">
                  <option v-for="(lbl, k) in sys?.poseinfo ?? {}" :key="k" :value="Number(k)">{{ lbl }}</option>
                </select>
                <select v-model.number="pd.tactic" class="ml-2">
                  <option v-for="(lbl, k) in sys?.tacinfo ?? {}" :key="k" :value="Number(k)">{{ lbl }}</option>
                </select>
              </td>
            </tr>
            <tr>
              <td class="b2">防守技能</td>
              <td class="b3" colspan="3">
                <div class="flex flex-wrap gap-x-3 gap-y-1 text-[11px]">
                  <label v-for="sk in PD_SKILL_DEFS" :key="sk.id" class="cursor-pointer">
                    <input v-model="pd.skills[sk.id]" type="checkbox" class="mr-1" />{{ sk.label }}
                  </label>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Battle Environment Options + Result Summary -->
      <table class="dts-table w-full max-w-[980px]">
        <tbody>
          <tr><td class="b1" colspan="4">战场环境与计算结果</td></tr>
          <tr>
            <td class="b2">天气 / 地点</td>
            <td class="b3">
              <select v-model.number="opts.weather">
                <option v-for="(lbl, k) in sys?.weatherinfo ?? {}" :key="k" :value="Number(k)">{{ lbl }}</option>
              </select>
              <select v-model.number="opts.pls" class="ml-2">
                <option v-for="(lbl, k) in sys?.plsinfo ?? {}" :key="k" :value="Number(k)">{{ lbl }}</option>
              </select>
            </td>
            <td class="b2">波动与防御触发</td>
            <td class="b3">
              <select v-model="opts.flucMode">
                <option value="avg">平均期望</option>
                <option value="max">最大伤害</option>
                <option value="min">最小伤害</option>
              </select>
              <select v-model="opts.pdefMode" class="ml-2">
                <option value="always">物防必触发</option>
                <option value="never">物防未触发</option>
              </select>
              <select v-model="opts.edefMode" class="ml-2">
                <option value="always">属防必触发</option>
                <option value="never">属防未触发</option>
              </select>
            </td>
          </tr>
          <tr v-if="calcResult">
            <td class="b2">总预计伤害</td>
            <td class="b3">
              <span class="red b text-[18px]">{{ calcResult.totalDmg }}</span>
              <span class="grey ml-2">(物理 {{ calcResult.phyDmg }} + 属性 {{ calcResult.exDmg }})</span>
            </td>
            <td class="b2">反噬 / 击杀</td>
            <td class="b3">
              反噬 <span class="purple">{{ calcResult.backlash }}</span> ·
              <span :class="calcResult.kills ? 'red b' : 'lime'">
                {{ calcResult.kills ? '一击必杀！' : `需 ${calcResult.hitsToKill} 击` }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Step Trace -->
      <table v-if="calcResult" class="dts-table w-full max-w-[980px] text-left">
        <thead>
          <tr>
            <td class="b1" style="width: 140px;">计算步骤</td>
            <td class="b1">公式说明</td>
            <td class="b1" style="width: 120px;">结果值</td>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(st, idx) in calcResult.steps" :key="idx">
            <td class="b2">{{ st.label }}</td>
            <td class="b3 linen">{{ st.formula }}</td>
            <td class="b3 yellow text-center">{{ st.value }}</td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>
