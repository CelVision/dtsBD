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
