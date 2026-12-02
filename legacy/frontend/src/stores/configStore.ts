import { defineStore } from 'pinia';
import { ref } from 'vue';
import type {
  AggregatedMapsPayload,
  ClubSkillsPayload,
  CombatCfgPayload,
  ElementMixPayload,
  HealthPayload,
  HelpIntroPayload,
  MixItemPayload,
  NpcDictPayload,
  NpcHelpPayload,
  SetItemsPayload,
  ShopCatalogPayload,
  SpecialCraftPayload,
  SystemMetaPayload,
  TitlesPayload,
  VnMixPayload,
} from '@contracts';
import { apiRequest } from '@/api/http';

export const useConfigStore = defineStore('config', () => {
  const cfg = ref<1 | 2>(1);
  const health = ref<HealthPayload | null>(null);
  const healthError = ref<string | null>(null);

  const cache = ref<Record<string, unknown>>({});
  const inflight = new Map<string, Promise<unknown>>();

  function fetchCached<T>(key: string, url: string): Promise<T> {
    if (cache.value[key] !== undefined) {
      return Promise.resolve(cache.value[key] as T);
    }
    const existing = inflight.get(key);
    if (existing) {
      return existing as Promise<T>;
    }
    const p = apiRequest<T>(url)
      .then((data) => {
        cache.value[key] = data;
        inflight.delete(key);
        return data;
      })
      .catch((err) => {
        inflight.delete(key);
        throw err;
      });
    inflight.set(key, p);
    return p;
  }

  async function loadHealth(): Promise<HealthPayload | null> {
    try {
      health.value = await apiRequest<HealthPayload>('/api/v2/health');
      healthError.value = null;
      return health.value;
    } catch (err) {
      healthError.value = err instanceof Error ? err.message : String(err);
      return null;
    }
  }

  const loadSystem = (mode: 1 | 2 = cfg.value) =>
    fetchCached<SystemMetaPayload>(`system:${mode}`, `/api/v2/config/system?cfg=${mode}`);

  const loadMaps = (mode: 1 | 2 = cfg.value) =>
    fetchCached<AggregatedMapsPayload>(`maps:${mode}`, `/api/v2/config/maps?cfg=${mode}`);

  const loadMixItem = (mode: 1 | 2 = cfg.value) =>
    fetchCached<MixItemPayload>(`mixitem:${mode}`, `/api/v2/config/mixitem?cfg=${mode}`);

  const loadSpecialCraft = (mode: 1 | 2 = cfg.value) =>
    fetchCached<SpecialCraftPayload>(`special_craft:${mode}`, `/api/v2/config/special_craft?cfg=${mode}`);

  const loadElementMix = (mode: 1 | 2 = cfg.value) =>
    fetchCached<ElementMixPayload>(`elementmix:${mode}`, `/api/v2/config/elementmix?cfg=${mode}`);

  const loadSetItems = (mode: 1 | 2 = cfg.value) =>
    fetchCached<SetItemsPayload>(`setitems:${mode}`, `/api/v2/config/setitems?cfg=${mode}`);

  const loadShopCatalog = (mode: 1 | 2 = cfg.value) =>
    fetchCached<ShopCatalogPayload>(`shop_catalog:${mode}`, `/api/v2/config/shop_catalog?cfg=${mode}`);

  const loadNpcDict = (mode: 1 | 2 = cfg.value) =>
    fetchCached<NpcDictPayload>(`npc_dict:${mode}`, `/api/v2/config/npc_dict?cfg=${mode}`);

  const loadNpcHelp = (mode: 1 | 2 = cfg.value) =>
    fetchCached<NpcHelpPayload>(`npc_help:${mode}`, `/api/v2/config/npc_help?cfg=${mode}`);

  const loadCombatCfg = (mode: 1 | 2 = cfg.value) =>
    fetchCached<CombatCfgPayload>(`combatcfg:${mode}`, `/api/v2/config/combatcfg?cfg=${mode}`);

  const loadTitles = () =>
    fetchCached<TitlesPayload>('titles', '/api/v2/config/titles');

  const loadClubSkills = (mode: 1 | 2 = cfg.value) =>
    fetchCached<ClubSkillsPayload>(`clubskills:${mode}`, `/api/v2/config/clubskills?cfg=${mode}`);

  const loadVnMix = (mode: 1 | 2 = cfg.value) =>
    fetchCached<VnMixPayload>(`vnmix:${mode}`, `/api/v2/config/vnmix?cfg=${mode}`);

  const loadHelpIntro = (mode: 1 | 2 = cfg.value) =>
    fetchCached<HelpIntroPayload>(`help_intro:${mode}`, `/api/v2/config/help_intro?cfg=${mode}`);

  function setCfg(mode: 1 | 2) {
    cfg.value = mode;
  }

  return {
    cfg,
    health,
    healthError,
    setCfg,
    loadHealth,
    loadSystem,
    loadMaps,
    loadMixItem,
    loadSpecialCraft,
    loadElementMix,
    loadSetItems,
    loadShopCatalog,
    loadNpcDict,
    loadNpcHelp,
    loadCombatCfg,
    loadTitles,
    loadClubSkills,
    loadVnMix,
    loadHelpIntro,
  };
});
