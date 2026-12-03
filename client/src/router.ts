import { ref } from 'vue';

export type AppRoutePath =
  | '/'
  | '/entry'
  | '/game'
  | '/register'
  | '/profile'
  | '/map'
  | '/news'
  | '/alive'
  | '/winner'
  | '/rank'
  | '/messages'
  | '/help/intro'
  | '/help/mix'
  | '/help/map'
  | '/help/npc'
  | '/help/items'
  | '/help/calculator'
  | '/vnworld'
  | '/record'
  | '/admin'
  | '/dev';

const VALID_ROUTES = new Set<string>([
  '/',
  '/entry',
  '/game',
  '/register',
  '/profile',
  '/map',
  '/news',
  '/alive',
  '/winner',
  '/rank',
  '/messages',
  '/help/intro',
  '/help/mix',
  '/help/map',
  '/help/npc',
  '/help/items',
  '/help/calculator',
  '/vnworld',
  '/record',
  '/admin',
  '/dev',
]);

function normalizePath(raw: string): AppRoutePath {
  const clean = raw.replace(/\/+$/, '') || '/';
  if (clean === '/help') return '/help/intro';
  if (VALID_ROUTES.has(clean)) return clean as AppRoutePath;
  return '/';
}

export const currentPath = ref<AppRoutePath>(normalizePath(window.location.pathname));

export function navigateTo(path: AppRoutePath): void {
  const normalized = normalizePath(path);
  if (window.location.pathname !== normalized) {
    window.history.pushState({}, '', normalized);
  }
  currentPath.value = normalized;
}

window.addEventListener('popstate', () => {
  currentPath.value = normalizePath(window.location.pathname);
});
