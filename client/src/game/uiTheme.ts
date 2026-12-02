import { computed, ref } from 'vue';

export type UiThemeMode = 'neo' | 'classic';

const STORAGE_KEY = 'dts2d_ui_theme';

export const uiTheme = ref<UiThemeMode>('classic');
export const isNeoUi = computed(() => uiTheme.value === 'neo');

function applyThemeDom(mode: UiThemeMode): void {
  if (typeof document !== 'undefined') {
    document.documentElement.dataset.uiTheme = mode;
  }
}

export function initUiTheme(): UiThemeMode {
  let mode: UiThemeMode = 'classic';
  try {
    if (typeof window !== 'undefined' && window.localStorage.getItem(STORAGE_KEY) === 'neo') {
      mode = 'neo';
    }
  } catch {
    mode = 'classic';
  }
  uiTheme.value = mode;
  applyThemeDom(mode);
  return mode;
}

export function setUiTheme(mode: UiThemeMode): void {
  uiTheme.value = mode;
  applyThemeDom(mode);
  try {
    if (typeof window !== 'undefined') {
      window.localStorage.setItem(STORAGE_KEY, mode);
    }
  } catch {
    // ignore storage failures in private browsing
  }
}

export function toggleUiTheme(): void {
  setUiTheme(uiTheme.value === 'neo' ? 'classic' : 'neo');
}
