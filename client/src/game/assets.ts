import { Assets, Texture } from 'pixi.js';

export type BiomeId =
  | 'moonless'
  | 'daisy_forest'
  | 'school_urban'
  | 'shrine_eastern'
  | 'scifi_facility'
  | 'snow_frost'
  | 'wasteland_grave';

export interface BiomeVisualStyle {
  id: BiomeId;
  label: string;
  gridColor: number;
  bushFill: number;
  bushStroke: number;
}

const BIOME_STYLES: Record<BiomeId, BiomeVisualStyle> = {
  moonless: {
    id: 'moonless',
    label: '无月虚空',
    gridColor: 0x334155,
    bushFill: 0x166534,
    bushStroke: 0x4ade80,
  },
  daisy_forest: {
    id: 'daisy_forest',
    label: '风祭林地 / 雏菊之丘',
    gridColor: 0x1e3a2f,
    bushFill: 0x14532d,
    bushStroke: 0x86efac,
  },
  school_urban: {
    id: 'school_urban',
    label: '学园都市 / 城镇',
    gridColor: 0x44403c,
    bushFill: 0x1e4d38,
    bushStroke: 0x6ee7b7,
  },
  shrine_eastern: {
    id: 'shrine_eastern',
    label: '守矢 / 白穗神社',
    gridColor: 0x2f3e34,
    bushFill: 0x14532d,
    bushStroke: 0x4ade80,
  },
  scifi_facility: {
    id: 'scifi_facility',
    label: '收容设施 / 机库',
    gridColor: 0x164e63,
    bushFill: 0x0f4c5c,
    bushStroke: 0x38bdf8,
  },
  snow_frost: {
    id: 'snow_frost',
    label: '雪之镇 / 幻想世界',
    gridColor: 0x334155,
    bushFill: 0x1e3a5f,
    bushStroke: 0x7dd3fc,
  },
  wasteland_grave: {
    id: 'wasteland_grave',
    label: '键刃墓场 / 荒原',
    gridColor: 0x451a03,
    bushFill: 0x451a03,
    bushStroke: 0xd97706,
  },
};

const MAP_BIOME_TABLE: Record<number, BiomeId> = {
  0: 'moonless',
  1: 'moonless',
  2: 'school_urban',
  3: 'snow_frost',
  4: 'wasteland_grave',
  5: 'scifi_facility',
  6: 'daisy_forest',
  7: 'school_urban',
  8: 'shrine_eastern',
  9: 'wasteland_grave',
  10: 'wasteland_grave',
  11: 'school_urban',
  12: 'school_urban',
  13: 'wasteland_grave',
  14: 'school_urban',
  15: 'shrine_eastern',
  16: 'daisy_forest',
  17: 'school_urban',
  18: 'school_urban',
  19: 'scifi_facility',
  20: 'school_urban',
  21: 'school_urban',
  22: 'daisy_forest',
  23: 'snow_frost',
  24: 'moonless',
  25: 'daisy_forest',
  26: 'wasteland_grave',
  27: 'school_urban',
  28: 'scifi_facility',
  29: 'daisy_forest',
  30: 'scifi_facility',
  31: 'scifi_facility',
  32: 'scifi_facility',
  33: 'daisy_forest',
  34: 'moonless',
};

export function getBiomeForMap(mapId: number): BiomeVisualStyle {
  const id = MAP_BIOME_TABLE[mapId] ?? 'moonless';
  return BIOME_STYLES[id];
}

export interface SpriteRegistry {
  groundMoonless: Texture | null;
  coverCrate: Texture | null;
  chestSupply: Texture | null;
  biomeGrounds: Partial<Record<BiomeId, Texture>>;
  biomeCovers: Partial<Record<BiomeId, Texture>>;
  portraits: Map<string, Texture>;
}

const loadingPortraits = new Set<string>();

export async function loadDemoTextures(): Promise<SpriteRegistry> {
  const reg: SpriteRegistry = {
    groundMoonless: null,
    coverCrate: null,
    chestSupply: null,
    biomeGrounds: {},
    biomeCovers: {},
    portraits: new Map(),
  };

  const tryLoad = async (url: string): Promise<Texture | null> => {
    try {
      return await Assets.load<Texture>(url);
    } catch {
      return null;
    }
  };

  const [
    ground,
    crate,
    chest,
    gDaisy,
    gSchool,
    gShrine,
    gScifi,
    gSnow,
    gGrave,
    cDaisy,
    cSchool,
    cShrine,
    cScifi,
    cSnow,
    cGrave,
  ] = await Promise.all([
    tryLoad('/assets/ground_moonless.png'),
    tryLoad('/assets/prop_cover_crate.png'),
    tryLoad('/assets/prop_chest_supply.png'),
    tryLoad('/assets/tiles/ground_daisy_forest.png'),
    tryLoad('/assets/tiles/ground_school_urban.png'),
    tryLoad('/assets/tiles/ground_shrine_eastern.png'),
    tryLoad('/assets/tiles/ground_scifi_facility.png'),
    tryLoad('/assets/tiles/ground_snow_frost.png'),
    tryLoad('/assets/tiles/ground_wasteland_grave.png'),
    tryLoad('/assets/props/cover_forest_stone.png'),
    tryLoad('/assets/props/cover_school_desk.png'),
    tryLoad('/assets/props/cover_shrine_pillar.png'),
    tryLoad('/assets/props/cover_scifi_unit.png'),
    tryLoad('/assets/props/cover_snow_bench.png'),
    tryLoad('/assets/props/cover_grave_monolith.png'),
  ]);

  reg.groundMoonless = ground;
  reg.coverCrate = crate;
  reg.chestSupply = chest;

  if (ground) reg.biomeGrounds.moonless = ground;
  if (gDaisy) reg.biomeGrounds.daisy_forest = gDaisy;
  if (gSchool) reg.biomeGrounds.school_urban = gSchool;
  if (gShrine) reg.biomeGrounds.shrine_eastern = gShrine;
  if (gScifi) reg.biomeGrounds.scifi_facility = gScifi;
  if (gSnow) reg.biomeGrounds.snow_frost = gSnow;
  if (gGrave) reg.biomeGrounds.wasteland_grave = gGrave;

  if (crate) reg.biomeCovers.moonless = crate;
  if (cDaisy) reg.biomeCovers.daisy_forest = cDaisy;
  if (cSchool) reg.biomeCovers.school_urban = cSchool;
  if (cShrine) reg.biomeCovers.shrine_eastern = cShrine;
  if (cScifi) reg.biomeCovers.scifi_facility = cScifi;
  if (cSnow) reg.biomeCovers.snow_frost = cSnow;
  if (cGrave) reg.biomeCovers.wasteland_grave = cGrave;

  return reg;
}

export function getOrLoadPortrait(reg: SpriteRegistry, avatarFile: string): Texture | null {
  const key = avatarFile || 'f_0.gif';
  const cached = reg.portraits.get(key);
  if (cached) return cached;
  if (loadingPortraits.has(key)) return null;

  loadingPortraits.add(key);
  const img = new Image();
  img.crossOrigin = 'anonymous';
  img.onload = () => {
    try {
      reg.portraits.set(key, Texture.from(img));
    } catch {
      // Fallback gracefully to vector disc
    } finally {
      loadingPortraits.delete(key);
    }
  };
  img.onerror = () => {
    loadingPortraits.delete(key);
  };
  img.src = `/img/${key}`;
  return null;
}
