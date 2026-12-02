import type {
  BagItemView,
  EquipSlotView,
  RecipeDef,
  SpecialCraftCatalog,
  WepChangeRecipeDef,
} from './types';

let cachedSpecialCraft: SpecialCraftCatalog | null = null;
let inflightSpecialCraft: Promise<SpecialCraftCatalog | null> | null = null;

export async function loadSpecialCraftCatalog(): Promise<SpecialCraftCatalog | null> {
  if (cachedSpecialCraft) return cachedSpecialCraft;
  if (!inflightSpecialCraft) {
    inflightSpecialCraft = fetch('/api/config/special-craft')
      .then((res) => (res.ok ? (res.json() as Promise<SpecialCraftCatalog>) : null))
      .then((data) => {
        if (data) cachedSpecialCraft = data;
        return data;
      })
      .catch(() => null)
      .finally(() => {
        inflightSpecialCraft = null;
      });
  }
  return inflightSpecialCraft;
}

export function extractStar(kind: string): number {
  let star = 0;
  for (let i = 0; i < kind.length; i++) {
    const ch = kind.charCodeAt(i);
    if (ch >= 48 && ch <= 57) {
      star = star * 10 + (ch - 48);
    }
  }
  return star;
}

export function processMixName(name: string): string {
  let n = name
    .trim()
    .replace(/锋利的/g, '')
    .replace(/电气/g, '')
    .replace(/毒性/g, '')
    .replace(/-改/g, '')
    .replace(/钉棍棒/g, '棍棒');
  if (n.includes('小黄的')) {
    n = n.replace(/\[\+\d+\]/g, '');
  }
  return n.trim();
}

export function isValidOverlayMaterial(it: Pick<BagItemView, 'name' | 'kind' | 'stack' | 'flags'>, star: number): boolean {
  if (star <= 0 || it.stack === 0 || !it.name.trim()) return false;
  if (it.flags?.includes('J')) return true;
  if (it.name.includes('-仮')) return false;
  const m = it.name.match(/★(\d+)/);
  if (!m) return false;
  return Number.parseInt(m[1], 10) === star;
}

export interface MixCandidateView {
  type: 'normal' | 'synchro' | 'overlay';
  recipeIdx: number;
  class?: string;
  stuff: string[];
  result: RecipeDef['result'];
}

function synchroRequirementsMet(
  items: BagItemView[],
  procNames: string[],
  tunerIdx: number,
  reqTuner?: string,
  reqMaterials?: string[],
): boolean {
  const checkToken = (rawTok: string): boolean => {
    const tok = rawTok.trim();
    if (!tok || tok === '-1') return true;
    if (tok === 'st') {
      return tunerIdx >= 0 && Boolean(items[tunerIdx]?.flags?.includes('s'));
    }
    if (tok.startsWith('sm')) {
      const smNum = Number.parseInt(tok.slice(2), 10);
      if (!Number.isFinite(smNum) || items.length <= smNum) return false;
      return items.every((it, idx) => idx === tunerIdx || Boolean(it.flags?.includes('s')));
    }
    return procNames.includes(tok);
  };

  if (reqTuner && reqTuner.trim() && reqTuner.trim() !== '-1') {
    for (const part of reqTuner.split('+')) {
      if (!checkToken(part)) return false;
    }
  }
  for (const mat of reqMaterials ?? []) {
    if (!checkToken(mat)) return false;
  }
  return true;
}

export function evaluateBagSelection(
  items: BagItemView[],
  recipes: RecipeDef[],
  specialCraft: SpecialCraftCatalog | null,
): MixCandidateView[] {
  if (items.length < 2 || items.some((it) => !it.name.trim() || it.stack === 0)) {
    return [];
  }
  const rawNames = items.map((it) => it.name.trim());
  const procNames = items.map((it) => processMixName(it.name));
  const out: MixCandidateView[] = [];

  // 1. Normal recipes
  const haveSorted = [...procNames].sort();
  for (let idx = 0; idx < recipes.length; idx++) {
    const rec = recipes[idx];
    if (rec.stuff.length !== haveSorted.length) continue;
    const wantSorted = rec.stuff.map((s) => s.trim()).sort();
    if (wantSorted.every((v, i) => v === haveSorted[i])) {
      out.push({
        type: 'normal',
        recipeIdx: idx,
        class: rec.class,
        stuff: [...rec.stuff],
        result: rec.result,
      });
    }
  }

  if (!specialCraft) return out;

  // 2. Synchro (itemmix_sync_check)
  let totalStar = 0;
  let tunerIdx = -1;
  let tunerCount = 0;
  let synValid = true;
  for (let i = 0; i < items.length; i++) {
    const st = extractStar(items[i].kind);
    if (st <= 0) {
      synValid = false;
      break;
    }
    totalStar += st;
    if (items[i].flags?.includes('s')) {
      tunerCount++;
      tunerIdx = i;
    }
  }
  if (synValid && totalStar > 0 && tunerCount === 1) {
    for (let idx = 0; idx < (specialCraft.synchro?.length ?? 0); idx++) {
      const rec = specialCraft.synchro[idx];
      if (rec.star !== totalStar) continue;
      if (!synchroRequirementsMet(items, procNames, tunerIdx, rec.reqTuner, rec.reqMaterials)) continue;
      out.push({
        type: 'synchro',
        recipeIdx: idx,
        class: 'ocg',
        stuff: rawNames,
        result: rec.result,
      });
    }
  }

  // 3. Overlay / XYZ (itemmix_overlay_check)
  let ovlStar = 0;
  let ovlValid = true;
  for (const it of items) {
    const st = extractStar(it.kind);
    if (st <= 0 || !isValidOverlayMaterial(it, st)) {
      ovlValid = false;
      break;
    }
    if (ovlStar === 0) ovlStar = st;
    else if (ovlStar !== st) {
      ovlValid = false;
      break;
    }
  }
  if (ovlValid && ovlStar > 0) {
    for (let idx = 0; idx < (specialCraft.overlay?.length ?? 0); idx++) {
      const rec = specialCraft.overlay[idx];
      if (rec.star === ovlStar && rec.materialCount === items.length) {
        out.push({
          type: 'overlay',
          recipeIdx: idx,
          class: 'ocg',
          stuff: rawNames,
          result: rec.result,
        });
      }
    }
  }

  return out;
}

export interface ReadySpecialMixGroup {
  key: string;
  type: 'synchro' | 'overlay';
  bagSlots: number[];
  materialNames: string[];
  star: number;
  candidates: MixCandidateView[];
}

export function scanReadySpecialMixGroups(
  inventory: BagItemView[],
  recipes: RecipeDef[],
  specialCraft: SpecialCraftCatalog | null,
): ReadySpecialMixGroup[] {
  if (!specialCraft) return [];
  const validItems = inventory.filter((it) => it.name.trim() !== '' && it.stack !== 0);
  if (validItems.length < 2) return [];

  const groups: ReadySpecialMixGroup[] = [];
  const n = validItems.length;
  for (let mask = 1; mask < 1 << n; mask++) {
    const subset: BagItemView[] = [];
    for (let i = 0; i < n; i++) {
      if ((mask & (1 << i)) !== 0) subset.push(validItems[i]);
    }
    if (subset.length < 2) continue;

    const cands = evaluateBagSelection(subset, recipes, specialCraft).filter((c) => c.type !== 'normal');
    if (cands.length === 0) continue;

    const byType: Record<'synchro' | 'overlay', MixCandidateView[]> = { synchro: [], overlay: [] };
    for (const c of cands) {
      if (c.type === 'synchro' || c.type === 'overlay') {
        byType[c.type].push(c);
      }
    }
    for (const typ of ['synchro', 'overlay'] as const) {
      if (byType[typ].length === 0) continue;
      const star = typ === 'overlay'
        ? extractStar(subset[0].kind)
        : subset.reduce((sum, it) => sum + extractStar(it.kind), 0);
      groups.push({
        key: `${typ}:${subset.map((it) => it.slot).join(',')}`,
        type: typ,
        bagSlots: subset.map((it) => it.slot),
        materialNames: subset.map((it) => it.name),
        star,
        candidates: byType[typ],
      });
    }
  }
  return groups;
}

export function getWepChangeInfo(
  item: Pick<BagItemView | EquipSlotView, 'templateId' | 'name' | 'originName'> | undefined | null,
  specialCraft: SpecialCraftCatalog | null,
): WepChangeRecipeDef | null {
  if (!item || !specialCraft?.wepchange?.length) return null;
  if (item.templateId) {
    const byId = specialCraft.wepchange.find((wc) => wc.fromTemplateId === item.templateId);
    if (byId) return byId;
  }
  const nm = item.name?.trim();
  if (nm) {
    const byName = specialCraft.wepchange.find((wc) => wc.from?.trim() === nm);
    if (byName) return byName;
  }
  const orig = item.originName?.trim();
  if (orig) {
    const byOrig = specialCraft.wepchange.find((wc) => wc.from?.trim() === orig);
    if (byOrig) return byOrig;
  }
  return null;
}
