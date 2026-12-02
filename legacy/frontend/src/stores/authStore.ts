import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type { AuthResponsePayload, SanitizedUser } from '@contracts';
import { apiRequest } from '@/api/http';

const TOKEN_STORAGE_KEY = 'phpdts_token';

export const useAuthStore = defineStore('auth', () => {
  const user = ref<SanitizedUser | null>(null);
  const token = ref<string | null>(
    typeof window !== 'undefined' ? window.localStorage.getItem(TOKEN_STORAGE_KEY) : null
  );
  const initialized = ref(false);
  const loading = ref(false);

  const isLoggedIn = computed(() => user.value !== null);

  function setToken(nextToken: string | null) {
    token.value = nextToken;
    if (typeof window !== 'undefined') {
      if (nextToken) {
        window.localStorage.setItem(TOKEN_STORAGE_KEY, nextToken);
      } else {
        window.localStorage.removeItem(TOKEN_STORAGE_KEY);
      }
    }
  }

  async function fetchMe(): Promise<SanitizedUser | null> {
    loading.value = true;
    try {
      const res = await apiRequest<AuthResponsePayload>('/api/v2/auth/me');
      user.value = res.user ?? null;
      return user.value;
    } catch {
      user.value = null;
      return null;
    } finally {
      initialized.value = true;
      loading.value = false;
    }
  }

  async function ensureSession(): Promise<SanitizedUser | null> {
    if (initialized.value) {
      return user.value;
    }
    return fetchMe();
  }

  async function login(username: string, password: string): Promise<SanitizedUser> {
    loading.value = true;
    try {
      const res = await apiRequest<AuthResponsePayload>('/api/v2/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password, setCookie: true }),
      });
      if (res.token) {
        setToken(res.token);
      }
      user.value = res.user;
      initialized.value = true;
      if (!res.user) {
        throw new Error('登录返回用户信息为空');
      }
      return res.user;
    } finally {
      loading.value = false;
    }
  }

  async function register(payload: {
    username: string;
    password: string;
    confirmPassword: string;
    gender: 'm' | 'f';
    icon: number;
    motto?: string;
    killmsg?: string;
    lastword?: string;
  }): Promise<SanitizedUser> {
    loading.value = true;
    try {
      const res = await apiRequest<AuthResponsePayload>('/api/v2/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...payload, setCookie: true }),
      });
      if (res.token) {
        setToken(res.token);
      }
      user.value = res.user;
      initialized.value = true;
      if (!res.user) {
        throw new Error('注册返回用户信息为空');
      }
      return res.user;
    } finally {
      loading.value = false;
    }
  }

  async function logout(): Promise<void> {
    try {
      await apiRequest('/api/v2/auth/logout', { method: 'POST' });
    } catch {
      // Clear client state even if session already expired
    } finally {
      setToken(null);
      user.value = null;
      initialized.value = true;
    }
  }

  return {
    user,
    token,
    initialized,
    loading,
    isLoggedIn,
    setToken,
    fetchMe,
    ensureSession,
    login,
    register,
    logout,
  };
});
