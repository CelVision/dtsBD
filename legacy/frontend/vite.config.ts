import { fileURLToPath, URL } from 'node:url';
import { defineConfig, loadEnv } from 'vite';
import vue from '@vitejs/plugin-vue';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '');
  const base = env.VITE_APP_BASE || '/app/';
  const proxyTarget = env.VITE_PROXY_TARGET || 'http://127.0.0.1:80';
  const wsTarget = env.VITE_WS_TARGET || 'ws://127.0.0.1:2346';

  return {
    base,
    plugins: [vue(), tailwindcss()],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
        '@contracts': fileURLToPath(new URL('../contracts/src/index.ts', import.meta.url)),
      },
    },
    server: {
      port: 5173,
      strictPort: true,
      proxy: {
        '/api': { target: proxyTarget, changeOrigin: true },
        '/img': { target: proxyTarget, changeOrigin: true },
        '/map': { target: proxyTarget, changeOrigin: true },
        '/ws': { target: wsTarget, ws: true, changeOrigin: true },
      },
    },
    build: {
      outDir: env.VITE_OUT_DIR || '../backend/public/app',
      emptyOutDir: true,
      sourcemap: false,
    },
  };
});
