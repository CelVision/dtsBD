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
import { getBiomeForMap, getOrLoadPortrait, loadDemoTextures, type BiomeId, type SpriteRegistry } from './assets';
import type { ActorView, CombatFloatView, GroundItemView, WorldSnapshot } from './types';

export const MAP_SIZE = 90.0;
const BASE_PPM = 28;
const MIN_PPM = 16;
const MAX_PPM = 48;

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

interface SmoothedPos {
  x: number;
  y: number;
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
  private vfxGfx = new Graphics();
  private floatLayer = new Container();
  private fogCanvas: HTMLCanvasElement | null = null;
  private fogTex: Texture | null = null;
  private fogSprite: Sprite | null = null;
  private fogGfx = new Graphics();
  private itemSenseLayer = new Container();
  private ringGfx = new Graphics();

  private crateSprites = new Map<string, Sprite>();
  private chestNodes = new Map<number, {
    root: Container;
    ring: Graphics;
    sprite: Sprite;
    badge: Text;
  }>();
  private corpseNodes = new Map<number, {
    root: Container;
    box: Graphics;
    label: Text;
  }>();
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
    box: Graphics;
    label: Text;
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

    this.reg = await loadDemoTextures();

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
    this.fogCanvas.width = 256;
    this.fogCanvas.height = 256;
    this.fogTex = Texture.from(this.fogCanvas);
    this.fogSprite = new Sprite(this.fogTex);

    this.worldLayer.addChild(
      this.gridGfx,
      this.propLayer,
      this.corpseLayer,
      this.mineGfx,
      this.actorLayer,
      this.vfxGfx,
      this.floatLayer,
      this.smokeGfx,
      this.fogSprite,
      this.fogGfx,
      this.itemSenseLayer,
      this.ringGfx,
    );

    this.app.stage.addChild(this.worldLayer);
  }

  destroy(): void {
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

  render(snap: WorldSnapshot, predictedSelf?: { x: number; y: number }): void {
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
    for (const b of snap.bushes ?? []) {
      const bx = toScreenX(b.x + b.w * 0.5) - (b.w * ppm) * 0.5;
      const by = toScreenY(b.y + b.h * 0.5) - (b.h * ppm) * 0.5;
      this.gridGfx.roundRect(bx, by, b.w * ppm, b.h * ppm, 14).fill({ color: biome.bushFill, alpha: 0.48 }).stroke({ color: biome.bushStroke, width: 1.5, alpha: 0.45 });
    }

    this.syncObstacles(snap, toScreenX, toScreenY, ppm);
    this.syncChests(snap, toScreenX, toScreenY, ppm);
    this.syncCorpses(snap, toScreenX, toScreenY, ppm);

    this.mineGfx.clear();
    for (const m of snap.mines ?? []) {
      const mx = toScreenX(m.x);
      const my = toScreenY(m.y);
      if (m.armed) {
        if (this.showDebugRings) {
          this.mineGfx.circle(mx, my, m.radiusM * ppm).stroke({ color: 0xef4444, width: 1.2, alpha: 0.35 });
        }
        this.mineGfx.circle(mx, my, 9).fill({ color: 0xdc2626, alpha: 0.95 }).stroke({ color: 0xfef08a, width: 2 });
      } else {
        this.mineGfx.circle(mx, my, 10).stroke({ color: 0xf59e0b, width: 2, alpha: 0.9 });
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
    // WC guided throw aim preview while holding left-click / J
    if (snap.self.aimingThrow) {
      const dist = snap.self.aimDistM ?? 6.0;
      const sx = toScreenX(selfX);
      const sy = toScreenY(selfY);
      const tx = wrapCoord(selfX + Math.cos(snap.self.aimYaw) * dist, MAP_SIZE);
      const ty = wrapCoord(selfY + Math.sin(snap.self.aimYaw) * dist, MAP_SIZE);
      const ex = toScreenX(tx);
      const ey = toScreenY(ty);
      this.vfxGfx.moveTo(sx, sy).lineTo(ex, ey).stroke({ color: 0xf97316, width: 2, alpha: 0.65 });
      this.vfxGfx.circle(ex, ey, 1.4 * ppm).fill({ color: 0xf97316, alpha: 0.16 }).stroke({ color: 0xfb923c, width: 2, alpha: 0.9 });
      this.vfxGfx.circle(ex, ey, 4).fill({ color: 0xfef08a });
    }

    for (const p of snap.projectiles ?? []) {
      const px = toScreenX(p.x);
      const py = toScreenY(p.y);
      const ang = Math.atan2(p.vy, p.vx);
      const color = p.kind === 'bullet' ? 0xfacc15 : p.kind === 'talisman' ? 0xc084fc : 0xf97316;
      const tailX = px - Math.cos(ang) * 16;
      const tailY = py - Math.sin(ang) * 16;
      this.vfxGfx.moveTo(tailX, tailY).lineTo(px, py).stroke({ color, width: p.kind === 'bullet' ? 3 : 4, alpha: 0.95 });
      this.vfxGfx.circle(px, py, p.kind === 'bullet' ? 3.5 : 5.5).fill({ color: 0xffffff });
      if (p.kind === 'thrown' && p.targetX !== undefined && p.targetY !== undefined && p.landRadiusM) {
        this.vfxGfx.circle(toScreenX(p.targetX), toScreenY(p.targetY), p.landRadiusM * ppm).stroke({ color: 0xfb923c, width: 1.5, alpha: 0.45 });
      }
    }

    for (const s of snap.slashes ?? []) {
      const sx = toScreenX(s.x);
      const sy = toScreenY(s.y);
      if (s.kind === 'explosion') {
        const alpha = Math.min(1, s.ttl * 2.8);
        this.vfxGfx.circle(sx, sy, s.radiusM * ppm).fill({ color: 0xf97316, alpha: alpha * 0.38 }).stroke({ color: 0xfef08a, width: 3, alpha });
      } else if (s.kind === 'WC_land') {
        const alpha = Math.min(1, s.ttl * 4);
        this.vfxGfx.circle(sx, sy, s.radiusM * ppm).fill({ color: 0xfb923c, alpha: alpha * 0.28 }).stroke({ color: 0xfde047, width: 2.5, alpha });
      } else if (s.kind === 'song_ring') {
        const alpha = Math.min(1, s.ttl * 1.4);
        const expand = 1.0 - Math.min(1, s.ttl / 0.75) * 0.65;
        this.vfxGfx.circle(sx, sy, s.radiusM * expand * ppm).stroke({ color: 0xf472b6, width: 3, alpha }).stroke({ color: 0x38bdf8, width: 1.5, alpha: alpha * 0.7 });
      } else if (s.kind === 'WF_wave') {
        // Rectangular forward spirit energy strip (longer than melee)
        const len = s.radiusM * ppm;
        const halfW = ((s.widthM || 1.5) * 0.5) * ppm;
        const fx = Math.cos(s.yaw);
        const fy = Math.sin(s.yaw);
        const rx = -fy * halfW;
        const ry = fx * halfW;
        const alpha = Math.min(1, s.ttl * 4);
        this.vfxGfx
          .moveTo(sx + rx, sy + ry)
          .lineTo(sx + fx * len + rx, sy + fy * len + ry)
          .lineTo(sx + fx * len - rx, sy + fy * len - ry)
          .lineTo(sx - rx, sy - ry)
          .closePath()
          .fill({ color: 0xa855f7, alpha: alpha * 0.36 })
          .stroke({ color: 0xe879f9, width: 2.5, alpha });
        this.vfxGfx.moveTo(sx, sy).lineTo(sx + fx * len, sy + fy * len).stroke({ color: 0xf0abfc, width: 4, alpha });
      } else if (s.kind === 'gunbutt') {
        const half = (s.arcDeg * 0.5 * Math.PI) / 180;
        const alpha = Math.min(1, s.ttl * 4.5);
        this.vfxGfx
          .moveTo(sx, sy)
          .arc(sx, sy, s.radiusM * ppm, s.yaw - half, s.yaw + half)
          .closePath()
          .fill({ color: 0xfbbf24, alpha: alpha * 0.42 })
          .stroke({ color: 0xe2e8f0, width: 3.5, alpha });
      } else {
        const half = (s.arcDeg * 0.5 * Math.PI) / 180;
        const col = s.kind === 'deflect' ? 0x38bdf8 : s.kind === 'WP' ? 0xf59e0b : 0x67e8f9;
        this.vfxGfx.moveTo(sx, sy).arc(sx, sy, s.radiusM * ppm, s.yaw - half, s.yaw + half).closePath().fill({ color: col, alpha: 0.28 }).stroke({ color: col, width: 2.5, alpha: 0.9 });
      }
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
    const extent = Math.ceil(Math.max(baseR, bonusR) + fadeOutOffset + 8);
    const fogMaxAlpha = 0.90;

    if (this.fogCanvas && this.fogTex && this.fogSprite) {
      const size = this.fogCanvas.width;
      const half = size * 0.5;
      const scale = half / extent;
      const yawDiff = Math.abs(wrapDelta(self.aimYaw - this.fogLastYaw, Math.PI * 2));
      const needsRedraw =
        Math.abs(baseR - this.fogLastBaseR) > 1.0 ||
        Math.abs(bonusR - this.fogLastBonusR) > 1.0 ||
        Math.abs(halfRad - this.fogLastHalfRad) > 0.01 ||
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
          this.fogTex.source.update();
        }
        this.fogLastBaseR = baseR;
        this.fogLastBonusR = bonusR;
        this.fogLastHalfRad = halfRad;
        this.fogLastYaw = self.aimYaw;
        this.fogLastExtent = extent;
      }

      const ix = Math.round(cx);
      const iy = Math.round(cy);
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
        const box = new Graphics();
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
        label.position.set(0, -16);
        root.addChild(box, label);
        this.corpseLayer.addChild(root);
        node = { root, box, label };
        this.corpseNodes.set(cp.id, node);
      }
      node.root.position.set(toScreenX(cp.x), toScreenY(cp.y));
      const isNear = cp.id === snap.nearCorpseId;
      node.box.clear();
      if (isNear && this.showDebugRings) {
        node.box.circle(0, 0, 2.5 * ppm).stroke({ color: 0x98fb98, width: 1.2, alpha: 0.4 });
      }
      node.box
        .roundRect(-14, -10, 28, 20, 4)
        .fill({ color: 0x1e293b, alpha: 0.92 })
        .stroke({ color: isNear ? 0x98fb98 : 0xf43f5e, width: isNear ? 2.5 : 1.8 });
      node.box.moveTo(-7, -4).lineTo(7, 4).moveTo(7, -4).lineTo(-7, 4).stroke({ color: 0xf87171, width: 2 });
      node.label.text = `[尸体] ${cp.name}`;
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
      const roleTag = a.isBot && a.npcTypeName ? a.npcTypeName : a.weaponKey;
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
    for (const it of items) {
      active.add(it.id);
      let node = this.itemNodes.get(it.id);
      if (!node) {
        const root = new Container();
        const box = new Graphics();
        const isChestLoot = it.tier === 'chest';
        const col = isChestLoot ? 0xfacc15 : 0x98fb98;
        box.roundRect(-8, -8, 16, 16, 4).fill({ color: 0x090d16, alpha: 0.78 }).stroke({ color: col, width: 2 });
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
        label.position.set(0, -10);
        root.addChild(box, label);
        this.itemSenseLayer.addChild(root);
        node = { root, box, label };
        this.itemNodes.set(it.id, node);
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
