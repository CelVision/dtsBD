import type { ActorView, ObstacleView, WorldSnapshot } from './types';

const MAP_SIZE = 90.0;
const ACTOR_RADIUS = 0.45;
const BASE_MOVE_SPEED = 3.0;
const FIXED_DT = 1 / 30;
const MAX_PENDING_INPUTS = 90;

const STANCE_SPEED_MULT: Record<string, number> = {
  combat: 1.0,
  loot: 1.0,
  stealth_defend: 0.75,
  heal: 0.45,
};

interface PendingInput {
  seq: number;
  moveX: number;
  moveY: number;
  stance: string;
  weaponKey: string;
  injuries: string;
  slowed: boolean;
  reloading: boolean;
  fireSlowLeft: number;
  stealth: boolean;
  sprinting: boolean;
  phaseLeft: number;
  phaseWindupPct: number;
  speedMps: number;
  canPredictMove: boolean;
}

function wrapCoord(v: number): number {
  const r = v % MAP_SIZE;
  return r < 0 ? r + MAP_SIZE : r;
}

function wrapDelta(delta: number): number {
  const half = MAP_SIZE * 0.5;
  while (delta > half) delta -= MAP_SIZE;
  while (delta <= -half) delta += MAP_SIZE;
  return delta;
}

function circleHitsObstacle(cx: number, cy: number, r: number, obstacles: ObstacleView[]): boolean {
  for (const ob of obstacles) {
    const ox = ob.x + ob.w * 0.5;
    const oy = ob.y + ob.h * 0.5;
    const rx = ox + wrapDelta(cx - ox);
    const ry = oy + wrapDelta(cy - oy);
    const nearX = Math.max(ob.x, Math.min(rx, ob.x + ob.w));
    const nearY = Math.max(ob.y, Math.min(ry, ob.y + ob.h));
    const dx = rx - nearX;
    const dy = ry - nearY;
    if (dx * dx + dy * dy < r * r) {
      return true;
    }
  }
  return false;
}

function stepPhysics(
  x: number,
  y: number,
  moveX: number,
  moveY: number,
  speedMps: number,
  obstacles: ObstacleView[],
): { x: number; y: number } {
  const mag = Math.hypot(moveX, moveY);
  if (mag < 1e-6 || speedMps <= 0) {
    return { x, y };
  }
  const dx = (moveX / mag) * speedMps * FIXED_DT;
  const dy = (moveY / mag) * speedMps * FIXED_DT;
  let nextX = x;
  let nextY = y;

  const tryX = wrapCoord(x + dx);
  if (!circleHitsObstacle(tryX, y, ACTOR_RADIUS, obstacles)) {
    nextX = tryX;
  }
  const tryY = wrapCoord(y + dy);
  if (!circleHitsObstacle(nextX, tryY, ACTOR_RADIUS, obstacles)) {
    nextY = tryY;
  }
  return { x: nextX, y: nextY };
}

function computeBaseSpeed(
  weaponKey: string,
  injuries: string,
  slowed: boolean,
  reloading: boolean,
  fireSlowLeft = 0,
): number {
  let spd = BASE_MOVE_SPEED;
  if (weaponKey === 'WN') spd += 0.3;
  else if (weaponKey === 'WJ') spd *= 0.7;
  if (injuries.includes('f')) spd *= 0.8;
  if (slowed) spd *= 0.65;
  if (reloading) spd *= 0.7;
  if (fireSlowLeft > 0) {
    const ratio = Math.max(0, Math.min(1, fireSlowLeft / 0.5));
    spd *= 1.0 - 0.3 * ratio;
  }
  return spd;
}

function computePredictSpeedFromFlags(
  stance: string,
  weaponKey: string,
  injuries: string,
  slowed: boolean,
  reloading: boolean,
  fireSlowLeft: number,
  stealth: boolean,
  sprinting: boolean,
  phaseLeft: number,
  phaseWindupPct: number,
  speedMps: number,
): number {
  const baseSpeed = computeBaseSpeed(weaponKey, injuries, slowed, reloading, fireSlowLeft);
  if (phaseWindupPct > 0) {
    return baseSpeed * 0.45;
  }
  if (phaseLeft > 0) {
    return 3.7;
  }
  if (sprinting) {
    return speedMps > 0.1 ? speedMps : 4.2;
  }
  if (stealth) {
    return 0.8;
  }
  return baseSpeed * (STANCE_SPEED_MULT[stance] ?? 1.0);
}

function canPredictSelfMove(s: ActorView): boolean {
  if (!s.alive || s.stunned || s.staggered || s.dashing || s.rolling || s.charging) {
    return false;
  }
  if (s.teleportPhase && s.teleportPhase !== 'ghost') {
    return false;
  }
  return true;
}

/**
 * ClientPredictor maintains client-predicted local player coordinates with sub-tick
 * interpolation and reconciles against authoritative WorldSnapshots via smooth rollback.
 */
export class ClientPredictor {
  private pending: PendingInput[] = [];
  private prevPredX = 30;
  private prevPredY = 30;
  private predX = 30;
  private predY = 30;
  private visualErrX = 0;
  private visualErrY = 0;
  private lastSampledX = 30;
  private lastSampledY = 30;
  private lastAlpha = 1;
  private lastMapId = -1;
  private initialized = false;

  public rollbackCount = 0;
  public lastErrorM = 0;

  reset(): void {
    this.pending = [];
    this.visualErrX = 0;
    this.visualErrY = 0;
    this.lastAlpha = 1;
    this.lastMapId = -1;
    this.initialized = false;
    this.rollbackCount = 0;
    this.lastErrorM = 0;
  }

  predictStep(seq: number, moveX: number, moveY: number, snap: WorldSnapshot | null): void {
    if (!this.initialized || !snap) return;

    this.prevPredX = this.predX;
    this.prevPredY = this.predY;

    const s = snap.self;
    const movable = canPredictSelfMove(s);
    const entry: PendingInput = {
      seq,
      moveX,
      moveY,
      stance: s.stance,
      weaponKey: s.weaponKey,
      injuries: s.injuries || '',
      slowed: s.slowed,
      reloading: s.reloadLeft > 0,
      fireSlowLeft: s.fireSlowLeft ?? 0,
      stealth: s.stealth,
      sprinting: s.sprinting,
      phaseLeft: s.phaseLeft ?? 0,
      phaseWindupPct: s.phaseWindupPct ?? 0,
      speedMps: s.speedMps ?? 0,
      canPredictMove: movable,
    };
    this.pending.push(entry);
    if (this.pending.length > MAX_PENDING_INPUTS) {
      this.pending.shift();
    }

    if (!movable) return;
    const spd = computePredictSpeedFromFlags(
      entry.stance,
      entry.weaponKey,
      entry.injuries,
      entry.slowed,
      entry.reloading,
      entry.fireSlowLeft,
      entry.stealth,
      entry.sprinting,
      entry.phaseLeft,
      entry.phaseWindupPct,
      entry.speedMps,
    );
    const next = stepPhysics(this.predX, this.predY, moveX, moveY, spd, snap.obstacles ?? []);
    this.predX = next.x;
    this.predY = next.y;
  }

  reconcile(snap: WorldSnapshot): void {
    if (!this.initialized || snap.mapId !== this.lastMapId) {
      this.initialized = true;
      this.lastMapId = snap.mapId;
      this.prevPredX = snap.self.x;
      this.prevPredY = snap.self.y;
      this.predX = snap.self.x;
      this.predY = snap.self.y;
      this.lastSampledX = snap.self.x;
      this.lastSampledY = snap.self.y;
      this.visualErrX = 0;
      this.visualErrY = 0;
      this.pending = this.pending.filter((p) => p.seq > snap.lastInputSeq);
      return;
    }

    const prevVisualX = this.lastSampledX;
    const prevVisualY = this.lastSampledY;

    // Discard acknowledged inputs up to server's processed input sequence.
    this.pending = this.pending.filter((p) => p.seq > snap.lastInputSeq);

    if (!canPredictSelfMove(snap.self)) {
      const jumpDist = Math.hypot(wrapDelta(snap.self.x - this.predX), wrapDelta(snap.self.y - this.predY));
      if (jumpDist > 3.5) {
        this.prevPredX = snap.self.x;
        this.prevPredY = snap.self.y;
        this.visualErrX = 0;
        this.visualErrY = 0;
      } else {
        this.prevPredX = this.predX;
        this.prevPredY = this.predY;
      }
      this.predX = snap.self.x;
      this.predY = snap.self.y;
      return;
    }

    let rx = snap.self.x;
    let ry = snap.self.y;
    let remFireSlow = snap.self.fireSlowLeft ?? 0;
    const obstacles = snap.obstacles ?? [];
    for (const p of this.pending) {
      if (!p.canPredictMove) continue;
      const spd = computePredictSpeedFromFlags(
        p.stance,
        p.weaponKey,
        p.injuries,
        p.slowed,
        p.reloading,
        remFireSlow,
        p.stealth,
        p.sprinting,
        p.phaseLeft,
        p.phaseWindupPct,
        p.speedMps,
      );
      const next = stepPhysics(rx, ry, p.moveX, p.moveY, spd, obstacles);
      rx = next.x;
      ry = next.y;
      if (remFireSlow > 0) remFireSlow = Math.max(0, remFireSlow - FIXED_DT);
    }

    const diffX = wrapDelta(rx - this.predX);
    const diffY = wrapDelta(ry - this.predY);
    const errDist = Math.hypot(diffX, diffY);

    if (errDist > 0.12) {
      this.rollbackCount += 1;
      this.lastErrorM = errDist;
    }

    if (errDist > 3.5) {
      // Major teleport / evacuation jump: snap immediately without smoothing residual.
      this.prevPredX = rx;
      this.prevPredY = ry;
      this.predX = rx;
      this.predY = ry;
      this.visualErrX = 0;
      this.visualErrY = 0;
      this.lastSampledX = rx;
      this.lastSampledY = ry;
      return;
    }

    // Shift prevPred by the same correction so sub-tick interpolation remains continuous.
    this.prevPredX = wrapCoord(this.prevPredX + diffX);
    this.prevPredY = wrapCoord(this.prevPredY + diffY);
    this.predX = rx;
    this.predY = ry;

    if (errDist > 0.015) {
      const a = Math.max(0, Math.min(1, this.lastAlpha));
      const newInterpX = wrapCoord(this.prevPredX + wrapDelta(this.predX - this.prevPredX) * a);
      const newInterpY = wrapCoord(this.prevPredY + wrapDelta(this.predY - this.prevPredY) * a);
      let errX = wrapDelta(prevVisualX - newInterpX);
      let errY = wrapDelta(prevVisualY - newInterpY);
      const mag = Math.hypot(errX, errY);
      if (mag > 2.0) {
        const s = 2.0 / mag;
        errX *= s;
        errY *= s;
      }
      this.visualErrX = errX;
      this.visualErrY = errY;
    }
  }

  sampleVisualPos(dtSec: number, alpha = 1): { x: number; y: number } | undefined {
    if (!this.initialized) return undefined;
    const clampedDt = Math.max(0, Math.min(0.1, dtSec));
    const a = Math.max(0, Math.min(1, alpha));
    this.lastAlpha = a;

    const decay = Math.exp(-14 * clampedDt);
    this.visualErrX *= decay;
    this.visualErrY *= decay;
    if (Math.abs(this.visualErrX) < 1e-4) this.visualErrX = 0;
    if (Math.abs(this.visualErrY) < 1e-4) this.visualErrY = 0;

    const interpX = wrapCoord(this.prevPredX + wrapDelta(this.predX - this.prevPredX) * a);
    const interpY = wrapCoord(this.prevPredY + wrapDelta(this.predY - this.prevPredY) * a);
    const vx = wrapCoord(interpX + this.visualErrX);
    const vy = wrapCoord(interpY + this.visualErrY);
    this.lastSampledX = vx;
    this.lastSampledY = vy;
    return { x: vx, y: vy };
  }
}
