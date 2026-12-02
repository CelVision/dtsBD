import { reactive } from 'vue';

export type DragSourceKind = 'bag' | 'ground' | 'corpse' | 'chest';

export interface DragItemPreview {
  templateId?: string;
  itemId?: string;
  originName?: string;
  enhanceLv?: number;
  behaviorId?: string;
  name: string;
  kind: string;
  effect: number;
  stack: number;
  flags?: string[];
  isEquipment?: boolean;
  isAmmo?: boolean;
}

export interface MergePreviewResult {
  canMerge: boolean;
  willTurnPoison: boolean;
  anyPoison: boolean;
}

export function isFoodSupplyKind(kind: string): boolean {
  return (
    kind.startsWith('HH') ||
    kind.startsWith('HS') ||
    kind.startsWith('HB') ||
    kind.startsWith('HR')
  );
}

export function isPoisonFoodKind(kind: string): boolean {
  return (
    kind === 'P' ||
    kind.startsWith('PH') ||
    kind.startsWith('PS') ||
    kind.startsWith('PB') ||
    kind.startsWith('PR') ||
    kind.startsWith('PM')
  );
}

export function isAutoWeaponMergeKind(kind: string): boolean {
  return kind.startsWith('WC') || kind.startsWith('WD') || kind.startsWith('WF');
}

function mergeFamilyForKind(it?: Pick<DragItemPreview, 'name' | 'kind' | 'stack' | 'behaviorId'> | null): 'food' | 'normal' | '' {
  if (!it || !it.name?.trim() || !(it.stack > 0)) {
    return '';
  }
  if (it.behaviorId === 'story_deferred') {
    return '';
  }
  const k = it.kind || '';
  if (isFoodSupplyKind(k) || isPoisonFoodKind(k)) {
    return 'food';
  }
  if (
    k.startsWith('HM') ||
    k.startsWith('HT') ||
    isAutoWeaponMergeKind(k) ||
    k.startsWith('GA') ||
    k.startsWith('GB') ||
    k.startsWith('TN')
  ) {
    return 'normal';
  }
  const first = k[0];
  if (first === 'C' || first === 'M' || first === 'V' || first === 'B' || first === 'Y') {
    return 'normal';
  }
  return '';
}

function flagsEqualUnordered(a?: string[], b?: string[]): boolean {
  const arrA = a ?? [];
  const arrB = b ?? [];
  if (arrA.length !== arrB.length) return false;
  if (arrA.length === 0) return true;
  const counts = new Map<string, number>();
  for (const tok of arrA) {
    counts.set(tok, (counts.get(tok) ?? 0) + 1);
  }
  for (const tok of arrB) {
    const n = counts.get(tok) ?? 0;
    if (n <= 0) return false;
    if (n === 1) counts.delete(tok);
    else counts.set(tok, n - 1);
  }
  return counts.size === 0;
}

export function canMergeItemsPreview(
  dst?: DragItemPreview | null,
  src?: DragItemPreview | null,
  allowPoisonMix = true,
): MergePreviewResult {
  const none: MergePreviewResult = { canMerge: false, willTurnPoison: false, anyPoison: false };
  if (!dst || !src) return none;
  const f1 = mergeFamilyForKind(dst);
  const f2 = mergeFamilyForKind(src);
  if (!f1 || f1 !== f2) return none;
  if (dst.templateId && src.templateId && dst.templateId !== src.templateId) return none;
  if (dst.name !== src.name) return none;
  if ((dst.originName || dst.name) !== (src.originName || src.name)) return none;
  if (dst.effect !== src.effect || (dst.enhanceLv ?? 0) !== (src.enhanceLv ?? 0)) return none;
  if (!flagsEqualUnordered(dst.flags, src.flags)) return none;

  if (f1 === 'food') {
    const pDst = isPoisonFoodKind(dst.kind);
    const pSrc = isPoisonFoodKind(src.kind);
    if (!pDst && !pSrc) {
      return { canMerge: dst.kind === src.kind, willTurnPoison: false, anyPoison: false };
    }
    if (!allowPoisonMix) {
      return { canMerge: pDst && pSrc && dst.kind === src.kind, willTurnPoison: false, anyPoison: pDst && pSrc };
    }
    return { canMerge: true, willTurnPoison: !pDst && pSrc, anyPoison: true };
  }
  return { canMerge: dst.kind === src.kind, willTurnPoison: false, anyPoison: false };
}

export interface DragSource {
  sourceKind: DragSourceKind;
  fromSlot?: number;      // 2..7 when sourceKind === 'bag'
  itemId?: number;        // GroundItem ID when sourceKind === 'ground'
  corpseId?: number;      // Corpse ID when sourceKind === 'corpse'
  corpseItemIdx?: number; // Corpse item slot index when sourceKind === 'corpse'
  chestId?: number;       // Chest ID when sourceKind === 'chest'
  chestItemIdx?: number;  // Chest item slot index when sourceKind === 'chest'
  item: DragItemPreview;
}

export interface DropTarget {
  kind: 'bag' | 'weapon' | 'map' | 'panel' | 'none';
  slot?: number;
}

export const dragState = reactive<{
  active: boolean;
  source: DragSource | null;
  x: number;
  y: number;
  target: DropTarget;
}>({
  active: false,
  source: null,
  x: 0,
  y: 0,
  target: { kind: 'none' },
});

let lastDragEndMs = 0;

/**
 * Returns true while dragging or within `windowMs` after a UI drag/slot interaction ended
 * so trailing mouseup/click events cannot leak into battlefield attacks.
 */
export function isDragOrRecent(windowMs = 150): boolean {
  return dragState.active || (lastDragEndMs > 0 && performance.now() - lastDragEndMs < windowMs);
}

export type DragCommitHandler = (source: DragSource, target: DropTarget) => void;

export function torusDist(x1: number, y1: number, x2: number, y2: number, mapSize = 90): number {
  let dx = Math.abs(x1 - x2);
  let dy = Math.abs(y1 - y2);
  if (dx > mapSize * 0.5) dx = mapSize - dx;
  if (dy > mapSize * 0.5) dy = mapSize - dy;
  return Math.hypot(dx, dy);
}

export function detectDropTarget(clientX: number, clientY: number): DropTarget {
  const els = document.elementsFromPoint(clientX, clientY);
  for (const el of els) {
    const html = el as HTMLElement;
    const zone = html.dataset?.dropZone;
    if (zone === 'bag') {
      const slot = Number(html.dataset.slot || 0);
      if (slot >= 2 && slot <= 7) {
        return { kind: 'bag', slot };
      }
    }
    if (zone === 'weapon') {
      return { kind: 'weapon', slot: 1 };
    }
  }
  for (const el of els) {
    const html = el as HTMLElement;
    if (html.dataset?.uiPanel === 'true') {
      return { kind: 'panel' };
    }
  }
  for (const el of els) {
    if (el.tagName === 'CANVAS') {
      return { kind: 'map' };
    }
  }
  return { kind: 'none' };
}

function beginActiveDrag(startX: number, startY: number, src: DragSource, onCommit: DragCommitHandler): void {
  dragState.active = true;
  dragState.source = { ...src, item: { ...src.item } };
  dragState.x = startX;
  dragState.y = startY;
  dragState.target = detectDropTarget(startX, startY);

  const onMove = (ev: PointerEvent) => {
    dragState.x = ev.clientX;
    dragState.y = ev.clientY;
    dragState.target = detectDropTarget(ev.clientX, ev.clientY);
  };

  const cleanup = () => {
    window.removeEventListener('pointermove', onMove);
    window.removeEventListener('pointerup', onUp);
    window.removeEventListener('pointercancel', onCancel);
    window.removeEventListener('blur', onCancel);
    lastDragEndMs = performance.now();
    dragState.active = false;
    dragState.source = null;
    dragState.target = { kind: 'none' };
  };

  const onUp = (ev: PointerEvent) => {
    const finalTarget = detectDropTarget(ev.clientX, ev.clientY);
    const snapshotSrc = dragState.source;
    cleanup();
    if (snapshotSrc) {
      onCommit(snapshotSrc, finalTarget);
    }
  };

  const onCancel = () => {
    cleanup();
  };

  window.addEventListener('pointermove', onMove);
  window.addEventListener('pointerup', onUp);
  window.addEventListener('pointercancel', onCancel);
  window.addEventListener('blur', onCancel);
}

/** Starts dragging immediately from a dedicated drag handle bar (`⋮⋮`). */
export function startDragImmediate(ev: PointerEvent, src: DragSource, onCommit: DragCommitHandler): void {
  if (ev.button !== 0) return;
  ev.preventDefault();
  ev.stopPropagation();
  beginActiveDrag(ev.clientX, ev.clientY, src, onCommit);
}

/**
 * Starts drag only after moving >= 6px from a clickable slot body;
 * releasing within < 6px triggers `onClick`.
 */
export function startDragWithThreshold(
  ev: PointerEvent,
  src: DragSource,
  onCommit: DragCommitHandler,
  onClick?: () => void,
): void {
  if (ev.button !== 0) return;
  const targetEl = ev.target as HTMLElement | null;
  if (targetEl?.closest('button, input, select')) return;

  ev.preventDefault();
  const startX = ev.clientX;
  const startY = ev.clientY;
  let promoted = false;

  const cleanupPre = () => {
    window.removeEventListener('pointermove', onPreMove);
    window.removeEventListener('pointerup', onPreUp);
    window.removeEventListener('pointercancel', onPreCancel);
  };

  const onPreMove = (moveEv: PointerEvent) => {
    if (promoted) return;
    if (Math.hypot(moveEv.clientX - startX, moveEv.clientY - startY) >= 6) {
      promoted = true;
      cleanupPre();
      beginActiveDrag(moveEv.clientX, moveEv.clientY, src, onCommit);
    }
  };

  const onPreUp = () => {
    cleanupPre();
    lastDragEndMs = performance.now();
    if (!promoted) {
      onClick?.();
    }
  };

  const onPreCancel = () => {
    cleanupPre();
  };

  window.addEventListener('pointermove', onPreMove);
  window.addEventListener('pointerup', onPreUp);
  window.addEventListener('pointercancel', onPreCancel);
}
