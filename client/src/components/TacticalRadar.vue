<template>
  <div class="relative mx-auto select-none" :style="{ width: `${boxPx}px`, height: `${boxPx}px` }">
    <canvas
      ref="canvasRef"
      :class="
        neo
          ? 'block w-full h-full rounded-full border border-teal-400/45 bg-[#050810] shadow-[inset_0_0_18px_rgba(20,184,166,0.18)]'
          : 'block w-full h-full rounded-full border border-[#495264] bg-[#070a10] shadow-[inset_0_0_16px_rgba(0,0,0,0.75)]'
      "
    ></canvas>
    <button
      type="button"
      class="absolute bottom-0.5 right-0.5 px-1.5 py-0.5 text-[10px] font-mono rounded-xs border transition-colors"
      :class="
        neo
          ? 'bg-[#09101d]/90 border-teal-400/50 text-teal-200 hover:bg-teal-900/60'
          : 'bg-[#0d111a]/90 border-[#495264] text-[#cceafa] hover:border-[#98fb98]'
      "
      title="切换雷达探测半径 (30m / 45m)"
      @click="toggleRange"
    >
      {{ radarRangeM }}m
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import type { WorldSnapshot } from '../game/types';

const MAP_SIZE = 90;

const props = withDefaults(
  defineProps<{
    neo?: boolean;
    size?: number;
  }>(),
  {
    neo: false,
    size: 204,
  },
);

const boxPx = computed(() => props.size);
const radarRangeM = ref<30 | 45>(45);
const canvasRef = ref<HTMLCanvasElement | null>(null);

function toggleRange(): void {
  radarRangeM.value = radarRangeM.value === 45 ? 30 : 45;
}

function wrapDelta(delta: number): number {
  const half = MAP_SIZE * 0.5;
  while (delta > half) delta -= MAP_SIZE;
  while (delta <= -half) delta += MAP_SIZE;
  return delta;
}

function drawEdgeArrow(
  ctx: CanvasRenderingContext2D,
  cx: number,
  cy: number,
  rad: number,
  dx: number,
  dy: number,
  col: string,
  rDot = 3.5,
): void {
  const ang = Math.atan2(dy, dx);
  const ex = cx + Math.cos(ang) * (rad - 5);
  const ey = cy + Math.sin(ang) * (rad - 5);
  ctx.save();
  ctx.translate(ex, ey);
  ctx.rotate(ang);
  ctx.fillStyle = col;
  ctx.beginPath();
  ctx.moveTo(rDot + 1.5, 0);
  ctx.lineTo(-rDot, -rDot * 0.85);
  ctx.lineTo(-rDot, rDot * 0.85);
  ctx.closePath();
  ctx.fill();
  ctx.restore();
}

function draw(snap: WorldSnapshot, selfX: number, selfY: number, nowMs: number): void {
  const canvas = canvasRef.value;
  if (!canvas) return;
  const cssSize = props.size;
  const dpr = Math.min(2, window.devicePixelRatio || 1);
  const pxSize = Math.round(cssSize * dpr);
  if (canvas.width !== pxSize || canvas.height !== pxSize) {
    canvas.width = pxSize;
    canvas.height = pxSize;
  }
  const ctx = canvas.getContext('2d');
  if (!ctx) return;

  ctx.save();
  ctx.scale(dpr, dpr);
  ctx.clearRect(0, 0, cssSize, cssSize);

  const cx = cssSize * 0.5;
  const cy = cssSize * 0.5;
  const R = cssSize * 0.5 - 3;
  const rangeM = radarRangeM.value;
  const scale = R / rangeM;

  ctx.beginPath();
  ctx.arc(cx, cy, R, 0, Math.PI * 2);
  ctx.clip();

  // Base background & soft radial depth
  const bgGrad = ctx.createRadialGradient(cx, cy, 4, cx, cy, R);
  bgGrad.addColorStop(0, props.neo ? 'rgba(13, 33, 45, 0.92)' : 'rgba(15, 22, 32, 0.95)');
  bgGrad.addColorStop(1, '#04070d');
  ctx.fillStyle = bgGrad;
  ctx.fillRect(0, 0, cssSize, cssSize);

  // Scenery footprints (roads, plazas, floors, ponds)
  for (const sc of snap.scenery ?? []) {
    const dx = wrapDelta(sc.x + sc.w * 0.5 - selfX);
    const dy = wrapDelta(sc.y + sc.h * 0.5 - selfY);
    const rx = cx + (dx - sc.w * 0.5) * scale;
    const ry = cy + (dy - sc.h * 0.5) * scale;
    if (sc.kind === 'water_pond') {
      ctx.fillStyle = 'rgba(14, 116, 144, 0.35)';
    } else if (sc.kind.startsWith('floor_')) {
      ctx.fillStyle = 'rgba(71, 85, 105, 0.28)';
    } else {
      ctx.fillStyle = 'rgba(51, 65, 85, 0.18)';
    }
    ctx.fillRect(rx, ry, sc.w * scale, sc.h * scale);
  }

  // Bushes (translucent stealth zones)
  ctx.fillStyle = 'rgba(34, 197, 94, 0.30)';
  for (const bu of snap.bushes ?? []) {
    const dx = wrapDelta(bu.x + bu.w * 0.5 - selfX);
    const dy = wrapDelta(bu.y + bu.h * 0.5 - selfY);
    ctx.fillRect(cx + (dx - bu.w * 0.5) * scale, cy + (dy - bu.h * 0.5) * scale, bu.w * scale, bu.h * scale);
  }

  // Obstacles (architectural walls & covers)
  for (const ob of snap.obstacles ?? []) {
    const dx = wrapDelta(ob.x + ob.w * 0.5 - selfX);
    const dy = wrapDelta(ob.y + ob.h * 0.5 - selfY);
    const rx = cx + (dx - ob.w * 0.5) * scale;
    const ry = cy + (dy - ob.h * 0.5) * scale;
    ctx.fillStyle = ob.kind === 'wall' ? 'rgba(203, 213, 225, 0.72)' : 'rgba(100, 116, 139, 0.55)';
    ctx.fillRect(rx, ry, Math.max(1.5, ob.w * scale), Math.max(1.5, ob.h * scale));
  }

  // Concentric radar rings & crosshair lines
  ctx.strokeStyle = props.neo ? 'rgba(45, 212, 191, 0.16)' : 'rgba(148, 163, 184, 0.16)';
  ctx.lineWidth = 1;
  for (const frac of [0.333, 0.667, 1]) {
    ctx.beginPath();
    ctx.arc(cx, cy, R * frac, 0, Math.PI * 2);
    ctx.stroke();
  }
  ctx.beginPath();
  ctx.moveTo(cx - R, cy);
  ctx.lineTo(cx + R, cy);
  ctx.moveTo(cx, cy - R);
  ctx.lineTo(cx, cy + R);
  ctx.stroke();

  // Actual vision radius ring (dashed)
  const visPx = snap.self.enemyVisionM * scale;
  if (visPx > 4 && visPx <= R) {
    ctx.save();
    ctx.setLineDash([3, 3]);
    ctx.strokeStyle = 'rgba(56, 189, 248, 0.35)';
    ctx.beginPath();
    ctx.arc(cx, cy, visPx, 0, Math.PI * 2);
    ctx.stroke();
    ctx.restore();
  }

  // Animated rotating sweep line
  const sweepAng = (nowMs * 0.0014) % (Math.PI * 2);
  const sweepGrad = ctx.createLinearGradient(cx, cy, cx + Math.cos(sweepAng) * R, cy + Math.sin(sweepAng) * R);
  sweepGrad.addColorStop(0, 'rgba(45, 212, 191, 0.18)');
  sweepGrad.addColorStop(1, 'rgba(45, 212, 191, 0.02)');
  ctx.fillStyle = sweepGrad;
  ctx.beginPath();
  ctx.moveTo(cx, cy);
  ctx.arc(cx, cy, R, sweepAng - 0.36, sweepAng);
  ctx.closePath();
  ctx.fill();

  // Player sight/aim cone
  const aimYaw = snap.self.aimYaw ?? 0;
  const fovHalf = (snap.self.sectorHalfDeg > 5 ? snap.self.sectorHalfDeg : 32) * (Math.PI / 180);
  const coneLen = Math.min(R, ((snap.self.enemyVisionM ?? 14) + (snap.self.sectorBonusM ?? 0)) * scale);
  ctx.fillStyle = 'rgba(152, 251, 152, 0.09)';
  ctx.beginPath();
  ctx.moveTo(cx, cy);
  ctx.arc(cx, cy, coneLen, aimYaw - fovHalf, aimYaw + fovHalf);
  ctx.closePath();
  ctx.fill();

  // Sensed ground items & corpses
  for (const gi of snap.items ?? []) {
    const dx = wrapDelta(gi.x - selfX);
    const dy = wrapDelta(gi.y - selfY);
    if (dx * dx + dy * dy > rangeM * rangeM) continue;
    ctx.fillStyle = gi.tier === 'chest' ? 'rgba(251, 191, 36, 0.8)' : 'rgba(74, 222, 128, 0.72)';
    ctx.fillRect(cx + dx * scale - 1, cy + dy * scale - 1, 2, 2);
  }
  for (const cp of snap.corpses ?? []) {
    const dx = wrapDelta(cp.x - selfX);
    const dy = wrapDelta(cp.y - selfY);
    if (dx * dx + dy * dy > rangeM * rangeM) continue;
    ctx.fillStyle = 'rgba(192, 132, 252, 0.8)';
    ctx.fillRect(cx + dx * scale - 1.5, cy + dy * scale - 1.5, 3, 3);
  }

  // Chests (amber diamond for large rare chests, cyan dot for small caches)
  for (const ch of snap.chests ?? []) {
    const dx = wrapDelta(ch.x - selfX);
    const dy = wrapDelta(ch.y - selfY);
    const dist = Math.hypot(dx, dy);
    const isLarge = (ch.tier || 'large') === 'large';
    const depleted = ch.opened && (ch.itemCount ?? 0) === 0;
    if (dist > rangeM) {
      if (isLarge && !depleted) {
        drawEdgeArrow(ctx, cx, cy, R, dx, dy, 'rgba(251, 191, 36, 0.7)', 2.8);
      }
      continue;
    }
    const px = cx + dx * scale;
    const py = cy + dy * scale;
    if (isLarge) {
      ctx.fillStyle = depleted ? '#475569' : '#fbbf24';
      const s = depleted ? 2.2 : 3.2;
      ctx.beginPath();
      ctx.moveTo(px, py - s);
      ctx.lineTo(px + s, py);
      ctx.lineTo(px, py + s);
      ctx.lineTo(px - s, py);
      ctx.closePath();
      ctx.fill();
    } else {
      ctx.fillStyle = depleted ? '#334155' : '#67e8f9';
      ctx.fillRect(px - 1.5, py - 1.5, 3, 3);
    }
  }

  // Visible enemies / NPCs in AOI
  for (const act of snap.actors ?? []) {
    if (!act.alive) continue;
    const dx = wrapDelta(act.x - selfX);
    const dy = wrapDelta(act.y - selfY);
    if (dx * dx + dy * dy > rangeM * rangeM) continue;
    const px = cx + dx * scale;
    const py = cy + dy * scale;
    const isBoss = act.tier === 'boss';
    ctx.fillStyle = isBoss ? '#f43f5e' : act.isBot ? '#fb923c' : '#ef4444';
    ctx.beginPath();
    ctx.arc(px, py, isBoss ? 4.0 : 2.8, 0, Math.PI * 2);
    ctx.fill();
    ctx.strokeStyle = '#020617';
    ctx.lineWidth = 1;
    ctx.stroke();
  }

  // Sound pings (gunshots / explosions)
  for (const sp of snap.soundPings ?? []) {
    const dx = wrapDelta(sp.x - selfX);
    const dy = wrapDelta(sp.y - selfY);
    const dist = Math.hypot(dx, dy);
    if (dist > rangeM) {
      drawEdgeArrow(ctx, cx, cy, R, dx, dy, '#fb7185', 3.4);
      continue;
    }
    const px = cx + dx * scale;
    const py = cy + dy * scale;
    const pulse = 4 + ((nowMs * 0.015) % 7);
    ctx.strokeStyle = 'rgba(244, 63, 94, 0.85)';
    ctx.lineWidth = 1.6;
    ctx.beginPath();
    ctx.arc(px, py, pulse, 0, Math.PI * 2);
    ctx.stroke();
  }

  // Same-map radar scanner markers
  for (const rm of snap.radarMarkers ?? []) {
    if (rm.mapId !== snap.mapId) continue;
    const dx = wrapDelta(rm.x - selfX);
    const dy = wrapDelta(rm.y - selfY);
    const dist = Math.hypot(dx, dy);
    const col = rm.isBoss ? '#f43f5e' : rm.kind === 'player' ? '#bef264' : '#fcd34d';
    if (dist > rangeM) {
      drawEdgeArrow(ctx, cx, cy, R, dx, dy, col, 3.6);
      continue;
    }
    const px = cx + dx * scale;
    const py = cy + dy * scale;
    ctx.fillStyle = col;
    ctx.beginPath();
    ctx.arc(px, py, 3.5, 0, Math.PI * 2);
    ctx.fill();
    ctx.strokeStyle = '#020617';
    ctx.lineWidth = 1;
    ctx.stroke();
  }

  // Teammates on same map
  for (const tm of snap.teammates ?? []) {
    if (tm.mapId !== snap.mapId || !tm.alive) continue;
    const dx = wrapDelta(tm.x - selfX);
    const dy = wrapDelta(tm.y - selfY);
    const dist = Math.hypot(dx, dy);
    if (dist > rangeM) {
      drawEdgeArrow(ctx, cx, cy, R, dx, dy, '#22d3ee', 3.6);
      continue;
    }
    const px = cx + dx * scale;
    const py = cy + dy * scale;
    ctx.fillStyle = '#22d3ee';
    ctx.beginPath();
    ctx.arc(px, py, 3.4, 0, Math.PI * 2);
    ctx.fill();
    ctx.strokeStyle = '#020617';
    ctx.lineWidth = 1;
    ctx.stroke();
  }

  // Cardinal N/E/S/W micro labels
  ctx.fillStyle = 'rgba(148, 163, 184, 0.55)';
  ctx.font = 'bold 9px monospace';
  ctx.textAlign = 'center';
  ctx.textBaseline = 'middle';
  ctx.fillText('N', cx, 9);
  ctx.fillText('S', cx, cssSize - 9);
  ctx.fillText('W', 9, cy);
  ctx.fillText('E', cssSize - 9, cy);

  // Center player directional chevron
  ctx.save();
  ctx.translate(cx, cy);
  ctx.rotate(aimYaw);
  ctx.fillStyle = '#98fb98';
  ctx.strokeStyle = '#020617';
  ctx.lineWidth = 1.4;
  ctx.beginPath();
  ctx.moveTo(6.5, 0);
  ctx.lineTo(-4.5, -4.2);
  ctx.lineTo(-2.2, 0);
  ctx.lineTo(-4.5, 4.2);
  ctx.closePath();
  ctx.fill();
  ctx.stroke();
  ctx.restore();

  ctx.restore();
}

defineExpose({ draw });
</script>
