import { reactive } from 'vue';
import type { AudioCatalog, AudioTrack } from './types';

export interface PlaylistTrack extends AudioTrack {
  id: number;
}

export interface AudioStateView {
  ready: boolean;
  playing: boolean;
  pausedByUser: boolean;
  autoplayBlocked: boolean;
  loadError: boolean;
  volumePct: number;
  muted: boolean;
  autoEvent: boolean;
  currentTrackName: string;
  currentTrackIndex: number;
  playlistLength: number;
  activeBooks: string[];
  bookReason: string;
}

const KEY_VOL = 'dts2d_bgm_volume';
const KEY_MUTED = 'dts2d_bgm_muted';
const KEY_AUTO_EVENT = 'dts2d_bgm_auto_event';
const KEY_PAUSED = 'dts2d_bgm_paused';

function readBoolLS(key: string, fallback: boolean): boolean {
  try {
    const v = localStorage.getItem(key);
    if (v === '1') return true;
    if (v === '0') return false;
  } catch {
    // ignore storage restriction
  }
  return fallback;
}

function readNumLS(key: string, fallback: number | null): number | null {
  try {
    const raw = localStorage.getItem(key);
    if (raw !== null) {
      const n = Number(raw);
      if (Number.isFinite(n)) return n;
    }
  } catch {
    // ignore storage restriction
  }
  return fallback;
}

function writeLS(key: string, val: string): void {
  try {
    localStorage.setItem(key, val);
  } catch {
    // ignore storage restriction
  }
}

function isCombatEventBook(books: string[]): boolean {
  return books.includes('realcrimzure') || books.includes('event');
}

function isDiscreteEventBook(books: string[]): boolean {
  return books.includes('notYMCA') || books.includes('wth18');
}

export class GameAudioManager {
  private audioEl: HTMLAudioElement | null = null;
  private sfxCtx: AudioContext | null = null;
  private catalog: AudioCatalog | null = null;
  private playlist: PlaylistTrack[] = [];
  private activeBooksKey = '';
  private lastMapId = -1;
  private pendingBooks: string[] | null = null;
  private pendingReason = '';
  private switchTimer: number | null = null;
  private consecutiveErrors = 0;
  private gestureBound = false;

  public state = reactive<AudioStateView>({
    ready: false,
    playing: false,
    pausedByUser: readBoolLS(KEY_PAUSED, false),
    autoplayBlocked: false,
    loadError: false,
    volumePct: Math.max(0, Math.min(100, Math.round(readNumLS(KEY_VOL, 20) ?? 20))),
    muted: readBoolLS(KEY_MUTED, false),
    autoEvent: readBoolLS(KEY_AUTO_EVENT, true),
    currentTrackName: '等待曲目加载',
    currentTrackIndex: 0,
    playlistLength: 0,
    activeBooks: [],
    bookReason: '常态探索',
  });

  private onFirstGesture = (): void => {
    if (!this.audioEl || this.state.pausedByUser) return;
    if (this.state.autoplayBlocked || (this.audioEl.paused && this.playlist.length > 0)) {
      this.tryPlay();
    }
  };

  init(): void {
    if (typeof window === 'undefined') return;
    if (!this.audioEl) {
      const el = document.createElement('audio');
      el.preload = 'auto';
      el.volume = this.effectiveVolume();
      el.addEventListener('play', () => {
        this.state.playing = true;
        this.state.autoplayBlocked = false;
        this.state.loadError = false;
        this.consecutiveErrors = 0;
      });
      el.addEventListener('pause', () => {
        this.state.playing = false;
      });
      el.addEventListener('ended', () => {
        if (this.playlist.length > 0) {
          this.nextTrack();
        }
      });
      el.addEventListener('error', () => {
        this.consecutiveErrors += 1;
        if (this.playlist.length > 1 && this.consecutiveErrors < this.playlist.length) {
          this.nextTrack();
        } else {
          this.state.loadError = true;
          this.state.playing = false;
        }
      });
      this.audioEl = el;
    }

    if (!this.gestureBound) {
      window.addEventListener('pointerdown', this.onFirstGesture, { passive: true });
      window.addEventListener('keydown', this.onFirstGesture, { passive: true });
      this.gestureBound = true;
    }
  }

  destroy(): void {
    if (this.switchTimer !== null) {
      clearTimeout(this.switchTimer);
      this.switchTimer = null;
    }
    if (this.gestureBound && typeof window !== 'undefined') {
      window.removeEventListener('pointerdown', this.onFirstGesture);
      window.removeEventListener('keydown', this.onFirstGesture);
      this.gestureBound = false;
    }
    if (this.audioEl) {
      this.audioEl.pause();
      this.audioEl.removeAttribute('src');
      this.audioEl.load();
      this.audioEl = null;
    }
  }

  setCatalog(catalog: AudioCatalog): void {
    this.init();
    this.catalog = catalog;
    if (readNumLS(KEY_VOL, null) === null && typeof catalog.defaultVolume === 'number') {
      this.state.volumePct = Math.max(0, Math.min(100, Math.round(catalog.defaultVolume)));
    }
    this.applyVolume();
    this.state.ready = true;
    if (this.playlist.length === 0) {
      const regular = catalog.regularBgm?.length ? catalog.regularBgm : ['besynthed'];
      this.applyBooksNow(regular, '常态探索');
    }
  }

  syncBooks(books: string[] | undefined, reason: string | undefined, mapId: number): void {
    if (!this.catalog) return;
    const mapChanged = mapId !== this.lastMapId;
    this.lastMapId = mapId;

    const cleanBooks = books && books.length > 0
      ? books
      : (this.catalog.regularBgm?.length ? this.catalog.regularBgm : ['besynthed']);
    const cleanReason = reason || '常态探索';

    if (!this.state.autoEvent && this.playlist.length > 0) {
      return;
    }

    const nextKey = [...cleanBooks].sort().join(',');
    if (nextKey === this.activeBooksKey) {
      this.state.bookReason = cleanReason;
      this.clearPendingSwitch();
      return;
    }

    // Immediate switch when:
    // - first initialization, OR
    // - entering a discrete/combat event BGM, OR
    // - switching maps (e.g., 无月之影 / 雏菊之丘 / 离开)
    const shouldDelayExit =
      this.playlist.length > 0 &&
      !mapChanged &&
      isCombatEventBook(this.state.activeBooks) &&
      !isCombatEventBook(cleanBooks) &&
      !isDiscreteEventBook(cleanBooks);

    if (shouldDelayExit) {
      this.pendingBooks = [...cleanBooks];
      this.pendingReason = cleanReason;
      if (this.switchTimer === null) {
        this.switchTimer = window.setTimeout(() => {
          this.switchTimer = null;
          if (this.pendingBooks) {
            const b = this.pendingBooks;
            const r = this.pendingReason;
            this.pendingBooks = null;
            this.applyBooksNow(b, r);
          }
        }, 3200);
      }
      return;
    }

    this.clearPendingSwitch();
    this.applyBooksNow(cleanBooks, cleanReason);
  }

  togglePlay(): void {
    if (!this.audioEl) return;
    if (this.audioEl.paused || this.state.pausedByUser) {
      this.state.pausedByUser = false;
      writeLS(KEY_PAUSED, '0');
      this.tryPlay();
    } else {
      this.state.pausedByUser = true;
      writeLS(KEY_PAUSED, '1');
      this.audioEl.pause();
    }
  }

  nextTrack(): void {
    this.stepTrack(1);
  }

  prevTrack(): void {
    this.stepTrack(-1);
  }

  setVolumePct(pct: number): void {
    const clamped = Math.max(0, Math.min(100, Math.round(pct)));
    this.state.volumePct = clamped;
    if (clamped > 0 && this.state.muted) {
      this.state.muted = false;
      writeLS(KEY_MUTED, '0');
    }
    writeLS(KEY_VOL, String(clamped));
    this.applyVolume();
  }

  nudgeVolumePct(delta: number): void {
    this.setVolumePct(this.state.volumePct + delta);
  }

  toggleMute(): void {
    this.state.muted = !this.state.muted;
    writeLS(KEY_MUTED, this.state.muted ? '1' : '0');
    this.applyVolume();
  }

  setAutoEvent(enabled: boolean): void {
    this.state.autoEvent = enabled;
    writeLS(KEY_AUTO_EVENT, enabled ? '1' : '0');
    if (enabled && this.pendingBooks) {
      const b = this.pendingBooks;
      const r = this.pendingReason;
      this.clearPendingSwitch();
      this.applyBooksNow(b, r);
    }
  }

  switchBookManually(book: string): void {
    if (!this.catalog || !this.catalog.bgmBook?.[book]?.length) return;
    this.clearPendingSwitch();
    this.applyBooksNow([book], `手动切集 · ${book}`);
  }

  private clearPendingSwitch(): void {
    this.pendingBooks = null;
    if (this.switchTimer !== null) {
      clearTimeout(this.switchTimer);
      this.switchTimer = null;
    }
  }

  private applyBooksNow(books: string[], reason: string): void {
    if (!this.catalog) return;
    const tracks = this.resolvePlaylist(books);
    if (tracks.length === 0) return;

    this.activeBooksKey = [...books].sort().join(',');
    this.state.activeBooks = [...books];
    this.state.bookReason = reason;

    const currentTrack = this.playlist[this.state.currentTrackIndex];
    if (currentTrack && tracks.some((t) => t.id === currentTrack.id) && tracks.length === 1 && this.playlist.length === 1) {
      return;
    }

    this.shuffleInPlace(tracks);
    this.playlist = tracks;
    this.state.playlistLength = tracks.length;
    this.consecutiveErrors = 0;
    this.loadTrack(0, !this.state.pausedByUser);
  }

  private resolvePlaylist(books: string[]): PlaylistTrack[] {
    if (!this.catalog) return [];
    const seen = new Set<number>();
    const out: PlaylistTrack[] = [];
    for (const book of books) {
      const ids = this.catalog.bgmBook?.[book];
      if (!Array.isArray(ids)) continue;
      for (const id of ids) {
        if (seen.has(id)) continue;
        const t = this.catalog.bgmList?.[id];
        if (!t?.url) continue;
        seen.add(id);
        out.push({ id, name: t.name, url: t.url, type: t.type });
      }
    }
    return out;
  }

  private shuffleInPlace<T>(arr: T[]): void {
    for (let i = arr.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [arr[i], arr[j]] = [arr[j], arr[i]];
    }
  }

  private stepTrack(delta: number): void {
    if (this.playlist.length === 0) return;
    const n = this.playlist.length;
    const nextIdx = (((this.state.currentTrackIndex + delta) % n) + n) % n;
    this.loadTrack(nextIdx, !this.state.pausedByUser);
  }

  private loadTrack(idx: number, autoplay: boolean): void {
    const tr = this.playlist[idx];
    if (!tr || !this.audioEl) return;
    this.state.currentTrackIndex = idx;
    this.state.currentTrackName = tr.name;
    this.state.loadError = false;
    this.audioEl.src = tr.url;
    this.audioEl.volume = this.effectiveVolume();
    this.audioEl.loop = this.playlist.length === 1;
    this.audioEl.load();
    if (autoplay) {
      this.tryPlay();
    }
  }

  private effectiveVolume(): number {
    if (this.state.muted) return 0;
    return Math.max(0, Math.min(1, this.state.volumePct / 100));
  }

  private applyVolume(): void {
    if (this.audioEl) {
      this.audioEl.volume = this.effectiveVolume();
    }
  }

  /** Synthesize concise zero-asset combat sound effects (explosion, laser, gunshot, deflect). */
  playSoundPing(kind: string, distM = 0): void {
    if (typeof window === 'undefined' || this.state.muted) return;
    const AC = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!AC) return;
    try {
      if (!this.sfxCtx) this.sfxCtx = new AC();
      if (this.sfxCtx.state === 'suspended') {
        void this.sfxCtx.resume();
      }
      const ctx = this.sfxCtx;
      const now = ctx.currentTime;
      const atten = Math.max(0.18, 1 - Math.min(20, distM) / 24);
      const gainVal = Math.max(0.03, Math.min(0.45, (this.state.volumePct / 100) * 0.45 * atten));

      if (kind === 'explosion') {
        // Noise burst + lowpunch sweep
        const dur = 0.28;
        const bufSize = Math.floor(ctx.sampleRate * dur);
        const buf = ctx.createBuffer(1, bufSize, ctx.sampleRate);
        const ch = buf.getChannelData(0);
        for (let i = 0; i < bufSize; i++) ch[i] = (Math.random() * 2 - 1) * Math.exp((-i / bufSize) * 4.5);
        const noise = ctx.createBufferSource();
        noise.buffer = buf;
        const filt = ctx.createBiquadFilter();
        filt.type = 'lowpass';
        filt.frequency.setValueAtTime(520, now);
        filt.frequency.exponentialRampToValueAtTime(90, now + dur);
        const g = ctx.createGain();
        g.gain.setValueAtTime(gainVal, now);
        g.gain.exponentialRampToValueAtTime(0.001, now + dur);
        noise.connect(filt).connect(g).connect(ctx.destination);
        noise.start(now);
        return;
      }

      const osc = ctx.createOscillator();
      const g = ctx.createGain();
      if (kind === 'laser') {
        osc.type = 'sawtooth';
        osc.frequency.setValueAtTime(920, now);
        osc.frequency.exponentialRampToValueAtTime(240, now + 0.14);
        g.gain.setValueAtTime(gainVal * 0.55, now);
        g.gain.exponentialRampToValueAtTime(0.001, now + 0.15);
        osc.connect(g).connect(ctx.destination);
        osc.start(now);
        osc.stop(now + 0.16);
      } else if (kind === 'deflect') {
        osc.type = 'triangle';
        osc.frequency.setValueAtTime(1100, now);
        osc.frequency.exponentialRampToValueAtTime(1760, now + 0.09);
        g.gain.setValueAtTime(gainVal * 0.6, now);
        g.gain.exponentialRampToValueAtTime(0.001, now + 0.10);
        osc.connect(g).connect(ctx.destination);
        osc.start(now);
        osc.stop(now + 0.11);
      } else {
        // gunshot
        osc.type = 'square';
        osc.frequency.setValueAtTime(360, now);
        osc.frequency.exponentialRampToValueAtTime(110, now + 0.07);
        g.gain.setValueAtTime(gainVal * 0.45, now);
        g.gain.exponentialRampToValueAtTime(0.001, now + 0.08);
        osc.connect(g).connect(ctx.destination);
        osc.start(now);
        osc.stop(now + 0.09);
      }
    } catch {
      // ignore autoplay-restricted AudioContext errors
    }
  }

  private tryPlay(): void {
    if (!this.audioEl || this.playlist.length === 0) return;
    this.audioEl.volume = this.effectiveVolume();
    const p = this.audioEl.play();
    if (p && typeof p.catch === 'function') {
      p.catch(() => {
        this.state.autoplayBlocked = true;
        this.state.playing = false;
      });
    }
  }
}
