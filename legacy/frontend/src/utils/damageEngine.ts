import type { CombatCfgPayload, NpcTemplate, SystemMetaPayload } from '@contracts';

export const SKILL_INFO_MAP: Record<string, 'wp' | 'wk' | 'wg' | 'wc' | 'wd' | 'wf'> = {
  N: 'wp',
  P: 'wp',
  K: 'wk',
  G: 'wg',
  C: 'wc',
  D: 'wd',
  F: 'wf',
  J: 'wg',
  B: 'wc',
};

export const EX_DMG_NAME: Record<string, string> = {
  p: '毒',
  u: '火',
  i: '冰',
  d: '爆',
  e: '电',
  w: '音',
  f: '炎',
  k: '冰华',
};

export const PA_SKILL_DEFS = [
  { id: 'c1_crit', label: '猛击 (×1.5)' },
  { id: 'c4_roar', label: '咆哮 (物×1.2 / 属×1.8)' },
  { id: 'c4_aiming', label: '瞄准 (×1.15)' },
  { id: 'c4_sniper', label: '穿杨 (×1.15)' },
  { id: 'c2_raiding', label: '强袭 (无视属防 & 最终×1.1)' },
  { id: 'c9_lb', label: '必杀 (×2.0)' },
  { id: 'c3_potential', label: '潜能 (×1.2)' },
  { id: 'c10_decons', label: '解构 (×1.15)' },
  { id: 'c13_master', label: '宗师 (非N系×0.7)' },
  { id: 'c13_kungfu', label: '拳法 (N系熟练100%)' },
  { id: 'c7_overload', label: '过载 (属性×1.5)' },
  { id: 'c8_expert', label: '特攻 (属性×1.2)' },
  { id: 'c7_emp', label: '脉冲 (无效抹消/H)' },
  { id: 'c9_iceheart', label: '冰心 (反噬×0.5)' },
  { id: 'buff_shield', label: '护盾 (免疫反噬)' },
  { id: 'c19_purity', label: '莹心 (最终×0.85)' },
  { id: 'c12_enmity', label: '底力 (最终×1.15)' },
  { id: 'c2_butcher', label: '解牛 (固伤+50+lvl)' },
  { id: 'c1_bjack', label: '闷棍 (固伤+体差)' },
] as const;

export const PD_SKILL_DEFS = [
  { id: 'c1_def', label: '格挡 (+防御)' },
  { id: 'c13_parry', label: '消力 (+殴熟)' },
  { id: 'c12_garrison', label: '根性 (+30%防)' },
  { id: 'c9_spirit', label: '灵力 (减耗)' },
  { id: 'buff_shield', label: '护盾 (属性归零)' },
  { id: 'c19_purity', label: '莹心 (最终×0.85)' },
] as const;

export interface CombatantInput {
  name: string;
  type: 0 | 1;
  att: number;
  def: number;
  lvl: number;
  hp: number;
  mhp: number;
  sp: number;
  msp: number;
  club: number;
  pose: number;
  tactic: number;
  inf: string;
  wepk: string;
  wepe: number;
  weps: number;
  wepsk: string;
  wp: number;
  wk: number;
  wg: number;
  wc: number;
  wd: number;
  wf: number;
  arbe: number;
  arhe: number;
  arae: number;
  arfe: number;
  arbsk: string;
  arhsk: string;
  arask: string;
  arfsk: string;
  artsk: string;
  skills: Record<string, boolean>;
}

export interface CalcOptions {
  weather: number;
  pls: number;
  isCounter: boolean;
  flucMode: 'avg' | 'max' | 'min' | 'random';
  pdefMode: 'random' | 'always' | 'never';
  edefMode: 'random' | 'always' | 'never';
  combo: number;
}

export interface DamageStep {
  category: 'phy' | 'ele' | 'fin' | 'bsh' | 'sum';
  label: string;
  formula: string;
  value: string | number;
}

export interface DamageResult {
  totalDmg: number;
  phyDmg: number;
  exDmg: number;
  backlash: number;
  hitsToKill: number;
  kills: boolean;
  steps: DamageStep[];
}

export function createDefaultAttacker(): CombatantInput {
  return {
    name: '红暮',
    type: 1,
    att: 750,
    def: 7500,
    lvl: 75,
    hp: 75000,
    mhp: 75000,
    sp: 4000,
    msp: 4000,
    club: 4,
    pose: 2,
    tactic: 3,
    inf: '',
    wepk: 'WG',
    wepe: 1750,
    weps: 9999,
    wepsk: 'rfn',
    wp: 777,
    wk: 777,
    wg: 1420,
    wc: 777,
    wd: 777,
    wf: 777,
    arbe: 3000,
    arhe: 1444,
    arae: 0,
    arfe: 0,
    arbsk: 'Ab',
    arhsk: '',
    arask: '',
    arfsk: '',
    artsk: 'H',
    skills: { c4_roar: true },
  };
}

export function createDefaultDefender(): CombatantInput {
  return {
    name: '参战者样本',
    type: 0,
    att: 150,
    def: 120,
    lvl: 30,
    hp: 2888,
    mhp: 2888,
    sp: 400,
    msp: 400,
    club: 0,
    pose: 1,
    tactic: 3,
    inf: '',
    wepk: 'WP',
    wepe: 120,
    weps: 999,
    wepsk: '',
    wp: 100,
    wk: 100,
    wg: 100,
    wc: 100,
    wd: 100,
    wf: 100,
    arbe: 888,
    arhe: 400,
    arae: 400,
    arfe: 400,
    arbsk: 'Aa',
    arhsk: '',
    arask: '',
    arfsk: '',
    artsk: 'H',
    skills: {},
  };
}

export function applyNpcTemplateToCombatant(npc: NpcTemplate, target: CombatantInput): CombatantInput {
  const skills: Record<string, boolean> = {};
  if (npc.clubskillpara && typeof npc.clubskillpara === 'object') {
    for (const skId of Object.keys(npc.clubskillpara)) {
      skills[skId] = true;
    }
  }
  return {
    ...target,
    name: npc.name || target.name,
    type: 1,
    att: Number(npc.att) || 0,
    def: Number(npc.def) || 0,
    lvl: Number(npc.lvl) || 1,
    hp: Number(npc.mhp) || 100,
    mhp: Number(npc.mhp) || 100,
    sp: Number(npc.msp) || 100,
    msp: Number(npc.msp) || 100,
    club: Number(npc.club) || 0,
    pose: Number(npc.pose) || 0,
    tactic: Number(npc.tactic) || 0,
    inf: typeof npc.inf === 'string' ? npc.inf : '',
    wepk: npc.wepk || 'WN',
    wepe: Number(npc.wepe) || 0,
    weps: Number(npc.weps) || 999,
    wepsk: npc.wepsk || '',
    wp: Number(npc.wp) || 0,
    wk: Number(npc.wk) || 0,
    wg: Number(npc.wg) || 0,
    wc: Number(npc.wc) || 0,
    wd: Number(npc.wd) || 0,
    wf: Number(npc.wf) || 0,
    arbe: Number(npc.arbe) || 0,
    arhe: Number(npc.arhe) || 0,
    arae: Number(npc.arae) || 0,
    arfe: Number(npc.arfe) || 0,
    arbsk: npc.arbsk || '',
    arhsk: npc.arhsk || '',
    arask: npc.arask || '',
    arfsk: npc.arfsk || '',
    artsk: npc.artsk || '',
    skills,
  };
}

function getFluc(mode: CalcOptions['flucMode']): number {
  if (mode === 'avg') return 0.7;
  if (mode === 'max') return 1.0;
  if (mode === 'min') return 0.4;
  return (4 + Math.floor(Math.random() * 7)) / 10;
}

function checkProc(mode: 'random' | 'always' | 'never', failRate: number): boolean {
  if (mode === 'always') return true;
  if (mode === 'never') return false;
  return Math.floor(Math.random() * 100) > failRate;
}

function extractFlags(sk: string, dict: Record<string, string>): string[] {
  const out: string[] = [];
  for (const ch of sk) {
    if (dict[ch]) {
      out.push(ch);
    }
  }
  return out;
}

function collectExFlags(c: CombatantInput, dict: Record<string, string>): string[] {
  return [
    ...extractFlags(c.wepsk, dict),
    ...extractFlags(c.arbsk, dict),
    ...extractFlags(c.arhsk, dict),
    ...extractFlags(c.arask, dict),
    ...extractFlags(c.arfsk, dict),
    ...extractFlags(c.artsk, dict),
  ];
}

function getWeaponKind(c: CombatantInput): string {
  return c.wepk.length > 1 ? c.wepk[1] : 'N';
}

function getWeaponSkill(c: CombatantInput, wepKind: string): number {
  const key = SKILL_INFO_MAP[wepKind] ?? 'wp';
  let val = c[key] || 0;
  if (c.club === 10) {
    val = Math.round(val + (c.wp + c.wk + c.wc + c.wg + c.wd + c.wf) * 0.25);
  }
  return val;
}

export function calculateDamage(
  paInput: CombatantInput,
  pdInput: CombatantInput,
  opts: CalcOptions,
  cfg: CombatCfgPayload,
  meta?: SystemMetaPayload | null
): DamageResult {
  const spkDict = meta?.itemspkinfo ?? {};
  const steps: DamageStep[] = [];
  const wepKind = getWeaponKind(paInput);
  const ws = getWeaponSkill(paInput, wepKind);
  const paEx = collectExFlags(paInput, spkDict);
  const pdEx = collectExFlags(pdInput, spkDict);

  // 1. Base Attack
  let wepeT = paInput.wepe * 2;
  if (wepKind === 'N') {
    wepeT = paInput.skills.c13_kungfu ? Math.round(ws) : Math.round((ws * 2) / 3);
  } else if (wepKind === 'G' || wepKind === 'J') {
    wepeT = paInput.wepe;
  }
  let baseAtt = paInput.att + wepeT;
  steps.push({ category: 'phy', label: '基础攻击力', formula: `att(${paInput.att}) + wepe_t(${wepeT})`, value: baseAtt });

  const wthAtk = cfg.weather_attack_modifier?.[opts.weather] ?? 0;
  const plsAtk = cfg.pls_attack_modifier?.[opts.pls] ?? 0;
  const poseAtk = !opts.isCounter ? (cfg.pose_attack_modifier?.[paInput.pose] ?? 0) : 0;
  const tacAtk = opts.isCounter ? (cfg.tactic_attack_modifier?.[paInput.tactic] ?? 0) : 0;
  const atkPct = Math.max(1, 100 + wthAtk + plsAtk + poseAtk + tacAtk);

  let infAtkPct = 100;
  for (const [k, mult] of Object.entries(cfg.inf_att_p ?? { a: 0.65, u: 0.4 })) {
    if (paInput.inf.includes(k)) {
      infAtkPct *= mult;
    }
  }
  baseAtt = Math.max(1, Math.round(baseAtt * (atkPct / 100) * (infAtkPct / 100)));
  steps.push({
    category: 'phy',
    label: '攻击力修正',
    formula: `天气${wthAtk}% + 地点${plsAtk}% + 姿态${poseAtk}% + 策略${tacAtk}% · 受伤${Math.round(infAtkPct)}%`,
    value: baseAtt,
  });

  // 2. Base Defense
  const equipDef = (pdInput.arbe || 0) + (pdInput.arhe || 0) + (pdInput.arae || 0) + (pdInput.arfe || 0);
  let effEquip = equipDef;
  let shockTriggered = false;
  if (paEx.includes('N') && checkProc('random', 100 - (cfg.specialrate?.N ?? 40))) {
    shockTriggered = true;
    effEquip = Math.round(equipDef / 2);
  }
  let skDef = 0;
  if (pdInput.skills.c1_def) skDef += Math.min(500, (3 * pdInput.wepe) / 100);
  if (pdInput.skills.c13_parry) skDef += pdInput.wp || 0;
  let baseDef = pdInput.def + effEquip + skDef;
  steps.push({
    category: 'phy',
    label: '基础防御力',
    formula: `def(${pdInput.def}) + 装备(${effEquip}${shockTriggered ? ' [冲击半减]' : ''})${skDef ? ` + 技能(${Math.round(skDef)})` : ''}`,
    value: baseDef,
  });

  const wthDef = cfg.weather_defend_modifier?.[opts.weather] ?? 0;
  const plsDef = cfg.pls_defend_modifier?.[opts.pls] ?? 0;
  const poseDef = !opts.isCounter ? (cfg.pose_defend_modifier?.[pdInput.pose] ?? 0) : 0;
  const tacDef = opts.isCounter ? (cfg.tactic_defend_modifier?.[pdInput.tactic] ?? 0) : 0;
  const defPct = Math.max(1, 100 + wthDef + plsDef + poseDef + tacDef);
  let infDefPct = 100;
  for (const [k, mult] of Object.entries(cfg.inf_def_p ?? { b: 0.65, i: 0.8, w: 0.65 })) {
    if (pdInput.inf.includes(k)) {
      infDefPct *= mult;
    }
  }
  baseDef = Math.round(baseDef * (defPct / 100) * (infDefPct / 100));
  if (pdInput.skills.c12_garrison) {
    baseDef = Math.round(baseDef * 1.3);
  }
  baseDef = Math.max(1, baseDef);
  steps.push({
    category: 'phy',
    label: '防御力修正',
    formula: `天气${wthDef}% + 地点${plsDef}% + 姿态${poseDef}% + 策略${tacDef}% · 受伤${Math.round(infDefPct)}%`,
    value: baseDef,
  });

  // 3. Original Physical Damage + Fixed Damage
  const skillDmg = cfg.skill_dmg?.[wepKind] ?? 0.5;
  const dfluc = cfg.dmg_fluc?.[wepKind] ?? 15;
  const fluc = getFluc(opts.flucMode);
  let dmg = Math.round((baseAtt / baseDef) * ws * skillDmg * ((100 + Math.max(0, dfluc)) / 100) * fluc);
  steps.push({
    category: 'phy',
    label: '原始物理伤害',
    formula: `(${baseAtt}/${baseDef}) × 熟练${ws} × 系数${skillDmg} × 浮动${fluc.toFixed(2)}`,
    value: dmg,
  });

  if (wepKind === 'J') {
    const fix = Math.round((paInput.wepe * 2) / 3) + Math.round(paInput.mhp / 3);
    dmg += fix;
    steps.push({ category: 'phy', label: 'J武器固定伤害', formula: `wepe*2/3 + mhp/3`, value: fix });
  } else if (wepKind === 'F') {
    dmg += paInput.wepe;
    steps.push({ category: 'phy', label: 'F武器固定伤害', formula: `wepe(${paInput.wepe})`, value: paInput.wepe });
  }

  // 4. Multipliers (Attacker + Defender)
  const phyMultipliers: number[] = [];
  if (wepKind === 'F') {
    let spRatio = paInput.club === 9 ? 0.2 : 0.25;
    if (paInput.skills.c9_spirit) spRatio *= 0.5;
    const spMax = Math.max(1, spRatio * paInput.wepe);
    const spCost = Math.min(spMax, Math.max(0, paInput.sp - 1));
    const factor = paInput.type ? 0.5 : 0.5 + Math.round(((spCost / spMax) / 2) * 10) / 10;
    phyMultipliers.push(Math.round(factor * 100) / 100);
    steps.push({ category: 'phy', label: '灵力武器威力', formula: `SP ${Math.ceil(spCost)}/${Math.round(spMax)}`, value: `${Math.round(factor * 100)}%` });
  }

  if (opts.combo > 1) {
    const comboMult = opts.combo === 2 ? 2 : opts.combo === 3 ? 2.8 : 2.8 + (opts.combo - 3) * 0.6;
    phyMultipliers.push(comboMult);
    steps.push({ category: 'phy', label: `${opts.combo}连击`, formula: `×${comboMult}`, value: `×${comboMult}` });
  }

  const skillMults: Array<[string, string, number]> = [
    ['c1_crit', '猛击', 1.5],
    ['c9_lb', '必杀', 2.0],
    ['c3_potential', '潜能', 1.2],
    ['c4_roar', '咆哮(物理)', 1.2],
    ['c4_aiming', '瞄准', 1.15],
    ['c4_sniper', '穿杨', 1.15],
    ['c10_decons', '解构', 1.15],
  ];
  for (const [key, label, mult] of skillMults) {
    if (paInput.skills[key]) {
      phyMultipliers.push(mult);
      steps.push({ category: 'phy', label, formula: `×${mult}`, value: `×${mult}` });
    }
  }
  if (paInput.skills.c13_master && wepKind !== 'N') {
    phyMultipliers.push(0.7);
    steps.push({ category: 'phy', label: '宗师(武器减伤)', formula: '×0.7', value: '×0.7' });
  }
  if (pdInput.wepk[1] === 'J') {
    phyMultipliers.push(1.5);
    steps.push({ category: 'phy', label: 'J武器受击加伤', formula: '×1.5', value: '×1.5' });
  }

  let phyDefFlag: number | null = null;
  if (pdEx.includes('B') && checkProc(opts.pdefMode, 100 - (cfg.specialrate?.B ?? 95))) {
    if (paInput.skills.c7_emp) {
      steps.push({ category: 'phy', label: '脉冲无效化伤害抹消', formula: '', value: '穿透!' });
    } else {
      phyDefFlag = 2;
      phyMultipliers.push(0);
      steps.push({ category: 'phy', label: '伤害抹消(B)', formula: '×0', value: '0' });
    }
  }
  if (phyDefFlag === null && pdEx.includes('A') && checkProc(opts.pdefMode, 10)) {
    phyDefFlag = 1;
    phyMultipliers.push(0.5);
    steps.push({ category: 'phy', label: '全系防御(A)', formula: '×0.5', value: '半减' });
  }
  if (phyDefFlag === null) {
    const dk = cfg.def_kind?.[wepKind];
    if (dk && pdEx.includes(dk) && checkProc(opts.pdefMode, 10)) {
      phyDefFlag = 1;
      phyMultipliers.push(0.5);
      steps.push({ category: 'phy', label: `${spkDict[dk] ?? dk}防御`, formula: '×0.5', value: '半减' });
    }
  }
  if (pdEx.includes('l')) {
    phyMultipliers.push(0.5);
    steps.push({ category: 'phy', label: '热恋(l)', formula: '×0.5', value: '×0.5' });
  }
  if (pdEx.includes('g')) {
    phyMultipliers.push(0.5);
    steps.push({ category: 'phy', label: '同志(g)', formula: '×0.5', value: '×0.5' });
  }

  if (phyMultipliers.includes(0)) {
    dmg = 0;
  } else {
    for (const m of phyMultipliers) {
      dmg = Math.round(dmg * m);
    }
  }
  const phyDmg = Math.max(1, dmg);
  dmg = phyDmg;
  steps.push({ category: 'phy', label: '最终物理伤害', formula: '', value: phyDmg });

  // 5. Elemental Damage
  const exAttackList = cfg.ex_attack ?? ['p', 'u', 'i', 'd', 'e', 'w', 'f', 'k'];
  const paExAtk = paEx.filter((k) => exAttackList.includes(k));
  let exDmg = 0;

  if (paExAtk.length > 0) {
    let exDefFlag: number | string[] | null = null;
    if (pdEx.includes('b') && checkProc(opts.edefMode, 100 - (cfg.specialrate?.b ?? 95))) {
      if (paInput.skills.c7_emp) {
        steps.push({ category: 'ele', label: '脉冲无效化属抹', formula: '', value: '穿透!' });
      } else {
        exDefFlag = 2;
      }
    }
    if (exDefFlag === null && pdEx.includes('a') && checkProc(opts.edefMode, 10)) {
      exDefFlag = 1;
    }
    if (exDefFlag === null) {
      const singles: string[] = [];
      for (const ex of paExAtk) {
        const dk = cfg.ex_def_kind?.[ex];
        if (dk && pdEx.includes(dk) && checkProc(opts.edefMode, 10)) {
          singles.push(ex);
        }
      }
      if (singles.length > 0) exDefFlag = singles;
    }
    if (paEx.includes('y') && !checkProc(opts.edefMode, 100 - (cfg.specialrate?.y ?? 30))) {
      exDefFlag = 0;
      steps.push({ category: 'ele', label: '破格(属穿)', formula: '无视属防', value: '穿透' });
    }
    if (paInput.skills.c2_raiding && exDefFlag && exDefFlag !== 2) {
      exDefFlag = 0;
      steps.push({ category: 'ele', label: '强袭(无视属防)', formula: '', value: '穿透' });
    }

    if (exDefFlag === 2) {
      exDmg = paExAtk.length;
      steps.push({ category: 'ele', label: '属性抹消', formula: `每种固定 1 点`, value: exDmg });
    } else {
      for (const ex of paExAtk) {
        let ed =
          (cfg.ex_base_dmg?.[ex] ?? 10) +
          paInput.wepe / (cfg.ex_wep_dmg?.[ex] ?? 10) +
          ws / (cfg.ex_skill_dmg?.[ex] ?? 20);
        if (cfg.ex_good_wep?.[ex] === wepKind) {
          ed *= 2;
        }
        const cap = cfg.ex_max_dmg?.[ex] ?? 0;
        if (cap > 0 && ed > cap) ed = cap;

        const exFluc = cfg.ex_dmg_fluc?.[ex] ?? 15;
        const f = getFluc(opts.flucMode);
        ed = Math.round(ed * ((100 + exFluc) / 100) * f);

        const exInf = cfg.ex_inf?.[ex];
        if (exInf && pdInput.inf.includes(exInf)) {
          ed = Math.round(ed * (cfg.ex_inf_punish?.[ex] ?? 1));
        }
        if (paInput.skills.c7_overload) ed = Math.round(ed * 1.5);
        if (exDefFlag === 1 || (Array.isArray(exDefFlag) && exDefFlag.includes(ex))) {
          ed = Math.round(ed * 0.5);
        }
        if (pdInput.skills.buff_shield) ed = 0;

        steps.push({
          category: 'ele',
          label: `${EX_DMG_NAME[ex] ?? ex}属性伤害`,
          formula: `系数浮动 ×${f.toFixed(2)}`,
          value: ed,
        });
        exDmg += ed;
      }
      if (paInput.skills.c4_roar) {
        exDmg = Math.round(exDmg * 1.8);
        steps.push({ category: 'ele', label: '咆哮(属性)', formula: '×1.8', value: exDmg });
      }
      if (paInput.skills.c8_expert) {
        exDmg = Math.round(exDmg * 1.2);
        steps.push({ category: 'ele', label: '特攻', formula: '×1.2', value: exDmg });
      }
    }
    dmg += exDmg;
  }

  // 6. Final Damage Adjustments
  if (paInput.skills.c2_raiding) dmg = Math.round(dmg * 1.1);
  if (paInput.skills.c12_enmity) dmg = Math.round(dmg * 1.15);
  if (paInput.skills.c19_purity) dmg = Math.round(dmg * 0.85);
  if (pdInput.skills.c19_purity) dmg = Math.round(dmg * 0.85);
  if (paInput.skills.c2_butcher) dmg += 50 + paInput.lvl;
  if (paInput.skills.c1_bjack) dmg += Math.max(0, pdInput.msp - pdInput.sp);
  if (pdEx.includes('h') && dmg >= 1950 && checkProc('random', 20)) {
    dmg = Math.round(dmg * 0.5);
    steps.push({ category: 'fin', label: '伤害制御(h)', formula: '≥1950 时 ×0.5', value: dmg });
  }

  dmg = Math.max(0, dmg);

  // 7. Backlash
  let backlash = 0;
  if (dmg >= 1000) {
    if (dmg < 2000) backlash = Math.floor(paInput.hp / 2);
    else if (dmg < 5000) backlash = Math.floor((paInput.hp * 2) / 3);
    else backlash = Math.floor((paInput.hp * 4) / 5);

    if (paEx.includes('H') && !paInput.skills.c7_emp) {
      backlash = Math.floor(backlash / 10);
    }
    if (paInput.skills.buff_shield) backlash = 0;
    if (paInput.skills.c9_iceheart) backlash = Math.floor(backlash * 0.5);
    steps.push({ category: 'bsh', label: '反噬伤害', formula: `${paInput.name} 自伤`, value: backlash });
  }

  steps.unshift({
    category: 'sum',
    label: '武器判定',
    formula: `${wepKind} 系 · 有效熟练 ${ws} · 系数 ${skillDmg}`,
    value: opts.isCounter ? '反击' : '先制',
  });

  const kills = dmg >= pdInput.hp;
  const hitsToKill = dmg > 0 ? Math.ceil(pdInput.hp / dmg) : 9999;

  return { totalDmg: dmg, phyDmg, exDmg, backlash, hitsToKill, kills, steps };
}
