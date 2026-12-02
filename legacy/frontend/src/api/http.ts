import type { ApiErrorEnvelope } from '@contracts';

export class ApiRequestError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

const API_BASE = (import.meta.env.VITE_API_BASE as string | undefined)?.replace(/\/+$/, '') ?? '';
const ASSET_BASE = (import.meta.env.VITE_ASSET_BASE as string | undefined)?.replace(/\/+$/, '') ?? '';
const LEGACY_BASE = (import.meta.env.VITE_LEGACY_BASE as string | undefined)?.replace(/\/+$/, '') ?? '';

export function buildApiUrl(path: string): string {
  const normalized = path.startsWith('/') ? path : `/${path}`;
  return `${API_BASE}${normalized}`;
}

export function assetUrl(path: string): string {
  const normalized = path.startsWith('/') ? path : `/${path}`;
  return `${ASSET_BASE}${normalized}`;
}

export function legacyUrl(path = '/index.php'): string {
  const normalized = path.startsWith('/') ? path : `/${path}`;
  return `${LEGACY_BASE}${normalized}`;
}

export async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers ?? {});
  if (!headers.has('Accept')) {
    headers.set('Accept', 'application/json');
  }
  const token = typeof window !== 'undefined' ? window.localStorage.getItem('phpdts_token') : null;
  if (token && !headers.has('Authorization')) {
    headers.set('Authorization', `Bearer ${token}`);
  }

  const res = await fetch(buildApiUrl(path), {
    ...init,
    headers,
    credentials: 'include',
  });

  const text = await res.text();
  let parsed: unknown = null;
  if (text !== '') {
    try {
      parsed = JSON.parse(text);
    } catch {
      parsed = null;
    }
  }

  if (!res.ok) {
    const errEnv = parsed as ApiErrorEnvelope | null;
    const code = errEnv?.error?.code ?? `http_${res.status}`;
    const msg = errEnv?.error?.message ?? (res.statusText || 'API request failed');
    throw new ApiRequestError(res.status, code, msg);
  }

  return parsed as T;
}
