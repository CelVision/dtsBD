import type { ObstacleView, WorldSnapshot } from './types';

const MAP_SIZE = 90.0;
const ACTOR_RADIUS = 0.45;
const BASE_MOVE_SPEED = 4.6;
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
    const minX = ob.x;
    const maxX = ob.x + ob.w;
    const minY = ob.y;
    const maxY = ob.y + ob.h;
    const nearX = Math.max(minX, Math.min(cx, maxX));
    const nearY = Math.max(minY, Math.min(cy, maxY));
    const dx = cx - nearX;
    const dy = cy - nearY;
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

function computePredictSpeed(
  stance: string,
  weaponKey: string,
  injuries: string,
  slowed: boolean,
  reloading: boolean,
  fireSlowLeft = 0,
): number {
  let spd = BASE_MOVE_SPEED * (STANCE_SPEED_MULT[stance] ?? 1.0);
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

function canPredictSelfMove(snap: WorldSnapshot): boolean {
  const s = snap.self;
  if (!s.alive || s.stunned || s.staggered || s.sprinting || s.stealth) {
    return false;
  }
  if (s.teleportPhase && s.teleportPhase !== 'ghost') {
    return false;
  }
  return true;
}

/**
 * ClientPredictor maintains client-predicted local player coordinates and reconciles
 * them against authoritative WorldSnapshots via input replay + smooth visual rollback.
 */
export class ClientPredictor {
  private pending: PendingInput[] = [];
  private predX = 30;
  private predY = 30;
  private visualErrX = 0;
  private visualErrY = 0;
  private lastMapId = -1;
  private initialized = false;

  public rollbackCount = 0;
  public lastErrorM = 0;

  reset(): void {
    this.pending = [];
    this.visualErrX = 0;
    this.visualErrY = 0;
    this.lastMapId = -1;
    this.initialized = false;
    this.rollbackCount = 0;
    this.lastErrorM = 0;
  }

  predictStep(seq: number, moveX: number, moveY: number, snap: WorldSnapshot | null): void {
    if (!this.initialized || !snap) return;

    const movable = canPredictSelfMove(snap);
    const entry: PendingInput = {
      seq,
      moveX,
      moveY,
      stance: snap.self.stance,
      weaponKey: snap.self.weaponKey,
      injuries: snap.self.injuries || '',
      slowed: snap.self.slowed,
      reloading: snap.self.reloadLeft > 0,
      fireSlowLeft: snap.self.fireSlowLeft ?? 0,
      canPredictMove: movable,
    };
    this.pending.push(entry);
    if (this.pending.length > MAX_PENDING_INPUTS) {
      this.pending.shift();
    }

    if (!movable) return;
    const spd = computePredictSpeed(entry.stance, entry.weaponKey, entry.injuries, entry.slowed, entry.reloading, entry.fireSlowLeft);
    const next = stepPhysics(this.predX, this.predY, moveX, moveY, spd, snap.obstacles ?? []);
    this.predX = next.x;
    this.predY = next.y;
  }

  reconcile(snap: WorldSnapshot): void {
    if (!this.initialized || snap.mapId !== this.lastMapId) {
      this.initialized = true;
      this.lastMapId = snap.mapId;
      this.predX = snap.self.x;
      this.predY = snap.self.y;
      this.visualErrX = 0;
      this.visualErrY = 0;
      this.pending = this.pending.filter((p) => p.seq > snap.lastInputSeq);
      return;
    }

    const prevVisualX = wrapCoord(this.predX + this.visualErrX);
    const prevVisualY = wrapCoord(this.predY + this.visualErrY);

    // Discard acknowledged inputs and replay remaining unacknowledged steps on server state.
    this.pending = this.pending.filter((p) => p.seq > snap.lastInputSeq);
    let rx = snap.self.x;
    let ry = snap.self.y;
    let remFireSlow = snap.self.fireSlowLeft ?? 0;
    const obstacles = snap.obstacles ?? [];
    for (const p of this.pending) {
      if (!p.canPredictMove) continue;
      const spd = computePredictSpeed(p.stance, p.weaponKey, p.injuries, p.slowed, p.reloading, remFireSlow);
      const next = stepPhysics(rx, ry, p.moveX, p.moveY, spd, obstacles);
      rx = next.x;
      ry = next.y;
      if (remFireSlow > 0) remFireSlow = Math.max(0, remFireSlow - FIXED_DT);
    }

    const diffX = wrapDelta(rx - this.predX);
    const diffY = wrapDelta(ry - this.predY);
    const errDist = Math.hypot(diffX, diffY);

    if (errDist > 0.08) {
      this.rollbackCount += 1;
      this.lastErrorM = errDist;
    }

    this.predX = rx;
    this.predY = ry;

    if (errDist > 3.5) {
      // Major teleport / evacuation jump: snap immediately without smoothing residual.
      this.visualErrX = 0;
      this.visualErrY = 0;
    } else if (errDist > 0.04) {
      this.visualErrX = wrapDelta(prevVisualX - rx);
      this.visualErrY = wrapDelta(prevVisualY - ry);
    }
  }

  sampleVisualPos(dtSec: number): { x: number; y: number } | undefined {
    if (!this.initialized) return undefined;
    const decay = Math.exp(-18 * Math.max(0, Math.min(0.1, dtSec)));
    this.visualErrX *= decay;
    this.visualErrY *= decay;
    if (Math.abs(this.visualErrX) < 1e-4) this.visualErrX = 0;
    if (Math.abs(this.visualErrY) < 1e-4) this.visualErrY = 0;
    return {
      x: wrapCoord(this.predX + this.visualErrX),
      y: wrapCoord(this.predY + this.visualErrY),
    };
  }
}
