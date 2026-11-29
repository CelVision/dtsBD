export interface FlagBadge {
  code: string;
  label: string;
}

const ITEM_KIND_MAP: Record<string, string> = {
  // 复合与常规武器
  WGK: '枪刃',
  WCF: '符札',
  WCP: '重物',
  WKF: '灵刃',
  WKP: '重剑',
  WFK: '魔刃',
  WDG: '巨炮',
  WDF: '落魂',
  WN: '空手',
  WK: '斩系武器',
  WP: '殴系武器',
  WG: '射系武器',
  WJ: '重型枪械',
  WC: '投系武器',
  WD: '爆系武器',
  WF: '灵系武器',
  WB: '弓箭兵器',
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
  ME: '经验药物',
  MH: '生命药物',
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
  T: '陷阱',
  X: '合成专用',
  Y: '特殊',
  Z: '特殊',
  ZB: '称号卡',
  ZA: '代码漏洞',
  ss: '歌词卡片',
  B: '电池',
  V: '技能书籍',
  VV: '技能书籍',
  VS: '技能书',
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
    return k;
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

export function formatDurability(stack?: number): string {
  if (stack === undefined || stack === null) return '-';
  if (stack < 0) return '∞';
  return String(stack);
}
