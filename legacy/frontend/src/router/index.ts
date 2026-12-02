import { createRouter, createWebHistory } from 'vue-router';

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', name: 'home', component: () => import('@/views/HomeView.vue') },
    { path: '/register', name: 'register', component: () => import('@/views/RegisterView.vue') },
    { path: '/entry', name: 'entry', component: () => import('@/views/EntryView.vue') },
    { path: '/valid', redirect: '/entry' },
    { path: '/game', name: 'game', component: () => import('@/views/GameView.vue') },
    { path: '/profile', name: 'profile', component: () => import('@/views/ProfileView.vue') },
    { path: '/user/:username', name: 'user-profile', component: () => import('@/views/ProfileView.vue') },
    { path: '/news', name: 'news', component: () => import('@/views/NewsView.vue') },
    { path: '/alive', name: 'alive', component: () => import('@/views/AliveView.vue') },
    { path: '/map', name: 'map', component: () => import('@/views/MapStatusView.vue') },
    { path: '/rank', name: 'rank', component: () => import('@/views/RankView.vue') },
    { path: '/winner', name: 'winner', component: () => import('@/views/WinnerView.vue') },
    { path: '/messages', name: 'messages', component: () => import('@/views/MessagesView.vue') },
    { path: '/help/intro', name: 'help-intro', component: () => import('@/views/GuideView.vue') },
    { path: '/help/items', name: 'help-items', component: () => import('@/views/ItemsView.vue') },
    { path: '/help/mix', name: 'help-mix', component: () => import('@/views/MixView.vue') },
    { path: '/help/npc', name: 'help-npc', component: () => import('@/views/NpcsView.vue') },
    { path: '/help/map', name: 'help-map', component: () => import('@/views/MapsView.vue') },
    { path: '/help/calculator', name: 'help-calculator', component: () => import('@/views/CalculatorView.vue') },
    { path: '/items', redirect: '/help/items' },
    { path: '/mix', redirect: '/help/mix' },
    { path: '/npcs', redirect: '/help/npc' },
    { path: '/maps', redirect: '/help/map' },
    { path: '/guide', redirect: '/help/intro' },
    { path: '/calculator', redirect: '/help/calculator' },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
  scrollBehavior() {
    return { top: 0 };
  },
});

export default router;
