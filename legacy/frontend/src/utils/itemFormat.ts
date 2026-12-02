import type { SystemMetaPayload } from '@contracts';

const AMMO_KIND_LABELS: Record<string, string> = {
  GBr: '机枪弹药',
  GBi: '气体弹药',
  GBh: '重型弹药',
  GBe: '能源弹药',
  GB: '手枪弹药',
};

export function formatItemCategory(kind: string, meta?: SystemMetaPayload | null): string {
  if (!kind) {
    return '未知';
  }
  if (kind.startsWith('GB') && AMMO_KIND_LABELS[kind]) {
    return AMMO_KIND_LABELS[kind];
  }

  const dict = meta?.iteminfo ?? {};
  let label = kind;
  for (let len = 1; len <= kind.length; len++) {
    const sub = kind.slice(0, len);
    if (dict[sub]) {
      label = dict[sub];
      break;
    }
  }

  if (kind.startsWith('TO')) {
    label += '（已埋设）';
  } else if (kind.startsWith('TN')) {
    label += '（可拾取）';
  } else if (kind.startsWith('P')) {
    label += kind.endsWith('2') ? '（猛毒）' : '（有毒）';
  }
  return label;
}

export interface PropToken {
  code: string;
  label: string;
}

export function formatItemProps(sk: string | undefined | null, meta?: SystemMetaPayload | null): PropToken[] {
  if (!sk) {
    return [];
  }
  const dict = meta?.itemspkinfo ?? {};
  const list: PropToken[] = [];
  for (const ch of sk) {
    if (dict[ch]) {
      list.push({ code: ch, label: dict[ch] });
    } else if (ch === '^') {
      list.push({ code: '^', label: '扩展背包' });
    }
  }
  return list;
}

export function parseGridCoord(xy: string | undefined): { col: number; row: number } | null {
  if (!xy) {
    return null;
  }
  const m = /^([A-J])-(\d+)$/i.exec(xy.trim());
  if (!m) {
    return null;
  }
  const col = m[1].toUpperCase().charCodeAt(0) - 65; // A..J => 0..9
  const row = Number.parseInt(m[2], 10) - 1; // 1..10 => 0..9
  if (col < 0 || col > 9 || row < 0 || row > 9) {
    return null;
  }
  return { col, row };
}
