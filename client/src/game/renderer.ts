import {
  Application,
  Container,
  Graphics,
  Sprite,
  Text,
  TextStyle,
  Texture,
  TilingSprite,
} from 'pixi.js';
import {
  getBiomeForMap,
  getOrLoadPortrait,
  isDirectionalWeaponIcon,
  loadArenaTextures,
  resolveItemIconKey,
  resolveSwingWeaponTexture,
  type BiomeId,
  type SpriteRegistry,
} from './assets';
import { weaponShortLabel } from './itemMeta';
import type { ActorView, CombatFloatView, GroundItemView, ProjectileView, SlashView, WorldSnapshot } from './types';

export const MAP_SIZE = 90.0;
const BASE_PPM = 28;
const MIN_PPM = 16;
const MAX_PPM = 48;

const ELEM_HEX: Record<string, number> = {
  u: 0xfb923c,
  f: 0xef4444,
  i: 0x38bdf8,
  k: 0x7dd3fc,
  e: 0xa855f7,
  p: 0x4ade80,
  w: 0xfacc15,
  d: 0xf97316,
};

function parseHexColor(hex: string | undefined, fallback: number): number {
  if (!hex || typeof hex !== 'string') return fallback;
  const clean = hex.startsWith('#') ? hex.slice(1) : hex;
  const parsed = Number.parseInt(clean, 16);
  return Number.isFinite(parsed) ? parsed : fallback;
}

function drawRotatedPoly(gfx: Graphics, cx: number, cy: number, pts: Array<[number, number]>, ang: number): void {
  const ca = Math.cos(ang);
  const sa = Math.sin(ang);
  for (let i = 0; i < pts.length; i++) {
    const [x, y] = pts[i];
    const rx = cx + x * ca - y * sa;
    const ry = cy + x * sa + y * ca;
    if (i === 0) gfx.moveTo(rx, ry);
    else gfx.lineTo(rx, ry);
  }
  gfx.closePath();
}

function drawStyledProjectileFX(gfx: Graphics, p: ProjectileView, px: number, py: number, ppm: number, nowSec: number): void {
  const ang = Math.atan2(p.vy, p.vx);
  const baseCol = parseHexColor(
    p.color,
    p.kind === 'bullet' ? 0xfacc15 : p.kind === 'talisman' || p.kind === 'wf_orb' ? 0xc084fc : 0xf97316,
  );
  const shape = p.shape || p.kind;
  const radPx = Math.max(4, (p.radiusM ?? 0.25) * ppm * 0.72);

  switch (shape) {
    case 'gas': {
      const puffR = Math.max(8, (p.radiusM ?? 0.42) * ppm);
      gfx.circle(px, py, puffR).fill({ color: baseCol, alpha: 0.36 }).stroke({ color: 0xe2e8f0, width: 1.5, alpha: 0.6 });
      gfx.circle(px + Math.cos(ang + 2.2) * puffR * 0.35, py + Math.sin(ang + 2.2) * puffR * 0.35, puffR * 0.55).fill({ color: baseCol, alpha: 0.42 });
      break;
    }
    case 'cannon': {
      const tailX = px - Math.cos(ang) * 24;
      const tailY = py - Math.sin(ang) * 24;
      gfx.moveTo(tailX, tailY).lineTo(px, py).stroke({ color: 0x94a3b8, width: 7, alpha: 0.5 });
      gfx.moveTo(tailX + Math.cos(ang) * 6, tailY + Math.sin(ang) * 6).lineTo(px, py).stroke({ color: 0xf97316, width: 4.5, alpha: 0.95 });
      gfx.circle(px, py, 7).fill({ color: 0xfef08a }).stroke({ color: 0xea580c, width: 2 });
      break;
    }
    case 'pellet':
    case 'shotgun': {
      const tx = px - Math.cos(ang) * 10;
      const ty = py - Math.sin(ang) * 10;
      gfx.moveTo(tx, ty).lineTo(px, py).stroke({ color: 0xfde047, width: 2.2, alpha: 0.9 });
      gfx.circle(px, py, 2.6).fill({ color: 0xffffff });
      break;
    }
    case 'amulet':
    case 'square_spin': {
      const spin = shape === 'square_spin' ? nowSec * 10 : ang;
      const w = shape === 'amulet' ? radPx * 1.1 : radPx;
      const h = shape === 'amulet' ? radPx * 0.65 : radPx;
      drawRotatedPoly(gfx, px, py, [[-w, -h], [w, -h], [w, h], [-w, h]], spin);
      gfx.fill({ color: baseCol, alpha: 0.85 }).stroke({ color: 0xfef08a, width: 1.8 });
      break;
    }
    case 'yinyang': {
      const r = Math.max(7, radPx);
      gfx.circle(px, py, r).fill({ color: 0xf8fafc, alpha: 0.95 }).stroke({ color: 0x0f172a, width: 2 });
      const spin = nowSec * 8;
      gfx.arc(px, py, r, spin, spin + Math.PI).fill({ color: 0x111827, alpha: 0.95 });
      break;
    }
    case 'star':
    case 'snowflake': {
      const r = Math.max(7, radPx * 1.1);
      const pts: Array<[number, number]> = [];
      const spikes = shape === 'snowflake' ? 6 : 5;
      for (let i = 0; i < spikes * 2; i++) {
        const rr = i % 2 === 0 ? r : r * 0.45;
        const a = (i / (spikes * 2)) * Math.PI * 2 + nowSec * 4;
        pts.push([Math.cos(a) * rr, Math.sin(a) * rr]);
      }
      drawRotatedPoly(gfx, px, py, pts, 0);
      gfx.fill({ color: baseCol, alpha: 0.88 }).stroke({ color: 0xffffff, width: 1.4 });
      break;
    }
    case 'ring': {
      gfx.circle(px, py, Math.max(7, radPx)).stroke({ color: baseCol, width: 3.5, alpha: 0.95 });
      gfx.circle(px, py, Math.max(4, radPx * 0.55)).stroke({ color: 0xfef08a, width: 1.5, alpha: 0.8 });
      break;
    }
    case 'knife':
    case 'needle':
    case 'diamond_bolt':
    case 'double_tip':
    case 'rice': {
      const len = shape === 'needle' || shape === 'diamond_bolt' ? radPx * 1.8 : radPx * 1.4;
      const wid = radPx * 0.48;
      drawRotatedPoly(gfx, px, py, [[len, 0], [0, wid], [-len * 0.7, 0], [0, -wid]], ang);
      gfx.fill({ color: 0xffffff, alpha: 0.95 }).stroke({ color: baseCol, width: 2 });
      break;
    }
    case 'serpent': {
      for (let seg = 0; seg < 4; seg++) {
        const wave = Math.sin(nowSec * 12 - seg * 0.9) * 5;
        const sx = px - Math.cos(ang) * seg * 10 - Math.sin(ang) * wave;
        const sy = py - Math.sin(ang) * seg * 10 + Math.cos(ang) * wave;
        gfx.circle(sx, sy, Math.max(3.5, radPx - seg * 1.2)).fill({ color: baseCol, alpha: 0.92 - seg * 0.14 });
      }
      break;
    }
    case 'thrown': {
      const spin = nowSec * 7;
      gfx.circle(px, py, Math.max(7, radPx)).fill({ color: baseCol, alpha: 0.42 }).stroke({ color: 0xfef08a, width: 2.2 });
      drawRotatedPoly(gfx, px, py, [[-radPx * 0.7, -radPx * 0.4], [radPx * 0.7, -radPx * 0.4], [radPx * 0.7, radPx * 0.4], [-radPx * 0.7, radPx * 0.4]], spin);
      gfx.fill({ color: 0xffffff, alpha: 0.85 });
      break;
    }
    default: {
      const tailLen = p.kind === 'bullet' ? 16 : 12;
      const tailX = px - Math.cos(ang) * tailLen;
      const tailY = py - Math.sin(ang) * tailLen;
      gfx.moveTo(tailX, tailY).lineTo(px, py).stroke({ color: baseCol, width: p.kind === 'bullet' ? 3 : 4, alpha: 0.92 });
      gfx.circle(px, py, Math.max(3.5, radPx)).fill({ color: baseCol, alpha: 0.88 }).stroke({ color: 0xffffff, width: 1.5 });
      break;
    }
  }
}

function drawOrientedBeamFX(gfx: Graphics, s: SlashView, sx: number, sy: number, ppm: number): void {
  const len = s.radiusM * ppm;
  const halfW = Math.max(4, (s.widthM || 0.65) * 0.5 * ppm);
  const fx = Math.cos(s.yaw);
  const fy = Math.sin(s.yaw);
  const rx = -fy * halfW;
  const ry = fx * halfW;
  const alpha = Math.min(1, s.ttl * 4.5);
  const col = parseHexColor(s.color, s.kind === 'WF_wave' ? 0xa855f7 : 0x38bdf8);
  const edgeCol = s.colors && s.colors.length > 1 ? parseHexColor(s.colors[1], col) : col;
  gfx
    .moveTo(sx + rx, sy + ry)
    .lineTo(sx + fx * len + rx, sy + fy * len + ry)
    .lineTo(sx + fx * len - rx, sy + fy * len - ry)
    .lineTo(sx - rx, sy - ry)
    .closePath()
    .fill({ color: col, alpha: alpha * 0.36 })
    .stroke({ color: edgeCol, width: 2.2, alpha });
  gfx.moveTo(sx, sy).lineTo(sx + fx * len, sy + fy * len).stroke({ color: 0xffffff, width: Math.max(2, halfW * 0.45), alpha: alpha * 0.9 });
}

export function wrapCoord(v: number, size: number): number {
  const r = v % size;
  return r < 0 ? r + size : r;
}

export function wrapDelta(delta: number, size: number): number {
  const half = size * 0.5;
  while (delta > half) delta -= size;
  while (delta <= -half) delta += size;
  return delta;
}

function drawArcProgress(
  gfx: Graphics,
  cx: number,
  cy: number,
  r: number,
  rawPct: number,
  stroke: { color: number; width: number; alpha?: number },
): void {
  const pct = Math.max(0, Math.min(1, Number.isFinite(rawPct) ? rawPct : 0));
  if (pct <= 0.01) return;
  gfx.beginPath();
  if (pct >= 0.999) {
    gfx.circle(cx, cy, r).stroke(stroke);
    gfx.beginPath();
    return;
  }
  const start = -Math.PI / 2;
  const end = start + Math.PI * 2 * pct;
  gfx.moveTo(cx + Math.cos(start) * r, cy + Math.sin(start) * r);
  gfx.arc(cx, cy, r, start, end).stroke(stroke);
  gfx.beginPath();
}

const CLUB_COLORS: Record<number, number> = {
  1: 0xf59e0b,
  2: 0x38bdf8,
  3: 0xf97316,
  4: 0xef4444,
  5: 0xa3e635,
  9: 0xc084fc,
};

interface MeleeSwingAnim {
  id: number;
  ownerId: number;
  kind: string;
  subKind: string;
  comboStep: number;
  startAtMs: number;
  durationMs: number;
  x: number;
  y: number;
  yaw: number;
  minRadiusM: number;
  radiusM: number;
  widthM: number;
  arcDeg: number;
  color: number;
  sprite?: Sprite;
}

function easeOutCubic(t: number): number {
  const inv = 1 - Math.max(0, Math.min(1, t));
  return 1 - inv * inv * inv;
}

function easeOutQuint(t: number): number {
  const inv = 1 - Math.max(0, Math.min(1, t));
  return 1 - inv * inv * inv * inv * inv;
}

function drawSweptArcTrail(
  gfx: Graphics,
  cx: number,
  cy: number,
  rOuter: number,
  rInner: number,
  startAng: number,
  endAng: number,
  col: number,
  coreCol: number,
  alpha: number,
): void {
  if (Math.abs(endAng - startAng) < 0.03) return;
  const acw = endAng < startAng;
  gfx
    .moveTo(cx + Math.cos(startAng) * rInner, cy + Math.sin(startAng) * rInner)
    .lineTo(cx + Math.cos(startAng) * rOuter, cy + Math.sin(startAng) * rOuter)
    .arc(cx, cy, rOuter, startAng, endAng, acw)
    .lineTo(cx + Math.cos(endAng) * rInner, cy + Math.sin(endAng) * rInner)
    .arc(cx, cy, rInner, endAng, startAng, !acw)
    .closePath()
    .fill({ color: col, alpha: alpha * 0.28 });
  gfx.arc(cx, cy, rOuter, startAng, endAng, acw).stroke({ color: col, width: 3.2, alpha: alpha * 0.88 });
  gfx.beginPath();
  gfx.arc(cx, cy, rOuter - 2, startAng + (endAng - startAng) * 0.35, endAng, acw).stroke({ color: coreCol, width: 1.8, alpha });
  gfx.beginPath();
}

function drawImpactStarBurst(gfx: Graphics, cx: number, cy: number, radiusPx: number, yaw: number, col: number, alpha: number): void {
  for (let i = 0; i < 6; i++) {
    const ang = yaw + (i * Math.PI) / 3;
    const len = i % 2 === 0 ? radiusPx : radiusPx * 0.62;
    gfx.moveTo(cx, cy).lineTo(cx + Math.cos(ang) * len, cy + Math.sin(ang) * len);
  }
  gfx.stroke({ color: col, width: 2.2, alpha });
}

function renderMeleeSwingAnim(
  gfx: Graphics,
  anim: MeleeSwingAnim,
  p: number,
  ox: number,
  oy: number,
  ppm: number,
): void {
  const reachPx = Math.max(22, anim.radiusM * ppm);
  const arcRad = (Math.max(45, anim.arcDeg || 105) * Math.PI) / 180;
  const half = arcRad * 0.5;
  const dir = anim.comboStep === 2 || (anim.comboStep % 2 === 0 && anim.comboStep > 0) ? -1 : 1;
  const fade = Math.min(1, p / 0.14) * (1 - Math.max(0, (p - 0.62) / 0.38));
  const sub = anim.subKind || '';
  const yaw = anim.yaw;

  const setSprite = (wx: number, wy: number, rot: number, targetPx: number, anchorX: number, flipDir = dir) => {
    if (!anim.sprite) return;
    anim.sprite.visible = fade > 0.02;
    anim.sprite.alpha = Math.min(1, fade * 1.15);
    anim.sprite.anchor.set(anchorX, 0.5);
    const texW = Math.max(1, anim.sprite.texture.width);
    const sc = targetPx / texW;
    anim.sprite.scale.set(sc, sc * (flipDir < 0 ? -1 : 1));
    anim.sprite.position.set(wx, wy);
    anim.sprite.rotation = rot;
  };

  // 1. Gun-butt close-quarters stock smash (light pistol-whip vs heavy stock bash)
  if (anim.kind === 'gunbutt') {
    const isLightPistol = sub === 'wg_semi';
    const windP = Math.min(1, p / 0.22);
    const sweepP = p < 0.2 ? -0.18 * windP : easeOutQuint((p - 0.2) / 0.8);
    const startAng = yaw - dir * half;
    const endAng = yaw + dir * half;
    const curAng = startAng + (endAng - startAng) * sweepP;
    const trailStart = startAng + (endAng - startAng) * Math.max(0, sweepP - 0.55);
    drawSweptArcTrail(
      gfx,
      ox,
      oy,
      reachPx,
      reachPx * (isLightPistol ? 0.56 : 0.44),
      trailStart,
      curAng,
      0xf59e0b,
      0xfef3c7,
      fade,
    );
    const gripDist = isLightPistol ? 10 : 13;
    setSprite(
      ox + Math.cos(curAng) * gripDist,
      oy + Math.sin(curAng) * gripDist,
      curAng + Math.PI,
      reachPx * (isLightPistol ? 0.62 : 0.82),
      0.8,
    );
    if (p > 0.55) {
      const tipX = ox + Math.cos(curAng) * (reachPx * 0.78);
      const tipY = oy + Math.sin(curAng) * (reachPx * 0.78);
      drawImpactStarBurst(gfx, tipX, tipY, isLightPistol ? 10 : 15, curAng, 0xfef08a, fade * 0.85);
    }
    return;
  }

  // 2. Unarmed alternating jabs / twin stagger shove
  if (anim.kind === 'WN' || sub === 'wn_unarmed') {
    const thrust = p < 0.55 ? easeOutCubic(p / 0.55) : 1 - (p - 0.55) * 0.65;
    const sideOffset = anim.comboStep === 3 ? 0 : dir * 7;
    const fx = Math.cos(yaw);
    const fy = Math.sin(yaw);
    const px = -fy * sideOffset;
    const py = fx * sideOffset;
    const dist = 10 + thrust * (reachPx - 10);
    const hx = ox + px + fx * dist;
    const hy = oy + py + fy * dist;
    gfx.moveTo(ox + px + fx * 6, oy + py + fy * 6).lineTo(hx, hy).stroke({ color: 0xa3e635, width: 6, alpha: fade * 0.45 });
    gfx.circle(hx, hy, anim.comboStep === 3 ? 9 : 7).fill({ color: 0xd9f99d, alpha: fade }).stroke({ color: 0x65a30d, width: 2, alpha: fade });
    if (p > 0.35) {
      const shockR = 10 + ((p - 0.35) / 0.65) * (anim.comboStep === 3 ? 22 : 14);
      gfx.circle(hx, hy, shockR).stroke({ color: 0xbef264, width: 2, alpha: fade * 0.8 });
    }
    if (anim.sprite) anim.sprite.visible = false;
    return;
  }

  // 3. WP Heavy Club / Giant Hammer: overhead raise -> forward rectangular smash + shockwave
  if (sub === 'wp_heavy_club') {
    const halfW = Math.max(12, (anim.widthM || 1.2) * ppm * 0.5);
    const fx = Math.cos(yaw);
    const fy = Math.sin(yaw);
    const rx = -fy * halfW;
    const ry = fx * halfW;
    // Soft telegraph lane fading cleanly as slam lands
    gfx
      .moveTo(ox + rx, oy + ry)
      .lineTo(ox + fx * reachPx + rx, oy + fy * reachPx + ry)
      .lineTo(ox + fx * reachPx - rx, oy + fy * reachPx - ry)
      .lineTo(ox - rx, oy - ry)
      .closePath()
      .stroke({ color: 0xf59e0b, width: 1.6, alpha: fade * 0.55 });

    if (p < 0.34) {
      const raise = easeOutCubic(p / 0.34);
      setSprite(ox - fx * (6 * raise), oy - fy * (6 * raise) - raise * 8, yaw - dir * (0.9 + raise * 0.45), reachPx * 0.92, 0.16);
    } else {
      const slamP = Math.min(1, (p - 0.34) / 0.24);
      const easeSlam = easeOutQuint(slamP);
      const curRot = yaw - dir * 1.35 * (1 - easeSlam) + dir * 0.18 * easeSlam;
      setSprite(ox + fx * (8 * easeSlam), oy + fy * (8 * easeSlam), curRot, reachPx * 0.95, 0.16);
      if (p >= 0.48) {
        const ringP = (p - 0.48) / 0.52;
        const impX = ox + fx * (reachPx * 0.68);
        const impY = oy + fy * (reachPx * 0.68);
        const ringR = Math.max(10, (0.35 + ringP * 0.78) * halfW * 1.55);
        gfx.circle(impX, impY, ringR).fill({ color: 0xf97316, alpha: fade * 0.22 }).stroke({ color: 0xfde047, width: 2.6, alpha: fade * 0.92 });
        drawImpactStarBurst(gfx, impX, impY, halfW * (0.7 + ringP * 0.5), yaw, 0xfbbf24, fade * 0.85);
      }
    }
    return;
  }

  // 4. WP Gauntlet: straight armored piston punch + multiple forward fist shockwaves
  if (sub === 'wp_gauntlet') {
    const punch = p < 0.45 ? easeOutQuint(p / 0.45) : 1 - (p - 0.45) * 0.4;
    const fx = Math.cos(yaw);
    const fy = Math.sin(yaw);
    const punchDist = 6 + punch * (reachPx * 0.48);
    setSprite(ox + fx * punchDist, oy + fy * punchDist, yaw, reachPx * 0.68, 0.22, 1);
    const frontX = ox + fx * (punchDist + reachPx * 0.34);
    const frontY = oy + fy * (punchDist + reachPx * 0.34);
    gfx.moveTo(ox + fx * 8, oy + fy * 8).lineTo(frontX, frontY).stroke({ color: 0xf59e0b, width: 8 * fade, alpha: fade * 0.45 });
    for (let k = 0; k < 2; k++) {
      const rp = Math.max(0, p - k * 0.16);
      if (rp <= 0) continue;
      const r = 8 + easeOutCubic(rp) * (reachPx * 0.52);
      gfx.circle(ox + fx * (reachPx * 0.55), oy + fy * (reachPx * 0.55), r).stroke({ color: k === 0 ? 0xfef08a : 0xf97316, width: 2.4, alpha: fade * (0.85 - k * 0.25) });
    }
    return;
  }

  // 5. WP Whip: coiled snap wave across outer annular reach + bright crack tip
  if (sub === 'wp_whip') {
    const startAng = yaw - dir * half;
    const endAng = yaw + dir * half;
    const sweepP = easeOutQuint(p);
    const curAng = startAng + (endAng - startAng) * sweepP;
    const rIn = (anim.minRadiusM || 0) * ppm;
    const fx = Math.cos(curAng);
    const fy = Math.sin(curAng);
    const perpX = -fy;
    const perpY = fx;
    const segs = 10;
    gfx.moveTo(ox + fx * 8, oy + fy * 8);
    for (let i = 1; i <= segs; i++) {
      const u = i / segs;
      const dist = 8 + u * (reachPx - 8) * Math.min(1, p * 2.2);
      const wave = Math.sin(u * Math.PI * 2.6 - p * Math.PI * 4) * (1 - u * 0.35) * 9 * fade;
      gfx.lineTo(ox + fx * dist + perpX * wave, oy + fy * dist + perpY * wave);
    }
    gfx.stroke({ color: 0xfde047, width: 2.6, alpha: fade });
    drawSweptArcTrail(
      gfx,
      ox,
      oy,
      reachPx,
      Math.max(rIn, reachPx * 0.62),
      startAng + (endAng - startAng) * Math.max(0, sweepP - 0.5),
      curAng,
      0xfacc15,
      0xfef9c3,
      fade * 0.85,
    );
    const tipX = ox + fx * reachPx;
    const tipY = oy + fy * reachPx;
    drawImpactStarBurst(gfx, tipX, tipY, 12, curAng, 0xfef08a, fade);
    setSprite(ox + fx * 10, oy + fy * 10, curAng, Math.min(40, reachPx * 0.45), 0.2);
    return;
  }

  // 6. WK Rapier: linear needle lunge + speed streaks
  if (sub === 'wk_rapier') {
    const lunge = p < 0.45 ? easeOutQuint(p / 0.45) : 1 - (p - 0.45) * 0.5;
    const fx = Math.cos(yaw);
    const fy = Math.sin(yaw);
    const rx = -fy;
    const ry = fx;
    const thrustDist = 6 + lunge * (reachPx * 0.46);
    setSprite(ox + fx * thrustDist, oy + fy * thrustDist, yaw, reachPx * 0.72, 0.16, 1);
    for (const off of [-6, 0, 6]) {
      const sx0 = ox + rx * off + fx * 12;
      const sy0 = oy + ry * off + fy * 12;
      const sx1 = ox + rx * (off * 0.4) + fx * (reachPx * (0.65 + 0.35 * lunge));
      const sy1 = oy + ry * (off * 0.4) + fy * (reachPx * (0.65 + 0.35 * lunge));
      gfx.moveTo(sx0, sy0).lineTo(sx1, sy1).stroke({ color: off === 0 ? 0xe0f2fe : 0x38bdf8, width: off === 0 ? 3.2 : 1.5, alpha: fade });
    }
    if (p > 0.25) {
      drawImpactStarBurst(gfx, ox + fx * (reachPx * 0.94), oy + fy * (reachPx * 0.94), 11, yaw, 0xbae6fd, fade * 0.9);
    }
    return;
  }

  // 7. WK Claw: triple parallel rend streaks along curved lunge
  if (sub === 'wk_claw') {
    const sweepP = easeOutQuint(p);
    const startAng = yaw - dir * half;
    const endAng = yaw + dir * half;
    const curAng = startAng + (endAng - startAng) * sweepP;
    const trailStart = startAng + (endAng - startAng) * Math.max(0, sweepP - 0.65);
    for (const rOff of [-6, 0, 6]) {
      gfx.arc(ox, oy, Math.max(14, reachPx * 0.78 + rOff), trailStart, curAng, curAng < trailStart).stroke({
        color: rOff === 0 ? 0xecfeff : 0x22d3ee,
        width: rOff === 0 ? 2.8 : 2,
        alpha: fade,
      });
      gfx.beginPath();
    }
    setSprite(ox + Math.cos(curAng) * 10, oy + Math.sin(curAng) * 10, curAng, reachPx * 0.78, 0.18);
    return;
  }

  // 8. Standard WK (wk_blade, wk_sword, wk_default) & WP (wp_club, wp_brick, wp_default) Arc Swings
  const isBrick = sub === 'wp_brick';
  const isSword = sub === 'wk_sword';
  const isWP = anim.kind === 'WP';
  const primaryCol = isBrick ? 0xf87171 : isWP ? 0xf59e0b : 0x38bdf8;
  const coreCol = isBrick ? 0xfecaca : isWP ? 0xfef3c7 : 0xe0f2fe;

  const windFrac = isSword || (isWP && !isBrick) ? 0.16 : 0.08;
  const sweepP = p < windFrac
    ? -(p / windFrac) * 0.14
    : easeOutQuint((p - windFrac) / (1 - windFrac));

  const swingHalf = anim.comboStep === 3 && !isWP ? half * 1.18 : half;
  const startAng = yaw - dir * swingHalf;
  const endAng = yaw + dir * swingHalf;
  const curAng = startAng + (endAng - startAng) * sweepP;
  const trailStart = startAng + (endAng - startAng) * Math.max(0, sweepP - 0.62);

  if (sweepP > 0) {
    drawSweptArcTrail(
      gfx,
      ox,
      oy,
      reachPx,
      reachPx * (isBrick ? 0.45 : isSword ? 0.42 : 0.52),
      trailStart,
      curAng,
      primaryCol,
      coreCol,
      fade,
    );
  }
  // WK 3rd-hit finisher adds a subtle mirrored counter-flash crescent
  if (!isWP && anim.comboStep === 3 && p > 0.25) {
    drawSweptArcTrail(gfx, ox, oy, reachPx * 0.88, reachPx * 0.58, endAng, curAng, 0xfef08a, 0xffffff, fade * 0.7);
  }

  const gripOffset = isBrick ? 12 : 9;
  const spritePx = reachPx * (isBrick ? 0.56 : isSword ? 0.92 : 0.84);
  setSprite(ox + Math.cos(curAng) * gripOffset, oy + Math.sin(curAng) * gripOffset, curAng, spritePx, isBrick ? 0.3 : 0.16);
}

interface SmoothedPos {
  x: number;
  y: number;
}

interface BurstVfxAnim {
  id: number;
  kind: 'explosion' | 'splash' | 'ripple';
  startAtMs: number;
  durationMs: number;
  x: number;
  y: number;
  radiusM: number;
  color: number;
  baseRot: number;
  primary: Sprite;
  ring?: Sprite;
}

function renderBurstVfxAnim(
  anim: BurstVfxAnim,
  p: number,
  sx: number,
  sy: number,
  ppm: number,
): void {
  const ease = easeOutCubic(p);
  const fade = p < 0.12 ? p / 0.12 : 1 - Math.pow((p - 0.12) / 0.88, 1.35);
  const baseDia = Math.max(20, anim.radiusM * 2 * ppm);

  anim.primary.position.set(sx, sy);
  if (anim.ring) {
    anim.ring.position.set(sx, sy);
  }

  if (anim.kind === 'explosion') {
    const coreScale = 0.28 + easeOutQuint(p) * 0.92;
    anim.primary.width = baseDia * coreScale;
    anim.primary.height = baseDia * coreScale;
    anim.primary.rotation = anim.baseRot + p * 0.35;
    anim.primary.alpha = Math.max(0, Math.min(1, fade * 1.15));
    if (anim.ring) {
      const rScale = 0.22 + ease * 1.05;
      anim.ring.width = baseDia * rScale;
      anim.ring.height = baseDia * rScale;
      anim.ring.rotation = -anim.baseRot + p * 0.55;
      anim.ring.alpha = Math.max(0, Math.min(1, (1 - p) * 1.05));
    }
    return;
  }

  if (anim.kind === 'splash') {
    const spScale = 0.25 + easeOutQuint(p) * 0.98;
    anim.primary.width = baseDia * spScale;
    anim.primary.height = baseDia * spScale;
    anim.primary.rotation = anim.baseRot + p * 0.45;
    anim.primary.alpha = Math.max(0, Math.min(1, fade));
    if (anim.ring) {
      const rScale = 0.35 + ease * 0.85;
      anim.ring.width = baseDia * rScale;
      anim.ring.height = baseDia * rScale;
      anim.ring.rotation = anim.baseRot - p * 0.3;
      anim.ring.alpha = Math.max(0, Math.min(1, (1 - p) * 0.78));
    }
    return;
  }

  // 'ripple': expanding shockwave / resonance wave
  const ripScale = 0.32 + ease * 0.88;
  anim.primary.width = baseDia * ripScale;
  anim.primary.height = baseDia * ripScale;
  anim.primary.rotation = anim.baseRot + p * 0.25;
  anim.primary.alpha = Math.max(0, Math.min(1, (1 - p) * 0.95));
}

function formatShortStatus(a: ActorView): string {
  const map: Record<string, string> = {
    h: '头', b: '胸', a: '腕', f: '足',
    p: '毒', u: '烧', i: '冻', e: '麻', w: '乱',
  };
  let out = '';
  for (const ch of a.injuries || '') out += map[ch] || '';
  for (const ch of a.ailments || '') out += map[ch] || '';
  return out;
}

export class ArenaRenderer {
  private app: Application;
  private reg: SpriteRegistry = {
    groundMoonless: null,
    coverCrate: null,
    chestSupply: null,
    propCorpse: null,
    grassBushPatch: null,
    grassBushPatchV: null,
    vfxExplosionFire: null,
    vfxExplosionRing: null,
    vfxSplashBurst: null,
    vfxShockRipple: null,
    itemIcons: {},
    biomeGrounds: {},
    biomeCovers: {},
    portraits: new Map(),
  };

  private worldLayer = new Container();
  private groundTiling: TilingSprite | null = null;
  private gridGfx = new Graphics();
  private propLayer = new Container();
  private smokeGfx = new Graphics();
  private mineGfx = new Graphics();
  private corpseLayer = new Container();
  private actorLayer = new Container();
  private bushLayer = new Container();
  private swingLayer = new Container();
  private vfxGfx = new Graphics();
  private fxLayer = new Container();
  private floatLayer = new Container();
  private fogCanvas: HTMLCanvasElement | null = null;
  private fogTex: Texture | null = null;
  private fogSprite: Sprite | null = null;
  private fogGfx = new Graphics();
  private itemSenseLayer = new Container();
  private ringGfx = new Graphics();

  private crateSprites = new Map<string, Sprite>();
  private bushSprites = new Map<string, Sprite>();
  private chestNodes = new Map<number, {
    root: Container;
    ring: Graphics;
    sprite: Sprite;
    badge: Text;
  }>();
  private corpseNodes = new Map<number, {
    root: Container;
    aura: Graphics;
    sprite: Sprite | null;
    label: Text;
  }>();
  private slashAnims = new Map<number, MeleeSwingAnim>();
  private burstAnims = new Map<number, BurstVfxAnim>();
  private floatNodes = new Map<number, {
    root: Container;
    dmg: Text;
    tag: Text;
  }>();
  private actorNodes = new Map<number, {
    root: Container;
    ring: Graphics;
    portraitMask: Graphics;
    portrait?: Sprite;
    hpBg: Graphics;
    label: Text;
    statusLabel: Text;
    smoothed: SmoothedPos;
  }>();
  private itemNodes = new Map<number, {
    root: Container;
    aura: Graphics;
    sprite: Sprite | null;
    label: Text;
    directional: boolean;
  }>();

  public showDebugRings = false;
  private ppm = BASE_PPM;
  private camX = 30;
  private camY = 30;
  private unwrappedCamX = 30;
  private unwrappedCamY = 30;
  private lastMapId = -1;
  private currentBiomeId: BiomeId = 'moonless';
  private lastScreenActors: Array<{ actor: ActorView; sx: number; sy: number; r: number }> = [];
  private fogLastBaseR = -1;
  private fogLastBonusR = -1;
  private fogLastHalfRad = -1;
  private fogLastYaw = -999;
  private fogLastExtent = -1;
  private fogLastScopeR = -1;
  private fogLastScopeRelX = -9999;
  private fogLastScopeRelY = -9999;
  private cursorPxX = -999;
  private cursorPxY = -999;
  private cursorHasPos = false;
  private reticleGfx = new Graphics();
  private reticleSpreadPx = 0;
  private reticleSpreadInit = false;
  private reticleLastWepKey = '';

  constructor() {
    this.app = new Application();
  }

  async init(container: HTMLElement): Promise<void> {
    await this.app.init({
      resizeTo: container,
      antialias: true,
      backgroundColor: 0x05060a,
    });
    container.appendChild(this.app.canvas);

    this.reg = await loadArenaTextures();

    if (this.reg.groundMoonless) {
      this.groundTiling = new TilingSprite({
        texture: this.reg.groundMoonless,
        width: 5000,
        height: 5000,
      });
      this.groundTiling.anchor.set(0.5);
      this.updateGroundScale();
      this.worldLayer.addChild(this.groundTiling);
    }

    this.fogCanvas = document.createElement('canvas');
    this.fogCanvas.width = 512;
    this.fogCanvas.height = 512;
    this.fogTex = Texture.from(this.fogCanvas);
    this.fogSprite = new Sprite(this.fogTex);

    this.worldLayer.addChild(
      this.gridGfx,
      this.propLayer,
      this.corpseLayer,
      this.mineGfx,
      this.actorLayer,
      this.bushLayer,
      this.swingLayer,
      this.vfxGfx,
      this.fxLayer,
      this.floatLayer,
      this.smokeGfx,
      this.fogSprite,
      this.fogGfx,
      this.itemSenseLayer,
      this.ringGfx,
      this.reticleGfx,
    );

    this.app.stage.addChild(this.worldLayer);
  }

  destroy(): void {
    this.slashAnims.clear();
    this.burstAnims.clear();
    this.bushSprites.clear();
    this.fogTex?.destroy(true);
    this.fogTex = null;
    this.fogCanvas = null;
    this.fogSprite = null;
    this.app.destroy(true, { children: true });
  }

  zoomBy(deltaPpm: number): number {
    this.ppm = Math.max(MIN_PPM, Math.min(MAX_PPM, this.ppm + deltaPpm));
    this.updateGroundScale();
    return this.getZoomPct();
  }

  resetZoom(): number {
    this.ppm = BASE_PPM;
    this.updateGroundScale();
    return this.getZoomPct();
  }

  getZoomPct(): number {
    return Math.round((this.ppm / BASE_PPM) * 100);
  }

  private updateGroundScale(): void {
    if (!this.groundTiling || !this.groundTiling.texture) return;
    const texW = Math.max(1, this.groundTiling.texture.width);
    const tileScale = (6 * this.ppm) / texW;
    this.groundTiling.tileScale.set(tileScale, tileScale);
  }

  getAimYawFromScreen(clientX: number, clientY: number): number {
    const rect = this.app.canvas.getBoundingClientRect();
    const sx = clientX - rect.left - rect.width * 0.5;
    const sy = clientY - rect.top - rect.height * 0.5;
    return Math.atan2(sy, sx);
  }

  getAimDistMetersFromScreen(clientX: number, clientY: number): number {
    const rect = this.app.canvas.getBoundingClientRect();
    const sx = clientX - rect.left - rect.width * 0.5;
    const sy = clientY - rect.top - rect.height * 0.5;
    return Math.hypot(sx, sy) / this.ppm;
  }

  setCursorFromScreen(clientX: number, clientY: number): void {
    const rect = this.app.canvas.getBoundingClientRect();
    this.cursorPxX = clientX - rect.left;
    this.cursorPxY = clientY - rect.top;
    this.cursorHasPos = true;
  }

  hitTestEnemyAtScreen(clientX: number, clientY: number): ActorView | null {
    const rect = this.app.canvas.getBoundingClientRect();
    const px = clientX - rect.left;
    const py = clientY - rect.top;
    let best: ActorView | null = null;
    let bestD2 = Infinity;
    for (const entry of this.lastScreenActors) {
      const hitR = entry.r + 12;
      const dx = px - entry.sx;
      const dy = py - entry.sy;
      const d2 = dx * dx + dy * dy;
      if (d2 <= hitR * hitR && d2 < bestD2) {
        bestD2 = d2;
        best = entry.actor;
      }
    }
    return best;
  }

  render(snap: WorldSnapshot, predictedSelf?: { x: number; y: number }, dtSec = 1 / 60): void {
    const sw = this.app.screen.width;
    const sh = this.app.screen.height;
    const ppm = this.ppm;
    const selfX = predictedSelf?.x ?? snap.self.x;
    const selfY = predictedSelf?.y ?? snap.self.y;

    const biome = getBiomeForMap(snap.mapId);
    if (biome.id !== this.currentBiomeId || snap.mapId !== this.lastMapId) {
      this.currentBiomeId = biome.id;
      if (this.groundTiling) {
        const nextGround = this.reg.biomeGrounds[biome.id] ?? this.reg.groundMoonless;
        if (nextGround && this.groundTiling.texture !== nextGround) {
          this.groundTiling.texture = nextGround;
          this.updateGroundScale();
        }
      }
    }

    if (snap.mapId !== this.lastMapId) {
      this.lastMapId = snap.mapId;
      this.camX = selfX;
      this.camY = selfY;
      this.unwrappedCamX = selfX;
      this.unwrappedCamY = selfY;
    } else {
      const dxCam = wrapDelta(selfX - this.camX, MAP_SIZE) * 0.55;
      const dyCam = wrapDelta(selfY - this.camY, MAP_SIZE) * 0.55;
      this.unwrappedCamX += dxCam;
      this.unwrappedCamY += dyCam;
      this.camX = wrapCoord(this.camX + dxCam, MAP_SIZE);
      this.camY = wrapCoord(this.camY + dyCam, MAP_SIZE);
    }

    const toScreenX = (wx: number) => sw * 0.5 + wrapDelta(wx - this.camX, MAP_SIZE) * ppm;
    const toScreenY = (wy: number) => sh * 0.5 + wrapDelta(wy - this.camY, MAP_SIZE) * ppm;

    if (this.groundTiling) {
      this.groundTiling.position.set(sw * 0.5, sh * 0.5);
      this.groundTiling.tilePosition.set(-this.unwrappedCamX * ppm, -this.unwrappedCamY * ppm);
    }

    this.gridGfx.clear();
    for (let m = 0; m < MAP_SIZE; m += 10) {
      const gx = toScreenX(m);
      const gy = toScreenY(m);
      this.gridGfx.moveTo(gx, 0).lineTo(gx, sh).stroke({ color: biome.gridColor, width: m === 0 ? 2 : 1, alpha: m === 0 ? 0.48 : 0.24 });
      this.gridGfx.moveTo(0, gy).lineTo(sw, gy).stroke({ color: biome.gridColor, width: m === 0 ? 2 : 1, alpha: m === 0 ? 0.48 : 0.24 });
    }

    this.syncObstacles(snap, toScreenX, toScreenY, ppm);
    this.syncBushes(snap, selfX, selfY, toScreenX, toScreenY, ppm);
    this.syncChests(snap, toScreenX, toScreenY, ppm);
    this.syncCorpses(snap, toScreenX, toScreenY, ppm);

    this.mineGfx.clear();
    for (const m of snap.mines ?? []) {
      const mx = toScreenX(m.x);
      const my = toScreenY(m.y);
      const elemCol = (m.elem && ELEM_HEX[m.elem]) || 0xdc2626;
      if (m.armed) {
        if (this.showDebugRings) {
          this.mineGfx.circle(mx, my, m.radiusM * ppm).stroke({ color: elemCol, width: 1.4, alpha: 0.42 });
        }
        this.mineGfx.circle(mx, my, 9).fill({ color: elemCol, alpha: 0.92 }).stroke({ color: 0xfef08a, width: 2 });
        this.mineGfx.circle(mx, my, 13).stroke({ color: elemCol, width: 1.4, alpha: 0.55 });
      } else {
        this.mineGfx.circle(mx, my, 10).stroke({ color: elemCol, width: 2, alpha: 0.9 });
        drawArcProgress(this.mineGfx, mx, my, 14, m.armPct, { color: 0xfde047, width: 2.5 });
      }
    }
    // Natural & deployed round traps (1.0m damage diameter / red warning indicator inside discovery radius)
    for (const tr of snap.traps ?? []) {
      const tx = toScreenX(tr.x);
      const ty = toScreenY(tr.y);
      const blastPx = Math.max(6, tr.radiusM * ppm);
      this.mineGfx
        .circle(tx, ty, blastPx)
        .fill({ color: 0xdc2626, alpha: 0.28 })
        .stroke({ color: 0xf87171, width: 2, alpha: 0.95 });
      this.mineGfx
        .circle(tx, ty, Math.max(4, blastPx * 0.45))
        .fill({ color: 0xef4444, alpha: 0.92 })
        .stroke({ color: 0xfca5a5, width: 1.2 });
    }

    const renderSelf = { ...snap.self, x: selfX, y: selfY };
    const visibleActors = [renderSelf, ...(snap.actors ?? [])];
    this.syncActors(visibleActors, snap.self.id, snap.self.teamId ?? '', toScreenX, toScreenY, ppm);

    this.vfxGfx.clear();
    const nowMs = performance.now();
    const nowSec = nowMs * 0.001;
    const sxSelf = toScreenX(selfX);
    const sySelf = toScreenY(selfY);

    // WP charge live attack area & dash trajectory preview
    if (snap.self.attackCharging) {
      const pct = Math.max(0, Math.min(1, snap.self.attackChargePct ?? 0));
      const wc = snap.self.weaponClass || '';
      const yaw = snap.self.aimYaw;
      const previewCol = pct >= 0.999 ? 0xfacc15 : 0xfb923c;
      if (wc === 'wp_heavy_club') {
        const len = (0.30 + 0.70 * pct) * 2.4 * ppm;
        const halfW = (0.30 + 0.70 * pct) * 0.7 * ppm;
        const fx = Math.cos(yaw), fy = Math.sin(yaw);
        const rx = -fy * halfW, ry = fx * halfW;
        this.vfxGfx
          .moveTo(sxSelf + rx, sySelf + ry)
          .lineTo(sxSelf + fx * len + rx, sySelf + fy * len + ry)
          .lineTo(sxSelf + fx * len - rx, sySelf + fy * len - ry)
          .lineTo(sxSelf - rx, sySelf - ry)
          .closePath()
          .fill({ color: previewCol, alpha: 0.22 })
          .stroke({ color: previewCol, width: 2, alpha: 0.88 });
      } else if (wc === 'wp_gauntlet') {
        const dashPx = (1.5 * pct) * ppm;
        const ex = sxSelf + Math.cos(yaw) * dashPx;
        const ey = sySelf + Math.sin(yaw) * dashPx;
        if (dashPx > 2) {
          this.vfxGfx.moveTo(sxSelf, sySelf).lineTo(ex, ey).stroke({ color: previewCol, width: 3, alpha: 0.8 });
        }
        this.vfxGfx.circle(ex, ey, 1.35 * ppm).fill({ color: previewCol, alpha: 0.16 }).stroke({ color: previewCol, width: 2, alpha: 0.9 });
      } else if (wc === 'wp_whip') {
        const half = (130 * 0.5 * Math.PI) / 180;
        const fullR = 3.0 * ppm;
        const nearR = 0.9 * ppm;
        if (pct < 0.999) {
          this.vfxGfx.moveTo(sxSelf, sySelf).arc(sxSelf, sySelf, nearR, yaw - half, yaw + half).closePath().fill({ color: 0xfb923c, alpha: 0.26 }).stroke({ color: 0xfb923c, width: 2, alpha: 0.9 });
          this.vfxGfx.arc(sxSelf, sySelf, fullR, yaw - half, yaw + half).stroke({ color: 0x94a3b8, width: 1.2, alpha: 0.35 });
        } else {
          // Outer annular zone illuminated; inner 30% dimmed deadzone
          this.vfxGfx.moveTo(sxSelf, sySelf).arc(sxSelf, sySelf, nearR, yaw - half, yaw + half).closePath().stroke({ color: 0x64748b, width: 1.5, alpha: 0.55 });
          this.vfxGfx
            .moveTo(sxSelf + Math.cos(yaw - half) * nearR, sySelf + Math.sin(yaw - half) * nearR)
            .lineTo(sxSelf + Math.cos(yaw - half) * fullR, sySelf + Math.sin(yaw - half) * fullR)
            .arc(sxSelf, sySelf, fullR, yaw - half, yaw + half)
            .lineTo(sxSelf + Math.cos(yaw + half) * nearR, sySelf + Math.sin(yaw + half) * nearR)
            .arc(sxSelf, sySelf, nearR, yaw + half, yaw - half, true)
            .closePath()
            .fill({ color: 0xfacc15, alpha: 0.28 })
            .stroke({ color: 0xfacc15, width: 2.5, alpha: 0.95 });
        }
      } else {
        const isBrick = wc === 'wp_brick';
        const rng = isBrick ? 1.45 * ppm : (0.30 + 0.70 * pct) * 2.2 * ppm;
        const half = ((isBrick ? 100 : 115) * 0.5 * Math.PI) / 180;
        this.vfxGfx.moveTo(sxSelf, sySelf).arc(sxSelf, sySelf, rng, yaw - half, yaw + half).closePath().fill({ color: previewCol, alpha: 0.22 }).stroke({ color: previewCol, width: 2.2, alpha: 0.9 });
      }
    }

    // WC reverse slingshot aim preview while holding left-click / J
    if (snap.self.aimingThrow) {
      const pullDist = snap.self.aimDistM ?? 4.0;
      const isLob = snap.self.weaponClass === 'wc_lob';
      const targetDist = isLob ? Math.max(1.8, Math.min(12.0, pullDist * 2.0)) : 11.5;
      const backX = sxSelf - Math.cos(snap.self.aimYaw) * pullDist * ppm;
      const backY = sySelf - Math.sin(snap.self.aimYaw) * pullDist * ppm;
      this.vfxGfx.moveTo(backX, backY).lineTo(sxSelf, sySelf).stroke({ color: 0xfde047, width: 1.5, alpha: 0.55 });
      this.vfxGfx.circle(backX, backY, 4).stroke({ color: 0xfde047, width: 1.5, alpha: 0.7 });

      const tx = wrapCoord(selfX + Math.cos(snap.self.aimYaw) * targetDist, MAP_SIZE);
      const ty = wrapCoord(selfY + Math.sin(snap.self.aimYaw) * targetDist, MAP_SIZE);
      const ex = toScreenX(tx);
      const ey = toScreenY(ty);
      if (isLob) {
        this.vfxGfx.moveTo(sxSelf, sySelf).lineTo(ex, ey).stroke({ color: 0xf97316, width: 2, alpha: 0.65 });
        this.vfxGfx.circle(ex, ey, 1.8 * ppm).fill({ color: 0xf97316, alpha: 0.16 }).stroke({ color: 0xfb923c, width: 2, alpha: 0.9 });
        this.vfxGfx.circle(ex, ey, 4).fill({ color: 0xfef08a });
      } else {
        const fx = Math.cos(snap.self.aimYaw), fy = Math.sin(snap.self.aimYaw);
        const halfW = 0.42 * ppm;
        const rx = -fy * halfW, ry = fx * halfW;
        const lenPx = targetDist * ppm;
        this.vfxGfx
          .moveTo(sxSelf + rx, sySelf + ry)
          .lineTo(sxSelf + fx * lenPx + rx, sySelf + fy * lenPx + ry)
          .lineTo(sxSelf + fx * lenPx - rx, sySelf + fy * lenPx - ry)
          .lineTo(sxSelf - rx, sySelf - ry)
          .closePath()
          .fill({ color: 0xfb923c, alpha: 0.12 })
          .stroke({ color: 0xfde047, width: 1.6, alpha: 0.72 });
      }
    }

    // WJ telescope scope circle visual indicator
    if ((snap.self.scopeFogRadiusM ?? 0) > 0.1 && this.cursorHasPos) {
      const scR = (snap.self.scopeFogRadiusM ?? 1.0) * ppm;
      this.vfxGfx.circle(this.cursorPxX, this.cursorPxY, scR).stroke({ color: 0x38bdf8, width: 1.6, alpha: 0.8 });
      this.vfxGfx
        .moveTo(this.cursorPxX - 6, this.cursorPxY)
        .lineTo(this.cursorPxX + 6, this.cursorPxY)
        .moveTo(this.cursorPxX, this.cursorPxY - 6)
        .lineTo(this.cursorPxX, this.cursorPxY + 6)
        .stroke({ color: 0x38bdf8, width: 1.2, alpha: 0.75 });
    }

    for (const p of snap.projectiles ?? []) {
      const px = toScreenX(p.x);
      const py = toScreenY(p.y);
      drawStyledProjectileFX(this.vfxGfx, p, px, py, ppm, nowSec);
      if ((p.kind === 'thrown' || p.kind === 'cannon' || p.kind === 'wf_orb') && p.targetX !== undefined && p.targetY !== undefined && p.landRadiusM) {
        const ringCol = p.kind === 'cannon' ? 0xef4444 : 0xfb923c;
        this.vfxGfx.circle(toScreenX(p.targetX), toScreenY(p.targetY), p.landRadiusM * ppm).stroke({ color: ringCol, width: 1.6, alpha: 0.5 });
      }
    }

    const actorScreenPos = new Map<number, { sx: number; sy: number }>();
    for (const sa of this.lastScreenActors) {
      actorScreenPos.set(sa.actor.id, { sx: sa.sx, sy: sa.sy });
    }

    for (const s of snap.slashes ?? []) {
      const sx = toScreenX(s.x);
      const sy = toScreenY(s.y);
      if (s.kind === 'explosion' || s.kind === 'mini_explosion' || s.kind === 'WC_land' || s.kind === 'wf_charge' || s.kind === 'song_ring') {
        if (!this.burstAnims.has(s.id)) {
          const isLargeExp = s.kind === 'explosion';
          const isSplash = s.kind === 'mini_explosion' || s.kind === 'WC_land';
          const isRipple = s.kind === 'song_ring' || s.kind === 'wf_charge';
          const defaultCol = s.kind === 'song_ring' ? 0xf472b6 : s.kind === 'wf_charge' ? 0xfacc15 : s.kind === 'WC_land' ? 0xfb923c : 0xf97316;
          const col = parseHexColor(s.color, defaultCol);
          const primaryTex = isLargeExp
            ? (this.reg.vfxExplosionFire ?? this.reg.vfxSplashBurst)
            : isSplash
              ? (this.reg.vfxSplashBurst ?? this.reg.vfxExplosionFire)
              : (this.reg.vfxShockRipple ?? this.reg.vfxExplosionRing);
          const ringTex = isLargeExp ? this.reg.vfxExplosionRing : isSplash ? (this.reg.vfxExplosionRing ?? this.reg.vfxShockRipple) : null;
          if (primaryTex) {
            const primary = new Sprite(primaryTex);
            primary.anchor.set(0.5);
            primary.blendMode = isLargeExp || isSplash || s.kind === 'wf_charge' ? 'add' : 'normal';
            if (!isLargeExp || col !== 0xf97316) {
              primary.tint = col;
            }
            this.fxLayer.addChild(primary);
            let ring: Sprite | undefined;
            if (ringTex) {
              ring = new Sprite(ringTex);
              ring.anchor.set(0.5);
              ring.blendMode = 'add';
              ring.tint = col;
              this.fxLayer.addChild(ring);
            }
            const durMs = Math.max(
              isLargeExp ? 360 : isRipple ? 650 : 280,
              Math.round((s.ttl || 0.28) * 1000),
            );
            this.burstAnims.set(s.id, {
              id: s.id,
              kind: isLargeExp ? 'explosion' : isSplash ? 'splash' : 'ripple',
              startAtMs: nowMs,
              durationMs: durMs,
              x: s.x,
              y: s.y,
              radiusM: Math.max(0.5, s.radiusM || 1.2),
              color: col,
              baseRot: ((s.id * 97) % 360) * (Math.PI / 180),
              primary,
              ring,
            });
          }
        }
      } else if (s.kind === 'WF_wave' || s.kind === 'beam') {
        drawOrientedBeamFX(this.vfxGfx, s, sx, sy, ppm);
      } else if (s.kind === 'deflect') {
        const half = (s.arcDeg * 0.5 * Math.PI) / 180;
        const alpha = Math.min(1, s.ttl * 2.5);
        this.vfxGfx
          .arc(sx, sy, s.radiusM * ppm, s.yaw - half, s.yaw + half)
          .stroke({ color: 0x38bdf8, width: 4, alpha })
          .stroke({ color: 0xe0f2fe, width: 1.5, alpha: alpha * 0.9 });
        this.vfxGfx.beginPath();
      } else if (s.kind === 'WK' || s.kind === 'WP' || s.kind === 'WN' || s.kind === 'gunbutt') {
        let anim = this.slashAnims.get(s.id);
        if (!anim) {
          const tex = resolveSwingWeaponTexture(this.reg, s.subKind, s.kind);
          let spr: Sprite | undefined;
          if (tex && s.kind !== 'WN' && s.subKind !== 'wn_unarmed') {
            spr = new Sprite(tex);
            spr.visible = false;
            this.swingLayer.addChild(spr);
          }
          anim = {
            id: s.id,
            ownerId: s.ownerId,
            kind: s.kind,
            subKind: s.subKind || '',
            comboStep: s.comboStep ?? 1,
            startAtMs: nowMs,
            durationMs: Math.max(200, Math.round((s.ttl || 0.22) * 1000)),
            x: s.x,
            y: s.y,
            yaw: s.yaw,
            minRadiusM: s.minRadiusM ?? 0,
            radiusM: s.radiusM,
            widthM: s.widthM ?? 0,
            arcDeg: s.arcDeg,
            color: parseHexColor(s.color, 0x38bdf8),
            sprite: spr,
          };
          this.slashAnims.set(s.id, anim);
        } else {
          anim.x = s.x;
          anim.y = s.y;
        }
      }
    }

    // Drive all active melee & gun-butt swing controllers smoothly at 60fps
    for (const [id, anim] of this.slashAnims.entries()) {
      const elapsed = nowMs - anim.startAtMs;
      if (elapsed >= anim.durationMs) {
        if (anim.sprite) {
          this.swingLayer.removeChild(anim.sprite);
          anim.sprite.destroy();
        }
        this.slashAnims.delete(id);
        continue;
      }
      const p = Math.max(0, Math.min(1, elapsed / anim.durationMs));
      const ownerPos = actorScreenPos.get(anim.ownerId);
      const ox = ownerPos ? ownerPos.sx : toScreenX(anim.x);
      const oy = ownerPos ? ownerPos.sy : toScreenY(anim.y);
      renderMeleeSwingAnim(this.vfxGfx, anim, p, ox, oy, ppm);
    }

    // Drive animated explosion fireball, shockwave, splash, and ripple sprites cleanly at 60fps
    for (const [id, anim] of this.burstAnims.entries()) {
      const elapsed = nowMs - anim.startAtMs;
      if (elapsed >= anim.durationMs) {
        this.fxLayer.removeChild(anim.primary);
        anim.primary.destroy();
        if (anim.ring) {
          this.fxLayer.removeChild(anim.ring);
          anim.ring.destroy();
        }
        this.burstAnims.delete(id);
        continue;
      }
      const p = Math.max(0, Math.min(1, elapsed / anim.durationMs));
      renderBurstVfxAnim(anim, p, toScreenX(anim.x), toScreenY(anim.y), ppm);
    }
    this.syncCombatFloats(snap.combatFloats ?? [], toScreenX, toScreenY);

    this.smokeGfx.clear();
    for (const sm of snap.smokes ?? []) {
      const sx = toScreenX(sm.x);
      const sy = toScreenY(sm.y);
      this.smokeGfx.circle(sx, sy, sm.radiusM * ppm).fill({ color: 0x64748b, alpha: 0.65 }).stroke({ color: 0xcbd5e1, width: 1.5, alpha: 0.5 });
    }

    this.renderFog(renderSelf, sw, sh, toScreenX(selfX), toScreenY(selfY), ppm);
    this.syncItemSense(snap.items ?? [], toScreenX, toScreenY);

    this.ringGfx.clear();
    if (this.showDebugRings) {
      const sx = toScreenX(selfX);
      const sy = toScreenY(selfY);
      this.ringGfx.circle(sx, sy, snap.self.enemyVisionM * ppm).stroke({ color: 0x38bdf8, width: 1.2, alpha: 0.35 });
      this.ringGfx.circle(sx, sy, snap.self.itemSenseM * ppm).stroke({ color: 0x98fb98, width: 1, alpha: 0.25 });
      if (snap.self.detectRadiusM > 0) {
        this.ringGfx.circle(sx, sy, snap.self.detectRadiusM * ppm).stroke({
          color: snap.self.stealth ? 0xa3e635 : 0xfacc15,
          width: 1.5,
          alpha: snap.self.stealth ? 0.65 : 0.3,
        });
      }
      const trapR = snap.self.trapDetectRadiusM ?? 1.3;
      this.ringGfx.circle(sx, sy, trapR * ppm).stroke({
        color: trapR >= 2.5 ? 0xf97316 : 0xf87171,
        width: trapR >= 2.5 ? 1.5 : 1.0,
        alpha: trapR >= 2.5 ? 0.55 : 0.28,
      });
    }
    this.drawReticle(snap, dtSec);
  }

  private renderFog(self: ActorView, sw: number, sh: number, cx: number, cy: number, ppm: number): void {
    this.fogGfx.clear();
    const baseR = Math.max(24, self.enemyVisionM * ppm);
    const hasSector = self.sectorBonusM > 0.01 && self.sectorHalfDeg > 0.5;
    const bonusR = hasSector ? (self.enemyVisionM + self.sectorBonusM) * ppm : baseR;
    const halfRad = (self.sectorHalfDeg * Math.PI) / 180;
    const featherPx = Math.max(24, Math.min(78, baseR * 0.26));
    const fadeInOffset = -featherPx * 0.62;
    const fadeOutOffset = featherPx * 0.38;
    const fogMaxAlpha = 0.90;

    const scopeR = (self.scopeFogRadiusM ?? 0) > 0.1 && this.cursorHasPos ? (self.scopeFogRadiusM ?? 1.0) * ppm : 0;
    const ix = Math.round(cx);
    const iy = Math.round(cy);
    const scopeRelX = scopeR > 0 ? this.cursorPxX - ix : 0;
    const scopeRelY = scopeR > 0 ? this.cursorPxY - iy : 0;
    let extent = Math.ceil(Math.max(baseR, bonusR) + fadeOutOffset + 8);
    if (scopeR > 0) {
      extent = Math.max(extent, Math.ceil(Math.max(Math.abs(scopeRelX), Math.abs(scopeRelY)) + scopeR + 16));
    }

    if (this.fogCanvas && this.fogTex && this.fogSprite) {
      const size = this.fogCanvas.width;
      const half = size * 0.5;
      const scale = half / extent;
      const yawDiff = Math.abs(wrapDelta(self.aimYaw - this.fogLastYaw, Math.PI * 2));
      const scopeMoved =
        scopeR > 0 &&
        Math.hypot(scopeRelX - this.fogLastScopeRelX, scopeRelY - this.fogLastScopeRelY) > 2.0;
      const needsRedraw =
        Math.abs(baseR - this.fogLastBaseR) > 1.0 ||
        Math.abs(bonusR - this.fogLastBonusR) > 1.0 ||
        Math.abs(halfRad - this.fogLastHalfRad) > 0.01 ||
        Math.abs(scopeR - this.fogLastScopeR) > 1.0 ||
        scopeMoved ||
        this.fogLastExtent !== extent ||
        (hasSector && yawDiff > 0.015);

      if (needsRedraw) {
        const ctx = this.fogCanvas.getContext('2d');
        if (ctx) {
          ctx.clearRect(0, 0, size, size);
          if (!hasSector) {
            const rInner = Math.max(0, (baseR + fadeInOffset) * scale);
            const rOuter = Math.min(half - 1, (baseR + fadeOutOffset) * scale);
            const grad = ctx.createRadialGradient(half, half, rInner, half, half, Math.max(rInner + 1, rOuter));
            grad.addColorStop(0.0, 'rgba(2, 3, 6, 0.00)');
            grad.addColorStop(0.20, 'rgba(2, 3, 6, 0.094)');
            grad.addColorStop(0.40, 'rgba(2, 3, 6, 0.317)');
            grad.addColorStop(0.60, 'rgba(2, 3, 6, 0.583)');
            grad.addColorStop(0.80, 'rgba(2, 3, 6, 0.806)');
            grad.addColorStop(1.0, `rgba(2, 3, 6, ${fogMaxAlpha})`);
            ctx.fillStyle = grad;
            ctx.fillRect(0, 0, size, size);
          } else {
            ctx.fillStyle = `rgba(2, 3, 6, ${fogMaxAlpha})`;
            ctx.fillRect(0, 0, size, size);
            ctx.save();
            ctx.globalCompositeOperation = 'destination-out';
            const bandSteps = 20;
            const angSteps = 96;
            const coneBlend = Math.max(0.08, halfRad * 0.16);
            let prevTarget = fogMaxAlpha;
            for (let k = 1; k <= bandSteps; k++) {
              const u = k / bandSteps;
              const smoothU = u * u * (3 - 2 * u);
              const nextTarget = fogMaxAlpha * (1 - smoothU);
              const eraseAlpha = prevTarget > 1e-4 ? Math.min(1, Math.max(0, 1 - nextTarget / prevTarget)) : 1;
              prevTarget = nextTarget;
              const tOut = (k - 1) / (bandSteps - 1);
              const rOffset = fadeOutOffset - tOut * (fadeOutOffset - fadeInOffset);
              ctx.globalAlpha = eraseAlpha;
              ctx.fillStyle = '#000000';
              ctx.beginPath();
              for (let i = 0; i <= angSteps; i++) {
                const a = (i / angSteps) * Math.PI * 2;
                const d = Math.abs(wrapDelta(a - self.aimYaw, Math.PI * 2));
                let sectorFrac = 0;
                if (d <= halfRad - coneBlend) {
                  sectorFrac = 1;
                } else if (d < halfRad + coneBlend) {
                  const s = 1 - (d - (halfRad - coneBlend)) / (2 * coneBlend);
                  sectorFrac = s * s * (3 - 2 * s);
                }
                const radPx = Math.max(1, (baseR + (bonusR - baseR) * sectorFrac + rOffset) * scale);
                const px = half + Math.cos(a) * radPx;
                const py = half + Math.sin(a) * radPx;
                if (i === 0) ctx.moveTo(px, py);
                else ctx.lineTo(px, py);
              }
              ctx.closePath();
              ctx.fill();
            }
            ctx.restore();
          }
          if (scopeR > 0) {
            const fx = (scopeRelX + extent) * scale;
            const fy = (scopeRelY + extent) * scale;
            const sr = scopeR * scale;
            if (fx + sr >= 0 && fx - sr <= size && fy + sr >= 0 && fy - sr <= size) {
              ctx.save();
              ctx.globalCompositeOperation = 'destination-out';
              const sGrad = ctx.createRadialGradient(fx, fy, sr * 0.55, fx, fy, sr);
              sGrad.addColorStop(0, 'rgba(0,0,0,1)');
              sGrad.addColorStop(1, 'rgba(0,0,0,0)');
              ctx.fillStyle = sGrad;
              ctx.beginPath();
              ctx.arc(fx, fy, sr, 0, Math.PI * 2);
              ctx.fill();
              ctx.restore();
            }
          }
          this.fogTex.source.update();
        }
        this.fogLastBaseR = baseR;
        this.fogLastBonusR = bonusR;
        this.fogLastHalfRad = halfRad;
        this.fogLastYaw = self.aimYaw;
        this.fogLastExtent = extent;
        this.fogLastScopeR = scopeR;
        this.fogLastScopeRelX = scopeRelX;
        this.fogLastScopeRelY = scopeRelY;
      }

      this.fogSprite.position.set(ix - extent, iy - extent);
      this.fogSprite.width = extent * 2;
      this.fogSprite.height = extent * 2;

      const x0 = -300;
      const y0 = -300;
      const x3 = sw + 300;
      const y3 = sh + 300;
      const x1 = ix - extent;
      const x2 = ix + extent;
      const y1 = iy - extent;
      const y2 = iy + extent;

      // Always partition outer screen regions into 4 disjoint strips around fogSprite
      // so cursor scope holes never trigger PixiJS Earcut .cut() triangulation gaps.
      const topH = Math.min(y3, y1) - y0;
      if (topH > 0) this.fogGfx.rect(x0, y0, x3 - x0, topH);
      const botY = Math.max(y0, y2);
      const botH = y3 - botY;
      if (botH > 0) this.fogGfx.rect(x0, botY, x3 - x0, botH);
      const bandTop = Math.max(y0, y1);
      const bandBot = Math.min(y3, y2);
      if (bandBot > bandTop) {
        const leftW = Math.min(x3, x1) - x0;
        if (leftW > 0) this.fogGfx.rect(x0, bandTop, leftW, bandBot - bandTop);
        const rightX = Math.max(x0, x2);
        const rightW = x3 - rightX;
        if (rightW > 0) this.fogGfx.rect(rightX, bandTop, rightW, bandBot - bandTop);
      }
      this.fogGfx.fill({ color: 0x020306, alpha: fogMaxAlpha });
    }
  }

  private drawReticle(snap: WorldSnapshot, dtSec: number): void {
    this.reticleGfx.clear();
    const self = snap.self;
    const wk = self.weaponKey;
    if (!this.cursorHasPos || !self.alive || (wk !== 'WG' && wk !== 'WJ')) {
      this.reticleSpreadInit = false;
      this.reticleLastWepKey = wk;
      return;
    }

    const maxDeg = Math.max(1, self.gunMaxSpreadDeg ?? (wk === 'WJ' ? 34 : 20));
    const curDeg = Math.max(0, self.gunSpreadDeg ?? (wk === 'WJ' ? maxDeg : 15));
    const ratio = Math.max(0, Math.min(1, curDeg / maxDeg));
    const outerR = Math.max(22, Math.min(34, 16 + maxDeg * 0.55));
    const targetR = ratio <= 0.01 ? 2.5 : Math.max(3, outerR * ratio);

    if (!this.reticleSpreadInit || this.reticleLastWepKey !== wk) {
      this.reticleSpreadPx = targetR;
      this.reticleSpreadInit = true;
      this.reticleLastWepKey = wk;
    } else {
      const alpha = 1 - Math.exp(-22 * Math.max(0.001, Math.min(0.1, dtSec)));
      this.reticleSpreadPx += (targetR - this.reticleSpreadPx) * alpha;
    }

    const cx = this.cursorPxX;
    const cy = this.cursorPxY;
    const spreadR = Math.max(2.5, Math.min(outerR + 2, this.reticleSpreadPx));
    const locked = ratio <= 0.02;

    this.reticleGfx
      .circle(cx, cy, outerR)
      .stroke({ color: 0xe2e8f0, width: 1.2, alpha: 0.30 });

    const tIn = outerR - 5;
    const tOut = outerR + 6;
    this.reticleGfx
      .moveTo(cx - tOut, cy).lineTo(cx - tIn, cy)
      .moveTo(cx + tIn, cy).lineTo(cx + tOut, cy)
      .moveTo(cx, cy - tOut).lineTo(cx, cy - tIn)
      .moveTo(cx, cy + tIn).lineTo(cx, cy + tOut)
      .stroke({ color: 0x020617, width: 3.2, alpha: 0.55 });
    this.reticleGfx
      .moveTo(cx - tOut, cy).lineTo(cx - tIn, cy)
      .moveTo(cx + tIn, cy).lineTo(cx + tOut, cy)
      .moveTo(cx, cy - tOut).lineTo(cx, cy - tIn)
      .moveTo(cx, cy + tIn).lineTo(cx, cy + tOut)
      .stroke({ color: 0xf8fafc, width: 1.5, alpha: 0.88 });

    // Dynamic red spread convergence ring (outer edge while moving -> center dot when standing focused)
    this.reticleGfx
      .circle(cx, cy, spreadR)
      .stroke({
        color: locked ? 0xf87171 : 0xef4444,
        width: locked ? 2.0 : 1.8,
        alpha: locked ? 0.95 : 0.88,
      });

    this.reticleGfx
      .circle(cx, cy, 3.2)
      .fill({ color: 0x020617, alpha: 0.72 });
    this.reticleGfx
      .circle(cx, cy, 2.0)
      .fill({ color: locked ? 0xef4444 : 0xf8fafc, alpha: 0.98 });

    if (self.reloadLeft > 0) {
      this.reticleGfx
        .circle(cx, cy, outerR * 0.52)
        .stroke({ color: 0xfacc15, width: 1.5, alpha: 0.7 });
    }
  }

  private syncObstacles(snap: WorldSnapshot, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number): void {
    const active = new Set<string>();
    const coverTex = this.reg.biomeCovers[this.currentBiomeId] ?? this.reg.coverCrate;
    for (const ob of snap.obstacles ?? []) {
      active.add(ob.id);
      let sp = this.crateSprites.get(ob.id);
      if (!sp) {
        sp = coverTex ? new Sprite(coverTex) : new Sprite();
        this.propLayer.addChild(sp);
        this.crateSprites.set(ob.id, sp);
      } else if (coverTex && sp.texture !== coverTex) {
        sp.texture = coverTex;
      }
      sp.position.set(
        toScreenX(ob.x + ob.w * 0.5) - (ob.w * ppm) * 0.5,
        toScreenY(ob.y + ob.h * 0.5) - (ob.h * ppm) * 0.5,
      );
      sp.width = ob.w * ppm;
      sp.height = ob.h * ppm;
    }
    for (const [id, sp] of this.crateSprites.entries()) {
      if (!active.has(id)) {
        this.propLayer.removeChild(sp);
        this.crateSprites.delete(id);
      }
    }
  }

  private syncBushes(
    snap: WorldSnapshot,
    selfX: number,
    selfY: number,
    toScreenX: (x: number) => number,
    toScreenY: (y: number) => number,
    ppm: number,
  ): void {
    const active = new Set<string>();
    for (const b of snap.bushes ?? []) {
      active.add(b.id);
      const isVertical = b.h > b.w;
      const tex = isVertical
        ? (this.reg.grassBushPatchV ?? this.reg.grassBushPatch)
        : (this.reg.grassBushPatch ?? this.reg.grassBushPatchV);
      let sp = this.bushSprites.get(b.id);
      if (!sp) {
        sp = tex ? new Sprite(tex) : new Sprite();
        sp.anchor.set(0.5);
        this.bushLayer.addChild(sp);
        this.bushSprites.set(b.id, sp);
      } else if (tex && sp.texture !== tex) {
        sp.texture = tex;
      }
      const cx = b.x + b.w * 0.5;
      const cy = b.y + b.h * 0.5;
      sp.position.set(toScreenX(cx), toScreenY(cy));
      // Slight 1.18x feathered overhang aligns serrated grass blades cleanly with stealth footprint
      sp.width = b.w * ppm * 1.18;
      sp.height = b.h * ppm * 1.18;
      const selfInside = selfX >= b.x && selfX <= b.x + b.w && selfY >= b.y && selfY <= b.y + b.h;
      sp.alpha = selfInside ? 0.44 : 0.90;
    }
    for (const [id, sp] of this.bushSprites.entries()) {
      if (!active.has(id)) {
        this.bushLayer.removeChild(sp);
        this.bushSprites.delete(id);
      }
    }
  }

  private syncChests(snap: WorldSnapshot, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number): void {
    const active = new Set<number>();
    const nearId = snap.nearChestId ?? 0;
    for (const ch of snap.chests ?? []) {
      active.add(ch.id);
      const isLarge = (ch.tier || 'large') === 'large';
      const cnt = ch.itemCount ?? (ch.opened ? 0 : 1);
      const isNear = ch.id === nearId;
      let node = this.chestNodes.get(ch.id);
      if (!node) {
        const root = new Container();
        const ring = new Graphics();
        const sprite = this.reg.chestSupply ? new Sprite(this.reg.chestSupply) : new Sprite();
        sprite.anchor.set(0.5);
        const badge = new Text({
          text: '',
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 11,
            fontWeight: 'bold',
            fill: 0xfef08a,
            stroke: { color: 0x020617, width: 3 },
          }),
        });
        badge.anchor.set(0.5, 1);
        root.addChild(ring, sprite, badge);
        this.propLayer.addChild(root);
        node = { root, ring, sprite, badge };
        this.chestNodes.set(ch.id, node);
      }
      node.root.position.set(toScreenX(ch.x), toScreenY(ch.y));
      const size = (isLarge ? 1.75 : 1.2) * ppm;
      node.sprite.width = size;
      node.sprite.height = size;
      const depleted = ch.opened && cnt === 0;
      node.sprite.alpha = depleted ? 0.28 : 1.0;
      node.sprite.tint = depleted ? 0x64748b : isLarge ? 0xffe49e : 0xa5f3fc;

      node.ring.clear();
      const boxR = size * 0.62;
      if (isNear && !depleted) {
        if (this.showDebugRings) {
          node.ring.circle(0, 0, 2.6 * ppm).stroke({ color: 0x98fb98, width: 1.2, alpha: 0.35 });
        }
        node.ring.circle(0, 0, boxR + 4).stroke({ color: isLarge ? 0xfacc15 : 0x5eead4, width: 2.2, alpha: 0.9 });
      } else if (!ch.opened) {
        node.ring.circle(0, 0, boxR + 2).stroke({
          color: isLarge ? 0xf59e0b : 0x38bdf8,
          width: isLarge ? 1.8 : 1.1,
          alpha: isLarge ? 0.72 : 0.45,
        });
      } else if (cnt > 0) {
        node.ring.circle(0, 0, boxR + 2).stroke({ color: 0x98fb98, width: 1.4, alpha: 0.65 });
      }

      node.badge.position.set(0, -size * 0.56 - 2);
      if (depleted) {
        node.badge.text = '';
      } else if (isNear) {
        node.badge.text = ch.opened
          ? `[F] ${isLarge ? '宝箱' : '小箱'} (${cnt})`
          : `[F] 开启${isLarge ? '稀有宝箱' : '补给箱'}`;
        node.badge.style.fill = ch.opened ? 0x98fb98 : isLarge ? 0xfef08a : 0x67e8f9;
      } else if (ch.opened && cnt > 0) {
        node.badge.text = `${isLarge ? '宝箱' : '小箱'}(${cnt})`;
        node.badge.style.fill = 0x98fb98;
      } else if (isLarge) {
        node.badge.text = '稀有箱';
        node.badge.style.fill = 0xfbbf24;
      } else {
        node.badge.text = '';
      }
    }
    for (const [id, node] of this.chestNodes.entries()) {
      if (!active.has(id)) {
        this.propLayer.removeChild(node.root);
        this.chestNodes.delete(id);
      }
    }
  }

  private syncCorpses(snap: WorldSnapshot, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number): void {
    const active = new Set<number>();
    for (const cp of snap.corpses ?? []) {
      active.add(cp.id);
      let node = this.corpseNodes.get(cp.id);
      if (!node) {
        const root = new Container();
        const aura = new Graphics();
        let sprite: Sprite | null = null;
        if (this.reg.propCorpse) {
          sprite = new Sprite(this.reg.propCorpse);
          sprite.anchor.set(0.5);
          sprite.width = 28;
          sprite.height = 28;
        }
        const label = new Text({
          text: '',
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 12,
            fill: 0xfca5a5,
            stroke: { color: 0x020617, width: 3 },
          }),
        });
        label.anchor.set(0.5, 1);
        label.position.set(0, -17);
        root.addChild(aura);
        if (sprite) root.addChild(sprite);
        root.addChild(label);
        this.corpseLayer.addChild(root);
        node = { root, aura, sprite, label };
        this.corpseNodes.set(cp.id, node);
      }
      if (!node.sprite && this.reg.propCorpse) {
        const spr = new Sprite(this.reg.propCorpse);
        spr.anchor.set(0.5);
        spr.width = 28;
        spr.height = 28;
        node.root.addChildAt(spr, 1);
        node.sprite = spr;
      }
      node.root.position.set(toScreenX(cp.x), toScreenY(cp.y));
      const isNear = cp.id === snap.nearCorpseId;
      node.aura.clear();
      if (isNear && this.showDebugRings) {
        node.aura.circle(0, 0, 2.5 * ppm).stroke({ color: 0x98fb98, width: 1.2, alpha: 0.4 });
      }
      node.aura.ellipse(0, 10, 13, 5).fill({ color: 0x020617, alpha: 0.55 });
      if (isNear) {
        node.aura.circle(0, 0, 17).stroke({ color: 0x98fb98, width: 2, alpha: 0.78 });
      } else {
        node.aura.circle(0, 0, 15).stroke({ color: 0xf43f5e, width: 1.2, alpha: 0.38 });
      }
      if (!node.sprite) {
        node.aura.rect(-9, -11, 18, 22).fill({ color: 0x334155, alpha: 0.9 }).stroke({ color: 0x94a3b8, width: 1.5 });
      }
      node.label.text = `[遗体] ${cp.name}`;
    }
    for (const [id, node] of this.corpseNodes.entries()) {
      if (!active.has(id)) {
        this.corpseLayer.removeChild(node.root);
        this.corpseNodes.delete(id);
      }
    }
  }

  private syncActors(actors: ActorView[], selfId: number, selfTeamId: string, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number): void {
    const aliveIDs = new Set<number>();
    this.lastScreenActors = [];

    for (const a of actors) {
      aliveIDs.add(a.id);
      let node = this.actorNodes.get(a.id);
      if (!node) {
        const root = new Container();
        const ring = new Graphics();
        const portraitMask = new Graphics();
        portraitMask.circle(0, 0, 14).fill({ color: 0xffffff });
        const hpBg = new Graphics();
        const label = new Text({
          text: a.name,
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 12,
            fill: 0xf1f5f9,
            stroke: { color: 0x020617, width: 3 },
          }),
        });
        label.anchor.set(0.5, 1);

        const statusLabel = new Text({
          text: '',
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 11,
            fontWeight: 'bold',
            fill: 0xf87171,
            stroke: { color: 0x020617, width: 3 },
          }),
        });
        statusLabel.anchor.set(0.5, 0);

        root.addChild(ring, portraitMask, hpBg, label, statusLabel);
        this.actorLayer.addChild(root);
        node = { root, ring, portraitMask, hpBg, label, statusLabel, smoothed: { x: a.x, y: a.y } };
        this.actorNodes.set(a.id, node);
      }

      if (a.id === selfId) {
        node.smoothed.x = a.x;
        node.smoothed.y = a.y;
      } else {
        node.smoothed.x = wrapCoord(node.smoothed.x + wrapDelta(a.x - node.smoothed.x, MAP_SIZE) * 0.45, MAP_SIZE);
        node.smoothed.y = wrapCoord(node.smoothed.y + wrapDelta(a.y - node.smoothed.y, MAP_SIZE) * 0.45, MAP_SIZE);
      }

      const sx = toScreenX(node.smoothed.x);
      const sy = toScreenY(node.smoothed.y);
      const radiusPx = Math.max(11, (a.radiusM || 0.45) * ppm * 1.28);

      if (a.id !== selfId) {
        this.lastScreenActors.push({ actor: a, sx, sy, r: radiusPx });
      }

      node.portraitMask.clear();
      node.portraitMask.circle(0, 0, Math.max(8, radiusPx - 2)).fill({ color: 0xffffff });

      node.root.position.set(sx, sy);
      node.root.alpha = a.invulnerable ? 0.38 : a.stealth ? 0.45 : 1.0;

      const pTex = getOrLoadPortrait(this.reg, a.avatar);
      if (pTex && !node.portrait) {
        const pSp = new Sprite(pTex);
        pSp.anchor.set(0.5);
        pSp.mask = node.portraitMask;
        node.root.addChildAt(pSp, 2);
        node.portrait = pSp;
      }
      if (node.portrait) {
        const d = Math.max(16, (radiusPx - 2) * 2);
        node.portrait.width = d;
        node.portrait.height = d;
      }

      const clubColor = CLUB_COLORS[a.clubId] ?? 0x98fb98;
      node.ring.clear();
      node.ring.circle(0, 0, radiusPx).fill({ color: 0x111827, alpha: 0.85 }).stroke({
        color: a.superArmor ? 0xfef08a : a.deflecting ? 0x38bdf8 : clubColor,
        width: a.superArmor || a.deflecting ? 3.5 : 2.5,
      });
      if (a.id !== selfId && selfTeamId && a.teamId === selfTeamId) {
        node.ring.circle(0, 0, radiusPx + 4).stroke({ color: 0x22d3ee, width: 2.2, alpha: 0.9 });
      } else if (a.tier === 'boss') {
        node.ring.circle(0, 0, radiusPx + 4).stroke({ color: 0xf43f5e, width: 2.2, alpha: 0.85 });
        node.ring.circle(0, 0, radiusPx + 7).stroke({ color: 0xfacc15, width: 1.3, alpha: 0.7 });
      } else if (a.tier === 'artisan') {
        node.ring.circle(0, 0, radiusPx + 4).stroke({ color: 0xf59e0b, width: 1.8, alpha: 0.8 });
      } else if (a.tier === 'hologram' || a.tier === 'elite') {
        node.ring.circle(0, 0, radiusPx + 4).stroke({ color: 0x38bdf8, width: 1.5, alpha: 0.72 });
      }
      if (a.sprinting) {
        node.ring.circle(0, 0, radiusPx + 6).stroke({ color: 0xfb923c, width: 2.2, alpha: 0.85 });
      }
      if (a.reloadLeft > 0) {
        drawArcProgress(node.ring, 0, 0, radiusPx + 5, 1 - a.reloadLeft / 1.8, { color: 0xfacc15, width: 2.2 });
      }
      if (a.id === selfId && a.channelKind) {
        drawArcProgress(node.ring, 0, 0, radiusPx + 8, a.channelPct ?? 0, { color: 0x34d399, width: 3 });
      }

      const nx = Math.cos(a.aimYaw) * (radiusPx + 5);
      const ny = Math.sin(a.aimYaw) * (radiusPx + 5);
      node.ring.moveTo(Math.cos(a.aimYaw) * (radiusPx - 2), Math.sin(a.aimYaw) * (radiusPx - 2)).lineTo(nx, ny).stroke({ color: 0xfef08a, width: 2.5 });

      if (a.stunned) {
        node.ring.circle(0, 0, radiusPx + 6).stroke({ color: 0xfacc15, width: 2 });
      }
      if ((a.brickChaseLeft ?? 0) > 0) {
        node.ring.circle(0, 0, radiusPx + 7).stroke({ color: 0xfacc15, width: 2.8, alpha: 0.92 });
      }
      if (a.orbitVisual === 'sun_moon_dual') {
        const t = performance.now() * 0.003;
        const rOrbit = radiusPx + 10;
        node.ring.circle(Math.cos(t) * rOrbit, Math.sin(t) * rOrbit, 4.5).fill({ color: 0xfacc15 }).stroke({ color: 0xffffff, width: 1 });
        node.ring.circle(Math.cos(t + Math.PI) * rOrbit, Math.sin(t + Math.PI) * rOrbit, 4.5).fill({ color: 0xf8fafc }).stroke({ color: 0x38bdf8, width: 1 });
      } else if (a.orbitVisual === 'five_crystals') {
        const t = performance.now() * 0.0025;
        const rOrbit = radiusPx + 11;
        const cols = [0xef4444, 0xf97316, 0xfacc15, 0x3b82f6, 0x22c55e];
        for (let ci = 0; ci < 5; ci++) {
          const ang = t + ci * ((Math.PI * 2) / 5);
          node.ring.circle(Math.cos(ang) * rOrbit, Math.sin(ang) * rOrbit, 3.8).fill({ color: cols[ci] }).stroke({ color: 0xffffff, width: 1 });
        }
      }
      if ((a.shieldFlashLeft ?? 0) > 0) {
        const shieldAlpha = Math.min(1, (a.shieldFlashLeft ?? 0) * 2.0);
        node.ring.circle(0, 0, radiusPx + 8).fill({ color: 0x38bdf8, alpha: shieldAlpha * 0.28 }).stroke({ color: 0x7dd3fc, width: 3, alpha: shieldAlpha * 0.92 });
      }

      node.hpBg.clear();
      const barW = Math.max(38, radiusPx * 2.4);
      const barY = -radiusPx - 9;
      node.hpBg.rect(-barW * 0.5, barY, barW, 5).fill({ color: 0x090d16 });
      if (a.id === selfId) {
        const pct = Math.max(0, Math.min(1, a.hp / Math.max(1, a.maxHp)));
        node.hpBg.rect(-barW * 0.5, barY, barW * pct, 5).fill({ color: 0x4ade80 });
      } else {
        const col = a.hpState === '生命危险' ? 0xef4444 : a.hpState === '伤痕累累' ? 0xf59e0b : 0x38bdf8;
        const wRatio = a.hpState === '生命危险' ? 0.25 : a.hpState === '伤痕累累' ? 0.6 : 1.0;
        node.hpBg.rect(-barW * 0.5, barY, barW * wRatio, 5).fill({ color: col });
      }

      node.label.position.set(0, barY - 3);
      const isMate = a.id !== selfId && !!selfTeamId && a.teamId === selfTeamId;
      const tierPrefix = isMate ? '[队]' : a.tier === 'boss' ? '★' : a.tier === 'artisan' ? '◆' : a.tier === 'hologram' ? '◈' : '';
      const roleTag = a.isBot && a.npcTypeName ? a.npcTypeName : weaponShortLabel(a.weaponKey);
      node.label.text = `${tierPrefix}${a.name} [${roleTag}]`;

      const shortSt = formatShortStatus(a);
      node.statusLabel.position.set(0, radiusPx + 4);
      node.statusLabel.text = shortSt;
    }

    for (const [id, node] of this.actorNodes.entries()) {
      if (!aliveIDs.has(id)) {
        this.actorLayer.removeChild(node.root);
        this.actorNodes.delete(id);
      }
    }
  }

  private syncItemSense(items: GroundItemView[], toScreenX: (x: number) => number, toScreenY: (y: number) => number): void {
    const active = new Set<number>();
    const bobSec = performance.now() * 0.003;
    for (const it of items) {
      active.add(it.id);
      const iconKey = resolveItemIconKey(it);
      const iconTex = this.reg.itemIcons[iconKey] ?? null;
      const directional = isDirectionalWeaponIcon(iconKey);
      let node = this.itemNodes.get(it.id);
      if (!node) {
        const root = new Container();
        const aura = new Graphics();
        const isChestLoot = it.tier === 'chest';
        const col = isChestLoot ? 0xfacc15 : 0x98fb98;
        aura.ellipse(0, 9, 10, 4).fill({ color: 0x020617, alpha: 0.45 });
        let sprite: Sprite | null = null;
        if (iconTex) {
          sprite = new Sprite(iconTex);
          sprite.anchor.set(0.5);
          sprite.width = 24;
          sprite.height = 24;
          sprite.rotation = directional ? -0.58 : 0;
        }
        const label = new Text({
          text: it.name,
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 12,
            fill: col,
            stroke: { color: 0x020617, width: 3 },
          }),
        });
        label.anchor.set(0.5, 1);
        label.position.set(0, -15);
        root.addChild(aura);
        if (sprite) root.addChild(sprite);
        root.addChild(label);
        this.itemSenseLayer.addChild(root);
        node = { root, aura, sprite, label, directional };
        this.itemNodes.set(it.id, node);
      }
      if (!node.sprite && iconTex) {
        const spr = new Sprite(iconTex);
        spr.anchor.set(0.5);
        spr.width = 24;
        spr.height = 24;
        spr.rotation = directional ? -0.58 : 0;
        node.root.addChildAt(spr, 1);
        node.sprite = spr;
      }
      if (node.sprite) {
        node.sprite.y = Math.sin(bobSec + it.id * 0.7) * 1.3;
      }
      node.root.position.set(toScreenX(it.x), toScreenY(it.y));
    }
    for (const [id, node] of this.itemNodes.entries()) {
      if (!active.has(id)) {
        this.itemSenseLayer.removeChild(node.root);
        this.itemNodes.delete(id);
      }
    }
  }

  private syncCombatFloats(floats: CombatFloatView[], toScreenX: (x: number) => number, toScreenY: (y: number) => number): void {
    const active = new Set<number>();
    const fillMap: Record<string, number> = {
      phys: 0xf8fafc,
      elem: 0xc084fc,
      crit: 0xfacc15,
      shield: 0x38bdf8,
      recoil: 0xf43f5e,
      heal: 0x4ade80,
    };
    for (const f of floats) {
      active.add(f.id);
      let node = this.floatNodes.get(f.id);
      if (!node) {
        const root = new Container();
        const dmg = new Text({
          text: f.text,
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: f.color === 'crit' ? 16 : 14,
            fontWeight: 'bold',
            fill: fillMap[f.color] ?? 0xf8fafc,
            stroke: { color: 0x020617, width: 3.5 },
          }),
        });
        dmg.anchor.set(0.5, 1);
        const tag = new Text({
          text: '',
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 11,
            fontWeight: 'bold',
            fill: f.color === 'shield' ? 0x7dd3fc : f.color === 'recoil' ? 0xfda4af : 0xfef08a,
            stroke: { color: 0x020617, width: 3 },
          }),
        });
        tag.anchor.set(0.5, 0);
        tag.position.set(0, 1);
        root.addChild(dmg, tag);
        this.floatLayer.addChild(root);
        node = { root, dmg, tag };
        this.floatNodes.set(f.id, node);
      }
      const progress = Math.max(0, Math.min(1, 1 - f.ttl));
      node.root.position.set(toScreenX(f.x), toScreenY(f.y) - progress * 34);
      node.root.alpha = Math.min(1, f.ttl * 2.2);
      node.dmg.text = f.text;
      node.tag.text = (f.tags ?? []).slice(0, 2).join(' · ');
    }
    for (const [id, node] of this.floatNodes.entries()) {
      if (!active.has(id)) {
        this.floatLayer.removeChild(node.root);
        this.floatNodes.delete(id);
      }
    }
  }
}
