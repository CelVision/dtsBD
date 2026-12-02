export interface FlagBadge {
  code: string;
  label: string;
}

const ITEM_KIND_MAP: Record<string, string> = {
  // 复合与常规武器（对照原版 resources_1.php $iteminfo）
  WGK: '枪刃',
  WCF: '符札',
  WCP: '重物',
  WKF: '灵刃',
  WKP: '重剑',
  WFK: '魔刃',
  WDG: '巨炮',
  WDF: '落魂',
  WQ: '？？？？',
  WN: '空手',
  WK: '锐器',
  WP: '钝器',
  WG: '远程兵器',
  WJ: '重型枪械',
  WC: '投掷兵器',
  WD: '爆炸物',
  WF: '灵力兵器',
  WB: '弓',
  // 防具
  DB: '身体装备',
  DH: '头部装备',
  DA: '手臂装备',
  DF: '腿部装备',
  DN: '内衣',
  // 饰品
  Ag: '同志饰物',
  Al: '热恋饰物',
  AA: '数据护盾',
  AB: '毒物中和',
  Ah: '饰物',
  Ac: '饰物',
  A: '饰物',
  // 恢复与补给
  HH: '生命恢复',
  HS: '体力恢复',
  HB: '命体恢复',
  HR: '怒气增加',
  HM: '歌魂增加',
  HT: '歌魂恢复',
  PH: '毒·生命恢复',
  PS: '毒·体力恢复',
  PB: '毒·命体恢复',
  PR: '毒·怒气',
  PM: '毒·歌魂',
  PT: '毒·歌魂',
  // 药物与强化
  MA: '攻熟提升',
  MD: '全防提升',
  ME: '经验药物',
  MH: '生命药物',
  MS: '技能提升',
  MV: '秘籍',
  M: '强化药物',
  Ca: '异常药剂',
  Ce: '麻痹药剂',
  Ci: '解冻药剂',
  Cp: '解毒药剂',
  Cu: '烫伤药剂',
  Cw: '清醒药剂',
  C: '药剂',
  // 弹药
  GBr: '机枪弹药',
  GBi: '气体弹药',
  GBh: '重型弹药',
  GBe: '能源弹药',
  GB: '手枪弹药',
  GA: '箭矢',
  // 特殊与道具
  EE: '电脑设备',
  EW: '天气控制',
  ER: '探测仪器',
  U: '扫雷设备',
  TN: '陷阱',
  TO: '陷阱',
  T: '陷阱',
  XA: '代码残片·绿',
  XB: '代码残片·紫',
  XC: '代码残片·黄',
  XX: '杀意已决',
  XY: '杀意未决',
  X: '合成专用',
  Y: '特殊',
  Z: '特殊',
  ZB: '称号卡',
  ZA: '代码漏洞',
  BE: '电池',
  BR: '电池',
  B: '电池',
  ygo: '卡包',
  fy: '礼物盒',
  ps: '技能书页',
  p: '礼物',
  N: '无',
  ss: '歌词卡片',
  VV: '技能书籍',
  VS: '技能书',
  V: '技能书籍',
  '🥚': '代码片段',
  '🎆': '余烬',
};

const SORTED_KIND_PREFIXES = Object.keys(ITEM_KIND_MAP).sort((a, b) => b.length - a.length);

const SLOT_DEFAULT_LABELS: Record<string, string> = {
  weapon: '主手武器',
  body: '身体装备',
  head: '头部装备',
  arm: '手臂装备',
  foot: '腿部装备',
  accessory: '饰物',
};

const WEAPON_KEY_LABELS: Record<string, string> = {
  WK: '斩系（锐器）',
  WP: '殴系（钝器）',
  WN: '空手',
  WG: '射系（远程）',
  WJ: '重型射系',
  WC: '投系（投掷）',
  WD: '爆系（爆炸物）',
  WF: '灵系（灵力）',
  WB: '弓系',
  WQ: '？？？？',
};

const WEAPON_SHORT_LABELS: Record<string, string> = {
  WK: '斩',
  WP: '殴',
  WN: '手',
  WG: '射',
  WJ: '重射',
  WC: '投',
  WD: '爆',
  WF: '灵',
  WB: '弓',
  WQ: '？',
  WGK: '枪刃',
  WCF: '符札',
  WCP: '重物',
  WKF: '灵刃',
  WKP: '重剑',
  WFK: '魔刃',
  WDG: '巨炮',
  WDF: '落魂',
};

export function weaponKeyLabel(key?: string): string {
  const k = (key ?? '').trim();
  if (!k) return '空手';
  if (WEAPON_KEY_LABELS[k]) return WEAPON_KEY_LABELS[k];
  for (const prefix of Object.keys(WEAPON_KEY_LABELS).sort((a, b) => b.length - a.length)) {
    if (k.startsWith(prefix)) return WEAPON_KEY_LABELS[prefix];
  }
  return '兵器';
}

export function weaponShortLabel(key?: string): string {
  const k = (key ?? '').trim();
  if (!k) return '手';
  if (WEAPON_SHORT_LABELS[k]) return WEAPON_SHORT_LABELS[k];
  for (const prefix of Object.keys(WEAPON_SHORT_LABELS).sort((a, b) => b.length - a.length)) {
    if (k.startsWith(prefix)) return WEAPON_SHORT_LABELS[prefix];
  }
  return '器';
}

export function ammoKindLabel(kind?: string): string {
  const k = (kind ?? '').trim();
  if (!k) return '弹药';
  return ITEM_KIND_MAP[k] ?? '弹药';
}

export function itemKindLabel(kind?: string, fallbackSlot?: string): string {
  const k = (kind ?? '').trim();
  if (k) {
    if (ITEM_KIND_MAP[k]) {
      return ITEM_KIND_MAP[k];
    }
    for (const prefix of SORTED_KIND_PREFIXES) {
      if (k.startsWith(prefix)) {
        return ITEM_KIND_MAP[prefix];
      }
    }
    return '特殊物品';
  }
  if (fallbackSlot && SLOT_DEFAULT_LABELS[fallbackSlot]) {
    return SLOT_DEFAULT_LABELS[fallbackSlot];
  }
  return '空';
}

const ITEM_FLAG_MAP: Record<string, string> = {
  A: '全系防御',
  a: '属性防御',
  B: '伤害抹消',
  b: '属性抹消',
  C: '防投',
  c: '重击辅助',
  D: '防爆',
  d: '爆炸',
  E: '绝缘',
  e: '电击',
  F: '防符',
  f: '灼焰',
  G: '防弹',
  g: '同志',
  H: 'HP制御',
  h: '伤害制御',
  I: '防冻',
  i: '冻气',
  J: '超量素材',
  j: '多重',
  K: '防斩',
  k: '冰华',
  L: '致残',
  l: '热恋',
  M: '陷阱探测',
  m: '陷阱迎击',
  N: '冲击',
  n: '贯穿',
  o: '一发',
  P: '防殴',
  p: '带毒',
  q: '防毒',
  R: '混沌',
  r: '连击',
  S: '消音',
  s: '调整',
  U: '防火',
  u: '火焰',
  V: '诅咒',
  v: '灵魂绑定',
  W: '隔音',
  w: '音波',
  X: '直死',
  x: '奇迹',
  y: '破格',
  Z: '菁英/可强化',
  z: '天然',
  '-': '精神抽取',
  '*': '灵魂抽取',
  '+': '技能抽取',
  '^': '背包',
};

export function formatItemFlags(flags?: string[]): FlagBadge[] {
  if (!flags || flags.length === 0) return [];
  const out: FlagBadge[] = [];
  for (const code of flags) {
    if (!code) continue;
    out.push({
      code,
      label: ITEM_FLAG_MAP[code] ?? code,
    });
  }
  return out;
}

export function formatDurability(stack?: number, kind?: string): string {
  if (stack === undefined || stack === null) return '-';
  if (kind && (kind.startsWith('WG') || kind.startsWith('WJ'))) {
    if (stack <= 0) return '0(空)';
    return String(stack);
  }
  if (stack < 0) return '∞';
  return String(stack);
}
